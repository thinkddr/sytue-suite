/* SPDX-License-Identifier: Apache-2.0 */
/**
 * Dos cambios a la vez sobre lo mismo, o uno que se retoma tarde.
 *
 * VISTO EN ROJO (2026-12-24) sin `private-drive-forks.ts`: en todas las del principio,
 * `children`, `recent` y `trash` lanzaban `drive_private_conflict`, y ya no dejaban de
 * hacerlo: la carpeta entera no se volvía a abrir en ningún dispositivo. Las del final son
 * las de `apps/nucleo/storage/vaultfiles/drive_apartado_test.go`.
 */
import { afterEach, expect, mock, test } from 'bun:test';
import { privateDriveWriteFixture, room } from './private-drive-fixture.js';
import type { PrivateDriveRepository } from './private-drive.js';
import { driveObject } from './private-drive-codec.js';
import {
  createStorageRecord,
  encodeStorageJSON,
  storageJSONBytes,
  type StorageRecord,
} from './storage.js';

const text = (value: string) => new Blob([value]),
  closing: (() => Promise<void>)[] = [];
afterEach(async () => {
  for (const close of closing.splice(0)) await close();
});

/** Si es el contenido de una fila de esa clase, lo último que se publica antes de su índice. */
const row = (record: StorageRecord, kind: 'file' | 'folder') =>
  record.role === 'content' &&
  new TextDecoder().decode(storageJSONBytes(record.payload)).includes(`"source_kind":"${kind}"`);

/** Dos equipos de la misma persona, cada uno con su cola, sobre la misma bóveda. */
async function two() {
  const f = await privateDriveWriteFixture(),
    target = { room_id: room, device_id: 'DEVICE' },
    displaced = mock(),
    one = f.open(target, [room]),
    other = f.open(target, [room], f.device('other'), displaced);
  closing.push(async () => {
    await one.close();
    await other.close();
    await f.close();
  });
  await one.initialize(f.state);
  await other.initialize(f.state);
  /**
   * `first` se queda con su primera publicación en el aire hasta que acaba `second`; con
   * `object`, con la última antes de que ese aparezca en el catálogo.
   */
  const together = async (
    first: () => Promise<unknown>,
    second: () => Promise<unknown>,
    object?: 'file' | 'folder',
  ) => {
    let arrived!: () => void,
      go!: () => void,
      held = false;
    const reached = new Promise<void>((resolve) => (arrived = resolve)),
      gate = new Promise<void>((resolve) => (go = resolve));
    f.hooks.recordAck = async (record) => {
      if (held || (object && !row(record, object))) return;
      held = true;
      arrived();
      await gate;
    };
    const slow = first();
    await reached;
    // «El último» lo dice la fecha: en el mismo milisegundo desempata el identificador.
    for (const now = Date.now(); Date.now() === now;) await Bun.sleep(1);
    await second();
    go();
    await slow;
    delete f.hooks.recordAck;
    await one.refresh();
    await other.refresh();
  };
  return { f, one, other, together, displaced };
}
async function read(
  open: (sink: Parameters<PrivateDriveRepository['download']>[1]) => Promise<unknown>,
) {
  const parts: Uint8Array<ArrayBuffer>[] = [];
  await open({
    write: (chunk) => {
      parts.push(chunk.slice());
      return Promise.resolve();
    },
    commit: () => Promise.resolve(),
    abort: () => Promise.resolve(),
  });
  return new Blob(parts).text();
}
const names = async (drive: PrivateDriveRepository, folder = 'root') => {
  const { folders, files } = await drive.children(folder);
  return [...folders, ...files].map((row) => row.name as string);
};
/** Lo que ve cada equipo: han de acabar viendo lo mismo, y con todo abierto. */
async function same(a: PrivateDriveRepository, b: PrivateDriveRepository, folder = 'root') {
  const seen = await Promise.all(
    [a, b].map(async (drive) => ({
      names: await names(drive, folder),
      recent: (await drive.recent()).items.length,
      trash: (await drive.trash()).map(({ row }) => row.name),
    })),
  );
  expect(seen[1]).toEqual(seen[0]!);
  return seen[0]!;
}

