/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La ventana de inspección, el esquema automático y lo que busca «Ir a especial» en la hoja.
 */
import { afterEach, beforeAll, describe, expect, test } from 'bun:test';
import { act } from 'preact/test-utils';
import {
  conVigiladas,
  MAX_VIGILADAS,
  saneaVigiladas,
  sinVigilada,
} from '../src/editor/sheets/inspeccion';
import { dispatchSheetCommand } from '../src/editor/sheets/mando';
import { cargarRegion } from '../src/editor/sheets/numfmt-mask';
import { moverObjetos } from '../src/editor/sheets/refshift';
import type { SheetModel } from '../src/editor/types';
import { montarHoja, type Lienzo } from './lienzo-hoja';

describe('las celdas vigiladas', () => {
  const m: SheetModel = {
    active: 0,
    sheets: [
      { name: 'A', cells: {}, watches: ['B2'] },
      { name: 'B', cells: {} },
    ],
  };
  const una = { c1: 1, r1: 1, c2: 1, r2: 1 };

  test('se sanean, se añaden sin repetir y se quitan', () => {
    expect(saneaVigiladas(['b2', '$B$2', 'A1:B2', 3, 'C1'])).toEqual(['B2', 'C1']);
    expect(saneaVigiladas(['x'])).toBeUndefined();
    expect(conVigiladas(m, 0, una)).toBe(m);
    expect(conVigiladas(m, 1, { ...una, c2: 2 })?.sheets[1]!.watches).toEqual(['B2', 'C2']);
    expect(sinVigilada(m, 0, 'B2').sheets[0]).toEqual({ name: 'A', cells: {} });
  });

  test('caben doscientas en todo el libro', () => {
    const tira = (r2: number) => ({ c1: 0, r1: 0, c2: 0, r2 });
    expect(conVigiladas(m, 1, tira(MAX_VIGILADAS - 1))).toBeNull();
    expect(conVigiladas(m, 1, tira(MAX_VIGILADAS - 2))).not.toBeNull();
  });

  test('siguen a su celda al insertar y se van con ella al borrar', () => {
    const s = m.sheets[0]!;
    const d = { eje: 'fila', desde: 0, tope: 1000 } as const;
    expect(moverObjetos(s, { ...d, cantidad: 2 }).watches).toEqual(['B4']);
    expect(moverObjetos(s, { ...d, cantidad: -2 }).watches).toBeUndefined();
  });
});

describe('en la hoja', () => {
  let l: Lienzo | null = null;
  beforeAll(async () => {
    await cargarRegion();
  });
  afterEach(() => {
    l?.cerrar();
    l = null;
  });
  const manda = (...a: Parameters<typeof dispatchSheetCommand>): void => {
    void act(() => dispatchSheetCommand(...a));
  };
  const panel = (): HTMLElement | null =>
    document.querySelector('section[aria-label="Ventana de inspección"]');
  const filas = (): string[][] =>
    [...panel()!.querySelectorAll('tbody tr')].map((tr) =>
      [...tr.querySelectorAll('td')].slice(0, 5).map((td) => td.textContent),
    );
  const boton = (rotulo: string): HTMLButtonElement =>
    [...panel()!.querySelectorAll('button')].find(
      (b) => (b.getAttribute('aria-label') ?? b.textContent) === rotulo,
    )!;

  test('la ventana enseña el valor, el nombre y la fórmula, y lleva a la celda', () => {
    l = montarHoja({});
    l.recibir({
      active: 0,
      names: [{ name: 'Total', ref: "'Mes 1'!$B$3" }],
      sheets: [
        { name: 'Resumen', cells: { A1: '7' } },
        {
          name: 'Mes 1',
          cells: { B1: '1.5', B2: '2', B3: '=B1+B2' },
          formats: { B3: { id: 'currency' } },
          watches: ['B3'],
        },
      ],
    });
    expect(panel()).toBeNull();
    manda('watch');
    expect(filas()[0]!.map((x) => x.replace(/\s/g, ' '))).toEqual([
      'Mes 1',
      'B3',
      'Total',
      '3,50 €',
      '=B1+B2',
    ]);
    l.pulsar('A1');
    void act(() => boton('Vigilar la selección').click());
    expect(l.guardado()!.sheets[0]!.watches).toEqual(['A1']);
    void act(() => boton('B3').click());
    expect(l.guardado()!.active).toBe(1);
    void act(() => boton('Dejar de vigilar A1').click());
    expect(l.guardado()!.sheets[0]!.watches).toBeUndefined();
    void act(() => boton('Cerrar').click());
    expect(panel()).toBeNull();
  });

  test('una fórmula que oculta la protección no se enseña', () => {
    l = montarHoja({});
    l.recibir({
      active: 0,
      sheets: [
        {
          name: 'Hoja',
          cells: { A1: '=1+1' },
          styles: { A1: { hidden: true } },
          protect: {},
          watches: ['A1'],
        },
      ],
    });
    manda('watch');
    expect(filas()).toEqual([['Hoja', 'A1', '', '2', '']]);
  });

  test('el esquema automático sustituye al que hubiera', () => {
    l = montarHoja({});
    l.recibir({
      active: 0,
      sheets: [
        {
          name: 'Hoja',
          cells: { A1: '1', A2: '2', A3: '=SUM(A1:A2)', B3: '=SUM(Hoja!B1:B2)' },
          rowGroups: [{ start: 5, end: 8, level: 1, collapsed: true }],
        },
      ],
    });
    manda('outline', '{"op":"auto"}');
    expect(l.guardado()!.sheets[0]!.rowGroups).toEqual([{ start: 0, end: 1, level: 1 }]);
  });

  test('con el resumen encima, el botón está en su fila; sin grupos no queda nada', () => {
    l = montarHoja({});
    l.recibir({
      active: 0,
      sheets: [{ name: 'Hoja', cells: { A1: '=SUM(A2:A3)', A2: '1', A3: '2' } }],
    });
    /** Las filas con el botón de contraer o expandir. */
    const conBoton = (): string[] =>
      [...document.querySelectorAll('[role="row"]')]
        .filter((f) => f.querySelector('[aria-expanded]'))
        .map((f) => f.querySelector('[data-ref]')!.getAttribute('data-ref')!);
    manda('outline', '{"op":"auto"}');
    const hoja = () => l!.guardado()!.sheets[0]!;
    expect(hoja().rowGroups).toEqual([{ start: 1, end: 2, level: 1 }]);
    expect(hoja().summary).toEqual({ above: true });
    expect(conBoton()).toEqual(['A1']);
    manda('outline', '{"axis":"row","op":"clear"}');
    expect(hoja().summary).toBeUndefined();
    // Agrupar a mano lo pone donde siempre.
    manda('outline', '{"axis":"row","op":"auto"}');
    manda('subtotal', '{"range":"A1:A3","remove":true}');
    expect(hoja().summary).toBeUndefined();
  });

  test('ir a los datos que no cumplen, estricta o no la validación', () => {
    l = montarHoja({});
    l.recibir({
      active: 0,
      sheets: [
        {
          name: 'Hoja',
          cells: { A1: '5', A2: '50', A3: '=60', B2: '50', B3: '4' },
          validations: [
            { range: 'A1:A3', type: 'number', op: 'le', a: '10', strict: true },
            { range: 'B1:B3', type: 'number', op: 'le', a: '10' },
          ],
        },
      ],
    });
    manda('gotospecial', 'invalid');
    expect(document.body.textContent).toContain('Datos que no cumplen su validación: 1 de 2');
    manda('gotospecial', 'validation');
    expect(document.body.textContent).toContain('Validación de datos: 1 de 6');
  });
});
