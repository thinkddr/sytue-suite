/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El estilo de una tabla del documento o de una caja, puesto en sus celdas. Al elegir uno se
 * reemplaza el aspecto que tuviera; al meter, quitar o mover filas y columnas se vuelve a repartir,
 * y los colores que haya puesto quien escribe se quedan. Espejo de `rico/estilo_tabla.go`.
 */
import { hex } from '../efectos';
import {
  aspectosDeTabla,
  ATRIBUTO_ESTILO_TABLA,
  coloresDelEstilo,
  conOrdenDeTabla,
  escribirEstiloDeTabla,
  leerEstiloDeTabla,
  type EstiloDeTabla,
} from '../estilosTabla';
import { tableGrid } from './exec';

const LADOS = ['top', 'right', 'bottom', 'left'] as const;

export const estiloDeTabla = (tabla: HTMLTableElement): EstiloDeTabla | null =>
  leerEstiloDeTabla(tabla.getAttribute(ATRIBUTO_ESTILO_TABLA));

/** La orden `tableStyle` sobre una tabla; false, no cambia nada. */
export function ponerEstiloDeTabla(tabla: HTMLTableElement, orden: string): boolean {
  const puesto = estiloDeTabla(tabla);
  const e = conOrdenDeTabla(puesto, orden);
  if (e === undefined || (e === null && !puesto)) return false;
  if (!orden.startsWith('parte:')) limpiar(tabla);
  if (e) {
    tabla.setAttribute(ATRIBUTO_ESTILO_TABLA, escribirEstiloDeTabla(e));
    repartirEstiloDeTabla(tabla);
  }
  return true;
}

/** Quita el aspecto de una tabla: el de su estilo, el que trajera de fuera y la cabecera alternada. */
function limpiar(tabla: HTMLTableElement): void {
  tabla.removeAttribute(ATRIBUTO_ESTILO_TABLA);
  tabla.removeAttribute('data-cabecera-alternada');
  for (const fila of Array.from(tabla.rows)) {
    quitar(fila, ['background', 'background-color']);
    for (const celda of Array.from(fila.cells)) {
      quitar(celda, ['background', 'background-color', 'color', 'font-weight', 'border']);
      // La letra blanca que un fichero pone en el texto y no en la celda no se leería sobre lo claro.
      for (const x of Array.from(celda.querySelectorAll<HTMLElement>('[style*="color"]')))
        if (hex(x.style.color) === 'FFFFFF') quitar(x, ['color']);
    }
  }
}

function quitar(el: HTMLElement, props: readonly string[]): void {
  for (const p of props) el.style.removeProperty(p);
  if (!el.getAttribute('style')) el.removeAttribute('style');
}

/** Vuelve a dar a cada celda lo que le toca por su sitio. Sin estilo no hace nada. */
export function repartirEstiloDeTabla(tabla: HTMLTableElement): void {
  const e = estiloDeTabla(tabla);
  if (!e) return;
  const sitios = [...tableGrid(tabla).values()];
  const columnas = Math.max(0, ...sitios.map((s) => s.c + s.cs));
  const suyos = coloresDelEstilo(e);
  aspectosDeTabla(e, sitios, tabla.rows.length, columnas).forEach((a, k) => {
    const { cell } = sitios[k]!;
    const poner = (prop: string, v: string): void => {
      if (v) cell.style.setProperty(prop, v);
      else cell.style.removeProperty(prop);
    };
    if (suyos.fondos.includes(hex(cell.style.backgroundColor)))
      poner('background-color', a.fondo && `#${a.fondo}`);
    if (suyos.tintas.includes(hex(cell.style.color))) poner('color', a.tinta && `#${a.tinta}`);
    poner('font-weight', a.negrita ? '700' : '');
    LADOS.forEach((lado, i) => {
      const [px, color] = a.bordes[i]!.split(' ');
      poner(`border-${lado}`, color ? `${px}px solid #${color}` : 'none');
    });
  });
}
