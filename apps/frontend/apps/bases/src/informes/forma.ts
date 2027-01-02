/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * De la respuesta del servicio a lo que se pinta: categorías con su nombre, series con su
 * color y los huecos del tiempo rellenos. Puro, para probarlo sin navegador.
 *
 * Dos reglas que mandan sobre el aspecto:
 *  - El color sigue a la COSA y no a su puesto: filtrar no repinta lo que queda.
 *  - Hay ocho colores y no se repiten: lo que no cabe se junta en «Otros».
 */
import type {
  BasesDimension,
  BasesField,
  BasesMeasure,
  BasesQueryResult,
  BasesVisual,
} from '@sytue/api-clients/bases';
import type { T } from '../i18n/index.js';
import { efectivo } from '../lib/formulas.js';
import { cifra } from '../lib/resumen.js';
import { medidasDe, ordenDe } from './preguntas.js';

export const COLORES = 8;
/** El color de «Otros»: gris, porque no es una cosa. */
export const COLOR_OTROS = 0;
/** En una nube de puntos cualquier color cae junto a cualquier otro: solo tres se distinguen. */
export const COLORES_NUBE = 3;
/** Cuántos días o meses vacíos se rellenan como mucho. */
const MAX_RELLENO = 1000;

export interface Categoria {
  /** El valor con el que se filtra al pulsarla; `undefined` en «Otros», que no se pulsa. */
  clave: string | null | undefined;
  nombre: string;
}

export interface Serie {
  id: string;
  nombre: string;
  /** De 1 a `COLORES`; `COLOR_OTROS`, gris. */
  color: number;
  /** Un valor por categoría; `null` = no hay dato. */
  valores: (number | null)[];
  medida: BasesMeasure;
}

export interface Forma {
  categorias: Categoria[];
  series: Serie[];
  /** Cuántas series o categorías se han dejado fuera sin poder juntarlas en «Otros». */
  fuera: number;
}

/** Los colores ya repartidos en un objeto, por el valor de la leyenda. Se recuerdan. */
export type Reparto = Map<string, number>;

// --- Nombres ---

const SIN = '\u0000';
const idDe = (clave: string | null): string => clave ?? SIN;

/** Cómo se lee un valor por el que se ha agrupado. */
export function nombreDeClave(
  c: BasesField | undefined,
  dim: BasesDimension | undefined,
  clave: string | null,
  labels: Record<string, string> | undefined,
  t: T,
  idioma: string,
): string {
  if (clave === null || clave === '') return t('board.noValue');
  if (!c) return clave;
  switch (efectivo(c).kind) {
    case 'date':
      return nombreDeFecha(clave, dim?.bucket, t, idioma);
    case 'number': {
      const n = Number(clave);
      return Number.isFinite(n) ? cifra(c, n, idioma) : clave;
    }
    case 'checkbox':
      return t(clave === 'true' ? 'view.checked' : 'view.unchecked');
    case 'link':
      return labels?.[clave] || t('board.noValue');
    default:
      return clave;
  }
}

function nombreDeFecha(
  clave: string,
  tramo: BasesDimension['bucket'],
  t: T,
  idioma: string,
): string {
  if (tramo === 'year') return clave;
  if (tramo === 'quarter') {
    const [ano = '', q = ''] = clave.split('-Q');
    return `${t('report.quarter', { n: q })} ${ano}`;
  }
  const [a, m, d] = clave.split('-').map(Number);
  if (!a || !m) return clave;
  // En UTC de principio a fin: es un día del calendario, no un instante.
  const fecha = new Date(Date.UTC(a, m - 1, d || 1));
  return new Intl.DateTimeFormat(idioma, {
    timeZone: 'UTC',
    month: 'short',
    year: 'numeric',
    ...(tramo === 'month' ? {} : { day: 'numeric' }),
  }).format(fecha);
}

