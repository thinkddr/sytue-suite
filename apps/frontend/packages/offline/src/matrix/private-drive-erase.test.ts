/* SPDX-License-Identifier: Apache-2.0 */
/**
 * ELIMINAR DEFINITIVAMENTE EN LA BÓVEDA DE DRIVE.
 *
 * Con la bóveda, «Eliminar definitivamente» no estaba: el contenido se quedaba en el
 * servidor para siempre. Ahora se borra de verdad, así que casi todo aquí comprueba lo
 * contrario: qué NO se borra. El servidor de la prueba lanza si le piden un commit de
 * índice, y lo que sigue vivo se descarga entero después, no solo se lista.
 */
import { expect, test } from 'bun:test';
import { privateDriveWriteFixture, bytes, epoch, room } from './private-drive-fixture.js';
import {
  driveBodyKind,
  driveItemKind,
  driveObject,
  json,
  type DriveBodyPointer,
} from './private-drive-codec.js';
import type { PrivateDriveRepository } from './private-drive.js';
import {
  createStorageRecord,
  encodeStorageJSON,
  storageJSONBytes,
  StorageRecordError,
  type StorageRecord,
} from './storage.js';

type Drive = PrivateDriveRepository;
const blob = (text: string) => new Blob([bytes(text)]);

async function fixture() {
  const f = await privateDriveWriteFixture(),
    device = { room_id: room, device_id: 'DEVICE' };
  const open = async () => {
    const drive = f.open(device, [room]);
    await drive.initialize(f.state);
    return drive;
  };
  const drive = await open();
  return {
    f,
    drive,
    open,
    close: async () => {
      await drive.close();
      await f.close();
    },
  };
}
async function content(drive: Drive, id: string, version?: number): Promise<string> {
  const chunks: Uint8Array[] = [];
  const sink = {
    write: (chunk: Uint8Array) => {
      chunks.push(chunk.slice());
      return Promise.resolve();
    },
    commit: () => Promise.resolve(),
    abort: () => Promise.resolve(),
  };
  if (version) await drive.downloadVersion(id, version, sink);
  else await drive.download(id, sink);
  return new TextDecoder().decode(Buffer.concat(chunks));
}
const upload = async (drive: Drive, folder: string, name: string, text: string) =>
  (await drive.upload(folder, name, 'text/plain', blob(text))).id as string;
const folder = async (drive: Drive, parent: string, name: string) =>
  (await drive.createFolder(parent, name)).id as string;

type F = Awaited<ReturnType<typeof fixture>>['f'];
const payload = (record: StorageRecord) => json(storageJSONBytes(record.payload));
/** Los registros que no son de índice de un elemento y de sus cuerpos. */
async function stored(f: F, kind: 'file' | 'folder' | 'version', id: string): Promise<string[]> {
  const objects = await Promise.all(
    [kind, kind + '_binary', kind + '_metadata'].map((name) => driveObject(name, id)),
  );
  return [...f.records]
    .filter(([, record]) => record.role !== 'index' && objects.includes(record.object_id))
    .map(([event]) => event);
}
/** El puntero al fichero de la revisión vigente de `id`, como el que escribe una copia. */
async function bodyOf(f: F, id: string): Promise<DriveBodyPointer> {
  const object = await driveObject('file', id),
    last = [...f.records.values()].findLast(
      (record) => record.object_id === object && record.role === 'content',
    )!,
    { object_id, reference } = payload(last).binary as DriveBodyPointer;
  return { object_id, reference, origin: { kind: 'file', id, epoch: '' } };
}
/** Una copia como la de las apps nativas: otra fila que cita el MISMO fichero cifrado. */
async function copy(f: F, drive: Drive, id: string, as: string, checksum = true): Promise<void> {
  const { size_bytes, checksum: sum } = await drive.file(id);
  await f.addFileRow(
    as,
    {
      id: as,
      folder_id: 'root',
      name: as + '.txt',
      size_bytes,
      version: 1,
      content_type: 'text/plain',
      updated_at: '2026-12-01T00:00:00Z',
      ...(checksum ? { checksum: sum } : {}),
    },
    await bodyOf(f, id),
  );
  await drive.refresh();
}
/**
 * Otro equipo publica otra vez la primera revisión de `id` (viva) encima de `parent`: lo
 * que hace una restauración, o un cambio que ya iba en vuelo. Sin pasar por su cola, que en
 * el doble es la misma que la de quien está eliminando.
 */
async function publishLive(
  f: F,
  id: string,
  parent: 'first' | 'last',
  event: string,
  kind: 'file' | 'version' = 'file',
) {
  const object = await driveObject(kind, id),
    indexes = f.entries().filter((e) => e.record.object_id === object && e.record.role === 'index'),
    base = indexes.at(parent === 'first' ? 0 : -1)!;
  f.seed({
    reference: { room_id: room, event_id: event },
    record: createStorageRecord(
      base.record.scope,
      object,
      event.slice(1),
      'index',
      bytes(JSON.stringify({ ...payload(indexes[0]!.record), parents: [base.reference] })),
      [base.reference.event_id],
    ),
  });
}
/** Otro equipo elimina `id` del todo, sin pasar por la cola de esta prueba. */
async function eraseElsewhere(f: F, kind: 'file' | 'folder', id: string): Promise<void> {
  const object = await driveObject(kind, id),
    base = f.entries().findLast((e) => e.record.object_id === object && e.record.role === 'index')!;
  f.seed({
    reference: { room_id: room, event_id: '$eliminado' },
    record: createStorageRecord(
      base.record.scope,
      object,
      'eliminado',
      'index',
      bytes(
        JSON.stringify({
          kind: 'org.sytue.object.v1',
          state: 'deleted',
          metadata: encodeStorageJSON(
            bytes(
              JSON.stringify({
                kind: driveItemKind,
                source_kind: kind,
                source_id: id,
                raw_sha256: '0'.repeat(64),
              }),
            ),
          ),
          parents: [base.reference],
        }),
      ),
      [base.reference.event_id],
    ),
  });
}
const listed = async (drive: Drive) =>
  (await drive.children('root')).files.map((file) => file.id).filter((id) => id !== 'file');
