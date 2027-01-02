/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo seleccionado, sobre la foto: la línea que anda por su borde o lo de fuera tapado.
 */
import type { JSX } from 'preact';
import { useEffect, useRef } from 'preact/hooks';
import type { VistaDeSeleccion } from '../editor/catalogo-seleccion.js';
import { lienzo, ponerPixeles } from '../editor/geometria.js';
import { tenyida } from '../editor/motor.js';
import type { Cobertura } from '../editor/nucleo.js';
import { cajaEnMesa } from '../lib/puntero.js';

/** Con cuántos píxeles se dibuja como mucho; ampliada, la línea engorda con la foto. */
const MAX_LADO = 2048;
/** Lo que mide cada raya, en píxeles, y cuántas veces por segundo anda uno. */
const RAYA = 5;
const PASOS_POR_SEGUNDO = 12;

const TAPA: Partial<Record<VistaDeSeleccion, readonly [number, number, number, number]>> = {
  rojo: [225, 40, 40, 150],
  negro: [0, 0, 0, 255],
  blanco: [255, 255, 255, 255],
  byn: [0, 0, 0, 255],
};

/** La cobertura a ese tamaño, en la opacidad de un lienzo. */
function aTamanyo(coge: Cobertura, w: number, h: number): Uint8ClampedArray {
  const chica = lienzo(coge.width, coge.height);
  ponerPixeles(chica, tenyida(coge, [255, 255, 255, 255]));
  const c = lienzo(w, h);
  const g = c.getContext('2d', { willReadFrequently: true })!;
  g.drawImage(chica, 0, 0, w, h);
  return g.getImageData(0, 0, w, h).data;
}

/**
 * Los píxeles del borde —los que están cogidos y tienen al lado uno que no— y a cuántos pasos está
 * cada uno yendo por él: así las rayas miden lo mismo vaya la línea hacia donde vaya.
 */
export function bordeDe(
  alfa: ArrayLike<number>,
  w: number,
  h: number,
): { donde: number[]; pasos: number[] } {
  const dentro = (x: number, y: number) =>
    x >= 0 && y >= 0 && x < w && y < h && alfa[4 * (y * w + x) + 3]! > 127;
  const falta = new Uint8Array(w * h);
  const todos: number[] = [];
  for (let y = 0; y < h; y += 1) {
    for (let x = 0; x < w; x += 1) {
      if (
        dentro(x, y) &&
        !(dentro(x - 1, y) && dentro(x + 1, y) && dentro(x, y - 1) && dentro(x, y + 1))
      ) {
        falta[y * w + x] = 1;
        todos.push(y * w + x);
      }
    }
  }
  const siguiente = (i: number): number | undefined => {
    const x = i % w;
    // Los que se tocan por un lado, antes que los de esquina.
    for (const [dx, dy] of VECINOS) {
      const j = i + dy * w + dx;
      if (x + dx >= 0 && x + dx < w && falta[j]) return j;
    }
    return undefined;
  };
  const [donde, pasos]: [number[], number[]] = [[], []];
  for (const primero of todos) {
    let paso = 0;
    for (let i: number | undefined = primero; i !== undefined && falta[i]; i = siguiente(i)) {
      falta[i] = 0;
      donde.push(i);
      pasos.push(paso);
      paso += 1;
    }
  }
  return { donde, pasos };
}
const VECINOS = [
  [1, 0],
  [0, 1],
  [-1, 0],
  [0, -1],
  [1, 1],
  [-1, 1],
  [-1, -1],
  [1, -1],
] as const;

export function SeleccionALaVista({
  coge,
  vista,
}: {
  coge: Cobertura;
  vista: VistaDeSeleccion;
}): JSX.Element | null {
  const ref = useRef<HTMLCanvasElement>(null);
  useEffect(() => {
    const c = ref.current;
    const g = c?.getContext('2d');
    if (!c || !g) return;
    const tapa = TAPA[vista];
    if (tapa || vista === 'transparente') {
      if (vista === 'byn') {
        // Lo cogido, en blanco: hace falta el fondo entero, y no solo lo de fuera.
        const pix = new Uint8ClampedArray(4 * coge.data.length);
        for (const [i, v] of coge.data.entries()) pix.set([v, v, v, 255], 4 * i);
        ponerPixeles(c, { width: coge.width, height: coge.height, data: pix });
        return;
      }
      ponerPixeles(c, tenyida(coge, tapa ?? [255, 255, 255, 255], true));
      if (tapa) return;
      // Los cuadros de siempre, donde no está cogido.
      const lado = Math.max(4, Math.round(Math.max(c.width, c.height) / 96));
      const cuadros = lienzo(2 * lado, 2 * lado);
      const gc = cuadros.getContext('2d')!;
      gc.fillStyle = '#fff';
      gc.fillRect(0, 0, 2 * lado, 2 * lado);
      gc.fillStyle = '#ccc';
      gc.fillRect(0, 0, lado, lado);
      gc.fillRect(lado, lado, lado, lado);
      g.globalCompositeOperation = 'source-in';
      g.fillStyle = g.createPattern(cuadros, 'repeat')!;
      g.fillRect(0, 0, c.width, c.height);
      g.globalCompositeOperation = 'source-over';
      return;
    }
    if (vista !== 'hormigas') return;
    const { ancho, alto } = cajaEnMesa(c);
    const k = Math.min(window.devicePixelRatio || 1, MAX_LADO / Math.max(ancho, alto, 1));
    const [w, h] = [Math.max(1, Math.round(ancho * k)), Math.max(1, Math.round(alto * k))];
    const { donde, pasos } = bordeDe(aTamanyo(coge, w, h), w, h);
    [c.width, c.height] = [w, h];
    const img = new ImageData(w, h);
    const pix = new Uint32Array(img.data.buffer);
    const raya = RAYA * Math.max(1, Math.round(k));
    const pintar = (fase: number) => {
      for (const [n, i] of donde.entries()) {
        pix[i] = (pasos[n]! + fase) % (2 * raya) < raya ? 0xffffffff : 0xff000000;
      }
      g.putImageData(img, 0, 0);
    };
    pintar(0);
    if (window.matchMedia?.('(prefers-reduced-motion: reduce)').matches) return;
    let fase = 0;
    const reloj = setInterval(() => {
      if (document.hidden) return;
      fase = (fase + 1) % (2 * raya);
      pintar(2 * raya - fase);
    }, 1000 / PASOS_POR_SEGUNDO);
    return () => clearInterval(reloj);
  }, [coge, vista]);
  return vista === 'ninguna' ? null : (
    <canvas
      ref={ref}
      aria-hidden="true"
      data-seleccion={vista}
      class="pointer-events-none absolute inset-0 h-full w-full"
    />
  );
}
