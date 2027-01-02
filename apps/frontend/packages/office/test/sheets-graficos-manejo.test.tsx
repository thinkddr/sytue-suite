/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los gráficos nuevos manejados en la hoja: el de una tabla dinámica pinta la tabla sin sus
 * totales, y el editor marca los totales de una cascada y los intervalos de un histograma.
 */
import { expect, test } from 'bun:test';
import { act } from 'preact/test-utils';
import { montarHoja } from './lienzo-hoja';
import { dispatchSheetCommand } from '../src/editor/sheets/mando';
import type { SheetData, SheetModel } from '../src/editor/types';

const DINAMICA = {
  name: 'TablaDinámica1',
  source: 'F1:G4',
  anchor: 'A1',
  range: 'A1:B4',
  rows: [{ field: 0 }],
  cols: [],
  values: [{ field: 1, fn: 'sum' }],
};
const TABLA = {
  A1: 'Zona',
  B1: 'Suma',
  A2: 'Norte',
  B2: '30',
  A3: 'Sur',
  B3: '15',
  A4: 'Total',
  B4: '45',
};

const titulos = (host: HTMLElement): (string | null)[] =>
  [...host.querySelectorAll('section svg rect title')].map((x) => x.textContent);
const conRotulo = (host: HTMLElement, texto: string): HTMLElement =>
  [...host.querySelectorAll<HTMLElement>('section label')].find((x) =>
    x.textContent.includes(texto),
  )!;
const pulsar = (el: Element): void =>
  void act(() => {
    el.dispatchEvent(new MouseEvent('click', { bubbles: true }));
  });

test('un gráfico dinámico pinta su tabla, sin el total, y dice de cuál es', () => {
  const h = montarHoja(TABLA, { pivots: [DINAMICA] } as unknown as Partial<SheetData>);
  act(() => {
    dispatchSheetCommand(
      'chartadd',
      JSON.stringify({ type: 'bar', range: 'A1:B4', pivot: 'TablaDinámica1' }),
    );
  });
  expect(h.guardado()!.sheets[0]!.charts![0]).toMatchObject({
    type: 'bar',
    pivot: 'TablaDinámica1',
  });
  expect(titulos(h.host)).toEqual(['Norte — Suma: 30', 'Sur — Suma: 15']);
  expect(h.host.querySelector('section')!.textContent).toContain('TablaDinámica1');
  h.cerrar();
});

test('los datos de un gráfico pueden estar en otra hoja', () => {
  const libro = (hoja: string): SheetModel => ({
    active: 0,
    sheets: [
      {
        name: 'Panel',
        cells: { A2: 'Mal', B2: '99' },
        charts: [{ id: 'g', type: 'bar', range: 'A1:B2', x: 0, y: 0, sheet: hoja }],
      },
      { name: 'Datos', cells: { A1: 'Zona', B1: 'Ventas', A2: 'Norte', B2: '30', B3: '40' } },
    ],
  });
  const h = montarHoja({});
  h.recibir(libro('Datos'));
  expect(titulos(h.host)).toEqual(['Norte — Ventas: 30']);
  expect(h.host.querySelector('section')!.textContent).toContain('Datos!A1:B2');
  // Se cambia escribiendo la hoja; una que no existe no se puede aplicar.
  pulsar(h.host.querySelector('section button[aria-label="Editar gráfico"]')!);
  const campo = conRotulo(h.host, 'Rango').querySelector('input')!;
  const aplicar = (): HTMLButtonElement =>
    [...h.host.querySelectorAll<HTMLButtonElement>('section button')].find(
      (b) => b.textContent === 'Aplicar',
    )!;
  const escribir = (texto: string): void =>
    void act(() => {
      campo.value = texto;
      campo.dispatchEvent(new Event('input', { bubbles: true }));
    });
  escribir('Otra!A1:B3');
  expect(aplicar().disabled).toBe(true);
  escribir('datos!A1:B3');
  pulsar(aplicar());
  expect(h.guardado()!.sheets[0]!.charts![0]).toMatchObject({ range: 'A1:B3', sheet: 'Datos' });
  expect(titulos(h.host)).toHaveLength(2);
  // Borrada la hoja de los datos, no pinta la suya.
  h.recibir(libro('Ya no está'));
  expect(h.host.querySelectorAll('section svg rect')).toHaveLength(0);
  h.cerrar();
});

