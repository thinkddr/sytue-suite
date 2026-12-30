/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La ESCENA del gráfico de una diapositiva: las marcas (rectángulos, trazos, círculos,
 * líneas y textos) ya colocadas en los px de su caja, para que la llene entera. La lee
 * `sheets/Chart.tsx` (la rejilla y la escala «bonita») y las pinta `SlideChartView`; la app
 * nativa la calcula en `apps/fyne/diapos/grafico.go`, y las dos cumplen los mismos vectores
 * (`test/vectores/diapos-funciones.json`).
 *
 * El ancho de los textos se ESTIMA (`ANCHO_LETRA`): medirlos de verdad daría una leyenda
 * distinta en el navegador y en la app.
 */
import { extractChartData, niceTicks } from '../sheets/escena';
import type { ChartData, ChartMark } from '../sheets/escena';
import { CONTENT_PALETTE, HIGHLIGHT_PALETTE } from '../ribbon/primitives';
import type { SlideChart, SlideChartType, SlideChartVariant } from '../types';
import type { DocsKey } from '../../i18n';

/** Serie: subconjunto AA de CONTENT_PALETTE, en orden fijo (el de los gráficos de Calcus). */
export const CHART_SERIES: readonly string[] = [
  CONTENT_PALETTE[8], // azul
  CONTENT_PALETTE[5], // rojo
  CONTENT_PALETTE[7], // verde
  CONTENT_PALETTE[9], // violeta
  CONTENT_PALETTE[6], // ámbar
  CONTENT_PALETTE[10], // rosa
  CONTENT_PALETTE[11], // verde azulado
];
export const CHART_MUTED = CONTENT_PALETTE[1];
/** El título y los valores van con la tinta del tema: sobre un fondo oscuro se leen igual. */
const TINTA = 'currentColor';
const PAPEL = CONTENT_PALETTE[3];
const EJE = CONTENT_PALETTE[2];
const RETICULA = HIGHLIGHT_PALETTE[6];
const NUM = new Intl.NumberFormat('es-ES', { maximumFractionDigits: 2 });
const HEX = /^#[0-9a-fA-F]{6}$/;

/** Los seis gráficos que se eligen: un tipo, o un tipo con su variante. */
export type ClaseGrafico = SlideChartType | SlideChartVariant;
const VARIANTE_DE: Record<SlideChartVariant, SlideChartType> = {
  barh: 'bar',
  area: 'line',
  doughnut: 'pie',
};

/** Su rótulo, el MISMO que el de los gráficos de la hoja. */
export const ROTULO_DE_CLASE: Record<ClaseGrafico, DocsKey> = {
  bar: 'chart.kind.bar',
  barh: 'chart.kind.hbar',
  line: 'chart.kind.line',
  area: 'chart.kind.area',
  pie: 'chart.kind.pie',
  doughnut: 'chart.kind.doughnut',
};
/** Las clases, en el orden en que se ofrecen. */
export const CLASES_DE_GRAFICO = Object.keys(ROTULO_DE_CLASE) as ClaseGrafico[];

/** Qué gráfico es: su variante si casa con su tipo; si no, el tipo. */
export function claseDeGrafico(c: Pick<SlideChart, 'type' | 'variant'>): ClaseGrafico {
  const v = c.variant;
  return v !== undefined && VARIANTE_DE[v] === c.type ? v : c.type;
}

/** El tipo y la variante de una clase, para escribirlos. */
export function tipoDeClase(k: ClaseGrafico): {
  type: SlideChartType;
  variant?: SlideChartVariant;
} {
  return k in VARIANTE_DE
    ? { type: VARIANTE_DE[k as SlideChartVariant], variant: k as SlideChartVariant }
    : { type: k as SlideChartType };
}

/** Texto crudo de una celda → número (es-ES: coma decimal) o texto. Puro. */
export function parseChartCell(raw: string): number | string {
  const t = raw.trim();
  if (t === '' || /[a-zA-Z]/.test(t)) return t; // vacío o con letras: texto tal cual
  // Con coma es formato es-ES (coma decimal, punto de millar); si no, punto decimal.
  const s = (t.includes(',') ? t.replace(/\./g, '').replace(',', '.') : t).replace(/%/g, '');
  const n = Number(s);
  return Number.isFinite(n) ? n : t;
}

