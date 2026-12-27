/* SPDX-License-Identifier: Apache-2.0 */
/**
 * Drive sobre la bóveda de punta a punta (v3.24.0, 2026-11-24): la puerta de Drive
 * (`createPrivateDriveGate`) con una `PqVault` de verdad sobre un servidor de
 * mentira (registros cifrados con el núcleo de pruebas) y la fuente del servidor
 * con sus originales. Lo que dejan las importaciones que se cortan o se cruzan ya
 * no deja la bóveda sin abrir. Datos artificiales.
 */
import { expect, test } from 'bun:test';
import type { LegacyMigrationState, LegacySourceRow } from '@sytue/config/matrix';
import type { EncryptedOfflinePort } from '../encrypted-storage.js';
import { encryptedStorageMemory } from '../encrypted-storage-fixture.js';
import { migrationSourceFixture } from '../matrix/private-drive-migration-fixture.js';
import { driveItemKind, json } from '../matrix/private-drive-codec.js';
import { digest } from '../matrix/storage-file-codec.js';
import { encodeStorageJSON, storageJSONBytes } from '../matrix/storage.js';
import {
  consumerPrivateDriveFailure,
  createPrivateDriveGate,
  openConsumerPrivateDrive,
  type PrivateDriveSource,
} from './drive.js';
import { PqVault, type PqVaultOpenOptions } from './pq-vault.js';
import { createHarness, createMockCore } from './pq-vault-fixture.js';

const scope = { tenant: 'acme', subject: 'user-1', product: 'drive' as const };
const root = 'f0000000-0000-4000-8000-000000000001';
const files = [
  { id: '0b3c6f9e-5d1a-4c2b-9e7f-1a2b3c4d5f60', size: 1117 },
  { id: '0b3c6f9e-5d1a-4c2b-9e7f-1a2b3c4d5f61', size: 351641 },
  { id: '0b3c6f9e-5d1a-4c2b-9e7f-1a2b3c4d5f62', size: 2048 },
];
const raw = (value: unknown) => encodeStorageJSON(new TextEncoder().encode(JSON.stringify(value)));

