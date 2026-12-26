/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * INSERTAR Y REEMPLAZAR PÁGINAS («Organizar»). Insertar pone, detrás de la página que se
 * diga, hojas en blanco, copias de las del documento o páginas de los PDF e imágenes de
 * Drive que se escriben; reemplazar pone estas últimas en el sitio de las que se quitan.
 * El documento sigue siendo el mismo —marcadores, rótulos, adjuntos, protección—, a
 * diferencia de «Combinar», que hace uno nuevo con varios.
 */

/** De dónde salen las páginas nuevas; es también el sufijo de su rótulo. */
export const ORIGENES_INSERTAR = ['blank', 'copy', 'files'] as const;
export type OrigenInsertar = (typeof ORIGENES_INSERTAR)[number];

/** `de`: solo esas páginas de cada fichero; vacío, todas. */
const deCadaUno = (de: string): Record<string, string> => (de.trim() ? { de: de.trim() } : {});

/** Lo que se manda al motor (`ApplyPageInsertion` en Go): solo lo de la opción elegida. */
export function camposDeInsertar(
  origen: OrigenInsertar,
  tras: string,
  cuantas: string,
  paginas: string,
  de: string,
): Record<string, string> {
  return {
    tras: tras.trim(),
    ...(origen === 'blank' ? { blancas: cuantas.trim() } : {}),
    ...(origen === 'copy' ? { paginas } : {}),
    ...(origen === 'files' ? deCadaUno(de) : {}),
  };
}

/** `conservar`: los campos, enlaces y comentarios de las páginas que se quitan se quedan. */
export function camposDeReemplazar(
  paginas: string,
  de: string,
  conservar: boolean,
): Record<string, string> {
  return { paginas, ...deCadaUno(de), ...(conservar ? { conservar: '1' } : {}) };
}
