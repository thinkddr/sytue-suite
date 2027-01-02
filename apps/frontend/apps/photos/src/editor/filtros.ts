/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los filtros que hacen una foto nueva mirando la de alrededor, y las cuentas largas de
 * color. Las mismas que `render/filtros.go`.
 */
import { a8, clamp01, luminancia, suave, type RGB } from './color.js';
import { barrer, bilineal, desenfocar, planoDe, type Plano } from './plano.js';
import { LADO_TABLA, coloresDe, type Paso } from './receta.js';

/** Las líneas con las que se rellena el disco del desenfoque de lente. */
const CUERDAS = 17;

/**
 * El desenfoque de un objetivo abierto: la media de un disco, y no de una campana, así que un
 * punto de luz se abre en un círculo. `brillo` hace que las luces pesen más que lo demás.
 */
export function enfocarLejos(foto: Plano, radio: number, brillo: number): Plano {
  if (radio < 0.5) return foto;
  // Entre cuerda y cuerda hay varios píxeles: sin esto, un punto de luz saldría a rayas.
  const src = desenfocar(foto, Math.max(0, radio / CUERDAS - 0.5));
  const { width: w, height: h } = src;
  const dst = planoDe(w, h);
  const linea = new Float64Array(4 * w);
  const suma = new Float64Array(4 * (w + 1));
  const total = new Float64Array(4 * w);
  // La suma de la fila hasta `x`, que puede caer dentro de un píxel o fuera.
  const hasta = (x: number, c: number): number => {
    if (x <= 0) return x * linea[c]!;
    if (x >= w) return suma[4 * w + c]! + (x - w) * linea[4 * (w - 1) + c]!;
    const i = Math.floor(x);
    return suma[4 * i + c]! + (x - i) * linea[4 * i + c]!;
  };
  const px: RGB = [0, 0, 0];
  for (let y = 0; y < h; y += 1) {
    total.fill(0);
    for (let k = 0; k < CUERDAS; k += 1) {
      const dy = radio * ((2 * (k + 0.5)) / CUERDAS - 1);
      const ancho = Math.sqrt(radio * radio - dy * dy);
      const fila = 4 * w * Math.min(h - 1, Math.max(0, Math.floor(y + dy + 0.5)));
      for (let x = 0; x < w; x += 1) {
        px[0] = src.data[fila + 4 * x]!;
        px[1] = src.data[fila + 4 * x + 1]!;
        px[2] = src.data[fila + 4 * x + 2]!;
        const peso = 1 + 15 * brillo * suave((luminancia(px) / 255 - 0.7) / 0.3);
        linea[4 * x] = px[0] * peso;
        linea[4 * x + 1] = px[1] * peso;
        linea[4 * x + 2] = px[2] * peso;
        linea[4 * x + 3] = peso;
        for (let c = 0; c < 4; c += 1) suma[4 * x + 4 + c] = suma[4 * x + c]! + linea[4 * x + c]!;
      }
      for (let x = 0; x < w; x += 1) {
        for (let c = 0; c < 4; c += 1) {
          total[4 * x + c]! += hasta(x + 0.5 + ancho, c) - hasta(x + 0.5 - ancho, c);
        }
      }
    }
    const o = 4 * w * y;
    for (let x = 0; x < w; x += 1) {
      const peso = total[4 * x + 3]!;
      dst.data[o + 4 * x] = Math.floor(total[4 * x]! / peso + 0.5);
      dst.data[o + 4 * x + 1] = Math.floor(total[4 * x + 1]! / peso + 0.5);
      dst.data[o + 4 * x + 2] = Math.floor(total[4 * x + 2]! / peso + 0.5);
      dst.data[o + 4 * x + 3] = src.data[o + 4 * x + 3]!;
    }
  }
  return dst;
}

/**
 * El desenfoque de una cámara que se acerca (modo 0) o que gira (1) alrededor de un punto del
 * marco.
 */
