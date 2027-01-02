/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Self-test de las FORMAS y GRÁFICOS del EDITOR DE DOCUMENTOS
 * (src/editor/docblocks.ts): saneado de configuración, serializado/parseo de la
 * rejilla del gráfico y horneado del bloque <figure>/SVG (escape anti-XSS,
 * atributos data-*, reuso de la geometría de slides/shapes.ts y del pipeline de
 * datos de sheets/Chart.tsx). No re-cubre la geometría pura en sí (la validan
 * slides-shapes.test.ts y sheets-format.test.ts).
 * Ejecutar: cd apps/frontend/packages/office && bun test
 */
import { FORMAS_BASE, FORMAS_CATALOGO } from '@sytue/escena';
import { expect, test } from 'bun:test';
import {
  chartFigureHtml,
  chartSvg,
  DEFAULT_SHAPE_H,
  DEFAULT_SHAPE_W,
  leerGrafico,
  formaNueva,
  newChartGrid,
  nuevoGrafico,
  parseChartGrid,
  sanitizeFill,
  sanitizeShape,
  sanitizeShapeConfig,
  sanitizeSize,
  sanitizeStroke,
  serializeChartGrid,
  shapeFigureHtml,
  shapeSvg,
} from '../src/editor/docblocks';
import type { SlideShape } from '../src/editor/types';
import type { DocChart } from '../src/editor/docblocks';
import { CLASES_DE_GRAFICO, tipoDeClase } from '../src/editor/slides/grafico';

/* ---------- Formas: saneado ---------- */

test('sanitizeShape: válida pasa, desconocida/nula → rect', () => {
  expect(sanitizeShape('star')).toBe('star');
  expect(sanitizeShape('cylinder')).toBe('cylinder');
  expect(sanitizeShape('inventada')).toBe('rect');
  expect(sanitizeShape(null)).toBe('rect');
});

test('sanitizeFill: un hex o transparent; si no, el defecto (transparent)', () => {
  expect(sanitizeFill('#2563EB')).toBe('#2563EB');
  expect(sanitizeFill('transparent')).toBe('transparent');
  expect(sanitizeFill('#123456')).toBe('#123456'); // de una forma de otro programa
  expect(sanitizeFill('#12345')).toBe('transparent');
  expect(sanitizeFill(null)).toBe('transparent');
});

test('sanitizeStroke: un hex; si no, la tinta por defecto', () => {
  expect(sanitizeStroke('#DC2626')).toBe('#DC2626');
  expect(sanitizeStroke('transparent')).toBe('#0A0A0A'); // el borde no admite transparent
  expect(sanitizeStroke('rojo')).toBe('#0A0A0A');
});

test('sanitizeSize: entero acotado; NaN/fuera de rango → el defecto dado', () => {
  expect(sanitizeSize('240', DEFAULT_SHAPE_W)).toBe(240);
  expect(sanitizeSize(10, DEFAULT_SHAPE_W)).toBe(24); // clamp al mínimo
  expect(sanitizeSize(99999, DEFAULT_SHAPE_H)).toBe(1600); // clamp al máximo
  expect(sanitizeSize('abc', DEFAULT_SHAPE_H)).toBe(DEFAULT_SHAPE_H);
});

test('sanitizeShapeConfig: rellena defectos y castea el texto', () => {
  expect(sanitizeShapeConfig({})).toEqual({
    shape: 'rect',
    w: DEFAULT_SHAPE_W,
    h: DEFAULT_SHAPE_H,
    fill: 'transparent',
    stroke: '#0A0A0A',
    text: '',
  });
  const cfg = sanitizeShapeConfig({
    shape: 'star',
    w: '200',
    h: '120',
    fill: '#16A34A',
    text: 'Hola',
  });
  expect(cfg).toEqual({
    shape: 'star',
    w: 200,
    h: 120,
    fill: '#16A34A',
    stroke: '#0A0A0A',
    text: 'Hola',
  });
});

/* ---------- Formas: horneado figure/SVG ---------- */

