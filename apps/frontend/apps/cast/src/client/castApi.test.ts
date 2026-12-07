/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las conversiones desde el navegador: a qué ruta va cada petición, con qué cuerpo, y
 * que los fallos del servicio (507 con lo que queda libre, 422, 409) llegan enteros a
 * quien los pinta. Sobre un `fetch` de mentira.
 */
import { afterEach, expect, mock, test } from 'bun:test';
import { FalloDelServicio } from '../lib/fallo.js';

const { borrarConversion, conversiones, convertir } = await import('./castApi.js');

const real = globalThis.fetch;
afterEach(() => {
  globalThis.fetch = real;
});

function servicio(status: number, cuerpo?: unknown) {
  const f = mock((_url: string, _init?: RequestInit) =>
    Promise.resolve(
      new Response(cuerpo === undefined ? null : JSON.stringify(cuerpo), {
        status,
        headers: { 'content-type': 'application/json' },
      }),
    ),
  );
  globalThis.fetch = f as unknown as typeof fetch;
  return f;
}
const llamada = (f: ReturnType<typeof servicio>) => {
  const [url, init] = f.mock.calls[0] as [string, RequestInit];
  return { url, init };
};

const LISTA = {
  formats: [
    {
      format: 'mp4',
      extension: '.mp4',
      name: 'MP4',
      audio_only: false,
      remux: false,
      max_seconds: 0,
    },
  ],
  original: { extension: '.mov', name: 'MOV' },
  items: [],
  has_audio: true,
};

test('la lista se pide al vídeo, con su identificador escapado', async () => {
  const f = servicio(200, LISTA);
  expect(await conversiones('7b0c/..')).toEqual(LISTA);
  const { url, init } = llamada(f);
  expect(url).toEndWith('/api/v1/videos/7b0c%2F../conversions');
  expect(init.method).toBeUndefined();
  expect(init.credentials).toBe('include');
});

test('convertir manda el formato por POST y devuelve la conversión', async () => {
  const item = { format: 'mp3', status: 'pending', bytes: 0, failure: '', updated_at: 'x' };
  const f = servicio(202, item);
  expect(await convertir('v1', 'mp3')).toEqual(item as never);
  const { url, init } = llamada(f);
  expect(url).toEndWith('/api/v1/videos/v1/conversions');
  expect(init.method).toBe('POST');
  expect(JSON.parse(String(init.body))).toEqual({ format: 'mp3' });
  expect(new Headers(init.headers).get('content-type')).toBe('application/json');
});

test('borrar es un DELETE al formato y no espera cuerpo', async () => {
  const f = servicio(204);
  expect(await borrarConversion('v1', 'gif')).toBeUndefined();
  const { url, init } = llamada(f);
  expect(url).toEndWith('/api/v1/videos/v1/conversions/gif');
  expect(init.method).toBe('DELETE');
});

test('el 507 llega con lo que queda libre; el 422 y el 409, con su código', async () => {
  servicio(507, {
    error: { code: 'quota_exceeded', message: 'x', details: { available_bytes: 1024 } },
  });
  const cuota = await convertir('v1', 'mp4').catch((e: unknown) => e);
  expect(cuota).toBeInstanceOf(FalloDelServicio);
  expect(cuota).toMatchObject({ status: 507, detalles: { available_bytes: 1024 } });

  servicio(422, { error: { code: 'no_audio', message: 'x' } });
  expect(await convertir('v1', 'mp3').catch((e: unknown) => e)).toMatchObject({
    status: 422,
    code: 'no_audio',
  });

  servicio(409, { error: { code: 'conversion_running', message: 'x' } });
  expect(await borrarConversion('v1', 'mp4').catch((e: unknown) => e)).toMatchObject({
    status: 409,
    code: 'conversion_running',
  });
});
