/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La foto que ven las capas: retocada, recortada y girada, con Canvas 2D.
 */
import { DE_DIBUJO } from './lienzo.js';
import type { Punto } from './pincelada.js';
import { bilineal, planoDe, type Plano } from './plano.js';
import { esDeGeometria, esDeRetoque, type Paso, type Receta } from './receta.js';
import { retocar } from './retoque.js';
import {
  aplicarMatriz,
  cajaEnderezada,
  perspectivaDe,
  redondo,
  tamanyoDe,
  transformacionDe,
  trozoDe,
} from './transformacion.js';

interface DeDonde {
  /** Lo que mide la foto de partida para las capas: la copia que se edita, o si no da igual, la real. */
  readonly origen: readonly [number, number];
  /** Lo que mide la de verdad, de la que esta puede ser copia. */
  readonly real: readonly [number, number];
}

/** La foto con su retoque y su geometría, y el tamaño de la de partida. */
export type Fuente = HTMLCanvasElement & DeDonde;

/** Un lienzo con lo mismo de partida que otra. */
export const comoSale = (
  c: HTMLCanvasElement,
  { real }: DeDonde,
  origen: DeDonde['origen'],
): Fuente => Object.assign(c, { origen, real });

/** La foto de partida, sin tocar y reducida a `lado` como mucho; la de verdad mide `real`. */
export function crudaDe(
  bm: ImageBitmap,
  lado = Infinity,
  real: DeDonde['real'] = [bm.width, bm.height],
): Fuente {
  const k = Math.min(1, lado / Math.max(bm.width, bm.height));
  const c = lienzo(Math.round(bm.width * k), Math.round(bm.height * k));
  c.getContext('2d', { willReadFrequently: true })!.drawImage(bm, 0, 0, c.width, c.height);
  return comoSale(c, { origen: real, real }, [c.width, c.height]);
}

/** Los píxeles de una foto, en un lienzo suyo. */
export function enLienzo(p: Plano): HTMLCanvasElement {
  const c = lienzo(p.width, p.height);
  ponerPixeles(c, p);
  return c;
}

/** La foto con el retoque que sabe dar esta página; sin ninguno, la misma. */
export function retocadaAqui(cruda: Fuente, r: Receta): Fuente {
  if (!r.pasos.some((p) => esDeRetoque(p) && !p.oculto)) return cruda;
  return comoSale(enLienzo(retocar(pixelesDe(cruda), r)), cruda, cruda.origen);
}

/**
 * ¿Cambia lo que mide la foto de otra manera que recortándola? Entonces importa lo que mide la de
 * verdad, y no la copia que se edita.
 */
export const cambiaElLienzo = (r: Receta): boolean =>
  r.pasos.some((p) => p.tipo === 'tamanyo' || p.tipo === 'lienzo');

/** Lo que mide la foto de partida para las capas de una receta. */
export const origenPara = (foto: DeDonde, r: Receta): DeDonde['origen'] =>
  cambiaElLienzo(r) ? foto.real : foto.origen;

/**
 * La GEOMETRÍA se resuelve en un solo Canvas 2D, paso a paso y en orden:
 * recortar y luego girar no da lo mismo que girar y luego recortar. Cada paso
 * pinta el canvas anterior en uno nuevo con la transformación aplicada; son
 * unas pocas copias de la previa (2048 px), que es barato. La foto que se le da,
 * ya retocada, no la toca.
 *
 * Con `lado`, no pasa de él: agrandada diez veces, en la pantalla cabe lo mismo. El tamaño sale como
 * en Go; los píxeles de un cambio de tamaño, no, que los hace el lienzo a su manera: los buenos son
 * los de `encuadrarEnNucleo`.
 */
export function conGeometria(foto: Fuente, r: Receta, lado = Infinity): Fuente {
  let actual: HTMLCanvasElement = foto;
  const origen = origenPara(foto, r);
  let [mw, mh] = foto.real;
  if (lado < Infinity && cambiaElLienzo(r)) {
    const t = transformacionDe(mw, mh, r);
    const largo = Math.max(1, Math.floor((t.largo * lado * t.escalaMarco) / Math.max(t.w, t.h)));
    const k = largo / Math.max(actual.width, actual.height);
    if (k < 1)
      actual = dibujada(actual, Math.round(actual.width * k), Math.round(actual.height * k));
  }
  for (const p of r.pasos) {
    if (!esDeGeometria(p)) continue;
    const w = actual.width;
    const h = actual.height;
    // Lo que mide el marco de verdad antes de este paso, y después.
    const [rw, rh] = [mw, mh];
    ({ w: mw, h: mh } = transformacionDe(mw, mh, { ...r, pasos: [p] }));
    if (p.tipo === 'recorte') {
      const { x = 0, y = 0, ancho: fw = 1, alto: fh = 1 } = p.params ?? {};
      const sx = Math.round(x * w);
      const sy = Math.round(y * h);
      const sw = Math.max(1, Math.round(fw * w));
      const sh = Math.max(1, Math.round(fh * h));
      const c = lienzo(sw, sh);
      c.getContext('2d')!.drawImage(actual, sx, sy, sw, sh, 0, 0, sw, sh);
      actual = c;
    } else if (p.tipo === 'lienzo') {
      actual = enSuLienzo(actual, p, rw, rh);
    } else if (p.tipo === 'tamanyo') {
      let [nw, nh] = tamanyoDe(p, rw, rh);
      const hasta = Math.max(w, h, lado);
      const k = lado < Infinity ? hasta / Math.max(nw, nh) : 1;
      if (k < 1) [nw, nh] = [Math.round(nw * k), Math.round(nh * k)];
      if (nw !== w || nh !== h) actual = dibujada(actual, nw, nh, aCuadrosCon(p.params!.modo!));
    } else if (p.tipo === 'giro') {
      const g = (((p.params?.grados ?? 0) % 360) + 360) % 360;
      const lados = g === 90 || g === 270;
      const c = lienzo(lados ? h : w, lados ? w : h);
      const ctx = c.getContext('2d')!;
      ctx.translate(c.width / 2, c.height / 2);
      ctx.rotate((g * Math.PI) / 180);
      ctx.drawImage(actual, -w / 2, -h / 2);
      actual = c;
    } else if (p.tipo === 'espejo') {
      const c = lienzo(w, h);
      const ctx = c.getContext('2d')!;
      if (p.eje === 'h') {
        ctx.translate(w, 0);
        ctx.scale(-1, 1);
      } else {
        ctx.translate(0, h);
        ctx.scale(1, -1);
      }
      ctx.drawImage(actual, 0, 0);
      actual = c;
    } else if (p.tipo === 'enderezar') {
      const grados = p.params?.grados ?? 0;
      if (grados === 0) continue;
      const c = lienzo(...cajaEnderezada(w, h, grados));
      const ctx = c.getContext('2d')!;
      ctx.translate(c.width / 2, c.height / 2);
      ctx.rotate((grados * Math.PI) / 180);
      ctx.drawImage(actual, -w / 2, -h / 2);
      actual = c;
    } else if (p.tipo === 'perspectiva') {
      const { vertical = 0, horizontal = 0 } = p.params ?? {};
      actual = enLienzo(corregirPerspectiva(pixelesDe(actual), vertical, horizontal));
    }
  }
  if (actual !== foto) return comoSale(actual, foto, origen);
  // Con la misma imagen y otras medidas de partida (un tamaño que solo cambia los puntos por pulgada).
  return origen === foto.origen
    ? foto
    : comoSale(dibujada(foto, foto.width, foto.height), foto, origen);
}