/** Interpreta la rejilla del gráfico igual que un rango de sheets. Pura + test. */
export function slideChartData(chart: SlideChart): ChartData {
  const rows = chart.grid.length;
  const cols = chart.grid.reduce((m, r) => Math.max(m, r.length), 0);
  if (rows === 0 || cols === 0) return { labels: [], series: [] };
  return extractChartData(
    { c1: 0, r1: 0, c2: cols - 1, r2: rows - 1 },
    (c, r) => parseChartCell(chart.grid[r]?.[c] ?? ''),
    false,
    true, // «1.ª fila: nombres de serie»
  );
}

/** Color de la serie o porción `k`: el elegido o el de su puesto. */
export function colorDeSerie(chart: Pick<SlideChart, 'colors'>, k: number): string {
  const c = chart.colors?.[k];
  return typeof c === 'string' && HEX.test(c) ? c : CHART_SERIES[k % CHART_SERIES.length]!;
}

export interface EscenaGrafico {
  marcas: ChartMark[];
  /** Sin datos que pintar: el lienzo enseña un aviso. */
  vacio: boolean;
  /** El cuerpo de letra de los rótulos. */
  letra: number;
}

/** Redondeo a centésima de px: paths compactos (igual criterio que sheets/Chart). */
const cpx = (n: number): number => Math.round(n * 100) / 100;
/** Lo que ocupa una letra, en partes de su cuerpo. */
const ANCHO_LETRA = 0.55;
const TITULO_MAX = 120;

const runas = (t: string): string[] => Array.from(t);
/** Recorta a `n` letras con «…». */
const corta = (t: string, n: number): string => {
  const cs = runas(t);
  return cs.length > n ? `${cs.slice(0, n - 1).join('')}…` : t;
};

/** El título en una línea, o '' si no lleva. */
export const tituloDeGrafico = (c: Pick<SlideChart, 'title'>): string =>
  typeof c.title === 'string'
    ? runas(c.title.replace(/\s+/g, ' ').trim()).slice(0, TITULO_MAX).join('')
    : '';

interface Marco {
  l: number;
  r: number;
  t: number;
  b: number;
  w: number;
  h: number;
}

/** La escena de un gráfico en una caja de `vw`×`vh` px. */
export function escenaDeGrafico(chart: SlideChart, vw: number, vh: number): EscenaGrafico {
  const clase = claseDeGrafico(chart);
  const redondo = chart.type === 'pie';
  const data = slideChartData(chart);
  const letra = Math.max(7, Math.min(11, vh * 0.06));
  const porciones = redondo
    ? data.labels
        .map((name, i) => ({
          name,
          value: Math.max(0, data.series[0]?.values[i] ?? 0),
          color: colorDeSerie(chart, i),
        }))
        .filter((p) => p.value > 0)
    : [];
  if (data.labels.length === 0 || data.series.length === 0 || (redondo && porciones.length === 0))
    return { marcas: [], vacio: true, letra };

  const series = data.series.slice(0, CHART_SERIES.length);
  const m: Marco = {
    l: redondo ? 6 : clase === 'barh' ? Math.min(64, vw * 0.24) : Math.min(38, vw * 0.16),
    r: 6,
    t: 8,
    b: redondo ? 6 : Math.min(20, vh * 0.14),
    w: vw,
    h: vh,
  };
  const marcas: ChartMark[] = [];
  const titulo = tituloDeGrafico(chart);
  if (titulo !== '') {
    const cuerpo = cpx(letra * 1.35);
    marcas.push({
      k: 'text',
      x: cpx(vw / 2),
      y: cpx(4 + cuerpo),
      text: corta(titulo, Math.max(4, Math.floor((vw - 12) / (cuerpo * ANCHO_LETRA)))),
      size: cuerpo,
      fill: TINTA,
      anchor: 'middle',
    });
    m.t += cuerpo + 6;
  }
  if (chart.legend === 'bottom' || chart.legend === 'right')
    leyenda(
      chart.legend,
      redondo
        ? porciones.map((p) => ({ name: p.name, color: p.color }))
        : series.map((s, k) => ({ name: s.name, color: colorDeSerie(chart, k) })),
      m,
      letra,
      marcas,
    );
  if (redondo) circular(chart, porciones, clase === 'doughnut', m, letra, marcas);
  else if (clase === 'barh') barrasTumbadas(chart, data.labels, series, m, letra, marcas);
  else cartesiano(chart, clase, data.labels, series, m, letra, marcas);
  return { marcas, vacio: false, letra };
}

