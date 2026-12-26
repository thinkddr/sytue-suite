/* SPDX-License-Identifier: Apache-2.0 */
import { expect, test } from 'bun:test';
import { privateDriveWriteFixture as fixture, bytes, room } from './private-drive-fixture.js';
import { driveItemKind, json } from './private-drive-codec.js';
import { storageJSONBytes } from './storage.js';
import type { PrivateDriveRepository } from './private-drive.js';
async function download(drive: PrivateDriveRepository, id: string) {
  const chunks: Uint8Array<ArrayBuffer>[] = [];
  let committed = false;
  await drive.download(id, {
    write: (chunk) => {
      chunks.push(chunk.slice());
      return Promise.resolve();
    },
    commit: () => {
      committed = true;
      return Promise.resolve();
    },
    abort: () => Promise.reject(new Error('unexpected download abort')),
  });
  expect(committed).toBe(true);
  const out = new Uint8Array(chunks.reduce((n, c) => n + c.length, 0));
  let offset = 0;
  for (const chunk of chunks) {
    out.set(chunk, offset);
    offset += chunk.length;
    chunk.fill(0);
  }
  return out;
}
const bytesOf = async (blob: Blob) => new Uint8Array(await blob.arrayBuffer());
const source = () =>
  new Blob([bytes('ARTIFICIAL PRIVATE DRIVE SOURCE ' + 'ñ 漢字 '.repeat(11000))]);
