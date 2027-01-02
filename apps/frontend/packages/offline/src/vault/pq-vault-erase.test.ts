/* SPDX-License-Identifier: Apache-2.0 */
/**
 * ELIMINAR DEFINITIVAMENTE CONTRA LA BÓVEDA (`POST …/erase`).
 *
 * La pieza que usan Drive y, después, Mail: lo que viaja, lo que se niega a pedir y lo que
 * el equipo olvida. Qué objetos se eliminan lo decide cada dominio
 * (`private-drive-erase.test.ts`).
 */
import { expect, test } from 'bun:test';
import { encryptedStorageMemory } from '../encrypted-storage-fixture.js';
import type { PqcRuntime } from '../pqc/runtime.js';
import { StorageErasable } from '../matrix/storage-erasure.js';
import type { StorageRepository } from '../matrix/storage-repository.js';
import { createStorageRecord, encodeStorageJSON } from '../matrix/storage.js';
import { PqVault } from './pq-vault.js';
import { createHarness, createMockCore, encoder } from './pq-vault-fixture.js';

const scope = { tenant: 'acme', subject: 'user-1', product: 'drive' as const };

function montaje() {
  const h = createHarness();
  const base = createMockCore();
  const core = {
    ...base,
    close: () => {},
    closeAndDrain: () => Promise.resolve(),
  } as unknown as PqcRuntime;
  const offline = encryptedStorageMemory();
  const sueltas: string[] = [];
  const servir = h.fetchImpl;
  const fetchImpl = ((input: RequestInfo | URL, init?: RequestInit) => {
    const ruta = typeof input === 'string' ? input : input.toString();
    if (ruta.includes('/pq-vault/records/')) sueltas.push(ruta);
    return servir(input, init);
  }) as typeof fetch;
  const abrir = () =>
    PqVault.open({
      actor: 'user-1',
      tenant: 'acme',
      product: 'drive',
      basePath: '/drive',
      fetchImpl,
      bridge: h.bridge,
      createCore: () => core,
      offlinePort: offline.port,
      registerSigningKey: false,
    });
  return { h, abrir, sueltas };
}

/** Un objeto con su contenido, como lo publica cualquier app sobre la bóveda. */
async function publicar(repo: StorageRepository, object: string, texto: string) {
  const content = await repo.putRecord(
    object + '_tx',
    createStorageRecord(
      scope,
      object,
      object + '_r',
      'content',
      encoder.encode(JSON.stringify({ texto })),
    ),
  );
  const pointer = { kind: 'record' as const, revision_id: object + '_r', reference: content };
  const version = await repo.putObject(object + '_index', object, object + '_index', {
    kind: 'org.sytue.object.v1',
    state: 'live',
    metadata: encodeStorageJSON(encoder.encode('{"kind":"prueba"}')),
    content: pointer,
  });
  return { object, pointer, content, index: version.reference };
}
type Publicado = Awaited<ReturnType<typeof publicar>>;

const borrar = async (repo: StorageRepository, o: Publicado, contents?: StorageErasable[]) => {
  const version = await repo.erasureVersion();
  await repo.catalog();
  await repo.erase(version, {
    objects: [{ object: o.object, parents: [o.index], metadata: '{"kind":"prueba"}' }],
    contents: contents ?? [await repo.erasable(o.object, o.pointer)],
  });
};

test('viaja lo del contrato y queda el objeto como eliminado', async () => {
  const m = montaje();
  const vault = await m.abrir();
  const repo = vault.storage();
  const uno = await publicar(repo, 'uno', 'secreto');
  const dos = await publicar(repo, 'dos', 'sigue');
  await borrar(repo, uno);

  const [pedido] = m.h.erases;
  expect(Object.keys(pedido!).sort()).toEqual([
    'blobs',
    'commits',
    'records',
    'vault_id',
    'version',
  ]);
  expect(pedido!.vault_id).toBe(vault.vaultId);
  expect(pedido!.version).toBe(4);
  expect(pedido!.records).toEqual([uno.content.event_id]);
  expect(pedido!.commits).toHaveLength(1);
  const heads = await repo.catalog();
  expect(heads.map((head) => [head.object_id, head.commit.state])).toEqual([
    ['dos', 'live'],
    ['uno', 'deleted'],
  ]);
  await expect(repo.readRecord(uno.content, 'uno', 'content')).rejects.toMatchObject({
    check: 'get_404',
  });
  expect((await repo.readRecord(dos.content, 'dos', 'content')).object_id).toBe('dos');
  await vault.closeAndDrain();
});

test('un commit de índice no se puede pedir ni a propósito', async () => {
  const m = montaje();
  const vault = await m.abrir();
  const repo = vault.storage();
  const uno = await publicar(repo, 'uno', 'x');
  // Por la puerta normal: el registro se lee y no es contenido.
  await expect(
    repo.erasable('uno', { kind: 'record', revision_id: 'uno_index', reference: uno.index }),
  ).rejects.toThrow('storage_invalid');
  // Forzando el tipo: lo para el historial que ya se recorrió.
  await expect(
    borrar(repo, uno, [new StorageErasable([uno.content.event_id, uno.index.event_id], [])]),
  ).rejects.toThrow('storage_invalid');
  // Y lo que no aparece en el historial tampoco se pide.
  await expect(borrar(repo, uno, [new StorageErasable(['$pqe_desconocido'], [])])).rejects.toThrow(
    'storage_invalid',
  );
  expect(m.h.erases).toEqual([]);
  expect(await repo.catalog()).toHaveLength(1);
  await vault.closeAndDrain();
});