/** La leyenda, y el sitio que le quita al dibujo. */
function leyenda(
  donde: 'bottom' | 'right',
  items: { name: string; color: string }[],
  m: Marco,
  letra: number,
  out: ChartMark[],
): void {
  const muestra = cpx(letra * 0.8);
  const fila = cpx(letra * 1.5);
  const rotulo = (n: string): string => corta(n, 16);
  const ancho = (n: string): number => muestra + 4 + runas(rotulo(n)).length * letra * ANCHO_LETRA;
  const poner = (it: { name: string; color: string }, x: number, y: number): void => {
    out.push({
      k: 'rect',
      x: cpx(x),
      y: cpx(y - muestra),
      w: muestra,
      h: muestra,
      fill: it.color,
    });
    out.push({
      k: 'text',
      x: cpx(x + muestra + 4),
      y: cpx(y - muestra * 0.1),
      text: rotulo(it.name),
      size: letra,
      fill: CHART_MUTED,
      anchor: 'start',
    });
  };
  if (donde === 'right') {
    const w = Math.min(m.w * 0.35, Math.max(...items.map((it) => ancho(it.name))) + 8);
    const caben = Math.max(1, Math.floor((m.h - m.t - 4) / fila));
    const vistos = items.slice(0, caben);
    const y0 = m.t + (m.h - m.t - vistos.length * fila) / 2;
    vistos.forEach((it, i) => poner(it, m.w - w, y0 + (i + 1) * fila - (fila - muestra) / 2));
    m.r += w + 2;
    return;
  }
  // Debajo: en las filas que hagan falta (dos como mucho), cada una centrada.
  const filas: { name: string; color: string }[][] = [[]];
  let x = 0;
  for (const it of items) {
    const w = ancho(it.name) + 12;
    if (x > 0 && x + w > m.w - 12) {
      if (filas.length === 2) break;
      filas.push([]);
      x = 0;
    }
    filas[filas.length - 1]!.push(it);
    x += w;
  }
  filas.forEach((f, i) => {
    let px = (m.w - (f.reduce((s, it) => s + ancho(it.name) + 12, 0) - 12)) / 2;
    const y = m.h - 4 - (filas.length - 1 - i) * fila;
    for (const it of f) {
      poner(it, px, y);
      px += ancho(it.name) + 12;
    }
  });
  m.b += filas.length * fila + 2;
}

const anchoDe = (m: Marco): number => Math.max(1, m.w - m.l - m.r);
const altoDe = (m: Marco): number => Math.max(1, m.h - m.t - m.b);

