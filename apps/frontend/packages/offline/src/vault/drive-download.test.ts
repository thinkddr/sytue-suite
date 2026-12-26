/* SPDX-License-Identifier: Apache-2.0 */
import { expect, test } from 'bun:test';
import { collectPrivateDriveFile } from './drive.js';

const MB = 1024 * 1024;

/**
 * VISTO EN ROJO (2026-12-24) juntando los trozos hasta el final: quedaban 160 MB descifrados
 * en la memoria de la página a la vez, y por eso el tope de descargar era de 128 MB.
 */
test('un fichero grande sale entero sin tenerlo todo en memoria', async () => {
  const size = 160 * MB + 5,
    alive = new Set<Uint8Array>(),
    seen: number[] = [];
  let most = 0;
  const slice = Uint8Array.prototype.slice;
  // Lo que se guarda es lo que devuelve `slice`; al soltarlo se pone a cero.
  Uint8Array.prototype.slice = function (this: Uint8Array, ...a: [number?, number?]) {
    const copy = slice.apply(this, a);
    alive.add(copy);
    for (const old of alive) if (old !== copy && old[0] === 0) alive.delete(old);
    most = Math.max(most, alive.size);
    return copy;
  } as typeof slice;
  try {
    const blob = await collectPrivateDriveFile({
      size,
      maximum: 4096 * MB,
      type: 'video/mp4',
      progress: (bytes) => seen.push(bytes),
      run: async (sink) => {
        for (let at = 0; at < size; at += MB)
          await sink.write(new Uint8Array(Math.min(MB, size - at)).fill((at / MB) % 250 || 1));
        await sink.commit();
      },
    });
    expect([blob.size, blob.type]).toEqual([size, 'video/mp4']);
    expect(new Uint8Array(await blob.slice(77 * MB, 77 * MB + 1).arrayBuffer())[0]).toBe(77);
    expect(new Uint8Array(await blob.slice(size - 1).arrayBuffer())[0]).toBe(160);
  } finally {
    Uint8Array.prototype.slice = slice;
  }
  expect(most).toBeLessThanOrEqual(9);
  expect(seen.at(-1)).toBe(size);
});

test('lo que no llega entero no se entrega', async () => {
  const run = collectPrivateDriveFile({
    size: 10,
    maximum: 10,
    type: '',
    run: async (sink) => {
      await sink.write(new Uint8Array(9));
      await sink.commit();
    },
  });
  await expect(run).rejects.toThrow();
});
