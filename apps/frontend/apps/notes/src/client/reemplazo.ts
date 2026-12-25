/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Reemplazar en el cuaderno»: cambiar un texto por otro en el título y en el cuerpo de una
 * nota sin abrirla. Con la regla de «Buscar en la nota» (`tramosDe`), y nunca en la
 * dirección de un enlace. Lo puesto toma el formato de la primera letra que sustituye. Los mismos casos que Fyne (`testdata/reemplazo.json`).
 */
import { BLOQUE_DE_TEXTO, posicionesEn, tramosDe } from './en-nota.js';

interface Reemplazo {
  html: string;
  veces: number;
}

/** Lo mismo sobre un texto llano, que es lo que es un título. */
export function reemplazarEnTexto(
  texto: string,
  buscar: string,
  por: string,
  mayusculas: boolean,
): { texto: string; veces: number } {
  const donde = posicionesEn(texto, buscar, mayusculas);
  let salida = '';
  let desde = 0;
  for (const [a, b] of donde) {
    salida += texto.slice(desde, a) + por;
    desde = b;
  }
  return { texto: salida + texto.slice(desde), veces: donde.length };
}

export function reemplazarEnHtml(
  html: string,
  buscar: string,
  por: string,
  mayusculas: boolean,
): Reemplazo {
  if (!buscar.trim() || !html) return { html, veces: 0 };
  const caja = document.createElement('template');
  caja.innerHTML = html;
  const hallados = tramosDe(caja.content, buscar, mayusculas);
  // De atrás adelante: lo que queda por cambiar no se mueve de sitio.
  for (const tramos of hallados.toReversed())
    for (const [i, { nodo, a, b }] of [...tramos.entries()].reverse()) {
      nodo.replaceData(a, b - a, i === 0 ? por : '');
      if (nodo.length === 0) quitarVacio(nodo);
    }
  const veces = hallados.length;
  // Sin coincidencias, el de antes tal cual: volver a escribirlo podría cambiarle una comilla.
  return veces ? { html: caja.innerHTML, veces } : { html, veces };
}

/** Quita un texto que se ha quedado vacío y la negrita o el enlace que ya no envuelven nada. */
function quitarVacio(n: Node): void {
  const padre = n.parentNode;
  padre?.removeChild(n);
  if (padre instanceof Element && !padre.hasChildNodes() && !padre.matches(BLOQUE_DE_TEXTO))
    quitarVacio(padre);
}