test('shapeFigureHtml lleva data-* (fuente de verdad) + SVG + contenteditable=false', () => {
  const html = shapeFigureHtml({
    shape: 'ellipse',
    w: 300,
    h: 160,
    fill: '#2563EB',
    stroke: '#0A0A0A',
    text: 'Etiqueta',
  });
  expect(html).toContain('data-shape');
  expect(html).toContain('data-shape-type="ellipse"');
  expect(html).toContain('data-w="300"');
  expect(html).toContain('data-h="160"');
  expect(html).toContain('data-fill="#2563EB"');
  expect(html).toContain('contenteditable="false"');
  expect(html).toContain('<ellipse');
  expect(html).toContain('Etiqueta');
});

test('shapeSvg reutiliza la geometría de slides: polígono, cilindro, elipse, línea/flecha, rect', () => {
  const base = { w: 200, h: 120, fill: 'transparent', stroke: '#0A0A0A', text: '' };
  expect(shapeSvg({ ...base, shape: 'star' })).toContain('<polygon');
  expect(shapeSvg({ ...base, shape: 'triangle' })).toContain('<polygon');
  expect(shapeSvg({ ...base, shape: 'cylinder' })).toContain('<path');
  expect(shapeSvg({ ...base, shape: 'ellipse' })).toContain('<ellipse');
  const arrow = shapeSvg({ ...base, shape: 'arrow' });
  expect(arrow).toContain('<line');
  expect(arrow).toContain('<path'); // punta de flecha
  expect(shapeSvg({ ...base, shape: 'rect' })).toContain('<rect');
});

test('shapeSvg: línea/flecha NO llevan capa de texto aunque se pida', () => {
  const cfg = { w: 200, h: 120, fill: 'transparent', stroke: '#0A0A0A', text: 'no visible' };
  expect(shapeSvg({ ...cfg, shape: 'line' })).not.toContain('foreignObject');
  expect(shapeSvg({ ...cfg, shape: 'rect' })).toContain('foreignObject'); // rect sí
});

test('shapeFigureHtml escapa el texto del usuario (anti-XSS)', () => {
  const html = shapeFigureHtml({
    shape: 'rect',
    w: 200,
    h: 120,
    fill: 'transparent',
    stroke: '#0A0A0A',
    text: '<script>alert(1)</script> a"b&c',
  });
  expect(html).not.toContain('<script>');
  expect(html).toContain('&lt;script&gt;');
  expect(html).toContain('&amp;');
});

/* ---------- Gráficos: tipo + rejilla ---------- */

test('serializar → parsear conserva la rejilla (round-trip)', () => {
  const grid = [
    ['', 'A', 'B'],
    ['Ene', '10', '3'],
    ['Feb', '15', '7'],
  ];
  expect(parseChartGrid(serializeChartGrid(grid))).toEqual(grid);
});

test('parseChartGrid es tolerante: JSON inválido/no-array → rejilla de arranque', () => {
  expect(parseChartGrid('no es json')).toEqual(newChartGrid());
  expect(parseChartGrid('{"a":1}')).toEqual(newChartGrid());
  expect(parseChartGrid('[]')).toEqual(newChartGrid());
  expect(parseChartGrid(null)).toEqual(newChartGrid());
});

test('parseChartGrid rectangulariza (rellena filas cortas al ancho máximo)', () => {
  const grid = parseChartGrid(
    JSON.stringify([
      ['', 'A', 'B'],
      ['x', '1'],
    ]),
  );
  expect(grid).toEqual([
    ['', 'A', 'B'],
    ['x', '1', ''],
  ]);
});

test('parseChartGrid castea celdas no-string y acota el tamaño', () => {
  const grid = parseChartGrid(
    JSON.stringify([
      [1, 2],
      [null, 'x'],
    ]),
  );
  expect(grid).toEqual([
    ['1', '2'],
    ['', 'x'],
  ]);
});

/* ---------- Gráficos: horneado figure/SVG ---------- */

