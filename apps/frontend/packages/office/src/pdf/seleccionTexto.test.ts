/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Dónde caen las letras seleccionadas. happy-dom no maqueta SVG, así que la medida se finge: cada
 * letra mide 10 × 12 y va donde dice la `x` de su palabra; la matriz es la que ponga cada renglón.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, spyOn, test } from 'bun:test';
import {
  cuadroDeLetras,
  cuadrosDeSeleccion,
  huecoDeTexto,
  textoSeleccionado,
} from './seleccionTexto';

if (typeof document === 'undefined') GlobalRegistrator.register();

let hoja: HTMLDivElement;

/** Una hoja con la capa de texto: por renglón, su matriz y sus palabras con su `x`. */
function poner(...renglones: [number[], ...[number, string][]][]): Text[] {
  hoja.innerHTML = `<svg><text>lo que se ve</text><g class="p1-t">${renglones
    .map(
      ([, ...palabras]) =>
        `<text>${palabras.map(([x, s]) => `<tspan x="${x}">${s}</tspan>`).join('')}</text>`,
    )
    .join('')}</g></svg>`;
  hoja.querySelectorAll('g text').forEach((r, i) => {
    const [[a, b, c, d, e, f], ...palabras] = renglones[i]! as [number[], ...[number, string][]];
    const letras = palabras.flatMap(([x, s]) => Array.from(s, (_, k) => x + 10 * k));
    Object.assign(r, {
      getScreenCTM: () => ({ a, b, c, d, e, f }),
      getExtentOfChar: (k: number) => ({ x: letras[k], y: -10, width: 10, height: 12 }),
    });
  });
  return Array.from(hoja.querySelectorAll('g tspan'), (e) => e.firstChild as Text);
}

function seleccionar(desde: Text, a: number, hasta: Text, z: number): Selection {
  const rango = document.createRange();
  rango.setStart(desde, a);
  rango.setEnd(hasta, z);
  return { rangeCount: 1, getRangeAt: () => rango } as unknown as Selection;
}

beforeEach(() => {
  hoja = document.createElement('div');
  document.body.append(hoja);
});
afterEach(() => {
  hoja.remove();
});

test('las letras van donde las pone el renglón, contando desde su principio', () => {
  const [uno, dos] = poner([
    [2, 0, 0, 2, 100, 50],
    [0, 'uno '],
    [60, 'dos'],
  ]);
  expect(cuadroDeLetras(uno!, 0, 3)).toEqual([100, 30, 160, 54]);
  expect(cuadroDeLetras(dos!, 1, 3)).toEqual([240, 30, 280, 54]);
  expect(cuadroDeLetras(dos!, 1, 1)).toBeNull();
  expect(cuadroDeLetras(document.createTextNode('fuera'), 0, 5)).toBeNull();
});

test('un cuadro por renglón, desde donde empieza la selección hasta donde acaba', () => {
  const t = poner(
    [
      [1, 0, 0, 1, 0, 100],
      [0, 'uno '],
      [40, 'dos'],
    ],
    [
      [1, 0, 0, 1, 0, 120],
      [0, 'tres '],
      [50, 'cuatro'],
    ],
    [
      [1, 0, 0, 1, 0, 140],
      [0, 'cinco'],
    ],
  );
  expect(cuadrosDeSeleccion(seleccionar(t[0]!, 1, t[3]!, 2), hoja)).toEqual([
    [10, 90, 70, 102],
    [0, 110, 70, 122],
  ]);
});

test('de un renglón, solo las palabras seleccionadas; y de la hoja, solo la capa de texto', () => {
  const t = poner([
    [1, 0, 0, 1, 0, 100],
    [0, 'uno '],
    [40, 'dos '],
    [80, 'tres'],
  ]);
  expect(cuadrosDeSeleccion(seleccionar(t[1]!, 0, t[1]!, 3), hoja)).toEqual([[40, 90, 70, 102]]);
  const visto = hoja.querySelector('svg > text')!;
  Object.assign(visto, {
    getScreenCTM: () => ({ a: 1, b: 0, c: 0, d: 1, e: 0, f: 0 }),
    getExtentOfChar: () => ({ x: 0, y: 0, width: 9, height: 9 }),
  });
  const todo = seleccionar(visto.firstChild as Text, 0, t[0]!, 3);
  expect(cuadrosDeSeleccion(todo, hoja)).toEqual([[0, 90, 30, 102]]);
});