export const ROTULO_CALCULO = {
  sum: 'summary.calc.sum',
  avg: 'summary.calc.avg',
  min: 'summary.calc.min',
  max: 'summary.calc.max',
  count: 'summary.calc.filled',
  distinct: 'report.calc.distinct',
} as const satisfies Record<BasesMeasure['agg'], Parameters<T>[0]>;

/** Cómo se llama una medida: «Suma de Importe», «Número de registros». */
export function nombreDeMedida(m: BasesMeasure, campos: readonly BasesField[], t: T): string {
  if (!m.field) return t('chart.count');
  const c = campos.find((x) => x.id === m.field);
  // De una casilla se cuentan las marcadas, no las que tienen valor: lo tienen todas.
  if (m.agg === 'count' && c && efectivo(c).kind === 'checkbox')
    return `${c.name}: ${t('view.checked')}`;
  return t('report.valueOf', {
    fn: t(ROTULO_CALCULO[m.agg]),
    field: c?.name ?? t('report.missingField'),
  });
}

/** Un valor escrito entero, en su moneda si la tiene. */
export function escribir(
  m: BasesMeasure,
  campos: readonly BasesField[],
  n: number | null | undefined,
  idioma: string,
): string {
  if (n === null || n === undefined) return '—';
  const c = campos.find((x) => x.id === m.field);
  return c && m.agg !== 'count' && m.agg !== 'distinct'
    ? cifra(c, n, idioma)
    : new Intl.NumberFormat(idioma).format(n);
}

/** En qué se mide: la moneda de un importe; vacío, un número a secas. */
export function unidadDe(m: BasesMeasure | undefined, campos: readonly BasesField[]): string {
  const c = campos.find((x) => x.id === m?.field);
  return c?.kind === 'currency' && m?.agg !== 'count' && m?.agg !== 'distinct'
    ? c.currency || 'EUR'
    : '';
}

/** Un valor escrito corto, para un eje o una tarjeta: «1,2 M€». */
export function escribirCorto(
  m: BasesMeasure | undefined,
  campos: readonly BasesField[],
  n: number,
  idioma: string,
): string {
  const moneda = unidadDe(m, campos);
  return new Intl.NumberFormat(idioma, {
    notation: Math.abs(n) >= 10_000 ? 'compact' : 'standard',
    maximumFractionDigits: Math.abs(n) >= 10_000 ? 1 : 2,
    ...(moneda ? { style: 'currency', currency: moneda, minimumFractionDigits: 0 } : {}),
  }).format(n);
}

// --- Tiempo ---

/** Los tramos que faltan entre el primero y el último: un mes sin ventas también es un mes. */
export function rellenarFechas(
  claves: readonly string[],
  tramo: BasesDimension['bucket'],
): string[] {
  if (claves.length < 2) return [...claves];
  const orden = [...claves].sort();
  const fin = orden[orden.length - 1]!;
  const out: string[] = [];
  let x = orden[0]!;
  while (x < fin && out.length < MAX_RELLENO) {
    out.push(x);
    const y = siguiente(x, tramo);
    if (y === null || y <= x) return orden;
    x = y;
  }
  return x === fin ? [...out, fin] : orden;
}

function siguiente(clave: string, tramo: BasesDimension['bucket']): string | null {
  const dos = (n: number): string => String(n).padStart(2, '0');
  const cuatro = (n: number): string => String(n).padStart(4, '0');
  const ano = Number(clave.slice(0, 4));
  if (!Number.isInteger(ano) || ano < 1) return null;
  if (tramo === 'year') return cuatro(ano + 1);
  if (tramo === 'quarter') {
    const q = Number(clave.slice(6));
    return q >= 4 ? `${cuatro(ano + 1)}-Q1` : `${cuatro(ano)}-Q${q + 1}`;
  }
  const mes = Number(clave.slice(5, 7));
  if (tramo === 'month')
    return mes >= 12 ? `${cuatro(ano + 1)}-01` : `${cuatro(ano)}-${dos(mes + 1)}`;
  const d = new Date(`${clave}T00:00:00Z`);
  if (Number.isNaN(d.getTime())) return null;
  d.setUTCDate(d.getUTCDate() + 1);
  return d.toISOString().slice(0, 10);
}

