/* SPDX-License-Identifier: Apache-2.0 */
/**
 * LA BÓVEDA NO VUELVE A PEDIR NI A DESCIFRAR LO QUE YA VIO.
 *
 * Abrir Mail tardaba 15 minutos con la cuenta de auditoría y no terminaba con un buzón
 * de verdad (v4.0.11). Cada operación de un repositorio privado recorre el historial
 * entero de su bóveda, y la bóveda lo pedía al servidor y lo descifraba registro a
 * registro cada vez; después leía cada documento con una petición propia.
 *
 * Vistas en ROJO sin el espejo (`record-mirror.ts`): el segundo recorrido pedía otra
 * vez las tres páginas y abría otra vez los 250 registros, cada lectura suelta era una
 * petición, y una bóveda vuelta a abrir empezaba de cero.
 */
import { expect, test } from 'bun:test';
import { encryptedStorageMemory } from '../encrypted-storage-fixture.js';
import type { PqcRuntime } from '../pqc/runtime.js';
import type { MatrixReference } from '@sytue/config/matrix';
import { PqVault } from './pq-vault.js';
import { createHarness, createMockCore } from './pq-vault-fixture.js';

const scope = { tenant: 'acme', subject: 'user-1', product: 'mail' as const };

/** Un núcleo que cuenta lo que descifra y un servidor que cuenta lo que le piden. */
function montaje() {
  const h = createHarness({ product: 'mail' });
  const base = createMockCore();
  const abiertos: string[] = [];
  const core = {
    ...base,
    invoke: async <T>(request: Record<string, unknown>): Promise<T> => {
      if (request.operation === 'storage.open') abiertos.push('open');
      return base.invoke<T>(request);
    },
    // El mismo núcleo de mentira para todas las aperturas (guarda las identidades):
    // cerrar una bóveda no lo apaga, como no apaga el módulo Wasm de verdad.
    close: () => {},
    closeAndDrain: async () => {},
  } as unknown as PqcRuntime;
  const pedidas: string[] = [];
  // Suelto, como el `fetch` del navegador: llamado como método de otro objeto falla.
  const servir = h.fetchImpl;
  const fetchImpl = ((input: RequestInfo | URL, init?: RequestInit) => {
    const url = new URL(typeof input === 'string' ? input : input.toString(), 'https://x.test');
    if (url.pathname.includes('/api/pq-vault/records') && (init?.method ?? 'GET') === 'GET')
      pedidas.push(url.pathname.split('/api/pq-vault/')[1]! + url.search);
    return servir(input, init);
  }) as typeof fetch;
  const offline = encryptedStorageMemory();
  const abrir = () =>
    PqVault.open({
      actor: 'user-1',
      tenant: 'acme',
      product: 'mail',
      basePath: '/drive',
      fetchImpl,
      bridge: h.bridge,
      createCore: () => core,
      offlinePort: offline.port,
    });
  return {
    h,
    core,
    fetchImpl,
    abiertos,
    pedidas,
    abrir,
    offlinePort: offline.port,
    offlineDump: () => offline.records.entries(),
  };
}

async function publicar(vault: PqVault, cuantos: number, desde = 0): Promise<MatrixReference[]> {
  const repo = vault.storage();
  await repo.prepare();
  const target = repo.publicationTarget();
  const refs: MatrixReference[] = [];
  for (let i = desde; i < desde + cuantos; i++) {
    const record = {
      v: 1 as const,
      scope,
      object_id: `doc-${i}`,
      revision_id: `rev-${i}`,
      role: (i % 2 === 0 ? 'index' : 'content') as 'index' | 'content',
      payload: Buffer.from(JSON.stringify({ n: i })).toString('base64'),
    };
    refs.push(await repo.exclusive((signal) => repo.putRecord(`tx-${i}`, record, signal, target)));
  }
  return refs;
}

/** Un recorrido entero del historial, como el que hace el catálogo en cada operación. */
async function recorrer(vault: PqVault): Promise<string[]> {
  const repo = vault.storage();
  const vistos: string[] = [];
  let cursor: string | null = null;
  for (;;) {
    const pagina = await repo.rawCatalogHistory(vault.vaultId, cursor, 100);
    for (const e of pagina.entries) vistos.push(e.record.object_id);
    if (pagina.next === null) return vistos;
    cursor = pagina.next;
  }
}

test('recorrer el historial otra vez cuesta una petición y ningún descifrado', async () => {
  const m = montaje();
  const vault = await m.abrir();
  await publicar(vault, 250);

  // Lo que la bóveda lleva hecho, en cuentas: es lo que enseña la puerta cuando la
  // apertura es larga. Cada publicación se relee del servidor, así que cuenta también
  // como leída.
  expect(vault.activity).toEqual({ read: 250, written: 250 });

  m.pedidas.length = 0;
  m.abiertos.length = 0;
  const primero = await recorrer(vault);
  // Lo recién publicado y releído no se abre otra vez al recorrer.
  expect(vault.activity).toEqual({ read: 250, written: 250 });
  // Solo los de índice: 125 de 250.
  expect(primero).toHaveLength(125);
  expect(primero[0]).toBe('doc-248');
  expect(m.pedidas).toHaveLength(3);

  m.pedidas.length = 0;
  m.abiertos.length = 0;
  expect(await recorrer(vault)).toEqual(primero);
  expect(m.pedidas).toEqual([expect.stringMatching(/^records\?vault_id=[^&]+&limit=100$/u)]);
  expect(m.abiertos).toEqual([]);
  await vault.closeAndDrain();
});

