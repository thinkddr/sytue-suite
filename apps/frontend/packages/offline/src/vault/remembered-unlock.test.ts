/* SPDX-License-Identifier: Apache-2.0 */
/**
 * ABRIR LA APP OTRA VEZ NO VUELVE A PEDIR EL DESBLOQUEO (ADR 0098).
 *
 * Cada carga de página volvía a pasar por el puente de Sytue ID, y donde el navegador
 * separa lo que guarda un iframe (Safari) acababa pidiendo la contraseña. Aquí se mira
 * que la segunda apertura no toca el puente y, sobre todo, cuándo SÍ tiene que tocarlo:
 * con otra sesión, con la bóveda vaciada o vuelta a sellar, y tras cerrar sesión.
 *
 * VISTAS EN ROJO sin `RememberedUnlock`: la segunda apertura llamaba otra vez al puente
 * y, con el puente sin clave, fallaba con `signin`.
 */
import { describe, expect, test } from 'bun:test';
import type { EncryptedOfflinePort } from '../encrypted-storage.js';
import { encryptedStorageMemory } from '../encrypted-storage-fixture.js';
import type { PqcRuntime } from '../pqc/runtime.js';
import { PqVault, PqVaultError } from './pq-vault.js';
import { createHarness, createMockCore } from './pq-vault-fixture.js';

const sello = (byte: number): string => Buffer.alloc(32, byte).toString('base64');

function montaje(product: 'drive' | 'mail' = 'drive') {
  const h = createHarness({ product });
  const base = createMockCore();
  const core = {
    ...base,
    close: () => {},
    closeAndDrain: async () => {},
  } as unknown as PqcRuntime;
  const offline = encryptedStorageMemory();
  let escriturasRecuerdo = 0;
  let borradosRecuerdo = 0;
  const avisadores = new Set<() => void>();
  const avisar = (): void => {
    for (const fn of avisadores) fn();
  };
  const esperar = (condicion: () => boolean, motivo: string, limiteMs = 5_000): Promise<void> => {
    if (condicion()) return Promise.resolve();
    return new Promise<void>((resolve, reject) => {
      const fin = (): void => {
        clearTimeout(reloj);
        avisadores.delete(comprobar);
      };
      const comprobar = (): void => {
        if (!condicion()) return;
        fin();
        resolve();
      };
      const reloj = setTimeout(() => {
        fin();
        reject(new Error(`tiempo agotado esperando ${motivo}`));
      }, limiteMs);
      avisadores.add(comprobar);
    });
  };
  const esRecuerdo = (ownerId: string, namespace: string): boolean =>
    ownerId.includes('pq-vault-unlock-v1') && namespace === 'local-crypto-value-v1';
  const offlinePort: EncryptedOfflinePort = {
    ...offline.port,
    mutate: async <T>(
      ownerId: string,
      namespace: string,
      id: string,
      update: (previous: T | null) => T | null,
    ): Promise<void> => {
      await offline.port.mutate(ownerId, namespace, id, update);
      if (esRecuerdo(ownerId, namespace)) {
        escriturasRecuerdo++;
        avisar();
      }
    },
    delete: async (
      ownerId: string,
      namespace: string,
      id: string,
      beforeDelete?: () => void,
    ): Promise<void> => {
      await offline.port.delete(ownerId, namespace, id, beforeDelete);
      if (esRecuerdo(ownerId, namespace)) {
        borradosRecuerdo++;
        avisar();
      }
    },
  };
  const puente = { unwrap: 0, wrap: 0, sinClave: false };
  const estado = { sello: sello(7) as string | undefined };
  const pedidas: string[] = [];
  const servir = h.fetchImpl;
  const fetchImpl = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = typeof input === 'string' ? input : input.toString();
    pedidas.push(`${init?.method ?? 'GET'} ${url.split('/api/pq-vault/')[1]}`);
    const res = await servir(input, init);
    if (!url.endsWith('/bootstrap') || !estado.sello) return res;
    const body = (await res.json()) as Record<string, unknown>;
    return Response.json({ ...body, session_seal: estado.sello });
  }) as typeof fetch;
  const opciones = {
    actor: 'user-1',
    tenant: 'acme',
    product,
    basePath: '/drive',
    fetchImpl,
    registerSigningKey: false,
    createCore: () => core,
    offlinePort,
    bridge: {
      wrap: (...args: Parameters<typeof h.bridge.wrap>) => {
        puente.wrap++;
        return h.bridge.wrap(...args);
      },
      unwrap: (...args: Parameters<typeof h.bridge.unwrap>) => {
        puente.unwrap++;
        if (puente.sinClave)
          return Promise.resolve({ ok: false as const, error: 'signin' as const });
        return h.bridge.unwrap(...args);
      },
    },
  };
  const abrir = async (mas: Partial<Parameters<typeof PqVault.open>[0]> = {}) => {
    const puenteAntes = puente.wrap + puente.unwrap;
    const escriturasAntes = escriturasRecuerdo;
    const vault = await PqVault.open({ ...opciones, ...mas });
    // Recordar va detrás de abrir, sin que nadie lo espere (ADR 0098): esperamos a que
    // termine de persistirse en el almacén de pruebas en lugar de un `Bun.sleep` fijo.
    if (!mas.offlinePort && estado.sello && puente.wrap + puente.unwrap > puenteAntes) {
      await esperar(() => escriturasRecuerdo > escriturasAntes, 'la escritura del desbloqueo');
    }
    return vault;
  };
  const borrados = (): number => borradosRecuerdo;
  const esperarOlvido = (antes: number): Promise<void> =>
    esperar(() => borradosRecuerdo > antes, 'el olvido del desbloqueo');
  return { h, offline, puente, estado, pedidas, opciones, abrir, borrados, esperarOlvido };
}