const trashed = async (drive: Drive) => (await drive.trash()).map((entry) => entry.row.id);

test('eliminar un fichero borra sus registros y sus trozos, y el catálogo sigue abriendo', async () => {
  const x = await fixture(),
    { f, drive } = x;
  const kept = await upload(drive, 'root', 'Se queda.txt', 'sigo aquí'),
    before = f.blobs.size,
    id = await upload(drive, 'root', 'Fuera.txt', 'uno');
  await drive.upload('root', 'Fuera.txt', 'text/plain', blob('dos'));
  expect(f.blobs.size).toBe(before + 2);
  await drive.delete('file', id);

  expect(await drive.purge([{ kind: 'file', id }])).toEqual({ erased: 1, failed: 0 });

  expect(await stored(f, 'file', id)).toEqual([]);
  expect(f.blobs.size).toBe(before);
  expect(f.erases).toHaveLength(1);
  // Lo borrado se olvida también en el equipo: exactamente eso.
  expect(f.forgotten.sort()).toEqual([...f.erases[0]!.records].sort());
  expect(await trashed(drive)).toEqual([]);
  expect(await listed(drive)).toEqual([kept]);
  // El historial entero, desde cero, en otro equipo.
  const other = await x.open();
  expect(await content(other, kept)).toBe('sigo aquí');
  await expect(other.file(id)).rejects.toMatchObject({ reason: 'not_found' });
  await other.close();
  await x.close();
});

test('el commit de lo eliminado no lleva el nombre ni nada de lo que era', async () => {
  const x = await fixture(),
    { f, drive } = x,
    id = await upload(drive, 'root', 'Despido de Marta.txt', 'x');
  await drive.delete('file', id);
  await drive.purge([{ kind: 'file', id }]);
  const vacia = 'e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855',
    commits = f.erases[0]!.commits.map(({ record }) => payload(record));
  expect(commits.map(({ state, content: found }) => [state, found])).toEqual([
    ['deleted', undefined],
    ['deleted', undefined],
  ]);
  // El fichero, y el objeto aparte que era su contenido.
  expect(commits.map((commit) => json(storageJSONBytes(commit.metadata)))).toEqual([
    { kind: driveItemKind, source_kind: 'file', source_id: id, raw_sha256: vacia },
    {
      kind: driveBodyKind,
      source_kind: 'file',
      source_id: id,
      purpose: 'binary',
      sha256: vacia,
    },
  ]);
  await x.close();
});

test.each([true, false])(
  'una copia viva del fichero eliminado se abre entera; al eliminarla después, ahora sí se van los trozos (con suma: %p)',
  async (checksum) => {
    const x = await fixture(),
      { f, drive } = x,
      before = f.blobs.size,
      id = await upload(drive, 'root', 'Original.txt', 'compartido');
    await copy(f, drive, id, 'copia', checksum);
    await drive.delete('file', id);
    await drive.purge([{ kind: 'file', id }]);

    expect(f.erases[0]!.blobs).toEqual([]);
    expect(f.blobs.size).toBe(before + 1);
    const other = await x.open();
    expect(await content(other, 'copia')).toBe('compartido');
    await other.close();

    await drive.delete('file', 'copia');
    await drive.purge([{ kind: 'file', id: 'copia' }]);
    expect(f.blobs.size).toBe(before);
    expect(await stored(f, 'file', id)).toEqual([]);
    expect(await stored(f, 'file', 'copia')).toEqual([]);
    await x.close();
  },
);

test('lo que usa algo que sigue en la papelera también se conserva', async () => {
  const x = await fixture(),
    { f, drive } = x,
    id = await upload(drive, 'root', 'Original.txt', 'compartido');
  await copy(f, drive, id, 'copia');
  await drive.delete('file', id);
  await drive.delete('file', 'copia');
  await drive.purge([{ kind: 'file', id }]);
  await drive.restore('file', 'copia');
  expect(await content(drive, 'copia')).toBe('compartido');
  await x.close();
});

test('el original y su copia, eliminados a la vez, no dejan nada', async () => {
  const x = await fixture(),
    { f, drive } = x,
    before = f.blobs.size,
    id = await upload(drive, 'root', 'Original.txt', 'compartido');
  await copy(f, drive, id, 'copia');
  await drive.delete('file', id);
  await drive.delete('file', 'copia');
  expect(
    await drive.purge([
      { kind: 'file', id: 'copia' },
      { kind: 'file', id },
    ]),
  ).toEqual({ erased: 2, failed: 0 });
  expect(f.erases).toHaveLength(1);
  expect(f.blobs.size).toBe(before);
  await x.close();
});

test('la copia de una versión ANTIGUA conserva el contenido entero; al eliminarla se va todo', async () => {
  const x = await fixture(),
    { f, drive } = x,
    before = f.blobs.size,
    id = await upload(drive, 'root', 'Original.txt', 'primera');
  await copy(f, drive, id, 'copia');
  await drive.upload('root', 'Original.txt', 'text/plain', blob('segunda'));
  await drive.delete('file', id);
  await drive.purge([{ kind: 'file', id }]);
  expect(await content(drive, 'copia')).toBe('primera');
  // Como en las nativas: un contenido que sigue vivo se puede leer en todas sus revisiones.
  expect(f.erases[0]!.blobs).toEqual([]);
  expect(f.erases[0]!.commits).toHaveLength(1);
  await drive.delete('file', 'copia');
  await drive.purge([{ kind: 'file', id: 'copia' }]);
  expect(f.blobs.size).toBe(before);
  await x.close();
});