test('un corte, otro cambio y repetir lo del corte no deja la carpeta sin abrir', async () => {
  const f = await privateDriveWriteFixture(),
    drive = f.open();
  closing.push(async () => {
    await drive.close();
    await f.close();
  });
  await drive.initialize(f.state);
  const folder = (await drive.createFolder('root', 'Viaje')).id as string,
    id = (await drive.upload('root', 'x.txt', 'text/plain', text('uno'))).id as string;
  f.hooks.recordAck = () => Promise.reject(new Error('sin red'));
  await expect(drive.delete('file', id)).rejects.toThrow('sin red');
  delete f.hooks.recordAck;
  await drive.move('file', id, folder);
  await drive.delete('file', id);
  expect(await names(drive, folder)).toEqual([]);
  expect((await drive.trash()).map(({ row }) => [row.name, row.folder_id])).toEqual([
    ['x.txt', folder],
  ]);
});

test('una carpeta que se creó sin que llegara la respuesta no impide crear otra igual después', async () => {
  const f = await privateDriveWriteFixture(),
    drive = f.open();
  closing.push(async () => {
    await drive.close();
    await f.close();
  });
  await drive.initialize(f.state);
  let index = false;
  f.hooks.recordAck = (record) => {
    index = record.role === 'index';
    return index ? Promise.reject(new Error('sin red')) : Promise.resolve();
  };
  await expect(drive.createFolder('root', 'Viaje')).rejects.toThrow('sin red');
  delete f.hooks.recordAck;
  expect(index).toBe(true);
  await drive.refresh();
  const created = (await drive.children('root')).folders.find((row) => row.name === 'Viaje')!;
  await drive.rename('folder', created.id as string, 'Lisboa');
  const again = await drive.createFolder('root', 'Viaje');
  expect(again.id).not.toBe(created.id);
  expect((await names(drive)).filter((name) => name !== 'Private file')).toEqual([
    'Lisboa',
    'Viaje',
  ]);
});

test('renombrar lo mismo en dos equipos a la vez deja el último nombre', async () => {
  const { one, other, together } = await two(),
    id = (await one.upload('root', 'x.txt', 'text/plain', text('uno'))).id as string;
  await other.refresh();
  await together(
    () => one.rename('file', id, 'A.txt'),
    () => other.rename('file', id, 'B.txt'),
  );
  expect((await same(one, other)).names).toEqual(['B.txt', 'Private file']);
});

test('mover en uno y subir otra versión en el otro: las dos cosas', async () => {
  const { one, other, together } = await two(),
    folder = (await one.createFolder('root', 'Viaje')).id as string,
    id = (await one.upload('root', 'x.txt', 'text/plain', text('uno'))).id as string;
  await other.refresh();
  await together(
    () => one.move('file', id, folder),
    () => other.upload('root', 'x.txt', 'text/plain', text('dos')),
  );
  expect((await same(one, other, folder)).names).toEqual(['x.txt']);
  expect(await read((sink) => one.download(id, sink))).toBe('dos');
  expect((await one.file(id)).version).toBe(2);
});

test('lo que un equipo tira mientras otro lo cambia no se pierde de vista', async () => {
  const { one, other, together } = await two(),
    id = (await one.upload('root', 'x.txt', 'text/plain', text('uno'))).id as string;
  await other.refresh();
  await together(
    () => one.delete('file', id),
    () => other.upload('root', 'x.txt', 'text/plain', text('dos')),
  );
  expect(await same(one, other)).toEqual({
    names: ['Private file', 'x.txt'],
    recent: 2,
    trash: [],
  });
  expect(await read((sink) => other.download(id, sink))).toBe('dos');
});

