/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El retoque: clonar, corregir, ojos rojos, licuar y la lente, sobre la foto tal como vino. Antes que la
 * geometría, porque lo que se tapa es de la foto y no de cómo se recortó después. La misma
 * cuenta que `render/retoque.go`.
 */
import { clamp01, suave, type RGB } from './color.js';
import { Campo, corregirLente } from './licuar.js';
import { LADO_PINCEL, leerPincel, pincelDe, type Pincel } from './mascaras.js';
import { copiaDe, type Plano } from './plano.js';
import { esDeRetoque, opacidadDe, type Paso, type Receta } from './receta.js';
import { retoqueDeGo } from './retoques.js';

/** Lo que solo sabe dar Go se salta. Sin nada que retocar devuelve la misma foto. */
export function retocar(src: Plano, r: Receta): Plano {
  const pasos = r.pasos.filter((p) => esDeRetoque(p) && !p.oculto && !retoqueDeGo(p));
  if (pasos.length === 0) return src;
  let dst = copiaDe(src);
  // Las pinceladas seguidas de licuar se juntan en un solo campo: moviendo la foto en cada
  // paso, cada uno la desenfocaría un poco más.
  let liquido: Campo | null = null;
  for (const p of pasos) {
    if (p.tipo === 'licuar') {
      liquido ??= new Campo(dst.width, dst.height);
      liquido.pasar(p);
      continue;
    }
    liquido?.mover(dst);
    liquido = null;
    if (p.tipo === 'ojosrojos') quitarRojo(dst, p);
    else if (p.tipo === 'lente') dst = corregirLente(dst, p);
    else tapar(dst, p);
  }
  liquido?.mover(dst);
  return dst;
}

function quitarRojo({ width: w, height: h, data }: Plano, p: Paso): void {
  const q = p.params!;
  const op = opacidadDe(p);
  const cx = q.x! * w;
  const cy = q.y! * h;
  const r = q.radio! * Math.max(w, h);
  for (let y = Math.max(0, Math.trunc(cy - r)); y < Math.min(h, Math.trunc(cy + r) + 2); y += 1) {
    for (let x = Math.max(0, Math.trunc(cx - r)); x < Math.min(w, Math.trunc(cx + r) + 2); x += 1) {
      const dx = x + 0.5 - cx;
      const dy = y + 0.5 - cy;
      const d = Math.sqrt(dx * dx + dy * dy) / r;
      const o = 4 * (y * w + x);
      const rojo = data[o]!;
      const otro = (data[o + 1]! + data[o + 2]!) / 2;
      const k =
        clamp01(((rojo - otro) / Math.max(rojo, 1)) * 2 - 0.3) * (1 - suave((d - 0.7) / 0.3)) * op;
      data[o] = Math.floor(rojo + (otro - rojo) * k + 0.5);
    }
  }
}

/**
 * Copia sobre lo pintado con el pincel el trozo que está a (dx, dy). Corregir suma además la
 * diferencia de luz y color que hay en el borde de la zona, repartida por dentro como una
 * membrana: lo copiado se queda con la textura de allí y con la luz de aquí.
 */
function tapar(img: Plano, p: Paso): void {
  const { width: w, height: h, data } = img;
  const largo = Math.max(w, h);
  const op = opacidadDe(p);
  const dx = Math.floor(p.params!.dx! * w + 0.5);
  const dy = Math.floor(p.params!.dy! * h + 0.5);
  const b = pincelDe(p.mascara ?? { tipo: 'pincel' }, w, h);
  const caja = cajaDe(b);
  if (!caja) return;
  const escala = largo / LADO_PINCEL;
  const x0 = Math.max(0, Math.floor(caja[0] * escala));
  const y0 = Math.max(0, Math.floor(caja[1] * escala));
  const x1 = Math.min(w, Math.ceil(caja[2] * escala));
  const y1 = Math.min(h, Math.ceil(caja[3] * escala));
  const src = data.slice();
  const en = (x: number, y: number) =>
    4 * (Math.min(h - 1, Math.max(0, y)) * w + Math.min(w - 1, Math.max(0, x)));
  const piel =
    p.tipo === 'corregir'
      ? membranaDe(b, x0, y0, x1, y1, largo, (x, y, d) => {
          const aqui = en(x, y);
          const alli = en(x + dx, y + dy);
          for (let c = 0; c < 3; c += 1) d[c]! += src[aqui + c]! - src[alli + c]!;
        })
      : null;
  const d: RGB = [0, 0, 0];
  for (let y = y0; y < y1; y += 1) {
    for (let x = x0; x < x1; x += 1) {
      const a = leerPincel(b, (x + 0.5) / largo, (y + 0.5) / largo) * op;
      if (a <= 0) continue;
      piel?.(x + 0.5, y + 0.5, d);
      const alli = en(x + dx, y + dy);
      const o = 4 * (y * w + x);
      for (let c = 0; c < 3; c += 1) {
        const n = Math.min(255, Math.max(0, src[alli + c]! + d[c]!));
        data[o + c] = Math.floor(data[o + c]! + (n - data[o + c]!) * a + 0.5);
      }
    }
  }
}