// --- Forma ---

/** Se puede sumar entre grupos: una suma de medias no es la media de nada. */
export const sumable = (m: BasesMeasure): boolean => m.agg === 'sum' || m.agg === 'count';

const total = (vs: readonly (number | null)[]): number =>
  vs.reduce<number>((a, v) => a + (v ?? 0), 0);
const magnitud = (vs: readonly (number | null)[]): number =>
  vs.reduce<number>((a, v) => a + Math.abs(v ?? 0), 0);

const TEMPORALES: readonly BasesVisual['type'][] = ['line', 'area', 'column'];

/**
 * Da forma a la respuesta de un gráfico, una matriz o un segmentador. `reparto` guarda de
 * qué color es cada cosa y se actualiza aquí: quien pinta lo conserva entre respuestas.
 */
export function darForma(
  v: BasesVisual,
  r: BasesQueryResult,
  campos: readonly BasesField[],
  t: T,
  idioma: string,
  reparto: Reparto,
): Forma {
  const medidas = medidasDe(v);
  const campoCat = campos.find((c) => c.id === v.category?.field);
  const campoSer = campos.find((c) => c.id === v.series?.field);
  const conSerie = v.series !== undefined;
  const nGrupos = conSerie ? 2 : 1;

  // Los valores de cada serie por el id de su categoría.
  const cats = new Map<string, string | null>();
  const series = new Map<
    string,
    { clave: string | null; medida: BasesMeasure; en: Map<string, number | null> }
  >();
  if (!conSerie)
    medidas.forEach((medida, i) => series.set(`m${i}`, { clave: null, medida, en: new Map() }));
  for (const fila of r.rows) {
    const cat = texto(fila[0]);
    cats.set(idDe(cat), cat);
    if (conSerie) {
      const s = texto(fila[1]);
      const id = `s${idDe(s)}`;
      if (!series.has(id)) series.set(id, { clave: s, medida: medidas[0]!, en: new Map() });
      series.get(id)!.en.set(idDe(cat), numero(fila[nGrupos]));
    } else {
      medidas.forEach((_, i) => series.get(`m${i}`)!.en.set(idDe(cat), numero(fila[nGrupos + i])));
    }
  }

  let claves = [...cats.keys()];
  const orden = ordenDe(v, campos);
  const porTiempo =
    campoCat !== undefined && efectivo(campoCat).kind === 'date' && orden.by === 'category';
  if (porTiempo && TEMPORALES.includes(v.type) && !v.limit) {
    const fechas = claves.filter((k) => k !== SIN);
    const llenas = rellenarFechas(fechas, v.category?.bucket);
    if (orden.dir === 'desc') llenas.reverse();
    claves = [...llenas, ...(claves.includes(SIN) ? [SIN] : [])];
  }
  // Con leyenda, el servicio ordena parejas: la categoría entera se ordena aquí.
  if (conSerie && orden.by === 'value') {
    const suma = new Map(
      claves.map((k) => [k, total([...series.values()].map((s) => s.en.get(k) ?? 0))]),
    );
    const signo = orden.dir === 'asc' ? 1 : -1;
    claves.sort((a, b) => signo * ((suma.get(a) ?? 0) - (suma.get(b) ?? 0)));
  }
  if (conSerie && v.limit) claves = claves.slice(0, v.limit);

  const forma: Forma = {
    categorias: claves.map((k) => {
      const clave = k === SIN ? null : k;
      return { clave, nombre: nombreDeClave(campoCat, v.category, clave, r.labels, t, idioma) };
    }),
    series: [...series.entries()].map(([id, s], i) => ({
      id,
      nombre: conSerie
        ? nombreDeClave(campoSer, v.series, s.clave, r.labels, t, idioma)
        : nombreDeMedida(s.medida, campos, t),
      color: conSerie ? 0 : i + 1,
      // Donde no hay ningún registro, contar o sumar da cero; una media no da nada.
      valores: claves.map((k) => (s.en.has(k) ? s.en.get(k)! : sumable(s.medida) ? 0 : null)),
      medida: s.medida,
    })),
    fuera: 0,
  };
  if (v.type === 'matrix' || v.type === 'slicer') return forma;
  if (v.type === 'pie' || v.type === 'donut') return porciones(forma, v, campoCat, t, reparto);
  if (conSerie) return seriesConColor(forma, campoSer, t, reparto, COLORES);
  if (forma.series.length > COLORES) {
    forma.fuera = forma.series.length - COLORES;
    forma.series = forma.series.slice(0, COLORES);
  }
  if (forma.series.length === 1 && v.options.color) forma.series[0]!.color = v.options.color;
  return forma;
}