test('lo que queda lejos en el mismo renglón lleva su cuadro', () => {
  const t = poner([
    [1, 0, 0, 1, 0, 100],
    [0, 'celda'],
    [300, 'otra'],
  ]);
  expect(cuadrosDeSeleccion(seleccionar(t[0]!, 0, t[1]!, 4), hoja)).toEqual([
    [0, 90, 50, 102],
    [300, 90, 340, 102],
  ]);
});

test('un texto inclinado lleva un cuadro por palabra; uno a un cuarto de vuelta, uno solo', () => {
  const inclinado = poner([
    [0.8, 0.6, -0.6, 0.8, 0, 0],
    [0, 'uno'],
    [30, 'dos'],
  ]);
  expect(cuadrosDeSeleccion(seleccionar(inclinado[0]!, 0, inclinado[1]!, 3), hoja)).toHaveLength(2);
  const girado = poner([
    [0, 1, -1, 0, 200, 0],
    [0, 'uno'],
    [30, 'dos'],
  ]);
  expect(cuadrosDeSeleccion(seleccionar(girado[0]!, 0, girado[1]!, 3), hoja)).toEqual([
    [198, 0, 210, 60],
  ]);
});

test('la selección que se sale de la hoja solo marca lo de la hoja', () => {
  const t = poner([
    [1, 0, 0, 1, 0, 100],
    [0, 'dentro'],
  ]);
  const otra = document.createElement('p');
  otra.textContent = 'fuera';
  document.body.append(otra);
  expect(cuadrosDeSeleccion(seleccionar(t[0]!, 2, otra.firstChild as Text, 3), hoja)).toEqual([
    [20, 90, 60, 102],
  ]);
  otra.remove();
});

test('el hueco es el del final de la letra anterior, al pie del renglón', () => {
  const [uno] = poner([
    [1, 0, 0, 1, 0, 100],
    [0, 'uno'],
  ]);
  let cursor: { offsetNode: Node; offset: number } | null = null;
  const antes = document.caretPositionFromPoint;
  document.caretPositionFromPoint = () => cursor as CaretPosition | null;
  try {
    cursor = { offsetNode: uno!, offset: 2 };
    expect(huecoDeTexto(21, 95)).toEqual([20, 102]);
    cursor = { offsetNode: uno!, offset: 0 };
    expect(huecoDeTexto(1, 95)).toEqual([0, 102]);
    // El texto más cercano, pero lejos de donde se pulsó.
    expect(huecoDeTexto(1, 300)).toEqual([1, 300]);
    cursor = null;
    expect(huecoDeTexto(7, 8)).toEqual([7, 8]);
    // En hebreo, detrás de una letra es a su izquierda, y el principio, la derecha.
    const [hebreo] = poner([
      [1, 0, 0, 1, 0, 100],
      [0, 'אב'],
    ]);
    cursor = { offsetNode: hebreo!, offset: 1 };
    expect(huecoDeTexto(1, 95)).toEqual([0, 102]);
    cursor = { offsetNode: hebreo!, offset: 0 };
    expect(huecoDeTexto(1, 95)).toEqual([10, 102]);
  } finally {
    document.caretPositionFromPoint = antes;
  }
});

test('el texto seleccionado, con un salto por renglón, y nada si no hay', () => {
  const t = poner(
    [
      [1, 0, 0, 1, 0, 100],
      [0, 'uno '],
      [40, 'pala-'],
    ],
    [
      [1, 0, 0, 1, 0, 120],
      [0, 'bra '],
      [50, 'cuatro'],
    ],
  );
  const sel = seleccionar(t[0]!, 1, t[3]!, 2);
  const de = spyOn(document, 'getSelection').mockImplementation(
    () =>
      Object.assign(sel, { isCollapsed: false, toString: () => 'lo que se copia' }) as Selection,
  );
  try {
    expect(textoSeleccionado()).toBe('no pala-\nbra cu');
    hoja.innerHTML = '<div data-columna><p>una frase</p></div><p>otra</p>';
    const [frase, otra] = Array.from(hoja.querySelectorAll('p'), (p) => p.firstChild as Text);
    Object.assign(sel, seleccionar(frase!, 0, frase!, 3));
    expect(textoSeleccionado()).toBe('lo que se copia');
    // Lo de fuera del documento no se cuenta.
    Object.assign(sel, seleccionar(otra!, 0, otra!, 3));
    expect(textoSeleccionado()).toBe('');
    Object.assign(sel, { isCollapsed: true });
    expect(textoSeleccionado()).toBe('');
  } finally {
    de.mockRestore();
  }
});