/** El rectángulo del pincel en el que hay algo pintado: x0, y0, x1, y1. */
function cajaDe({ w, h, pix }: Pincel): [number, number, number, number] | null {
  let [x0, y0, x1, y1] = [w, h, 0, 0];
  for (let y = 0; y < h; y += 1) {
    for (let x = 0; x < w; x += 1) {
      if (pix[y * w + x] === 0) continue;
      x0 = Math.min(x0, x);
      y0 = Math.min(y0, y);
      x1 = Math.max(x1, x + 1);
      y1 = Math.max(y1, y + 1);
    }
  }
  return x1 > 0 ? [x0, y0, x1, y1] : null;
}

/**
 * Una diferencia de color conocida fuera de la zona y repartida por dentro, en una rejilla de
 * unos cuarenta nodos: es una función suave, y con más no se nota.
 */
function membranaDe(
  b: Pincel,
  x0: number,
  y0: number,
  x1: number,
  y1: number,
  largo: number,
  sumar: (x: number, y: number, d: number[]) => void,
): (x: number, y: number, d: RGB) => void {
  const paso = Math.max(1, Math.max(x1 - x0, y1 - y0) / 40);
  const ox = x0 - 2 * paso;
  const oy = y0 - 2 * paso;
  const nx = Math.ceil((x1 - x0) / paso) + 5;
  const ny = Math.ceil((y1 - y0) / paso) + 5;
  const v = new Float64Array(3 * nx * ny);
  const dentro: number[] = [];
  const media = [0, 0, 0];
  let fuera = 0;
  for (let j = 0; j < ny; j += 1) {
    for (let i = 0; i < nx; i += 1) {
      const x = ox + i * paso;
      const y = oy + j * paso;
      if (leerPincel(b, x / largo, y / largo) > 0.004) {
        dentro.push(j * nx + i);
        continue;
      }
      const d = [0, 0, 0];
      for (let k = 0; k < 16; k += 1) {
        sumar(
          Math.floor(x + (((k % 4) - 1.5) * paso) / 4),
          Math.floor(y + ((Math.floor(k / 4) - 1.5) * paso) / 4),
          d,
        );
      }
      for (let c = 0; c < 3; c += 1) {
        v[3 * (j * nx + i) + c] = d[c]! / 16;
        media[c]! += d[c]! / 16;
      }
      fuera += 1;
    }
  }
  for (const k of dentro)
    for (let c = 0; c < 3; c += 1) v[3 * k + c] = media[c]! / Math.max(1, fuera);
  const vivos = dentro.filter((k) => {
    const i = k % nx;
    const j = Math.floor(k / nx);
    return i > 0 && i < nx - 1 && j > 0 && j < ny - 1;
  });
  for (let vuelta = 0; vuelta < 200; vuelta += 1) {
    for (const k of vivos) {
      for (let c = 0; c < 3; c += 1) {
        const o = 3 * k + c;
        v[o] = (v[o - 3]! + v[o + 3]! + v[o - 3 * nx]! + v[o + 3 * nx]!) / 4;
      }
    }
  }
  return (x, y, d) => {
    const s = Math.min(Math.max((x - ox) / paso, 0), nx - 1);
    const t = Math.min(Math.max((y - oy) / paso, 0), ny - 1);
    const i = Math.min(Math.floor(s), nx - 2);
    const j = Math.min(Math.floor(t), ny - 2);
    const fs = s - i;
    const ft = t - j;
    for (let c = 0; c < 3; c += 1) {
      const o = 3 * (j * nx + i) + c;
      const arriba = v[o]! + (v[o + 3]! - v[o]!) * fs;
      const abajo = v[o + 3 * nx]! + (v[o + 3 * nx + 3]! - v[o + 3 * nx]!) * fs;
      d[c] = arriba + (abajo - arriba) * ft;
    }
  };
}
