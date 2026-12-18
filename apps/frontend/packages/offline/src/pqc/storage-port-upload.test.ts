/* SPDX-License-Identifier: Apache-2.0 */
import { expect, test } from 'bun:test';
import { PqcStoragePort } from './storage-port.js';
import { encodeHostJSON } from './host-codec.js';
import { storageWriteFixture } from '../matrix/storage-write-fixture.js';
import { storageSourceBlockBytes } from '../matrix/storage-file-upload.js';
import { encodeStorageJSON } from '../matrix/storage.js';

// El subidor pide bloques cifrados enteros (hasta 8 MiB) y el núcleo no da más de
// 256 KiB por lectura (`ChunkBytes`, `Sources.Read`). Pidiéndolo de una vez, todo correo
// de más de 256 KiB fallaba al subir con `storage.file.upload…core.rechazado`
// (2026-11-29). Visto en rojo sin las lecturas por trozos.
test('a source larger than one core read uploads through core-sized reads', async () => {
  const f = storageWriteFixture({ tenant: 'acme', subject: 'person', product: 'mail' }),
    repository = f.repository(),
    size = 3 * storageSourceBlockBytes + 17,
    bytes = new Uint8Array(size).map((_, n) => n % 251),
    reads: number[] = [];
  const runtime = {
    invoke: (call: { operation: string; input: Uint8Array }) => {
      expect(call.operation).toBe('core.source.read');
      const { offset, length } = JSON.parse(new TextDecoder().decode(call.input)) as {
        offset: number;
        length: number;
      };
      reads.push(length);
      if (length > storageSourceBlockBytes) return Promise.reject(new Error('crypto_rejected'));
      return Promise.resolve(bytes.slice(offset, offset + length));
    },
  };
  const port = new PqcStoragePort(
    repository,
    runtime as unknown as ConstructorParameters<typeof PqcStoragePort>[1],
    () => 'f'.repeat(64),
  );
  const reply = await port.handlers['storage.file.upload']!(
    encodeHostJSON({
      job: 'job',
      source: 'a'.repeat(64),
      request: {
        object_id: 'object',
        revision_id: 'revision',
        size_bytes: size,
        metadata: encodeStorageJSON(new TextEncoder().encode('{}')),
      },
      target: { room_id: '!private:matrix.test', device_id: 'DEVICE' },
    }),
    { scope: repository.scope, signal: new AbortController().signal, assertOpen: () => {} },
  );
  expect(reply.byteLength).toBeGreaterThan(0);
  expect(Math.max(...reads)).toBe(storageSourceBlockBytes);
  // Los trozos de cada bloque cubren el bloque entero, sin huecos.
  expect(reads.reduce((total, n) => total + n, 0) % size).toBe(0);
});