test('en el editor se marcan los totales de una cascada', () => {
  const h = montarHoja(
    {
      A1: 'Mes',
      B1: 'Neto',
      A2: 'Inicio',
      B2: '100',
      A3: 'Ventas',
      B3: '40',
      A4: 'Final',
      B4: '140',
    },
    { charts: [{ id: 'g', type: 'waterfall', range: 'A1:B4', x: 0, y: 0 }] },
  );
  pulsar(h.host.querySelector('section button[aria-label="Editar gráfico"]')!);
  pulsar(conRotulo(h.host, 'Final').querySelector('input')!);
  pulsar([...h.host.querySelectorAll('section button')].find((b) => b.textContent === 'Aplicar')!);
  expect(h.guardado()!.sheets[0]!.charts![0]!.totals).toEqual([2]);
  // El total sale de cero: su barra es tan alta como la suma de las otras dos.
  const altos = [...h.host.querySelectorAll('section svg rect')].map((r) =>
    Number(r.getAttribute('height')),
  );
  expect(altos[2]!).toBeCloseTo(altos[0]! + altos[1]!, 0);
  h.cerrar();
});

test('el editor de un histograma pide cuántos intervalos', () => {
  const h = montarHoja(
    { A1: 'Nota', A2: '1', A3: '2', A4: '3', A5: '8' },
    { charts: [{ id: 'g', type: 'histogram', range: 'A1:A5', x: 0, y: 0 }] },
  );
  pulsar(h.host.querySelector('section button[aria-label="Editar gráfico"]')!);
  const campo = h.host.querySelector<HTMLInputElement>('section input[type="number"]')!;
  act(() => {
    campo.value = '7';
    campo.dispatchEvent(new Event('input', { bubbles: true }));
  });
  pulsar([...h.host.querySelectorAll('section button')].find((b) => b.textContent === 'Aplicar')!);
  expect(h.guardado()!.sheets[0]!.charts![0]!.bins).toBe(7);
  expect(h.host.querySelectorAll('section svg rect')).toHaveLength(7);
  h.cerrar();
});

test('el editor pone los límites, la escala, la tendencia, las barras de error y los huecos', () => {
  const h = montarHoja(
    { A1: 'Mes', B1: 'Ventas', A2: '1', B2: '10', A3: '2', B3: '100', A4: '3', B4: '1000' },
    { charts: [{ id: 'g', type: 'line', range: 'A1:B4', x: 0, y: 0 }] },
  );
  const guardado = (): unknown => h.guardado()!.sheets[0]!.charts![0];
  const abrir = (): void =>
    pulsar(h.host.querySelector('section button[aria-label="Editar gráfico"]')!);
  const aplicar = (): void =>
    pulsar(
      [...h.host.querySelectorAll('section button')].find((b) => b.textContent === 'Aplicar')!,
    );
  const escribir = (rotulo: string, texto: string): void =>
    void act(() => {
      const campo = conRotulo(h.host, rotulo).querySelector('input')!;
      campo.value = texto;
      campo.dispatchEvent(new Event('input', { bubbles: true }));
    });
  const elegir = (rotulo: string, valor: string): void =>
    void act(() => {
      const lista = conRotulo(h.host, rotulo).querySelector('select')!;
      lista.value = valor;
      lista.dispatchEvent(new Event('change', { bubbles: true }));
    });
  abrir();
  escribir('Mínimo', '0,5');
  escribir('Máximo', 'mucho'); // no se entiende: no se guarda
  pulsar(conRotulo(h.host, 'logarítmica').querySelector('input')!);
  elegir('Línea de tendencia', 'poly');
  escribir('Grado', '3');
  pulsar(conRotulo(h.host, 'ecuación').querySelector('input')!);
  elegir('Barras de error', 'percent');
  escribir('Cantidad', '7,5');
  elegir('Celdas vacías', 'gap');
  aplicar();
  expect(guardado()).toEqual({
    id: 'g',
    type: 'line',
    range: 'A1:B4',
    x: 0,
    y: 0,
    min: 0.5,
    log: true,
    trend: 'poly',
    trendOrder: 3,
    trendEq: true,
    errors: 'percent',
    errorValue: 7.5,
    blanks: 'gap',
  });
  expect(h.host.querySelector('section')!.textContent).toContain('R² = 1');
  // Al pasarlo a apilado se quita lo que ahí no vale.
  abrir();
  elegir('Tipo', 'bar');
  pulsar(conRotulo(h.host, 'Apilado').querySelector('input')!);
  pulsar(conRotulo(h.host, '100 %').querySelector('input')!);
  aplicar();
  expect(guardado()).toEqual({
    id: 'g',
    type: 'bar',
    range: 'A1:B4',
    x: 0,
    y: 0,
    stacked: true,
    percent: true,
  });
  h.cerrar();
});

