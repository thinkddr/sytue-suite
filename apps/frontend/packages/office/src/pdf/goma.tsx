/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La goma: quita de lo dibujado a mano lo que toca, y parte el trazo si pasa por medio. Lo
 * hace el motor al soltarla (`borrar-trazos`). Fyne: `borrarTrazos` en `sobrelahoja.go`.
 */
import { aPDF, type Pagina } from './api';
import { useVista } from './vista';

type Punto = [number, number];

/** Los que admite el motor de una vez. */
export const MAX_PUNTOS = 2000;

/** En puntos, con ese grosor en la cinta. */
export const radioDeGoma = (grosor: number): number => 2 * grosor + 2;

/** Los de un trazo que se separan al menos `paso`, y el último. */
export function pocosPuntos(trazo: readonly Punto[], paso: number): Punto[] {
  const out: Punto[] = [];
  trazo.forEach((q, i) => {
    const a = out.at(-1);
    if (!a || i === trazo.length - 1 || Math.hypot(q[0] - a[0], q[1] - a[1]) >= paso) out.push(q);
  });
  return out.length > MAX_PUNTOS ? pocosPuntos(out, paso * 2) : out;
}

/** Por dónde ha pasado, como lo pide el motor. Un toque también borra. */
export function pasada(pagina: Pagina, trazo: readonly Punto[], grosor: number) {
  const radio = radioDeGoma(grosor);
  return {
    pagina: pagina.numero - 1,
    puntos: pocosPuntos(trazo, radio / 8).map(([x, y]) => aPDF(pagina, x, y)),
    radio,
  };
}

/** Lo que se va llevando, tapado a medias con el papel, y la goma donde está. */
export function RastroDeGoma({ trazo, grosor }: { trazo: readonly Punto[]; grosor: number }) {
  const papel = useVista()?.papel.hoja.background ?? '#ffffff';
  const radio = radioDeGoma(grosor);
  const [x, y] = trazo.at(-1)!;
  return (
    <g data-goma>
      <polyline
        points={[trazo[0]!, ...trazo].map((q) => q.join()).join(' ')}
        fill="none"
        stroke={papel}
        stroke-opacity={0.8}
        stroke-width={2 * radio}
        stroke-linecap="round"
        stroke-linejoin="round"
      />
      <circle
        cx={x}
        cy={y}
        r={radio}
        fill="none"
        stroke="#888888"
        vector-effect="non-scaling-stroke"
      />
    </g>
  );
}
