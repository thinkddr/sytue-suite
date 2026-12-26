/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las ayudas de las reglas HTTP: no pisan lo que hay, no se pasan del tope y dicen por qué
 * una línea de `_redirects` no entra.
 */
import { expect, test } from 'bun:test';
import {
  CABECERAS_DE_SEGURIDAD,
  MAX_REGLAS,
  cabecerasQueFaltan,
  leerRedirects,
} from '../src/lib/reglasHttp.js';

test('las cabeceras que ya están no se tocan, se escriban como se escriban', () => {
  const faltan = cabecerasQueFaltan([
    { name: 'x-frame-options', value: 'DENY' },
    { name: '', value: '' },
  ]);
  expect(faltan.map((h) => h.name)).toEqual([
    'Strict-Transport-Security',
    'X-Content-Type-Options',
    'Referrer-Policy',
  ]);
});

test('sin sitio para todas, solo las que caben', () => {
  const llenas = Array.from({ length: MAX_REGLAS - 1 }, (_, i) => ({ name: `X-${i}`, value: 'a' }));
  expect(cabecerasQueFaltan(llenas)).toEqual([CABECERAS_DE_SEGURIDAD[0]!]);
});

const motivos = (texto: string, actuales: Parameters<typeof leerRedirects>[1] = []) =>
  leerRedirects(texto, actuales).descartadas.map((d) => d.motivo);

test('lee origen, destino y código', () => {
  const { nuevas, descartadas } = leerRedirects(
    [
      '# comentario',
      '/viejo /nuevo',
      '/blog/* /noticias/:splat 302   # con comentario',
      '/fuera https://otro.example/ 308!',
    ].join('\r\n'),
    [],
  );
  expect(nuevas).toEqual([
    { from: '/viejo', to: '/nuevo', status: 301 },
    { from: '/blog/*', to: '/noticias/', status: 302 },
    { from: '/fuera', to: 'https://otro.example/', status: 308 },
  ]);
  expect(descartadas).toEqual([]);
});

test('lo que no se puede expresar se descarta con su motivo', () => {
  expect(motivos('/a /b 200')).toEqual(['codigo']);
  // Aplicarla sin la condición mandaría a todo el mundo.
  expect(motivos('/a /es 302 Country=es')).toEqual(['formato']);
  expect(motivos('/a //otro.example')).toEqual(['formato']);
  expect(motivos('/a http://otro.example')).toEqual(['formato']);
  expect(motivos('/a javascript:alert(1)')).toEqual(['formato']);
  expect(motivos('sin-barra /b')).toEqual(['formato']);
  expect(motivos('/solo')).toEqual(['formato']);
  expect(motivos('/blog/* /noticias')).toEqual(['comodin']);
  expect(motivos('/u/:id /p/:id')).toEqual(['comodin']);
});

test('una regla que ya existe gana, y no se pasa del tope', () => {
  expect(motivos('/a /otro', [{ from: '/a', to: '/b' }])).toEqual(['repetida']);
  expect(motivos('/a /b\n/a /c')).toEqual(['repetida']);
  const llenas = Array.from({ length: MAX_REGLAS - 1 }, (_, i) => ({ from: `/${i}`, to: '/' }));
  const { nuevas, descartadas } = leerRedirects('/x /y\n/z /y', llenas);
  expect(nuevas.map((r) => r.from)).toEqual(['/x']);
  expect(descartadas).toEqual([{ linea: 2, texto: '/z /y', motivo: 'tope' }]);
});