test('dos versiones subidas a la vez quedan las dos, y se puede volver a cualquiera', async () => {
  const { one, other, together } = await two(),
    id = (await one.upload('root', 'x.txt', 'text/plain', text('original'))).id as string;
  await other.refresh();
  await together(
    () => one.upload('root', 'x.txt', 'text/plain', text('desde el portátil')),
    () => other.upload('root', 'x.txt', 'text/plain', text('desde el móvil')),
  );
  await same(one, other);
  const history = async (drive: PrivateDriveRepository) => {
    const result: string[] = [];
    for (const { version, is_current } of (await drive.versions(id)).versions)
      if (!is_current) result.push(await read((sink) => drive.downloadVersion(id, version, sink)));
    return result;
  };
  const current = await read((sink) => one.download(id, sink));
  expect(current).toStartWith('desde el');
  for (const drive of [one, other]) {
    expect(await read((sink) => drive.download(id, sink))).toBe(current);
    expect((await history(drive)).sort()).toEqual([
      'desde el móvil',
      'desde el portátil',
      'original',
    ]);
  }
  const { versions } = await one.versions(id);
  expect(new Set(versions.map((v) => v.version)).size).toBe(versions.length);
  for (const { version, is_current } of versions) {
    if (is_current) continue;
    const wanted = await read((sink) => one.downloadVersion(id, version, sink));
    if (wanted === current) continue;
    await one.restoreVersion(id, version);
    expect(await read((sink) => one.download(id, sink))).toBe(wanted);
    break;
  }
});

test('destacar y quitar lo destacado a la vez no deja sin abrir Destacados', async () => {
  const { one, other, together } = await two();
  await one.setFavorite('file', 'file', true);
  await other.refresh();
  await one.setFavorite('file', 'file', false);
  await other.refresh();
  await together(
    () => one.setFavorite('file', 'file', true),
    () => other.setFavorite('file', 'file', true),
  );
  for (const drive of [one, other])
    expect((await drive.favorites()).map(({ row }) => row.id)).toEqual(['file']);
});

test('una carpeta metida en otra mientras en otro equipo se hacía al revés: se vuelven a ver', async () => {
  const { f, one, other, together } = await two(),
    a = (await one.createFolder('root', 'Aves')).id as string,
    b = (await one.createFolder('root', 'Barcos')).id as string;
  await one.upload(a, 'garza.txt', 'text/plain', text('garza'));
  await other.refresh();
  await together(
    () => one.move('folder', a, b),
    () => other.move('folder', b, a),
  );
  await same(one, other);
  const fresh = f.open();
  await fresh.initialize(f.state);
  expect((await fresh.recent()).items.map(({ row }) => row.name)).toContain('garza.txt');
  // Una de las dos sale a «Mi unidad»; la otra sigue dentro de ella.
  const top = (await fresh.children('root')).folders;
  expect(top).toHaveLength(1);
  expect(await names(fresh, top[0]!.id as string)).toContain(
    top[0]!.name === 'Aves' ? 'Barcos' : 'Aves',
  );
  await fresh.close();
});

test('restaurar algo cuya carpeta ya no está lo deja en «Mi unidad», sin pisar un nombre', async () => {
  const { one } = await two(),
    folder = (await one.createFolder('root', 'Viaje')).id as string,
    id = (await one.upload(folder, 'x.txt', 'text/plain', text('de Viaje'))).id as string;
  await one.upload('root', 'x.txt', 'text/plain', text('otro'));
  await one.delete('file', id);
  await one.delete('folder', folder);
  await one.restore('file', id);
  expect(await one.file(id)).toMatchObject({ folder_id: 'root', name: 'x (2).txt' });
  expect(await read((sink) => one.download(id, sink))).toBe('de Viaje');
});

test('restaurar algo cuyo nombre se volvió a usar le pone uno libre', async () => {
  const { one } = await two(),
    folder = (await one.createFolder('root', 'Viaje')).id as string,
    inside = (await one.upload(folder, 'dentro.txt', 'text/plain', text('dentro'))).id as string;
  await one.delete('folder', folder);
  await one.createFolder('root', 'Viaje');
  await one.restore('folder', folder);
  expect((await one.folder(folder)).name).toBe('Viaje (2)');
  expect((await one.file(inside)).name).toBe('dentro.txt');
});