test('si la copia ya no usa ese contenido pero una versión suya sí, tampoco se borra', async () => {
  const x = await fixture(),
    { f, drive } = x,
    id = await upload(drive, 'root', 'Original.txt', 'primera');
  await copy(f, drive, id, 'copia');
  await drive.upload('root', 'copia.txt', 'text/plain', blob('cambiada'));
  await drive.delete('file', id);
  await drive.purge([{ kind: 'file', id }]);
  expect(await content(drive, 'copia')).toBe('cambiada');
  expect(await content(drive, 'copia', 1)).toBe('primera');
  await x.close();
});

test('un fichero con una versión anterior restaurada se elimina entero y una sola vez', async () => {
  const x = await fixture(),
    { f, drive } = x,
    before = f.blobs.size,
    id = await upload(drive, 'root', 'V.txt', 'A');
  await drive.upload('root', 'V.txt', 'text/plain', blob('B'));
  await drive.restoreVersion(id, 1);
  await drive.delete('file', id);
  await drive.purge([{ kind: 'file', id }]);
  expect(f.blobs.size).toBe(before);
  expect(new Set(f.erases[0]!.records).size).toBe(f.erases[0]!.records.length);
  expect(await stored(f, 'file', id)).toEqual([]);
  await x.close();
});

test('las versiones importadas se van con su fichero, y la fuente congelada las nombra', async () => {
  const x = await fixture(),
    { f, drive } = x,
    id = await upload(drive, 'root', 'Molde.txt', 'viejo'),
    pointer = await bodyOf(f, id),
    row = { size_bytes: 5, content_type: 'text/plain', updated_at: '2026-01-01T00:00:00Z' };
  await f.addFolder('vieja', 'root', 'Vieja', epoch);
  await f.addFileRow(
    'importado',
    { ...row, id: 'importado', folder_id: 'vieja', name: 'Importado.txt', version: 2 },
    pointer,
    epoch,
  );
  await f.addVersion('v1', { ...row, id: 'v1', file_id: 'importado', version: 1 }, pointer);
  await drive.refresh();
  expect((await drive.versions('importado')).versions).toHaveLength(2);
  await drive.delete('folder', 'vieja');
  await drive.purge([{ kind: 'folder', id: 'vieja' }]);
  expect(await stored(f, 'file', 'importado')).toEqual([]);
  expect(await stored(f, 'version', 'v1')).toEqual([]);
  // Solo lo importado está en la copia que congeló el servidor (`v1` del doble no lo es).
  expect(f.erases[0]!.source).toEqual([
    { kind: 'file', id: 'importado' },
    { kind: 'folder', id: 'vieja' },
  ]);
  expect(await content(drive, id)).toBe('viejo');
  await x.close();
});

test('una carpeta se lleva todo lo que cuelga de ella, y nada más', async () => {
  const x = await fixture(),
    { f, drive } = x,
    kept = await upload(drive, 'root', 'Fuera de la carpeta.txt', 'intacto'),
    before = f.blobs.size,
    top = await folder(drive, 'root', 'Proyecto'),
    sub = await folder(drive, top, 'Actas'),
    deep = await folder(drive, sub, '2026'),
    ids = [
      await upload(drive, top, 'a.txt', 'a'),
      await upload(drive, sub, 'b.txt', 'b'),
      await upload(drive, deep, 'c.txt', 'c'),
      await upload(drive, deep, 'd.txt', 'd'),
    ];
  // Uno ya estaba en la papelera por su cuenta: dentro de la carpeta, se va con ella.
  await drive.delete('file', ids[3]!);
  await drive.delete('folder', top);
  expect(await trashed(drive)).toEqual([top]);
  expect(await drive.purge([{ kind: 'folder', id: top }])).toEqual({ erased: 1, failed: 0 });
  for (const id of ids) expect(await stored(f, 'file', id)).toEqual([]);
  for (const id of [top, sub, deep]) expect(await stored(f, 'folder', id)).toEqual([]);
  // Tres carpetas, y cuatro ficheros con su contenido.
  expect(f.erases[0]!.commits).toHaveLength(11);
  expect(f.blobs.size).toBe(before);
  expect(await content(drive, kept)).toBe('intacto');
  await x.close();
});

test('un fichero de varios trozos y con páginas se borra entero', async () => {
  const x = await fixture(),
    { f, drive } = x,
    before = f.blobs.size,
    // 17 trozos de 8 MiB: más de una página de 16, así que hay registros de página.
    id = (
      await drive.upload(
        'root',
        'Grande.bin',
        'application/octet-stream',
        new Blob([new Uint8Array(16 * (8 << 20) + 5)]),
      )
    ).id as string,
    manifests = [...f.records.values()].filter((record) => record.role === 'manifest').length;
  expect(manifests).toBeGreaterThan(2);
  await drive.delete('file', id);
  await drive.purge([{ kind: 'file', id }]);
  expect(f.erases[0]!.blobs).toHaveLength(17);
  expect(f.blobs.size).toBe(before);
  expect([...f.records.values()].filter((record) => record.role === 'manifest')).toEqual([]);
  await x.close();
}, 180_000);

test('si alguien publica entre la carga y el borrado, se vuelve a decidir: la copia nueva se conserva', async () => {
  const x = await fixture(),
    { f, drive } = x,
    id = await upload(drive, 'root', 'Original.txt', 'compartido');
  await drive.delete('file', id);
  const pointer = await bodyOf(f, id);
  let other = 1;
  f.hooks.erase = async () => {
    if (other-- > 0)
      await f.addFileRow(
        'copia',
        {
          id: 'copia',
          folder_id: 'root',
          name: 'copia.txt',
          size_bytes: 10,
          version: 1,
          content_type: 'text/plain',
          updated_at: '2026-12-01T00:00:00Z',
        },
        pointer,
      );
  };
  await drive.purge([{ kind: 'file', id }]);
  expect(f.erases).toHaveLength(1);
  expect(f.erases[0]!.blobs).toEqual([]);
  expect(await content(drive, 'copia')).toBe('compartido');
  await x.close();
});

