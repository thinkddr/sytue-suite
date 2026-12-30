/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los tipos de gráfico que no pintan sus celdas tal cual, sino algo calculado con ellas:
 * cascada, histograma, Pareto, embudo, cajas y bigotes, rectángulos (treemap), proyección
 * solar, burbujas y cotizaciones. Los cálculos son los de Excel (intervalos por la regla de
 * Scott, cuartiles exclusivos, totales de la cascada desde cero).
 *
 * Mismo trato que `escena.ts`: puro, y portado en `apps/fyne/calcus/graficos_especiales.go`.
 */
import { numToCol } from '@sytue/formula/ligero';
import { niceTicks, project, type Scale } from '@sytue/ui';
import type { CellValue } from '@sytue/formula/motor';
import type { ChartSpec } from '../types';
import { formatCellValue, type RangeRect } from './format';
import {
  AXIS_COLOR,
  MUTED,
  PAD_L,
  PAD_R,
  PAD_R2,
  PAPER,
  SERIES_COLORS,
  axisTitles,
  categoryLabels,
  clip,
  extractChartData,
  extractXY,
  fmtNum,
  frameFor,
  oriented,
  plotH,
  plotW,
  px,
  scaleOf,
  seriesColor,
  valueAxis,
  yOf,
  type ChartData,
  type ChartMark,
  type TextosGrafico,
} from './escena';

/** De dónde lee un gráfico. */
export interface FuenteGrafico {
  /** La tabla como en los demás tipos: la del rango o la de su tabla dinámica. */
  data: ChartData;
  rect: RangeRect;
  get: (c: number, r: number) => CellValue;
  ver?: ((c: number, r: number) => string) | undefined;
}

/** Un gráfico listo para pintar: los nombres van antes, que de la leyenda depende el sitio. */
export interface GraficoEspecial {
  /** Lo que sale en la leyenda y se colorea en el editor. */
  names: string[];
  pintar: (w: number, h: number) => ChartMark[];
}

const finitos = (vs: readonly number[]): number[] => vs.filter((v) => Number.isFinite(v));
const suma = (vs: readonly number[]): number => vs.reduce((a, b) => a + b, 0);

/** El ancho que llena un grupo de columnas en su hueco: el de los demás gráficos. */
const GRUPO = 0.72;

const texto = (
  x: number,
  y: number,
  text: string,
  size: number,
  fill: string,
  anchor: 'start' | 'middle' | 'end',
): ChartMark => ({ k: 'text', x: px(x), y: px(y), text, size, fill, anchor });

const recta = (x1: number, y1: number, x2: number, y2: number, stroke: string): ChartMark => ({
  k: 'line',
  x1: px(x1),
  y1: px(y1),
  x2: px(x2),
  y2: px(y2),
  stroke,
});

/* ---------- Cascada ---------- */

export interface TramoCascada {
  desde: number;
  hasta: number;
  /** 0 sube, 1 baja, 2 es un total. */
  clase: 0 | 1 | 2;
}

/** Los tramos de una cascada: cada valor sale de donde acabó el anterior; los de `totales`
 *  (por su puesto) salen de cero y dicen el valor de su celda. */
export function cascada(
  valores: readonly number[],
  totales: readonly number[] = [],
): TramoCascada[] {
  let acc = 0;
  return valores.map((v, i) => {
    const total = totales.includes(i);
    const desde = total ? 0 : acc;
    acc = total ? v : acc + v;
    return { desde, hasta: acc, clase: total ? 2 : v < 0 ? 1 : 0 };
  });
}

function waterfall(spec: ChartSpec, { data }: FuenteGrafico, t: TextosGrafico): GraficoEspecial {
  const serie = data.series[0]!;
  const tramos = cascada(serie.values, spec.totals);
  const names = tramos.some((x) => x.clase === 2) ? [t.sube, t.baja, t.total] : [t.sube, t.baja];
  return {
    names,
    pintar: (w, h) => {
      const out: ChartMark[] = [];
      const labels: ChartMark[] = [];
      const f = frameFor(spec, w, h, PAD_R);
      const sc = scaleOf(
        tramos.flatMap((x) => [x.desde, x.hasta]),
        true,
      );
      axisTitles(spec, f, out);
      valueAxis(spec, f, sc, yOf(f, sc, 0), out);
      const slot = plotW(f) / Math.max(1, tramos.length);
      const ancho = Math.max(1, slot * GRUPO - 2);
      tramos.forEach((x, i) => {
        const izq = f.l + slot * i + (slot - ancho) / 2;
        const a = yOf(f, sc, x.desde);
        const b = yOf(f, sc, x.hasta);
        const v = serie.values[i]!;
        out.push({
          k: 'rect',
          x: px(izq),
          y: px(Math.min(a, b)),
          w: px(ancho),
          h: px(Math.abs(b - a)),
          fill: seriesColor(spec, x.clase),
          title: `${data.labels[i] ?? ''}: ${fmtNum(v)}`,
        });
        // El hilo hasta el siguiente: dice de dónde sale.
        if (i < tramos.length - 1)
          out.push(recta(izq + ancho, b, izq + ancho + slot - ancho, b, AXIS_COLOR));
        if (spec.labels)
          labels.push(
            texto(
              izq + ancho / 2,
              v < 0 ? Math.max(a, b) + 8 : Math.min(a, b) - 2,
              fmtNum(v),
              8,
              MUTED,
              'middle',
            ),
          );
      });
      categoryLabels(data.labels, f, out);
      return [...out, ...labels];
    },
  };
}

