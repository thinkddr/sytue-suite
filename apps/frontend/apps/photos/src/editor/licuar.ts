/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Mover la foto por dentro: licuar con el pincel y quitarle lo que le pone un objetivo. La
 * misma cuenta que `render/licuar.go`.
 */
import { suave } from './color.js';
import { camino } from './pintura.js';
import { bilineal, planoDe, type Plano } from './plano.js';
import { opacidadDe, type Paso } from './receta.js';

/**
 * Las casillas del lado largo de la foto en las que se apunta cuánto se ha movido cada sitio:
 * el mismo campo para la previa y para el original.
 */
const LADO_CAMPO = 200;

/**
 * De dónde sale lo que hay en cada nudo de una rejilla, como un desplazamiento medido en el
 * lado largo de la foto.
 */
export class Campo {
  readonly nx: number;
  readonly ny: number;
  /** Por parejas x, y. */
  readonly #d: Float64Array;
  /** Para leer mientras se escribe. */
  readonly #antes: Float64Array;
  /** Los nudos que ha movido algún toque: x0, y0, x1, y1. */
  #toca: [number, number, number, number] | null = null;
  readonly #ax: number;
  readonly #ay: number;

  constructor(w: number, h: number) {
    const largo = Math.max(w, h);
    this.#ax = (w / largo) * LADO_CAMPO;
    this.#ay = (h / largo) * LADO_CAMPO;
    this.nx = Math.ceil(this.#ax) + 1;
    this.ny = Math.ceil(this.#ay) + 1;
    this.#d = new Float64Array(2 * this.nx * this.ny);
    this.#antes = new Float64Array(2 * this.nx * this.ny);
  }

  /** El campo entre nudos, en `out`; las coordenadas, en casillas. */
  #en(d: Float64Array, px: number, py: number, out: [number, number]): void {
    const { nx, ny } = this;
    const x = Math.min(Math.max(px, 0), nx - 1);
    const y = Math.min(Math.max(py, 0), ny - 1);
    const i = Math.min(Math.floor(x), nx - 2);
    const j = Math.min(Math.floor(y), ny - 2);
    const fx = x - i;
    const fy = y - j;
    const k = 2 * (j * nx + i);
    const m = k + 2 * nx;
    for (let n = 0; n < 2; n += 1) {
      const arriba = d[k + n]! + (d[k + 2 + n]! - d[k + n]!) * fx;
      const abajo = d[m + n]! + (d[m + 2 + n]! - d[m + n]!) * fx;
      out[n] = arriba + (abajo - arriba) * fy;
    }
  }

  /**
   * Deforma alrededor de (cx, cy): `de` dice de dónde sale un punto que está a (dx, dy) del
   * centro, con lo que pesa ahí el pincel. Todo en casillas.
   */
  #toque(
    cx: number,
    cy: number,
    r: number,
    duro: number,
    de: (dx: number, dy: number, peso: number, out: [number, number]) => void,
  ): void {
    const { nx, ny } = this;
    const x0 = Math.max(0, Math.ceil(cx - r));
    const y0 = Math.max(0, Math.ceil(cy - r));
    const x1 = Math.min(nx, Math.floor(cx + r) + 1);
    const y1 = Math.min(ny, Math.floor(cy + r) + 1);
    if (x0 >= x1 || y0 >= y1) return;
    const t = this.#toca;
    this.#toca = t
      ? [Math.min(t[0], x0), Math.min(t[1], y0), Math.max(t[2], x1), Math.max(t[3], y1)]
      : [x0, y0, x1, y1];
    // Lo que se lee queda como mucho a un toque de distancia.
    const lejos = Math.floor(r) + 2;
    const a = Math.max(0, x0 - lejos);
    const b = Math.min(nx, x1 + lejos);
    for (let y = Math.max(0, y0 - lejos); y < Math.min(ny, y1 + lejos); y += 1) {
      this.#antes.set(this.#d.subarray(2 * (y * nx + a), 2 * (y * nx + b)), 2 * (y * nx + a));
    }
    const s: [number, number] = [0, 0];
    const v: [number, number] = [0, 0];
    for (let y = y0; y < y1; y += 1) {
      for (let x = x0; x < x1; x += 1) {
        const dx = x - cx;
        const dy = y - cy;
        const l = Math.sqrt(dx * dx + dy * dy) / r;
        if (l >= 1) continue;
        de(dx, dy, 1 - suave((l - duro) / (1 - duro + 1e-6)), s);
        this.#en(this.#antes, cx + s[0], cy + s[1], v);
        const o = 2 * (y * nx + x);
        this.#d[o] = v[0] + (s[0] - dx) / LADO_CAMPO;
        this.#d[o + 1] = v[1] + (s[1] - dy) / LADO_CAMPO;
      }
    }
  }

