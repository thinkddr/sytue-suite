/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Formas y gráficos del EDITOR DE DOCUMENTOS (kind document). Igual que el
 * SmartArt del documento (smartart.ts), el HTML del folio ES el modelo (§6.5):
 * cada bloque vive como un `<figure contenteditable=false>` con su configuración
 * en atributos `data-*` (fuente de verdad) y el SVG HORNEADO dentro (persiste y
 * viaja al export, como notas/leyendas/columnas/diagramas).
 *
 *   · Forma:   <figure data-shape data-shape-type data-w data-h data-fill
 *              data-stroke data-text> con la forma SVG + texto opcional.
 *   · Gráfico: <figure data-chart data-chart-type data-chart-grid> con la mini tabla de
 *              datos serializada + el gráfico SVG. Su aspecto va en data-chart-variant,
 *              -title, -legend, -labels y -colors, que solo están si no son los de siempre.
 *
 * La geometría NO se reimplementa: las formas reutilizan slides/shapes.ts
 * (polígonos, cilindro y catálogo) y el mismo trazado de núcleo (rect/elipse/línea/flecha)
 * que el render de diapositivas; los gráficos, su escena (slides/grafico.ts).
 * Módulo puro (sin Preact ni DOM): el self-test lo cubre con bun
 * (test/docs-blocks.test.ts).
 */
import { cajaDeForma, defsDegradado, pinturaDe, sanearDegradado, soloLineas } from '@sytue/escena';
import type { ChartMark } from './sheets/escena';
import { claveDeForma, formaDe } from './formas';
import { tintaDeForma } from './slides/textoForma';
import {
  cylinderBodyPath,
  cylinderDims,
  cylinderSeamPath,
  polygonAttr,
  polygonPoints,
  trazadoDeForma,
} from './slides/shapes';
import {
  CHART_MUTED,
  claseDeGrafico,
  escenaDeGrafico,
  ROTULO_DE_CLASE,
  tipoDeClase,
  tituloDeGrafico,
} from './slides/grafico';
import type { ClaseGrafico } from './slides/grafico';
import { CONTENT_PALETTE } from './ribbon/primitives';
import type { SlideChart, SlideChartType, SlideChartVariant, SlideShape } from './types';
import { editorT } from '../i18n';

/* ---------- escape para inyección segura en HTML/SVG (anti-XSS) ---------- */

