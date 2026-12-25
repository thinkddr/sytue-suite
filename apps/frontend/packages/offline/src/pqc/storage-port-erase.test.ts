/* SPDX-License-Identifier: Apache-2.0 */
/**
 * EL PUENTE POR EL QUE EL MAIL DE LA WEB BORRA DE VERDAD.
 *
 * El núcleo de Mail (Wasm) decide qué mensajes se eliminan; estas dos operaciones del
 * puerto son lo único con lo que puede borrar. Se comprueba lo que contesta a cada caso —el
 * núcleo decide con eso— y lo que se niega a pedir. Y al leer, qué se da por perdido.
 */
import { expect, test } from 'bun:test';
import { encryptedStorageMemory } from '../encrypted-storage-fixture.js';
import { StorageErasable } from '../matrix/storage-erasure.js';
import type { StorageRepository } from '../matrix/storage-repository.js';
import {
  createStorageRecord,
  encodeStorageJSON,
  type StorageContentPointer,
} from '../matrix/storage.js';
import { storageWriteFixture } from '../matrix/storage-write-fixture.js';
import type { MatrixReference } from '../matrix/types.js';
import { createHarness, createMockCore } from '../vault/pq-vault-fixture.js';
import { PqVault } from '../vault/pq-vault.js';
import { decodeHostObject, encodeHostJSON } from './host-codec.js';
import type { PqcRuntime } from './runtime.js';
import { PqcStoragePort } from './storage-port.js';

const text = new TextEncoder(),
  room = '!private:matrix.test',
  lapida = '{"kind":"org.sytue.mail.message.v1"}';

type Method =
  | 'storage.erase.version'
  | 'storage.erase.objects'
  | 'storage.record.read'
  | 'storage.file.info'
  | 'storage.file.download'
  | 'storage.file.read';
function puente(repository: StorageRepository) {
  const port = new PqcStoragePort(
    repository,
    {} as ConstructorParameters<typeof PqcStoragePort>[1],
    () => 'f'.repeat(64),
  );
  const bytes = (method: Method, input: unknown) =>
    port.handlers[method]!(encodeHostJSON(input), {
      scope: repository.scope,
      signal: new AbortController().signal,
      assertOpen: () => {},
    });
  const llamar = async (method: Method, input: unknown) =>
    decodeHostObject(await bytes(method, input), () => {
      throw new Error('respuesta');
    });
  return Object.assign(llamar, { bytes });
}

/** La bóveda de Mail como la ve el núcleo: un objeto con una revisión por contenido. */
function buzon() {
  const f = storageWriteFixture(
      { tenant: 'acme', subject: 'person', product: 'mail' },
      { room_id: room, device_id: 'DEVICE' },
    ),
    repo = f.repository(undefined, [room]);
  let n = 0;
  /** Publica una revisión de `object`: un registro, o un fichero si son bytes. */
  const publicar = async (
    object: string,
    content: string | Uint8Array<ArrayBuffer> | null,
    parents: MatrixReference[] = [],
  ) => {
    const revision = 'r' + ++n;
    let pointer: StorageContentPointer | undefined;
    if (typeof content === 'string')
      pointer = {
        kind: 'record',
        revision_id: revision,
        reference: await repo.putRecord(
          revision + '_tx',
          createStorageRecord(
            repo.scope,
            object,
            revision,
            'content',
            text.encode(JSON.stringify({ content })),
          ),
        ),
      };
    else if (content)
      pointer = {
        kind: 'file',
        revision_id: revision,
        reference: await repo.uploads({ room_id: room, device_id: 'DEVICE' }).upload(
          'job' + revision,
          {
            object_id: object,
            revision_id: revision,
            size_bytes: content.length,
            metadata: encodeStorageJSON(text.encode('{}')),
          },
          new Blob([content]),
        ),
      };
    const index = await repo.putObject(revision + '_index', object, revision + '_index', {
      kind: 'org.sytue.object.v1',
      state: pointer ? 'live' : 'deleted',
      metadata: encodeStorageJSON(text.encode(lapida)),
      ...(pointer ? { content: pointer } : {}),
      ...(parents.length > 0 ? { parents } : {}),
    });
    return { index: index.reference, pointer: pointer! };
  };
  return { f, repo, publicar, llamar: puente(repo) };
}

