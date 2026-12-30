/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { afterEach, beforeAll, expect, test } from 'bun:test';
import { act } from 'preact/test-utils';
import { parseCell, stripHtml } from '../src/editor/sheets/format';
import {
  admiteTrozos,
  conLetraEnTrozo,
  conTexto,
  htmlDeTramos,
  leerTramos,
  letraDelParche,
  letraEn,
  sinLetraPropia,
} from '../src/editor/sheets/tramos';
import { cargarRegion } from '../src/editor/sheets/numfmt-mask';
import { dispatchSheetCommand } from '../src/editor/sheets/mando';
import { setEditorRoot } from '../src/editor/canvas/exec';
import { montarHoja, type Lienzo } from './lienzo-hoja';
import casos from './vectores/calcus-tramos.json';

let l: Lienzo | null = null;
beforeAll(cargarRegion);
afterEach(() => {
  l?.cerrar();
  l = null;
  setEditorRoot(null);
});

test('los tramos de una celda se leen y se escriben como en el núcleo', () => {
  for (const c of casos.leer) {
    const { tramos, entendida } = leerTramos(c.html);
    expect([c.html, entendida]).toEqual([c.html, c.sale !== null]);
    if (c.sale === null) continue;
    expect(htmlDeTramos(parseCell(c.html).align, tramos)).toBe(c.sale);
    expect(tramos.map((t) => t.texto).join('')).toBe(stripHtml(c.html));
  }
});

test('escribir en una celda conserva la letra de lo que no cambia', () => {
  for (const c of casos.escribir) expect(conTexto(c.antes, c.texto)).toBe(c.sale);
});

test('la letra de un trozo', () => {
  for (const c of casos.letra)
    expect(
      letraEn(c.html, c.desde, c.hasta, (l) => ({
        ...l,
        b: l.b || c.negrita === true,
        color: c.color ?? l.color,
      })),
    ).toBe(c.sale);
});

test('las órdenes de la cinta: en un trozo conmutan, y en la celda entera mandan', () => {
  const trozo = { desde: 4, hasta: 7 };
  const uno = conLetraEnTrozo('uno dos', trozo, { b: true });
  expect(uno).toBe('uno <b>dos</b>');
  expect(conLetraEnTrozo(uno, trozo, { b: true })).toBe('uno dos');
  const rojo = conLetraEnTrozo(uno, trozo, letraDelParche({ color: '#FF0000', fill: '#FFFF00' })!);
  expect(rojo).toBe('uno <b><span style="color: #FF0000;">dos</span></b>');
  expect(sinLetraPropia(rojo, { color: '#0000FF' })).toBe(uno);
  expect(sinLetraPropia(rojo, { b: true })).toBe(
    '<b>uno <span style="color: #FF0000;">dos</span></b>',
  );
  expect(sinLetraPropia('uno <u>dos</u>', { u: false })).toBe('uno dos');
  expect(letraDelParche({ fill: '#FFFF00' })).toBeNull();
  expect(letraDelParche({ color: null, sup: true, sub: null })).toEqual({
    color: '',
    sup: true,
    sub: false,
  });
  expect(['12', '=A1', "'12", 'a 12'].map(admiteTrozos)).toEqual([false, false, true, true]);
});

/** Elige «dos» en la celda abierta. */
function elegirDos(el: HTMLElement): void {
  const nodo = [...el.childNodes].find((n) => n.textContent?.includes('dos'))!;
  const hoja = nodo.firstChild ?? nodo;
  const desde = hoja.textContent!.indexOf('dos');
  const r = document.createRange();
  r.setStart(hoja, desde);
  r.setEnd(hoja, desde + 3);
  window.getSelection()!.removeAllRanges();
  window.getSelection()!.addRange(r);
}
const orden = (cmd: 'bold' | 'style' | 'cellstyle', valor?: string): void => {
  act(() => dispatchSheetCommand(cmd, valor));
};
const guardada = (ref: string): string | undefined => l!.guardado()?.sheets[0]!.cells[ref];

test('con una palabra elegida en la celda abierta, el color es suyo y se deshace', () => {
  l = montarHoja({ A1: 'uno dos' });
  l.pulsar('A1');
  l.tecla('F2');
  const el = l.enCurso()!;
  elegirDos(el);
  orden('style', '{"color":"#FF0000"}');
  expect(el.innerHTML).toBe('uno <span style="color: #FF0000;">dos</span>');
  expect(window.getSelection()!.toString()).toBe('dos');
  orden('style', '{"u":true}');
  expect(el.innerHTML).toBe('uno <u><span style="color: #FF0000;">dos</span></u>');
  expect(l.teclaEnCelda('z', { ctrlKey: true }).defaultPrevented).toBe(true);
  expect(el.innerHTML).toBe('uno <span style="color: #FF0000;">dos</span>');
  act(() => {
    el.firstChild!.textContent = 'unos ';
    el.dispatchEvent(new Event('input', { bubbles: true }));
  });
  l.teclaEnCelda('Enter');
  expect(guardada('A1')).toBe('unos <span style="color: #FF0000;">dos</span>');
  expect(l.guardado()?.sheets[0]!.styles?.['A1']).toBeUndefined();
});

test('una lista de la cinta cierra la celda, y el tamaño va a lo que había elegido', () => {
  l = montarHoja({ A1: 'uno dos', B1: '12' });
  l.pulsar('A1');
  l.tecla('F2');
  elegirDos(l.enCurso()!);
  act(() => l!.enCurso()!.blur());
  orden('style', '{"size":18}');
  expect(guardada('A1')).toBe('uno <span style="font-size: 18pt;">dos</span>');
  orden('bold');
  expect(guardada('A1')).toBe('uno <b><span style="font-size: 18pt;">dos</span></b>');
  l.pulsar('B1');
  l.pulsar('A1');
  orden('style', '{"size":12}'); // la celda entera manda
  expect(guardada('A1')).toBe('uno <b>dos</b>');
  expect(l.guardado()?.sheets[0]!.styles?.['A1']).toEqual({ size: 12 });
  orden('cellstyle', 'good');
  expect(guardada('A1')).toBe('uno dos');
});

test('la barra de fórmulas conserva la letra de lo que no se toca', () => {
  l = montarHoja({ A1: 'uno <b>dos</b>' });
  l.pulsar('A1');
  l.enBarra('uno y dos');
  l.pulsar('B2');
  expect(guardada('A1')).toBe('uno y <b>dos</b>');
});
