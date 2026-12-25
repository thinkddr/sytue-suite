/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import { readFileSync } from 'node:fs';
import {
  cuerpoEnFlujo,
  inlineSeguro,
  respuestaDeContenido,
  tramoPedido,
} from './respuesta-contenido';

test('vídeo y audio se sirven inline (el reproductor los pinta en la vista previa)', () => {
  expect(inlineSeguro('video/mp4')).toBe(true);
  expect(inlineSeguro('audio/mpeg')).toBe(true);
  expect(inlineSeguro('application/octet-stream')).toBe(false);
  expect(inlineSeguro('text/html')).toBe(false);
});

test('un 206 del servicio llega como 206 con su Content-Range', () => {
  const r = respuestaDeContenido(
    {
      status: 206,
      headers: new Headers({
        'content-type': 'video/mp4',
        'content-length': '4',
        'content-range': 'bytes 2-5/10',
        'accept-ranges': 'bytes',
      }),
    },
    { name: 'clip.mp4', inline: true },
  );
  expect(r.status).toBe(206);
  expect(r.headers['content-range']).toBe('bytes 2-5/10');
  expect(r.headers['content-length']).toBe('4');
  expect(r.headers['accept-ranges']).toBe('bytes');
  expect(r.headers['content-disposition']).toBe("inline; filename*=UTF-8''clip.mp4");
});

test('el HTML sigue bajando como texto plano aunque se pida inline', () => {
  const r = respuestaDeContenido(
    { status: 200, headers: new Headers({ 'content-type': 'text/html' }) },
    { name: 'x.html', inline: true },
  );
  expect(r.status).toBe(200);
  expect(r.headers['content-type']).toBe('text/plain; charset=utf-8');
});

/**
 * VISTO EN ROJO (2026-12-24): el nombre se escribía tal cual en la cabecera, y con un
 * carácter fuera de Latin-1 `new Response` lanza: bajar «Informe – 2026.pdf» era un 500.
 */
test('un nombre fuera de Latin-1 se baja, y con el nombre que manda el servicio', () => {
  for (const nombre of ['日本.txt', 'Informe – 2026.pdf', '😀.txt', 'a"b\\c.txt']) {
    for (const inline of [false, true]) {
      const upstream = new Headers({
        'content-type': 'text/plain',
        'content-disposition': `attachment; filename*=UTF-8''${encodeURIComponent(nombre)}`,
      });
      const r = respuestaDeContenido({ status: 200, headers: upstream }, { inline });
      const cabecera = new Response('x', { headers: r.headers }).headers.get('content-disposition');
      expect(cabecera).toBe(
        `${inline ? 'inline' : 'attachment'}; filename*=UTF-8''${encodeURIComponent(nombre)}`,
      );
      // Y si el servicio no lo manda, el de la ruta.
      const suelto = respuestaDeContenido(
        { status: 200, headers: new Headers() },
        { inline, name: nombre },
      );
      expect(
        new Response('x', { headers: suelto.headers }).headers.get('content-disposition'),
      ).toContain(encodeURIComponent(nombre));
    }
  }
});

test('el tramo que pide el reproductor pasa entero al servicio', () => {
  const pedida = new Request('https://drive.example.test/x', {
    headers: { range: 'bytes=5-', 'if-range': '"abc"', cookie: 'no=pasa' },
  });
  expect(tramoPedido(pedida)).toEqual({ range: 'bytes=5-', 'if-range': '"abc"' });
});

/** VISTO EN ROJO (2026-12-24): las dos rutas juntaban el fichero entero, de hasta 5 GB. */
test('una subida pasa por el BFF sin juntarse en memoria', () => {
  const body = new ReadableStream();
  expect(cuerpoEnFlujo({ body } as Request)).toEqual({ body, duplex: 'half' } as RequestInit);
  for (const ruta of ['shared-upload', 'team-drive-content'])
    expect(readFileSync(new URL(`../pages/api/${ruta}.ts`, import.meta.url), 'utf8')).not.toContain(
      'request.arrayBuffer()',
    );
});
