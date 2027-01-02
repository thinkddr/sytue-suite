/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La tabla dinámica en el lienzo: el cuadro con su orden y sus filtros, sus «mostrar como» sobre
 * un campo base, sus campos y elementos calculados, sus grupos a mano y su diseño, y los registros
 * de una casilla. Las cuentas son de los vectores (`sheets-pivot.test.ts`); aquí, que lo elegido
 * llega a la hoja.
 */
import { expect, test } from 'bun:test';
import { montarHoja } from './lienzo-hoja';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { docsT } from '../src/i18n';
import { EditorI18nCtx } from '../src/editor/context';
import { PivotModal, type PivotDraft } from '../src/editor/panels/PivotModal';
import { dispatchSheetCommand } from '../src/editor/sheets/mando';
import { cargarRegion } from '../src/editor/sheets/numfmt-mask';

// prettier-ignore
const CELDAS = {
  A1: 'Zona', B1: 'Mes', C1: 'Total',
  A2: 'Norte', B2: '46023', C2: '10',
  A3: 'Sur', B3: '46054', C3: '30',
  A4: 'Norte', B4: '46082', C4: '5',
  A5: 'Este', B5: '46054', C5: '20',
};
const DEF: PivotDraft = {
  name: 'T1',
  source: 'A1:C5',
  anchor: 'E1',
  rows: [{ field: 0 }],
  cols: [],
  values: [{ field: 2, fn: 'sum' }],
};
const mandar = (def: unknown): void => {
  void act(() => dispatchSheetCommand('pivot', JSON.stringify(def)));
};

/** El cuadro, con lo que se elige por el rótulo de su control. */
function abrir(def: PivotDraft): {
  elegir: (rotulo: string, valor: string) => void;
  escribir: (rotulo: string, valor: string) => void;
  marcar: (rotulo: string) => void;
  pulsar: (nombre: string) => void;
} {
  const host = document.createElement('div');
  document.body.appendChild(host);
  void act(() => {
    render(
      <EditorI18nCtx.Provider value={docsT('es')}>
        <PivotModal open initial={def} onClose={() => render(null, host)} />
      </EditorI18nCtx.Provider>,
      host,
    );
  });
  const control = (rotulo: string): HTMLInputElement | HTMLSelectElement =>
    [...document.querySelectorAll('label')]
      .find((l) => l.querySelector('span')?.textContent === rotulo)!
      .querySelector<HTMLInputElement | HTMLSelectElement>('select, input')!;
  const poner = (rotulo: string, valor: string, evento: string): void => {
    void act(() => {
      const c = control(rotulo);
      c.value = valor;
      c.dispatchEvent(new Event(evento, { bubbles: true }));
    });
  };
  return {
    elegir: (r, v) => poner(r, v, 'change'),
    escribir: (r, v) => poner(r, v, 'input'),
    marcar: (r) =>
      void act(() =>
        [...document.querySelectorAll('label')]
          .find((l) => l.textContent?.trim() === r)!
          .querySelector('input')!
          .click(),
      ),
    pulsar: (nombre) =>
      void act(() =>
        [...document.querySelectorAll('button')]
          .find((b) => (b.getAttribute('aria-label') ?? b.textContent) === nombre)!
          .click(),
      ),
  };
}

test('ordenar y filtrar por un valor desde el cuadro', () => {
  const h = montarHoja(CELDAS);
  mandar(DEF);
  const c = abrir(DEF);
  c.pulsar('Opciones de Zona');
  c.elegir('Ordenar por', '0');
  c.elegir('Orden', 'desc');
  c.elegir('Filtro por valor', 'top');
  c.escribir('Elementos', '2');
  c.pulsar('Aplicar');
  const s = h.guardado()!.sheets[0]!;
  expect(s.pivots![0]!.rows).toEqual([
    { field: 0, order: 'desc', by: 0, where: { by: 0, op: 'top', n: 2 } },
  ]);
  expect(['E2', 'E3', 'E4'].map((k) => s.cells[k])).toEqual([
    'Sur',
    'Este',
    '<b>Total general</b>',
  ]);
  expect(s.forma).toBe(4);
  h.cerrar();
});

test('«mostrar como» sobre un campo base y su elemento', () => {
  const h = montarHoja(CELDAS);
  const c = abrir(DEF);
  c.pulsar('Opciones de Suma de Total');
  c.elegir('Mostrar como', 'diff');
  c.elegir('Elemento base', '=Norte');
  c.pulsar('Aplicar');
  const s = h.guardado()!.sheets[0]!;
  expect(s.pivots![0]!.values[0]).toEqual({
    field: 2,
    fn: 'sum',
    show: 'diff',
    base: { field: 0, item: 'Norte' },
  });
  expect(['F2', 'F3', 'F4'].map((k) => s.cells[k])).toEqual(['5', undefined, '15']);
  h.cerrar();
});

