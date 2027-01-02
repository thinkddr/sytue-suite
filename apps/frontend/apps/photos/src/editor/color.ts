/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las cuentas de color del editor y los modos de fusión, iguales que en `render/capas.go` y
 * `render/mezclas.go`. Los píxeles van en 0..1 y se cambian EN SU SITIO: una foto de la
 * previa son tres millones, y crear una terna por paso y píxel se nota.
 */
import type { Mezcla, Paso } from './receta.js';

export type RGB = [number, number, number];

/** Luminancia Rec.709: lo que la vista percibe como «cuánta luz hay». */
export const luminancia = (c: Readonly<RGB>): number =>
  0.2126 * c[0] + 0.7152 * c[1] + 0.0722 * c[2];

export const clamp01 = (x: number): number => (x < 0 ? 0 : x > 1 ? 1 : x);

/** El escalón suave de 0 a 1. */
export function suave(x: number): number {
  const t = x < 0 ? 0 : x > 1 ? 1 : x;
  return t * t * (3 - 2 * t);
}

/** A 8 bits, recortando. */
export const a8 = (v: number): number => (v <= 0 ? 0 : v >= 1 ? 255 : Math.floor(v * 255 + 0.5));

export function escalar(c: RGB, k: number): void {
  c[0] *= k;
  c[1] *= k;
  c[2] *= k;
}
export function sumarA(c: RGB, d: number): void {
  c[0] += d;
  c[1] += d;
  c[2] += d;
}
export function saturar(c: RGB, k: number): void {
  const l = luminancia(c);
  c[0] = l + (c[0] - l) * k;
  c[1] = l + (c[1] - l) * k;
  c[2] = l + (c[2] - l) * k;
}
export function recortar(c: RGB): void {
  c[0] = clamp01(c[0]);
  c[1] = clamp01(c[1]);
  c[2] = clamp01(c[2]);
}
/** De la luminancia l a la m sin cambiar el tono; el 0,02, para no disparar los negros. */
export const aLuminancia = (c: RGB, l: number, m: number): void =>
  escalar(c, (m + 0.02) / (l + 0.02));

/** Tono (0..360), saturación, luminosidad y croma. Devuelve siempre el MISMO objeto. */
const tsl = { h: 0, s: 0, l: 0, croma: 0 };
export function aTSL(r: number, g: number, b: number): typeof tsl {
  const hi = Math.max(r, g, b);
  const lo = Math.min(r, g, b);
  const croma = hi - lo;
  tsl.l = (hi + lo) / 2;
  tsl.croma = croma;
  tsl.h = 0;
  tsl.s = 0;
  if (croma <= 0) return tsl;
  tsl.s = Math.min(1, croma / (1 - Math.abs(2 * tsl.l - 1)));
  let h: number;
  if (hi === r) {
    h = (g - b) / croma;
    if (h < 0) h += 6;
  } else if (hi === g) h = (b - r) / croma + 2;
  else h = (r - g) / croma + 4;
  tsl.h = h * 60;
  return tsl;
}

export function deTSL(c: RGB, h: number, s: number, l: number): void {
  const t = (((h % 360) + 360) % 360) / 30;
  const a = s * Math.min(l, 1 - l);
  const f = (n: number): number => {
    const k = (n + t) % 12;
    return l - a * Math.max(-1, Math.min(k - 3, 9 - k, 1));
  };
  c[0] = f(0);
  c[1] = f(8);
  c[2] = f(4);
}

export function distanciaDeTono(a: number, b: number): number {
  const d = Math.abs(a - b) % 360;
  return Math.min(d, 360 - d);
}

/** Un tono sin luminancia: sumarlo colorea sin aclarar ni oscurecer. */
export function matiz(tono: number, cuanto: number): RGB {
  const c: RGB = [0, 0, 0];
  deTSL(c, tono, 1, 0.5);
  const l = luminancia(c);
  return [(c[0] - l) * cuanto, (c[1] - l) * cuanto, (c[2] - l) * cuanto];
}

/** Ruido suave en -1..1, igual en todas las máquinas: sale de los bits de la celda. */
export function ruidoEn(x: number, y: number): number {
  const x0 = Math.floor(x);
  const y0 = Math.floor(y);
  const fx = x - x0;
  const fy = y - y0;
  const en = (i: number, j: number): number => {
    let h = (Math.imul(i, 374761393) + Math.imul(j, 668265263)) | 0;
    h = Math.imul(h ^ (h >>> 13), 1274126177);
    return ((h ^ (h >>> 16)) >>> 0) / 4294967295;
  };
  const a = en(x0, y0);
  const b = en(x0, y0 + 1);
  const arriba = a + (en(x0 + 1, y0) - a) * fx;
  const abajo = b + (en(x0 + 1, y0 + 1) - b) * fx;
  return (arriba + (abajo - arriba) * fy) * 2 - 1;
}

// ── Modos de fusión ────────────────────────────────────────────────────────

