/* SPDX-License-Identifier: Apache-2.0 */
/**
 * LA CONTRASEÑA DE UN CUADERNO SE ESCRIBE UNA VEZ (ADR 0100): lo que sabe el equipo, lo
 * que sabe la cuenta y cuándo NO se puede usar ninguno de los dos.
 */
import { describe, expect, test } from 'bun:test';
import { encryptedStorageMemory } from '../encrypted-storage-fixture.js';
import type { PqcRuntime } from '../pqc/runtime.js';
import { NotebookKeys, notebookKeyName } from './notebook-keys.js';
import { createHarness, createMockCore } from './pq-vault-fixture.js';
import { PqVault } from './pq-vault.js';

const cuaderno = {
  id: '11111111-2222-4333-8444-555555555555',
  salt: 'AAECAwQFBgcICQoLDA0ODw==',
  iterations: 600_000,
};
const clave = new Uint8Array(32).fill(7);
const sello = (byte: number): string => Buffer.alloc(32, byte).toString('base64');

/** Una cuenta con su bóveda, y cuantos equipos (almacenes) hagan falta. */
function cuenta() {
  const h = createHarness({ product: 'notes' });
  const deLaBoveda = h.fetchImpl; // suelto: como método de `h` falla, igual que en el navegador
  const core = {
    ...createMockCore(),
    close: () => {},
    closeAndDrain: async () => {},
  } as unknown as PqcRuntime;
  const estado = { sello: sello(7), sinClave: false, aperturas: 0 };
  const fetchImpl = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = typeof input === 'string' ? input : input.toString();
    const res = await deLaBoveda(url.replace(/^\/notes/u, '/drive'), init);
    if (!url.endsWith('/bootstrap')) return res;
    return Response.json({
      ...((await res.json()) as Record<string, unknown>),
      session_seal: estado.sello,
    });
  }) as typeof fetch;
  const equipo = (almacen = encryptedStorageMemory()) => ({
    almacen,
    abrir: () =>
      new NotebookKeys({
        actor: 'user-1',
        tenant: 'acme',
        basePath: '/notes',
        fetchImpl,
        offlinePort: almacen.port,
        openVault: (options) => {
          estado.aperturas++;
          return PqVault.open({
            ...options,
            createCore: () => core,
            bridge: {
              wrap: (...args) =>
                estado.sinClave
                  ? Promise.resolve({ ok: false as const, error: 'signin' as const })
                  : h.bridge.wrap(...args),
              unwrap: (...args) =>
                estado.sinClave
                  ? Promise.resolve({ ok: false as const, error: 'signin' as const })
                  : h.bridge.unwrap(...args),
            },
          });
        },
      }),
  });
  return { estado, equipo };
}

test('el nombre de la clave es el del cliente nativo (cuadernos_test.go)', async () => {
  expect(await notebookKeyName(cuaderno)).toBe(
    'ec3de83722d59d5eff7d7fcaf279b923f94b5794a1638fd6df2f511d04c108d3',
  );
  expect(notebookKeyName({ ...cuaderno, iterations: 0 })).rejects.toThrow();
  expect(notebookKeyName({ ...cuaderno, id: 'a\0b' })).rejects.toThrow();
});

describe('el llavero de los cuadernos', () => {
  test('otra carga de la página lo abre sin tocar la bóveda', async () => {
    const { estado, equipo } = cuenta();
    const uno = equipo();
    expect(await uno.abrir().read(cuaderno)).toEqual({ key: null, locked: false });
    expect(await uno.abrir().remember(cuaderno, clave)).toBe(true);
    estado.aperturas = 0;
    expect(await uno.abrir().read(cuaderno)).toEqual({ key: clave, locked: false });
    expect(estado.aperturas).toBe(0);
  });

  test('otro equipo la trae de la cuenta, y con la contraseña cambiada no hay nada', async () => {
    const { equipo } = cuenta();
    await equipo().abrir().remember(cuaderno, clave);
    const otro = equipo().abrir();
    expect(await otro.read(cuaderno)).toEqual({ key: null, locked: false });
    expect(await otro.find(cuaderno)).toEqual(clave);
    expect(await otro.find({ ...cuaderno, salt: 'EBESExQVFhcYGRobHB0eHw==' })).toBeNull();
  });

  test('buscar no crea la bóveda de quien no la tiene', async () => {
    const { estado, equipo } = cuenta();
    expect(await equipo().abrir().find(cuaderno)).toBeNull();
    estado.sinClave = true;
    expect(await equipo().abrir().find(cuaderno)).toBeNull();
  });

  test('bloquear aquí manda en este equipo hasta que se vuelve a escribir', async () => {
    const { equipo } = cuenta();
    const uno = equipo();
    const otro = equipo();
    await uno.abrir().remember(cuaderno, clave);
    await otro.abrir().keep(cuaderno, clave);
    await uno.abrir().lock(cuaderno);
    expect(await uno.abrir().read(cuaderno)).toEqual({ key: null, locked: true });
    expect((await otro.abrir().read(cuaderno)).key).toEqual(clave);
    await uno.abrir().remember(cuaderno, clave);
    expect(await uno.abrir().read(cuaderno)).toEqual({ key: clave, locked: false });
  });

  test('bloquear justo después de recordar gana', async () => {
    const { equipo } = cuenta();
    const uno = equipo();
    const llavero = uno.abrir();
    void llavero.keep(cuaderno, clave);
    void llavero.lock(cuaderno);
    expect(await llavero.read(cuaderno)).toEqual({ key: null, locked: true });
  });

  test('al cerrar sesión, lo guardado en el equipo no abre', async () => {
    const { estado, equipo } = cuenta();
    const uno = equipo();
    await uno.abrir().keep(cuaderno, clave);
    estado.sello = sello(8);
    expect(await uno.abrir().read(cuaderno)).toEqual({ key: null, locked: false });
  });

  test('sin clave de desbloqueo se recuerda en este equipo, y no se dice que en la cuenta', async () => {
    const { estado, equipo } = cuenta();
    estado.sinClave = true;
    const uno = equipo();
    expect(await uno.abrir().remember(cuaderno, clave)).toBe(false);
    expect((await uno.abrir().read(cuaderno)).key).toEqual(clave);
  });

  test('lo guardado en el equipo no lleva la clave a la vista', async () => {
    const { equipo } = cuenta();
    const uno = equipo();
    await uno.abrir().keep(cuaderno, clave);
    const filas = [...uno.almacen.records.values()].filter((r) =>
      r.ownerId.includes('notebook-keys-v1'),
    );
    expect(filas.length).toBeGreaterThan(0);
    for (const fila of filas) {
      const { ciphertext } = fila.value as { ciphertext?: Uint8Array };
      const texto = Buffer.from(ciphertext ?? []).toString('latin1');
      expect(texto).not.toContain(Buffer.from(clave).toString('base64'));
    }
  });
});
