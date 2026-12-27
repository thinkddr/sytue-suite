/* SPDX-License-Identifier: Apache-2.0 */
/** Artificial device/gateway plumbing shared by file and domain conformance tests. */
import type { EncryptedOfflineValues } from '../encrypted-storage.js';
import { encryptedStorageMemory } from '../encrypted-storage-fixture.js';
import { StorageJobs } from './storage-jobs.js';
import { StorageRepository } from './storage-repository.js';
import type { StorageErasureRequest, StorageErasureSource } from './storage-erasure.js';
import {
  sameStorageRecord,
  storageJSONBytes,
  StorageRecordError,
  type StorageRecord,
  type StorageRecordEntry,
  type StoragePublicationTarget,
} from './storage.js';
import { digest } from './storage-file-codec.js';
import type { MatrixReference, MatrixStorageScope } from './types.js';
import type { StorageBlobPort } from './storage-files.js';
/** Lo que cada equipo tiene suyo: sin su propia cola, dos nunca escribirían a la vez. */
export interface ArtificialDevice {
  queue: StorageJobs;
  cache: EncryptedOfflineValues;
}
/** Los ids no se repiten nunca: ni tras borrar registros, ni entre dos equipos de una prueba. */
let sequence = 0;
export function storageWriteFixture(
  scope: MatrixStorageScope = { tenant: 'acme', subject: 'person', product: 'drive' },
  target: StoragePublicationTarget = { room_id: '!private:matrix.test', device_id: 'DEVICE' },
  retainedCache?: EncryptedOfflineValues,
) {
  const memory = encryptedStorageMemory(),
    cache = retainedCache ?? memory.create('leased-device', 'uploads');
  const blobs = new Map<string, Uint8Array<ArrayBuffer>>(),
    records = new Map<string, StorageRecord>(),
    transactions = new Map<string, MatrixReference>();
  const references = new Map<string, MatrixReference>();
  const writes: { id: string; hash: string }[] = [],
    sends: { transaction: string; target: StoragePublicationTarget; payload: unknown }[] = [];
  const jobs = new StorageJobs();
  const hooks: {
    prepare?: () => Promise<void>;
    history?: () => void;
    blobAck?: () => Promise<void>;
    recordAck?: (record: StorageRecord) => Promise<void>;
    read?: (id: string) => Promise<void>;
    /** Justo antes de que el servidor mire un borrado: otro equipo que escribe. */
    erase?: () => Promise<void>;
    /** Con el borrado ya hecho: la respuesta que se pierde. */
    eraseAck?: () => Promise<void>;
    /** Cuántos elementos de `source` conserva el servidor tras el borrado. */
    eraseSourceRetained?: (source: readonly StorageErasureSource[]) => number;
  } = {};
  /** Los borrados definitivos que se aplicaron, en orden. */
  const erases: StorageErasureRequest[] = [],
    forgotten: string[] = [];
  // Como la bóveda: la versión sube con cada escritura.
  let version = 0;
  const publish = (reference: MatrixReference, record: StorageRecord) => {
    version++;
    records.set(reference.event_id, structuredClone(record));
    references.set(reference.event_id, reference);
  };
  let open = true;
  const repository = (
    publication = target,
    rooms = [target.room_id, '!rotated:matrix.test'],
    externalBlobs?: StorageBlobPort,
    { queue, cache: journal }: ArtificialDevice = { queue: jobs, cache },
  ) =>
    new StorageRepository(
      scope,
      {
        rooms,
        publication,
        prepare: async () => {
          await hooks.prepare?.();
        },
        run: (name, action, signal) => queue.run(name, action, signal),
        exclusive: (action, signal) => queue.exclusive('catalog', action, signal),
        assertOpen: () => {
          if (!open) throw new Error('closed artificial device');
        },
        put: async (transaction, record, destination) => {
          const selected = destination ?? publication;
          const key = JSON.stringify([selected.device_id, selected.room_id, transaction]);
          sends.push({
            transaction,
            target: structuredClone(selected),
            payload: JSON.parse(
              new TextDecoder().decode(storageJSONBytes(record.payload)),
            ) as unknown,
          });
          let reference = transactions.get(key);
          if (reference) {
            if (!sameStorageRecord(records.get(reference.event_id)!, record))
              throw new Error('transaction reused with changed content');
          } else {
            reference = { room_id: selected.room_id, event_id: '$w' + ++sequence };
            publish(reference, record);
            transactions.set(key, reference);
          }
          await hooks.recordAck?.(record);
          return structuredClone(reference);
        },
        read: (ref) => {
          const record = records.get(ref.event_id);
          if (record) return Promise.resolve(structuredClone(record));
          const missing = new StorageRecordError();
          missing.check = 'get_404_pq_vault_not_found';
          return Promise.reject(missing);
        },
        // Las reglas de `POST …/erase` que importan al cliente. Un commit de índice en la
        // lista no lo ve el servidor de verdad; aquí rompe la prueba.
        erasure: {
          version: () => Promise.resolve(version),
          parts: (reference) => Promise.resolve([reference]),
          send: async (request) => {
            await hooks.erase?.();
            if (request.version !== version)
              throw Object.assign(new Error('pq_vault_changed'), { reason: 'changed' });
            for (const id of request.records)
              if (records.get(id)?.role === 'index') throw new Error('an index commit was erased');
            for (const { record } of request.commits)
              publish({ room_id: target.room_id, event_id: '$w' + ++sequence }, record);
            for (const id of request.records) {
              records.delete(id);
              references.delete(id);
            }
            for (const id of request.blobs) blobs.delete(id);
            erases.push(structuredClone(request));
            version = request.version + 1;
            const sourceRetained = hooks.eraseSourceRetained?.(request.source) ?? 0;
            await hooks.eraseAck?.();
            return { version, ...(sourceRetained > 0 ? { sourceRetained } : {}) };
          },
          forget: (events) => {
            forgotten.push(...events);
            return Promise.resolve();
          },
        },
        history: (room, cursor, limit) => {
          hooks.history?.();
          const all = [...references.values()].filter((ref) => ref.room_id === room).reverse(),
            offset = Number(cursor ?? 0),
            page = all.slice(offset, offset + limit);
          return Promise.resolve({
            entries: page.map((reference) => ({
              reference,
              record: structuredClone(records.get(reference.event_id)!),
            })),
            scanned: page.length,
            next: offset + page.length < all.length ? String(offset + page.length) : null,
          });
        },
      },
      externalBlobs ?? {
        read: async (id) => {
          await hooks.read?.(id);
          const data = blobs.get(id);
          if (!data) throw new Error('missing artificial block');
          return data.slice();
        },
        write: async (id, data) => {
          const hash = await digest(data);
          writes.push({ id, hash });
          const existing = blobs.get(id);
          if (existing && (await digest(existing)) !== hash)
            throw new Error('immutable provider conflict');
          blobs.set(id, data.slice());
          await hooks.blobAck?.();
          return { id, product: scope.product, size_bytes: data.length, sha256: hash };
        },
      },
      journal,
    );
  const journal = async () => {
    const bytes = await cache.read('j_job');
    try {
      return bytes
        ? (JSON.parse(new TextDecoder().decode(bytes)) as Record<string, unknown>)
        : null;
    } finally {
      bytes?.fill(0);
    }
  };
  return {
    entries: () =>
      [...references.values()].map((reference) => ({
        reference: structuredClone(reference),
        record: structuredClone(records.get(reference.event_id)!),
      })),
    seed: (entry: StorageRecordEntry) => {
      if (records.has(entry.reference.event_id)) throw new Error('duplicate fixture event');
      publish(structuredClone(entry.reference), entry.record);
    },
    erases,
    forgotten,
    memory,
    cache,
    blobs,
    records,
    transactions,
    writes,
    sends,
    jobs,
    hooks,
    /** El servidor ya no tiene ese registro, ni lo lista. */
    lose: (event: string) => {
      records.delete(event);
      references.delete(event);
    },
    /** Otro equipo de la misma persona, sobre la misma bóveda. */
    device: (name: string): ArtificialDevice => ({
      queue: new StorageJobs(),
      cache: memory.create(name, 'uploads'),
    }),
    repository,
    journal,
    close: () => {
      open = false;
      return jobs.close();
    },
  };
}