test('se van todas las revisiones de un mensaje y su original con adjuntos, y nada más', async () => {
  const { f, repo, publicar, llamar } = buzon(),
    uno = await publicar('mensaje', 'recibido'),
    dos = await publicar('mensaje', 'leído', [uno.index]),
    // Un original grande: 17 trozos, más de una página, así que lleva registros de página.
    mime = await publicar('mime', new Uint8Array(16 * (8 << 20) + 5)),
    vivo = await publicar('otro', 'se queda');
  const { version } = await llamar('storage.erase.version', {});
  const salida = await llamar('storage.erase.objects', {
    version,
    objects: [
      {
        object: 'mensaje',
        parents: [dos.index],
        metadata: lapida,
        contents: [uno.pointer, dos.pointer],
      },
      { object: 'mime', parents: [mime.index], metadata: lapida, contents: [mime.pointer] },
    ],
  });

  expect(salida).toEqual({ version: Number(version) + 1 });
  expect(f.erases).toHaveLength(1);
  expect(f.erases[0]!.commits.map(({ record }) => record.object_id)).toEqual(['mensaje', 'mime']);
  expect(f.erases[0]!.blobs).toHaveLength(17);
  expect(f.blobs.size).toBe(0);
  expect([...f.records.values()].filter((record) => record.role !== 'index')).toHaveLength(1);
  expect((await repo.readRecord(vivo.pointer.reference, 'otro', 'content')).object_id).toBe('otro');
  expect(
    (await repo.catalog())
      .map((head) => [head.object_id, head.commit.state])
      .sort(([a], [b]) => (a! < b! ? -1 : 1)),
  ).toEqual([
    ['mensaje', 'deleted'],
    ['mime', 'deleted'],
    ['otro', 'live'],
  ]);
  // La versión que devuelve vale para la llamada siguiente.
  expect(await llamar('storage.erase.version', {})).toEqual(salida);
}, 180_000);

test('solo limpieza: el contenido de algo ya eliminado se va sin publicar nada', async () => {
  const { f, publicar, llamar } = buzon(),
    viejo = await publicar('mensaje', 'de una versión anterior');
  await publicar('mensaje', null, [viejo.index]);
  const { version } = await llamar('storage.erase.version', {}),
    limpiar = {
      version,
      // Go escribe `null` por una lista vacía.
      objects: [{ object: 'mensaje', parents: null, metadata: '', contents: [viejo.pointer] }],
    };
  const salida = await llamar('storage.erase.objects', limpiar);
  expect(f.erases).toMatchObject([
    { commits: [], records: [viejo.pointer.reference.event_id], blobs: [] },
  ]);
  // Otra vez: lo que ya no está en el servidor se salta, y sin nada que pedir no se pide nada.
  expect(await llamar('storage.erase.objects', { ...limpiar, ...salida })).toEqual(salida);
  expect(f.erases).toHaveLength(1);
});

test('correo nuevo mientras tanto: contesta «cambió» y no borra nada', async () => {
  const { f, publicar, llamar } = buzon(),
    uno = await publicar('mensaje', 'x'),
    { version } = await llamar('storage.erase.version', {}),
    objects = [
      { object: 'mensaje', parents: [uno.index], metadata: lapida, contents: [uno.pointer] },
    ];
  await publicar('nuevo', 'acaba de llegar');
  expect(await llamar('storage.erase.objects', { version, objects })).toEqual({
    version: 0,
    error: 'changed',
  });
  expect(f.erases).toEqual([]);
  // Con la versión nueva, sí.
  const ahora = await llamar('storage.erase.version', {});
  expect(await llamar('storage.erase.objects', { ...ahora, objects })).not.toHaveProperty('error');
});

test('lo que no se entiende se rechaza entero, sin pedir nada', async () => {
  const { f, publicar, llamar } = buzon(),
    uno = await publicar('mensaje', 'x'),
    otro = await publicar('otro', 'y'),
    { version } = await llamar('storage.erase.version', {}),
    bueno = { object: 'mensaje', parents: [uno.index], metadata: lapida, contents: [uno.pointer] };
  for (const [caso, entrada] of Object.entries({
    'el contenido de otro objeto': {
      version,
      objects: [{ ...bueno, contents: [uno.pointer, otro.pointer] }],
    },
    'un commit de índice': {
      version,
      objects: [
        {
          ...bueno,
          contents: [
            {
              kind: 'record',
              revision_id: uno.pointer.revision_id + '_index',
              reference: uno.index,
            },
          ],
        },
      ],
    },
    'el mismo objeto dos veces': { version, objects: [bueno, bueno] },
    'marca sin cabezas': { version, objects: [{ ...bueno, parents: [] }] },
    'cabezas sin marca': { version, objects: [{ ...bueno, metadata: '' }] },
    'sin contenidos': { version, objects: [{ ...bueno, contents: undefined }] },
    'sin versión': { objects: [bueno] },
    'más de lo que cabe': {
      version,
      objects: Array.from({ length: 501 }, (_, i) => ({ ...bueno, object: 'o' + i, contents: [] })),
    },
  }))
    await expect(llamar('storage.erase.objects', entrada), caso).rejects.toThrow();
  expect(f.erases).toEqual([]);
});