test('si no deja de cambiar, se rinde tras tres reintentos sin haber borrado nada', async () => {
  const x = await fixture(),
    { f, drive } = x,
    id = await upload(drive, 'root', 'Original.txt', 'x');
  await drive.delete('file', id);
  let tries = 0;
  f.hooks.erase = () => f.addFolder('otra' + ++tries, 'root', 'Otra ' + tries);
  await expect(drive.purge([{ kind: 'file', id }])).rejects.toMatchObject({ reason: 'changed' });
  expect(tries).toBe(4);
  expect(f.erases).toEqual([]);
  await drive.restore('file', id);
  expect(await content(drive, id)).toBe('x');
  await x.close();
});

test('si a la vez se restaura en otro equipo, no se elimina', async () => {
  const x = await fixture(),
    { f, drive } = x,
    id = await upload(drive, 'root', 'Original.txt', 'sigo vivo'),
    gone = await upload(drive, 'root', 'Otro.txt', 'este no');
  await drive.delete('file', id);
  await drive.delete('file', gone);
  let once = false;
  f.hooks.erase = async () => {
    if (once) return;
    once = true;
    await publishLive(f, id, 'last', '$restaurado');
  };
  // Lo que ya no está en la papelera se cuenta como no eliminado; lo demás sigue.
  expect(
    await drive.purge([
      { kind: 'file', id },
      { kind: 'file', id: gone },
    ]),
  ).toEqual({ erased: 1, failed: 1 });
  expect(await content(drive, id)).toBe('sigo vivo');
  await expect(drive.purge([{ kind: 'file', id }])).rejects.toMatchObject({ reason: 'not_found' });
  expect(await content(drive, id)).toBe('sigo vivo');
  await x.close();
});

test('una respuesta perdida no repite el borrado ni lo da por fallido', async () => {
  const x = await fixture(),
    { f, drive } = x,
    id = await upload(drive, 'root', 'Original.txt', 'x');
  await drive.delete('file', id);
  f.hooks.eraseAck = () => Promise.reject(new TypeError('Failed to fetch'));
  expect(await drive.purge([{ kind: 'file', id }])).toEqual({ erased: 1, failed: 0 });
  expect(f.erases).toHaveLength(1);
  expect(f.forgotten.sort()).toEqual([...f.erases[0]!.records].sort());
  await x.close();
});

test('si el borrado no llegó, se dice y el fichero sigue en la papelera', async () => {
  const x = await fixture(),
    { f, drive } = x,
    id = await upload(drive, 'root', 'Original.txt', 'x');
  await drive.delete('file', id);
  f.hooks.erase = () => Promise.reject(new TypeError('Failed to fetch'));
  await expect(drive.purge([{ kind: 'file', id }])).rejects.toThrow('Failed to fetch');
  expect(await trashed(drive)).toEqual([id]);
  await x.close();
});

test('lo que está vivo o es la raíz no se elimina, tampoco si otro equipo lo sacó a la vez', async () => {
  const x = await fixture(),
    { f, drive } = x,
    id = await upload(drive, 'root', 'Vivo.txt', 'x'),
    split = await upload(drive, 'root', 'Dos.txt', 'y');
  await expect(drive.purge([{ kind: 'file', id }])).rejects.toMatchObject({ reason: 'not_found' });
  await expect(drive.purge([{ kind: 'folder', id: 'root' }])).rejects.toMatchObject({
    reason: 'immutable_root',
  });
  // Otro equipo lo cambió a la vez que este lo mandaba a la papelera.
  await drive.delete('file', split);
  await publishLive(f, split, 'first', '$rama');
  await expect(drive.purge([{ kind: 'file', id: split }])).rejects.toMatchObject({
    reason: 'not_found',
  });
  expect((await drive.file(split)).id).toBe(split);
  expect(f.erases).toEqual([]);
  await x.close();
});

test('si no se puede leer algo que quizá usa el contenido, no se borra nada', async () => {
  const x = await fixture(),
    { f, drive } = x,
    id = await upload(drive, 'root', 'Original.txt', 'compartido');
  await copy(f, drive, id, 'copia', false);
  await drive.delete('file', id);
  const other = await x.open();
  f.lose('$copia_content');
  await expect(other.purge([{ kind: 'file', id }])).rejects.toBeInstanceOf(StorageRecordError);
  expect(f.erases).toEqual([]);
  await other.close();
  await x.close();
});

test('una clase de registro que esta versión no conoce detiene el borrado', async () => {
  const x = await fixture(),
    { f, drive } = x,
    id = await upload(drive, 'root', 'Original.txt', 'x');
  await drive.delete('file', id);
  f.seed({
    reference: { room_id: room, event_id: '$futuro' },
    record: createStorageRecord(
      { tenant: 'acme', subject: 'owner', product: 'drive' },
      'algo_nuevo',
      'algo_nuevo_index',
      'index',
      bytes(
        JSON.stringify({
          kind: 'org.sytue.object.v1',
          state: 'live',
          metadata: encodeStorageJSON(bytes('{"kind":"org.sytue.drive.album.v9"}')),
          content: {
            kind: 'record',
            revision_id: 'algo',
            reference: { room_id: room, event_id: '$algo' },
          },
        }),
      ),
    ),
  });
  await expect(drive.purge([{ kind: 'file', id }])).rejects.toBeInstanceOf(StorageRecordError);
  expect(f.erases).toEqual([]);
  await x.close();
});

