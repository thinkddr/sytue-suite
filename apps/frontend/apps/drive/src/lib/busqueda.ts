/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Afinar una búsqueda por fecha, por tamaño y a la carpeta abierta. Se filtra aquí, sobre
 * lo encontrado: el servicio no ve los ficheros de la bóveda. La nativa hace lo mismo
 * (`apps/fyne/apps/drive/busqueda.go`), con los casos de su `testdata/mejoras.json`.
 */

export const FECHAS_BUSQUEDA = ['siempre', 'hoy', 'semana', 'mes', 'anio'] as const;
export type FechaBusqueda = (typeof FECHAS_BUSQUEDA)[number];
export const TAMANOS_BUSQUEDA = ['todos', 'pequeno', 'mediano', 'grande'] as const;
export type TamanoBusqueda = (typeof TAMANOS_BUSQUEDA)[number];

export interface FiltroBusqueda {
  fecha: FechaBusqueda;
  tamano: TamanoBusqueda;
  /** Solo lo que cuelga de la carpeta abierta. */
  aqui: boolean;
}
export const SIN_FILTRO: FiltroBusqueda = { fecha: 'siempre', tamano: 'todos', aqui: false };
export const filtrando = (f: FiltroBusqueda): boolean =>
  f.fecha !== 'siempre' || f.tamano !== 'todos' || f.aqui;

const MB = 1024 * 1024;

/** Desde cuándo cuenta: hoy desde las cero horas de aquí; lo demás, días hacia atrás. */
function desde(fecha: FechaBusqueda, ahora: Date): Date | null {
  const d = new Date(ahora);
  d.setHours(0, 0, 0, 0);
  if (fecha === 'siempre') return null;
  if (fecha === 'semana') d.setDate(d.getDate() - 6);
  else if (fecha === 'mes') d.setDate(d.getDate() - 29);
  else if (fecha === 'anio') d.setMonth(0, 1);
  return d;
}

export function pasaFiltro(
  el: { path: string; isDirectory: boolean; size?: number; modifiedAt?: string },
  filtro: FiltroBusqueda,
  carpeta: string,
  ahora: Date,
): boolean {
  const limite = desde(filtro.fecha, ahora);
  if (limite) {
    // Sin fecha no se sabe: no pasa, que es lo que se espera de «modificado hoy».
    const cuando = el.modifiedAt ? new Date(el.modifiedAt).getTime() : NaN;
    if (!(cuando >= limite.getTime())) return false;
  }
  if (filtro.tamano !== 'todos') {
    // Una carpeta no tiene tamaño propio.
    if (el.isDirectory || el.size === undefined) return false;
    if (filtro.tamano === 'pequeno' && el.size >= MB) return false;
    if (filtro.tamano === 'mediano' && (el.size < MB || el.size > 100 * MB)) return false;
    if (filtro.tamano === 'grande' && el.size <= 100 * MB) return false;
  }
  return !filtro.aqui || carpeta === '/' || el.path.startsWith(carpeta + '/');
}
