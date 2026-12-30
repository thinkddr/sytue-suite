/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que flota sobre la hoja sigue a la celda en la que empieza (sheets/seguir.ts). Las cuentas
 * se prueban con los vectores `seguir`; aquí, que cada orden que cambia la rejilla las usa.
 */
import { expect, test } from 'bun:test';
import { act } from 'preact/test-utils';
import { montarHoja } from './lienzo-hoja';
import { dispatchSheetCommand } from '../src/editor/sheets/mando';
import type { SheetData } from '../src/editor/types';

/** Los tres empiezan en C6: 40 + 2·96 + 8 y 24 + 5·24 + 6. */
const [X, Y] = [240, 150];
const objetos: Partial<SheetData> = {
  charts: [{ id: 'g', type: 'bar', range: 'A1:B3', x: X, y: Y }],
  slicers: [{ id: 's', col: 0, x: X, y: Y }],
  figures: [{ id: 'f', kind: 'shape', shape: 'rect', x: X, y: Y, w: 80, h: 40 }],
  autofilter: { row: 0, c1: 0, c2: 1 },
};
const CELDAS = { A1: 'Zona', B1: 'Total', A2: 'Norte', B2: '1', A3: 'Sur', B3: '2' };

const mandar = (cmd: Parameters<typeof dispatchSheetCommand>[0], valor?: unknown): void => {
  void act(() => {
    dispatchSheetCommand(cmd, typeof valor === 'string' ? valor : JSON.stringify(valor ?? {}));
  });
};

test('insertar, borrar, ensanchar y ocultar se los llevan; deshacer los devuelve', () => {
  const h = montarHoja(CELDAS, objetos);
  const sitios = (): (number | undefined)[][] => {
    const s = h.guardado()!.sheets[0]!;
    return [s.charts![0]!, s.slicers![0]!, s.figures![0]!].map((o) => [o.x, o.y]);
  };
  const espera = (x: number, y: number): void => {
    expect(sitios()).toEqual([
      [x, y],
      [x, y],
      [x, y],
    ]);
  };
  // La celda activa es A1: todo lo que se inserta va por encima y a la izquierda.
  mandar('insrow', 'above');
  espera(X, Y + 24);
  mandar('inscol', 'left');
  espera(X + 96, Y + 24);
  mandar('delrow');
  mandar('delcol');
  espera(X, Y);
  mandar('colwidth', '200');
  espera(X + 104, Y);
  mandar('hide', { axis: 'row', op: 'hide' });
  espera(X + 104, Y - 24);
  mandar('hide', { axis: 'row', op: 'show' });
  espera(X + 104, Y);
  h.tecla('z', { ctrlKey: true });
  espera(X + 104, Y - 24);
});

test('con la hoja protegida sin permiso para los objetos se quedan donde están', () => {
  const h = montarHoja(CELDAS, {
    ...objetos,
    protect: { insertRows: true, formatCells: true },
  });
  mandar('insrow', 'above');
  mandar('rowheight', '60');
  const s = h.guardado()!.sheets[0]!;
  expect(s.cells.A2).toBe('Zona');
  expect([s.charts![0]!.y, s.slicers![0]!.y, s.figures![0]!.y]).toEqual([Y, Y, Y]);
});
