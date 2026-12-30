/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La caja de una imagen puesta sobre la foto y lo que le pasa al tirar de una de sus asas. La
 * misma cuenta que `apps/nucleo/photos/marco`, y los dos pasan los casos de su
 * `testdata/marco.json`.
 */
import type { Cobertura } from './nucleo.js';
import { DE_IMAGEN, RANGOS_DE_OTRAS } from './otras.js';
import { preciso, type Punto } from './pincelada.js';

type Params = Record<string, number>;

/** Su centro y lo que ocupa, en píxeles, y cómo está girada e inclinada. */
export interface Caja {
  cx: number;
  cy: number;
  w: number;
  h: number;
  sen: number;
  cos: number;
  tan: number;
}

/** La de una capa de imagen, en una foto de `foto` píxeles; la imagen mide `imagen`. */
export function cajaDeImagen(q: Params, [w, h]: Punto, [sw, sh]: Punto): Caja {
  const ancho = q.ancho! * Math.max(w, h);
  const a = ((q.angulo ?? 0) * Math.PI) / 180;
  return {
    cx: q.x! * w,
    cy: q.y! * h,
    w: ancho,
    h: ((ancho * sh) / sw) * (q.estirar ?? 1),
    sen: Math.sin(a),
    cos: Math.cos(a),
    tan: Math.tan(((q.inclinar ?? 0) * Math.PI) / 180),
  };
}

/** Un punto suyo, desde su centro, en la foto. */
function en(c: Caja, u: number, v: number): Punto {
  const x = u + c.tan * v;
  return [c.cx + x * c.cos - v * c.sen, c.cy + x * c.sen + v * c.cos];
}

/** Y el camino de vuelta. */
function dentro(c: Caja, [x, y]: Punto): Punto {
  const [dx, dy] = [x - c.cx, y - c.cy];
  const v = dy * c.cos - dx * c.sen;
  return [dx * c.cos + dy * c.sen - c.tan * v, v];
}

/** Por su lado: [1, 1] es la esquina de abajo a la derecha y [1, 0], la mitad de ese lado. */
export type Asa = readonly [-1 | 0 | 1, -1 | 0 | 1];
export const ASAS: readonly Asa[] = [
  [-1, -1],
  [0, -1],
  [1, -1],
  [1, 0],
  [1, 1],
  [0, 1],
  [-1, 1],
  [-1, 0],
];

export const dondeAsa = (c: Caja, [i, j]: Asa): Punto => en(c, (i * c.w) / 2, (j * c.h) / 2);

type Limites = Readonly<Record<string, readonly [number, number]>>;
const LIMITES: Limites = {
  ...RANGOS_DE_OTRAS.imagen,
  ...DE_IMAGEN,
};
const cabe = (p: string, v: number, de = LIMITES): number => {
  const [min, max] = de[p]!;
  return preciso(Math.min(max, Math.max(min, v)));
};

/**
 * Los parámetros con un asa llevada a ese punto; el lado o la esquina de enfrente no se mueve.
 * Una esquina guarda la proporción, y `libre` no. Lo que no es una imagen tiene sus propios límites.
 */
export function conAsa(
  q: Params,
  foto: Punto,
  imagen: Punto,
  [i, j]: Asa,
  hasta: Punto,
  libre = false,
  de = LIMITES,
): Params {
  const c = cajaDeImagen(q, foto, imagen);
  const [cx, cy] = en(c, (-i * c.w) / 2, (-j * c.h) / 2);
  const fijo = { ...c, cx, cy };
  const [u, v] = dentro(fijo, hasta);
  let [nw, nh] = [c.w, c.h];
  const conProporcion = i !== 0 && j !== 0 && !libre;
  if (conProporcion) nw *= Math.max(0, (u * i * c.w + v * j * c.h) / (c.w ** 2 + c.h ** 2));
  else {
    if (i !== 0) nw = Math.max(0, u * i);
    if (j !== 0) nh = Math.max(0, v * j);
  }
  const largo = Math.max(...foto);
  const [sw, sh] = imagen;
  const sale: Params = { ...q, ancho: cabe('ancho', nw / largo, de) };
  nw = sale.ancho! * largo;
  if (!conProporcion) sale.estirar = cabe('estirar', (nh * sw) / (nw * sh), de);
  nh = ((nw * sh) / sw) * (sale.estirar ?? 1);
  const [x, y] = en(fijo, (i * nw) / 2, (j * nh) / 2);
  return { ...sale, x: cabe('x', x / foto[0], de), y: cabe('y', y / foto[1], de) };
}