/** El servidor de Drive (bóveda y fuente congelable) y cómo abrir un cliente nuevo. */
async function bench() {
  const rows: LegacySourceRow[] = [
    { kind: 'folder', id: root, payload: raw({ id: root, name: '', is_root: true }) },
  ];
  const blobs: Record<string, string> = {};
  for (const [i, file] of files.entries()) {
    const data = new Uint8Array(file.size).fill(i + 1);
    blobs['file/' + file.id] = Buffer.from(data).toString('base64');
    rows.push({
      kind: 'file',
      id: file.id,
      payload: raw({
        id: file.id,
        folder_id: root,
        name: `f${i}.bin`,
        size_bytes: file.size,
        checksum: await digest(data),
        version: 1,
      }),
    });
  }
  const state: LegacyMigrationState = { scope, mode: 'legacy', rows: 0, blobs: 0 };
  const server = createHarness(),
    core = createMockCore(),
    origin = await migrationSourceFixture(scope, { state, rows, blobs }),
    cipher = new Map<string, Uint8Array>();
  let failRecordAt = -1,
    posts = 0;
  const writes: string[] = [];
  // Sin objeto delante, como lo llama el navegador (ver el arnés).
  const servir = server.fetchImpl;
  const fetchImpl = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = new URL(String(input), 'https://drive.sytue.eu');
    const method = (init?.method ?? 'GET').toUpperCase();
    if (method !== 'GET') writes.push(`${method} ${url.pathname}`);
    if (url.pathname === '/drive/api/pq-vault/records' && method === 'POST') {
      // Un cliente que se cierra a mitad: lo que no llegó no se guarda.
      if (++posts === failRecordAt) return new Response(null, { status: 503 });
    }
    return servir(input, init);
  }) as typeof fetch;
  const source = (): PrivateDriveSource =>
    ({
      ...origin.source,
      readCipherBlob: (_scope: unknown, id: string) =>
        Promise.resolve(cipher.get(id)!.slice() as Uint8Array<ArrayBuffer>),
      putCipherBlob: async (_scope: unknown, id: string, bytes: Uint8Array) => {
        writes.push(`PUT blob/${id}`);
        const copy = bytes.slice();
        cipher.set(id, copy);
        return { id, product: 'drive', size_bytes: copy.length, sha256: await digest(copy) };
      },
    }) as unknown as PrivateDriveSource;
  /**
   * Abre la bóveda contra este servidor. Con `puerto`, sobre ese almacén del dispositivo
   * (el mismo diario que otra app del mismo navegador); sin él, sobre uno nuevo y vacío.
   */
  const abrir = (options: Partial<PqVaultOpenOptions> = {}, puerto?: EncryptedOfflinePort) =>
    PqVault.open({
      actor: 'user-1',
      tenant: 'acme',
      product: 'drive',
      basePath: '/drive',
      ...options,
      fetchImpl,
      bridge: server.bridge,
      // El núcleo de pruebas guarda sus identidades: lo comparten los clientes.
      createCore: () =>
        ({
          invoke: core.invoke.bind(core),
          close: () => {},
          closeAndDrain: () => Promise.resolve(),
        }) as never,
      offlinePort: puerto ?? encryptedStorageMemory().port,
    });
  /** Un cliente nuevo (otra pestaña u otro navegador): su propio diario, vacío, o `puerto`. */
  const client = async (puerto?: EncryptedOfflinePort) => {
    const vault = await abrir({}, puerto);
    const gate = createPrivateDriveGate({ actor: 'user-1', tenant: 'acme', source });
    const open = async () => {
      await gate.host.prepare(vault, new AbortController().signal);
      return gate.current(vault).repository;
    };
    const close = async () => {
      await gate.host.close(vault);
      await vault.closeAndDrain();
    };
    /** Lo que ve la app: la sesión de la puerta, con lo que sigue esperando. */
    const session = () => gate.current(vault);
    return { vault, open, close, session };
  };
  /** Las filas de Drive con más de una cabeza en la bóveda. */
  const duplicated = async () => {
    const c = await client();
    try {
      const counts = new Map<string, number>();
      for (const v of await c.vault.storage().catalog()) {
        if (json(storageJSONBytes(v.commit.metadata, 8 << 10)).kind !== driveItemKind) continue;
        counts.set(v.object_id, (counts.get(v.object_id) ?? 0) + 1);
      }
      return [...counts.values()].filter((n) => n > 1).length;
    } finally {
      await c.close();
    }
  };
  return {
    server,
    origin,
    source,
    abrir,
    client,
    duplicated,
    writes,
    failAt: (n: number) => {
      posts = 0;
      failRecordAt = n;
    },
  };
}

test('una importación cortada a medias la termina otro cliente sin su diario, sin congelar otra época', async () => {
  const b = await bench();
  // El primero congela la fuente con su época, publica el primer fichero y el
  // cuerpo del segundo, y se corta (como el nativo del registro de producción).
  b.failAt(7);
  const first = await b.client();
  await expect(first.open()).rejects.toThrow();
  await first.close();
  b.failAt(-1);
  expect(b.origin.state.mode).toBe('frozen');
  const epoch = b.origin.state.epoch;
  const other = await b.client();
  const drive = await other.open();
  expect((await drive.root()).id).toBe(root);
  for (const file of files) expect((await drive.file(file.id)).id).toBe(file.id);
  expect(b.origin.state.epoch).toBe(epoch);
  expect(b.origin.calls.begin).toBe(1);
  await other.close();
});

test('dos clientes que abren Drive a la vez (sin congelar y a medias) abren los dos, y después también', async () => {
  const b = await bench();
  const [a, c] = [await b.client(), await b.client()];
  // Los dos ven la fuente sin congelar: uno pierde la carrera al congelarla y
  // sigue con la época del otro; los dos copian las mismas filas a la vez.
  const opened = await Promise.allSettled([a.open(), c.open()]);
  expect(opened.map((r) => r.status)).toEqual(['fulfilled', 'fulfilled']);
  await a.close();
  await c.close();
  expect(await b.duplicated()).toBe(0);
  const later = await b.client();
  expect((await (await later.open()).root()).id).toBe(root);
  await later.close();
});