test('sobre Matrix, que no sabe borrar, los dos dicen que no está disponible', async () => {
  const f = storageWriteFixture(),
    llamar = puente(f.repository());
  for (const method of ['storage.erase.version', 'storage.erase.objects'] as const)
    expect(await llamar(method, { version: 1, objects: [] })).toEqual({
      version: 0,
      error: 'erase_unavailable',
    });
});

// El núcleo aparta lo que contesta `unreadable`, así que tiene que ser solo lo que no se va a
// poder leer nunca. Visto en rojo (2026-12-24), sin `reading`: los cinco casos rechazados sin
// más, y el correo entero sin abrir por uno solo.
test('leer: lo perdido y lo estropeado se dice, y no poder leer ahora no lo es', async () => {
  const { f, repo, publicar, llamar } = buzon(),
    registro = await publicar('mensaje', 'x'),
    fichero = await publicar('mime', new Uint8Array(1000).fill(7)),
    leer = {
      reference: registro.pointer.reference,
      object: 'mensaje',
      role: 'content',
    },
    bajar = {
      reference: fichero.pointer.reference,
      object: 'mime',
      revision: fichero.pointer.revision_id,
    },
    ilegible = { error: 'unreadable' };
  expect(await llamar('storage.record.read', leer)).toMatchObject({ object_id: 'mensaje' });
  // Un bloque del original: ninguno es `unreadable`, y sin red se rechaza.
  const { stream } = await llamar('storage.file.download', bajar),
    trozo = { stream, offset: 0, length: 1000 };
  expect(await llamar.bytes('storage.file.read', trozo)).toEqual(new Uint8Array(1000).fill(7));
  f.hooks.read = () => Promise.reject(new Error('sin red'));
  await expect(llamar.bytes('storage.file.read', trozo)).rejects.toThrow('sin red');
  f.hooks.read = () => Promise.reject(Object.assign(new Error('no está'), { status: 404 }));
  expect(await llamar.bytes('storage.file.read', trozo)).toEqual(new Uint8Array());

  // Lo guardado no es de quien dice ser.
  const evento = registro.pointer.reference.event_id,
    bueno = f.records.get(evento)!;
  f.records.set(evento, { ...bueno, object_id: 'otro' });
  expect(await llamar('storage.record.read', leer)).toEqual(ilegible);
  // El servidor ya no lo tiene.
  f.lose(evento);
  expect(await llamar('storage.record.read', leer)).toEqual(ilegible);
  f.lose(fichero.pointer.reference.event_id);
  expect(await llamar('storage.file.info', bajar)).toEqual(ilegible);
  expect(await llamar('storage.file.download', bajar)).toEqual(ilegible);
  // Lo que falla es el camino.
  const lector = repo.readRecord.bind(repo);
  repo.readRecord = () => Promise.reject(new TypeError('Failed to fetch'));
  await expect(llamar('storage.record.read', leer)).rejects.toThrow('Failed to fetch');
  repo.readRecord = lector;
});

