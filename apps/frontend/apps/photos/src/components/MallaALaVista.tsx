/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La malla de licuar sobre la foto: a dónde ha ido cada nudo y, en azul, lo congelado.
 */
import type { JSX } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import type { Fuente } from '../editor/geometria.js';
import { deUnaEnUna, mallaEnNucleo, type Malla } from '../editor/nucleo.js';
import type { Paso } from '../editor/receta.js';
import { aMarco, type Transformacion } from '../editor/transformacion.js';

/** Las casillas del lado largo. */
const CASILLAS = 48;
/** El lado largo del dibujo: las líneas se ven finas aunque la foto sea enorme. */
const LADO = 1600;
const HIELO = [60, 130, 246] as const;

export function MallaALaVista({
  foto,
  tx,
  pasos,
  alFallar,
}: {
  foto: Fuente;
  tx: Transformacion;
  pasos: readonly Paso[];
  alFallar: () => void;
}): JSX.Element {
  const lienzo = useRef<HTMLCanvasElement>(null);
  const [enCola] = useState(deUnaEnUna);
  const [malla, setMalla] = useState<Malla | null>(null);
  const clave = JSON.stringify(pasos);
  const { origen } = foto;
  useEffect(() => {
    let vivo = true;
    enCola(async () => {
      if (!vivo) return;
      try {
        const m = await mallaEnNucleo(foto, { version: 1, pasos: [...pasos] }, CASILLAS);
        if (vivo) setMalla(m);
      } catch {
        if (vivo) alFallar();
      }
    });
    return () => {
      vivo = false;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps -- los pasos, por lo que dicen; de la foto solo cuenta lo que mide
  }, [clave, origen[0], origen[1], enCola]);

  useEffect(() => {
    const c = lienzo.current;
    const g = c?.getContext('2d');
    if (!c || !g || !malla) return;
    const k = LADO / Math.max(tx.w, tx.h);
    [c.width, c.height] = [Math.round(tx.w * k), Math.round(tx.h * k)];
    dibujar(g, malla, (x, y) => {
      const [u, v] = aMarco(tx, x, y);
      return [u * c.width, v * c.height];
    });
  }, [malla, tx]);
  return (
    <canvas
      ref={lienzo}
      aria-hidden="true"
      data-malla={malla ? 'puesta' : 'pedida'}
      class="pointer-events-none absolute inset-0 h-full w-full"
    />
  );
}

function dibujar(
  g: CanvasRenderingContext2D,
  { ancho, alto, puntos, hielo }: Malla,
  en: (x: number, y: number) => readonly [number, number],
): void {
  const nudo = (i: number, j: number) => {
    const n = 2 * (j * ancho + i);
    return en(puntos[n]!, puntos[n + 1]!);
  };
  for (let j = 0; j + 1 < alto; j += 1) {
    for (let i = 0; i + 1 < ancho; i += 1) {
      const n = j * ancho + i;
      const frio = (hielo[n]! + hielo[n + 1]! + hielo[n + ancho]! + hielo[n + ancho + 1]!) / 4;
      if (frio < 8) continue;
      g.fillStyle = `rgba(${HIELO.join(',')},${((frio / 255) * 0.45).toFixed(3)})`;
      g.beginPath();
      for (const [a, b] of [
        [i, j],
        [i + 1, j],
        [i + 1, j + 1],
        [i, j + 1],
      ] as const) {
        g.lineTo(...nudo(a, b));
      }
      g.fill();
    }
  }
  const linea = new Path2D();
  const seguir = (n: number, como: (i: number) => readonly [number, number]) => {
    linea.moveTo(...como(0));
    for (let i = 1; i < n; i += 1) linea.lineTo(...como(i));
  };
  for (let j = 0; j < alto; j += 1) seguir(ancho, (i) => nudo(i, j));
  for (let i = 0; i < ancho; i += 1) seguir(alto, (j) => nudo(i, j));
  // Oscura y clara: se ve sobre cualquier foto.
  for (const [color, grosor] of [
    ['rgba(0,0,0,0.35)', 2.5],
    ['rgba(255,255,255,0.75)', 1],
  ] as const) {
    g.strokeStyle = color;
    g.lineWidth = grosor;
    g.stroke(linea);
  }
}
