/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El mensaje tal como llegó, para leerlo sin bajarlo: cabeceras a un lado y el resto al
 * otro. Es texto y como texto se pinta; aquí solo se corta, y se quitan los controles que
 * descolocarían la vista.
 *
 * Gemelo de `PartirOriginal` en `apps/fyne/apps/mail/original.go`; los casos, en
 * `apps/fyne/apps/mail/testdata/original.json`.
 */

/** Más de esto no se pinta: un adjunto en base64 de 20 MB no lo lee nadie. */
export const TOPE_ORIGINAL = 200_000;

export interface Original {
  cabeceras: string;
  cuerpo: string;
  /** Es más largo de lo que se enseña. */
  cortado: boolean;
}

export function partirOriginal(datos: Uint8Array, tope = TOPE_ORIGINAL): Original {
  const crudo = new TextDecoder().decode(datos.subarray(0, tope));
  const limpio = crudo
    .replace(/\r\n?/g, '\n')
    // eslint-disable-next-line no-control-regex -- quitar controles es justo lo que se busca
    .replace(/[\u0000-\u0008\u000b-\u001f\u007f]/g, '·');
  const corte = limpio.indexOf('\n\n');
  return {
    cabeceras: (corte < 0 ? limpio : limpio.slice(0, corte)).trimEnd(),
    cuerpo: corte < 0 ? '' : limpio.slice(corte + 2),
    cortado: datos.length > tope,
  };
}
