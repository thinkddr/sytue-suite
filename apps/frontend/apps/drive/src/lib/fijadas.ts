/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las carpetas fijadas en el menú lateral. En este navegador se guardan, por persona, solo
 * sus ids: el nombre de una carpeta va cifrado y no puede quedar escrito en claro. Los
 * nombres los pone el explorador con la bóveda abierta y viven en memoria; al cerrarla se
 * van. Pareja de `apps/fyne/apps/drive/fijadas.go`.
 */
import { useEffect, useState } from 'preact/hooks';

export interface Fijada {
  id: string;
  nombre: string;
}

export const MAX_FIJADAS = 20;
const clave = (persona: string): string => `sytue.drive.${persona}.fijadas`;

export function leerFijadas(persona: string): string[] {
  try {
    const x: unknown = JSON.parse(localStorage.getItem(clave(persona)) ?? '[]');
    return Array.isArray(x)
      ? x.filter((v): v is string => typeof v === 'string' && v !== '').slice(0, MAX_FIJADAS)
      : [];
  } catch {
    return [];
  }
}

export function guardarFijadas(persona: string, ids: readonly string[]): void {
  try {
    localStorage.setItem(clave(persona), JSON.stringify(ids.slice(0, MAX_FIJADAS)));
  } catch {
    // Sin almacenamiento (ventana privada) valen hasta recargar.
  }
}

/** Pone o quita una. Con el tope lleno sale la más antigua. */
export function alternarFijada(ids: readonly string[], id: string): string[] {
  return ids.includes(id) ? ids.filter((x) => x !== id) : [...ids, id].slice(-MAX_FIJADAS);
}

let abiertas: readonly Fijada[] = [];
const oyentes = new Set<() => void>();

/** Las que el explorador ha encontrado en la bóveda, con su nombre. */
export function publicarFijadas(lista: readonly Fijada[]): void {
  abiertas = lista;
  for (const avisar of oyentes) avisar();
}

export function useFijadas(): readonly Fijada[] {
  const [lista, setLista] = useState(abiertas);
  useEffect(() => {
    const avisar = (): void => setLista(abiertas);
    avisar();
    oyentes.add(avisar);
    return () => void oyentes.delete(avisar);
  }, []);
  return lista;
}