export function girarOAcercar(
  src: Plano,
  modo: number,
  cantidad: number,
  x: number,
  y: number,
): Plano {
  const { width: w, height: h } = src;
  const cx = x * w;
  const cy = y * h;
  // Lo más lejos del centro es donde más se mueve, y manda en cuántas pasadas hacen falta.
  const lejos = Math.hypot(Math.max(cx, w - cx), Math.max(cy, h - cy));
  const u = cx - 0.5;
  const v = cy - 0.5;
  return barrer(src, cantidad * 0.4 * lejos, (d) => {
    if (modo === 0) {
      const k = Math.exp(d / lejos);
      return [k, 0, u - u * k, 0, k, v - v * k];
    }
    const sen = Math.sin(d / lejos);
    const cos = Math.cos(d / lejos);
    return [cos, -sen, u - u * cos + v * sen, sen, cos, v - u * sen - v * cos];
  });
}

/** La luminancia entre píxeles, de 0 a 1. */
function luzDe(src: Plano): (x: number, y: number) => number {
  const m = [0, 0, 0, 0] as [number, number, number, number];
  return (x, y) => {
    bilineal(src, x, y, m);
    return (0.2126 * m[0] + 0.7152 * m[1] + 0.0722 * m[2]) / 255;
  };
}

/** Una foto gris con lo que valga cada píxel, de 0 a 1. */
function enGris(src: Plano, valor: (x: number, y: number) => number): Plano {
  const dst = planoDe(src.width, src.height);
  let o = 0;
  for (let y = 0; y < src.height; y += 1) {
    for (let x = 0; x < src.width; x += 1, o += 4) {
      const v = a8(valor(x, y));
      dst.data[o] = v;
      dst.data[o + 1] = v;
      dst.data[o + 2] = v;
      dst.data[o + 3] = src.data[o + 3]!;
    }
  }
  return dst;
}

/** El relieve: gris donde no cambia la luz, y claro u oscuro según hacia dónde. */
export function repujar(src: Plano, lejos: number, angulo: number, cantidad: number): Plano {
  const dx = lejos * Math.cos((angulo * Math.PI) / 180);
  const dy = lejos * Math.sin((angulo * Math.PI) / 180);
  const luz = luzDe(src);
  return enGris(src, (x, y) => 0.5 + cantidad * (luz(x + dx, y + dy) - luz(x - dx, y - dy)));
}

/** Deja en claro donde la luz cambia deprisa (Sobel). */
export function contornos(src: Plano, lejos: number, cantidad: number): Plano {
  const luz = luzDe(src);
  return enGris(src, (x, y) => {
    const en = (i: number, j: number) => luz(x + i * lejos, y + j * lejos);
    const a = en(-1, -1);
    const b = en(1, -1);
    const c = en(-1, 1);
    const d = en(1, 1);
    const gx = b + 2 * en(1, 0) + d - a - 2 * en(-1, 0) - c;
    const gy = c + 2 * en(0, 1) + d - a - 2 * en(0, -1) - b;
    return (Math.sqrt(gx * gx + gy * gy) / 4) * cantidad;
  });
}

/** Tuerce (0), abomba (1) u ondula (2) lo que hay alrededor de un punto del marco. */
export function deformar(
  src: Plano,
  modo: number,
  x: number,
  y: number,
  radio: number,
  cantidad: number,
): Plano {
  const { width: w, height: h } = src;
  const cx = x * w;
  const cy = y * h;
  const dst = planoDe(w, h);
  const e = cantidad < 0 ? cantidad * 0.7 : cantidad;
  let o = 0;
  for (let j = 0; j < h; j += 1) {
    for (let i = 0; i < w; i += 1, o += 4) {
      let dx = i + 0.5 - cx;
      let dy = j + 0.5 - cy;
      const d = Math.sqrt(dx * dx + dy * dy) / radio;
      if (modo === 2 || (modo === 1 && d < 1)) {
        const k =
          modo === 2
            ? 1 + (0.25 * cantidad * Math.sin(2 * Math.PI * d)) / Math.max(d, 1e-6)
            : Math.max(d, 1e-6) ** e;
        dx *= k;
        dy *= k;
      } else if (d < 1) {
        const giro = 2 * Math.PI * cantidad * (1 - d) * (1 - d);
        const sen = Math.sin(giro);
        const cos = Math.cos(giro);
        [dx, dy] = [dx * cos - dy * sen, dx * sen + dy * cos];
      }
      bilineal(src, cx + dx - 0.5, cy + dy - 0.5, dst.data, o);
    }
  }
  return dst;
}