/* ---------- Histograma ---------- */

/** Un intervalo y cuántos valores caen en él. El primero incluye sus dos bordes; los demás,
 *  solo el de arriba, como en Excel. */
export interface Intervalo {
  desde: number;
  hasta: number;
  n: number;
}

export const MAX_INTERVALOS = 100;

const doce = (x: number): number => Number(x.toPrecision(12));

/** El 1, 2, 2,5 o 5 (por su potencia de diez) más cercano a `x`. */
function pasoRedondo(x: number): number {
  const mag = Math.pow(10, Math.floor(Math.log10(x)));
  const n = x / mag;
  return doce(mag * (n < 1.4 ? 1 : n < 2.25 ? 2 : n < 3.5 ? 2.5 : n < 7 ? 5 : 10));
}

/** Los intervalos de unos valores: `cuantos` iguales del menor al mayor o, sin decirlo, del
 *  ancho que da la regla de Scott llevado a un número redondo. */
export function intervalos(valores: readonly number[], cuantos?: number): Intervalo[] {
  const n = valores.length;
  if (n === 0) return [];
  const lo = Math.min(...valores);
  const hi = Math.max(...valores);
  if (lo === hi) return [{ desde: lo, hasta: hi, n }];
  let desde = lo;
  let paso = (hi - lo) / (cuantos ?? 1);
  let total = cuantos ?? 1;
  if (cuantos === undefined) {
    const media = suma(valores) / n;
    const desv = Math.sqrt(suma(valores.map((v) => (v - media) * (v - media))) / (n - 1));
    let scott = (3.49 * desv) / Math.cbrt(n);
    do {
      paso = pasoRedondo(scott);
      desde = doce(Math.floor(doce(lo / paso)) * paso);
      total = Math.max(1, Math.ceil(doce((hi - desde) / paso)));
      scott = paso * 2;
    } while (total > MAX_INTERVALOS);
  }
  const out = Array.from({ length: total }, (_, i) => ({
    desde: doce(desde + i * paso),
    hasta: doce(desde + (i + 1) * paso),
    n: 0,
  }));
  for (const v of valores) {
    const i = Math.ceil(doce((v - desde) / paso)) - 1;
    out[Math.min(total - 1, Math.max(0, i))]!.n++;
  }
  return out;
}

function histogram(spec: ChartSpec, { rect, get, ver }: FuenteGrafico): GraficoEspecial | null {
  const data = extractChartData(rect, get, spec.byRow === true, false, ver, { vacio: NaN });
  const serie = data.series[0];
  const tramos = intervalos(finitos(serie?.values ?? []), spec.bins);
  if (!serie || tramos.length === 0) return null;
  return {
    names: [serie.name],
    pintar: (w, h) => {
      const out: ChartMark[] = [];
      const labels: ChartMark[] = [];
      const f = frameFor(spec, w, h, 16); // el último borde lleva su número debajo
      // Son recuentos: con pocos, la escala no baja de uno en uno.
      const sc = scaleOf([Math.max(4, ...tramos.map((x) => x.n))], true);
      axisTitles(spec, f, out);
      valueAxis(spec, f, sc, yOf(f, sc, 0), out);
      const slot = plotW(f) / tramos.length;
      const cada = Math.ceil(tramos.length / 6);
      const borde = (i: number, v: number): void => {
        if (i % cada === 0)
          out.push(texto(f.l + slot * i, f.t + plotH(f) + 14, fmtNum(v), 9, MUTED, 'middle'));
      };
      tramos.forEach((x, i) => {
        const y = yOf(f, sc, x.n);
        out.push({
          k: 'rect',
          x: px(f.l + slot * i + 1),
          y: px(y),
          w: px(Math.max(1, slot - 2)),
          h: px(yOf(f, sc, 0) - y),
          fill: seriesColor(spec, 0),
          title: `${fmtNum(x.desde)} – ${fmtNum(x.hasta)}: ${fmtNum(x.n)}`,
        });
        if (spec.labels && x.n > 0)
          labels.push(texto(f.l + slot * (i + 0.5), y - 2, fmtNum(x.n), 8, MUTED, 'middle'));
        borde(i, x.desde);
      });
      borde(tramos.length, tramos[tramos.length - 1]!.hasta);
      return [...out, ...labels];
    },
  };
}

