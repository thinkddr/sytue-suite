/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La firma dentro del cuerpo del redactor: ponerla y cambiarla por otra. Las firmas en sí
 * y a qué dirección va cada una, en `enElDispositivo.ts`.
 */
import { textToHtml } from './richtext.js';

/** El bloque que se añade al cuerpo, con el separador de siempre («-- »). */
export const bloqueDeFirma = (firma: string): string =>
  firma.trim() ? `<br><br>${textToHtml(`-- \n${firma}`)}` : '';

/** Como lo devuelve el editor: el navegador reescribe comillas y entidades a su modo. */
function normalizar(html: string): string {
  const caja = document.createElement('div');
  caja.innerHTML = html;
  return caja.innerHTML;
}

/**
 * El cuerpo con `nueva` en el sitio de `anterior`, o `null` si no hay que tocarlo.
 *
 * `anterior` es la que se puso al abrir (`null`, no se sabe: un borrador reabierto). Si la
 * persona la ha retocado o borrado, cambiar de dirección «De» la deja como está; elegirla
 * a mano (`elegida`) la añade al final, que es lo que se ha pedido.
 */
export function cambiarFirma(
  html: string,
  anterior: string | null,
  nueva: string,
  elegida: boolean,
): string | null {
  const cuerpo = normalizar(html);
  const vieja = anterior === null ? null : normalizar(bloqueDeFirma(anterior));
  const sitio = vieja === null ? -1 : vieja === '' ? cuerpo.length : cuerpo.lastIndexOf(vieja);
  if (sitio >= 0)
    return cuerpo.slice(0, sitio) + bloqueDeFirma(nueva) + cuerpo.slice(sitio + vieja!.length);
  return elegida ? cuerpo + bloqueDeFirma(nueva) : null;
}