test('«eliminado» manda sobre un cambio hecho a la vez en otro equipo', async () => {
  const x = await fixture(),
    { f, drive } = x,
    id = await upload(drive, 'root', 'Original.txt', 'x'),
    kept = await upload(drive, 'root', 'Otro.txt', 'y');
  await drive.delete('file', id);
  await drive.purge([{ kind: 'file', id }]);
  await publishLive(f, id, 'first', '$tarde');
  const other = await x.open();
  expect(await trashed(other)).toEqual([]);
  expect(await listed(other)).toEqual([kept]);
  expect(await other.purge([{ kind: 'file', id }])).toEqual({ erased: 1, failed: 0 });
  await other.close();
  await x.close();
});

test('vaciar va en tandas que caben en una petición, no una por elemento', async () => {
  const x = await fixture(),
    { f, drive } = x,
    top = await folder(drive, 'root', 'Muchos');
  for (let i = 0; i < 620; i++) await f.addFolder('c' + i, top, 'Carpeta ' + i);
  await drive.refresh();
  await drive.delete('folder', top);
  expect(await drive.purge([{ kind: 'folder', id: top }])).toEqual({ erased: 1, failed: 0 });
  // La carpeta de la papelera, la última: si algo se cortara, seguiría ahí con el resto.
  expect(f.erases.map((erase) => erase.commits.length)).toEqual([500, 121]);
  expect(f.erases[1]!.commits.at(-1)!.record.object_id).toBe(await driveObject('folder', top));
  expect((await drive.children('root')).folders).toEqual([]);
  await x.close();
}, 60_000);

test('un equipo que aún no sabe que algo se eliminó vuelve a cargar en vez de fallar entero', async () => {
  const x = await fixture(),
    { drive } = x,
    kept = await upload(drive, 'root', 'Queda.txt', 'sigo'),
    gone = await upload(drive, 'root', 'Se va.txt', 'x'),
    other = await x.open();
  await drive.delete('file', gone);
  await drive.purge([{ kind: 'file', id: gone }]);
  expect(await listed(other)).toEqual([kept]);
  expect((await other.recent()).items.map((item) => item.row.id)).toContain(kept);
  await other.close();
  await x.close();
});

test('en Matrix, que no sabe borrar, se dice que no está disponible y no se toca nada', async () => {
  const f = await privateDriveWriteFixture(),
    drive = f.open();
  await drive.initialize(f.state);
  const id = await upload(drive, 'root', 'a.txt', 'x');
  await drive.delete('file', id);
  // Dos salas: un historial repartido no se puede comprobar contra una sola versión.
  await expect(drive.purge([{ kind: 'file', id }])).rejects.toMatchObject({
    reason: 'unsupported',
  });
  expect(f.erases).toEqual([]);
  await drive.close();
  await f.close();
});

test('los cuerpos subidos y nunca publicados de lo eliminado también se van', async () => {
  const x = await fixture(),
    { f, drive } = x,
    before = f.blobs.size,
    id = await upload(drive, 'root', 'a.txt', 'uno');
  // Una subida que se cortó justo antes de publicar la versión nueva.
  f.hooks.recordAck = (record) => {
    const data = payload(record);
    return record.role === 'content' && data.kind === 'org.sytue.drive.entry.v1'
      ? Promise.reject(new Error('cortada'))
      : Promise.resolve();
  };
  await expect(drive.upload('root', 'a.txt', 'text/plain', blob('dos'))).rejects.toThrow('cortada');
  delete f.hooks.recordAck;
  const bodies = [...f.records.values()].filter(
    (record) =>
      record.role === 'index' &&
      json(storageJSONBytes(payload(record).metadata)).kind === driveBodyKind,
  );
  expect(bodies).toHaveLength(2);
  await drive.delete('file', id);
  await drive.purge([{ kind: 'file', id }]);
  expect(f.blobs.size).toBe(before);
  await x.close();
});

test('lo que llegó tarde para algo ya eliminado se limpia al eliminar otra cosa', async () => {
  const x = await fixture(),
    { f, drive } = x,
    before = f.blobs.size,
    id = await upload(drive, 'root', 'a.txt', 'uno'),
    kept = await upload(drive, 'root', 'b.txt', 'dos'),
    saved = f.entries(),
    blobs = new Map(f.blobs),
    of = async (item: string, role: StorageRecord['role']) => {
      const object = await driveObject('file_binary', item);
      return saved.find((e) => e.record.object_id === object && e.record.role === role)!;
    };
  await drive.delete('file', id);
  await drive.purge([{ kind: 'file', id }]);
  const after = f.blobs.size;
  // Una subida que ya iba en vuelo publica después otra revisión de su contenido.
  const late = async (event: string, manifest: Awaited<ReturnType<typeof of>>) => {
    const { record, reference } = await of(id, 'index');
    f.seed({
      reference: { room_id: room, event_id: event },
      record: createStorageRecord(
        record.scope,
        record.object_id,
        event.slice(1),
        'index',
        bytes(
          JSON.stringify({
            ...payload(record),
            content: {
              kind: 'file',
              reference: manifest.reference,
              revision_id: manifest.record.revision_id,
            },
            parents: [reference],
          }),
        ),
        [reference.event_id],
      ),
    });
  };
  const eraseOther = async (name: string) => {
    const other = await upload(drive, 'root', name, name);
    await drive.delete('file', other);
    expect(await drive.purge([{ kind: 'file', id: other }])).toEqual({ erased: 1, failed: 0 });
  };
  const manifest = await of(id, 'manifest');
  f.seed(manifest);
  for (const [blobId, value] of blobs) f.blobs.set(blobId, value);
  await late('$tarde', manifest);
  expect(f.blobs.size).toBe(after + 1);
  await eraseOther('c.txt');
  expect(f.blobs.size).toBe(after);

  // Si apunta a algo que no es suyo no se entiende: ni se borra, ni impide lo pedido.
  await late('$ajeno', await of(kept, 'manifest'));
  await eraseOther('d.txt');
  expect(await content(drive, kept)).toBe('dos');
  expect(f.blobs.size).toBe(before + 1);
  await x.close();
});