test('el editor da los límites del eje secundario, lo prolongado y los errores de un rango', () => {
  const h = montarHoja(
    { A1: 'X', B1: 'Y', A2: '1', B2: '2', A3: '2', B3: '4', A4: '3', B4: '6', D2: '1', D3: '0,5' },
    { charts: [{ id: 'g', type: 'line', range: 'A1:B4', x: 0, y: 0 }] },
  );
  const boton = (texto: string): HTMLButtonElement =>
    [...h.host.querySelectorAll<HTMLButtonElement>('section button')].find(
      (b) => b.textContent === texto,
    )!;
  const abrir = (): void =>
    pulsar(h.host.querySelector('section button[aria-label="Editar gráfico"]')!);
  const poner = (campo: HTMLInputElement, texto: string): void =>
    void act(() => {
      campo.value = texto;
      campo.dispatchEvent(new Event('input', { bubbles: true }));
    });
  const campo = (rotulo: string, k = 0): HTMLInputElement =>
    [...h.host.querySelectorAll<HTMLElement>('section label')]
      .filter((x) => x.textContent.includes(rotulo))
      [k]!.querySelector('input')!;
  const elegir = (rotulo: string, valor: string): void =>
    void act(() => {
      const lista = conRotulo(h.host, rotulo).querySelector('select')!;
      lista.value = valor;
      lista.dispatchEvent(new Event('change', { bubbles: true }));
    });
  const guardado = (): unknown => h.guardado()!.sheets[0]!.charts![0];
  abrir();
  expect(conRotulo(h.host, 'Barras de error horizontales')).toBeUndefined();
  elegir('Tipo', 'scatter');
  elegir('Línea de tendencia', 'linear');
  poner(campo('Prolongar adelante'), '2,5');
  elegir('Barras de error horizontales', 'custom');
  expect(boton('Aplicar').disabled).toBe(true); // sin ningún rango no hay nada que pintar
  poner(campo('Error positivo'), 'Z');
  expect(boton('Aplicar').disabled).toBe(true);
  poner(campo('Error positivo'), 'D2:D4');
  expect(boton('Aplicar').disabled).toBe(false);
  pulsar(boton('Aplicar'));
  expect(guardado()).toEqual({
    id: 'g',
    type: 'scatter',
    range: 'A1:B4',
    x: 0,
    y: 0,
    trend: 'linear',
    trendForward: 2.5,
    errorsX: 'custom',
    errorXPlus: 'D2:D4',
  });
  // En barras no hay horizontales, y las de pie no heredan su rango.
  abrir();
  elegir('Tipo', 'bar');
  pulsar(boton('Aplicar'));
  expect(guardado()).toEqual({
    id: 'g',
    type: 'bar',
    range: 'A1:B4',
    x: 0,
    y: 0,
    trend: 'linear',
    trendForward: 2.5,
  });
  h.cerrar();
});

