/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Crear nombres desde la selección: los vectores que comparte con la app nativa
 * (apps/nucleo/formula/analisis/nombres_test.go).
 */
import { afterEach, beforeAll, describe, expect, test } from 'bun:test';
import { act } from 'preact/test-utils';
import { valorLiteral } from '@sytue/formula/ligero';
import { A1 } from '../src/editor/sheets/format';
import { dispatchSheetCommand } from '../src/editor/sheets/mando';
import {
  crearNombres,
  ladosPropuestos,
  nombreDeRotulo,
  nombresDesde,
  type LadosNombres,
} from '../src/editor/sheets/nombres';
import { cargarRegion } from '../src/editor/sheets/numfmt-mask';
import type { SheetModel } from '../src/editor/types';
import { montarHoja, type Lienzo } from './lienzo-hoja';
import v from '../../../../nucleo/formula/analisis/testdata/nombres.json';

const zonaDe = (hoja: string[][]) => ({
  c1: 0,
  r1: 0,
  c2: hoja[0]!.length - 1,
  r2: hoja.length - 1,
});
const lados = (x: string): LadosNombres => ({
  ...(x.includes('t') && { top: true }),
  ...(x.includes('l') && { left: true }),
  ...(x.includes('b') && { bottom: true }),
  ...(x.includes('r') && { right: true }),
});

describe('como la app nativa', () => {
  test('el nombre de cada rótulo', () => {
    for (const [rotulo, sale] of v.rotulos)
      expect([rotulo!, nombreDeRotulo(rotulo!)]).toEqual([rotulo!, sale!]);
  });

  test('los bordes que se proponen', () => {
    for (const { hoja, lados: l } of v.propuestos) {
      const esTexto = (c: number, r: number) => {
        const x = valorLiteral(hoja[r]![c]!);
        return x === '' ? null : typeof x === 'string';
      };
      expect(ladosPropuestos(zonaDe(hoja), esTexto)).toEqual(lados(l));
    }
  });

  test('los nombres y sus rangos', () => {
    for (const { hoja, lados: l, sale } of v.casos) {
      const dado = nombresDesde(zonaDe(hoja), lados(l), (c, r) => hoja[r]![c]!);
      expect(
        dado.map(({ nombre, rect: x }) => [nombre, `${A1(x.c1, x.r1)}:${A1(x.c2, x.r2)}`]),
      ).toEqual(sale);
    }
  });
});

test('no cambia los que ya existen, y dice cuáles', () => {
  const rect = (r: number) => ({ c1: 1, r1: r, c2: 1, r2: r + 1 });
  const model: SheetModel = {
    active: 0,
    names: [
      { name: 'Norte', ref: "'Mi hoja'!$B$1:$B$2" },
      { name: 'Sur', ref: '0.21' },
    ],
    sheets: [{ name: 'Mi hoja', cells: {}, tables: [{ name: 'Tabla1', range: 'A1:B2' }] }],
  };
  const res = crearNombres(
    model,
    ['Norte', 'SUR', 'tabla1', 'Este'].map((nombre, i) => ({ nombre, rect: rect(i) })),
    'Mi hoja',
  );
  expect([res.hechos, res.ocupados]).toEqual([1, ['SUR', 'tabla1']]);
  expect(res.model.names?.at(-1)).toEqual({ name: 'Este', ref: "'Mi hoja'!$B$4:$B$5" });
  expect(crearNombres(model, [], 'Mi hoja').model).toBe(model);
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

  test('el cuadro propone los bordes con rótulos y crea los nombres', () => {
    l = montarHoja({});
    l.recibir({
      active: 0,
      sheets: [
        {
          name: 'Datos',
          cells: { A2: 'Norte', A3: 'Sur', B1: 'Enero', C1: 'Mes 2', B2: '1', C2: '2', B3: '3' },
        },
      ],
    });
    l.pulsar('B2');
    void act(() => dispatchSheetCommand('namesfrom'));
    const cuadro = document.querySelector('[role="dialog"]')!;
    expect(cuadro.textContent).toContain('A1:C3');
    const casillas = [...cuadro.querySelectorAll<HTMLInputElement>('input[type="checkbox"]')];
    expect(casillas.map((x) => x.checked)).toEqual([true, true, false, false]);
    const enviar = cuadro.querySelector<HTMLButtonElement>('button[type="submit"]')!;
    void act(() => {
      enviar.form!.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    });
    expect(l.guardado()!.names).toEqual([
      { name: 'Enero', ref: 'Datos!$B$2:$B$3' },
      { name: 'Mes_2', ref: 'Datos!$C$2:$C$3' },
      { name: 'Norte', ref: 'Datos!$B$2:$C$2' },
      { name: 'Sur', ref: 'Datos!$B$3:$C$3' },
    ]);
  });
});