/* ---------- Pareto ---------- */

export interface BarraPareto {
  name: string;
  value: number;
  /** El porcentaje que suman ella y las de antes. */
  acumulado: number;
}

/** Las categorías de mayor a menor, juntas las que se llaman igual, con lo que van sumando. */
export function pareto(labels: readonly string[], valores: readonly number[]): BarraPareto[] {
  const porNombre = new Map<string, number>();
  labels.forEach((name, i) => porNombre.set(name, (porNombre.get(name) ?? 0) + (valores[i] ?? 0)));
  const barras = [...porNombre].filter(([, v]) => v > 0).sort((a, b) => b[1] - a[1]);
  const total = suma(barras.map(([, v]) => v));
  let acc = 0;
  return barras.map(([name, value]) => {
    acc += value;
    return { name, value, acumulado: (acc / total) * 100 };
  });
}

function graficoPareto(
  spec: ChartSpec,
  { data }: FuenteGrafico,
  t: TextosGrafico,
): GraficoEspecial | null {
  const serie = data.series[0]!;
  const barras = pareto(data.labels, serie.values);
  if (barras.length === 0) return null;
  const names = [serie.name, t.acumulado];
  return {
    names,
    pintar: (w, h) => {
      const out: ChartMark[] = [];
      const labels: ChartMark[] = [];
      const f = frameFor(spec, w, h, PAD_R2);
      const sc = scaleOf(
        barras.map((b) => b.value),
        true,
      );
      const pct: Scale = { min: 0, max: 100, ticks: [0, 20, 40, 60, 80, 100] };
      axisTitles(spec, f, out);
      valueAxis(spec, f, sc, yOf(f, sc, 0), out);
      const slot = plotW(f) / barras.length;
      const xc = (i: number): number => f.l + slot * (i + 0.5);
      const ancho = Math.max(1, slot * GRUPO - 2);
      barras.forEach((b, i) => {
        const y = yOf(f, sc, b.value);
        out.push({
          k: 'rect',
          x: px(xc(i) - ancho / 2),
          y: px(y),
          w: px(ancho),
          h: px(yOf(f, sc, 0) - y),
          fill: seriesColor(spec, 0),
          title: `${b.name}: ${fmtNum(b.value)}`,
        });
        if (spec.labels) labels.push(texto(xc(i), y - 2, fmtNum(b.value), 8, MUTED, 'middle'));
      });
      const color = seriesColor(spec, 1);
      out.push({
        k: 'path',
        d: barras
          .map((b, i) => `${i === 0 ? 'M' : 'L'}${px(xc(i))} ${px(yOf(f, pct, b.acumulado))}`)
          .join(''),
        fill: 'none',
        stroke: color,
        sw: 2,
        round: true,
      });
      if (barras.length <= 24)
        barras.forEach((b, i) =>
          out.push({
            k: 'circle',
            cx: px(xc(i)),
            cy: px(yOf(f, pct, b.acumulado)),
            r: 2.5,
            fill: color,
            stroke: PAPER,
            sw: 1,
            title: `${b.name} — ${t.acumulado}: ${fmtNum(b.acumulado)} %`,
          }),
        );
      const x = f.W - PAD_R2;
      out.push(recta(x, f.t, x, f.t + plotH(f), AXIS_COLOR));
      for (const p of pct.ticks)
        out.push(texto(x + 4, yOf(f, pct, p) + 3, `${fmtNum(p)} %`, 9, MUTED, 'start'));
      categoryLabels(
        barras.map((b) => b.name),
        f,
        out,
      );
      return [...out, ...labels];
    },
  };
}

/* ---------- Embudo ---------- */

