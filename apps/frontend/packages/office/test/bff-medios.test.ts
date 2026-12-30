/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * /api/media: el audio de la narración. Las mismas reglas que el resto del BFF
 * (bff-seguridad.test.ts) y las suyas: son bytes en los dos sentidos, solo se sirve lo que el
 * servicio dice que es audio, y lo que no cabe se rechaza aquí sin mandarlo.
 *
 * Ejecutar: cd apps/frontend/packages/office && bun test test/bff-medios.test.ts
 */
import { afterEach, beforeEach, expect, mock, test } from 'bun:test';
import type { APIContext } from 'astro';
import {
  bytesDeMedio,
  guardarImportados,
  llevarMedios,
  MAX_MEDIO,
  sinMedios,
} from '../src/lib/medios';

let sesion: { tokens: { accessToken: string }; user: { id: string } } | null = null;

mock.module('../src/lib/auth', () => ({
  bff: { getSession: () => Promise.resolve(sesion), basePath: '/' },
  toBffContext: (ctx: APIContext) => ({
    request: ctx.request,
    cookies: ctx.cookies,
    url: new URL(ctx.request.url),
  }),
  docsBaseUrl: () => 'http://docs.test',
  driveBaseUrl: () => 'http://drive.test',
}));

const media = await import('../src/pages/api/media');

const ID = '3f2b6d1c-8a4e-4c1b-9d2e-5a6b7c8d9e0f';
const HUELLA = 'ab'.repeat(32);
const VOZ = new Uint8Array([0, 0, 0, 24, 0x66, 0x74, 0x79, 0x70, 0xff, 0xfe, 0]);

let llamadas: { url: string; init: RequestInit | undefined }[] = [];
let respuesta: () => Response;
const fetchReal = globalThis.fetch;

beforeEach(() => {
  sesion = { tokens: { accessToken: 'tok-de-la-sesion' }, user: { id: 'ana' } };
  llamadas = [];
  respuesta = () => new Response(VOZ, { headers: { 'content-type': 'audio/mp4' } });
  globalThis.fetch = ((input: string | URL | Request, init?: RequestInit) => {
    llamadas.push({ url: String(input), init });
    return Promise.resolve(respuesta());
  }) as unknown as typeof fetch;
});
afterEach(() => {
  globalThis.fetch = fetchReal;
});

function pedir(que: 'GET' | 'POST', consulta: string, body?: BodyInit): Promise<Response> {
  const url = new URL(`https://diapos.sytue.eu/api/media${consulta}`);
  const request = new Request(url, {
    method: que,
    headers: { authorization: 'Bearer del-navegador', cookie: 'sytue_session=galleta' },
    ...(body === undefined ? {} : { body }),
  });
  return Promise.resolve(
    media[que]({ request, url, cookies: {}, locals: {} } as unknown as APIContext),
  );
}
const token = (i = 0): string | null =>
  new Headers(llamadas[i]!.init?.headers).get('authorization');

test('sin sesión, sin documento o sin medio no sale nada hacia el servicio', async () => {
  for (const malo of ['..', `${ID}/..`, ''])
    expect((await pedir('POST', `?id=${encodeURIComponent(malo)}`, VOZ)).status).toBe(400);
  for (const malo of ['..', HUELLA.slice(1), HUELLA.toUpperCase(), `${HUELLA}/..`])
    expect((await pedir('GET', `?id=${ID}&media=${encodeURIComponent(malo)}`)).status).toBe(400);
  sesion = null;
  expect((await pedir('GET', `?id=${ID}&media=${HUELLA}`)).status).toBe(401);
  expect((await pedir('POST', `?id=${ID}`, VOZ)).status).toBe(401);
  expect(llamadas).toHaveLength(0);
});

test('baja los bytes tal cual, con el token de la sesión y sin que se puedan tomar por otra cosa', async () => {
  const res = await pedir('GET', `?id=${ID}&media=${HUELLA}`);
  expect(res.status).toBe(200);
  expect(new Uint8Array(await res.arrayBuffer())).toEqual(VOZ);
  expect(res.headers.get('content-type')).toBe('audio/mp4');
  expect(res.headers.get('x-content-type-options')).toBe('nosniff');
  expect(res.headers.get('cache-control')).toStartWith('private');
  expect(llamadas[0]!.url).toBe(`http://docs.test/api/v1/documents/${ID}/media/${HUELLA}`);
  expect(token()).toBe('Bearer tok-de-la-sesion');
});

test('lo que no es audio no se sirve, y el no del servicio llega tal cual', async () => {
  respuesta = () => new Response('<html>', { headers: { 'content-type': 'text/html' } });
  expect((await pedir('GET', `?id=${ID}&media=${HUELLA}`)).status).toBe(502);
  for (const status of [403, 404]) {
    respuesta = () => new Response('{}', { status });
    expect((await pedir('GET', `?id=${ID}&media=${HUELLA}`)).status).toBe(status);
    expect((await pedir('POST', `?id=${ID}`, VOZ)).status).toBe(status);
  }
});

test('sube el cuerpo crudo y devuelve lo que diga el servicio', async () => {
  const dicho = { media: { id: HUELLA, type: 'audio/mp4', size_bytes: VOZ.length } };
  respuesta = () => new Response(JSON.stringify(dicho), { status: 201 });
  const res = await pedir('POST', `?id=${ID}`, VOZ);
  expect(res.status).toBe(201);
  expect(await res.json()).toEqual(dicho);
  expect(llamadas[0]!.url).toBe(`http://docs.test/api/v1/documents/${ID}/media`);
  expect(token()).toBe('Bearer tok-de-la-sesion');
  expect(new Uint8Array(llamadas[0]!.init!.body as ArrayBuffer)).toEqual(VOZ);
});

test('vacío o más grande de lo que se guarda, no se manda', async () => {
  expect((await pedir('POST', `?id=${ID}`, new Uint8Array(0))).status).toBe(400);
  expect((await pedir('POST', `?id=${ID}`, new Uint8Array(MAX_MEDIO + 1))).status).toBe(413);
  expect(llamadas).toHaveLength(0);
});

test('llevar medios dice los que no ha podido, y lo que no se lleva deja de citarse', async () => {
  const [a, b] = [HUELLA, 'cd'.repeat(32)];
  const subidos: string[] = [];
  const fallan = await llevarMedios(
    [a, b, a],
    (id) => (id === b ? Promise.reject(new Error('404')) : Promise.resolve(new Blob(['x']))),
    async (_audio, id) => subidos.push(id),
  );
  expect(subidos).toEqual([a]);
  expect(fallan).toEqual([b]);

  const m = { id: a, type: 'audio/mp4', data: btoa(String.fromCharCode(...VOZ)) };
  expect(bytesDeMedio(m)).toEqual(VOZ);
  let dicho: Uint8Array | null = null;
  expect(
    await guardarImportados([m], async (audio) => {
      dicho = new Uint8Array(await audio.arrayBuffer());
    }),
  ).toEqual([]);
  expect(dicho!).toEqual(VOZ);

  const doc = JSON.stringify({
    slides: [
      { id: '1', narration: { media: a, type: 'audio/mp4' } },
      { id: '2', narration: { media: b, type: 'audio/mp4' } },
      { id: '3' },
    ],
  });
  expect(sinMedios(doc, [])).toBe(doc);
  expect(sinMedios('<p>texto</p>', [b])).toBe('<p>texto</p>');
  const queda = JSON.parse(sinMedios(doc, [b])) as { slides: { narration?: unknown }[] };
  expect(queda.slides.map((s) => s.narration !== undefined)).toEqual([true, false, false]);
});
