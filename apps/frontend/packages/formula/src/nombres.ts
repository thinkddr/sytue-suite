/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cómo se llama cada función en el idioma de quien escribe: SUM es SUMA, SOMME o SUMMER. La
 * celda guarda siempre el inglés (ver entrada.ts). Cada idioma es un trozo aparte que solo
 * baja quien lo usa; los que no están aquí usan los nombres en inglés, como en las hojas de
 * cálculo que conocen.
 *
 * Go tiene la misma lista (apps/nucleo/formula/nombres_de_funcion.json): la escribe
 * scripts/entradas.ts.
 */
export type NombresLocales = Readonly<Record<string, string>>;

type Modulo = { default: string };
const TROZOS: Readonly<Record<string, () => Promise<Modulo>>> = {
  da: () => import('./nombres/da.js'),
  de: () => import('./nombres/de.js'),
  es: () => import('./nombres/es.js'),
  fi: () => import('./nombres/fi.js'),
  fr: () => import('./nombres/fr.js'),
  hu: () => import('./nombres/hu.js'),
  it: () => import('./nombres/it.js'),
  nb: () => import('./nombres/nb.js'),
  nl: () => import('./nombres/nl.js'),
  pl: () => import('./nombres/pl.js'),
  pt: () => import('./nombres/pt.js'),
  sv: () => import('./nombres/sv.js'),
};

/** Los idiomas que tienen nombres propios. */
export const IDIOMAS_CON_NOMBRES: readonly string[] = Object.keys(TROZOS);

/** La lista «inglés aquí inglés aquí…» como tabla. */
export function nombresDeLista(lista: string): NombresLocales {
  const p = lista.trim().split(/\s+/);
  const out: Record<string, string> = {};
  for (let i = 0; i + 1 < p.length; i += 2) out[p[i]!] = p[i + 1]!;
  return out;
}

const CARGADOS = new Map<string, NombresLocales>();

/** Los nombres de un idioma: inglés → el de aquí. Vacío donde se usan los ingleses. */
export async function cargarNombres(idioma: string): Promise<NombresLocales> {
  const id = idioma.toLowerCase().split(/[-_]/)[0]!;
  const ya = CARGADOS.get(id);
  if (ya) return ya;
  const m = await TROZOS[id]?.();
  const nombres = m ? nombresDeLista(m.default) : {};
  CARGADOS.set(id, nombres);
  return nombres;
}