function funnel(spec: ChartSpec, { data }: FuenteGrafico): GraficoEspecial | null {
  const serie = data.series[0]!;
  const max = Math.max(...serie.values);
  if (!(max > 0)) return null;
  return {
    names: [serie.name],
    pintar: (w, h) => {
      const out: ChartMark[] = [];
      const alto = (h - 16) / serie.values.length;
      const medio = (PAD_L + w - PAD_R) / 2;
      serie.values.forEach((v, i) => {
        const y = 8 + alto * i;
        const ancho = (Math.max(0, v) / max) * (w - PAD_L - PAD_R);
        const name = data.labels[i] ?? '';
        out.push({
          k: 'rect',
          x: px(medio - ancho / 2),
          y: px(y + 1),
          w: px(ancho),
          h: px(Math.max(1, alto - 2)),
          fill: seriesColor(spec, 0),
          title: `${name}: ${fmtNum(v)} (${fmtNum((v / max) * 100)} %)`,
        });
        if (alto >= 9 && name !== '')
          out.push(texto(PAD_L - 5, y + alto / 2 + 3, clip(name, 9), 9, MUTED, 'end'));
        if (spec.labels && alto >= 9) {
          // Dentro si cabe; si no, al lado.
          const dentro = ancho >= 30;
          out.push(
            texto(
              dentro ? medio : medio + ancho / 2 + 3,
              y + alto / 2 + 3,
              fmtNum(v),
              8,
              dentro ? PAPER : MUTED,
              dentro ? 'middle' : 'start',
            ),
          );
        }
      });
      return out;
    },
  };
}

/* ---------- Cajas y bigotes ---------- */

export interface Caja {
  /** Los bigotes: el menor y el mayor que no se salen de 1,5 veces la caja. */
  min: number;
  max: number;
  q1: number;
  mediana: number;
  q3: number;
  media: number;
  atipicos: number[];
}

/** El resumen de unos valores; null sin ninguno. Cuartiles exclusivos (CUARTIL.EXC), los que
 *  usa Excel de serie; con tan pocos que no existen, el valor del extremo. */
export function caja(valores: readonly number[]): Caja | null {
  const v = [...valores].sort((a, b) => a - b);
  const n = v.length;
  if (n === 0) return null;
  const cuantil = (p: number): number => {
    const pos = Math.min(n, Math.max(1, p * (n + 1)));
    const i = Math.floor(pos);
    const a = v[i - 1]!;
    return a + (pos - i) * ((v[i] ?? a) - a);
  };
  const q1 = cuantil(0.25);
  const q3 = cuantil(0.75);
  const lejos = 1.5 * (q3 - q1);
  const dentro = v.filter((x) => x >= q1 - lejos && x <= q3 + lejos);
  return {
    min: dentro[0] ?? q1,
    max: dentro[dentro.length - 1] ?? q3,
    q1,
    mediana: cuantil(0.5),
    q3,
    media: suma(v) / n,
    atipicos: v.filter((x) => x < q1 - lejos || x > q3 + lejos),
  };
}

/** ¿Hay algún número en la columna `c`? Sin contar la fila `r1`, que puede ser la cabecera. */
function conNumeros(rect: RangeRect, get: (c: number, r: number) => CellValue, c: number): boolean {
  for (let r = Math.min(rect.r1 + 1, rect.r2); r <= rect.r2; r++)
    if (typeof get(c, r) === 'number') return true;
  return false;
}

function box(spec: ChartSpec, { rect, get, ver }: FuenteGrafico): GraficoEspecial | null {
  // Una primera columna de números no son rótulos: es otra serie.
  const q = oriented(rect, get, spec.byRow === true);
  const rotulos = !conNumeros(q.rect, q.get, q.rect.c1);
  const data = extractChartData(rect, get, spec.byRow === true, false, ver, {
    vacio: NaN,
    rotulos,
  });
  const series = data.series.slice(0, SERIES_COLORS.length);
  // Las filas con el mismo rótulo son una caja; sin rótulos, todas.
  const filas = rotulos && q.rect.c2 > q.rect.c1 ? data.labels : data.labels.map(() => '');
  const cats = [...new Set(filas)];
  const cajas = cats.map((cat) =>
    series.map((s) => caja(s.values.filter((v, i) => Number.isFinite(v) && filas[i] === cat))),
  );
  const todos = finitos(series.flatMap((s) => s.values));
  if (todos.length === 0) return null;
  const names = series.map((s) => s.name);
  return {
    names,
    pintar: (w, h) => {
      const out: ChartMark[] = [];
      const labels: ChartMark[] = [];
      const f = frameFor(spec, w, h, PAD_R);
      const sc = scaleOf(todos, false);
      const y = (v: number): number => yOf(f, sc, v);
      axisTitles(spec, f, out);
      valueAxis(spec, f, sc, y(sc.min), out);
      const slot = plotW(f) / cats.length;
      const paso = (slot * GRUPO) / series.length;
      const ancho = Math.min(60, Math.max(2, paso - 4));
      cajas.forEach((fila, i) =>
        fila.forEach((c, k) => {
          if (!c) return;
          const color = seriesColor(spec, k);
          const x = f.l + slot * i + (slot - slot * GRUPO) / 2 + paso * (k + 0.5);
          const [izq, der] = [x - ancho / 2, x + ancho / 2];
          for (const [a, b] of [
            [c.max, c.q3],
            [c.q1, c.min],
          ] as const)
            if (a !== b) out.push(recta(x, y(a), x, y(b), color));
          for (const v of [c.max, c.min])
            out.push(recta(x - ancho / 4, y(v), x + ancho / 4, y(v), color));
          const nombre = [cats[i], series[k]!.name].filter((s) => s !== '').join(' — ');
          out.push(
            {
              k: 'path',
              d: `M${px(izq)} ${px(y(c.q3))}L${px(der)} ${px(y(c.q3))}L${px(der)} ${px(y(c.q1))}L${px(izq)} ${px(y(c.q1))}Z`,
              fill: color,
              op: 0.25,
              stroke: color,
              sw: 1.5,
              title: `${nombre}: ${[c.min, c.q1, c.mediana, c.q3, c.max].map(fmtNum).join(' · ')}`,
            },
            {
              k: 'path',
              d: `M${px(izq)} ${px(y(c.mediana))}L${px(der)} ${px(y(c.mediana))}`,
              fill: 'none',
              stroke: color,
              sw: 2,
            },
            {
              // La media es un aspa.
              k: 'path',
              d: `M${px(x - 2.5)} ${px(y(c.media) - 2.5)}L${px(x + 2.5)} ${px(y(c.media) + 2.5)}M${px(x - 2.5)} ${px(y(c.media) + 2.5)}L${px(x + 2.5)} ${px(y(c.media) - 2.5)}`,
              fill: 'none',
              stroke: color,
              sw: 1.5,
            },
          );
          for (const v of c.atipicos)
            out.push({
              k: 'circle',
              cx: px(x),
              cy: px(y(v)),
              r: 2,
              fill: color,
              title: `${nombre}: ${fmtNum(v)}`,
            });
          if (spec.labels)
            labels.push(texto(der + 2, y(c.mediana) + 3, fmtNum(c.mediana), 8, MUTED, 'start'));
        }),
      );
      categoryLabels(cats, f, out);
      return [...out, ...labels];
    },
  };
}