const fuerte = (a: number, b: number): number => (b <= 0.5 ? 2 * a * b : 1 - 2 * (1 - a) * (1 - b));

const esquivar = (a: number, b: number): number =>
  a <= 0 ? 0 : b >= 1 ? 1 : Math.min(1, a / (1 - b));
const quemar = (a: number, b: number): number =>
  a >= 1 ? 1 : b <= 0 ? 0 : 1 - Math.min(1, (1 - a) / b);
const reflejar = (a: number, b: number): number => (b >= 1 ? 1 : Math.min(1, (a * a) / (1 - b)));

/** Los que miran cada canal por su lado. `a`, lo que había; `b`, lo que pone la capa. */
const CANAL: Partial<Record<Mezcla, (a: number, b: number) => number>> = {
  multiplicar: (a, b) => a * b,
  trama: (a, b) => 1 - (1 - a) * (1 - b),
  superponer: (a, b) => fuerte(b, a),
  luzfuerte: fuerte,
  luzsuave: (a, b) => {
    if (b <= 0.5) return a - (1 - 2 * b) * a * (1 - a);
    const d = a <= 0.25 ? ((16 * a - 12) * a + 4) * a : Math.sqrt(a);
    return a + (2 * b - 1) * (d - a);
  },
  luzlineal: (a, b) => clamp01(a + 2 * b - 1),
  sobreexponer: esquivar,
  subexponer: quemar,
  oscurecer: Math.min,
  aclarar: Math.max,
  diferencia: (a, b) => Math.abs(a - b),
  exclusion: (a, b) => a + b - 2 * a * b,
  sumar: (a, b) => Math.min(1, a + b),
  restar: (a, b) => Math.max(0, a - b),
  quemalineal: (a, b) => Math.max(0, a + b - 1),
  luzviva: (a, b) => (b <= 0.5 ? quemar(a, 2 * b) : esquivar(a, 2 * b - 1)),
  luzfocal: (a, b) => (b <= 0.5 ? Math.min(a, 2 * b) : Math.max(a, 2 * b - 1)),
  mezcladura: (a, b) => (a + b >= 1 ? 1 : 0),
  dividir: (a, b) => Math.min(1, a / Math.max(b, 1 / 255)),
  media: (a, b) => (a + b) / 2,
  negacion: (a, b) => 1 - Math.abs(1 - a - b),
  reflejo: reflejar,
  brillo: (a, b) => reflejar(b, a),
  contranegado: (a, b) =>
    b <= 0.5 ? clamp01(1 - a - 2 * b * (1 - 2 * a)) : a + (2 * b - 1) * (1 - 2 * a),
};

/** Los que miran el color entero. */
const COLOR_ENTERO: Partial<Record<Mezcla, (a: RGB, b: RGB) => Readonly<RGB>>> = {
  tono: (a, b) => conLum(conSat(b, satDe(a)), luminancia(a)),
  saturacion: (a, b) => conLum(conSat(a, satDe(b)), luminancia(a)),
  color: (a, b) => conLum(b, luminancia(a)),
  luminosidad: (a, b) => conLum(a, luminancia(b)),
  colormasoscuro: (a, b) => (luminancia(a) <= luminancia(b) ? a : b),
  colormasclaro: (a, b) => (luminancia(a) >= luminancia(b) ? a : b),
};

const satDe = (c: Readonly<RGB>): number => Math.max(...c) - Math.min(...c);

function conLum(c: Readonly<RGB>, meta: number): RGB {
  const x: RGB = [c[0], c[1], c[2]];
  sumarA(x, meta - luminancia(x));
  const l = luminancia(x);
  const lo = Math.min(...x);
  const hi = Math.max(...x);
  for (let i = 0; i < 3; i += 1) {
    if (lo < 0) x[i] = l + ((x[i]! - l) * l) / (l - lo + 1e-9);
    if (hi > 1) x[i] = l + ((x[i]! - l) * (1 - l)) / (hi - l + 1e-9);
  }
  return x;
}

function conSat(c: Readonly<RGB>, s: number): RGB {
  const lo = Math.min(...c);
  const croma = satDe(c);
  if (croma <= 0) return [0, 0, 0];
  return [((c[0] - lo) / croma) * s, ((c[1] - lo) / croma) * s, ((c[2] - lo) / croma) * s];
}

/**
 * Deja en `b` la mezcla de `b` sobre `a`; los dos, ya en 0..1. `null`: la normal, y la que
 * este motor no hace (`alcance.ts`).
 */
export function mezclaDe(modo: Paso['mezcla']): ((a: RGB, b: RGB) => void) | null {
  if (!modo || modo === 'normal') return null;
  const f = CANAL[modo];
  if (f) {
    return (a, b) => {
      b[0] = f(a[0], b[0]);
      b[1] = f(a[1], b[1]);
      b[2] = f(a[2], b[2]);
    };
  }
  const g = COLOR_ENTERO[modo];
  if (!g) return null;
  return (a, b) => {
    [b[0], b[1], b[2]] = g(a, b);
  };
}