/** Da color a las series de una leyenda y junta las que no caben. */
function seriesConColor(
  f: Forma,
  campo: BasesField | undefined,
  t: T,
  reparto: Reparto,
  tope: number,
): Forma {
  const { quedan, resto } = apartar(f.series, (s) => magnitud(s.valores), tope);
  pintar(quedan, campo, reparto, tope, (s) => s.id.slice(1));
  if (resto.length === 0) return { ...f, series: quedan };
  const medida = f.series[0]!.medida;
  if (!sumable(medida)) return { ...f, series: quedan, fuera: resto.length };
  return {
    ...f,
    series: [
      ...quedan,
      {
        id: 'otros',
        nombre: t('report.others'),
        color: COLOR_OTROS,
        valores: f.categorias.map((_, i) => total(resto.map((s) => s.valores[i] ?? 0))),
        medida,
      },
    ],
  };
}

/** Las porciones de un gráfico circular: cada categoría es una cosa y lleva su color. */
function porciones(
  f: Forma,
  v: BasesVisual,
  campo: BasesField | undefined,
  t: T,
  reparto: Reparto,
): Forma {
  const s = f.series[0];
  if (!s) return f;
  // Una porción de cero no se ve, y una negativa no existe.
  const todas = f.categorias
    .map((c, i) => ({ c, n: s.valores[i] ?? 0, color: 0 }))
    .filter((x) => x.n > 0);
  const { quedan, resto } = apartar(todas, (x) => x.n, COLORES);
  pintar(quedan, campo, reparto, COLORES, (x) => idDe(x.c.clave ?? null));
  if (resto.length > 0 && sumable(s.medida))
    quedan.push({
      c: { clave: undefined, nombre: t('report.others') },
      n: resto.reduce((a, x) => a + x.n, 0),
      color: COLOR_OTROS,
    });
  return {
    categorias: quedan.map((x) => x.c),
    series: quedan.map((x, i) => ({
      id: `p${i}`,
      nombre: x.c.nombre,
      color: x.color,
      valores: quedan.map((_, j) => (i === j ? x.n : null)),
      medida: s.medida,
    })),
    fuera: sumable(s.medida) || v.limit ? 0 : resto.length,
  };
}

/** Los mayores que caben, en el orden que traían, y los demás. */
function apartar<X>(xs: X[], medir: (x: X) => number, tope: number): { quedan: X[]; resto: X[] } {
  if (xs.length <= tope) return { quedan: [...xs], resto: [] };
  const mayores = new Set([...xs].sort((a, b) => medir(b) - medir(a)).slice(0, tope - 1));
  return { quedan: xs.filter((x) => mayores.has(x)), resto: xs.filter((x) => !mayores.has(x)) };
}

/**
 * Reparte los colores. Una opción de un campo de elección tiene siempre el de su puesto en
 * el campo; lo demás, el primero libre la primera vez que sale, y ya no lo suelta.
 */