/* ---------- Jerarquías: rectángulos y proyección solar ---------- */

/** Un nodo: su valor es lo que suman sus hijas, que van de mayor a menor. */
export interface Rama {
  name: string;
  value: number;
  hijas: Rama[];
  /** El puesto en que apareció la de arriba del todo: de él sale el color. */
  k: number;
}

/**
 * Lee el rango como un árbol: las columnas de delante son los niveles, de fuera adentro, y
 * la primera con números es el valor. Un rótulo vacío de un nivel de fuera repite el de la
 * fila de arriba, como se escribe en Excel. Solo cuentan los valores positivos.
 */
export function jerarquia({ rect: rect0, get: get0, ver }: FuenteGrafico, byRow: boolean): Rama[] {
  const { rect, get } = oriented(rect0, get0, byRow);
  let col = rect.c2 > rect.c1 ? rect.c1 + 1 : rect.c1;
  while (col < rect.c2 && !conNumeros(rect, get, col)) col++;
  const v0 = get(col, rect.r1);
  const cabecera = rect.r2 > rect.r1 && typeof v0 === 'string' && v0 !== '';
  const leer = (c: number, r: number): string => {
    if (!ver) return formatCellValue(get(c, r));
    return byRow ? ver(r, c) : ver(c, r);
  };
  const raiz: Rama = { name: '', value: 0, hijas: [], k: 0 };
  const antes: string[] = [];
  for (let r = cabecera ? rect.r1 + 1 : rect.r1; r <= rect.r2; r++) {
    const niveles: string[] = [];
    for (let c = rect.c1; c < col; c++) {
      const i = c - rect.c1;
      const s = leer(c, r);
      niveles.push(s === '' && c < col - 1 ? (antes[i] ?? '') : s);
      antes[i] = niveles[i]!;
    }
    if (niveles.length === 0) niveles.push(byRow ? numToCol(r) : String(r + 1));
    const v = get(col, r);
    if (typeof v !== 'number' || !(v > 0) || !Number.isFinite(v)) continue;
    let nodo = raiz;
    niveles.forEach((name, d) => {
      let hija = nodo.hijas.find((x) => x.name === name);
      if (!hija) {
        hija = { name, value: 0, hijas: [], k: d === 0 ? nodo.hijas.length : nodo.k };
        nodo.hijas.push(hija);
      }
      hija.value += v;
      nodo = hija;
    });
  }
  const ordenar = (n: Rama): void => {
    n.hijas.sort((a, b) => b.value - a.value);
    n.hijas.forEach(ordenar);
  };
  ordenar(raiz);
  return raiz.hijas;
}

export interface Cuadro {
  x: number;
  y: number;
  w: number;
  h: number;
}

/** Reparte un rectángulo entre unos valores, de mayor a menor, en piezas lo más cuadradas
 *  que se puede (el «squarified treemap» de Bruls, Huizing y Van Wijk). */