const HTML_ESCAPES: Record<string, string> = {
  '&': '&amp;',
  '<': '&lt;',
  '>': '&gt;',
  '"': '&quot;',
  "'": '&#39;',
};
/** Escapa texto/valor de usuario para contenido HTML/SVG o atributo con comillas. */
const esc = (s: string): string => s.replace(/[&<>"']/g, (ch) => HTML_ESCAPES[ch] ?? ch);

const clamp = (n: number, lo: number, hi: number): number => Math.min(hi, Math.max(lo, n));
/** Redondeo a centésima de px: paths compactos (mismo criterio que slides/sheets). */
const cpx = (n: number): number => Math.round(n * 100) / 100;

/* ---------- Formas ---------- */

/** Relleno/borde por defecto: contorno de tinta sin relleno (sobrio y con el
 *  texto siempre legible; el usuario elige un relleno cuando lo necesite). */
const DEFAULT_FILL = 'transparent';
const DEFAULT_STROKE = CONTENT_PALETTE[0]; // #0A0A0A tinta
/** Tinta del texto dentro de la forma, si se lee sobre su relleno (`tintaDeForma`). */
const SHAPE_TEXT = CONTENT_PALETTE[0];

/** Tamaño por defecto y límites (px de maqueta) de una forma redimensionable. */
export const DEFAULT_SHAPE_W = 320;
export const DEFAULT_SHAPE_H = 180;
const SHAPE_MIN = 24;
const SHAPE_MAX = 1600;

export interface DocShapeConfig {
  shape: SlideShape;
  w: number;
  h: number;
  /** Relleno #RRGGBB o 'transparent'. */
  fill: string;
  /** Borde/trazo #RRGGBB. */
  stroke: string;
  /** Texto centrado opcional dentro de la forma. */
  text: string;
}

/** Normaliza una forma cualquiera a una válida ('rect' por defecto). */
export const sanitizeShape = (raw: string | null | undefined): SlideShape =>
  formaDe(raw)?.id ?? 'rect';

/** Los de la paleta y los que trae una forma de otro programa. */
const esColor = (raw: string | null | undefined): raw is string =>
  /^#[0-9a-f]{6}$/i.test(raw ?? '');

/** Relleno válido: un #RRGGBB, un degradado o 'transparent'; si no, el defecto. */
export const sanitizeFill = (raw: string | null | undefined): string =>
  raw === 'transparent' || esColor(raw) ? raw : (sanearDegradado(raw) ?? DEFAULT_FILL);

/** Borde válido: un #RRGGBB; si no, el defecto. */
export const sanitizeStroke = (raw: string | null | undefined): string =>
  esColor(raw) ? raw : DEFAULT_STROKE;

/** Tamaño válido en px (entero acotado); NaN/fuera de rango → el defecto dado. */
export const sanitizeSize = (raw: string | number | null | undefined, fallback: number): number => {
  const n = Math.round(Number(raw));
  return Number.isFinite(n) ? clamp(n, SHAPE_MIN, SHAPE_MAX) : fallback;
};

/** Lee la configuración de una forma desde valores crudos (atributos data-*). */
export const sanitizeShapeConfig = (raw: {
  shape?: string | null;
  w?: string | number | null;
  h?: string | number | null;
  fill?: string | null;
  stroke?: string | null;
  text?: string | null;
}): DocShapeConfig => ({
  shape: sanitizeShape(raw.shape),
  w: sanitizeSize(raw.w, DEFAULT_SHAPE_W),
  h: sanitizeSize(raw.h, DEFAULT_SHAPE_H),
  fill: sanitizeFill(raw.fill),
  stroke: sanitizeStroke(raw.stroke),
  text: typeof raw.text === 'string' ? raw.text : '',
});

/** Una forma recién puesta, con la proporción que le toca; la que solo son líneas, sin relleno. */
export const formaNueva = (shape: SlideShape): DocShapeConfig =>
  sanitizeShapeConfig({
    shape,
    ...cajaDeForma(shape, DEFAULT_SHAPE_W, DEFAULT_SHAPE_H),
    ...(soloLineas(shape) ? { fill: 'transparent' } : {}),
  });

/** Capa de texto centrado (foreignObject) sobre la forma; '' = sin capa. */
const shapeTextSvg = (text: string, w: number, h: number, fill: string): string => {
  if (text.trim() === '') return '';
  const fs = clamp(Math.min(h * 0.16, w * 0.1), 9, 28);
  const style =
    `box-sizing:border-box;width:100%;height:100%;display:flex;align-items:center;` +
    `justify-content:center;text-align:center;padding:6px 10px;` +
    `font-family:var(--font-sans,Inter,sans-serif);font-size:${cpx(fs)}px;font-weight:500;` +
    `line-height:1.2;color:${tintaDeForma(fill, SHAPE_TEXT)};overflow:hidden;word-break:break-word`;
  return (
    `<foreignObject x="0" y="0" width="${cpx(w)}" height="${cpx(h)}">` +
    `<div xmlns="http://www.w3.org/1999/xhtml" style="${style}">${esc(text)}</div>` +
    `</foreignObject>`
  );
};

/** Trazo SVG (cadena) de la forma inscrita en la caja w×h. Reutiliza la geometría
 *  poligonal/cilindro de slides/shapes.ts y el mismo trazado de núcleo que el
 *  render de diapositivas (rect/elipse/línea/flecha). Puro + test. */
const shapeGeometrySvg = (cfg: DocShapeConfig): string => {
  const defs = cfg.shape === 'line' || cfg.shape === 'arrow' ? '' : defsDegradado(cfg.fill);
  return defs + contornoSvg({ ...cfg, fill: pinturaDe(cfg.fill) });
};

const contornoSvg = (cfg: DocShapeConfig): string => {
  const { shape, w, h, fill, stroke } = cfg;
  const poly = polygonPoints(shape, w, h);
  if (poly.length > 0) {
    return (
      `<polygon points="${polygonAttr(poly)}" fill="${fill}" stroke="${stroke}" ` +
      `stroke-width="2" stroke-linejoin="round"/>`
    );
  }
  if (shape === 'cylinder') {
    const cyl = cylinderDims(w, h);
    return (
      `<path d="${cylinderBodyPath(cyl)}" fill="${fill}" stroke="${stroke}" stroke-width="2" ` +
      `stroke-linejoin="round"/>` +
      `<path d="${cylinderSeamPath(cyl)}" fill="none" stroke="${stroke}" stroke-width="2" ` +
      `stroke-linecap="round"/>`
    );
  }
  const catalogo = trazadoDeForma(shape, w, h);
  if (catalogo) {
    const trazo = `stroke="${stroke}" stroke-width="2" stroke-linejoin="round" stroke-linecap="round"`;
    return (
      (catalogo.cuerpo && `<path d="${catalogo.cuerpo}" fill="${fill}" ${trazo}/>`) +
      (catalogo.lineas && `<path d="${catalogo.lineas}" fill="none" ${trazo}/>`)
    );
  }
  if (shape === 'ellipse') {
    return (
      `<ellipse cx="${cpx(w / 2)}" cy="${cpx(h / 2)}" rx="${cpx(Math.max(1, w / 2 - 1))}" ` +
      `ry="${cpx(Math.max(1, h / 2 - 1))}" fill="${fill}" stroke="${stroke}" stroke-width="2"/>`
    );
  }
  if (shape === 'line' || shape === 'arrow') {
    const y = cpx(h / 2);
    const line = `<line x1="2" y1="${y}" x2="${cpx(w - 2)}" y2="${y}" stroke="${stroke}" stroke-width="3" stroke-linecap="round"/>`;
    const head =
      shape === 'arrow'
        ? `<path d="M${cpx(w - 14)} ${cpx(h / 2 - 7)} L${cpx(w - 2)} ${y} L${cpx(w - 14)} ${cpx(h / 2 + 7)}" ` +
          `fill="none" stroke="${stroke}" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"/>`
        : '';
    return line + head;
  }
  return (
    `<rect x="1" y="1" width="${cpx(Math.max(1, w - 2))}" height="${cpx(Math.max(1, h - 2))}" ` +
    `rx="${cpx(clamp(Math.min(w, h) * 0.04, 0, 8))}" fill="${fill}" stroke="${stroke}" stroke-width="2"/>`
  );
};

/** SVG (cadena) completo de la forma (geometría + texto). Puro y exportado para
 *  el self-test. `line`/`arrow` no llevan capa de texto (no tiene sentido centrarla). */
export const shapeSvg = (cfg: DocShapeConfig): string => {
  const w = cpx(cfg.w);
  const h = cpx(cfg.h);
  const t = editorT();
  const label = t(claveDeForma(cfg.shape));
  const text =
    cfg.shape === 'line' || cfg.shape === 'arrow'
      ? ''
      : shapeTextSvg(cfg.text, cfg.w, cfg.h, cfg.fill);
  return (
    `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${w} ${h}" width="100%" ` +
    `preserveAspectRatio="none" style="display:block;width:100%;height:auto" role="img" ` +
    `aria-label="${esc(t('shape.aria', { kind: label.toLowerCase() }))}${cfg.text.trim() ? ` — ${esc(cfg.text.trim())}` : ''}">` +
    `${shapeGeometrySvg(cfg)}${text}</svg>`
  );
};

/**
 * HTML del bloque de forma para INSERTAR en el folio: figura contenteditable=false
 * con la configuración en `data-*` (fuente de verdad) y el SVG horneado. Escapa el
 * texto del usuario (anti-XSS). `tmpId` marca la figura recién insertada para
 * re-localizarla (se retira tras engancharla). Puro y exportado para el self-test.
 */
export const shapeFigureHtml = (cfg: DocShapeConfig, tmpId?: string): string => {
  const tmp = tmpId ? ` data-blk-tmp="${esc(tmpId)}"` : '';
  const style = `display:block;margin:1em auto;width:${cfg.w}px;max-width:100%`;
  return (
    `<figure data-shape data-shape-type="${esc(cfg.shape)}" data-w="${cfg.w}" data-h="${cfg.h}" ` +
    `data-fill="${esc(cfg.fill)}" data-stroke="${esc(cfg.stroke)}" data-text="${esc(cfg.text)}"${tmp} ` +
    `contenteditable="false" style="${style}">${shapeSvg(cfg)}</figure>`
  );
};

/* ---------- Gráficos ---------- */

/** Un gráfico del folio es uno de diapositiva, y se pinta con su misma escena. */
export type DocChart = SlideChart;

/** Datos de arranque: 1.ª fila cabecera, 1.ª columna rótulos (como slides). */
export const DEFAULT_CHART_GRID: readonly (readonly string[])[] = [
  ['', 'Serie 1'],
  ['Ene', '10'],
  ['Feb', '15'],
  ['Mar', '7'],
  ['Abr', '12'],
];

const CHART_MAX_ROWS = 60;
const CHART_MAX_COLS = 12;

/** Rejilla nueva editable (copia mutable del arranque). */
export const newChartGrid = (): string[][] => DEFAULT_CHART_GRID.map((r) => [...r]);

/** Serializa la rejilla para `data-chart-grid` (JSON). Round-trip con parseChartGrid. */
export const serializeChartGrid = (grid: string[][]): string => JSON.stringify(grid);

/**
 * Parsea `data-chart-grid` de forma TOLERANTE: JSON inválido/no-array → rejilla
 * de arranque; cada fila se castea a string[], se RECTANGULARIZA (todas al ancho
 * máximo, rellenando con '') y se acota a CHART_MAX_ROWS×CHART_MAX_COLS (cota de
 * coste). Frontera de datos: un modelo viejo/corrupto no revienta el render.
 */
export const parseChartGrid = (raw: string | null | undefined): string[][] => {
  if (!raw) return newChartGrid();
  let data: unknown;
  try {
    data = JSON.parse(raw);
  } catch {
    return newChartGrid();
  }
  if (!Array.isArray(data) || data.length === 0) return newChartGrid();
  const rows = data
    .slice(0, CHART_MAX_ROWS)
    .map((r) => (Array.isArray(r) ? r.slice(0, CHART_MAX_COLS).map((c) => String(c ?? '')) : ['']));
  const cols = rows.reduce((m, r) => Math.max(m, r.length), 1);
  return rows.map((r) => Array.from({ length: cols }, (_, c) => r[c] ?? ''));
};

/** Ancho/alto del lienzo del gráfico (viewBox); la figura se pinta a width:100%. */
const CHART_W = 480;
const CHART_H = 300;

/** Uno recién puesto. */
export const nuevoGrafico = (clase: ClaseGrafico): DocChart => ({
  ...tipoDeClase(clase),
  grid: newChartGrid(),
});

/** Los atributos `data-*` de la figura (fuente de verdad) menos los que no lleva. */
export const atributosDeGrafico = (c: DocChart): Record<string, string | undefined> => ({
  'data-chart-type': c.type,
  'data-chart-grid': serializeChartGrid(c.grid),
  'data-chart-variant': claseDeGrafico(c) === c.type ? undefined : c.variant,
  'data-chart-title': tituloDeGrafico(c) || undefined,
  'data-chart-legend': c.legend,
  'data-chart-labels': c.labels ? '' : undefined,
  'data-chart-colors': c.colors?.some((x) => x !== '') ? c.colors.join(',') : undefined,
});

/** Lee el gráfico de una figura, tolerante con lo que no conoce. */
export const leerGrafico = (attr: (nombre: string) => string | null): DocChart => {
  const crudo = attr('data-chart-type');
  const type: SlideChartType = crudo === 'line' || crudo === 'pie' ? crudo : 'bar';
  const variant = attr('data-chart-variant') as SlideChartVariant | null;
  const legend = attr('data-chart-legend');
  const title = tituloDeGrafico({ title: attr('data-chart-title') ?? '' });
  const colors = (attr('data-chart-colors') ?? '')
    .split(',')
    .slice(0, CHART_MAX_ROWS)
    .map((c) => (esColor(c) ? c : ''));
  return {
    type,
    grid: parseChartGrid(attr('data-chart-grid')),
    ...(variant && claseDeGrafico({ type, variant }) === variant && { variant }),
    ...(title && { title }),
    ...((legend === 'bottom' || legend === 'right') && { legend }),
    ...(attr('data-chart-labels') !== null && { labels: true as const }),
    ...(colors.some((c) => c !== '') && { colors }),
  };
};

/** Una marca de la escena como cadena, igual que la pinta `MarcasSvg`. */
const marcaSvg = (m: ChartMark): string => {
  const titulo = 'title' in m && m.title ? `<title>${esc(m.title)}</title>` : '';
  const opacidad = 'op' in m && m.op !== undefined ? ` fill-opacity="${cpx(m.op)}"` : '';
  const trazo =
    'stroke' in m && m.stroke && m.k !== 'line'
      ? ` stroke="${m.stroke}" stroke-width="${cpx(m.sw ?? 1)}"`
      : '';
  switch (m.k) {
    case 'rect':
      return (
        `<rect x="${cpx(m.x)}" y="${cpx(m.y)}" width="${cpx(m.w)}" height="${cpx(m.h)}" ` +
        `fill="${m.fill}" shape-rendering="crispEdges">${titulo}</rect>`
      );
    case 'path':
      return (
        `<path d="${m.d}" fill="${m.fill}"${opacidad}${trazo}${m.round ? ' stroke-linecap="round"' : ''} ` +
        `stroke-linejoin="round">${titulo}</path>`
      );
    case 'circle':
      return (
        `<circle cx="${cpx(m.cx)}" cy="${cpx(m.cy)}" r="${cpx(m.r)}" fill="${m.fill}"${opacidad}${trazo}>` +
        `${titulo}</circle>`
      );
    case 'line':
      return (
        `<line x1="${cpx(m.x1)}" y1="${cpx(m.y1)}" x2="${cpx(m.x2)}" y2="${cpx(m.y2)}" ` +
        `stroke="${m.stroke}" stroke-width="1" shape-rendering="crispEdges"/>`
      );
    default:
      return (
        `<text x="${cpx(m.x)}" y="${cpx(m.y)}" text-anchor="${m.anchor}" font-size="${cpx(m.size)}" ` +
        `fill="${m.fill}">${esc(m.text)}</text>`
      );
  }
};

/** SVG (cadena) del gráfico: la escena de `slides/grafico.ts`, o un aviso si no hay datos. */
export const chartSvg = (chart: DocChart): string => {
  const t = editorT();
  const { marcas, vacio } = escenaDeGrafico(chart, CHART_W, CHART_H);
  const titulo = tituloDeGrafico(chart);
  const aria = t('slides.chart.aria', { kind: t(ROTULO_DE_CLASE[claseDeGrafico(chart)]) });
  return (
    `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${CHART_W} ${CHART_H}" width="100%" ` +
    `style="display:block;width:100%;height:auto" role="img" ` +
    `aria-label="${esc(titulo === '' ? aria : `${aria}: ${titulo}`)}">` +
    (vacio
      ? `<text x="${CHART_W / 2}" y="${CHART_H / 2}" text-anchor="middle" ` +
        `dominant-baseline="middle" fill="${CHART_MUTED}" ` +
        `font-family="var(--font-sans,Inter,sans-serif)" font-size="14">` +
        `${esc(t('slides.chart.noData'))}</text>`
      : marcas.map(marcaSvg).join('')) +
    `</svg>`
  );
};

/**
 * HTML del bloque de gráfico para INSERTAR en el folio: figura contenteditable=false con su
 * configuración en `data-*` y el SVG horneado. Escapa los datos del usuario (anti-XSS). `tmpId`
 * marca la figura recién insertada para re-localizarla.
 */
export const chartFigureHtml = (chart: DocChart, tmpId?: string): string => {
  const tmp = tmpId ? ` data-blk-tmp="${esc(tmpId)}"` : '';
  const atributos = Object.entries(atributosDeGrafico(chart))
    .map(([k, v]) => (v === undefined ? '' : ` ${k}="${esc(v)}"`))
    .join('');
  return (
    `<figure data-chart${atributos}${tmp} contenteditable="false" ` +
    `style="display:block;margin:1em auto;width:480px;max-width:100%">${chartSvg(chart)}</figure>`
  );
};