test('un registro grande se va con todos sus fragmentos', async () => {
  const m = montaje();
  const vault = await m.abrir();
  const repo = vault.storage();
  const grande = await publicar(repo, 'grande', 'g'.repeat(25_000));
  const menudo = await publicar(repo, 'menudo', 'p');
  // Tres fragmentos, su raíz y su índice; y los dos del pequeño.
  expect(m.h.records).toHaveLength(7);
  await borrar(repo, grande);
  expect(m.h.erases[0]!.records).toHaveLength(4);
  expect(m.h.records).toHaveLength(4);
  expect((await repo.catalog()).map((head) => head.object_id)).toEqual(['grande', 'menudo']);
  // De lo pequeño no se pregunta nada: no puede tener fragmentos.
  m.sueltas.length = 0;
  await borrar(repo, menudo);
  expect(m.sueltas).toEqual([]);
  await vault.closeAndDrain();
});

test('un servidor anterior dice que no está disponible y no se toca nada', async () => {
  for (const status of [404, 405]) {
    const m = montaje();
    const vault = await m.abrir();
    const repo = vault.storage();
    const uno = await publicar(repo, 'uno', 'x');
    m.h.setEraseAnswer(() => new Response(null, { status }));
    await expect(borrar(repo, uno)).rejects.toMatchObject({
      reason: 'unavailable',
      check: `erase_${status}`,
    });
    expect((await repo.catalog())[0]!.commit.state).toBe('live');
    expect((await repo.readRecord(uno.content, 'uno', 'content')).object_id).toBe('uno');
    await vault.closeAndDrain();
  }
});

test('si otro escribió entre medias, o copia, o hay retención legal, se dice cuál y no se borra', async () => {
  const m = montaje();
  const vault = await m.abrir();
  const repo = vault.storage();
  const uno = await publicar(repo, 'uno', 'x');
  const version = await repo.erasureVersion();
  await publicar(repo, 'dos', 'y');
  await expect(
    repo.erase(version, {
      objects: [{ object: 'uno', parents: [uno.index], metadata: '{}' }],
      contents: [],
    }),
  ).rejects.toMatchObject({ reason: 'changed' });
  const respuestas: Array<[string, string, string]> = [
    ['pq_vault_copy_in_progress', 'copy', 'pq_vault_copy'],
    ['legal_hold', 'held', 'Está en retención legal.'],
  ];
  for (const [code, reason, message] of respuestas) {
    m.h.setEraseAnswer(() =>
      Response.json({ error: { code, message: 'Está en retención legal.' } }, { status: 409 }),
    );
    await expect(borrar(repo, uno)).rejects.toMatchObject({ reason, message });
  }
  expect(m.h.erases).toEqual([]);
  await vault.closeAndDrain();
});

test('lo eliminado se olvida en el equipo y en las demás pestañas', async () => {
  const m = montaje();
  const una = await m.abrir();
  const otra = await m.abrir();
  const repo = una.storage();
  const uno = await publicar(repo, 'uno', 'secreto');
  const dos = await publicar(repo, 'dos', 'sigue');
  await repo.catalog();
  await otra.storage().catalog();
  // La otra pestaña lo tenía en memoria: leerlo no iba al servidor.
  m.sueltas.length = 0;
  await otra.storage().readRecord(uno.content, 'uno', 'content');
  expect(m.sueltas).toEqual([]);

  await borrar(repo, uno);
  await Bun.sleep(20);
  await expect(otra.storage().readRecord(uno.content, 'uno', 'content')).rejects.toMatchObject({
    check: 'get_404',
  });
  // Lo demás lo sigue teniendo, sin volver a pedirlo.
  m.sueltas.length = 0;
  await otra.storage().readRecord(dos.content, 'dos', 'content');
  expect(m.sueltas).toEqual([]);
  // Y la pestaña que no eliminó no devuelve al equipo lo que tenía apuntado.
  await otra.closeAndDrain();
  await una.closeAndDrain();

  const nueva = await m.abrir();
  m.sueltas.length = 0;
  expect(await nueva.storage().catalog()).toHaveLength(2);
  await expect(nueva.storage().readRecord(uno.content, 'uno', 'content')).rejects.toMatchObject({
    check: 'get_404',
  });
  expect(m.sueltas).toHaveLength(1);
  await nueva.storage().readRecord(dos.content, 'dos', 'content');
  expect(m.sueltas).toHaveLength(1);
  await nueva.closeAndDrain();
});

test('si el servidor devuelve source_retained se propaga, y un valor inválido se rechaza', async () => {
  const m = montaje();
  const vault = await m.abrir();
  const repo = vault.storage();
  const uno = await publicar(repo, 'uno', 'x');
  const dos = await publicar(repo, 'dos', 'y');
  const v1 = await repo.erasureVersion();
  await repo.catalog();
  m.h.setEraseAnswer(() =>
    Response.json({
      version: v1.version + 1,
      commits: [{ event_id: '$pqe_99', vault_id: vault.vaultId, seq: 99, payload: {} }],
      records: 1,
      blobs: 0,
      source_retained: 3,
    }),
  );
  const res = await repo.erase(v1, {
    objects: [{ object: uno.object, parents: [uno.index], metadata: '{"kind":"prueba"}' }],
    contents: [await repo.erasable(uno.object, uno.pointer)],
    source: [{ kind: 'file', id: 'f1' }],
  });
  expect(res).toEqual({ version: v1.version + 1, sourceRetained: 3 });

  m.h.setEraseAnswer(() =>
    Response.json({
      version: v1.version + 2,
      commits: [{ event_id: '$pqe_100', vault_id: vault.vaultId, seq: 100, payload: {} }],
      records: 1,
      blobs: 0,
      source_retained: -1,
    }),
  );
  await expect(borrar(repo, dos)).rejects.toMatchObject({
    reason: 'unavailable',
    check: 'erase_answer',
  });
  await vault.closeAndDrain();
});