test('un contenido compartido entre dos tandas se va con la última', async () => {
  const x = await fixture(),
    { f, drive } = x,
    before = f.blobs.size,
    id = await upload(drive, 'root', 'Original.txt', 'compartido'),
    top = await folder(drive, 'root', 'Muchos');
  await copy(f, drive, id, 'copia');
  for (let i = 0; i < 520; i++) await f.addFolder('c' + i, top, 'Carpeta ' + i);
  await drive.refresh();
  await drive.delete('file', id);
  await drive.delete('folder', top);
  await drive.delete('file', 'copia');
  expect(
    await drive.purge([
      { kind: 'file', id },
      { kind: 'folder', id: top },
      { kind: 'file', id: 'copia' },
    ]),
  ).toEqual({ erased: 3, failed: 0 });
  expect(f.erases).toHaveLength(2);
  expect(f.erases[0]!.blobs).toEqual([]);
  expect(f.erases[1]!.blobs).toHaveLength(1);
  expect(f.blobs.size).toBe(before);
  await x.close();
}, 60_000);

// Lo nuevo que se mete en una carpeta mientras se elimina sale en «Mi unidad»
// (`private-drive-forks.test.ts`): ahí sí queda algo que enseñar.
test.each(['restaurar', 'subir otra versión', 'reanudar'] as const)(
  'si otro equipo lo elimina mientras tanto, se dice y no se da por hecho: %s',
  async (what) => {
    const x = await fixture(),
      { f, drive } = x,
      id = await upload(drive, 'root', 'a.txt', 'uno');
    if (what === 'restaurar') await drive.delete('file', id);
    if (what === 'reanudar') {
      // La subida se cortó sin publicar nada y queda en el diario de este equipo.
      f.hooks.blobAck = () => Promise.reject(new Error('cortada'));
      await expect(upload(drive, 'root', 'a.txt', 'dos')).rejects.toThrow('cortada');
      delete f.hooks.blobAck;
    }
    // Llega justo antes de publicar la entrada, ya decidido con el catálogo de antes.
    f.hooks.recordAck = async (record) => {
      if (payload(record).kind !== 'org.sytue.drive.entry.v1') return;
      delete f.hooks.recordAck;
      await eraseElsewhere(f, 'file', id);
    };
    if (what === 'reanudar') {
      const { completed, failed } = await drive.resumeUploads();
      expect(completed).toEqual([]);
      expect(failed).toMatchObject([{ name: 'a.txt', error: { reason: 'not_found' } }]);
    } else
      await expect(
        what === 'restaurar' ? drive.restore('file', id) : upload(drive, 'root', 'a.txt', 'dos'),
      ).rejects.toMatchObject({ reason: 'not_found' });
    await x.close();
  },
);

// ---------------------------------------------------------------------------
// La miniatura y la ficha que la galería cifrada de Photos guarda de cada foto.
// ---------------------------------------------------------------------------

/** Una foto en «Fotos» con su galería, como la deja Photos. */
async function photos(drive: Drive) {
  const fotos = await folder(drive, 'root', 'Fotos'),
    base = await folder(drive, fotos, '.sytue-galeria'),
    folders = {
      indice: await folder(drive, base, 'indice'),
      miniaturas: await folder(drive, base, 'miniaturas'),
      albumes: await folder(drive, base, 'albumes'),
    };
  const add = async (name: string, parent = fotos) => {
    const id = await upload(drive, parent, name, 'foto ' + name);
    return {
      id,
      thumbnail: await upload(drive, folders.miniaturas, id + '.jpg', 'miniatura ' + name),
      entry: await upload(drive, folders.indice, id + '.json', 'ficha ' + name),
    };
  };
  return { fotos, base, folders, add };
}
const remains = async (f: F, ids: readonly string[]) =>
  (await Promise.all(ids.map(async (id) => (await stored(f, 'file', id)).length > 0))).map(Number);

test('con una foto se van su miniatura y su ficha, en la misma petición y sin contarlas', async () => {
  const x = await fixture(),
    { f, drive } = x,
    { folders, add } = await photos(drive),
    kept = await add('se queda.jpg'),
    gone = await add('playa.jpg');
  // Marcarla como favorita vuelve a escribir su ficha: es una versión más.
  await upload(drive, folders.indice, gone.id + '.json', 'ficha con favorita');
  // Un álbum no es de una foto, aunque se llamara como ella.
  const album = await upload(drive, folders.albumes, gone.id + '.json', 'álbum');
  const blobs = f.blobs.size;
  await drive.delete('file', gone.id);

  expect(await drive.purge([{ kind: 'file', id: gone.id }])).toEqual({ erased: 1, failed: 0 });

  expect(f.erases).toHaveLength(1);
  expect(await remains(f, [gone.id, gone.thumbnail, gone.entry])).toEqual([0, 0, 0]);
  expect(f.blobs.size).toBe(blobs - 4);
  // Lo que se queda se abre entero en otro equipo que empieza de cero.
  const other = await x.open();
  expect(await content(other, kept.id)).toBe('foto se queda.jpg');
  expect(await content(other, kept.thumbnail)).toBe('miniatura se queda.jpg');
  expect(await content(other, kept.entry)).toBe('ficha se queda.jpg');
  expect(await content(other, album)).toBe('álbum');
  expect((await other.children(folders.indice)).files.map((file) => file.id)).toEqual([kept.entry]);
  expect(await trashed(other)).toEqual([]);
  await other.close();
  await x.close();
});