test('la tendencia y las barras de error se ponen en todas las series o en una', () => {
  const h = montarHoja(
    { A1: 'X', B1: 'Y', C1: 'Z', A2: 'a', B2: '2', C2: '4', A3: 'b', B3: '4', C3: '9' },
    { charts: [{ id: 'g', type: 'line', range: 'A1:C3', x: 0, y: 0, trend: 'linear' }] },
  );
  const boton = (nombre: string): HTMLButtonElement =>
    [...h.host.querySelectorAll<HTMLButtonElement>('section button')].find(
      (b) => b.textContent === nombre || b.getAttribute('aria-label') === nombre,
    )!;
  const abrir = (): void => pulsar(boton('Editar gráfico'));
  const lista = (rotulo: string): HTMLSelectElement =>
    conRotulo(h.host, rotulo).querySelector('select')!;
  const elegir = (rotulo: string, opcion: string): void =>
    void act(() => {
      const l = lista(rotulo);
      l.value = [...l.options].find((o) => o.textContent === opcion)!.value;
      l.dispatchEvent(new Event('change', { bubbles: true }));
    });
  const guardado = (): unknown => h.guardado()!.sheets[0]!.charts![0];
  const base = { id: 'g', type: 'line', range: 'A1:C3', x: 0, y: 0 };

  abrir();
  expect([...lista('Tendencia y errores de').options].map((o) => o.textContent)).toEqual([
    'Todas las series',
    'Y',
    'Z',
  ]);
  elegir('Tendencia y errores de', 'Z');
  expect(lista('Línea de tendencia').value).toBe('linear'); // parte de las del gráfico
  elegir('Línea de tendencia', 'Exponencial');
  elegir('Barras de error', 'Error típico');
  pulsar(boton('Aplicar'));
  expect(guardado()).toEqual({
    ...base,
    trend: 'linear',
    seriesAnalysis: [null, { trend: 'exp', errors: 'stderr' }],
  });

  // Se abre por la que lleva las suyas; lo que se cambia en todas, también en ella.
  abrir();
  expect(lista('Línea de tendencia').value).toBe('exp');
  elegir('Tendencia y errores de', 'Todas las series');
  elegir('Barras de error', 'Porcentaje');
  pulsar(boton('Aplicar'));
  expect(guardado()).toEqual({
    ...base,
    trend: 'linear',
    errors: 'percent',
    seriesAnalysis: [null, { trend: 'exp', errors: 'percent' }],
  });

  // Igual que las demás, deja de llevar las suyas.
  abrir();
  elegir('Línea de tendencia', 'Lineal');
  pulsar(boton('Aplicar'));
  expect(guardado()).toEqual({ ...base, trend: 'linear', errors: 'percent' });
  h.cerrar();
});

test('los límites del eje secundario solo se dan cuando hay series a los dos lados', () => {
  const h = montarHoja(
    { A1: 'X', B1: 'Y', C1: 'Z', A2: 'a', B2: '2', C2: '400', A3: 'b', B3: '4', C3: '900' },
    { charts: [{ id: 'g', type: 'line', range: 'A1:C3', x: 0, y: 0 }] },
  );
  pulsar(h.host.querySelector('section button[aria-label="Editar gráfico"]')!);
  expect(conRotulo(h.host, 'Mínimo del eje 2º')).toBeUndefined();
  pulsar(h.host.querySelector('section input[aria-label="Z: eje secundario"]')!);
  const campo = conRotulo(h.host, 'Máximo del eje 2º').querySelector('input')!;
  act(() => {
    campo.value = '1000';
    campo.dispatchEvent(new Event('input', { bubbles: true }));
  });
  pulsar(conRotulo(h.host, 'logarítmica en el eje 2º').querySelector('input')!);
  pulsar([...h.host.querySelectorAll('section button')].find((b) => b.textContent === 'Aplicar')!);
  expect(h.guardado()!.sheets[0]!.charts![0]).toMatchObject({
    secondaryAxis: [1],
    secMax: 1000,
    secLog: true,
  });
  h.cerrar();
});