/** Columnas, líneas y áreas: comparten el eje de valores a la izquierda. */
function cartesiano(
  chart: SlideChart,
  clase: ClaseGrafico,
  labels: string[],
  series: ChartData['series'],
  m: Marco,
  letra: number,
  out: ChartMark[],
): void {
  if (chart.labels === true) m.t += letra; // la de la más alta no se mete en el título
  const w = anchoDe(m);
  const h = altoDe(m);
  const all = series.flatMap((s) => s.values);
  // Con barras o áreas el eje incluye el cero: truncarlo exagera las diferencias.
  const conCero = clase !== 'line';
  const sc = conCero
    ? niceTicks(Math.min(0, ...all), Math.max(0, ...all))
    : niceTicks(all.length ? Math.min(...all) : 0, all.length ? Math.max(...all) : 1);
  const yOf = (v: number): number => m.t + ((sc.max - v) / (sc.max - sc.min || 1)) * h;
  const n = Math.max(1, labels.length);
  const slot = w / n;
  const xAt = (i: number): number => m.l + slot * (i + 0.5);
  const paso = Math.ceil(n / Math.max(1, Math.floor(w / (letra * 4))));
  for (const t of sc.ticks) {
    const y = cpx(yOf(t));
    out.push({ k: 'line', x1: m.l, x2: m.w - m.r, y1: y, y2: y, stroke: RETICULA });
    out.push({
      k: 'text',
      x: m.l - 3,
      y: cpx(y + letra * 0.32),
      text: NUM.format(t),
      size: letra,
      fill: CHART_MUTED,
      anchor: 'end',
    });
  }
  const valores: ChartMark[] = [];
  const valor = (x: number, y: number, v: number): void => {
    if (chart.labels !== true) return;
    valores.push({
      k: 'text',
      x: cpx(x),
      y: cpx(y),
      text: NUM.format(v),
      size: cpx(letra * 0.9),
      fill: TINTA,
      anchor: 'middle',
    });
  };
  const tip = (s: { name: string }, i: number, v: number): string =>
    `${labels[i] ?? ''} — ${s.name}: ${NUM.format(v)}`;
  if (clase === 'bar') {
    const group = slot * 0.72;
    const bw = group / Math.max(1, series.length);
    const y0 = yOf(0);
    series.forEach((s, k) =>
      s.values.forEach((v, i) => {
        const yv = yOf(v);
        const x = m.l + i * slot + (slot - group) / 2 + k * bw + 1;
        out.push({
          k: 'rect',
          x: cpx(x),
          y: cpx(Math.min(yv, y0)),
          w: cpx(Math.max(1, bw - 2)),
          h: cpx(Math.abs(yv - y0)),
          fill: colorDeSerie(chart, k),
          title: tip(s, i, v),
        });
        valor(x + Math.max(1, bw - 2) / 2, v >= 0 ? Math.min(yv, y0) - 2 : yv + letra, v);
      }),
    );
  } else {
    series.forEach((s, k) => {
      const d = s.values
        .map((v, i) => `${i === 0 ? 'M' : 'L'}${cpx(xAt(i))} ${cpx(yOf(v))}`)
        .join('');
      if (clase === 'area')
        out.push({
          k: 'path',
          d: `${d}L${cpx(xAt(s.values.length - 1))} ${cpx(yOf(0))}L${cpx(xAt(0))} ${cpx(yOf(0))}Z`,
          fill: colorDeSerie(chart, k),
          op: 0.25,
        });
      out.push({ k: 'path', d, fill: 'none', stroke: colorDeSerie(chart, k), sw: 2, round: true });
      s.values.forEach((v, i) => valor(xAt(i), yOf(v) - 4, v));
    });
  }
  const base = cpx(conCero ? yOf(0) : m.t + h);
  out.push({ k: 'line', x1: m.l, x2: m.w - m.r, y1: base, y2: base, stroke: EJE });
  // Los rótulos de categoría van bajo el dibujo, a media altura de su franja.
  const franja = Math.min(20, m.h * 0.14);
  labels.forEach((t, i) => {
    if (i % paso !== 0 || t === '') return;
    out.push({
      k: 'text',
      x: cpx(xAt(i)),
      y: cpx(m.t + h + franja / 2 + letra * 0.3),
      text: corta(t, 8),
      size: letra,
      fill: CHART_MUTED,
      anchor: 'middle',
    });
  });
  out.push(...valores);
}

/** Barras horizontales: la primera categoría abajo, como Excel, PowerPoint y Calcus. */
function barrasTumbadas(
  chart: SlideChart,
  labels: string[],
  series: ChartData['series'],
  m: Marco,
  letra: number,
  out: ChartMark[],
): void {
  const w = anchoDe(m);
  const h = altoDe(m);
  const all = series.flatMap((s) => s.values);
  const sc = niceTicks(Math.min(0, ...all), Math.max(0, ...all));
  const xOf = (v: number): number => m.l + ((v - sc.min) / (sc.max - sc.min || 1)) * w;
  const n = Math.max(1, labels.length);
  const slot = h / n;
  for (const t of sc.ticks) {
    const x = cpx(xOf(t));
    out.push({ k: 'line', x1: x, x2: x, y1: m.t, y2: cpx(m.t + h), stroke: RETICULA });
    out.push({
      k: 'text',
      x,
      y: cpx(m.t + h + letra * 1.2),
      text: NUM.format(t),
      size: letra,
      fill: CHART_MUTED,
      anchor: 'middle',
    });
  }
  const group = slot * 0.72;
  const bh = group / Math.max(1, series.length);
  const x0 = xOf(0);
  const valores: ChartMark[] = [];
  series.forEach((s, k) =>
    s.values.forEach((v, i) => {
      const xv = xOf(v);
      const y = m.t + (n - 1 - i) * slot + (slot - group) / 2 + k * bh + 1;
      const alto = Math.max(1, bh - 2);
      out.push({
        k: 'rect',
        x: cpx(Math.min(xv, x0)),
        y: cpx(y),
        w: cpx(Math.abs(xv - x0)),
        h: cpx(alto),
        fill: colorDeSerie(chart, k),
        title: `${labels[i] ?? ''} — ${s.name}: ${NUM.format(v)}`,
      });
      if (chart.labels === true)
        valores.push({
          k: 'text',
          x: cpx(v >= 0 ? xv + 3 : xv - 3),
          y: cpx(y + alto / 2 + letra * 0.3),
          text: NUM.format(v),
          size: cpx(letra * 0.9),
          fill: TINTA,
          anchor: v >= 0 ? 'start' : 'end',
        });
    }),
  );
  out.push({ k: 'line', x1: cpx(x0), x2: cpx(x0), y1: m.t, y2: cpx(m.t + h), stroke: EJE });
  const paso = Math.ceil(n / Math.max(1, Math.floor(h / (letra * 1.3))));
  const cabe = Math.max(3, Math.floor((m.l - 5) / (letra * ANCHO_LETRA)));
  labels.forEach((t, i) => {
    if (i % paso !== 0 || t === '') return;
    out.push({
      k: 'text',
      x: cpx(m.l - 4),
      y: cpx(m.t + (n - 1 - i) * slot + slot / 2 + letra * 0.32),
      text: corta(t, cabe),
      size: letra,
      fill: CHART_MUTED,
      anchor: 'end',
    });
  });
  out.push(...valores);
}

