/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo puro de los informes: qué hace cada clic en el objeto, qué se le pregunta al servicio y
 * qué forma y qué colores toma lo que contesta.
 */
import { expect, test } from 'bun:test';
import type {
  BasesField,
  BasesQueryResult,
  BasesReportPage,
  BasesTable,
  BasesVisual,
} from '@sytue/api-clients/bases';
import { useT as traductor } from '../i18n/index.js';
import {
  COLOR_OTROS,
  COLORES,
  darForma,
  nombreDeMedida,
  nubeDe,
  rellenarFechas,
  unidadDe,
  type Reparto,
} from './forma.js';
import {
  COLUMNAS,
  FILAS,
  MAX_VISUALES,
  MIN_ALTO,
  MIN_ANCHO,
  anadirVisual,
  cambiar,
  cambiarTipo,
  conCampo,
  duplicarVisual,
  enOrdenDeLectura,
  estirar,
  mover,
  paginaNueva,
  ponerEn,
  sinCampo,
  tipoPara,
} from './modelo.js';
import { alternarValor, preguntaDe, seleccionesVigentes } from './preguntas.js';
import { porcionesDe, tramosDe } from './trazos.js';

const t = traductor('es');
const campo = (id: string, kind: BasesField['kind'], extra: Partial<BasesField> = {}): BasesField =>
  ({ id, table_id: 'V', name: id, kind, position: 0, ...extra }) as BasesField;
const zona = campo('zona', 'select', { choices: ['Norte', 'Sur', 'Este'] });
const importe = campo('importe', 'number');
const dia = campo('dia', 'date');
const cliente = campo('cliente', 'text');
const campos = [zona, importe, dia, cliente];
const ventas = { id: 'V', base_id: 'B', name: 'Ventas', position: 0, fields: campos } as BasesTable;
const objeto = (type: BasesVisual['type'], extra: Partial<BasesVisual> = {}): BasesVisual => ({
  id: 'o',
  type,
  x: 0,
  y: 0,
  w: 24,
  h: 14,
  options: {},
  ...extra,
});
const respuesta = (rows: unknown[][], extra: object = {}): BasesQueryResult =>
  ({ id: 'o', rows, ...extra }) as BasesQueryResult;

// --- Pulsar campos ---

test('cada campo va a su sitio: el número a los valores, la fecha al eje y por meses', () => {
  let v = conCampo(objeto('column'), dia);
  v = conCampo(v, importe);
  v = conCampo(v, zona);
  expect(v).toMatchObject({
    table: 'V',
    category: { field: 'dia', bucket: 'month' },
    values: [{ field: 'importe', agg: 'sum' }],
    series: { field: 'zona' },
  });
  expect(sinCampo(v, 'importe').values).toBeUndefined();
});

test('un campo de otra tabla empieza el objeto de cero', () => {
  const otro = campo('nombre', 'text', { table_id: 'C' });
  const v = ponerEn(conCampo(objeto('column'), importe), 'category', otro);
  expect(v.table).toBe('C');
  expect(v.values).toBeUndefined();
});

test('donde no cabe por su tipo no se pone', () => {
  const nube = objeto('scatter');
  expect(ponerEn(nube, 'values', cliente)).toBe(nube);
  expect(ponerEn(objeto('card'), 'category', zona).category).toBeUndefined();
});

test('el tipo que se crea al pulsar un campo sin nada elegido', () => {
  expect([importe, dia, zona, cliente].map(tipoPara)).toEqual(['card', 'line', 'column', 'table']);
});

test('cambiar de tipo conserva lo que el nuevo sabe enseñar', () => {
  const tabla = objeto('table', { table: 'V', columns: ['zona', 'importe'] });
  const barras = cambiarTipo(tabla, 'bar', campos);
  expect(barras.category).toEqual({ field: 'zona' });
  expect(barras.values).toEqual([{ field: 'importe', agg: 'sum' }]);
  expect(barras.columns).toBeUndefined();
  expect(cambiarTipo(barras, 'table', campos).columns).toEqual(['zona', 'importe']);
  expect(cambiarTipo(barras, 'text', campos).values).toBeUndefined();
});