test('una subida que quedó a medias no tapa lo que se subió después: queda en el historial', async () => {
  const { f, one } = await two(),
    id = (await one.upload('root', 'x.txt', 'text/plain', text('original'))).id as string;
  f.hooks.blobAck = () => Promise.reject(new Error('sin red'));
  await expect(one.upload('root', 'x.txt', 'text/plain', text('a medias'))).rejects.toThrow();
  delete f.hooks.blobAck;
  await one.upload('root', 'x.txt', 'text/plain', text('la buena de verdad'));
  const { failed } = await one.resumeUploads();
  expect(failed).toEqual([]);
  expect(await read((sink) => one.download(id, sink))).toBe('la buena de verdad');
  const old: string[] = [];
  for (const { version, is_current } of (await one.versions(id)).versions)
    if (!is_current) old.push(await read((sink) => one.downloadVersion(id, version, sink)));
  expect(old).toContain('a medias');
  expect(old).toContain('original');
  expect(await f.cache.listIDs(10, 'drive_upload_')).toEqual([]);
});

test('lo que esperaba para una carpeta eliminada del todo se dice una vez y se olvida', async () => {
  const { f, one, other } = await two(),
    folder = (await one.createFolder('root', 'Viaje')).id as string;
  f.hooks.blobAck = () => Promise.reject(new Error('sin red'));
  await expect(one.upload(folder, 'x.txt', 'text/plain', text('uno'))).rejects.toThrow();
  delete f.hooks.blobAck;
  await other.refresh();
  await other.delete('folder', folder);
  await other.purge([{ kind: 'folder', id: folder }]);
  const { completed, failed } = await one.resumeUploads();
  expect(completed).toEqual([]);
  expect(failed).toMatchObject([{ name: 'x.txt', error: { reason: 'not_found' } }]);
  expect(await one.resumeUploads()).toEqual({ completed: [], failed: [] });
  expect(await f.cache.listIDs()).toEqual([]);
});

test('crear lo mismo en dos equipos a la vez deja los dos, cada uno con su nombre', async () => {
  const { one, other, together } = await two();
  await together(
    () => one.createFolder('root', 'Fotos'),
    () => other.createFolder('root', 'Fotos'),
  );
  await together(
    () => one.upload('root', 'x.txt', 'text/plain', text('de uno')),
    () => other.upload('root', 'x.txt', 'text/plain', text('del otro')),
  );
  const seen = await same(one, other);
  expect(seen.names.filter((name) => name !== 'Private file').sort()).toEqual([
    'Fotos',
    'Fotos (2)',
    'x (2).txt',
    'x.txt',
  ]);
  const files = (await one.children('root')).files.filter((row) =>
    (row.name as string).startsWith('x'),
  );
  expect(
    (await Promise.all(files.map((row) => read((s) => one.download(row.id as string, s))))).sort(),
  ).toEqual(['de uno', 'del otro']);
});

test('subir otra vez lo mismo no deja una versión nueva idéntica', async () => {
  const { one } = await two(),
    first = await one.upload('root', 'x.txt', 'text/plain', text('igual'));
  const again = await one.upload('root', 'x.txt', 'text/plain', text('igual'));
  expect([again.id, again.version]).toEqual([first.id, 1]);
  expect((await one.versions(first.id as string)).versions).toHaveLength(1);
  expect((await one.upload('root', 'x.txt', 'text/plain', text('otra'))).version).toBe(2);
});

test('lo que se mete en una carpeta mientras otro equipo la elimina o la tira sale en «Mi unidad»', async () => {
  for (const purge of [false, true]) {
    const { one, other, together, displaced } = await two(),
      loose = (await one.upload('root', 'suelto.txt', 'text/plain', text('ya estaba')))
        .id as string;
    await one.upload('root', 'nuevo.txt', 'text/plain', text('otro con ese nombre'));
    let put: Record<string, unknown> | undefined;
    const during = async (
      kind: 'file' | 'folder',
      action: (folder: string) => Promise<Record<string, unknown> | void>,
    ) => {
      const id = (await one.createFolder('root', 'Viaje')).id as string;
      await other.refresh();
      await together(
        async () => (put = (await action(id)) ?? undefined),
        async () => {
          await one.delete('folder', id);
          if (purge) await one.purge([{ kind: 'folder', id }]);
        },
        kind,
      );
    };
    await during('file', (id) => other.upload(id, 'nuevo.txt', 'text/plain', text('algo nuevo')));
    // Se dice dónde ha quedado, y sin pisar el que ya se llamaba así.
    expect(put).toMatchObject({ folder_id: 'root', name: 'nuevo (2).txt' });
    const id = put!.id as string;
    await during('folder', (id) => other.createFolder(id, 'Fotos'));
    expect(put).toMatchObject({ parent_id: 'root', name: 'Fotos' });
    await during('file', (id) => other.move('file', loose, id));
    expect(displaced).toHaveBeenCalledTimes(3);
    // Un borrado posterior no se lo lleva.
    const waste = (await one.upload('root', 'basura.txt', 'text/plain', text('nada'))).id as string;
    await one.delete('file', waste);
    expect(await one.purge([{ kind: 'file', id: waste }])).toEqual({ erased: 1, failed: 0 });
    await other.refresh();
    expect((await same(one, other)).names).toEqual([
      'Fotos',
      'nuevo (2).txt',
      'nuevo.txt',
      'Private file',
      'suelto.txt',
    ]);
    expect(await read((sink) => one.download(id, sink))).toBe('algo nuevo');
  }
});