test('una foto restaurada antes de vaciar conserva su miniatura y su ficha', async () => {
  const x = await fixture(),
    { f, drive } = x,
    { add } = await photos(drive),
    back = await add('vuelve.jpg'),
    gone = await add('fuera.jpg');
  await drive.delete('file', back.id);
  await drive.delete('file', gone.id);
  await drive.restore('file', back.id);
  expect(await drive.purge([{ kind: 'file', id: gone.id }])).toEqual({ erased: 1, failed: 0 });
  expect(await remains(f, [gone.thumbnail, gone.entry])).toEqual([0, 0]);
  expect(await content(drive, back.thumbnail)).toBe('miniatura vuelve.jpg');
  expect(await content(drive, back.entry)).toBe('ficha vuelve.jpg');
  await x.close();
});

test('una carpeta con fotos se lleva las miniaturas y las fichas de todas', async () => {
  const x = await fixture(),
    { f, drive } = x,
    { fotos, add } = await photos(drive),
    trip = await folder(drive, fotos, 'Viaje'),
    one = await add('uno.jpg', trip),
    two = await add('dos.jpg', await folder(drive, trip, 'Dentro')),
    kept = await add('tres.jpg');
  await drive.delete('folder', trip);
  expect(await drive.purge([{ kind: 'folder', id: trip }])).toEqual({ erased: 1, failed: 0 });
  expect(
    await remains(f, [one.id, one.thumbnail, one.entry, two.id, two.thumbnail, two.entry]),
  ).toEqual([0, 0, 0, 0, 0, 0]);
  expect(await remains(f, [kept.id, kept.thumbnail, kept.entry])).toEqual([1, 1, 1]);
  await x.close();
});

test('un fichero que se llama igual en otra carpeta es de la persona: no se toca', async () => {
  const x = await fixture(),
    { f, drive } = x,
    { fotos, base, folders, add } = await photos(drive),
    gone = await add('playa.jpg'),
    own = await folder(drive, 'root', 'Mis cosas'),
    // La misma ruta, pero sin colgar de la raíz.
    fake = await folder(drive, await folder(drive, own, 'Fotos'), '.sytue-galeria');
  const foreign: string[] = [];
  for (const [parent, name] of [
    ['root', gone.id + '.jpg'],
    [fotos, gone.id + '.jpg'],
    [base, gone.id + '.jpg'],
    [folders.albumes, gone.id + '.jpg'],
    [await folder(drive, fake, 'miniaturas'), gone.id + '.jpg'],
    [await folder(drive, fake, 'indice'), gone.id + '.json'],
    [await folder(drive, folders.indice, 'miniaturas'), gone.id + '.jpg'],
    // Y en su carpeta, pero con otro nombre.
    [folders.indice, gone.id + '.jpg'],
    [folders.miniaturas, gone.id + '.json'],
    [folders.miniaturas, gone.id],
    [folders.miniaturas, gone.id + '.jpg.jpg'],
    [folders.miniaturas, 'x' + gone.id + '.jpg'],
    [folders.miniaturas, gone.id + '.JPG'],
  ] as const)
    foreign.push(await upload(drive, parent, name, 'es mío'));
  await drive.delete('file', gone.id);
  await drive.purge([{ kind: 'file', id: gone.id }]);
  expect(await remains(f, [gone.thumbnail, gone.entry])).toEqual([0, 0]);
  for (const id of foreign) expect(await content(drive, id)).toBe('es mío');
  await x.close();
});

test('lo que quedó de una foto ya eliminada se limpia al eliminar otra cosa', async () => {
  const x = await fixture(),
    { f, drive } = x,
    { add } = await photos(drive),
    gone = await add('playa.jpg'),
    kept = await add('se queda.jpg'),
    other = await upload(drive, 'root', 'otro.txt', 'otro');
  // Una app anterior la eliminó sin saber nada de la galería.
  await drive.delete('file', gone.id);
  await eraseElsewhere(f, 'file', gone.id);
  await drive.refresh();
  await drive.delete('file', other);
  expect(await drive.purge([{ kind: 'file', id: other }])).toEqual({ erased: 1, failed: 0 });
  expect(await remains(f, [gone.thumbnail, gone.entry])).toEqual([0, 0]);
  expect(await remains(f, [kept.id, kept.thumbnail, kept.entry])).toEqual([1, 1, 1]);
  await x.close();
});

test.each(['la de la foto', 'la de otra ya eliminada'] as const)(
  'una miniatura que no se puede leer no impide eliminar: %s',
  async (which) => {
    const x = await fixture(),
      { f, drive } = x,
      { add } = await photos(drive),
      gone = await add('playa.jpg'),
      kept = await upload(drive, 'root', 'ajeno.txt', 'ajeno'),
      other = await upload(drive, 'root', 'otro.txt', 'otro'),
      asked = which === 'la de la foto' ? gone.id : other;
    await drive.delete('file', gone.id);
    if (asked === other) {
      await eraseElsewhere(f, 'file', gone.id);
      await drive.refresh();
      await drive.delete('file', other);
    }
    // Su entrada dice ser de otro fichero: no se entiende, así que no se borra.
    const thumbnail = await driveObject('file', gone.thumbnail),
      event = [...f.records].find(
        ([, record]) => record.object_id === thumbnail && record.role === 'content',
      )![0],
      foreign = await stored(f, 'file', kept);
    f.records.set(event, f.records.get(foreign[0]!)!);
    const fresh = await x.open();
    expect(await fresh.purge([{ kind: 'file', id: asked }])).toEqual({ erased: 1, failed: 0 });
    // La ficha, que sí se lee, se fue; de la miniatura no se borró nada.
    expect(await remains(f, [gone.entry, gone.thumbnail])).toEqual([0, 1]);
    await fresh.close();
    await x.close();
  },
);