/** Los métodos que no mezclan un píxel con el de al lado. */
const aCuadrosCon = (modo: number): boolean => modo === 0 || modo >= DE_DIBUJO;

/** Una imagen a otro tamaño, como la pinta el lienzo. */
function dibujada(de: HTMLCanvasElement, w: number, h: number, aCuadros = false) {
  const c = lienzo(w, h);
  const g = c.getContext('2d')!;
  g.imageSmoothingEnabled = !aCuadros;
  g.imageSmoothingQuality = 'high';
  g.drawImage(de, 0, 0, c.width, c.height);
  return c;
}

/** La imagen en un lienzo más grande, o más pequeño, medido en un marco de rw×rh. */
function enSuLienzo(de: HTMLCanvasElement, p: Paso, rw: number, rh: number): HTMLCanvasElement {
  const r = trozoDe(p, rw, rh);
  const k = de.width / rw;
  const [x, y] = [-redondo(r.x * k), -redondo(r.y * k)];
  const c = lienzo(Math.round(r.w * k), Math.round(r.h * k));
  const g = c.getContext('2d')!;
  const { r: rojo, g: verde, b: azul } = p.params!;
  if (rojo !== undefined) {
    g.fillStyle = `rgb(${[rojo, verde!, azul!].map((v) => Math.floor(v * 255 + 0.5)).join(' ')})`;
    g.fillRect(0, 0, c.width, c.height);
    // Lo transparente de la foto se queda así: el color es de lo que se añade.
    g.clearRect(x, y, de.width, de.height);
  }
  g.drawImage(de, x, y);
  return c;
}

export const pixelesDe = (c: HTMLCanvasElement): ImageData =>
  c.getContext('2d', { willReadFrequently: true })!.getImageData(0, 0, c.width, c.height);

export function ponerPixeles(c: HTMLCanvasElement, p: Plano): void {
  c.width = p.width;
  c.height = p.height;
  const img = new ImageData(p.width, p.height);
  img.data.set(p.data);
  c.getContext('2d')!.putImageData(img, 0, 0);
}

/** Estira el trapecio de `perspectivaDe` hasta llenar el marco. */
export function corregirPerspectiva(src: Plano, vertical: number, horizontal: number): Plano {
  if (vertical === 0 && horizontal === 0) return src;
  const { width: w, height: h } = src;
  const m = perspectivaDe(w, h, vertical, horizontal);
  const dst = planoDe(w, h);
  for (let y = 0; y < h; y += 1) {
    for (let x = 0; x < w; x += 1) {
      const [u, v] = aplicarMatriz(m, x + 0.5, y + 0.5);
      bilineal(src, u - 0.5, v - 0.5, dst.data, 4 * (y * w + x));
    }
  }
  return dst;
}

export function lienzo(w: number, h: number): HTMLCanvasElement {
  const c = document.createElement('canvas');
  c.width = Math.max(1, w);
  c.height = Math.max(1, h);
  return c;
}

/** El color de la foto, sin ajustes, alrededor de un punto del marco. */
export function colorEn(fuente: Fuente, [x, y]: Punto): [number, number, number] {
  const lado = Math.max(1, Math.round(Math.max(fuente.width, fuente.height) / 300));
  const entre = (v: number, max: number) => Math.min(Math.max(0, max - lado), Math.max(0, v));
  const { data } = fuente
    .getContext('2d', { willReadFrequently: true })!
    .getImageData(
      entre(Math.floor(x * fuente.width - lado / 2), fuente.width),
      entre(Math.floor(y * fuente.height - lado / 2), fuente.height),
      lado,
      lado,
    );
  const media = (c: number) =>
    data.reduce((s, v, i) => (i % 4 === c ? s + v : s), 0) / (255 * lado * lado);
  return [media(0), media(1), media(2)];
}