test('lo que ya colgaba de una carpeta eliminada vuelve a verse al abrir', async () => {
  const { f, one, other } = await two(),
    folder = (await one.createFolder('root', 'Viaje')).id as string;
  await other.refresh();
  // Quien lo metió no llegó a enterarse: se corta justo después de publicarse.
  f.hooks.recordAck = async (record) => {
    if (row(record, 'file')) {
      delete f.hooks.recordAck;
      await one.delete('folder', folder);
      await one.purge([{ kind: 'folder', id: folder }]);
      f.hooks.recordAck = (last) =>
        last.role === 'index' ? Promise.reject(new Error('sin red')) : Promise.resolve();
    }
  };
  await expect(other.upload(folder, 'x.txt', 'text/plain', text('uno'))).rejects.toThrow('sin red');
  delete f.hooks.recordAck;
  await one.refresh();
  expect(await names(one)).toContain('x.txt');
});

/** Publica encima de lo último de un objeto una versión con esos metadatos cambiados. */
async function over(
  f: Awaited<ReturnType<typeof two>>['f'],
  kind: 'file' | 'folder',
  id: string,
  patch: Record<string, unknown>,
  event: string,
) {
  const object = await driveObject(kind, id),
    last = f.entries().findLast((e) => e.record.object_id === object && e.record.role === 'index')!,
    commit = JSON.parse(new TextDecoder().decode(storageJSONBytes(last.record.payload))) as {
      metadata: string;
    },
    metadata = {
      ...(JSON.parse(new TextDecoder().decode(storageJSONBytes(commit.metadata))) as object),
      ...patch,
    },
    json = (value: unknown) => new TextEncoder().encode(JSON.stringify(value));
  f.seed({
    reference: { room_id: room, event_id: event },
    record: createStorageRecord(
      last.record.scope,
      object,
      event.slice(1),
      'index',
      json({ ...commit, metadata: encodeStorageJSON(json(metadata)), parents: [last.reference] }),
      [last.reference.event_id],
    ),
  });
}

test('más cambios a la vez de los que caben en una revisión: se ve, y se unen todos', async () => {
  const { f, one, other } = await two(),
    id = (await one.upload('root', 'x.txt', 'text/plain', text('uno'))).id as string,
    drives = await Promise.all(
      Array.from({ length: 18 }, async (_, i) => {
        const drive = f.open(
          { room_id: room, device_id: 'DEVICE' },
          [room],
          f.device('equipo' + i),
        );
        await drive.initialize(f.state);
        return drive;
      }),
    );
  // Cada uno se queda a punto de publicar mientras cambia el siguiente, y ninguno se entera.
  const rename = async (at: number): Promise<void> => {
    f.hooks.recordAck = async (record) => {
      if (row(record, 'file')) await rename(at + 1);
      else if (record.role === 'index') throw new Error('sin red');
    };
    const drive = drives[at];
    if (drive) await expect(drive.rename('file', id, `x${at}.txt`)).rejects.toThrow('sin red');
  };
  await rename(0);
  delete f.hooks.recordAck;
  const object = await driveObject('file', id),
    heads = () => {
      const all = f
          .entries()
          .filter(({ record: r }) => r.object_id === object && r.role === 'index'),
        parents = new Set(all.flatMap(({ record }) => record.previous ?? []));
      return all.filter(({ reference }) => !parents.has(reference.event_id)).length;
    };
  expect(heads()).toBe(18);
  await one.refresh();
  await other.refresh();
  expect((await same(one, other)).names).toHaveLength(2);
  expect(heads()).toBe(1);
  expect(await read((sink) => one.download(id, sink))).toBe('uno');
  await other.rename('file', id, 'final.txt');
  await one.refresh();
  expect((await same(one, other)).names).toEqual(['final.txt', 'Private file']);
  for (const drive of drives) await drive.close();
});

