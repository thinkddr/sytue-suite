/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La varita: de un toque en la foto a la zona de color parecido, como la línea que la rodea y
 * no como píxeles, para que valga igual en la previa y en el original. Fyne hace la misma
 * cuenta en `apps/nucleo/photos/zona`, con los casos de su `testdata/varita.json`.
 */
import type { Plano } from './plano.js';
import { redondeado, simplificada, type Punto } from './pincelada.js';
import type { Trazo } from './receta.js';

/** Lo que puede gastar una varita de los puntos de la receta. */
const MAX_PUNTOS = 400;
/** Un hueco o una mota menor que esto, en píxeles, es ruido de la foto y no se rodea. */
const MOTA = 24;

/**
 * La zona que se parece al color de `donde` (en fracciones de la foto): la que está unida a
 * él o, sin `unida`, toda la foto. `tolerancia`, en 0..1. `null` si no queda ninguna.
 */
export function zonaParecida(
  foto: Plano,
  donde: Punto,
  tolerancia: number,
  unida: boolean,
): Trazo | null {
  const { width: w, height: h } = foto;
  const x = Math.min(w - 1, Math.max(0, Math.floor(donde[0] * w)));
  const y = Math.min(h - 1, Math.max(0, Math.floor(donde[1] * h)));
  const dentro = parecidos(foto, x, y, tolerancia * 255);
  if (unida) soloUnidos(dentro, w, h, y * w + x);
  const lineas = contornosDe(alisada(dentro, w, h), w, h);
  if (lineas.length === 0) return null;
  for (let fino = 0.75; ; fino *= 1.5) {
    const puntos = unaSola(lineas.map((l) => simplificada([...l, l[0]!], fino).slice(0, -1)));
    if (puntos.length > MAX_PUNTOS) continue;
    if (puntos.length < 3) return null;
    return {
      radio: 0,
      dureza: 0,
      puntos: puntos.flatMap(([px, py]) => [redondeado(px / w), redondeado(py / h)]),
    };
  }
}

/**
 * Los píxeles que se separan de la media de alrededor de (x, y) menos de `lejos`. De lo que se
 * transparenta cuenta lo que se ve: el color por lo que tapa, y lo que tapa.
 */
function parecidos({ width: w, height: h, data }: Plano, x: number, y: number, lejos: number) {
  const en = (o: number, c: number) => (c < 3 ? (data[o + c]! * data[o + 3]!) / 255 : data[o + 3]!);
  const media = [0, 0, 0, 0];
  let n = 0;
  for (let j = Math.max(0, y - 1); j <= Math.min(h - 1, y + 1); j += 1) {
    for (let i = Math.max(0, x - 1); i <= Math.min(w - 1, x + 1); i += 1, n += 1) {
      for (let c = 0; c < 4; c += 1) media[c]! += en(4 * (j * w + i), c);
    }
  }
  const dentro = new Uint8Array(w * h);
  for (let k = 0; k < dentro.length; k += 1) {
    dentro[k] = media.every((v, c) => Math.abs(en(4 * k, c) - v / n) <= lejos) ? 1 : 0;
  }
  dentro[y * w + x] = 1;
  return dentro;
}

/** Deja solo los que se alcanzan desde `inicio` sin salir de la zona. */
function soloUnidos(dentro: Uint8Array, w: number, h: number, inicio: number): void {
  const cola = [inicio];
  dentro[inicio] = 2;
  for (let k = cola.pop(); k !== undefined; k = cola.pop()) {
    const x = k % w;
    const vecinos = [x > 0 ? k - 1 : -1, x < w - 1 ? k + 1 : -1, k - w, k + w < w * h ? k + w : -1];
    for (const v of vecinos) {
      if (v < 0 || dentro[v] !== 1) continue;
      dentro[v] = 2;
      cola.push(v);
    }
  }
  for (let k = 0; k < dentro.length; k += 1) dentro[k] = dentro[k] === 2 ? 1 : 0;
}