/** Los atributos de la figura de un gráfico, como los da el navegador. */
const atributosDe = (html: string): ((nombre: string) => string | null) => {
  const figura = /^<figure[^>]*>/.exec(html)![0];
  return (nombre) => {
    const m = new RegExp(` ${nombre}(?:="([^"]*)")?(?=[ >])`).exec(figura);
    return m
      ? (m[1] ?? '')
          .replace(/&quot;/g, '"')
          .replace(/&#39;/g, "'")
          .replace(/&lt;/g, '<')
          .replace(/&gt;/g, '>')
          .replace(/&amp;/g, '&')
      : null;
  };
};

test('chartFigureHtml lleva data-* (fuente de verdad) + SVG + contenteditable=false', () => {
  const html = chartFigureHtml(nuevoGrafico('bar'));
  expect(html).toContain('<figure data-chart data-chart-type="bar" data-chart-grid="');
  expect(html).toContain('contenteditable="false"');
  expect(html).toContain('<svg');
  // Sin aspecto propio no lleva más atributos que los de siempre.
  expect(html).not.toMatch(/data-chart-(variant|title|legend|labels|colors)/);
  expect(leerGrafico(atributosDe(html))).toEqual(nuevoGrafico('bar'));
});

test('un gráfico va y vuelve con su aspecto', () => {
  for (const clase of CLASES_DE_GRAFICO) {
    const chart: DocChart = {
      ...nuevoGrafico(clase),
      title: 'Ventas <"2026">',
      legend: 'right',
      labels: true,
      colors: ['', '#0D9488'],
    };
    const html = chartFigureHtml(chart);
    expect(leerGrafico(atributosDe(html))).toEqual(chart);
    // Lo pinta la escena de Diapos: el título y la leyenda, incluidos.
    expect(html).toContain('>Ventas &lt;&quot;2026&quot;&gt;</text>');
    expect(html).toContain('#0D9488');
  }
});

test('de una figura ajena solo se lee lo que se entiende', () => {
  const attr = (a: Record<string, string>) => leerGrafico((n) => a[n] ?? null);
  expect(
    attr({
      'data-chart-type': 'radar',
      'data-chart-grid': '[["","A"],["x","1"]]',
      'data-chart-variant': 'doughnut', // es de los circulares
      'data-chart-title': '   ',
      'data-chart-legend': 'top',
      'data-chart-colors': 'red,"><script>',
    }),
  ).toEqual({
    type: 'bar',
    grid: [
      ['', 'A'],
      ['x', '1'],
    ],
  });
});

test('chartSvg: barras/líneas dibujan marcas; circular, sectores', () => {
  expect(chartSvg(nuevoGrafico('bar'))).toContain('<rect');
  expect(chartSvg(nuevoGrafico('line'))).toContain('<path');
  const pie = chartSvg(nuevoGrafico('pie'));
  expect(pie.startsWith('<svg')).toBe(true);
  expect(pie).toContain('<path'); // sectores
  expect(chartSvg({ ...nuevoGrafico('bar'), title: 'Ventas' })).toContain(
    'aria-label="Column chart: Ventas"',
  );
});

test('la 1.ª fila es la cabecera aunque sean años', () => {
  // «1.ª fila: cabecera (nombra las series)», dice el editor de datos.
  const grid = [
    ['', '2025', '2026'],
    ['UE', '12', '18'],
  ];
  expect(chartSvg({ type: 'bar', grid, legend: 'bottom' })).toMatch(/>2025<.*>2026</);
});

test('chartSvg sin datos muestra aviso sobrio (rejilla vacía o circular sin positivos)', () => {
  expect(chartSvg({ type: 'bar', grid: [] })).toContain('No numeric data');
  const grid = [
    ['', 'A'],
    ['Ene', '0'],
  ];
  expect(chartSvg({ type: 'pie', grid })).toContain('No numeric data');
});

test('chartFigureHtml escapa los datos del usuario (anti-XSS)', () => {
  const grid = [
    ['', '<img src=x onerror=alert(1)>'],
    ['a"b&c', '5'],
  ];
  const html = chartFigureHtml({ type: 'bar', grid });
  expect(html).not.toContain('<img src=x');
  expect(html).toContain('&lt;img');
  expect(html).toContain('&amp;');
});

/** Son los casos de ese fichero de vectores. Para regenerarlo: SYTUE_ACTUALIZAR=1 bun test, y
 *  `bun run format`. */
async function comoElFichero(nombre: string, casos: unknown): Promise<void> {
  const fichero = `${import.meta.dir}/vectores/${nombre}.json`;
  if (process.env.SYTUE_ACTUALIZAR) await Bun.write(fichero, `${JSON.stringify(casos, null, 2)}\n`);
  expect(casos).toEqual(await Bun.file(fichero).json());
}

/* ---------- Los gráficos, iguales en la web y en la nativa ---------- */

// La figura entera, byte a byte: la compara `laminas_test.go`.
test('la figura de cada gráfico es la de los vectores', async () => {
  const datos = [
    ['', 'Norte', 'Sur "B"'],
    ['Enero', '10', '-3,5'],
    ['Febrero <2>', '15', '7'],
    ['Marzo', '', '4'],
  ];
  const casos: DocChart[] = [
    ...CLASES_DE_GRAFICO.map((k) => ({ ...tipoDeClase(k), grid: datos })),
    ...CLASES_DE_GRAFICO.map((k, i) => ({
      ...tipoDeClase(k),
      grid: datos,
      title: 'Ventas de «2026»',
      legend: i % 2 === 0 ? ('bottom' as const) : ('right' as const),
      labels: true,
      colors: ['', '#0D9488'],
    })),
    {
      type: 'pie',
      grid: [
        ['', 'A'],
        ['x', '0'],
      ],
    },
  ];
  await comoElFichero(
    'docus-graficos',
    casos.map((chart) => ({
      aria: /aria-label="([^":]*)/.exec(chartSvg(chart))![1],
      sinDatos: 'No numeric data: edit the chart data',
      html: chartFigureHtml(chart),
    })),
  );
});