test('new private uploads replace by name, retain old ciphertext and clean captures only after catalog verification', async () => {
  const f = await fixture(),
    drive = f.open(),
    input = source();
  await drive.initialize(f.state);
  const first = await drive.upload('root', ' New.bin ', 'application/octet-stream', input),
    id = first.id as string;
  expect(first.version).toBe(1);
  expect(first.name).toBe('New.bin');
  expect(await download(drive, id)).toEqual(new Uint8Array(await input.arrayBuffer()));
  const prior = f
    .entries()
    .find(
      (e) =>
        e.record.role === 'manifest' &&
        json(storageJSONBytes(e.record.payload)).kind === 'org.sytue.file.v1',
    )!;
  const priorRequest = json(storageJSONBytes(prior.record.payload)).request as {
    object_id: string;
    revision_id: string;
    size_bytes: number;
  };
  const second = await drive.upload('root', 'New.bin', 'text/plain', new Blob());
  expect(second.id).toBe(id);
  expect(second.version).toBe(2);
  expect(await download(drive, id)).toHaveLength(0);
  expect(
    await f
      .repository()
      .files()
      .readRange(
        prior.reference,
        priorRequest.object_id,
        priorRequest.revision_id,
        0,
        priorRequest.size_bytes,
      ),
  ).toEqual(new Uint8Array(await input.arrayBuffer()));
  expect(await f.cache.listIDs()).toHaveLength(0);
  for (const cipher of f.blobs.values())
    expect(new TextDecoder().decode(cipher)).not.toContain('ARTIFICIAL PRIVATE DRIVE SOURCE');
  await drive.close();
  await f.close();
});
test('replacing an imported file preserves lineage, sensitivity and unknown numeric lexemes', async () => {
  const f = await fixture(),
    drive = f.open();
  await drive.initialize(f.state);
  const file = await drive.upload('root', 'Private file', 'text/plain', source());
  expect(file.id).toBe('file');
  expect(file.version).toBe(2);
  expect((file.label as { block_external_share: boolean }).block_external_share).toBe(true);
  expect(new TextDecoder().decode(await drive.readRaw('file', 'file'))).toContain(
    '900719925474099512345',
  );
  expect(await download(drive, 'file')).toEqual(new Uint8Array(await source().arrayBuffer()));
  await drive.close();
  await f.close();
});
test.each(['blob', 'body', 'content', 'index'])(
  'a lost %s ACK resumes from the encrypted source after restart and room rotation without selecting the file again',
  async (stage) => {
    const f = await fixture(),
      first = f.open();
    await first.initialize(f.state);
    let lost = false;
    f.hooks.blobAck = () => {
      if (stage === 'blob' && !lost) {
        lost = true;
        return Promise.reject(new Error('accepted block without ACK'));
      }
      return Promise.resolve();
    };
    f.hooks.recordAck = (record) => {
      const data = json(storageJSONBytes(record.payload));
      let match = false;
      if (stage === 'content')
        match = record.role === 'content' && data.kind === 'org.sytue.drive.entry.v1';
      if (record.role === 'index') {
        const meta = json(storageJSONBytes(data.metadata));
        match =
          (stage === 'index' && meta.kind === driveItemKind) ||
          (stage === 'body' &&
            meta.kind === 'org.sytue.drive.body.v1' &&
            meta.purpose === 'binary');
      }
      if (match && !lost) {
        lost = true;
        return Promise.reject(new Error('accepted record without ACK'));
      }
      return Promise.resolve();
    };
    await expect(
      first.upload('root', 'Pending.bin', 'application/octet-stream', source()),
    ).rejects.toThrow();
    expect(lost).toBe(true);
    await first.close();
    const drive = f.open({ room_id: '!rotated:matrix.test', device_id: 'DEVICE' });
    await drive.initialize(f.state);
    const result = await drive.resumeUploads();
    expect(result.failed).toHaveLength(0);
    expect(result.completed).toHaveLength(1);
    expect(await download(drive, result.completed[0]!.id as string)).toEqual(
      new Uint8Array(await source().arrayBuffer()),
    );
    expect(f.sends.every((s) => s.target.room_id === room)).toBe(true);
    expect(await f.cache.listIDs()).toHaveLength(0);
    await drive.close();
    await f.close();
  },
);
test('volver a subir el mismo fichero ya cambiado sube lo que se elige ahora, con claves nuevas', async () => {
  const f = await fixture(),
    drive = f.open();
  await drive.initialize(f.state);
  let lost = false;
  f.hooks.blobAck = () => {
    if (!lost) {
      lost = true;
      return Promise.reject(new Error('lost block ACK'));
    }
    return Promise.resolve();
  };
  await expect(
    drive.upload('root', 'Pending', 'text/plain', new Blob([bytes('first')])),
  ).rejects.toThrow();
  const before = f.writes.map((write) => write.id);
  const row = await drive.upload('root', 'Pending', 'text/plain', new Blob([bytes('other')]));
  // Pesa lo mismo y no es lo mismo: ni una sola escritura repite el sitio de la anterior.
  expect(f.writes.slice(before.length).some((write) => before.includes(write.id))).toBe(false);
  expect(row.version).toBe(1);
  expect(await download(drive, row.id as string)).toEqual(bytes('other'));
  expect(await drive.resumeUploads()).toEqual({ completed: [], failed: [] });
  expect(await f.cache.listIDs()).toHaveLength(0);
  await drive.close();
  await f.close();
});
test('lo que esperaba para una carpeta que se mandó a la papelera acaba en «Mi unidad»', async () => {
  const f = await fixture();
  await f.addFolder('parent', 'root', 'Parent');
  let moved = 0;
  const drive = f.open(undefined, undefined, undefined, () => moved++);
  await drive.initialize(f.state);
  await drive.upload('root', 'Pending.txt', 'text/plain', new Blob([bytes('de antes')]));
  let lost = false;
  f.hooks.blobAck = () => {
    if (!lost) {
      lost = true;
      return Promise.reject(new Error('lost ACK'));
    }
    return Promise.resolve();
  };
  await expect(drive.upload('parent', 'Pending.txt', 'text/plain', source())).rejects.toThrow();
  await drive.delete('folder', 'parent');
  const { completed, failed } = await drive.resumeUploads();
  expect(failed).toEqual([]);
  expect(moved).toBe(1);
  expect(completed.map((row) => [row.folder_id, row.name])).toEqual([['root', 'Pending (2).txt']]);
  expect(await download(drive, completed[0]!.id as string)).toEqual(await bytesOf(source()));
  expect(await f.cache.listIDs()).toHaveLength(0);
  await drive.close();
  await f.close();
});