test('dos clientes que terminan a la vez una importación a medias no dejan la bóveda en conflicto', async () => {
  const b = await bench();
  b.failAt(3);
  const first = await b.client();
  await expect(first.open()).rejects.toThrow();
  await first.close();
  b.failAt(-1);
  const [a, c] = [await b.client(), await b.client()];
  const opened = await Promise.allSettled([a.open(), c.open()]);
  expect(opened.map((r) => r.status)).toEqual(['fulfilled', 'fulfilled']);
  await a.close();
  await c.close();
  const later = await b.client();
  const drive = await later.open();
  expect((await drive.root()).id).toBe(root);
  for (const file of files) expect((await drive.file(file.id)).id).toBe(file.id);
  await later.close();
  expect(await b.duplicated()).toBe(0);
});

test('los turnos exclusivos de la bóveda que se solapan esperan su turno, sin bloquear los siguientes', async () => {
  const b = await bench();
  const c = await b.client();
  const storage = c.vault.storage();
  let release!: () => void;
  const held = new Promise<void>((resolve) => {
    release = resolve;
  });
  const order: string[] = [];
  const first = storage.exclusive(async () => {
    await held;
    order.push('first');
  });
  const second = storage.exclusive(() => {
    order.push('second');
    return Promise.resolve();
  });
  release();
  await Promise.all([first, second]);
  const third = await Promise.race([
    storage.exclusive(() => Promise.resolve('third')),
    new Promise((resolve) => setTimeout(() => resolve('blocked'), 1000)),
  ]);
  expect(order).toEqual(['first', 'second']);
  expect(third).toBe('third');
  await c.close();
});

// Con Drive ya abierto, una fusión cierra la organización: services/drive contesta el
// 503 de la valla a cualquier escritura en la bóveda (los registros), aunque los bloques
// cifrados sí suben. Crear, renombrar, borrar y subir fallan con `merging`, que las apps
// consumidoras reconocen como tal (`consumerPrivateDriveFailure`) y no como un fallo
// suyo. Y la subida que choca no se pierde: queda en el diario de la bóveda y, cuando la
// fusión acaba, reanudarla la publica sin volver a elegir el fichero.
//
// VISTO EN ROJO (2026-12-14), sin `fusionEnCurso` en `consumerPrivateDriveFailure`:
// «- "motivo": "merging", + "motivo": "failed"» ya en la primera escritura (`crear`).
test('con Drive abierto, una fusión para cada escritura como `merging` y la subida espera en el diario', async () => {
  const b = await bench();
  const c = await b.client();
  const drive = await c.open();
  b.server.setAdmissionClosed(true);
  const escrituras: [string, Promise<unknown>][] = [
    ['crear', drive.createFolder(root, 'Nueva')],
    ['subir', drive.upload(root, 'acta.txt', 'text/plain', new Blob(['acta de la junta']))],
    ['renombrar', drive.rename('file', files[0]!.id, 'otro.bin')],
    ['borrar', drive.delete('file', files[1]!.id)],
  ];
  for (const [que, escritura] of escrituras) {
    const fallo = await escritura.then(
      () => null,
      (error: unknown) => error,
    );
    expect({ que, motivo: consumerPrivateDriveFailure(fallo) }).toEqual({ que, motivo: 'merging' });
  }
  expect((await drive.children(root)).files.map((f) => f.name)).toEqual([
    'f0.bin',
    'f1.bin',
    'f2.bin',
  ]);
  b.server.setAdmissionClosed(false);
  await drive.resumeUploads();
  expect((await drive.children(root)).files.map((f) => f.name)).toEqual([
    'acta.txt',
    'f0.bin',
    'f1.bin',
    'f2.bin',
  ]);
  await c.close();
});