export function cuadros(valores: readonly number[], sitio: Cuadro): Cuadro[] {
  let { x, y, w, h } = sitio;
  const escala = (w * h) / suma(valores);
  const out: Cuadro[] = [];
  for (let i = 0; i < valores.length;) {
    const lado = Math.min(w, h);
    const mayor = valores[i]! * escala;
    let fila = 0;
    let peor = Infinity;
    let j = i;
    for (; j < valores.length; j++) {
      const a = valores[j]! * escala;
      const s = fila + a;
      const forma = Math.max((lado * lado * mayor) / (s * s), (s * s) / (lado * lado * a));
      if (forma > peor) break;
      peor = forma;
      fila = s;
    }
    if (j === i) j++; // sin sitio (redondeos): de uno en uno, que siempre acaba
    const grueso = lado > 0 ? fila / lado : 0;
    let pos = 0;
    for (; i < j; i++) {
      const largo = grueso > 0 ? (valores[i]! * escala) / grueso : 0;
      out.push(
        w >= h ? { x, y: y + pos, w: grueso, h: largo } : { x: x + pos, y, w: largo, h: grueso },
      );
      pos += largo;
    }
    if (w >= h) {
      x += grueso;
      w -= grueso;
    } else {
      y += grueso;
      h -= grueso;
    }
  }
  return out;
}

const colorRama = (spec: ChartSpec, k: number): string =>
  k < SERIES_COLORS.length ? seriesColor(spec, k) : MUTED;

/** Los nombres de las ramas de fuera, en el orden en que aparecieron: el de sus colores. */
const nombresDeRamas = (ramas: readonly Rama[]): string[] =>
  [...ramas]
    .sort((a, b) => a.k - b.k)
    .slice(0, SERIES_COLORS.length)
    .map((x) => x.name);

const hojasDe = (n: Rama, ruta: string[]): { ruta: string[]; value: number }[] =>
  n.hijas.length === 0
    ? [{ ruta: [...ruta, n.name], value: n.value }]
    : n.hijas.flatMap((x) => hojasDe(x, [...ruta, n.name]));

function treemap(spec: ChartSpec, fuente: FuenteGrafico): GraficoEspecial | null {
  const ramas = jerarquia(fuente, spec.byRow === true);
  if (ramas.length === 0) return null;
  const names = nombresDeRamas(ramas);
  return {
    names,
    pintar: (w, h) => {
      const out: ChartMark[] = [];
      const grupos = cuadros(
        ramas.map((x) => x.value),
        { x: 4, y: 4, w: w - 8, h: h - 8 },
      );
      ramas.forEach((rama, i) => {
        const hojas = hojasDe(rama, []).sort((a, b) => b.value - a.value);
        const g = grupos[i]!;
        const m = hojas.length > 1 ? 1 : 0; // un grupo se separa más que sus hojas
        const piezas = cuadros(
          hojas.map((x) => x.value),
          { x: g.x + m, y: g.y + m, w: Math.max(0, g.w - 2 * m), h: Math.max(0, g.h - 2 * m) },
        );
        hojas.forEach((hoja, j) => {
          const p = piezas[j]!;
          const [pw, ph] = [p.w - 1.5, p.h - 1.5];
          if (pw <= 0 || ph <= 0) return;
          const ruta = hoja.ruta.filter((s) => s !== '');
          out.push({
            k: 'rect',
            x: px(p.x + 0.75),
            y: px(p.y + 0.75),
            w: px(pw),
            h: px(ph),
            fill: colorRama(spec, rama.k),
            title: `${ruta.join(' · ')}: ${fmtNum(hoja.value)}`,
          });
          const caben = Math.floor((pw - 6) / 4.5);
          if (caben < 3 || ph < 12) return;
          out.push(
            texto(p.x + 4, p.y + 10.5, clip(ruta[ruta.length - 1] ?? '', caben), 8, PAPER, 'start'),
          );
          if (spec.labels && ph >= 22)
            out.push(texto(p.x + 4, p.y + 20, clip(fmtNum(hoja.value), caben), 8, PAPER, 'start'));
        });
      });
      return out;
    },
  };
}

/** Un trozo de anillo entre dos radios y dos ángulos. La vuelta entera va en dos mitades: un
 *  arco que acaba donde empieza no se pinta. */
