// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos
import { escapar } from './captura.js';
import type { T } from '../i18n/index.js';

export const PLANTILLAS = ['journal', 'meeting', 'plan'] as const;
export type Plantilla = (typeof PLANTILLAS)[number];

/** Una nota editable, con HTML del editor de Notes, también legible en Fyne. */
export function contenidoPlantilla(p: Plantilla, t: T): string {
  const prioridades = `<h2>${escapar(t('template.priorities'))}</h2><ul><li></li></ul>`;
  const notas = `<h2>${escapar(t('note.newText'))}</h2><p></p>`;
  const siguientes = `<h2>${escapar(t('template.next'))}</h2><div class="task-row"><input type="checkbox"><span></span></div>`;
  return p === 'meeting' ? notas + siguientes : prioridades + notas + siguientes;
}

/** Los datos que una plantilla propia deja por rellenar. Sus nombres no se traducen: la
 *  misma plantilla sirve en cualquier idioma, en la web y en Fyne. */
export const DATOS_DE_PLANTILLA = ['date', 'time', 'weekday', 'notebook'] as const;
export type DatosDePlantilla = Record<(typeof DATOS_DE_PLANTILLA)[number], string>;

/** Los de ahora: la fecha larga con la que se titula un día, la hora de 24 h y el día. */
export function datosDePlantilla(
  idioma: string,
  cuaderno: string,
  ahora = new Date(),
): DatosDePlantilla {
  const dos = (n: number) => String(n).padStart(2, '0');
  return {
    date: ahora.toLocaleDateString(idioma, { day: 'numeric', month: 'long', year: 'numeric' }),
    time: `${dos(ahora.getHours())}:${dos(ahora.getMinutes())}`,
    weekday: ahora.toLocaleDateString(idioma, { weekday: 'long' }),
    notebook: cuaderno,
  };
}

/**
 * El texto de una plantilla con sus `{{date}}`, `{{time}}`, `{{weekday}}` y `{{notebook}}`
 * cambiados por su valor. En el cuerpo (`html`) se escapan: el nombre de un cuaderno puede
 * llevar un `<`. Uno desconocido se queda como está. Los casos, `plantilla_datos.json`.
 */
export function rellenarPlantilla(texto: string, datos: DatosDePlantilla, html: boolean): string {
  return texto.replace(
    /\{\{(?:\s|&nbsp;)*(date|time|weekday|notebook)(?:\s|&nbsp;)*\}\}/g,
    (_, k: keyof DatosDePlantilla) => (html ? escapar(datos[k]) : datos[k]),
  );
}