test('cambiar un objeto no deja claves vacías, que se guardarían', () => {
  expect(Object.keys(cambiar(objeto('card', { title: 'x' }), { title: undefined }))).not.toContain(
    'title',
  );
});

// --- El lienzo ---

test('un objeto nuevo cae en el primer hueco y nunca encima de otro si hay sitio', () => {
  let p: BasesReportPage = paginaNueva('1');
  for (let i = 0; i < 4; i++) p = anadirVisual(p, 'column')!.pagina;
  const [a, b, c, d] = p.visuals;
  expect([a!.x, b!.x, a!.y, b!.y]).toEqual([0, 24, 0, 0]);
  expect(c!.y).toBeGreaterThanOrEqual(14);
  expect(d!.x === c!.x && d!.y === c!.y).toBe(false);
});

test('una página llena no admite más', () => {
  const p = {
    ...paginaNueva('1'),
    visuals: Array.from({ length: MAX_VISUALES }, () => objeto('card')),
  };
  expect(anadirVisual(p, 'card')).toBeNull();
  expect(duplicarVisual(p, 'o')).toBeNull();
});

test('ni mover ni estirar sacan un objeto del lienzo o lo dejan en nada', () => {
  const r = { x: 60, y: 30, w: 4, h: 6 };
  expect(mover(r, 99, 99)).toMatchObject({ x: COLUMNAS - 4, y: FILAS - 6 });
  expect(mover(r, -99, -99)).toMatchObject({ x: 0, y: 0 });
  const chico = estirar({ x: 10, y: 10, w: 20, h: 20 }, -99, -99, 'se');
  expect([chico.w, chico.h]).toEqual([MIN_ANCHO, MIN_ALTO]);
  const grande = estirar({ x: 10, y: 10, w: 20, h: 20 }, 99, 99, 'se');
  expect([grande.x + grande.w, grande.y + grande.h]).toEqual([COLUMNAS, FILAS]);
});

test('se lee de arriba abajo y de izquierda a derecha, se añadiera cuando se añadiera', () => {
  const vs = [
    objeto('card', { id: 'c', x: 0, y: 10 }),
    objeto('card', { id: 'b', x: 20, y: 0 }),
    objeto('card', { id: 'a', x: 0, y: 0 }),
  ];
  expect(enOrdenDeLectura(vs).map((v) => v.id)).toEqual(['a', 'b', 'c']);
});

// --- Las preguntas ---

test('lo pulsado filtra a los demás de su tabla y no a quien se ha pulsado', () => {
  const barras = objeto('column', { id: 'uno', table: 'V', category: { field: 'zona' } });
  const cifra = objeto('card', { id: 'dos', table: 'V', values: [{ agg: 'count' }] });
  const ajena = objeto('card', { id: 'tres', table: 'C', values: [{ agg: 'count' }] });
  const pagina = {
    ...paginaNueva('1'),
    visuals: [barras, cifra, ajena],
    filters: [{ table: 'V', field: 'importe', op: 'gt' as const, value: 0 }],
  };
  const sel = alternarValor({}, barras, 'Norte', false);
  const dePagina = { field: 'importe', op: 'gt', value: 0 };
  expect(preguntaDe(barras, pagina, sel, [ventas])!.filters).toEqual([dePagina] as never);
  expect(preguntaDe(cifra, pagina, sel, [ventas])!.filters).toEqual([
    dePagina,
    { field: 'zona', op: 'in', value: ['Norte'] },
  ] as never);
  expect(preguntaDe(ajena, pagina, sel, [ventas])!.filters).toBeUndefined();
  // Al cambiarle el campo, lo que se eligió ya no significa nada.
  const otra = { ...pagina, visuals: [{ ...barras, category: { field: 'cliente' } }, cifra] };
  expect(seleccionesVigentes(sel, otra)).toEqual({});
});

