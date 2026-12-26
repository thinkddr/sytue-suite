/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Buscar en lo que ya está en pantalla: carpetas y etiquetas por su nombre, y palabras
 * dentro de una conversación. Con la regla de coincidencia de la suite (`plegar`), y todo
 * en el dispositivo.
 *
 * Gemelos de `OrdenarDestinos` y `BuscarEnTexto` en `apps/fyne/apps/mail`; los casos, en
 * `apps/fyne/apps/mail/testdata/ir-a.json` y `buscar-en-conversacion.json`.
 */

import { plegar, rangos } from '@sytue/i18n';

/** Los índices de los nombres que encajan: primero los que empiezan así, luego el resto. */
export function ordenarDestinos(nombres: readonly string[], consulta: string): number[] {
  const q = plegar(consulta.trim());
  const plegados = nombres.map(plegar);
  const empiezan: number[] = [];
  const contienen: number[] = [];
  plegados.forEach((n, i) => {
    if (n.startsWith(q)) empiezan.push(i);
    else if (n.includes(q)) contienen.push(i);
  });
  return [...empiezan, ...contienen];
}

export interface Fragmento {
  antes: string;
  coincide: string;
  despues: string;
}

/** Cuántas letras se enseñan a cada lado de lo encontrado. */
export const ALREDEDOR = 40;
const TOPE_FRAGMENTOS = 20;
/** Con una letra coincide casi todo. */
export const MINIMO_BUSCADO = 2;

/** Dónde sale `consulta` en `texto`: cuántas veces y los primeros trozos, con lo de al lado. */
export function buscarEnTexto(
  texto: string,
  consulta: string,
): { total: number; fragmentos: Fragmento[] } {
  const q = consulta.trim().replace(/\s+/gu, ' ');
  if (Array.from(plegar(q)).length < MINIMO_BUSCADO) return { total: 0, fragmentos: [] };
  const junto = texto.trim().replace(/\s+/gu, ' ');
  const sitios = rangos(junto, q);
  return {
    total: sitios.length,
    fragmentos: sitios.slice(0, TOPE_FRAGMENTOS).map(([desde, hasta]) => ({
      // Por letras y no por posiciones: a medias de un emoji saldría un cuadrado.
      antes: Array.from(junto.slice(0, desde)).slice(-ALREDEDOR).join(''),
      coincide: junto.slice(desde, hasta),
      despues: Array.from(junto.slice(hasta, hasta + 2 * ALREDEDOR))
        .slice(0, ALREDEDOR)
        .join(''),
    })),
  };
}
