/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que hace la mano al pintar, y el trazo en el que queda. La misma cuenta que
 * `apps/nucleo/photos/puntas/captura.go`, donde se cuenta, con los casos de su
 * `testdata/captura.json`: lo que se pinta aquí y lo que se pinta con la app son la misma línea.
 */
import { apretada, enBase64, type Canal } from './pintura.js';
import type { Trazo } from './receta.js';

/** Por dónde pasa la mano, en veces el lado largo de la foto, y lo que hace en ese punto. */
export interface Pulso {
  readonly x: number;
  readonly y: number;
  /** Cuándo, en segundos. */
  readonly t: number;
  readonly canales: Partial<Record<Canal, number>>;
}

/** La cuerda arrastra el pincel a esa distancia; la ventana es la media de los últimos sitios. */
export const ESTABILIZADORES = { ninguno: 0, cuerda: 1, ventana: 2 } as const;

const DEPRISA = 2.5;
const A_FLOJAR = 0.35;
const CANAL_TOLERA = 0.05;
const MAX_SUELTOS = 64;

export class Captura {
  readonly #modo: number;
  readonly #largo: number;
  readonly #canales: readonly Canal[];
  readonly #tolera: number;

  /** Los de la ventana. */
  #ultimos: Pulso[] = [];
  #antes: Pulso | null = null;
  #quieto: Pulso | null = null;
  #rapidez = 0;
  /** Los que ya no cambian, y los de después del último de ellos. */
  readonly #fijos: Pulso[] = [];
  #sueltos: Pulso[] = [];

  /**
   * `largo` es la cuerda, en partes del lado largo, o cuántos sitios promedia la ventana; `radio`,
   * el del pincel.
   */
  constructor(modo: number, largo: number, radio: number, canales: readonly Canal[] = []) {
    this.#modo = modo;
    this.#largo = largo;
    this.#canales = canales;
    this.#tolera = radio / 20;
  }

  /** Dónde está el pincel, que con la cuerda no es donde está la mano. */
  get quieto(): Pulso | null {
    return this.#quieto;
  }

  /** Lleva la mano a otro punto. */
  mover(donde: Pulso): void {
    const a = this.#antes;
    if (a) {
      const s = donde.t - a.t;
      const d = Math.sqrt((donde.x - a.x) * (donde.x - a.x) + (donde.y - a.y) * (donde.y - a.y));
      if (s > 0) this.#rapidez += (Math.min(1, d / s / DEPRISA) - this.#rapidez) * A_FLOJAR;
    }
    this.#antes = donde;
    const canales: Partial<Record<Canal, number>> = {};
    for (const n of this.#canales) {
      const v = n === 'velocidad' ? this.#rapidez : donde.canales[n];
      if (v !== undefined) canales[n] = v;
    }
    let p: Pulso = { ...donde, canales };
    const q = this.#quieto;
    if (!q) {
      this.#quieto = p;
      this.#ultimos = [p];
      this.#fijos.push(p);
      return;
    }
    if (this.#modo === ESTABILIZADORES.cuerda) {
      const [dx, dy] = [p.x - q.x, p.y - q.y];
      const d = Math.sqrt(dx * dx + dy * dy);
      if (d <= this.#largo) return;
      const k = (d - this.#largo) / d;
      p = { ...p, x: q.x + dx * k, y: q.y + dy * k };
    } else if (this.#modo === ESTABILIZADORES.ventana) {
      this.#ultimos.push(p);
      if (this.#ultimos.length > Math.max(1, this.#largo)) this.#ultimos.shift();
      p = { ...p, ...this.#media() };
    }
    this.#quieto = p;
    this.#poner(p);
  }

  #media(): { x: number; y: number } {
    let [x, y] = [0, 0];
    for (const u of this.#ultimos) [x, y] = [x + u.x, y + u.y];
    return { x: x / this.#ultimos.length, y: y / this.#ultimos.length };
  }

  /** Añade un punto. Mientras los de en medio no se aparten de la recta, sobran. */
  #poner(p: Pulso): void {
    const a = this.#fijos.at(-1)!;
    const s = this.#sueltos;
    if (s.length >= MAX_SUELTOS || s.some((q) => this.#lejos(a, p, q))) {
      this.#fijos.push(s.at(-1)!);
      this.#sueltos = [];
    }
    this.#sueltos.push(p);
  }

  /** ¿Se notaría `q` al ir recto de `a` a `b`? */
  #lejos(a: Pulso, b: Pulso, q: Pulso): boolean {
    const [dx, dy] = [b.x - a.x, b.y - a.y];
    const largo = dx * dx + dy * dy;
    const s =
      largo > 0 ? Math.min(1, Math.max(0, ((q.x - a.x) * dx + (q.y - a.y) * dy) / largo)) : 0;
    const [ex, ey] = [q.x - a.x - s * dx, q.y - a.y - s * dy];
    if (Math.sqrt(ex * ex + ey * ey) > this.#tolera) return true;
    return this.#canales.some((n) => {
      const v = q.canales[n];
      const [va, vb] = [a.canales[n] ?? 0, b.canales[n] ?? 0];
      return v !== undefined && Math.abs(v - (va + (vb - va) * s)) > CANAL_TOLERA;
    });
  }

  /** Suelta el pincel: la media se cierra poco a poco, hasta donde está la mano. */
  acabar(): void {
    if (this.#modo !== ESTABILIZADORES.ventana) return;
    while (this.#ultimos.length > 1) {
      this.#ultimos.shift();
      const q = this.#quieto!;
      const p = { ...q, ...this.#media() };
      if (p.x !== q.x || p.y !== q.y) {
        this.#quieto = p;
        this.#poner(p);
      }
    }
  }

  /** Los del trazo hasta ahora. */
  puntos(): Pulso[] {
    return [...this.#fijos, ...this.#sueltos.slice(-1)];
  }

  /** Pone en un trazo por dónde ha pasado la mano, en una foto de esas medidas. */
  enTrazo(
    t: Omit<Trazo, 'puntos' | 'linea' | 'alcance' | 'canales'>,
    [w, h]: readonly [number, number],
  ): Trazo {
    const largo = Math.max(w, h);
    const puntos = this.puntos();
    const canales: Partial<Record<Canal, string>> = {};
    for (const n of this.#canales) {
      if (puntos.every((p) => p.canales[n] === undefined)) continue;
      canales[n] = enBase64(
        Uint8Array.from(puntos, (p) =>
          Math.round(255 * Math.min(1, Math.max(0, p.canales[n] ?? 0))),
        ),
      );
    }
    return {
      ...t,
      ...apretada(puntos.flatMap((p) => [(p.x * largo) / w, (p.y * largo) / h])),
      ...(Object.keys(canales).length > 0 ? { canales } : {}),
    };
  }
}