test('elegir: uno sustituye, sumando se acumulan y repetir quita', () => {
  const v = objeto('slicer', { table: 'V', category: { field: 'zona' } });
  let s = alternarValor({}, v, 'Norte', false);
  s = alternarValor(s, v, 'Sur', true);
  expect(s.o!.valores).toEqual(['Norte', 'Sur']);
  s = alternarValor(s, v, 'Este', false);
  expect(s.o!.valores).toEqual(['Este']);
  expect(alternarValor(s, v, 'Este', false)).toEqual({});
});

test('un objeto a medias no pregunta nada', () => {
  const p = paginaNueva('1');
  expect(preguntaDe(objeto('column'), p, {}, [ventas])).toBeNull();
  expect(preguntaDe(objeto('text', { table: 'V' }), p, {}, [ventas])).toBeNull();
  const media = objeto('scatter', { table: 'V', values: [{ field: 'importe', agg: 'sum' }] });
  expect(preguntaDe(media, p, {}, [ventas])).toBeNull();
});

test('de primeras, las opciones en su orden y lo demás de mayor a menor', () => {
  const p = paginaNueva('1');
  const por = (field: string): unknown =>
    preguntaDe(objeto('bar', { table: 'V', category: { field } }), p, {}, [ventas])!.sort;
  expect(por('zona')).toEqual({ by: 'category', dir: 'asc' });
  expect(por('cliente')).toEqual({ by: 'value', dir: 'desc' });
});

// --- La forma ---

test('un mes sin ventas también es un mes', () => {
  expect(rellenarFechas(['2026-11', '2027-02'], 'month')).toEqual([
    '2026-11',
    '2026-12',
    '2027-01',
    '2027-02',
  ]);
  expect(rellenarFechas(['2026-Q3', '2027-Q1'], 'quarter')).toEqual([
    '2026-Q3',
    '2026-Q4',
    '2027-Q1',
  ]);
  const v = objeto('line', {
    table: 'V',
    category: { field: 'dia', bucket: 'month' },
    values: [{ field: 'importe', agg: 'sum' }],
  });
  const filas = respuesta([
    ['2026-01', 5],
    ['2026-03', 7],
  ]);
  expect(darForma(v, filas, campos, t, 'es', new Map()).series[0]!.valores).toEqual([5, 0, 7]);
  // De una media no hay nada que decir donde no hay registros: ni cero ni una línea inventada.
  const media = { ...v, values: [{ field: 'importe', agg: 'avg' as const }] };
  expect(darForma(media, filas, campos, t, 'es', new Map()).series[0]!.valores).toEqual([
    5,
    null,
    7,
  ]);
});

test('el color sigue a la cosa: filtrar no repinta a las que quedan', () => {
  const v = objeto('column', {
    table: 'V',
    category: { field: 'dia', bucket: 'year' },
    series: { field: 'cliente' },
    values: [{ field: 'importe', agg: 'sum' }],
  });
  const reparto: Reparto = new Map();
  const color = (rows: unknown[][]): Record<string, number> =>
    Object.fromEntries(
      darForma(v, respuesta(rows), campos, t, 'es', reparto).series.map((s) => [s.nombre, s.color]),
    );
  const antes = color([
    ['2026', 'Ana', 1],
    ['2026', 'Blas', 2],
    ['2026', 'Cleo', 3],
  ]);
  const despues = color([
    ['2026', 'Blas', 2],
    ['2026', 'Cleo', 3],
  ]);
  expect(despues).toEqual({ Blas: antes.Blas!, Cleo: antes.Cleo! });
});