/** Circular y anillo: sectores de la 1.ª serie (valores > 0). */
function circular(
  chart: SlideChart,
  partes: { name: string; value: number; color: string }[],
  anillo: boolean,
  m: Marco,
  letra: number,
  out: ChartMark[],
): void {
  const total = partes.reduce((sum, p) => sum + p.value, 0) || 1;
  const cx = m.l + anchoDe(m) / 2;
  const cy = m.t + altoDe(m) / 2;
  const r = Math.max(1, Math.min(anchoDe(m), altoDe(m)) / 2 - 2);
  const r0 = anillo ? r * 0.58 : 0;
  const en = (a: number, radio: number): string =>
    `${cpx(cx + radio * Math.cos(a))} ${cpx(cy + radio * Math.sin(a))}`;
  const valores: ChartMark[] = [];
  let a = -Math.PI / 2;
  for (const p of partes) {
    const frac = p.value / total;
    const a1 = a + frac * 2 * Math.PI;
    const title = `${p.name}: ${NUM.format(p.value)} (${NUM.format(frac * 100)} %)`;
    const grande = frac > 0.5 ? 1 : 0;
    if (frac > 0.9995)
      out.push(
        anillo
          ? {
              k: 'circle',
              cx: cpx(cx),
              cy: cpx(cy),
              r: cpx((r + r0) / 2),
              fill: 'none',
              stroke: p.color,
              sw: cpx(r - r0),
              title,
            }
          : {
              k: 'circle',
              cx: cpx(cx),
              cy: cpx(cy),
              r: cpx(r),
              fill: p.color,
              stroke: PAPEL,
              sw: 1.5,
              title,
            },
      );
    else
      out.push({
        k: 'path',
        d: anillo
          ? `M${en(a, r)}A${cpx(r)} ${cpx(r)} 0 ${grande} 1 ${en(a1, r)}L${en(a1, r0)}A${cpx(r0)} ${cpx(r0)} 0 ${grande} 0 ${en(a, r0)}Z`
          : `M${cpx(cx)} ${cpx(cy)}L${en(a, r)}A${cpx(r)} ${cpx(r)} 0 ${grande} 1 ${en(a1, r)}Z`,
        fill: p.color,
        stroke: PAPEL,
        sw: 1.5,
        title,
      });
    // Una porción muy fina no tiene sitio para su porcentaje.
    if (chart.labels === true && frac >= 0.06) {
      const medio = (a + a1) / 2;
      const radio = anillo ? (r + r0) / 2 : r * 0.65;
      valores.push({
        k: 'text',
        x: cpx(cx + radio * Math.cos(medio)),
        y: cpx(cy + radio * Math.sin(medio) + letra * 0.32),
        text: `${NUM.format(Math.round(frac * 100))} %`,
        size: letra,
        fill: PAPEL,
        anchor: 'middle',
      });
    }
    a = a1;
  }
  out.push(...valores);
}
