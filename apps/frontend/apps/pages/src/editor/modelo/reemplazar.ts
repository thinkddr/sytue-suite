/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Buscar y reemplazar en los textos de todo el sitio: páginas, cabecera, pie, componentes guardados,
 * formularios, tablas, menús y descripciones. Con la regla de búsqueda de la suite («reunion»
 * encuentra «Reunión») o al pie de la letra, y sin aplanar el formato de lo que hay alrededor.
 */

import type { Id, Idioma, Sitio, Textos, TextosRicos } from '@sytue/pages-render';
import { rangos } from '@sytue/i18n';
import { mapearSitio, type Lugar } from './textos';
import { sustituirRangos, textoDeTramos } from './tramos';

export interface Busqueda {
  buscar: string;
  reemplazo: string;
  /** Distinguir mayúsculas y acentos. */
  exacto: boolean;
}

export interface Coincidencia {
  /** Identifica el texto (su ruta en el IR y el idioma), para poder dejarlo fuera. */
  clave: string;
  pagina: Id | null;
  nodo: Id | null;
  idioma: Idioma;
  antes: string;
  despues: string;
  veces: number;
}

function donde(texto: string, { buscar, exacto }: Busqueda): [number, number][] {
  if (!exacto) return rangos(texto, buscar);
  const salida: [number, number][] = [];
  if (buscar === '') return salida;
  for (let i = texto.indexOf(buscar); i !== -1; i = texto.indexOf(buscar, i + buscar.length)) {
    salida.push([i, i + buscar.length]);
  }
  return salida;
}

/** El sitio con los cambios y la lista de lo que cambia (lo excluido sale en la lista igualmente). */
export function reemplazarTextos(
  ir: Sitio,
  busqueda: Busqueda,
  excluidas: ReadonlySet<string> = new Set(),
): { ir: Sitio; coincidencias: Coincidencia[] } {
  const coincidencias: Coincidencia[] = [];
  const anotar = (lugar: Lugar, idioma: string, antes: string, despues: string, veces: number) => {
    const clave = `${lugar.ruta}/${idioma}`;
    coincidencias.push({
      clave,
      pagina: lugar.pagina,
      nodo: lugar.nodo,
      idioma: idioma as Idioma,
      antes,
      despues,
      veces,
    });
    return !excluidas.has(clave);
  };
  const nuevo = mapearSitio(ir, {
    textos: (v, lugar) => {
      const salida: Textos = { ...v };
      let cambia = false;
      for (const [idioma, texto] of Object.entries(v)) {
        const sitios = donde(texto, busqueda);
        if (sitios.length === 0) continue;
        const despues = textoDeTramos(
          sustituirRangos([{ text: texto }], sitios, busqueda.reemplazo),
        );
        if (anotar(lugar, idioma, texto, despues, sitios.length)) {
          salida[idioma as Idioma] = despues;
          cambia = true;
        }
      }
      return cambia ? salida : v;
    },
    ricos: (v, lugar) => {
      const salida: TextosRicos = { ...v };
      let cambia = false;
      for (const [idioma, tramos] of Object.entries(v)) {
        const texto = textoDeTramos(tramos);
        const sitios = donde(texto, busqueda);
        if (sitios.length === 0) continue;
        const despues = sustituirRangos(tramos, sitios, busqueda.reemplazo);
        if (anotar(lugar, idioma, texto, textoDeTramos(despues), sitios.length)) {
          salida[idioma as Idioma] = despues;
          cambia = true;
        }
      }
      return cambia ? salida : v;
    },
  });
  return { ir: nuevo, coincidencias };
}