/** Los de llevar a ese punto el asa de girar, que sale por arriba; `recto`, de 15° en 15°. */
export function conGiro(q: Params, [w, h]: Punto, [x, y]: Punto, recto = false): Params {
  let grados = (Math.atan2(y - q.y! * h, x - q.x! * w) * 180) / Math.PI + 90;
  if (recto) grados = 15 * Math.round(grados / 15);
  return { ...q, angulo: cabe('angulo', grados > 180 ? grados - 360 : grados) };
}

/** Los de moverla `d`, en fracciones de la foto. */
export const movida = (q: Params, [dx, dy]: Punto): Params => ({
  ...q,
  x: cabe('x', q.x! + dx),
  y: cabe('y', q.y! + dy),
});

/** Lo que ocupa un trozo de la foto, en píxeles suyos: su centro y lo que mide. */
export interface Pieza {
  cx: number;
  cy: number;
  w: number;
  h: number;
}

/** A dónde va el centro de una pieza, desde el de la caja que lleva la foto entera. */
function centroDePieza(q: Params, c: Caja, [w, h]: Punto, z: Pieza): Punto {
  const u = ((z.cx - w / 2) * c.w) / w;
  const v = ((z.cy - h / 2) * c.h) / h;
  return en(c, q.espejoh ? -u : u, q.espejov ? -v : v);
}

/**
 * Una copia se coloca moviendo la foto entera; en la mesa se maneja solo la pieza que se ve, que
 * así gira y crece alrededor de su centro. Estos son los de la pieza, y [dePieza] el camino de
 * vuelta.
 */
export function aPieza(q: Params, foto: Punto, z: Pieza): Params {
  const c = cajaDeImagen(q, foto, foto);
  const [x, y] = centroDePieza(q, c, foto, z);
  return { ...q, x: x / foto[0], y: y / foto[1], ancho: (z.w * c.w) / foto[0] / Math.max(...foto) };
}

export function dePieza(q: Params, foto: Punto, z: Pieza): Params {
  const ancho = cabe('ancho', (q.ancho! * foto[0]) / z.w);
  const c = cajaDeImagen({ ...q, ancho, x: 0, y: 0 }, foto, foto);
  const [x, y] = centroDePieza(q, c, foto, z);
  return { ...q, ancho, x: cabe('x', q.x! - x / foto[0]), y: cabe('y', q.y! - y / foto[1]) };
}

/**
 * Los de tenerla derecha y en el centro: con `llena`, tapando toda la foto; si no, entera y
 * ocupando `parte` de ella.
 */
export function ajustada(
  { angulo: _, inclinar: _i, estirar: _e, ...q }: Params,
  [w, h]: Punto,
  [sw, sh]: Punto,
  parte = 1,
  llena = false,
): Params {
  const k = parte * (llena ? Math.max(w / sw, h / sh) : Math.min(w / sw, h / sh));
  return { ...q, x: 0.5, y: 0.5, ancho: cabe('ancho', (k * sw) / Math.max(w, h)) };
}

/** Lo que ocupa lo cogido, en píxeles de una foto de `w` por `h`; `null` si no coge nada. */
export function piezaDe({ width, height, data }: Cobertura, w: number, h: number): Pieza | null {
  let [x0, y0, x1, y1] = [width, height, -1, -1];
  for (let y = 0; y < height; y += 1) {
    for (let x = 0; x < width; x += 1) {
      if (data[y * width + x]! < 8) continue;
      x0 = Math.min(x0, x);
      x1 = Math.max(x1, x);
      y0 = Math.min(y0, y);
      y1 = Math.max(y1, y);
    }
  }
  if (x1 < 0) return null;
  const [kx, ky] = [w / width, h / height];
  return {
    cx: ((x0 + x1 + 1) / 2) * kx,
    cy: ((y0 + y1 + 1) / 2) * ky,
    w: (x1 + 1 - x0) * kx,
    h: (y1 + 1 - y0) * ky,
  };
}