// Reanudar devolvía lo que no terminaba y nadie lo miraba: con la fusión en curso la
// subida seguía en el diario sin que la app pudiera decir qué esperaba, y un fallo de
// otra clase dejaba `uploadFailed` en falso, sin rojo. Ahora la sesión dice qué sigue
// en el diario y por qué; la fusión no es un fallo y lo demás sí, con su nombre.
//
// Con su tamaño: el nombre no lleva la carpeta, y la app lo necesita para no tomar por
// la misma dos subidas que solo se llaman igual.
//
// VISTO EN ROJO (2026-12-14), con `resume` sin mirar `failed`: `pendientes` llegaba
// `undefined` en la primera reanudación y, sin mirar eso, el fallo que no es la fusión
// dejaba «uploadFailed — Expected: true, Received: false». Y sin pasar el tamaño a
// `pendientes`: «expect(received).toEqual(expected)» sin el `tamano: 16`.
test('reanudar con la fusión en curso dice qué sigue esperando sin rojo; otro fallo, en rojo y con su nombre', async () => {
  const b = await bench();
  const c = await b.client();
  const drive = await c.open();
  b.server.setAdmissionClosed(true);
  await expect(
    drive.upload(root, 'acta.txt', 'text/plain', new Blob(['acta de la junta'])),
  ).rejects.toThrow();
  const sesion = c.session();
  await sesion.resume();
  expect(sesion.pendientes).toEqual([{ nombre: 'acta.txt', tamano: 16, fusion: true }]);
  expect(sesion.uploadFailed).toBe(false);

  b.server.setAdmissionClosed(false);
  b.failAt(1);
  await sesion.resume();
  expect(sesion.pendientes).toEqual([{ nombre: 'acta.txt', tamano: 16, fusion: false }]);
  expect(sesion.uploadFailed).toBe(true);

  // Nada se perdió por el camino: sin fallos, la misma entrada del diario se publica.
  b.failAt(-1);
  await sesion.resume();
  expect(sesion.pendientes).toEqual([]);
  expect(sesion.uploadFailed).toBe(false);
  expect((await drive.children(root)).files.map((f) => f.name)).toContain('acta.txt');
  await c.close();
});

// Photos y la ofimática abren el Drive de la bóveda como apps que solo lo consumen, y
// abrirlo reanuda el diario del dispositivo: lo que Drive (u otra app) dejó a medias.
// Antes lo reanudaban en silencio, porque `ConsumerPrivateDrive` no decía qué seguía sin
// subir; solo Drive lo enseñaba. Ahora `diario` lo dice como a Drive: nombre, tamaño y si
// es la fusión. Y `uploadRetained` dice si la subida que chocó quedó a cargo del diario
// (la termina cualquier reanudación) o ya se publicó.
//
// VISTO EN ROJO (2026-12-14), con `openConsumerPrivateDrive` anterior: «undefined is not
// an object (evaluating 'consumidora.diario.pendientes')»; y sin `uploadRetained` en el
// repositorio, «drive.uploadRetained is not a function».
test('una app que consume el Drive ve lo que su reanudación deja en el diario', async () => {
  const b = await bench();
  const puerto = encryptedStorageMemory().port;
  const c = await b.client(puerto);
  const drive = await c.open();
  b.server.setAdmissionClosed(true);
  await expect(
    drive.upload(root, 'acta.txt', 'text/plain', new Blob(['acta de la junta'])),
  ).rejects.toThrow();
  expect(await drive.uploadRetained(root, 'acta.txt', 'text/plain', 16)).toBe(true);
  // Otra subida con el mismo nombre y otro tamaño es otra identidad: no está.
  expect(await drive.uploadRetained(root, 'acta.txt', 'text/plain', 17)).toBe(false);
  await c.close();

  const consumidora = await openConsumerPrivateDrive({
    actor: 'user-1',
    tenant: 'acme',
    basePath: '/drive',
    source: b.source,
    open: (o) => b.abrir(o, puerto),
  });
  await consumidora.reanudado;
  expect(consumidora.diario.pendientes).toEqual([{ nombre: 'acta.txt', tamano: 16, fusion: true }]);
  expect(consumidora.diario.uploadFailed).toBe(false);

  b.server.setAdmissionClosed(false);
  await consumidora.diario.resume();
  expect(consumidora.diario.pendientes).toEqual([]);
  expect((await consumidora.repository.children(root)).files.map((f) => f.name)).toContain(
    'acta.txt',
  );
  expect(await consumidora.repository.uploadRetained(root, 'acta.txt', 'text/plain', 16)).toBe(
    false,
  );
  await consumidora.close();
});

