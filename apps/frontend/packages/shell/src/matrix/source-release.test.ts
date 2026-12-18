/* SPDX-License-Identifier: Apache-2.0 */
import { expect, test } from 'bun:test';
import { isSourceReleaseProduct, sourceReleaseClient } from './source-release.js';

const actor = '11111111-1111-4111-8111-111111111111';
const epoch = '0d3f5a1e-6b2c-4c1d-9e8f-7a6b5c4d3e2f';

test('Drive suelta su fuente por la ruta de su BFF; el resto, por la común', async () => {
  const urls: string[] = [];
  const fetchImpl = async (input: string, init?: RequestInit) => {
    urls.push(input + ' ' + (init?.method ?? 'GET'));
    if (input.endsWith('/auth/session'))
      return Response.json({
        owner: {
          v: 1,
          actor,
          tenant: 'acme',
          client_id: 'sytue-drive',
          generation: 'a'.repeat(64),
        },
      });
    if (input.endsWith('/release')) return Response.json({ mode: 'legacy' });
    return Response.json({ mode: 'frozen', epoch });
  };
  for (const [product, basePath, root] of [
    ['drive', '/drive', '/drive/api/matrix/storage/migration'],
    ['calendar', '/drive', '/drive/api/private-storage/migration'],
    // Sin estar en la lista, el aviso de Photos no se pinta (SourceReleaseNotice).
    // VISTO EN ROJO (2026-12-06) sin 'photos' en sourceReleaseProducts: «Expected:
    // true Received: false».
    ['photos', '/photos', '/photos/api/private-storage/migration'],
  ] as const) {
    expect(isSourceReleaseProduct(product)).toBe(true);
    urls.length = 0;
    const client = sourceReleaseClient({
      basePath,
      actor,
      tenant: 'acme',
      product,
      fetchImpl,
    });
    // Con la generación de la sesión comprobada: vaciar el Drive la manda con la
    // época (D17), y el BFF ata a ella el soltar.
    // VISTO EN ROJO (2026-12-13) devolviendo solo modo y época: «- "session": "aaaa…"».
    expect(await client.frozen()).toEqual({ mode: 'frozen', epoch, session: 'a'.repeat(64) });
    expect(await client.release(epoch)).toBe('released');
    expect(urls.filter((u) => !u.includes('/auth/session'))).toEqual([
      root + ' GET',
      root + '/release POST',
    ]);
  }
});

test('soltar durante una fusión de la organización tiene su propio resultado', async () => {
  // Lo que conteste el servicio al POST de soltar, en orden.
  const answers: { status: number; code: string }[] = [];
  const fetchImpl = async (input: string) => {
    if (input.endsWith('/auth/session'))
      return Response.json({
        owner: {
          v: 1,
          actor,
          tenant: 'acme',
          client_id: 'sytue-notes',
          generation: 'a'.repeat(64),
        },
      });
    const next = answers.shift()!;
    return Response.json({ error: { code: next.code } }, { status: next.status });
  };
  const client = sourceReleaseClient({
    basePath: '/notes',
    actor,
    tenant: 'acme',
    product: 'notes',
    fetchImpl,
  });
  // VISTO EN ROJO (2026-12-13) sin mirar el 503: «Expected: "merging" Received:
  // "failed"».
  answers.push({ status: 503, code: 'private_storage_admission_closed' });
  expect(await client.release(epoch)).toBe('merging');
  // Solo ese código: otro 503 (un servicio caído) sigue siendo un fallo, y el mismo
  // código con otro estado no es una fusión.
  // VISTO EN ROJO (2026-12-13) mirando solo el código: «Expected: "failed" Received:
  // "merging"» en el 409.
  answers.push({ status: 503, code: 'unavailable' });
  expect(await client.release(epoch)).toBe('failed');
  answers.push({ status: 409, code: 'private_storage_admission_closed' });
  expect(await client.release(epoch)).toBe('failed');
});
