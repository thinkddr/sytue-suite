/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * De muy cerca, la raya que hay entre cada píxel de la foto y el siguiente. En un lienzo del tamaño de la
 * mesa, y solo las que se ven: del de la foto así ampliada no podría con él ningún navegador.
 */
import type { JSX } from 'preact';
import { useLayoutEffect, useRef } from 'preact/hooks';
import { aMesa, deMesa } from '../lib/mirada.js';
import type { MiradaViva } from './useMirada.js';

/** Lo que tiene que ocupar un píxel para que quepa la raya, en los de la pantalla. */
export const DE_CERCA = 8;

export function PixelesALaVista({
  v: { vista, hueco, alPixel, refHueco },
  hoja,
}: {
  v: MiradaViva;
  /** Lo que mide la foto, en píxeles. */
  hoja: readonly [number, number];
}): JSX.Element | null {
  const suyo = useRef<HTMLCanvasElement>(null);
  const [ancho, alto] = hoja;
  const cerca = alPixel >= DE_CERCA;
  useLayoutEffect(() => {
    const c = suyo.current;
    const g = c?.getContext('2d');
    if (!cerca || !c || !g || !refHueco.current) return;
    const [m, r] = [c.getBoundingClientRect(), refHueco.current.getBoundingClientRect()];
    const k = window.devicePixelRatio || 1;
    [c.width, c.height] = [Math.round(m.width * k), Math.round(m.height * k)];
    // El centro del hueco, en la mesa.
    const [cx, cy] = [r.left + r.width / 2 - m.left, r.top + r.height / 2 - m.top];
    g.setTransform(k, 0, 0, k, cx * k, cy * k);
    const esquinas = [
      [-cx, -cy],
      [m.width - cx, -cy],
      [m.width - cx, m.height - cy],
      [-cx, m.height - cy],
    ].map(([x, y]) => deMesa(vista, hueco, [x!, y!]));
    const [aLoAncho, aLoAlto] = [0, 1].map((eje) => {
      const lado = hoja[eje]!;
      const suyas = esquinas.map((p) => p[eje]! * lado);
      return [
        Math.max(0, Math.floor(Math.min(...suyas))),
        Math.min(lado, Math.ceil(Math.max(...suyas))),
      ] as const;
    }) as [readonly [number, number], readonly [number, number]];
    g.beginPath();
    const raya = (a: readonly [number, number], b: readonly [number, number]) => {
      g.moveTo(...aMesa(vista, hueco, a));
      g.lineTo(...aMesa(vista, hueco, b));
    };
    for (let x = aLoAncho[0]; x <= aLoAncho[1]; x++) {
      raya([x / ancho, aLoAlto[0] / alto], [x / ancho, aLoAlto[1] / alto]);
    }
    for (let y = aLoAlto[0]; y <= aLoAlto[1]; y++) {
      raya([aLoAncho[0] / ancho, y / alto], [aLoAncho[1] / ancho, y / alto]);
    }
    g.strokeStyle = 'rgb(128 128 128 / 0.45)';
    g.lineWidth = 1 / k;
    g.stroke();
    // eslint-disable-next-line react-hooks/exhaustive-deps -- la hoja, por lo que mide
  }, [cerca, vista, hueco, ancho, alto, refHueco]);
  return cerca ? (
    <canvas
      ref={suyo}
      aria-hidden="true"
      data-pixeles
      class="pointer-events-none absolute inset-0 h-full w-full"
    />
  ) : null;
}
