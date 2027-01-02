/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { CopiaDePagina } from './CopiaDePagina';
import {
  conFuentesDeReserva,
  hayFuentesFaltantes,
  paginaPintadaConLetrasFueraDeJuego,
  tieneLetrasFueraDeJuego,
} from './fuentesSvg';
import { svgComoURL } from './imagenes';

if (typeof document === 'undefined') GlobalRegistrator.register();

let host: HTMLDivElement;
beforeEach(() => {
  host = document.createElement('div');
  document.body.append(host);
});
afterEach(() => {
  act(() => render(null, host));
  host.remove();
});

const svgPintado = (texto: string, familia = '') =>
  `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 200 100">` +
  `<defs><style>.sypdf-a-p1-t{font-family:Arial,Helvetica,sans-serif;fill:#000;fill-opacity:0}.sypdf-a-p1-t text{white-space:pre}</style></defs>` +
  `<image data-mapa="2" width="200" height="100" href="data:image/png;base64,AA=="/>` +
  `<g class="sypdf-a-p1-t" transform="matrix(1 0 0 1 0 100)">` +
  `<text transform="matrix(1 0 0 1 10 -20)" font-size="12"${familia ? ` font-family="${familia}"` : ''}>` +
  `<tspan x="0" textLength="40" lengthAdjust="spacingAndGlyphs">Hola</tspan>` +
  `<tspan x="45" textLength="36" lengthAdjust="spacingAndGlyphs">${texto}</tspan>` +
  `</text></g></svg>`;

test('detecta escrituras fuera de Liberation y fuentes sin incrustar', () => {
  expect(tieneLetrasFueraDeJuego('Hola Ελληνικά Привет')).toBe(false);
  expect(tieneLetrasFueraDeJuego('日本語')).toBe(true);
  expect(tieneLetrasFueraDeJuego('مرحبا')).toBe(true);
  expect(tieneLetrasFueraDeJuego('שלום')).toBe(true);
  expect(tieneLetrasFueraDeJuego('हिन्दी')).toBe(true);
  expect(
    hayFuentesFaltantes([
      {
        nombre: 'Arial',
        tipo: 'TrueType',
        dentro: false,
        parte: false,
        parecida: 'Liberation Sans',
      },
    ]),
  ).toBe(false);
  expect(
    hayFuentesFaltantes([{ nombre: 'MSMincho', tipo: 'Type0', dentro: false, parte: false }]),
  ).toBe(true);
  expect(paginaPintadaConLetrasFueraDeJuego(svgPintado('日本語'))).toBe(true);
  expect(paginaPintadaConLetrasFueraDeJuego(svgPintado('Mundo'))).toBe(false);
});

test('amplía las pilas de fuentes en el CSS vectorial para pantalla y miniaturas', () => {
  const vectorial =
    `<svg xmlns="http://www.w3.org/2000/svg"><defs><style>` +
    `.sypdf-a-p1-f1{font-family:'Helvetica Neue',Helvetica,Arial,sans-serif;white-space:pre}` +
    `.sypdf-a-p1-f2{font-family:Georgia,'Times New Roman',serif}` +
    `.sypdf-a-p1-f3{font-family:ui-monospace,monospace}` +
    `</style></defs><text class="sypdf-a-p1-f1">東京</text></svg>`;
  const con = conFuentesDeReserva(vectorial);
  expect(con).toContain('Noto Sans CJK');
  expect(con).toContain('Noto Serif CJK');
  expect(con).toContain('Noto Sans Arabic');
  expect(con).toContain('Noto Sans Mono');
  // Idempotente.
  expect(conFuentesDeReserva(con)).toBe(con);
  // Sin `<style>` ni mapa, intacto byte a byte.
  const plano = '<svg data-n="1"><clipPath id="sypdf-h-p1-rec1"/></svg>';
  expect(conFuentesDeReserva(plano, { sinIncrustar: true })).toBe(plano);
});

test('en páginas pintadas con fuentes sin incrustar añade solo los tramos faltantes y no duplica los ya pintados', () => {
  const entrada = svgPintado('東京', 'serif');
  // Con fuentes incrustadas no se añade capa de reserva para no pintar dos veces.
  expect(conFuentesDeReserva(entrada, { sinIncrustar: false })).not.toContain(
    'data-letras-reserva',
  );

  const salida = conFuentesDeReserva(entrada, { sinIncrustar: true });
  expect(salida).toContain('data-letras-reserva="1"');
  // La capa visible va ANTES que la de selección, y solo lleva el tramo japonés, no «Hola».
  expect(salida.indexOf('data-letras-reserva="1"')).toBeLessThan(
    salida.indexOf('class="sypdf-a-p1-t"'),
  );
  const reserva = /<g[^>]*data-letras-reserva="1"[^>]*>([\s\S]*?)<\/g>/.exec(salida)![1]!;
  expect(reserva).toContain('東京');
  expect(reserva).not.toContain('Hola');
  expect(reserva).toContain('Noto Serif CJK');
  // Idempotente.
  expect(conFuentesDeReserva(salida, { sinIncrustar: true })).toBe(salida);
});

test('CopiaDePagina (miniaturas) y svgComoURL conservan la capa y pilas de reserva', () => {
  const sinEstilo =
    `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 200 100">` +
    `<image data-mapa="2" width="200" height="100" href="data:image/png;base64,AA=="/>` +
    `<g class="sypdf-a-p1-t" transform="matrix(1 0 0 1 0 100)">` +
    `<text transform="matrix(1 0 0 1 10 -20)" font-size="12">` +
    `<tspan x="0">Hola</tspan><tspan x="45">مرحبا</tspan>` +
    `</text></g></svg>`;
  const con = conFuentesDeReserva(sinEstilo, { sinIncrustar: true });
  act(() => render(<CopiaDePagina sitio="mini" svg={con} />, host));
  const capa = host.querySelector('[data-letras-reserva="1"]');
  expect(capa?.textContent).toContain('مرحبا');
  expect(capa?.textContent).not.toContain('Hola');

  const url = svgComoURL(
    `<svg><defs><style>.sypdf-a-p1-f1{font-family:'Helvetica Neue',Helvetica,Arial,sans-serif}</style></defs></svg>`,
  );
  const decodificado = new TextDecoder().decode(
    Uint8Array.from(atob(url.split(',')[1]!), (c) => c.charCodeAt(0)),
  );
  expect(decodificado).toContain('Noto Sans CJK');
});