test('one invalid pending job is isolated while another upload completes', async () => {
  const f = await fixture(),
    drive = f.open();
  await drive.initialize(f.state);
  f.hooks.blobAck = () => Promise.reject(new Error('lost ACK'));
  for (const name of ['Invalid', 'Valid'])
    await expect(drive.upload('root', name, 'text/plain', source())).rejects.toThrow();
  delete f.hooks.blobAck;
  const ids = await f.cache.listIDs(10, 'drive_upload_');
  expect(ids).toHaveLength(2);
  for (const id of ids) {
    const raw = (await f.cache.read(id))!;
    try {
      const intent = JSON.parse(new TextDecoder().decode(raw)) as {
        request: { name: string };
        target: { device_id: string };
      };
      if (intent.request.name === 'Invalid') {
        intent.target.device_id = 'FOREIGN';
        const changed = bytes(JSON.stringify(intent));
        await f.cache.write(id, changed);
        changed.fill(0);
      }
    } finally {
      raw.fill(0);
    }
  }
  const result = await drive.resumeUploads();
  expect(result.failed).toHaveLength(1);
  // El nombre de lo que sigue en el diario, para que la app diga QUÉ espera.
  // VISTO EN ROJO (2026-12-14), sin `name` en `failed`: «Expected: "Invalid"
  // Received: undefined».
  expect(result.failed[0]!.name).toBe('Invalid');
  expect(result.completed).toHaveLength(1);
  expect(result.completed[0]!.name).toBe('Valid');
  expect(await f.cache.listIDs(10, 'drive_upload_')).toHaveLength(1);
  await drive.close();
  await f.close();
});
test('an ambiguous source cleanup resumes an already confirmed catalog without reading removed source blocks', async () => {
  const f = await fixture(),
    drive = f.open();
  await drive.initialize(f.state);
  const discard = f.cache.delete.bind(f.cache);
  let lost = false;
  f.cache.delete = async (id) => {
    await discard(id);
    if (!lost && id.startsWith('stage_') && !/_\d+$/.test(id)) {
      lost = true;
      throw new Error('source marker delete accepted without ACK');
    }
  };
  await expect(drive.upload('root', 'Cleanup', 'text/plain', source())).rejects.toThrow();
  expect(lost).toBe(true);
  const sends = f.sends.length,
    writes = f.writes.length;
  const result = await drive.resumeUploads();
  expect(result.failed).toHaveLength(0);
  expect(result.completed).toHaveLength(1);
  expect(f.sends).toHaveLength(sends);
  expect(f.writes).toHaveLength(writes);
  expect(await f.cache.listIDs()).toHaveLength(0);
  await drive.close();
  await f.close();
});
test('lo que esperaba para un fichero que se renombró llega al fichero, con su nombre nuevo', async () => {
  const f = await fixture(),
    drive = f.open();
  await drive.initialize(f.state);
  f.hooks.blobAck = () => Promise.reject(new Error('lost ACK'));
  await expect(drive.upload('root', 'Private file', 'text/plain', source())).rejects.toThrow();
  delete f.hooks.blobAck;
  await drive.rename('file', 'file', 'Renamed while pending');
  const result = await drive.resumeUploads();
  expect(result.failed).toEqual([]);
  expect(result.completed).toHaveLength(1);
  expect(await drive.file('file')).toMatchObject({ name: 'Renamed while pending', version: 2 });
  expect((await drive.children('root')).files).toHaveLength(1);
  expect(await download(drive, 'file')).toEqual(await bytesOf(source()));
  await drive.close();
  await f.close();
});
test.each(['blob', 'index'])(
  'una subida cancelada en %s no deja nada a medias ni se termina sola después',
  async (stage) => {
    const f = await fixture(),
      drive = f.open(),
      parar = new AbortController();
    await drive.initialize(f.state);
    const cancelar = () => {
      if (parar.signal.aborted) return Promise.resolve();
      parar.abort();
      return Promise.reject(new Error('cancelado'));
    };
    f.hooks.blobAck = () => (stage === 'blob' ? cancelar() : Promise.resolve());
    f.hooks.recordAck = (record) => {
      if (stage !== 'index' || record.role !== 'index') return Promise.resolve();
      const meta = json(storageJSONBytes(json(storageJSONBytes(record.payload)).metadata));
      return meta.kind === driveItemKind ? cancelar() : Promise.resolve();
    };
    const input = source();
    await expect(
      drive.upload('root', 'Cancelado.bin', 'application/octet-stream', input, parar.signal),
    ).rejects.toThrow();
    expect(await f.cache.listIDs()).not.toHaveLength(0);
    const fila = await drive.discardUpload(
      'root',
      'Cancelado.bin',
      'application/octet-stream',
      input.size,
    );
    const nombres = (await drive.children('root')).files.map((x) => x.name);
    // Publicada la entrada, el fichero ya está subido entero: se dice, no se esconde.
    expect(fila?.name as string | undefined).toBe(stage === 'index' ? 'Cancelado.bin' : undefined);
    expect(nombres.includes('Cancelado.bin')).toBe(stage === 'index');
    expect(await f.cache.listIDs()).toHaveLength(0);
    expect((await drive.resumeUploads()).completed).toHaveLength(0);
    if (stage === 'index')
      expect(await download(drive, fila!.id as string)).toEqual(
        new Uint8Array(await input.arrayBuffer()),
      );
    expect(await drive.discardUpload('root', 'Nada.bin', 'text/plain', 3)).toBeUndefined();
    await drive.close();
    await f.close();
  },
);
test('guardar lo editado no pisa una versión que ya no es la que se abrió', async () => {
  const f = await fixture(),
    drive = f.open();
  await drive.initialize(f.state);
  const subir = (texto: string, expected?: { id: string; version: number; checksum: string }) =>
      drive.upload('root', 'Notas.txt', 'text/plain', new Blob([texto]), undefined, expected),
    abierta = (fila: Record<string, unknown>) => ({
      id: fila.id as string,
      version: fila.version as number,
      checksum: fila.checksum as string,
    });
  const una = abierta(await subir('uno')),
    dos = abierta(await subir('dos', una));
  expect(dos).toMatchObject({ id: una.id, version: 2 });
  await expect(subir('tarde', una)).rejects.toMatchObject({ reason: 'conflict' });
  expect(await f.cache.listIDs()).toHaveLength(0);
  expect(new TextDecoder().decode(await download(drive, una.id))).toBe('dos');
  // Borrado o renombrado mientras se editaba: tampoco se crea otro con ese nombre.
  await drive.rename('file', una.id, 'Otras.txt');
  await expect(subir('tarde', dos)).rejects.toMatchObject({ reason: 'conflict' });
  expect((await drive.children('root')).files.map((x) => x.name)).not.toContain('Notas.txt');
  await drive.close();
  await f.close();
});
// `uploadRetained` devuelve una promesa, y quien la llama recoge su fallo con `.catch`
// (Photos: «en la duda, espera»). Con el repositorio ya cerrado, su comprobación lanzaba
// ANTES de devolver la promesa, el `.catch` no la veía y la foto contaba como un fallo.
// VISTO EN ROJO (2026-12-14), con el método sin `async`: «Expected: false Received: true»
// en `lanzo`.
test('uploadRetained rechaza su promesa con el repositorio cerrado: nunca lanza antes', async () => {
  const f = await fixture(),
    drive = f.open();
  await drive.initialize(f.state);
  await drive.close();
  let lanzo = false;
  let promesa: Promise<boolean> | undefined;
  try {
    promesa = drive.uploadRetained('root', 'acta.txt', 'text/plain', 16);
  } catch {
    lanzo = true;
  }
  expect(lanzo).toBe(false);
  await expect(promesa!).rejects.toThrow();
  await f.close();
});