test('un campo calculado: se escribe en el idioma de la persona y no se acepta lo que no se lee', async () => {
  await cargarRegion();
  const h = montarHoja(CELDAS);
  const c = abrir(DEF);
  const aplicar = (): HTMLButtonElement =>
    [...document.querySelectorAll('button')].find((b) => b.textContent === 'Aplicar')!;
  void act(() => {
    const s = document.querySelector<HTMLSelectElement>('[aria-label="Valores: Añadir campo"]')!;
    s.value = 'calc';
    s.dispatchEvent(new Event('change', { bubbles: true }));
  });
  c.elegir('Insertar campo', '2');
  c.escribir('Fórmula', '=Total*1,5+Nada');
  expect(aplicar().disabled).toBe(true);
  expect(document.querySelector('p[role="alert"]')?.textContent).toContain('nombres de campos');
  c.escribir('Fórmula', '=SI(Total>15;Total*1,5;0)');
  expect(aplicar().disabled).toBe(false);
  c.pulsar('Aplicar');
  const s = h.guardado()!.sheets[0]!;
  expect(s.pivots![0]!.values[1]).toEqual({
    field: 0,
    fn: 'sum',
    formula: '=IF(Total>15,Total*1.5,0)',
    name: 'Cálculo 1',
  });
  // Norte suma 15: el cálculo mira la suma, no cada registro.
  expect(['G1', 'G2', 'G3', 'G4', 'G5'].map((k) => s.cells[k])).toEqual([
    '<b>Cálculo 1</b>',
    '30',
    '0',
    '45',
    '<b>97.5</b>',
  ]);
  expect(s.forma).toBe(4);
  h.cerrar();
});

test('los grupos a mano se hacen con los rótulos elegidos y se deshacen con el suyo', () => {
  const h = montarHoja(CELDAS);
  mandar({ ...DEF, anchor: 'A7' });
  const dinamica = (): unknown => h.guardado()!.sheets[0]!.pivots![0]!.rows;
  const mando = (cmd: 'pivotgroup' | 'pivotungroup'): void =>
    void act(() => dispatchSheetCommand(cmd, ''));
  const elegir = (a: string, b = a): void => {
    h.pulsar(a);
    if (b !== a) h.pulsar(b, { shiftKey: true });
  };
  elegir('B8');
  mando('pivotgroup');
  expect(dinamica()).toEqual([{ field: 0 }]);
  elegir('A8', 'A9');
  mando('pivotgroup');
  const grupo = { name: 'Grupo 1', items: ['Este', 'Norte'] };
  expect(dinamica()).toEqual([{ field: 0, groups: [grupo] }, { field: 0 }]);
  expect(h.guardado()!.sheets[0]!.cells).toMatchObject({
    A8: 'Grupo 1',
    B8: 'Este',
    C10: '<b>35</b>',
  });
  elegir('A8');
  mando('pivotungroup');
  expect(dinamica()).toEqual([{ field: 0 }]);
  h.cerrar();
});

test('los grupos a mano y el filtro por rótulo, desde el cuadro', () => {
  const h = montarHoja(CELDAS);
  const c = abrir(DEF);
  c.pulsar('Opciones de Zona');
  c.elegir('Agrupar', 'items');
  c.elegir('Este', 'new');
  c.elegir('Sur', '0');
  c.elegir('Filtro por rótulo', 'notBegins');
  c.escribir('Valor', 'nor');
  c.pulsar('Aplicar');
  const s = h.guardado()!.sheets[0]!;
  expect(s.pivots![0]!.rows).toEqual([
    {
      field: 0,
      groups: [{ name: 'Grupo 1', items: ['Este', 'Sur'] }],
      text: { op: 'notBegins', v: 'nor' },
    },
  ]);
  expect(['E2', 'F2', 'E3'].map((k) => s.cells[k])).toEqual([
    'Grupo 1',
    '50',
    '<b>Total general</b>',
  ]);
  h.cerrar();
});

test('el doble clic en un valor abre sus registros en otra hoja, y en un rótulo edita', () => {
  const h = montarHoja(CELDAS, { formats: { B2: { id: 'date' }, B4: { id: 'date' } } });
  // Debajo de los datos: el lienzo de prueba solo pinta hasta la columna D.
  mandar({ ...DEF, anchor: 'A7' });
  const doble = (ref: string): void =>
    void act(() => {
      h.celda(ref).dispatchEvent(new MouseEvent('dblclick', { bubbles: true }));
    });
  doble('A9');
  expect(h.guardado()!.sheets).toHaveLength(1);
  expect(h.enCurso()?.dataset['ref']).toBe('A9');
  h.teclaEnCelda('Escape');
  expect(h.texto('A9')).toBe('Norte');
  doble('B9');
  const m = h.guardado()!;
  expect(m.active).toBe(1);
  expect(m.sheets[1]).toMatchObject({
    name: 'Detalle 1',
    // prettier-ignore
    cells: {
      A1: '<b>Zona</b>', B1: '<b>Mes</b>', C1: '<b>Total</b>',
      A2: 'Norte', B2: '46023', C2: '10',
      A3: 'Norte', B3: '46082', C3: '5',
    },
    formats: { B2: { id: 'date' }, B3: { id: 'date' } },
    tables: [{ range: 'A1:C3' }],
    autofilter: { row: 0, c1: 0, c2: 2 },
  });
  h.tecla('z', { ctrlKey: true });
  expect(h.guardado()!.sheets).toHaveLength(1);
  h.cerrar();
});