// La portada solo LEE la actividad reciente de «Mi unidad» (ADR 0078): con `reanudar: false`
// abre la bóveda existente para leer `recent()` sin reanudar el diario ni lanzar ninguna
// escritura HTTP (ni POST de registros ni PUT de bloques o claves).
test('openConsumerPrivateDrive con reanudar: false lee recientes sin reanudar subidas pendientes ni escribir', async () => {
  const b = await bench();
  const puerto = encryptedStorageMemory().port;
  const c = await b.client(puerto);
  const drive = await c.open();
  b.server.setAdmissionClosed(true);
  await expect(
    drive.upload(root, 'acta.txt', 'text/plain', new Blob(['acta de la junta'])),
  ).rejects.toThrow();
  await c.close();

  // La fusión ya acabó: una apertura normal publicaría `acta.txt`, pero `reanudar: false`
  // no toca el diario ni escribe nada en el servidor.
  b.server.setAdmissionClosed(false);
  b.writes.length = 0;

  const soloLectura = await openConsumerPrivateDrive({
    actor: 'user-1',
    tenant: 'acme',
    basePath: '/drive',
    source: b.source,
    open: (o) => b.abrir(o, puerto),
    reanudar: false,
  });
  await soloLectura.reanudado;

  const recientes = await soloLectura.repository.recent();
  expect(
    recientes.items.map(({ row }) => String(row.name)).sort((a, b) => a.localeCompare(b)),
  ).toEqual(['f0.bin', 'f1.bin', 'f2.bin']);
  expect(soloLectura.diario.pendientes).toEqual([]);
  expect(soloLectura.diario.uploadFailed).toBe(false);
  expect(await soloLectura.repository.uploadRetained(root, 'acta.txt', 'text/plain', 16)).toBe(
    true,
  );
  expect(b.writes).toEqual([]);
  await soloLectura.close();

  // Comprobación en negativo: el modo por defecto (sin `reanudar: false`) SÍ la publica.
  const conReanudacion = await openConsumerPrivateDrive({
    actor: 'user-1',
    tenant: 'acme',
    basePath: '/drive',
    source: b.source,
    open: (o) => b.abrir(o, puerto),
  });
  await conReanudacion.reanudado;
  expect((await conReanudacion.repository.recent()).items.map(({ row }) => row.name)).toContain(
    'acta.txt',
  );
  await conReanudacion.close();
});

test('openConsumerPrivateDrive con reanudar: false nunca crea bóveda ni importa si falta', async () => {
  const b = await bench();
  b.writes.length = 0;

  // Sin bóveda creada todavía: falla como `pending` (`PqVaultError('missing')`), sin escribir.
  const sinBoveda = await openConsumerPrivateDrive({
    actor: 'user-1',
    tenant: 'acme',
    basePath: '/drive',
    source: b.source,
    open: (o) => b.abrir(o),
    reanudar: false,
  }).then(
    () => null,
    (error: unknown) => error,
  );
  expect(consumerPrivateDriveFailure(sinBoveda)).toBe('pending');
  expect(b.origin.calls.begin).toBe(0);
  expect(b.writes).toEqual([]);

  // Con bóveda creada pero sin recibo de migración (`legacy`): tampoco congela ni importa.
  const duena = await b.abrir();
  await duena.closeAndDrain();
  b.writes.length = 0;

  const sinRecibo = await openConsumerPrivateDrive({
    actor: 'user-1',
    tenant: 'acme',
    basePath: '/drive',
    source: b.source,
    open: (o) => b.abrir(o),
    reanudar: false,
  }).then(
    () => null,
    (error: unknown) => error,
  );
  expect(consumerPrivateDriveFailure(sinRecibo)).toBe('pending');
  expect(b.origin.state.mode).toBe('legacy');
  expect(b.origin.calls.begin).toBe(0);
  expect(b.writes).toEqual([]);
});