/** La bóveda de verdad contra un servicio de mentira: lo que contesta a `POST …/erase`. */
async function conServicio() {
  const h = createHarness(),
    core = {
      ...createMockCore(),
      close: () => {},
      closeAndDrain: () => Promise.resolve(),
    } as unknown as PqcRuntime,
    vault = await PqVault.open({
      actor: 'user-1',
      tenant: 'acme',
      product: 'drive',
      basePath: '/drive',
      fetchImpl: h.fetchImpl,
      bridge: h.bridge,
      createCore: () => core,
      offlinePort: encryptedStorageMemory().port,
      registerSigningKey: false,
    }),
    repo = vault.storage(),
    reference = await repo.putRecord(
      'tx',
      createStorageRecord(repo.scope, 'mensaje', 'r', 'content', text.encode('{"a":1}')),
    ),
    pointer: StorageContentPointer = { kind: 'record', revision_id: 'r', reference },
    { reference: index } = await repo.putObject('index', 'mensaje', 'index', {
      kind: 'org.sytue.object.v1',
      state: 'live',
      metadata: encodeStorageJSON(text.encode(lapida)),
      content: pointer,
    }),
    llamar = puente(repo);
  return {
    h,
    vault,
    borrar: async () => {
      const { version } = await llamar('storage.erase.version', {});
      await repo.catalog();
      return llamar('storage.erase.objects', {
        version,
        objects: [{ object: 'mensaje', parents: [index], metadata: lapida, contents: [pointer] }],
      });
    },
  };
}

test('un servidor anterior al borrado: no está disponible y no se tocó nada', async () => {
  for (const status of [404, 405]) {
    const { h, vault, borrar } = await conServicio();
    h.setEraseAnswer(() => new Response(null, { status }));
    expect(await borrar()).toEqual({ version: 0, error: 'erase_unavailable' });
    await vault.closeAndDrain();
  }
});

test('la retención legal y una copia en curso se rechazan, con el texto del servidor', async () => {
  const { h, vault, borrar } = await conServicio();
  for (const [code, reason, message] of [
    ['legal_hold', 'held', 'Está en retención legal.'],
    ['pq_vault_copy_in_progress', 'copy', 'pq_vault_copy'],
  ]) {
    h.setEraseAnswer(() =>
      Response.json({ error: { code, message: 'Está en retención legal.' } }, { status: 409 }),
    );
    await expect(borrar()).rejects.toMatchObject({ reason, message });
  }
  // Un servicio que no puede ahora no es un servicio anterior.
  h.setEraseAnswer(() => new Response(null, { status: 503 }));
  await expect(borrar()).rejects.toMatchObject({ reason: 'unavailable', check: 'erase_503' });
  await vault.closeAndDrain();
});

// Lo que no cabe en una petición: el commit y las raíces van en la primera.
const muchos = () =>
  Array.from(
    { length: 3 },
    (_, i) =>
      new StorageErasable(
        ['$raiz' + i, ...Array.from({ length: 7000 }, (_, j) => `$parte${i}_${j}`)],
        Array.from({ length: 15_000 }, (_, j) => `trozo${i}_${j}`),
      ),
  );

test('lo que no cabe en una petición sigue en otras, con las raíces en la primera', async () => {
  const { f, repo, publicar } = buzon(),
    { index } = await publicar('mensaje', 'x');
  let peticiones = 0;
  f.hooks.erase = async () => {
    // Llega correo antes de la segunda y de la tercera: el resto se repite, no se deja.
    if (++peticiones === 2 || peticiones === 4) await publicar('nuevo' + peticiones, 'y');
  };
  const { version } = await repo.erase(await repo.erasureVersion(), {
    objects: [{ object: 'mensaje', parents: [index], metadata: lapida }],
    contents: muchos(),
  });
  expect(f.erases).toHaveLength(3);
  expect(f.erases[0]!.commits).toHaveLength(1);
  expect(f.erases[0]!.records.slice(0, 3)).toEqual(['$raiz0', '$raiz1', '$raiz2']);
  expect(new Set(f.erases.flatMap((e) => e.records)).size).toBe(21_003);
  expect(new Set(f.erases.flatMap((e) => e.blobs)).size).toBe(45_000);
  expect(await repo.erasureVersion()).toEqual({ version });
});

test('si el resto no llega, lo eliminado ya lo está y no se da por fallido', async () => {
  const { f, repo, publicar } = buzon(),
    { index } = await publicar('mensaje', 'x');
  let peticiones = 0;
  f.hooks.erase = async () => {
    // Siempre hay alguien escribiendo: se rinde tras tres reintentos.
    if (++peticiones > 1) await publicar('nuevo' + peticiones, 'y');
  };
  await repo.erase(await repo.erasureVersion(), {
    objects: [{ object: 'mensaje', parents: [index], metadata: lapida }],
    contents: muchos(),
  });
  expect(f.erases).toHaveLength(1);
  expect(peticiones).toBe(5);
  expect((await repo.catalog()).find((head) => head.object_id === 'mensaje')!.commit.state).toBe(
    'deleted',
  );
});
