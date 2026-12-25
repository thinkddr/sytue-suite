/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La región de quien mira una hoja: con qué coma, en qué idioma y con qué nombres de función
 * se escriben y se enseñan los números, las fechas y las fórmulas. Es la del idioma de la
 * interfaz, como en cualquier hoja de cálculo; lo guardado en la celda no depende de ella.
 * Todo lo demás está en `@sytue/formula`, que es la misma pieza que usan TEXT y la app nativa.
 */
import {
  cargarNombres,
  conMascara,
  formulaCanonica,
  formulaLocal,
  regionDe,
  textoConMascara,
  type Enmascarado,
  type RegionHoja,
} from '@sytue/formula/ligero';

export type MaskResult = Enmascarado;

/** El idioma de la página, que lo escribe el servidor. Sin página, el de los vectores. */
const idioma = (): string =>
  (typeof document === 'undefined' ? '' : document.documentElement.lang) || 'es';

let de = '';
let region = regionDe('es');

/** La región de esta página. */
export function regionHoja(): RegionHoja {
  const id = idioma();
  if (id !== de) region = regionDe((de = id));
  return region;
}

/** Trae los nombres de función de este idioma. Hasta entonces se usan los ingleses. */
export async function cargarRegion(): Promise<void> {
  const id = idioma();
  region = regionDe((de = id), await cargarNombres(id));
}

/** La fórmula de una regla, tal y como se teclea en este idioma, como se guarda; y su vuelta. */
export const formulaDeRegla = (f: string): string => formulaCanonica(f.trim(), regionHoja());
export const reglaVista = (f = ''): string => formulaLocal(f, regionHoja());

/** Aplica una máscara a un número. */
export const formatWithMask = (mask: string, n: number): MaskResult =>
  conMascara(mask, n, regionHoja());

/** Aplica una máscara a un texto: la sección de la «@», o el texto tal cual. */
export const formatTextWithMask = textoConMascara;
