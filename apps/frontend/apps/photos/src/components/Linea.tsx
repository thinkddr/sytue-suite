/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cómo se dibuja lo que va encima de la foto: las líneas y los puntos por los que se coge.
 */
import type { JSX } from 'preact';
import type { Punto } from '../editor/pincelada.js';

/** Una línea que se ve sobre una foto clara y sobre una oscura. */
export function Linea({
  puntos: enPixeles,
  aTrazos = false,
}: {
  puntos: readonly Punto[];
  aTrazos?: boolean;
}): JSX.Element {
  const puntos = enPixeles.map((p) => p.join(',')).join(' ');
  return (
    <>
      <polyline
        points={puntos}
        fill="none"
        stroke="black"
        stroke-opacity="0.6"
        stroke-width="3"
        vector-effect="non-scaling-stroke"
      />
      <polyline
        points={puntos}
        fill="none"
        stroke="white"
        stroke-width="1.25"
        stroke-dasharray={aTrazos ? '5 4' : undefined}
        vector-effect="non-scaling-stroke"
      />
    </>
  );
}

export const ASA =
  'absolute grid size-6 -translate-x-1/2 -translate-y-1/2 cursor-move touch-none place-items-center pointer-coarse:size-[max(44px,2.75rem)]';
export const PUNTO_DE_ASA = 'size-3 rounded-full bg-white shadow-[0_0_2px_rgba(0,0,0,0.8)]';
