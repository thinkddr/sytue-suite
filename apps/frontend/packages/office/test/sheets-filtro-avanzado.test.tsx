/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El filtro avanzado: los vectores que comparte con la app nativa
 * (apps/nucleo/formula/analisis/filtro_avanzado_test.go).
 */
import { afterEach, beforeAll, describe, expect, test } from 'bun:test';
import { act } from 'preact/test-utils';
import { cargarFunciones, Engine } from '@sytue/formula/motor';
import { rangoDeHoja } from '../src/editor/sheets/consolidar';
import {
  columnasQueSeCopian,
  filasQueValen,
  saneaFiltroAvanzado,
} from '../src/editor/sheets/filtroAvanzado';
import { A1 } from '../src/editor/sheets/format';
import { dispatchSheetCommand } from '../src/editor/sheets/mando';
import { cargarRegion } from '../src/editor/sheets/numfmt-mask';
import type { SheetData, SheetModel } from '../src/editor/types';
import { montarHoja, type Lienzo } from './lienzo-hoja';
import v from '../../../../nucleo/formula/analisis/testdata/filtro_avanzado.json';

describe('como la app nativa', () => {
  beforeAll(() => cargarFunciones());

  test('las filas que valen', () => {
    const m = new Engine({ sheets: ['Datos'] });
    const celdas = v.celdas as Record<string, string>;
    for (const [ref, texto] of Object.entries(celdas)) m.setCell('Datos', ref, texto);
    const rango = (x: string) => rangoDeHoja(x, 'Datos', ['Datos'])!;
    for (const x of v.casos) {
      const sale = filasQueValen(
        m,
        rango('A1:C6'),
        x.criterios === '' ? null : rango(x.criterios),
        (c, r) => (celdas[A1(c, r)]?.startsWith('=') ? celdas[A1(c, r)]! : ''),
        x.unicas ?? null,
      );
      const dado = Array.isArray(sale) ? sale.map((r) => r + 1) : sale.campo;
      expect([x.criterios, dado]).toEqual([x.criterios, x.sale ?? x.campo!]);
    }
  });

  test('las columnas que se copian', () => {
    for (const x of v.columnas)
      expect(columnasQueSeCopian(x.datos, x.destino)).toEqual(x.sale ?? { campo: x.campo! });
  });

  test('la orden', () => {
    expect(saneaFiltroAvanzado({ range: ' A1:B3 ', criteria: '', copyTo: 3, unique: 1 })).toEqual({
      range: 'A1:B3',
    });
    expect(saneaFiltroAvanzado({ criteria: 'A1' })).toBeNull();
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
  const libro = (mas: Partial<SheetData> = {}): SheetModel => ({
    active: 0,
    sheets: [
      {
        name: 'Datos',
        cells: {
          A1: '<b>Tienda</b>',
          B1: 'Ventas',
          C1: 'Doble',
          A2: 'Norte',
          B2: '100',
          C2: '=B2*2',
          A3: 'Sur',
          B3: '250',
          C3: '=B3*2',
          A4: 'Este',
          B4: '300',
          C4: '=B4*2',
          A5: 'Sur',
          B5: '250',
          C5: '=B5*2',
          E1: 'Ventas',
          E2: '>200',
        },
        formats: { B3: { id: 'currency' } },
        ...mas,
      },
      { name: 'Otra', cells: { B2: 'Doble', C2: 'tienda', B6: 'viejo', C6: 'viejo', B8: 'lejos' } },
    ],
  });
  const manda = (orden: object): void => {
    void act(() => dispatchSheetCommand('advfilter', JSON.stringify(orden)));
  };
  const hoja = (i = 0): SheetData => l!.guardado()!.sheets[i]!;

  test('oculta las filas que no cumplen, y sin criterios vuelven todas', () => {
    l = montarHoja({});
    l.recibir(libro({ hiddenRows: [{ start: 2, end: 2 }] }));
    manda({ range: 'A1:C5', criteria: 'E1:E2', unique: true });
    expect(hoja().hiddenRows).toEqual([
      { start: 1, end: 1 },
      { start: 4, end: 4 },
    ]);
    manda({ range: 'A1:C5' });
    expect(hoja().hiddenRows).toBeUndefined();
  });

  test('copia a otra hoja solo las columnas cuyos encabezados ya están', () => {
    l = montarHoja({});
    l.recibir(libro());
    manda({ range: 'A:C', criteria: 'E1:E2', copyTo: 'Otra!B2' });
    expect(hoja(1).cells).toEqual({
      B2: 'Doble',
      C2: 'tienda',
      B3: '500',
      C3: 'Sur',
      B4: '600',
      C4: 'Este',
      B5: '500',
      C5: 'Sur',
      B8: 'lejos',
    });
    expect(hoja().hiddenRows).toBeUndefined();
  });

  test('copia con su formato a un sitio vacío, y no encima de los datos', () => {
    l = montarHoja({});
    l.recibir(libro());
    manda({ range: 'A1:B5', criteria: 'E1:E2', copyTo: 'A4', unique: true });
    expect(l.guardado()).toBeNull();
    manda({ range: 'A1:B5', criteria: 'E1:E2', copyTo: 'A8', unique: true });
    const h = hoja();
    expect([h.cells['A8'], h.cells['B9'], h.cells['A10'], h.cells['A11']]).toEqual([
      '<b>Tienda</b>',
      '250',
      'Este',
      undefined,
    ]);
    expect(h.formats?.['B9']).toEqual({ id: 'currency' });
  });

  test('con la hoja protegida no hace nada', () => {
    l = montarHoja({});
    l.recibir(libro({ protect: {} }));
    manda({ range: 'A1:C5', criteria: 'E1:E2' });
    expect(l.guardado()).toBeNull();
  });
});
