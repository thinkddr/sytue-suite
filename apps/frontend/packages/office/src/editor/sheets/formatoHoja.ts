/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El FORMATO de varias celdas a la vez: los bordes lado a lado, los estilos de celda con
 * nombre, copiar el formato de un sitio a otro (la brocha y «pegar solo el formato») y lo
 * que crece una fila al girar el texto. Puro: cada cosa dice qué le toca a cada celda y el
 * lienzo lo escribe en una sola operación. La app nativa hace lo mismo
 * (`apps/fyne/calcus/formato_hoja.go`), con los mismos vectores
 * (`test/vectores/calcus-funciones.json`).
 */
import type { BorderStroke, CellBorder, CellStyle } from '../types';
import { mergeCellStyle, type RangeRect } from './format';

/* ---------- Bordes por lado ---------- */

/** Qué líneas del rango: todas, el contorno, las de dentro, un lado, las horizontales o
 *  verticales de dentro, o ninguna. */
export const LADOS_BORDE = ['all', 'outer', 'inner', 't', 'b', 'l', 'r', 'h', 'v', 'none'] as const;
export type LadosBorde = (typeof LADOS_BORDE)[number];

export interface OrdenBorde {
  side: LadosBorde;
  /** #RRGGBB; ausente = el del tema. */
  color?: string;
  /** Ausente = línea fina. */
  stroke?: BorderStroke;
}

const TRAZOS: readonly unknown[] = ['medium', 'thick', 'dashed', 'dotted', 'double'];

export function saneaBorde(v: unknown): OrdenBorde | null {
  if (typeof v !== 'object' || v === null) return null;
  const o = v as Partial<OrdenBorde>;
  if (!(LADOS_BORDE as readonly unknown[]).includes(o.side)) return null;
  const out: OrdenBorde = { side: o.side! };
  if (typeof o.color === 'string' && /^#[0-9A-Fa-f]{6}$/.test(o.color)) out.color = o.color;
  if (TRAZOS.includes(o.stroke)) out.stroke = o.stroke!;
  return out;
}

/**
 * El borde de la celda (c, r) del rango tras la orden: los lados que toca se cambian enteros
 * (trazo y color) y los demás se quedan como estaban. null = sin borde.
 */
export function fundirBorde(
  previo: CellBorder | undefined,
  o: OrdenBorde,
  c: number,
  r: number,
  rc: RangeRect,
): CellBorder | null {
  if (o.side === 'none') return null;
  const s = o.side;
  const arriba = r === rc.r1;
  const abajo = r === rc.r2;
  const izq = c === rc.c1;
  const der = c === rc.c2;
  const contorno = s === 'all' || s === 'outer';
  const horizontales = s === 'all' || s === 'inner' || s === 'h';
  const verticales = s === 'all' || s === 'inner' || s === 'v';
  const toca = {
    t: arriba ? contorno || s === 't' : horizontales,
    b: abajo ? contorno || s === 'b' : horizontales,
    l: izq ? contorno || s === 'l' : verticales,
    r: der ? contorno || s === 'r' : verticales,
  };
  const out: CellBorder = { ...previo };
  for (const lado of ['t', 'r', 'b', 'l'] as const) {
    if (!toca[lado]) continue;
    out[lado] = true;
    delete out[`${lado}c`];
    delete out[`${lado}s`];
    if (o.color) out[`${lado}c`] = o.color;
    if (o.stroke) out[`${lado}s`] = o.stroke;
  }
  return Object.keys(out).length > 0 ? out : null;
}

/* ---------- Estilos de celda ---------- */

export const ESTILOS_CELDA = [
  'normal',
  'good',
  'bad',
  'neutral',
  'title',
  'total',
  'input',
] as const;
export type EstiloCelda = (typeof ESTILOS_CELDA)[number];

export const esEstiloCelda = (v: unknown): v is EstiloCelda =>
  (ESTILOS_CELDA as readonly unknown[]).includes(v);

/** Lo que pone cada uno. Bueno, malo y neutral llevan además un borde izquierdo distinto
 *  (grueso, doble y a trazos): el color no puede ser lo único que los distinga. */
export const DEFINICION_ESTILO: Record<EstiloCelda, { b: boolean; style: CellStyle }> = {
  normal: { b: false, style: {} },
  good: {
    b: false,
    style: { fill: '#DCFCE7', color: '#166534', border: { l: true, ls: 'medium', lc: '#166534' } },
  },
  bad: {
    b: false,
    style: { fill: '#FEE2E2', color: '#991B1B', border: { l: true, ls: 'double', lc: '#991B1B' } },
  },
  neutral: {
    b: false,
    style: { fill: '#FEF3C7', color: '#92400E', border: { l: true, ls: 'dashed', lc: '#92400E' } },
  },
  title: { b: true, style: { size: 14, border: { b: true, bs: 'medium' } } },
  total: { b: true, style: { border: { t: true, b: true, bs: 'double' } } },
  input: {
    b: false,
    style: {
      fill: '#FFEDD5',
      color: '#0A0A0A',
      border: { t: true, r: true, b: true, l: true },
    },
  },
};

/** El estilo de una celda al ponerle uno con nombre: cambia la letra, los colores y los
 *  bordes; conserva la alineación, el ajuste, el giro y la protección. */
export function conEstiloDeCelda(previo: CellStyle | undefined, e: EstiloCelda): CellStyle | null {
  return mergeCellStyle(previo, {
    font: null,
    size: null,
    color: null,
    fill: null,
    u: null,
    s: null,
    border: null,
    ...DEFINICION_ESTILO[e].style,
  });
}

/* ---------- Copiar formato ---------- */

/** El estilo que deja la brocha: el de origen, con la protección de la celda de destino. */
export function estiloCopiado(
  origen: CellStyle | undefined,
  destino: CellStyle | undefined,
): CellStyle | null {
  return mergeCellStyle(origen, { locked: destino?.locked, hidden: destino?.hidden });
}

/**
 * Dónde cae el formato de un origen de `ancho` × `alto`: si se eligió una sola celda, del
 * tamaño del origen; si no, el rango elegido, repitiendo el origen en mosaico.
 */
export function destinoDeFormato(rc: RangeRect, ancho: number, alto: number): RangeRect {
  const una = rc.c1 === rc.c2 && rc.r1 === rc.r2;
  return una ? { ...rc, c2: rc.c1 + ancho - 1, r2: rc.r1 + alto - 1 } : rc;
}

/* ---------- Giro ---------- */

/** Alto que pide un texto de `ancho` × `alto` px girado `grados`. */
export function altoGirado(ancho: number, alto: number, grados: number): number {
  const a = (Math.abs(grados) * Math.PI) / 180;
  return Math.ceil(Math.sin(a) * ancho + Math.cos(a) * alto);
}
