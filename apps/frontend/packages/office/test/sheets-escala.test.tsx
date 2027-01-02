/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La escala de tiempo sobre la hoja: sobre una columna del autofiltro es su condición
 * «entre», y sobre una tabla dinámica, un tramo de fechas que la vuelve a calcular.
 */
import { expect, test } from 'bun:test';
import { act } from 'preact/test-utils';
import { montarHoja } from './lienzo-hoja';
import { stripHtml } from '../src/editor/sheets/format';
import { dispatchSheetCommand } from '../src/editor/sheets/mando';
import type { SheetData } from '../src/editor/types';

type Hoja = ReturnType<typeof montarHoja>;

/** Enero, febrero y noviembre de 2026, y una fila sin fecha. */
const CELDAS = {
  A1: 'Fecha',
  B1: 'Importe',
  A2: '46027',
  B2: '10',
  A3: '46060',
  B3: '20',
  A4: '46340',
  B4: '40',
  A5: 'sin fecha',
  B5: '80',
};

const hoja = (h: Hoja): SheetData => h.guardado()!.sheets[0]!;
const boton = (h: Hoja, nombre: string): HTMLButtonElement =>
  h.host.querySelector<HTMLButtonElement>(`button[aria-label="${nombre}"]`)!;
const pulsar = (el: HTMLElement): void => {
  void act(() => el.click()); // sin puntero (`detail` 0), como Intro
};
const tecla = (el: HTMLElement, key: string, shiftKey = false): void => {
  void act(() => {
    el.dispatchEvent(
      new KeyboardEvent('keydown', { key, shiftKey, bubbles: true, cancelable: true }),
    );
  });
};
const elegidos = (h: Hoja): (string | null)[] =>
  [...h.host.querySelectorAll('[data-periodo][aria-pressed="true"]')].map((b) =>
    b.getAttribute('aria-label'),
  );

test('sobre una columna: elige, alarga, cambia de unidad y borra el filtro', () => {
  const h = montarHoja(CELDAS);
  act(() =>
    dispatchSheetCommand('sliceradd', JSON.stringify({ range: 'A1:B5', col: 0, dates: 'months' })),
  );
  expect(hoja(h).slicers).toMatchObject([{ col: 0, dates: 'months' }]);
  expect(h.host.textContent).toContain('Todas las fechas');
  // Empieza por el año de la última fecha, con los doce meses a la vista.
  expect(h.host.querySelectorAll('[data-periodo]')).toHaveLength(12);

  pulsar(boton(h, 'enero 2026'));
  expect(hoja(h).autofilter?.cond).toEqual({
    '0': { op: 'between', a: '01/01/2026', b: '31/01/2026' },
  });
  expect(elegidos(h)).toEqual(['enero 2026']);

  tecla(boton(h, 'enero 2026'), 'ArrowRight', true);
  expect(hoja(h).autofilter?.cond?.['0']).toMatchObject({ a: '01/01/2026', b: '28/02/2026' });
  expect(h.host.textContent).toContain('enero 2026 – febrero 2026');

  // La unidad es de la tarjeta: lo filtrado no cambia, y se dice por sus días.
  const unidad = h.host.querySelector<HTMLSelectElement>('select[aria-label="Unidad de tiempo"]')!;
  void act(() => {
    unidad.value = 'years';
    unidad.dispatchEvent(new Event('change', { bubbles: true }));
  });
  expect(hoja(h).slicers).toMatchObject([{ dates: 'years' }]);
  expect(hoja(h).autofilter?.cond?.['0']).toMatchObject({ a: '01/01/2026', b: '28/02/2026' });
  expect(h.host.textContent).toContain('1/1/2026 – 28/2/2026');

  pulsar(boton(h, 'Borrar filtro'));
  expect(hoja(h).autofilter?.cond).toBeUndefined();
  expect(elegidos(h)).toEqual([]);
  h.cerrar();
});

test('arrastrar por la regla coge los periodos seguidos, en un solo paso', () => {
  const h = montarHoja(CELDAS, {
    autofilter: { row: 0, c1: 0, c2: 1 },
    slicers: [{ id: 's1', col: 0, dates: 'months', x: 200, y: 48 }],
  });
  const regla = h.host.querySelector<HTMLElement>('[aria-label="Fechas de Fecha"]')!;
  regla.setPointerCapture = () => {};
  regla.getBoundingClientRect = () => ({ left: 0, width: 120 }) as DOMRect;
  const evento = (tipo: string, x: number, shiftKey = false): void => {
    void act(() => {
      regla.dispatchEvent(
        new PointerEvent(tipo, { bubbles: true, clientX: x, button: 0, pointerId: 1, shiftKey }),
      );
    });
  };
  evento('pointerdown', 35);
  evento('pointermove', 12);
  expect(h.guardado()).toBeNull(); // mientras se arrastra no filtra
  expect(elegidos(h)).toHaveLength(3);
  evento('pointerup', 12);
  expect(hoja(h).autofilter?.cond?.['0']).toMatchObject({ a: '01/02/2026', b: '30/04/2026' });
  evento('pointerdown', 115, true);
  evento('pointerup', 115);
  expect(hoja(h).autofilter?.cond?.['0']).toMatchObject({ a: '01/02/2026', b: '31/12/2026' });
  h.cerrar();
});

test('sobre una tabla dinámica la vuelve a calcular, y al quitarla vuelve entera', () => {
  const h = montarHoja(CELDAS);
  act(() =>
    dispatchSheetCommand(
      'pivot',
      JSON.stringify({
        source: 'A1:B5',
        anchor: 'D1',
        rows: [],
        cols: [],
        values: [{ field: 1, fn: 'sum' }],
      }),
    ),
  );
  const nombre = hoja(h).pivots![0]!.name;
  const total = (): string | undefined => {
    const c = hoja(h).cells['E2'];
    return c === undefined ? undefined : stripHtml(c);
  };
  expect(total()).toBe('150');
  act(() =>
    dispatchSheetCommand('sliceradd', JSON.stringify({ pivot: nombre, col: 0, dates: 'quarters' })),
  );
  pulsar(boton(h, 'T1 2026'));
  expect(hoja(h).pivots![0]!.dateFilters).toEqual([{ field: 0, from: 46023, to: 46112 }]);
  expect(total()).toBe('30');
  expect(hoja(h).forma).toBe(4); // una nativa sin actualizar no la reescribe
  pulsar(boton(h, 'Eliminar segmentación'));
  expect(hoja(h).slicers).toBeUndefined();
  expect(hoja(h).pivots![0]!.dateFilters).toBeUndefined();
  expect(total()).toBe('150');
  h.cerrar();
});

test('sin fechas lo dice, y un campo puede tener lista y escala a la vez', () => {
  const h = montarHoja({ A1: 'Zona', A2: 'Norte' });
  const poner = (dates?: string): void => {
    act(() => dispatchSheetCommand('sliceradd', JSON.stringify({ range: 'A1:A2', col: 0, dates })));
  };
  poner('days');
  expect(h.host.textContent).toContain('Este campo no tiene fechas.');
  poner();
  poner('years'); // ya hay una escala de esa columna
  expect(hoja(h).slicers!.map((s) => s.dates)).toEqual(['days', undefined]);
  h.cerrar();
});
