/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * De qué color es lo que hay DETRÁS de una caja: una foto, una forma, el patrón, el fondo. Se mira
 * en una rejilla de puntos de la caja y, en cada uno, se pinta de abajo arriba lo que lo tapa;
 * así vale igual para un color liso que para una foto, y lo que tape a medias cuenta a medias.
 * Lo usa el comprobador de accesibilidad para saber si el texto se lee.
 *
 * Puro: los píxeles de cada imagen los da quien llama (pixeles.ts). Los casos van con los de
 * `test/vectores/diapos-accesibilidad.json`, que recorre también la app nativa
 * (`apps/fyne/diapos/fondos.go`).
 */
import { colorMedio, corregirPixel, leerCorreccion } from '@sytue/escena';
import { leerColor, luminancia } from '../accesibilidad';
import type { SlideBox } from '../types';
import { encuadre, opacidadDe, recorteDe } from './estilo';
import { giroDe } from './girar';
import { normalizeHex } from './temas';
import { esLinea, seEscribe } from './textoForma';

/** Una imagen reducida: lo que mide la de verdad y los píxeles (RGBA) de la pequeña. */
export interface Pixeles {
  nw: number;
  nh: number;
  w: number;
  h: number;
  rgba: ArrayLike<number>;
}

/** Un color y la parte de la caja que lo tiene detrás (de 0 a 1). */
export interface Parte {
  color: string;
  parte: number;
}

/** El relleno de una forma que no dice el suyo. */
const RELLENO = '#475569';
const PUNTOS = 8;
export const PAPEL = '#FFFFFF';

type Rgb = readonly [number, number, number];

/** El relleno de una forma, si lo tiene; de un degradado, su color medio. */
export const rellenoDe = (c: SlideBox): string | null =>
  c.kind === 'shape' && !esLinea(c) && c.fill !== 'transparent'
    ? (normalizeHex(colorMedio(c.fill ?? RELLENO)) ?? RELLENO)
    : null;

const rgbDe = (hex: string): Rgb => leerColor(hex) ?? [255, 255, 255];
const hexDe = (c: Rgb): string =>
  `#${c.map((v) => Math.round(v).toString(16).padStart(2, '0')).join('')}`.toUpperCase();

/** El píxel de la imagen en (u, v), de 0 a 1, con su opacidad. */
function pixel(p: Pixeles, u: number, v: number): [Rgb, number] {
  const en = (t: number, n: number): number => Math.min(Math.max(Math.floor(t * n), 0), n - 1);
  const i = 4 * (en(v, p.h) * p.w + en(u, p.w));
  return [[p.rgba[i]!, p.rgba[i + 1]!, p.rgba[i + 2]!], p.rgba[i + 3]! / 255];
}

/** Lo que pinta `c` en el punto (u, v) de su caja: un color con su opacidad, `null` si ahí no
 *  pinta nada, o `undefined` si no se sabe. `ancho` y `alto` son los de la caja, en px. */
function pinta(
  c: SlideBox,
  u: number,
  v: number,
  ancho: number,
  alto: number,
  leer: (src: string) => Pixeles | null,
): [Rgb, number] | null | undefined {
  if (u < 0 || u > 1 || v < 0 || v > 1 || esLinea(c)) return null;
  if (c.kind === 'image') {
    const p = leer(c.src ?? '');
    if (!p) return undefined;
    const e = encuadre({ w: p.nw, h: p.nh }, { w: ancho, h: alto }, recorteDe(c));
    const x = (c.flipH ? 1 - u : u) * ancho - e.ventana.x;
    const y = (c.flipV ? 1 - v : v) * alto - e.ventana.y;
    if (x < 0 || y < 0 || x > e.ventana.w || y > e.ventana.h) return null;
    const suyo = pixel(p, (x - e.imagen.x) / e.imagen.w, (y - e.imagen.y) / e.imagen.h);
    const tono = leerCorreccion(c.tone);
    return tono ? [corregirPixel(tono, ...suyo[0]), suyo[1]] : suyo;
  }
  const relleno = rellenoDe(c);
  if (relleno === null) return seEscribe(c) || c.kind === 'shape' ? null : undefined;
  if (c.shape === 'ellipse')
    return (u - 0.5) ** 2 + (v - 0.5) ** 2 <= 0.25 ? [rgbDe(relleno), 1] : null;
  return c.shape === 'rect' ? [rgbDe(relleno), 1] : undefined;
}

