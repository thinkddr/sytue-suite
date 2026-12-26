/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import { densidadDe, escalaDeImagen, escalaQueFalta, letrasDe, pixelEnPuntos } from './mapa';

const pintada = (n: number) => `<svg><defs></defs><image data-mapa="${n}" width="1"/></svg>`;

test('una página pintada se vuelve a pedir cuando se queda corta', () => {
  expect(densidadDe('<svg><path d="M0 0"/></svg>')).toBe(0);
  expect(densidadDe(pintada(2.5))).toBe(2.5);
  expect(escalaQueFalta('<svg/>', 8, 2)).toBe(0);
  expect(escalaQueFalta(pintada(2), 1, 2)).toBe(0);
  expect(escalaQueFalta(pintada(2), 1.25, 2)).toBe(1.5);
  // Ya pedida a esa escala, no se pide otra vez; y hay un tope.
  expect(escalaQueFalta(pintada(3), 1.25, 2)).toBe(0);
  expect(escalaQueFalta(pintada(3), 10, 2)).toBe(4);
  expect(escalaQueFalta(pintada(8), 10, 2)).toBe(0);
});

test('un píxel mide menos puntos cuanto más se amplía', () => {
  expect(pixelEnPuntos(2, 2)).toEqual({ '--sypdf-px': '0.25px' });
});

test('las letras de una página', () => {
  expect(letrasDe('<style>@font-face{font-family:"sypdf-a-p1-";src:url(x)}</style>')).toEqual([
    'sypdf-a-p1-',
  ]);
  expect(letrasDe('<svg/>')).toEqual([]);
});

test('como imagen, a más páginas menos detalle: nunca menos que en pantalla', () => {
  expect([1, 20, 32, 40, 300].map(escalaDeImagen)).toEqual([2, 2, 1.25, 1, 1]);
});