/* ---------- Las formas, igual en la web y en la nativa ---------- */

test('el texto de una forma se lee sobre su relleno', () => {
  const tinta = (fill: string): string | undefined =>
    /;color:(#\w+)/.exec(shapeSvg({ ...formaNueva('rect'), fill, text: 'Fase 1' }))?.[1];
  expect(['transparent', '#FFFFFF', '#2563EB', '#475569', '#0A0A0A', '#123456'].map(tinta)).toEqual(
    ['#0A0A0A', '#0A0A0A', '#0A0A0A', '#FFFFFF', '#FFFFFF', '#FFFFFF'],
  );
});

const RETOCADAS: SlideShape[] = ['triangle:20000', 'rightArrow:30000,72000', 'roundRect:0'];
/** Con un degradado: una de vértices, el cilindro, una del catálogo y la que no se rellena. */
const DEGRADADAS: { forma: SlideShape; relleno?: string }[] = (
  ['star', 'cylinder', 'heart', 'line'] as const
).map((forma, i) => ({
  forma,
  relleno: i === 1 ? 'radial:#FFFFFF@0,#1E3A8A@60,#0A0A0A@100' : 'linear:45:#0A0A0A@0,#1E3A8A@100',
}));

// Lo mismo mira `rico/figuras_test.go`.
test('cada forma de la galería nace con su proporción y su dibujo', async () => {
  await comoElFichero(
    'docus-formas',
    [
      ...[...FORMAS_BASE, ...FORMAS_CATALOGO].map((f) => ({ forma: f.id as SlideShape })),
      ...RETOCADAS.map((forma) => ({ forma })),
      ...DEGRADADAS,
    ].map((caso: { forma: SlideShape; relleno?: string }) => ({
      ...caso,
      html: shapeFigureHtml({
        ...formaNueva(caso.forma),
        ...(caso.relleno ? { fill: caso.relleno } : {}),
        text: 'Fase 1',
      }).replace(/ aria-label="[^"]*"/, ''),
    })),
  );
});
