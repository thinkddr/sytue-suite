/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La geometría de los gráficos: dónde cae cada barra, cada punto y cada porción. Puro.
 */
import { project, type Scale } from '@sytue/ui';

/** Lo más ancha que es una barra: más gruesa no dice más y pesa. */
export const GROSOR_BARRA = 24;
/** El aire entre dos rellenos que se tocan. */
export const AIRE = 2;

export interface Tramo {
  /** Serie a la que pertenece. */
  s: number;
  /** Categoría. */
  i: number;
  /** Desde qué valor y hasta cuál. */
  de: number;
  a: number;
  /** Lleva el extremo redondeado: es la punta de su barra. */
  punta: boolean;
}

/**
 * Los tramos de unas barras, agrupadas o apiladas. Apiladas, lo positivo crece hacia un
 * lado del cero y lo negativo hacia el otro; en porcentaje, cada categoría suma cien.
 */
export function tramosDe(
  series: readonly { valores: readonly (number | null)[] }[],
  n: number,
  modo: '' | 'stacked' | 'percent',
): Tramo[] {
  const out: Tramo[] = [];
  for (let i = 0; i < n; i++) {
    const base = series.reduce((a, s) => a + Math.abs(s.valores[i] ?? 0), 0);
    let mas = 0;
    let menos = 0;
    let ultMas = -1;
    let ultMenos = -1;
    series.forEach((serie, s) => {
      const crudo = serie.valores[i];
      if (crudo === null || crudo === undefined) return;
      const v = modo === 'percent' ? (base === 0 ? 0 : (crudo / base) * 100) : crudo;
      if (modo === '') {
        out.push({ s, i, de: 0, a: v, punta: true });
        return;
      }
      if (v === 0) return;
      if (v > 0) {
        out.push({ s, i, de: mas, a: mas + v, punta: false });
        mas += v;
        ultMas = out.length - 1;
      } else {
        out.push({ s, i, de: menos, a: menos + v, punta: false });
        menos += v;
        ultMenos = out.length - 1;
      }
    });
    if (ultMas >= 0) out[ultMas]!.punta = true;
    if (ultMenos >= 0) out[ultMenos]!.punta = true;
  }
  return out;
}

/** El menor y el mayor valor que tiene que caber en el eje. */
export function extremos(tramos: readonly Tramo[]): [number, number] {
  let min = 0;
  let max = 0;
  for (const t of tramos) {
    min = Math.min(min, t.de, t.a);
    max = Math.max(max, t.de, t.a);
  }
  return [min, max];
}

/** Una barra con las dos esquinas de la punta redondeadas y la base recta. */
export function barra(
  x: number,
  y: number,
  w: number,
  h: number,
  hacia: 'arriba' | 'abajo' | 'derecha' | 'izquierda' | null,
): string {
  if (w <= 0 || h <= 0) return '';
  const largo = hacia === 'arriba' || hacia === 'abajo' ? h : w;
  const ancho = hacia === 'arriba' || hacia === 'abajo' ? w : h;
  const r = hacia === null ? 0 : Math.min(4, largo, ancho / 2);
  const [x2, y2] = [x + w, y + h];
  switch (hacia) {
    case 'arriba':
      return `M${x},${y2}V${y + r}Q${x},${y} ${x + r},${y}H${x2 - r}Q${x2},${y} ${x2},${y + r}V${y2}Z`;
    case 'abajo':
      return `M${x},${y}V${y2 - r}Q${x},${y2} ${x + r},${y2}H${x2 - r}Q${x2},${y2} ${x2},${y2 - r}V${y}Z`;
    case 'derecha':
      return `M${x},${y}H${x2 - r}Q${x2},${y} ${x2},${y + r}V${y2 - r}Q${x2},${y2} ${x2 - r},${y2}H${x}Z`;
    case 'izquierda':
      return `M${x2},${y}H${x + r}Q${x},${y} ${x},${y + r}V${y2 - r}Q${x},${y2} ${x + r},${y2}H${x2}Z`;
    default:
      return `M${x},${y}H${x2}V${y2}H${x}Z`;
  }
}

/** Una línea que se corta donde no hay dato, en vez de inventarse el tramo. */
export function linea(puntos: readonly ({ x: number; y: number } | null)[]): string {
  let d = '';
  let abierta = false;
  for (const p of puntos) {
    if (!p) {
      abierta = false;
      continue;
    }
    d += `${abierta ? 'L' : 'M'}${p.x},${p.y}`;
    abierta = true;
  }
  return d;
}

/** El relleno entre una línea y su base, por trozos seguidos. */
export function relleno(
  arriba: readonly ({ x: number; y: number } | null)[],
  abajo: readonly ({ x: number; y: number } | null)[],
): string {
  let d = '';
  let desde = 0;
  while (desde < arriba.length) {
    if (!arriba[desde]) {
      desde++;
      continue;
    }
    let hasta = desde;
    while (hasta + 1 < arriba.length && arriba[hasta + 1]) hasta++;
    const ida = arriba.slice(desde, hasta + 1);
    const vuelta = abajo.slice(desde, hasta + 1).reverse();
    d += `${linea(ida)}${linea(vuelta).replace('M', 'L')}Z`;
    desde = hasta + 1;
  }
  return d;
}

/** Las porciones de un círculo, en radianes desde arriba y en el sentido del reloj. */
export function porcionesDe(valores: readonly number[]): { de: number; a: number }[] {
  const suma = valores.reduce((a, v) => a + v, 0);
  let x = 0;
  return valores.map((v) => {
    const de = x;
    x += suma > 0 ? (v / suma) * 2 * Math.PI : 0;
    return { de, a: x };
  });
}

export function porcion(
  cx: number,
  cy: number,
  r: number,
  dentro: number,
  de: number,
  a: number,
): string {
  // Una vuelta entera no se puede dibujar con un arco: empieza y acaba en el mismo punto.
  const fin = Math.min(a, de + 2 * Math.PI - 1e-4);
  const en = (radio: number, ang: number): string =>
    `${cx + radio * Math.sin(ang)},${cy - radio * Math.cos(ang)}`;
  const largo = fin - de > Math.PI ? 1 : 0;
  if (dentro <= 0) return `M${cx},${cy}L${en(r, de)}A${r},${r} 0 ${largo} 1 ${en(r, fin)}Z`;
  return (
    `M${en(r, de)}A${r},${r} 0 ${largo} 1 ${en(r, fin)}` +
    `L${en(dentro, fin)}A${dentro},${dentro} 0 ${largo} 0 ${en(dentro, de)}Z`
  );
}

/** Dónde cae un valor en un eje vertical: lo mayor, arriba. */
export const enVertical = (v: number, e: Scale, arriba: number, abajo: number): number =>
  project(v, e.min, e.max, abajo, arriba);

/** Lo que ocupa un texto de 11 px, a ojo: sirve para reservar sitio, no para medir. */
export const anchoDeTexto = (s: string): number => s.length * 6.2;

/** Un rótulo que cabe en `px`, con puntos suspensivos si hay que cortarlo. */
export function recortar(s: string, px: number): string {
  const caben = Math.floor(px / 6.2);
  if (s.length <= caben) return s;
  return caben < 2 ? '' : `${s.slice(0, caben - 1).trimEnd()}…`;
}

/** Cada cuántas categorías se escribe un rótulo para que no se pisen. */
export function saltoDeRotulos(rotulos: readonly string[], banda: number): number {
  const largo = Math.min(90, Math.max(0, ...rotulos.map(anchoDeTexto)) + 10);
  return banda <= 0 ? 1 : Math.max(1, Math.ceil(largo / banda));
}