/**
 * Cuánto le toca a un color el cambio de una gama: los seis tonos, los blancos, los grises y
 * los negros.
 */
export function tintaDe(c: Readonly<RGB>, gama: number): number {
  const hi = Math.max(c[0], c[1], c[2]);
  const lo = Math.min(c[0], c[1], c[2]);
  const medio = c[0] + c[1] + c[2] - hi - lo;
  if (gama === 6) return Math.max(0, lo - 0.5) * 2;
  if (gama === 7) return Math.max(0, 1 - Math.abs(hi - 0.5) - Math.abs(lo - 0.5));
  if (gama === 8) return Math.max(0, 0.5 - hi) * 2;
  // Rojos, verdes y azules: el canal que manda. Amarillos, cianes y magentas: el que falta.
  if (gama % 2 === 0) return c[gama / 2] === hi ? hi - medio : 0;
  return c[[2, 0, 1][(gama - 1) / 2]!] === lo ? medio - lo : 0;
}

/** Lee un LUT entre sus nudos. */
export function tablaDeColor(p: Paso): (c: RGB) => void {
  const n = LADO_TABLA;
  const t = coloresDe(p);
  if (!t) return () => undefined;
  return (c) => {
    const r = clamp01(c[0]) * (n - 1);
    const g = clamp01(c[1]) * (n - 1);
    const b = clamp01(c[2]) * (n - 1);
    const i = Math.min(Math.floor(r), n - 2);
    const j = Math.min(Math.floor(g), n - 2);
    const k = Math.min(Math.floor(b), n - 2);
    const fr = r - i;
    const fg = g - j;
    const fb = b - k;
    c[0] = 0;
    c[1] = 0;
    c[2] = 0;
    for (let v = 0; v < 8; v += 1) {
      const x = v & 1;
      const y = (v >> 1) & 1;
      const z = v >> 2;
      const peso = ((x ? fr : 1 - fr) * (y ? fg : 1 - fg) * (z ? fb : 1 - fb)) / 255;
      const o = 3 * (((k + z) * n + j + y) * n + i + x);
      c[0] += peso * t[o]!;
      c[1] += peso * t[o + 1]!;
      c[2] += peso * t[o + 2]!;
    }
  };
}

/** El degradado que se pone encima: en qué punto de él cae cada píxel. */
export function rampaDe(
  q: Record<string, number>,
  w: number,
  h: number,
): (x: number, y: number) => number {
  const sen = Math.sin((q.angulo! * Math.PI) / 180);
  const cos = Math.cos((q.angulo! * Math.PI) / 180);
  const medio = (Math.abs(cos) * w + Math.abs(sen) * h) / 2;
  const lejos = Math.hypot(w, h) / 2;
  const resta = q.fin! - q.inicio!;
  const largo = Math.abs(resta) < 1e-4 ? 1e-4 : resta;
  return (x, y) => {
    const dx = x + 0.5 - w / 2;
    const dy = y + 0.5 - h / 2;
    const s =
      q.modo === 0 ? (dx * cos + dy * sen) / medio / 2 + 0.5 : Math.sqrt(dx * dx + dy * dy) / lejos;
    return clamp01((s - q.inicio!) / largo);
  };
}
