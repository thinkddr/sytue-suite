/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * /cast/media/… se sirve SIN sesión y compone el destino con la ruta pedida: lo único
 * que la ata a `/media/` del servicio es que no pueda salirse de ahí (FE-01).
 */
import { afterEach, expect, mock, test } from 'bun:test';
import type { APIContext } from 'astro';
import { GET } from '../pages/media/[...ruta].js';

const real = globalThis.fetch;
afterEach(() => {
  globalThis.fetch = real;
});

function pedir(ruta: string) {
  const f = mock(() => Promise.resolve(new Response('x', { status: 200 })));
  globalThis.fetch = f as unknown as typeof fetch;
  const request = new Request('https://sytue.test/cast/media/x');
  const ctx = { params: { ruta }, request, url: new URL(request.url) } as unknown as APIContext;
  return { respuesta: GET(ctx) as Promise<Response>, f };
}

test('una ruta que se sale de /media/ no llega al servicio', async () => {
  for (const ruta of [
    'v/t/../../healthz',
    'v/.\t./.\t./healthz',
    'v\\..\\..\\healthz',
    'v%2F..%2F..%2Fhealthz',
    'v/t/x\n',
  ]) {
    const { respuesta, f } = pedir(ruta);
    expect((await respuesta).status, JSON.stringify(ruta)).toBe(400);
    expect(f).not.toHaveBeenCalled();
  }
});

test('la de un fichero del vídeo, sí', async () => {
  const { respuesta, f } = pedir('7b0c/tok/master.m3u8');
  expect((await respuesta).status).toBe(200);
  expect(String((f.mock.calls[0] as unknown[])[0])).toEndWith('/media/7b0c/tok/master.m3u8');
});

test('una descarga con nombre: pasa `?download=` y vuelve el Content-Disposition', async () => {
  const disposicion = `attachment; filename="Sede.mp4"; filename*=UTF-8''Sede.mp4`;
  const f = mock(() =>
    Promise.resolve(
      new Response('x', {
        status: 200,
        headers: { 'content-type': 'video/mp4', 'content-disposition': disposicion },
      }),
    ),
  );
  globalThis.fetch = f as unknown as typeof fetch;
  // Lo demás de la consulta no llega al servicio.
  const request = new Request(
    'https://sytue.test/cast/media/v/tok/conversions/mp4.mp4?download=A%C3%B1o%201%2F2.mp4&x=1',
  );
  const ctx = {
    params: { ruta: 'v/tok/conversions/mp4.mp4' },
    request,
    url: new URL(request.url),
  } as unknown as APIContext;
  const r = await (GET(ctx) as Promise<Response>);
  expect(String((f.mock.calls[0] as unknown[])[0])).toEndWith(
    '/media/v/tok/conversions/mp4.mp4?download=A%C3%B1o%201%2F2.mp4',
  );
  expect(r.headers.get('content-disposition')).toBe(disposicion);
  expect(r.headers.get('content-type')).toBe('video/mp4');
});