function anillo(cx: number, cy: number, r0: number, r1: number, a: number, b: number): string {
  const en = (r: number, ang: number): string =>
    `${px(cx + r * Math.cos(ang))} ${px(cy + r * Math.sin(ang))}`;
  const arco = (r: number, hasta: number, grande: boolean, sentido: 0 | 1): string =>
    `A${px(r)} ${px(r)} 0 ${grande ? 1 : 0} ${sentido} ${en(r, hasta)}`;
  if (b - a > 1.999 * Math.PI) {
    const m = a + Math.PI;
    return `M${en(r1, a)}${arco(r1, m, false, 1)}${arco(r1, a, false, 1)}ZM${en(r0, a)}${arco(r0, m, false, 0)}${arco(r0, a, false, 0)}Z`;
  }
  const grande = b - a > Math.PI;
  return `M${en(r1, a)}${arco(r1, b, grande, 1)}L${en(r0, b)}${arco(r0, a, grande, 0)}Z`;
}

function sunburst(spec: ChartSpec, fuente: FuenteGrafico): GraficoEspecial | null {
  const ramas = jerarquia(fuente, spec.byRow === true);
  if (ramas.length === 0) return null;
  const names = nombresDeRamas(ramas);
  const fondo = (n: Rama): number => 1 + Math.max(0, ...n.hijas.map(fondo));
  const niveles = Math.max(...ramas.map(fondo));
  return {
    names,
    pintar: (w, h) => {
      const out: ChartMark[] = [];
      const labels: ChartMark[] = [];
      const [cx, cy] = [w / 2, h / 2];
      const R = Math.min(w, h) / 2 - 8;
      const hueco = R * 0.24;
      const grueso = (R - hueco) / niveles;
      const total = suma(ramas.map((x) => x.value));
      const pintar = (nodos: readonly Rama[], d: number, desde: number, ruta: string): void => {
        let a = desde;
        for (const n of nodos) {
          const b = a + (n.value / total) * 2 * Math.PI;
          const nombre = [ruta, n.name].filter((s) => s !== '').join(' · ');
          if (n.name !== '') {
            const r0 = hueco + grueso * d;
            out.push({
              k: 'path',
              d: anillo(cx, cy, r0, r0 + grueso, a, b),
              fill: colorRama(spec, n.k),
              stroke: PAPER,
              sw: 1.5,
              title: `${nombre}: ${fmtNum(n.value)} (${fmtNum((n.value / total) * 100)} %)`,
            });
            const rm = r0 + grueso / 2;
            const caben = Math.floor((Math.min(grueso * 1.6, (b - a) * rm) - 4) / 4.5);
            if (caben >= 3 && (b - a) * rm >= 12)
              labels.push(
                texto(
                  cx + rm * Math.cos((a + b) / 2),
                  cy + rm * Math.sin((a + b) / 2) + 3,
                  clip(spec.labels ? fmtNum(n.value) : n.name, caben),
                  8,
                  PAPER,
                  'middle',
                ),
              );
          }
          pintar(n.hijas, d + 1, a, nombre);
          a = b;
        }
      };
      pintar(ramas, 0, -Math.PI / 2, '');
      return [...out, ...labels];
    },
  };
}

/* ---------- Burbujas ---------- */

/** Un poco de aire a los lados de unos valores, que una burbuja no se salga. */
function conAire(vs: readonly number[]): Scale {
  const lo = Math.min(...vs);
  const hi = Math.max(...vs);
  const aire = hi > lo ? (hi - lo) * 0.1 : Math.abs(hi) * 0.1 || 1;
  return niceTicks(lo - aire, hi + aire);
}

/** La primera columna es la X; las demás van de dos en dos, la Y y el tamaño. */
function bubble(spec: ChartSpec, { rect, get }: FuenteGrafico): GraficoEspecial | null {
  const xy = extractXY(rect, get, spec.byRow === true);
  const series: { name: string; puntos: { x: number; y: number; t: number }[] }[] = [];
  for (let c = 0; c < xy.series.length; c += 2) {
    const y = xy.series[c]!;
    const t = xy.series[c + 1];
    const puntos = xy.x.map((x, i) => ({ x, y: y.values[i]!, t: t ? t.values[i]! : 1 }));
    series.push({
      name: y.name,
      puntos: puntos.filter(
        (p) => Number.isFinite(p.x) && Number.isFinite(p.y) && Number.isFinite(p.t) && p.t > 0,
      ),
    });
  }
  series.splice(SERIES_COLORS.length);
  const todos = series.flatMap((s) => s.puntos);
  if (todos.length === 0) return null;
  const names = series.map((s) => s.name);
  const mayor = Math.max(...todos.map((p) => p.t));
  return {
    names,
    pintar: (w, h) => {
      const out: ChartMark[] = [];
      const labels: ChartMark[] = [];
      const f = frameFor(spec, w, h, PAD_R);
      const xsc = conAire(todos.map((p) => p.x));
      const ysc = conAire(todos.map((p) => p.y));
      const xOf = (v: number): number => project(v, xsc.min, xsc.max, f.l, f.W - f.r);
      axisTitles(spec, f, out);
      valueAxis(spec, f, ysc, yOf(f, ysc, ysc.min), out);
      for (const v of xsc.ticks)
        out.push(texto(xOf(v), f.H - f.b + 14, fmtNum(v), 9, MUTED, 'middle'));
      // La mayor mide de ancho la cuarta parte del lado corto, como en Excel; el área, no el
      // radio, es lo que va con el tamaño.
      const R = Math.min(plotW(f), plotH(f)) / 8;
      series.forEach((s, k) => {
        const color = seriesColor(spec, k);
        // Las grandes debajo: una pequeña no se queda tapada.
        for (const p of [...s.puntos].sort((a, b) => b.t - a.t)) {
          out.push({
            k: 'circle',
            cx: px(xOf(p.x)),
            cy: px(yOf(f, ysc, p.y)),
            r: px(Math.max(1, R * Math.sqrt(p.t / mayor))),
            fill: color,
            op: 0.6,
            stroke: PAPER,
            sw: 1,
            title: `${s.name}: (${fmtNum(p.x)}, ${fmtNum(p.y)}) · ${fmtNum(p.t)}`,
          });
          if (spec.labels)
            labels.push(texto(xOf(p.x), yOf(f, ysc, p.y) + 3, fmtNum(p.t), 8, MUTED, 'middle'));
        }
      });
      return [...out, ...labels];
    },
  };
}