test.each(['ella', 'una versión suya'] as const)(
  'una miniatura cambiada en dos equipos a la vez no impide eliminar la foto: %s',
  async (which) => {
    const x = await fixture(),
      { f, drive } = x,
      { folders, add } = await photos(drive),
      gone = await add('playa.jpg');
    if (which === 'ella') {
      await upload(drive, folders.miniaturas, gone.id + '.jpg', 'otra miniatura');
      await publishLive(f, gone.thumbnail, 'first', '$rama');
    } else {
      await f.addVersion(
        'v1',
        { id: 'v1', file_id: gone.thumbnail, version: 1, updated_at: '2026-01-01T00:00:00Z' },
        await bodyOf(f, gone.thumbnail),
      );
      for (const event of ['$una', '$otra']) await publishLive(f, 'v1', 'first', event, 'version');
    }
    await drive.refresh();
    await drive.delete('file', gone.id);
    expect(await drive.purge([{ kind: 'file', id: gone.id }])).toEqual({ erased: 1, failed: 0 });
    // La miniatura se une y se va con su foto; una versión suelta no se une, y se queda.
    expect(await remains(f, [gone.id, gone.thumbnail, gone.entry])).toEqual([
      0,
      which === 'ella' ? 0 : 1,
      0,
    ]);
    await x.close();
  },
);

test.each(['con la foto', 'en la limpieza'] as const)(
  'si la persona copió la miniatura, su copia conserva el contenido: %s',
  async (when) => {
    const x = await fixture(),
      { f, drive } = x,
      { add } = await photos(drive),
      gone = await add('playa.jpg'),
      other = await upload(drive, 'root', 'otro.txt', 'otro'),
      asked = when === 'con la foto' ? gone.id : other;
    await copy(f, drive, gone.thumbnail, 'copia');
    await drive.delete('file', gone.id);
    if (asked === other) {
      await eraseElsewhere(f, 'file', gone.id);
      await drive.refresh();
      await drive.delete('file', other);
    }
    expect(await drive.purge([{ kind: 'file', id: asked }])).toEqual({ erased: 1, failed: 0 });
    expect(await content(drive, 'copia')).toBe('miniatura playa.jpg');
    await expect(drive.file(gone.thumbnail)).rejects.toMatchObject({ reason: 'not_found' });
    await x.close();
  },
);

test('si el servidor rechaza la petición por la limpieza, se repite sin ella', async () => {
  const x = await fixture(),
    { f, drive } = x,
    { add } = await photos(drive),
    gone = await add('playa.jpg'),
    other = await upload(drive, 'root', 'otro.txt', 'otro');
  await drive.delete('file', gone.id);
  await eraseElsewhere(f, 'file', gone.id);
  await drive.refresh();
  await drive.delete('file', other);
  let asked = 0;
  f.hooks.erase = () => {
    asked++;
    if (asked > 1) return Promise.resolve();
    return Promise.reject(new Error('rechazado'));
  };
  expect(await drive.purge([{ kind: 'file', id: other }])).toEqual({ erased: 1, failed: 0 });
  expect(asked).toBe(2);
  expect(await remains(f, [other, gone.thumbnail, gone.entry])).toEqual([0, 1, 1]);
  await x.close();
});

test('eliminar «Fotos» entera, con algo de dentro pedido también, no repite ningún objeto', async () => {
  const x = await fixture(),
    { f, drive } = x,
    before = f.blobs.size,
    { fotos, add } = await photos(drive),
    one = await add('uno.jpg'),
    two = await add('dos.jpg');
  await drive.delete('file', one.id);
  await drive.delete('file', two.entry);
  await drive.delete('folder', fotos);
  expect(
    await drive.purge([
      { kind: 'file', id: one.id },
      { kind: 'folder', id: fotos },
      { kind: 'file', id: two.entry },
    ]),
  ).toEqual({ erased: 3, failed: 0 });
  const objects = f.erases.flatMap(({ commits }) => commits.map(({ record }) => record.object_id));
  expect(new Set(objects).size).toBe(objects.length);
  expect(f.blobs.size).toBe(before);
  await x.close();
});

test('si no cabe todo en una petición, cada foto va con lo suyo', async () => {
  const x = await fixture(),
    { f, drive } = x,
    { add } = await photos(drive),
    top = await folder(drive, 'root', 'Muchos'),
    gone = await add('playa.jpg');
  for (let i = 0; i < 497; i++) await f.addFolder('c' + i, top, 'Carpeta ' + i);
  await drive.refresh();
  await drive.delete('folder', top);
  await drive.delete('file', gone.id);
  expect(
    await drive.purge([
      { kind: 'folder', id: top },
      { kind: 'file', id: gone.id },
    ]),
  ).toEqual({ erased: 2, failed: 0 });
  expect(f.erases.map(({ commits }) => commits.length)).toEqual([498, 6]);
  expect(await remains(f, [gone.id, gone.thumbnail, gone.entry])).toEqual([0, 0, 0]);
  await x.close();
}, 60_000);

test('si el servidor conserva parte de la copia anterior, purge devuelve sourceRetained', async () => {
  const x = await fixture(),
    { f, drive } = x,
    base = await upload(drive, 'root', 'Molde.txt', 'viejo'),
    pointer = await bodyOf(f, base);
  await f.addFileRow(
    'importado',
    {
      id: 'importado',
      folder_id: 'root',
      name: 'Contrato.pdf',
      version: 1,
      size_bytes: 5,
      content_type: 'application/pdf',
      updated_at: '2026-01-01T00:00:00Z',
    },
    pointer,
    epoch,
  );
  await drive.refresh();
  await drive.delete('file', 'importado');
  f.hooks.eraseSourceRetained = (source) => source.length;
  expect(await drive.purge([{ kind: 'file', id: 'importado' }])).toEqual({
    erased: 1,
    failed: 0,
    sourceRetained: 1,
  });
  await x.close();
});
