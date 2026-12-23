/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Índice de legibilidad del recuento: la facilidad de lectura de Flesch con los pesos de cada
 * idioma (en español, Fernández Huerta). Las sílabas se cuentan por núcleos vocálicos: es una
 * aproximación, suficiente para una escala de cien puntos y sin diccionario que descargar.
 * Un idioma sin fórmula publicada no da cifra: la de otro sería un número inventado.
 *
 * Mismos vectores que la app nativa: `test/vectores/docus-funciones.json`
 * (`apps/fyne/editor/legibilidad.go`).
 */

/** `[base, por palabras/frase, por sílabas/palabra]`. */
const FORMULAS: Readonly<Record<string, readonly [number, number, number]>> = {
  es: [206.84, 1.02, 60], // Fernández Huerta, 1959
  en: [206.835, 1.015, 84.6], // Flesch, 1948
  de: [180, 1, 58.5], // Amstad, 1978
  fr: [207, 1.015, 73.6], // Kandel y Moles, 1958
  nl: [206.84, 0.93, 77], // Douma, 1960
  it: [206, 1, 65], // Franchina y Vacca, 1972
  pt: [248.835, 1.015, 84.6], // Martins y otros, 1996
};

/** Las bandas de INFLESZ (Barrio-Cantalejo, 2008), de más fácil a más difícil. */
export type Banda = 'muyFacil' | 'facil' | 'normal' | 'dificil' | 'muyDificil';

export interface Legibilidad {
  /** De 0 a 100: más alto, más fácil. */
  indice: number;
  banda: Banda;
  palabrasPorFrase: number;
}

const PALABRA = /[\p{L}\p{M}]+(?:['’][\p{L}\p{M}]+)*/gu;
const VOCALES = 'aeiouyàáâãäåæèéêëìíîïòóôõöøœùúûüýÿ';
/** Las que no forman diptongo entre sí, en los idiomas que separan «a-é-re-o». */
const FUERTES = 'aeoàáâãäèéêëìíòóôõöùú';

/** Las sílabas de una palabra, al menos una. */
export function silabas(palabra: string, idioma: string): number {
  const p = palabra.normalize('NFC').toLowerCase();
  const separa = idioma === 'es' || idioma === 'it' || idioma === 'pt';
  let n = 0;
  let previa = ''; // la vocal anterior del mismo grupo
  let grupo = 0;
  const cerrar = (): void => {
    if (previa) n += separa ? Math.max(1, grupo) : 1;
    previa = '';
    grupo = 0;
  };
  for (const c of p) {
    if (!VOCALES.includes(c)) {
      cerrar();
      continue;
    }
    // «ão», «õe»: en portugués la nasal y lo que la sigue son una sílaba.
    if (FUERTES.includes(c) && previa !== 'ã' && previa !== 'õ') grupo++;
    previa = c;
  }
  cerrar();
  // La e final muda: «phrase», «fable» no (la l la sostiene en inglés).
  if (n > 1 && idioma === 'en' && /[^aeiouy]e$/.test(p) && !/[^aeiouy]le$/.test(p)) n--;
  if (n > 1 && idioma === 'fr' && /[^aeiouyàâéèêëîïôùûü](?:e|es|ent)$/.test(p)) n--;
  return Math.max(1, n);
}

/** El índice de un texto, o null si el idioma no tiene fórmula o no hay palabras. */
export function legibilidad(texto: string, idioma: string): Legibilidad | null {
  const base = idioma.toLowerCase().split('-')[0]!;
  const f = FORMULAS[base];
  if (!f) return null;
  let palabras = 0;
  let nSilabas = 0;
  let frases = 0;
  // Un párrafo sin punto —un título, un elemento de lista— también es una frase.
  for (const frase of texto.split(/[.!?…]+(?=\s|$|["'»”’)])|\n+/u)) {
    const ps = frase.match(PALABRA);
    if (!ps) continue;
    frases++;
    palabras += ps.length;
    for (const p of ps) nSilabas += silabas(p, base);
  }
  if (palabras === 0) return null;
  const porFrase = palabras / frases;
  const bruto = f[0] - f[1] * porFrase - (f[2] * nSilabas) / palabras;
  const indice = Math.round(Math.min(100, Math.max(0, bruto)));
  const banda: Banda =
    indice >= 80
      ? 'muyFacil'
      : indice >= 65
        ? 'facil'
        : indice >= 55
          ? 'normal'
          : indice >= 40
            ? 'dificil'
            : 'muyDificil';
  return { indice, banda, palabrasPorFrase: Math.round(porFrase * 10) / 10 };
}
