/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los ficheros que un cambio junta con el abierto, tal como los manda el estudio: los leen el
 * servidor (`pages/api/pdf-aplicar.ts`) y la bóveda (`dispositivo/aplicarLocal.ts`).
 */

/** Una ruta de Drive, o el PDF de lo que se ha pegado, en base64. */
export type Otro = string | { pdf: string };

/** Lo que se lee de ellos en el cuerpo de `pdf-aplicar`. */
export interface DelCuerpo {
  rutas?: unknown;
  carpetas?: unknown;
  marcadores?: unknown;
}

const texto = (v: unknown): string => (typeof v === 'string' ? v.trim() : '');
const lista = (v: unknown): unknown[] => (Array.isArray(v) ? v : []);

/**
 * Las `rutas` del cuerpo, sin las vacías ni la `propia`, cada una con lo suyo: su carpeta en una
 * cartera y su marcador al combinar. Vienen en otras listas y se filtran JUNTAS, o la que se salta
 * dejaría a las demás con lo de la anterior.
 */
export function losDemas(
  cuerpo: DelCuerpo,
  propia = '',
): { de: Otro; carpeta: string; marcador: string }[] {
  const carpetas = lista(cuerpo.carpetas);
  // El primer marcador es el del abierto.
  const marcadores = lista(cuerpo.marcadores).slice(1);
  return lista(cuerpo.rutas)
    .map((r, i) => {
      const pdf = r && typeof r === 'object' ? texto((r as { pdf?: unknown }).pdf) : '';
      const de: Otro = pdf ? { pdf } : texto(r);
      return { de, carpeta: texto(carpetas[i]), marcador: texto(marcadores[i]) };
    })
    .filter(({ de }) => de !== '' && de !== propia);
}

/** El campo `marcadores` del motor, si se han pedido: el del abierto y los de `otros`. */
export function marcadoresParaElMotor(
  cuerpo: DelCuerpo,
  otros: { marcador: string }[],
): { marcadores?: string } {
  if (!Array.isArray(cuerpo.marcadores)) return {};
  const todos = [texto(cuerpo.marcadores[0]), ...otros.map((o) => o.marcador)];
  return { marcadores: JSON.stringify(todos) };
}