  /** Da las pinceladas de un paso de licuar. */
  pasar(p: Paso): void {
    const modo = p.params!.modo!;
    const fuerza = p.params!.fuerza! * opacidadDe(p);
    const quieto = (dx: number, dy: number, peso: number, out: [number, number]): void => {
      const k = fuerza * peso;
      if (modo <= 2) {
        const e = modo === 1 ? 1 - 0.06 * k : 1 + 0.06 * k;
        out[0] = dx * e;
        out[1] = dy * e;
        return;
      }
      const sen = Math.sin(modo === 3 ? -0.1 * k : 0.1 * k);
      const cos = Math.cos(0.1 * k);
      out[0] = dx * cos - dy * sen;
      out[1] = dx * sen + dy * cos;
    };
    for (const t of p.mascara?.trazos ?? []) {
      const r = Math.max(t.radio * LADO_CAMPO, 1);
      const paso = Math.max(r / 4, 0.5);
      const puntos = camino(t);
      const n = puntos.length / 2;
      const x = (i: number) => puntos[2 * i]! * this.#ax;
      const y = (i: number) => puntos[2 * i + 1]! * this.#ay;
      if (modo > 0) {
        // Un clic son cinco toques en el sitio, que es lo que se nota.
        for (let k = 0; k < 5; k += 1) this.#toque(x(0), y(0), r, t.dureza, quieto);
      }
      for (let i = 0; i < n - 1; i += 1) {
        const dx = x(i + 1) - x(i);
        const dy = y(i + 1) - y(i);
        const toques = Math.ceil(Math.hypot(dx, dy) / paso);
        const mx = (dx / toques) * fuerza;
        const my = (dy / toques) * fuerza;
        for (let k = 0; k < toques; k += 1) {
          const s = (k + 1) / toques;
          this.#toque(
            x(i) + dx * s,
            y(i) + dy * s,
            r,
            t.dureza,
            modo > 0
              ? quieto
              : (ex, ey, peso, out) => {
                  out[0] = ex - mx * peso;
                  out[1] = ey - my * peso;
                },
          );
        }
      }
    }
  }

  /** Cambia la foto por la del campo. Solo se copia lo que se mueve. */
  mover(img: Plano): void {
    if (!this.#toca) return;
    const { width: w, height: h, data } = img;
    const largo = Math.max(w, h);
    const casilla = largo / LADO_CAMPO;
    const [tx0, ty0, tx1, ty1] = this.#toca;
    const x0 = Math.max(0, Math.floor((tx0 - 1) * casilla));
    const y0 = Math.max(0, Math.floor((ty0 - 1) * casilla));
    const x1 = Math.min(w, Math.ceil(tx1 * casilla) + 1);
    const y1 = Math.min(h, Math.ceil(ty1 * casilla) + 1);
    if (x0 >= x1 || y0 >= y1) return;
    const dst = planoDe(x1 - x0, y1 - y0);
    const v: [number, number] = [0, 0];
    let o = 0;
    for (let y = y0; y < y1; y += 1) {
      for (let x = x0; x < x1; x += 1, o += 4) {
        const px = x + 0.5;
        const py = y + 0.5;
        this.#en(this.#d, px / casilla, py / casilla, v);
        bilineal(img, px + v[0] * largo - 0.5, py + v[1] * largo - 0.5, dst.data, o);
      }
    }
    const fila = 4 * (x1 - x0);
    for (let y = y0; y < y1; y += 1) {
      data.set(dst.data.subarray((y - y0) * fila, (y - y0 + 1) * fila), 4 * (y * w + x0));
    }
  }
}

/**
 * Quita lo que pone un objetivo: la barriga de las rectas, los bordes de color y las esquinas
 * oscuras. La foto se estira hasta llenar el marco: no salen esquinas vacías.
 */
export function corregirLente(img: Plano, p: Paso): Plano {
  const q = p.params!;
  const op = opacidadDe(p);
  const k = -0.3 * q.distorsion! * op;
  const esquinas = 0.8 * q.esquinas! * op;
  const canal = [1 + 0.005 * q.rojocian! * op, 1, 1 + 0.005 * q.azulamarillo! * op] as const;
  if (k === 0 && esquinas === 0 && canal[0] === 1 && canal[2] === 1) return img;
  const { width: w, height: h } = img;
  const cx = w / 2;
  const cy = h / 2;
  const lejos = cx * cx + cy * cy;
  const dst = planoDe(w, h);
  const m = [0, 0, 0, 0];
  let o = 0;
  for (let y = 0; y < h; y += 1) {
    for (let x = 0; x < w; x += 1, o += 4) {
      const dx = x + 0.5 - cx;
      const dy = y + 0.5 - cy;
      const r2 = (dx * dx + dy * dy) / lejos;
      const f = (1 + k * r2) / (1 + Math.max(k, 0));
      const luz = 1 + esquinas * r2;
      for (let c = 0; c < 3; c += 1) {
        const z = canal[c]!;
        if (c === 0 || z !== canal[c - 1]) {
          bilineal(img, cx + dx * f * z - 0.5, cy + dy * f * z - 0.5, m);
        }
        dst.data[o + c] = Math.floor(m[c]! * luz + 0.5);
      }
      dst.data[o + 3] = m[3]!;
    }
  }
  return dst;
}