/** Los colores que hay detrás de `b`, del que más ocupa al que menos; ninguno si de la mitad no se
 *  sabe. `detras` son las cajas de debajo, de abajo arriba, y `alto` el de la diapositiva, en px
 *  (el ancho es 960). De varios colores se da la luz, que es lo que cuenta para leer: en 16 grises. */
export function coloresDetras(
  b: SlideBox,
  detras: readonly SlideBox[],
  fondo: { bg: string; imagen?: string | undefined },
  alto: number,
  leer: (src: string) => Pixeles | null,
): Parte[] {
  if (opacidadDe(b) < 1) return [];
  const suyo = rellenoDe(b);
  if (suyo) return [{ color: suyo, parte: 1 }];
  const ANCHO = 960;
  const foto = fondo.imagen ? leer(fondo.imagen) : null;
  const [w, h] = [(b.w / 100) * ANCHO, (b.h / 100) * alto];
  const [cx, cy] = [(b.x / 100) * ANCHO + w / 2, (b.y / 100) * alto + h / 2];
  const giro = (giroDe(b) * Math.PI) / 180;
  const puntos: Rgb[] = [];
  for (let k = 0; k < PUNTOS * PUNTOS; k++) {
    const dx = (((k % PUNTOS) + 0.5) / PUNTOS - 0.5) * w;
    const dy = ((Math.floor(k / PUNTOS) + 0.5) / PUNTOS - 0.5) * h;
    const px = cx + dx * Math.cos(giro) - dy * Math.sin(giro);
    const py = cy + dx * Math.sin(giro) + dy * Math.cos(giro);
    let color: Rgb | null = fondo.imagen && !foto ? null : rgbDe(normalizeHex(fondo.bg) ?? PAPEL);
    const encima = (p: [Rgb, number] | null | undefined, opacidad: number): void => {
      if (p === null) return;
      const a = p === undefined ? 0 : p[1] * opacidad;
      const debajo: Rgb | null = color;
      if (p !== undefined && a === 1) color = p[0];
      else if (p === undefined || debajo === null) color = null;
      else color = debajo.map((v, i) => p[0][i]! * a + v * (1 - a)) as unknown as Rgb;
    };
    if (foto) {
      const s = Math.max(ANCHO / foto.nw, alto / foto.nh); // `cover`, centrada
      const u = (px - ANCHO / 2) / (foto.nw * s) + 0.5;
      encima(pixel(foto, u, (py - alto / 2) / (foto.nh * s) + 0.5), 1);
    }
    for (const c of detras) {
      const [cw, ch] = [(c.w / 100) * ANCHO, (c.h / 100) * alto];
      if (cw <= 0 || ch <= 0) continue;
      const g = (-giroDe(c) * Math.PI) / 180;
      const x = px - (c.x / 100) * ANCHO - cw / 2;
      const y = py - (c.y / 100) * alto - ch / 2;
      const u = (x * Math.cos(g) - y * Math.sin(g)) / cw + 0.5;
      const v = (x * Math.sin(g) + y * Math.cos(g)) / ch + 0.5;
      encima(pinta(c, u, v, cw, ch, leer), opacidadDe(c));
    }
    if (color) puntos.push(color);
  }
  if (puntos.length * 2 < PUNTOS * PUNTOS) return [];
  const exactos = new Set(puntos.map(hexDe));
  const cuentas = new Map<string, number>();
  for (const p of puntos) {
    const c = exactos.size === 1 ? hexDe(p) : hexDe(gris(p));
    cuentas.set(c, (cuentas.get(c) ?? 0) + 1);
  }
  return [...cuentas]
    .map(([color, n]) => ({ color, parte: n / puntos.length }))
    .sort((x, y) => y.parte - x.parte || (x.color < y.color ? -1 : 1));
}

/** El gris con la misma luz, en 16 pasos. */
function gris(c: Rgb): Rgb {
  const l = luminancia(c.map(Math.round) as unknown as Rgb);
  const v = l <= 0.0031308 ? l * 12.92 : 1.055 * l ** (1 / 2.4) - 0.055;
  const g = Math.round(v * 15) * 17;
  return [g, g, g];
}