test('el diseño: esquema con el subtotal arriba, líneas en blanco, estilo y bandas; y quitarlo todo', () => {
  const h = montarHoja(CELDAS);
  const def: PivotDraft = { ...DEF, anchor: 'D1', rows: [{ field: 0 }, { field: 1 }] };
  const c = abrir(def);
  c.elegir('Diseño del informe', 'compact');
  c.elegir('Estilo de tabla', 'green');
  c.marcar('Línea en blanco tras cada grupo');
  c.marcar('Filas con bandas');
  c.pulsar('Aplicar');
  const s = h.guardado()!.sheets[0]!;
  expect(s.pivots![0]).toMatchObject({
    layout: 'compact',
    subtotalsTop: true,
    blank: true,
    style: 'green',
    bandRows: true,
    range: 'D1:E12',
  });
  expect(s.pivots![0]).not.toHaveProperty('subtotals');
  expect(['D1', 'D2', 'D3', 'D4', 'D5', 'D9'].map((k) => s.cells[k])).toEqual([
    '<b>Etiquetas de fila</b>',
    '<b>Este</b>',
    '46054',
    undefined,
    '<b>Norte</b>',
    '<b>Sur</b>',
  ]);
  expect(s.styles).toEqual(
    Object.fromEntries(['D3', 'D6', 'D7', 'D10'].map((k) => [k, { indent: 1 }])),
  );
  expect(s.forma).toBe(4);
  // El estilo se ve: la cabecera de su color y las bandas.
  h.pulsar('B1'); // la tabla recién escrita queda elegida, con su velo
  const fondo = (ref: string): string => h.celda(ref).style.backgroundColor;
  expect(fondo('D1')).toBe('#16A34A');
  expect([fondo('D3'), fondo('D5')]).toEqual(['#F0FDF4', '#F0FDF4']);
  expect(fondo('D2')).toBe('');
  // Al pasar a tabular se va la sangría, y al quitarla no queda nada.
  mandar({ ...s.pivots![0], layout: undefined, subtotalsTop: undefined });
  expect(h.guardado()!.sheets[0]!.styles).toBeUndefined();
  mandar({ ...s.pivots![0] });
  expect(Object.keys(h.guardado()!.sheets[0]!.styles!)).toHaveLength(4);
  void act(() => dispatchSheetCommand('pivotdel', 'T1'));
  const limpia = h.guardado()!.sheets[0]!;
  expect([limpia.pivots, limpia.styles, limpia.cells['D1']]).toEqual([
    undefined,
    undefined,
    undefined,
  ]);
  h.cerrar();
});

test('el filtro por fecha y los elementos calculados, desde el cuadro', () => {
  const h = montarHoja(CELDAS);
  const c = abrir({ ...DEF, rows: [{ field: 0 }, { field: 1 }] });
  c.pulsar('Opciones de Mes');
  c.elegir('Filtro por fecha', 'before');
  c.escribir('Fecha', '2026-03-01');
  c.elegir('Filtro por fecha', 'between');
  c.escribir('Hasta', '2026-02-01');
  c.pulsar('Opciones de Mes');
  c.pulsar('Opciones de Zona');
  c.pulsar('Elemento calculado…');
  const aplicar = (): HTMLButtonElement =>
    [...document.querySelectorAll('button')].find((b) => b.textContent === 'Aplicar')!;
  c.escribir('Fórmula', '=Sur-Oeste');
  expect(aplicar().disabled).toBe(true);
  expect(document.querySelector('p[role="alert"]')?.textContent).toContain('elementos');
  c.escribir('Fórmula', '=Sur-Este');
  c.elegir('Nombre', 'Neto');
  // Con uno puesto no se puede promediar.
  c.pulsar('Opciones de Suma de Total');
  c.elegir('Resumir por', 'avg');
  expect(aplicar().disabled).toBe(true);
  c.elegir('Resumir por', 'sum');
  c.pulsar('Aplicar');
  const s = h.guardado()!.sheets[0]!;
  // «entre» se queda con el día de antes y el que se escribe.
  expect(s.pivots![0]!.rows).toEqual([
    { field: 0, calc: [{ name: 'Neto', formula: '=Sur-Este' }] },
    { field: 1, when: { op: 'between', a: 46082, b: 46054 } },
  ]);
  h.cerrar();
});
