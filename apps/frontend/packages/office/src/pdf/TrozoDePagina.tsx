/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { Pagina } from './api';

/** Un trozo de la página: el dibujo entero, corrido dentro de una caja con la forma de `zona`. */
export function TrozoDePagina({
  pagina,
  zona,
  dibujo,
}: {
  pagina: Pagina;
  /** En las medidas del dibujo (`rectEnSVG`). */
  zona: { x: number; y: number; ancho: number; alto: number };
  /** Como dirección de una imagen (`svgComoURL`). */
  dibujo: string;
}) {
  return (
    <img
      src={dibujo}
      alt=""
      draggable={false}
      class="absolute max-w-none"
      style={{
        width: `${(pagina.ancho / zona.ancho) * 100}%`,
        height: `${(pagina.alto / zona.alto) * 100}%`,
        left: `${(-zona.x / zona.ancho) * 100}%`,
        top: `${(-zona.y / zona.alto) * 100}%`,
      }}
    />
  );
}
