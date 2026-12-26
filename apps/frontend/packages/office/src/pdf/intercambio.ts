/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los ficheros con los que los lectores de PDF se pasan respuestas y comentarios: XFDF, que
 * es texto, y FDF, que es binario. El motor lee los dos y los distingue por la cabecera.
 */

/** Lo que se puede elegir al importar. */
export const TIPOS_INTERCAMBIO =
  '.xfdf,application/vnd.adobe.xfdf,text/xml,.fdf,application/vnd.fdf';

/** El fichero como viaja en el cuerpo JSON: un FDF, en dataURL; un XFDF, como texto. */
export async function cuerpoDeIntercambio(
  f: Blob,
  comoDataURL: (f: Blob) => Promise<string>,
): Promise<{ fdf: string } | { xfdf: string }> {
  const cabecera = await f.slice(0, 1024).text();
  return cabecera.includes('%FDF-') ? { fdf: await comoDataURL(f) } : { xfdf: await f.text() };
}

/** Qué se hizo con cada comentario al traerlos (`ComentariosImportados` del motor). */
export interface ComentariosTraidos {
  nuevos: number;
  actualizados: number;
  iguales: number;
  omitidos: number;
}

/** Lo que diga el motor, venga de la cabecera del servicio o del dispositivo; si no, nada. */
export function comentariosTraidos(v: unknown): ComentariosTraidos | undefined {
  let o = v;
  if (typeof o === 'string') {
    try {
      o = JSON.parse(o);
    } catch {
      return undefined;
    }
  }
  if (typeof o !== 'object' || o === null) return undefined;
  const { nuevos, actualizados, iguales, omitidos } = o as Record<string, unknown>;
  const todos = [nuevos, actualizados, iguales, omitidos];
  if (!todos.every((n) => typeof n === 'number' && Number.isInteger(n) && n >= 0)) return undefined;
  return { nuevos, actualizados, iguales, omitidos } as ComentariosTraidos;
}