/* ---------- Cotizaciones ---------- */

/** Tres columnas de datos son máximo, mínimo y cierre; cuatro, apertura, máximo, mínimo y
 *  cierre, en velas. */
function stock(
  spec: ChartSpec,
  { rect, get, ver }: FuenteGrafico,
  t: TextosGrafico,
): GraficoEspecial | null {
  const data = extractChartData(rect, get, spec.byRow === true, false, ver, { vacio: NaN });
  const velas = data.series.length >= 4;
  if (data.series.length < 3) return null;
  const [abre, alto, bajo, cierra] = velas
    ? data.series.map((s) => s.values)
    : [data.series[2]!.values, ...data.series.map((s) => s.values)];
  const dias = data.labels.flatMap((name, i) => {
    const d = { i, name, abre: abre![i]!, alto: alto![i]!, bajo: bajo![i]!, cierra: cierra![i]! };
    return [d.abre, d.alto, d.bajo, d.cierra].every((v) => Number.isFinite(v)) ? [d] : [];
  });
  if (dias.length === 0) return null;
  const names = velas ? [t.sube, t.baja] : [data.series[2]!.name];
  return {
    names,
    pintar: (w, h) => {
      const out: ChartMark[] = [];
      const labels: ChartMark[] = [];
      const f = frameFor(spec, w, h, PAD_R);
      const sc = scaleOf(
        dias.flatMap((d) => [d.abre, d.alto, d.bajo, d.cierra]),
        false,
      );
      axisTitles(spec, f, out);
      valueAxis(spec, f, sc, yOf(f, sc, sc.min), out);
      const slot = plotW(f) / data.labels.length;
      const ancho = Math.min(24, Math.max(2, slot * GRUPO - 2));
      for (const d of dias) {
        const x = f.l + slot * (d.i + 0.5);
        const color = seriesColor(spec, velas && d.cierra < d.abre ? 1 : 0);
        const y = yOf(f, sc, d.cierra);
        const y0 = yOf(f, sc, d.abre);
        const cotas = velas ? [d.abre, d.alto, d.bajo, d.cierra] : [d.alto, d.bajo, d.cierra];
        out.push(recta(x, yOf(f, sc, d.alto), x, yOf(f, sc, d.bajo), color), {
          k: 'rect',
          x: px(velas ? x - ancho / 2 : x),
          y: px(velas ? Math.min(y, y0) : y - 1),
          w: px(velas ? ancho : ancho / 2),
          h: px(velas ? Math.max(1, Math.abs(y - y0)) : 2),
          fill: color,
          title: `${d.name}: ${cotas.map(fmtNum).join(' · ')}`,
        });
        if (spec.labels)
          labels.push(texto(x, yOf(f, sc, d.alto) - 3, fmtNum(d.cierra), 8, MUTED, 'middle'));
      }
      categoryLabels(data.labels, f, out);
      return [...out, ...labels];
    },
  };
}

/* ---------- Quién pinta cada tipo ---------- */

export const ESPECIALES: {
  [K in ChartSpec['type']]?: (
    spec: ChartSpec,
    fuente: FuenteGrafico,
    textos: TextosGrafico,
  ) => GraficoEspecial | null;
} = {
  waterfall,
  histogram,
  pareto: graficoPareto,
  funnel,
  box,
  treemap,
  sunburst,
  bubble,
  stock,
};