/**
 * Cada píxel, lo que sea la mayoría de los nueve de alrededor: el grano de la foto deja el
 * borde a mordiscos, y rodearlos se comería los puntos de la receta.
 */
function alisada(dentro: Uint8Array, w: number, h: number): Uint8Array {
  const lisa = new Uint8Array(dentro.length);
  for (let y = 0; y < h; y += 1) {
    for (let x = 0; x < w; x += 1) {
      let n = 0;
      let total = 0;
      for (let j = Math.max(0, y - 1); j <= Math.min(h - 1, y + 1); j += 1) {
        for (let i = Math.max(0, x - 1); i <= Math.min(w - 1, x + 1); i += 1, total += 1) {
          n += dentro[j * w + i]!;
        }
      }
      lisa[y * w + x] = 2 * n > total ? 1 : 0;
    }
  }
  return lisa;
}

/** Hacia dónde va cada lado, en el sentido del reloj: este, sur, oeste y norte. */
const LADOS = [
  [1, 0],
  [0, 1],
  [-1, 0],
  [0, -1],
] as const;

/**
 * Las líneas que separan lo de dentro de lo de fuera, huecos incluidos, por las esquinas de
 * los píxeles y de mayor a menor.
 */
function contornosDe(dentro: Uint8Array, w: number, h: number): Punto[][] {
  const en = (x: number, y: number) =>
    x >= 0 && y >= 0 && x < w && y < h && dentro[y * w + x] === 1;
  // De cada esquina, un bit por cada lado que sale de ella, con lo de dentro a su derecha.
  const ancho = w + 1;
  const salen = new Uint8Array(ancho * (h + 1));
  for (let y = 0; y < h; y += 1) {
    for (let x = 0; x < w; x += 1) {
      if (!en(x, y)) continue;
      const k = y * ancho + x;
      if (!en(x, y - 1)) salen[k]! |= 1;
      if (!en(x + 1, y)) salen[k + 1]! |= 2;
      if (!en(x, y + 1)) salen[k + ancho + 1]! |= 4;
      if (!en(x - 1, y)) salen[k + ancho]! |= 8;
    }
  }
  const lineas: { puntos: Punto[]; area: number }[] = [];
  for (let k = 0; k < salen.length; k += 1) {
    while (salen[k] !== 0) {
      const puntos: Punto[] = [];
      let area = 0;
      let x = k % ancho;
      let y = Math.floor(k / ancho);
      let hacia = -1;
      do {
        const bits = salen[y * ancho + x]!;
        // Donde se tocan dos por la esquina se sigue el mismo píxel: primero, a la derecha.
        const d =
          hacia < 0
            ? Math.log2(bits & -bits)
            : [hacia + 1, hacia, hacia + 3].map((v) => v % 4).find((v) => bits & (1 << v))!;
        salen[y * ancho + x] = bits & ~(1 << d);
        if (d !== hacia) puntos.push([x, y]);
        const [dx, dy] = LADOS[d]!;
        area += (x * dy - y * dx) / 2;
        x += dx;
        y += dy;
        hacia = d;
      } while (y * ancho + x !== k);
      if (Math.abs(area) >= MOTA) lineas.push({ puntos, area: Math.abs(area) });
    }
  }
  return lineas.sort((a, b) => b.area - a.area).map((l) => l.puntos);
}

/**
 * Todas las líneas en una: a cada una se va desde la primera y se vuelve por el mismo camino,
 * que por la regla de par e impar no pinta nada.
 */
function unaSola(lineas: readonly (readonly Punto[])[]): Punto[] {
  const [primera, ...otras] = lineas.filter((l) => l.length >= 3);
  if (!primera) return [];
  if (otras.length === 0) return [...primera];
  const base = primera[0]!;
  return [...primera, base, ...otras.flatMap((l) => [...l, l[0]!, base])];
}