test('un registro que no se entiende no cierra los demás, y se dice', async () => {
  const { f, one, other } = await two(),
    odd = (await one.upload('root', 'raro.txt', 'text/plain', text('uno'))).id as string,
    folder = (await one.createFolder('root', 'Viaje')).id as string,
    inside = (await one.upload(folder, 'dentro.txt', 'text/plain', text('dos'))).id as string,
    waste = (await one.upload('root', 'basura.txt', 'text/plain', text('tres'))).id as string;
  await one.delete('file', waste);
  expect(await one.setAside()).toEqual([]);
  await over(f, 'file', odd, { size_bytes: -4 }, '$raro');
  await over(f, 'folder', folder, { size_bytes: -4 }, '$rara');
  await one.refresh();
  await other.refresh();
  // El fichero, la carpeta, y lo que lleva la carpeta dentro.
  expect(await one.setAside()).toEqual(['Viaje', 'dentro.txt', 'raro.txt']);
  expect(await same(one, other)).toEqual({
    names: ['Private file'],
    recent: 1,
    trash: ['basura.txt'],
  });
  await one.setFavorite('file', 'file', true);
  expect((await one.favorites()).map(({ row }) => row.id)).toEqual(['file']);
  // No se saca de una carpeta que solo está sin entender: puede hacerlo una versión más nueva.
  const raw = await one.readRaw('file', inside);
  expect(JSON.parse(new TextDecoder().decode(raw))).toMatchObject({ folder_id: folder });
});

/**
 * La importación trae lo que es de la persona, y un fichero suyo dentro de la carpeta de otra
 * —de cuando «Mi unidad» era una para toda la organización— llega sin ella. El mismo caso que
 * `TestLoQueLlegaSinSuCarpetaSeVeEnMiUnidad`.
 */
test('lo que llega sin su carpeta se ve en «Mi unidad», y no se dice que no se puede leer', async () => {
  const { f, one, other } = await two();
  await f.addFolder('viaje', 'ajena', 'Viaje');
  await f.addFolder('sola', '', 'Sola');
  await f.addFile('acta', 'ajena', 'acta.txt', '2026-10-27T09:00:00Z');
  await f.addFile('dentro', 'viaje', 'dentro.txt', '2026-10-27T09:00:00Z');
  await one.refresh();
  await other.refresh();
  expect(await one.setAside()).toEqual([]);
  expect((await same(one, other)).names.sort()).toEqual([
    'Private file',
    'Sola',
    'Viaje',
    'acta.txt',
  ]);
  expect((await same(one, other, 'viaje')).names).toEqual(['dentro.txt']);
});

test('un contenido que no se puede leer no cierra su carpeta: su fila sigue, y falla él', async () => {
  const { f, one } = await two(),
    id = (await one.upload('root', 'x.txt', 'text/plain', text('uno'))).id as string,
    object = await driveObject('file', id),
    [event, record] = [...f.records].findLast(
      ([, r]) => r.object_id === object && r.role === 'content',
    )!;
  f.records.set(
    event,
    createStorageRecord(
      record.scope,
      object,
      record.revision_id,
      'content',
      new TextEncoder().encode('{}'),
    ),
  );
  expect(await names(one)).toEqual(['Private file', 'x.txt']);
  f.lose(event);
  expect(await names(one)).toEqual(['Private file', 'x.txt']);
  expect((await one.recent()).items).toHaveLength(2);
  await expect(one.file(id)).rejects.toThrow();
  await expect(read((sink) => one.download(id, sink))).rejects.toThrow();
});
