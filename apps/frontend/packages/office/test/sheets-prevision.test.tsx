/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La hoja de previsión: los vectores que comparte con la app nativa
 * (apps/nucleo/formula/analisis/prevision_test.go), el cuadro y la hoja que deja.
 */
import { afterEach, beforeAll, describe, expect, test } from 'bun:test';
import { act } from 'preact/test-utils';
import { valorLiteral } from '@sytue/formula/ligero';
import { montarHoja, type Lienzo } from './lienzo-hoja';
import { OTHER, SERIES_COLORS } from '../src/editor/sheets/escena';
import { dispatchSheetCommand } from '../src/editor/sheets/mando';
import { cargarRegion } from '../src/editor/sheets/numfmt-mask';
import {
  columnasDePrevision,
  leerSerie,
  maxEstacion,
  saneaPrevision,
  tablaPrevision,
  type OrdenPrevision,
} from '../src/editor/sheets/prevision';
import type { SheetModel } from '../src/editor/types';
import v from '../../../../nucleo/formula/analisis/testdata/prevision.json';

describe('como la app nativa', () => {
  test.each(v.casos)('$nombre', (caso) => {
    const o = saneaPrevision({ ...caso.orden, time: 'A', values: 'B' })!;
    const col = (k: number) => caso.filas.map((f) => valorLiteral(f[k]!));
    const s = leerSerie(col(0), col(1), o.agg);
    if (typeof s === 'string') return expect(s).toBe(caso.mal as typeof s);
    expect(tablaPrevision(o, s, v.rotulos)).toEqual({
      filas: caso.sale!,
      medidas: caso.medidas!,
      hay: caso.hay!,
    });
    expect(maxEstacion(s)).toBe(caso.estacion!);
  });

  test('las columnas que propone y las órdenes que no valen', () => {
    for (const { hoja, es } of v.zonas) {
      const zona = { c1: 0, r1: 0, c2: hoja[0]!.length - 1, r2: hoja.length - 1 };
      const cols = columnasDePrevision(zona, (c, r) => valorLiteral(hoja[r]![c]!));
      expect(cols).toEqual(es as [number, number] | null);
    }
    for (const { orden, queda } of v.ordenes)
      expect(saneaPrevision(orden)).toEqual(queda as OrdenPrevision);
    for (const x of [null, 3, {}, { time: 'A1:A3' }]) expect(saneaPrevision(x)).toBeNull();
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

  const cuadro = () => document.querySelector('[role="dialog"]');
  const campo = (rotulo: string) => {
    const et = [...cuadro()!.querySelectorAll('label')].find((x) => x.textContent === rotulo);
    return cuadro()!.querySelector<HTMLInputElement | HTMLSelectElement>(`[id="${et!.htmlFor}"]`)!;
  };
  const poner = (rotulo: string, valor: string) => {
    const x = campo(rotulo);
    void act(() => {
      x.value = valor;
      x.dispatchEvent(new Event(x.tagName === 'SELECT' ? 'change' : 'input', { bubbles: true }));
    });
  };
  const aceptar = () => cuadro()!.querySelector<HTMLButtonElement>('button[type="submit"]')!;
  const enviar = () =>
    void act(() => {
      cuadro()!
        .querySelector('form')!
        .dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    });
  const guardado = () => l!.guardado() as SheetModel;

  // Enero a junio de 2025, con las ventas en euros.
  const MESES = [45658, 45689, 45717, 45748, 45778, 45809];
  const libro = (mas: Partial<SheetModel> = {}): SheetModel => ({
    active: 0,
    sheets: [
      {
        name: 'Ventas',
        cells: Object.fromEntries([
          ['A1', 'Mes'],
          ['B1', 'Ventas'],
          ...MESES.flatMap((x, i) => [
            [`A${i + 2}`, String(x)],
            [`B${i + 2}`, String(100 + i * 10)],
          ]),
        ]) as Record<string, string>,
        formats: { A2: { id: 'date' }, B2: { id: 'currency' } },
      },
    ],
    ...mas,
  });

  test('el cuadro propone las columnas y deja una hoja con su tabla y su gráfico', () => {
    l = montarHoja({});
    l.recibir(libro());
    l.pulsar('B3');
    void act(() => dispatchSheetCommand('forecast'));
    expect([campo('Fechas').value, campo('Valores').value]).toEqual(['A1:A7', 'B1:B7']);
    expect(campo('Periodos que se prevén').getAttribute('placeholder')).toBe('2');
    enviar();
    expect(cuadro()).toBeNull();

    const m = guardado();
    expect([m.active, m.sheets.length, m.sheets[1]!.name]).toEqual([1, 2, 'Previsión 1']);
    const h = m.sheets[1]!;
    expect(h.cells['A1']).toBe('<b>Mes</b>');
    expect(h.cells['E1']).toBe('<b>Límite superior</b>');
    expect([h.cells['C6'], h.cells['C7']]).toEqual([undefined, '150']);
    expect(h.cells['C8']).toBe('=FORECAST.ETS(A8,$B$2:$B$7,$A$2:$A$7,1,1)');
    expect(h.cells['D9']).toContain('=C9-FORECAST.ETS.CONFINT(A9,');
    expect(h.cells['A10']).toBeUndefined();
    expect([h.formats?.['A8'], h.formats?.['C8'], h.formats?.['A1']]).toEqual([
      { id: 'date' },
      { id: 'currency' },
      undefined,
    ]);
    expect(h.tables?.[0]?.range).toBe('A1:E9');
    expect(h.autofilter).toMatchObject({ row: 0, c1: 0, c2: 4 });
    expect(h.charts?.[0]).toMatchObject({
      type: 'line',
      range: 'A1:E9',
      blanks: 'gap',
      colors: [SERIES_COLORS[0], SERIES_COLORS[4], OTHER, OTHER],
    });
  });

  test('con columnas, medidas y un ciclo fijado a mano', () => {
    l = montarHoja({});
    l.recibir(libro());
    l.pulsar('A1');
    void act(() => dispatchSheetCommand('forecast'));
    poner('Tipo', 'bar');
    poner('Estacionalidad', 'manual');
    // Con seis meses no cabe un ciclo de doce dos veces.
    expect(cuadro()!.textContent).toContain('como mucho, 3 periodos');
    expect(aceptar().disabled).toBe(true);
    poner('Periodos de cada ciclo', '3');
    poner('Periodos que se prevén', '4');
    poner('Confianza (%)', '100');
    expect(aceptar().disabled).toBe(true);
    poner('Confianza (%)', '80');
    const medidas = [...cuadro()!.querySelectorAll('label')].find((x) =>
      x.textContent?.includes('Medidas del modelo'),
    )!;
    void act(() => medidas.querySelector('input')!.click());
    enviar();
    const h = guardado().sheets[1]!;
    expect(h.cells['C7']).toBeUndefined();
    expect(h.cells['D11']).toContain('$A$2:$A$7,0.8,3,1)');
    expect([h.cells['G1'], h.cells['G2']]).toEqual(['<b>Medida</b>', 'α']);
    expect(h.cells['H8']).toBe('=FORECAST.ETS.STAT($B$2:$B$7,$A$2:$A$7,7,3,1)');
    expect(h.charts?.[0]).toMatchObject({ type: 'combo', lineSeries: [2, 3] });
  });

  test('dice qué falla y no deja una hoja a medias', () => {
    l = montarHoja({});
    l.recibir(libro());
    l.pulsar('A1');
    void act(() => dispatchSheetCommand('forecast'));
    poner('Fechas', 'Nada!A1:A7');
    expect(cuadro()!.textContent).toContain('Escribe un rango de este libro');
    poner('Fechas', 'A1:A3');
    expect(cuadro()!.textContent).toContain('uno por cada fecha');
    poner('Valores', 'B1:B3');
    expect(cuadro()!.textContent).toContain('al menos tres fechas');
    expect(aceptar().disabled).toBe(true);
    poner('Fechas', 'A:A');
    poner('Valores', 'B:B');
    expect(aceptar().disabled).toBe(false);
    void act(() =>
      dispatchSheetCommand('forecast', '{"time":"A1:A7","values":"B1:B7","season":9}'),
    );
    expect(document.body.textContent).toContain('como mucho, 3 periodos');
    expect(l.guardado()).toBeNull();
  });

  test('con la estructura del libro protegida no se añade', () => {
    l = montarHoja({});
    l.recibir(libro({ protect: {} }));
    void act(() => dispatchSheetCommand('forecast', '{"time":"A1:A7","values":"B1:B7"}'));
    expect(l.guardado()).toBeNull();
  });
});