test('la novena serie no estrena color: se junta en «Otros» y no se pierde nada', () => {
  const v = objeto('column', {
    table: 'V',
    category: { field: 'dia', bucket: 'year' },
    series: { field: 'cliente' },
    values: [{ field: 'importe', agg: 'sum' }],
  });
  const rows = Array.from({ length: 12 }, (_, i) => ['2026', `c${i}`, i + 1]);
  const { series } = darForma(v, respuesta(rows), campos, t, 'es', new Map());
  expect(series).toHaveLength(COLORES);
  expect(series.at(-1)).toMatchObject({ nombre: t('report.others'), color: COLOR_OTROS });
  const colores = series.map((s) => s.color);
  expect(new Set(colores).size).toBe(COLORES);
  expect(series.reduce((a, s) => a + (s.valores[0] ?? 0), 0)).toBe(78);
});

test('una opción de elección lleva siempre el color de su puesto', () => {
  const v = objeto('donut', {
    table: 'V',
    category: { field: 'zona' },
    values: [{ field: 'importe', agg: 'sum' }],
  });
  const f = darForma(
    v,
    respuesta([
      ['Este', 4],
      ['Sur', 0],
    ]),
    campos,
    t,
    'es',
    new Map(),
  );
  // La de cero no se ve en un círculo.
  expect(f.series.map((s) => [s.nombre, s.color])).toEqual([['Este', 3]]);
});

test('en una nube, a lo sumo tres colores; lo que no tiene los dos números no se pinta', () => {
  const v = objeto('scatter', {
    table: 'V',
    category: { field: 'cliente' },
    series: { field: 'zona' },
    values: [
      { field: 'importe', agg: 'sum' },
      { field: 'importe', agg: 'avg' },
    ],
  });
  const f = nubeDe(
    v,
    respuesta([
      ['Ana', 'Norte', 1, 2],
      ['Blas', 'Sur', 3, null],
    ]),
    campos,
    t,
    'es',
    new Map(),
  );
  expect(f.puntos).toHaveLength(1);
  expect(f.leyenda).toEqual([{ nombre: 'Norte', color: 1 }]);
});

test('el nombre de una medida', () => {
  expect(nombreDeMedida({ agg: 'count' }, campos, t)).toBe(t('chart.count'));
  expect(nombreDeMedida({ field: 'importe', agg: 'sum' }, campos, t)).toBe('Suma de importe');
  expect(nombreDeMedida({ field: 'ya-no', agg: 'max' }, campos, t)).toContain(
    t('report.missingField'),
  );
});

test('contar importes no es dinero: el eje no puede llevar su moneda', () => {
  const precio = campo('precio', 'currency', { currency: 'CHF' });
  expect(unidadDe({ field: 'precio', agg: 'sum' }, [precio])).toBe('CHF');
  expect(unidadDe({ field: 'precio', agg: 'count' }, [precio])).toBe('');
  expect(unidadDe({ agg: 'count' }, [precio])).toBe('');
});

// --- La geometría ---

test('apiladas, lo negativo crece hacia el otro lado; en porcentaje, todo suma cien', () => {
  const series = [{ valores: [30] }, { valores: [-10] }, { valores: [60] }];
  const apilado = tramosDe(series, 1, 'stacked');
  expect(apilado.map((x) => [x.de, x.a])).toEqual([
    [0, 30],
    [0, -10],
    [30, 90],
  ]);
  // Solo la punta de cada lado va redondeada.
  expect(apilado.map((x) => x.punta)).toEqual([false, true, true]);
  const cien = tramosDe([{ valores: [1] }, { valores: [3] }], 1, 'percent');
  expect(cien.at(-1)!.a).toBeCloseTo(100);
  expect(tramosDe([{ valores: [0] }], 1, 'percent')).toEqual([]);
});

test('las porciones dan la vuelta entera', () => {
  const ps = porcionesDe([1, 1, 2]);
  expect(ps).toHaveLength(3);
  expect(ps[0]!.de).toBeCloseTo(0);
  expect(ps.at(-1)!.a).toBeCloseTo(Math.PI * 2);
});
