/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las máscaras: en qué parte de la foto se nota una capa. Se fijan a la foto y no al recorte.
 * La misma cuenta que `render/mascaras.go`.
 */
import { aTSL, clamp01, distanciaDeTono, luminancia, suave, type RGB } from './color.js';
import { desenfocar, planoDe } from './plano.js';
import { camino } from './pintura.js';
import { esZona, type Mascara, type Trazo } from './receta.js';
import type { Transformacion } from './transformacion.js';

/** Cuánto se nota una capa en un píxel del marco, de 0 a 1; `c` es el color de antes. */
export type Alfa = (c: RGB, x: number, y: number) => number;

export function mascaraDe(k: Mascara, t: Transformacion): Alfa {
  const ax = t.ow / t.largo;
  const ay = t.oh / t.largo;
  const [a, b, c, d, e, f, g, h, i] = t.aOrigen as [
    number,
    number,
    number,
    number,
    number,
    number,
    number,
    number,
    number,
  ];
  // El punto de la foto, medido en su lado largo. En dos variables y no en una pareja: se
  // llama una vez por píxel.
  let u = 0;
  let v = 0;
  const enFoto = (x: number, y: number): void => {
    const px = x + 0.5;
    const py = y + 0.5;
    const w = (g * px + h * py + i) * t.largo;
    u = (a * px + b * py + c) / w;
    v = (d * px + e * py + f) / w;
  };
  const p = k.params ?? {};
  let donde: Alfa;
  if (k.tipo === 'lineal') {
    const x0 = p.x0! * ax;
    const y0 = p.y0! * ay;
    const dx = p.x1! * ax - x0;
    const dy = p.y1! * ay - y0;
    const largo = dx * dx + dy * dy;
    donde = (_, x, y) => {
      if (largo < 1e-12) return 1;
      enFoto(x, y);
      return 1 - suave(((u - x0) * dx + (v - y0) * dy) / largo);
    };
  } else if (k.tipo === 'radial') {
    const cx = p.x! * ax;
    const cy = p.y! * ay;
    const borde = p.difuminado!;
    const sen = Math.sin((p.angulo! * Math.PI) / 180);
    const cos = Math.cos((p.angulo! * Math.PI) / 180);
    donde = (_, x, y) => {
      enFoto(x, y);
      const du = u - cx;
      const dv = v - cy;
      const ex = (du * cos + dv * sen) / p.rx!;
      const ey = (dv * cos - du * sen) / p.ry!;
      return 1 - suave((Math.sqrt(ex * ex + ey * ey) - (1 - borde)) / (borde + 1e-6));
    };
  } else if (k.tipo === 'luces') {
    const s = p.suavidad! * 0.5 + 1e-6;
    donde = (q) => {
      const l = clamp01(luminancia(q));
      return suave((l - (p.min! - s)) / s) * suave((p.max! + s - l) / s);
    };
  } else if (k.tipo === 'color') {
    const s = p.suavidad! * 60 + 1e-6;
    donde = (q) => {
      const x = aTSL(clamp01(q[0]), clamp01(q[1]), clamp01(q[2]));
      return (
        (1 - suave((distanciaDeTono(x.h, p.tono!) - p.amplitud!) / s)) * Math.min(1, x.croma * 5)
      );
    };
  } else {
    const pincel = pincelDe(k, t.ow, t.oh);
    donde = (_, x, y) => {
      enFoto(x, y);
      return leerPincel(pincel, u, v);
    };
  }
  return k.invertida ? (q, x, y) => 1 - donde(q, x, y) : donde;
}

/** El lado largo en el que se dibujan los trazos: el mismo para la previa y el original. */
export const LADO_PINCEL = 1024;

export interface Pincel {
  w: number;
  h: number;
  pix: Uint8Array;
}

/**
 * Los trazos ya dibujados. Se guardan por su lista: mover un deslizador de una capa pintada
 * no la vuelve a pintar, y un trazo más se dibuja sobre los de antes.
 */
const dibujados = new WeakMap<readonly Trazo[], Pincel>();
let ultimo: { trazos: readonly Trazo[]; pincel: Pincel } | null = null;

const SIN_TRAZOS: readonly Trazo[] = [];

export function pincelDe(k: Mascara, ow: number, oh: number): Pincel {
  return difuminado(trazosDe(k.trazos ?? SIN_TRAZOS, ow, oh), (k.params?.difuminado ?? 0) * 0.05);
}

/** El último borde deshecho de cada uno: mover otra cosa de la capa no lo repite. */
const difuminados = new WeakMap<Pincel, { cuanto: number; hecho: Pincel }>();

/** Deshace el borde de todo lo pintado; `cuanto`, en fracción del lado largo. */
function difuminado(b: Pincel, cuanto: number): Pincel {
  if (cuanto * LADO_PINCEL < 0.05) return b;
  const antes = difuminados.get(b);
  if (antes?.cuanto === cuanto) return antes.hecho;
  const m = planoDe(b.w, b.h);
  for (let i = 0; i < b.pix.length; i += 1) m.data[4 * i] = b.pix[i]!;
  const { data } = desenfocar(m, cuanto * LADO_PINCEL);
  const hecho: Pincel = { ...b, pix: b.pix.map((_, i) => data[4 * i]!) };
  difuminados.set(b, { cuanto, hecho });
  return hecho;
}

