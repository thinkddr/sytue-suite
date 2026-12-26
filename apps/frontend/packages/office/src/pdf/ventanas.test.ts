/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, test } from 'bun:test';
import type { Pagina } from './api';
import { lasPuestas, type Ventana } from './ventanas';

if (typeof document === 'undefined') GlobalRegistrator.register();

const paginas = Array.from({ length: 300 }, (_, i) => ({
  numero: i + 1,
  ancho: 600,
  alto: 800,
})) as Pagina[];
const ventana = (mas: Partial<Ventana> = {}): Ventana => ({
  id: 0,
  zoom: 1,
  ajuste: 'libre',
  encuadre: 0,
  dosPaginas: false,
  pagina: 100,
  ancla: null,
  desde: 0,
  ...mas,
});
const puestas = (v: Ventana, vecinas = 2) => {
  const si = lasPuestas(v, paginas, vecinas);
  const son = paginas.map((p) => p.numero).filter(si);
  return [son[0], son.at(-1), son.length];
};

afterEach(() => {
  document.getSelection()?.removeAllRanges();
  document.body.innerHTML = '';
});

test('de un documento largo solo están puestas las páginas de alrededor', () => {
  // En media ventana de las pruebas, 384 de alto, no cabe una entera: la suya y dos más.
  expect(puestas(ventana())).toEqual([97, 103, 7]);
  expect(puestas(ventana(), 1)).toEqual([98, 102, 5]);
  // Alejando caben más, y de dos en dos, el doble.
  expect(puestas(ventana({ zoom: 0.25 }))).toEqual([95, 105, 11]);
  expect(puestas(ventana({ dosPaginas: true }))).toEqual([96, 104, 9]);
});

test('ni lo que se selecciona ni donde se escribe se quita al alejarse', () => {
  const hoja = (n: number) => `<div data-pagina="${n}"><p>texto</p><input /></div>`;
  document.body.innerHTML = hoja(20) + hoja(24) + hoja(40);
  const [de, a] = [...document.querySelectorAll('p')].map((p) => p.firstChild!);
  document.getSelection()!.setBaseAndExtent(a!, 2, de!, 0); // hacia atrás
  document.querySelectorAll('input')[2]!.focus();
  const si = lasPuestas(ventana(), paginas, 2);
  expect([19, 20, 22, 24, 25, 39, 40, 41].map(si)).toEqual([
    false,
    true,
    true,
    true,
    false,
    false,
    true,
    false,
  ]);
});