describe('el desbloqueo recordado', () => {
  test('la segunda apertura no pregunta al puente, aunque ya no tenga la clave', async () => {
    const m = montaje();
    const primera = await m.abrir();
    primera.close();
    expect(m.puente).toMatchObject({ wrap: 1, unwrap: 0 });

    m.puente.sinClave = true;
    const segunda = await m.abrir();
    expect(m.puente.unwrap).toBe(0);
    expect([segunda.vaultId, segunda.keyId]).toEqual([primera.vaultId, primera.keyId]);
  });

  test('lo que abre el puente también se recuerda', async () => {
    const m = montaje();
    (await m.abrir({ offlinePort: encryptedStorageMemory().port })).close();
    (await m.abrir()).close();
    expect(m.puente.unwrap).toBe(1);
    (await m.abrir()).close();
    expect(m.puente.unwrap).toBe(1);
  });

  test('con otra sesión no abre: cerrar sesión deja inservible lo guardado', async () => {
    const m = montaje();
    (await m.abrir()).close();
    m.estado.sello = sello(8);
    m.puente.sinClave = true;
    const fallo = await m.abrir().catch((e: unknown) => e);
    expect(fallo).toBeInstanceOf(PqVaultError);
    expect((fallo as PqVaultError).reason).toBe('signin');
  });

  test('sin la mitad de la sesión (un BFF anterior) no se guarda ni se lee nada', async () => {
    const m = montaje();
    m.estado.sello = undefined;
    (await m.abrir()).close();
    expect([...m.offline.records.keys()].filter((k) => k.includes('pq-vault-unlock'))).toEqual([]);
    (await m.abrir()).close();
    expect(m.puente.unwrap).toBe(1);
  });

  test('olvidarlo vuelve a pasar por el puente', async () => {
    const m = montaje();
    const vault = await m.abrir();
    await vault.forgetUnlock();
    vault.close();
    (await m.abrir()).close();
    expect(m.puente.unwrap).toBe(1);
  });

  test('una bóveda vaciada en otro equipo no se abre con lo recordado', async () => {
    const m = montaje();
    const primera = await m.abrir();
    primera.close();
    // Otro equipo, con su propio almacén, la vacía.
    const otra = await PqVault.reset({
      ...m.opciones,
      offlinePort: encryptedStorageMemory().port,
    });
    otra.close();
    const segunda = await m.abrir();
    expect(m.puente.unwrap).toBe(1);
    expect(segunda.vaultId).toBe(otra.vaultId);
    expect(segunda.vaultId).not.toBe(primera.vaultId);
  });

  test('un envoltorio vuelto a sellar invalida lo recordado', async () => {
    const m = montaje();
    (await m.abrir()).close();
    m.h.getWrappers()[0]!.nonce = 'b3Ryby1ub25jZQ';
    (await m.abrir()).close();
    expect(m.puente.unwrap).toBe(1);
  });

  test('lo guardado no lleva el secreto a la vista', async () => {
    const m = montaje();
    (await m.abrir()).close();
    const guardado = [...m.offline.records.values()].filter((r) =>
      r.ownerId.includes('pq-vault-unlock-v1'),
    );
    expect(guardado.length).toBeGreaterThan(0);
    for (const fila of guardado) {
      const valor = fila.value as { ciphertext?: Uint8Array };
      const texto = Buffer.from(valor.ciphertext ?? []).toString('latin1');
      expect(texto).not.toContain('AGE-SECRET-KEY');
      expect(texto).not.toContain('owner_key');
    }
  });

  test('dos apps en el mismo host, cada una con su sesión, no se pisan', async () => {
    const m = montaje();
    (await m.abrir()).close();
    // La otra app consume la misma bóveda desde su prefijo y con su propia sesión.
    const comoFotos = ((input: RequestInfo | URL, init?: RequestInit) =>
      m.opciones.fetchImpl(String(input).replace(/^\/photos/u, '/drive'), init)) as typeof fetch;
    const fotos = { basePath: '/photos', fetchImpl: comoFotos, existing: true };
    m.estado.sello = sello(9);
    (await m.abrir(fotos)).close();
    expect(m.puente.unwrap).toBe(1);
    (await m.abrir(fotos)).close();
    m.estado.sello = sello(7);
    (await m.abrir()).close();
    expect(m.puente.unwrap).toBe(1);
  });
});