function trazosDe(trazos: readonly Trazo[], ow: number, oh: number): Pincel {
  const largo = Math.max(ow, oh);
  const w = Math.max(1, Math.round((ow / largo) * LADO_PINCEL));
  const h = Math.max(1, Math.round((oh / largo) * LADO_PINCEL));
  const hecho = dibujados.get(trazos);
  if (hecho && hecho.w === w && hecho.h === h) return hecho;
  const base =
    ultimo?.pincel.w === w &&
    ultimo.pincel.h === h &&
    ultimo.trazos.length < trazos.length &&
    ultimo.trazos.every((x, i) => x === trazos[i])
      ? ultimo
      : null;
  const pincel: Pincel = { w, h, pix: base ? base.pincel.pix.slice() : new Uint8Array(w * h) };
  for (const x of trazos.slice(base?.trazos.length ?? 0)) dibujar(pincel, x);
  dibujados.set(trazos, pincel);
  ultimo = { trazos, pincel };
  return pincel;
}

/** Suma un trazo a lo pintado, o lo quita. */
function dibujar({ w, h, pix }: Pincel, t: Trazo): void {
  const trazo = new Uint8Array(pix.length);
  (esZona(t) ? rellenar : pasar)(trazo, w, h, t);
  for (let o = 0; o < pix.length; o += 1) {
    const a = trazo[o]!;
    if (a === 0) continue;
    if (t.borrar) pix[o] = Math.floor((pix[o]! * (255 - a)) / 255 + 0.5);
    else if (a > pix[o]!) pix[o] = a;
  }
}

/**
 * Lo de dentro de una línea cerrada, por la regla de par e impar. Cuatro líneas por píxel, y
 * en cada una lo que ocupa de verdad: el borde sale suave.
 */
function rellenar(trazo: Uint8Array, w: number, h: number, t: Trazo): void {
  const puntos = camino(t);
  const n = puntos.length / 2;
  const fila = new Float64Array(w);
  for (let y = 0; y < h; y += 1) {
    fila.fill(0);
    let hay = false;
    for (let s = 0; s < 4; s += 1) {
      const ys = y + (s + 0.5) / 4;
      const cortes: number[] = [];
      for (let i = 0; i < n; i += 1) {
        const j = (i + 1) % n;
        const y0 = puntos[2 * i + 1]! * h;
        const y1 = puntos[2 * j + 1]! * h;
        if (y0 <= ys === y1 <= ys) continue;
        const x0 = puntos[2 * i]! * w;
        cortes.push(x0 + ((ys - y0) * (puntos[2 * j]! * w - x0)) / (y1 - y0));
      }
      cortes.sort((a, b) => a - b);
      for (let i = 0; i + 1 < cortes.length; i += 2) {
        const de = Math.max(cortes[i]!, 0);
        const a = Math.min(cortes[i + 1]!, w);
        for (let x = Math.floor(de); x < a; x += 1) {
          fila[x]! += (Math.min(a, x + 1) - Math.max(de, x)) / 4;
          hay = true;
        }
      }
    }
    if (!hay) continue;
    for (let x = 0; x < w; x += 1) trazo[y * w + x] = Math.floor(clamp01(fila[x]!) * 255 + 0.5);
  }
}

/** Una banda de su radio alrededor de sus puntos, y no una tira de sellos. */
function pasar(trazo: Uint8Array, w: number, h: number, t: Trazo): void {
  const r = Math.max(t.radio * LADO_PINCEL, 0.5);
  const duro = r * t.dureza;
  const puntos = camino(t);
  const n = puntos.length / 2;
  for (let i = 0; i < Math.max(1, n - 1); i += 1) {
    const j = Math.min(i + 1, n - 1);
    const x0 = puntos[2 * i]! * w;
    const y0 = puntos[2 * i + 1]! * h;
    const x1 = puntos[2 * j]! * w;
    const y1 = puntos[2 * j + 1]! * h;
    const dx = x1 - x0;
    const dy = y1 - y0;
    const largo2 = dx * dx + dy * dy;
    const yFin = Math.min(h, Math.ceil(Math.max(y0, y1) + r));
    const xFin = Math.min(w, Math.ceil(Math.max(x0, x1) + r));
    for (let y = Math.max(0, Math.floor(Math.min(y0, y1) - r)); y < yFin; y += 1) {
      for (let x = Math.max(0, Math.floor(Math.min(x0, x1) - r)); x < xFin; x += 1) {
        const px = x + 0.5 - x0;
        const py = y + 0.5 - y0;
        const s = largo2 > 0 ? clamp01((px * dx + py * dy) / largo2) : 0;
        const ex = px - s * dx;
        const ey = py - s * dy;
        const d = Math.sqrt(ex * ex + ey * ey);
        if (d >= r) continue;
        const a = d > duro ? 1 - suave((d - duro) / (r - duro)) : 1;
        const v = Math.floor(a * 255 + 0.5);
        const o = y * w + x;
        if (v > trazo[o]!) trazo[o] = v;
      }
    }
  }
}

/** Los trazos en un punto de la foto, medido en su lado largo. */
export function leerPincel({ w, h, pix }: Pincel, u: number, v: number): number {
  const x = Math.min(Math.max(u * LADO_PINCEL - 0.5, 0), w - 1);
  const y = Math.min(Math.max(v * LADO_PINCEL - 0.5, 0), h - 1);
  const x0 = Math.floor(x);
  const y0 = Math.floor(y);
  const x1 = Math.min(x0 + 1, w - 1);
  const y1 = Math.min(y0 + 1, h - 1);
  const fx = x - x0;
  const fy = y - y0;
  const p00 = pix[y0 * w + x0]!;
  const p01 = pix[y1 * w + x0]!;
  const arriba = p00 + (pix[y0 * w + x1]! - p00) * fx;
  const abajo = p01 + (pix[y1 * w + x1]! - p01) * fx;
  return (arriba + (abajo - arriba) * fy) / 255;
}
