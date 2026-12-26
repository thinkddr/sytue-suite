/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * BUSCAR PARA CENSURAR: un texto y los datos personales con forma propia, en todo el
 * documento. Marcar a mano cuarenta apariciones de un nombre es dejarse una. El motor
 * (`BuscarZonasPDF` en Go) da las zonas; aquí se eligen y pasan a ser marcas de censura
 * como las dibujadas: se ven sobre la página y nada se destruye hasta aplicarlas.
 */
import type { MarcaDeCensura } from './api';

/** Los patrones del motor (`patronesDeDatos`); es también el sufijo de su rótulo. */
export const PATRONES_CENSURA = ['identidad', 'iban', 'tarjeta', 'correo', 'telefono'] as const;
export type PatronCensura = (typeof PATRONES_CENSURA)[number];

export type Zona = [number, number, number, number];

/** Una aparición: su página (desde 0), lo que dice y sus rectángulos, uno por renglón. */
export interface ZonaEncontrada {
  /** -1: un marcador que no lleva a ninguna. */
  pagina: number;
  texto: string;
  zonas: Zona[];
  /** Lo que la rodea, si se pide con `contexto`. */
  antes?: string;
  despues?: string;
  /** Está en ese comentario (`anotaciones`) o en ese marcador (`indice`). */
  comentario?: number;
  marcador?: number;
  /** Se ve en la página porque lo pone un comentario (lo dice `enUnComentario`). */
  encima?: boolean;
}

export interface ZonasEncontradas {
  coincidencias: ZonaEncontrada[];
  /** Páginas donde puede quedar texto que se ve y no se ha podido buscar. */
  sin_texto: number[] | null;
  /** Se llegó al tope: quedan apariciones sin marcar. */
  hay_mas: boolean;
}

/** Una zona marcada: dibujada, encontrada o leída del documento. */
export type MarcaCensura = Omit<MarcaDeCensura, 'autor'>;

/** Las marcas de lo encontrado, menos las apariciones que se han descartado. */
export const marcasDe = (
  encontradas: readonly ZonaEncontrada[],
  descartadas: ReadonlySet<number>,
): MarcaCensura[] =>
  encontradas.flatMap((c, i) =>
    descartadas.has(i) ? [] : c.zonas.map((rect) => ({ pagina: c.pagina, rect })),
  );

/** Las que ya hay y las nuevas, sin repetir: buscar dos veces lo mismo no marca doble. */
export function anadirMarcas(
  ya: readonly MarcaCensura[],
  nuevas: readonly MarcaCensura[],
): MarcaCensura[] {
  const clave = (m: MarcaCensura) => `${m.pagina}:${m.rect.join()}`;
  const vistas = new Set(ya.map(clave));
  return [...ya, ...nuevas.filter((m) => !vistas.has(clave(m)))];
}