function pintar<X extends { color: number }>(
  xs: X[],
  campo: BasesField | undefined,
  reparto: Reparto,
  tope: number,
  clave: (x: X) => string,
): void {
  const opciones = campo?.choices ?? [];
  const fijos = opciones.length <= tope;
  const usados = new Set<number>();
  const sinColor: X[] = [];
  for (const x of xs) {
    const k = clave(x);
    const puesto = fijos ? opciones.indexOf(k) + 1 : 0;
    const color = puesto || reparto.get(k) || 0;
    if (color === 0 || color > tope || usados.has(color)) {
      sinColor.push(x);
      continue;
    }
    usados.add(color);
    reparto.set(k, color);
    x.color = color;
  }
  for (const x of sinColor) {
    let color = 1;
    while (usados.has(color) && color < tope) color++;
    usados.add(color);
    reparto.set(clave(x), color);
    x.color = color;
  }
}

/** Un punto de una nube: una categoría con dos números. */
export interface Punto {
  clave: string | null;
  nombre: string;
  x: number;
  y: number;
  color: number;
  /** El valor de la leyenda, si la hay. */
  grupo: string;
}

export interface Nube {
  puntos: Punto[];
  leyenda: { nombre: string; color: number }[];
}

export function nubeDe(
  v: BasesVisual,
  r: BasesQueryResult,
  campos: readonly BasesField[],
  t: T,
  idioma: string,
  reparto: Reparto,
): Nube {
  const campoCat = campos.find((c) => c.id === v.category?.field);
  const campoSer = campos.find((c) => c.id === v.series?.field);
  const n = v.series ? 2 : 1;
  const crudos = r.rows.flatMap((f) => {
    const [x, y] = [numero(f[n]), numero(f[n + 1])];
    return x === null || y === null ? [] : [{ cat: texto(f[0]), ser: texto(f[1]), x, y }];
  });
  const nombrar = (c: string | null): string =>
    nombreDeClave(campoCat, v.category, c, r.labels, t, idioma);
  if (!v.series) {
    const color = v.options.color || 1;
    return {
      puntos: crudos.map((p) => ({
        clave: p.cat,
        nombre: nombrar(p.cat),
        x: p.x,
        y: p.y,
        color,
        grupo: '',
      })),
      leyenda: [],
    };
  }
  const cuantos = new Map<string, number>();
  for (const p of crudos) cuantos.set(idDe(p.ser), (cuantos.get(idDe(p.ser)) ?? 0) + 1);
  const grupos = [...cuantos.keys()].map((id) => ({ id, color: 0 }));
  const { quedan, resto } = apartar(grupos, (g) => cuantos.get(g.id) ?? 0, COLORES_NUBE);
  pintar(quedan, campoSer, reparto, COLORES_NUBE, (g) => g.id);
  const colores = new Map(quedan.map((g) => [g.id, g.color]));
  const nombreSerie = (id: string): string =>
    colores.has(id)
      ? nombreDeClave(campoSer, v.series, id === SIN ? null : id, r.labels, t, idioma)
      : t('report.others');
  return {
    puntos: crudos.map((p) => ({
      clave: p.cat,
      nombre: nombrar(p.cat),
      x: p.x,
      y: p.y,
      color: colores.get(idDe(p.ser)) ?? COLOR_OTROS,
      grupo: nombreSerie(idDe(p.ser)),
    })),
    leyenda: [
      ...quedan.map((g) => ({ nombre: nombreSerie(g.id), color: g.color })),
      ...(resto.length > 0 ? [{ nombre: t('report.others'), color: COLOR_OTROS }] : []),
    ],
  };
}

function numero(x: unknown): number | null {
  return typeof x === 'number' && Number.isFinite(x) ? x : null;
}
function texto(x: unknown): string | null {
  return typeof x === 'string' ? x : null;
}