test('un documento que ya pasó por el historial se lee sin ir al servidor', async () => {
  const m = montaje();
  const vault = await m.abrir();
  const refs = await publicar(vault, 40);
  await recorrer(vault);
  m.pedidas.length = 0;
  m.abiertos.length = 0;
  const repo = vault.storage();
  for (let i = 1; i < 40; i += 2) {
    const record = await repo.readRecord(refs[i]!, `doc-${i}`, 'content');
    expect(JSON.parse(Buffer.from(record.payload, 'base64').toString())).toEqual({ n: i });
  }
  expect(m.pedidas).toEqual([]);
  expect(m.abiertos).toEqual([]);
  await vault.closeAndDrain();
});

test('lo publicado después se ve en el siguiente recorrido, con una petición', async () => {
  const m = montaje();
  const vault = await m.abrir();
  await publicar(vault, 30);
  await recorrer(vault);
  await publicar(vault, 4, 30);
  m.pedidas.length = 0;
  m.abiertos.length = 0;
  const despues = await recorrer(vault);
  expect(despues.slice(0, 2)).toEqual(['doc-32', 'doc-30']);
  expect(despues).toHaveLength(17);
  expect(m.pedidas).toHaveLength(1);
  // Solo lo nuevo: cuatro registros.
  expect(m.abiertos.length).toBeLessThanOrEqual(4);
  await vault.closeAndDrain();
});

test('al volver a abrir la bóveda en el mismo equipo no se empieza de cero', async () => {
  const m = montaje();
  const uno = await m.abrir();
  const refs = await publicar(uno, 250);
  const primero = await recorrer(uno);
  await uno.closeAndDrain();

  const dos = await m.abrir();
  m.pedidas.length = 0;
  m.abiertos.length = 0;
  expect(await recorrer(dos)).toEqual(primero);
  // GET /keys ya confirmó versión y cabeza: ningún GET /records cuando no cambió nada.
  expect(m.pedidas).toHaveLength(0);
  expect(m.abiertos).toEqual([]);
  const record = await dos.storage().readRecord(refs[7]!, 'doc-7', 'content');
  expect(JSON.parse(Buffer.from(record.payload, 'base64').toString())).toEqual({ n: 7 });
  expect(m.pedidas).toHaveLength(0);
  await dos.closeAndDrain();
});

test('al volver a abrir tras cambios en otro equipo pide solo el delta con min_seq', async () => {
  const m = montaje();
  const uno = await m.abrir();
  await publicar(uno, 120);
  await recorrer(uno);
  await uno.closeAndDrain();

  const otro = await PqVault.open({
    actor: 'user-1',
    tenant: 'acme',
    product: 'mail',
    basePath: '/drive',
    fetchImpl: m.fetchImpl,
    bridge: m.h.bridge,
    createCore: () => m.core,
    offlinePort: encryptedStorageMemory().port,
  });
  await publicar(otro, 2, 120);
  await otro.closeAndDrain();

  m.pedidas.length = 0;
  m.abiertos.length = 0;
  const dos = await m.abrir();
  const vistos = await recorrer(dos);
  expect(vistos[0]).toBe('doc-120');
  expect(vistos).toHaveLength(61);
  expect(m.pedidas).toEqual([
    expect.stringMatching(/^records\?vault_id=[^&]+&limit=100&min_seq=120$/u),
  ]);
  expect(m.abiertos).toHaveLength(2);
  await dos.closeAndDrain();
});

test('lo guardado en el equipo va cifrado y es de esa cuenta y esa bóveda', async () => {
  const m = montaje();
  const vault = await m.abrir();
  await publicar(vault, 12);
  await recorrer(vault);
  await vault.closeAndDrain();
  const guardado = JSON.stringify([...m.offlineDump()]);
  // Ni el contenido ni los nombres de los objetos aparecen en claro.
  expect(guardado).not.toContain('doc-3');
  expect(guardado).not.toContain(Buffer.from(JSON.stringify({ n: 3 })).toString('base64'));
  expect(guardado).toContain('pq-vault-mirror-v1');
});

test('una bóveda vaciada no hereda nada de la anterior', async () => {
  const m = montaje();
  const uno = await m.abrir();
  await publicar(uno, 20);
  await recorrer(uno);
  const anterior = uno.vaultId;
  await uno.closeAndDrain();
  expect([...m.offlineDump()].some(([clave]) => clave.includes(anterior))).toBe(true);

  const nueva = await PqVault.reset({
    actor: 'user-1',
    tenant: 'acme',
    product: 'mail',
    basePath: '/drive',
    fetchImpl: m.fetchImpl,
    bridge: m.h.bridge,
    createCore: () => m.core,
    offlinePort: m.offlinePort,
  });
  expect(nueva.vaultId).not.toBe(anterior);
  expect(await recorrer(nueva)).toEqual([]);
  // Y lo que el equipo guardaba de la anterior se borra: ya no lo abre nadie.
  expect([...m.offlineDump()].some(([clave]) => clave.includes(anterior))).toBe(false);
  await nueva.closeAndDrain();
});