test('con la organización sabida, los envoltorios se piden una vez y sin esperar al bootstrap', async () => {
  const m = montaje();
  (await m.abrir()).close();
  m.pedidas.length = 0;
  let soltar!: () => void;
  let llegoBootstrap!: () => void;
  const espera = new Promise<void>((resolve) => {
    soltar = resolve;
  });
  const enBootstrap = new Promise<void>((resolve) => {
    llegoBootstrap = resolve;
  });
  const fetchImpl = (async (input: RequestInfo | URL, init?: RequestInit) => {
    if (String(input).endsWith('/bootstrap')) {
      llegoBootstrap();
      await espera;
    }
    return m.opciones.fetchImpl(input, init);
  }) as typeof fetch;
  const abriendo = PqVault.open({ ...m.opciones, fetchImpl });
  await enBootstrap;
  expect(m.pedidas).toEqual(['GET keys']);
  soltar();
  (await abriendo).close();
  // Detrás va la cabeza del historial, que la app iba a pedir de todos modos (ADR 0105).
  expect(m.pedidas).toEqual([
    'GET keys',
    'GET bootstrap',
    expect.stringMatching(/^GET records\?vault_id=/u),
  ]);
});

describe('la bóveda recordada abre sin esperar al núcleo (ADR 0105)', () => {
  /** Un núcleo que contesta a `identity.public` lo que diga `publica`, y a lo demás lo suyo. */
  const conNucleo = (publica: () => Promise<unknown>) => {
    const base = createMockCore();
    const estado = { cerrado: false };
    const core = {
      ...base,
      invoke: (request: Record<string, unknown>) =>
        request.operation === 'identity.public' ? publica() : base.invoke(request),
      close: () => {
        estado.cerrado = true;
      },
      closeAndDrain: async () => {},
    } as unknown as PqcRuntime;
    return { createCore: () => core, estado };
  };

  test('abre aunque el núcleo no haya arrancado todavía', async () => {
    const m = montaje();
    (await m.abrir()).close();
    const nunca = conNucleo(() => new Promise(() => {}));
    const vault = await m.abrir({ createCore: nunca.createCore });
    expect(vault.isClosed).toBe(false);
    expect(m.puente.unwrap).toBe(0);
    vault.close();
  });

  test('si el núcleo dice después que la clave no es esa, se cierra y se olvida', async () => {
    const m = montaje();
    (await m.abrir()).close();
    const borradosAntes = m.borrados();
    const otra = conNucleo(() =>
      Promise.resolve({ profile: 'age-MLKEM768-X25519-v1', recipient: 'otro', key_id: 'otra' }),
    );
    const vault = await m.abrir({ createCore: otra.createCore });
    await m.esperarOlvido(borradosAntes);
    expect(vault.isClosed).toBe(true);
    (await m.abrir()).close();
    expect(m.puente.unwrap).toBe(1);
  });

  test('que el núcleo no arranque no olvida nada', async () => {
    const m = montaje();
    (await m.abrir()).close();
    let falloNucleo!: () => void;
    const nucleoFallo = new Promise<void>((resolve) => {
      falloNucleo = resolve;
    });
    const roto = conNucleo(() => {
      falloNucleo();
      return Promise.reject(new Error('crypto_runtime_unavailable'));
    });
    (await m.abrir({ createCore: roto.createCore })).close();
    await nucleoFallo;
    await new Promise<void>((resolve) => setTimeout(resolve, 0));
    (await m.abrir()).close();
    expect(m.puente.unwrap).toBe(0);
  });

  test('la primera vez en un equipo sí espera a que el núcleo compruebe la clave', async () => {
    const m = montaje();
    (await m.abrir()).close();
    const otra = conNucleo(() =>
      Promise.resolve({ profile: 'age-MLKEM768-X25519-v1', recipient: 'otro', key_id: 'otra' }),
    );
    const fallo = await m
      .abrir({ createCore: otra.createCore, offlinePort: encryptedStorageMemory().port })
      .catch((e: unknown) => e);
    expect((fallo as PqVaultError).reason).toBe('identity');
  });
});
