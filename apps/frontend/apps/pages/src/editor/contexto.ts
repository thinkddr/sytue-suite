/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que necesitan todos los editores de un bloque: el sitio, su idioma, sus ficheros y en qué
 * lengua habla la interfaz.
 */

import type { DatosRender, Id, Idioma, Sitio } from '@sytue/pages-render';
import type { Locale } from '@sytue/i18n';
import { t, type ClaveMensaje } from '../i18n/index.js';

export interface ContextoEditor {
  siteId: string;
  /** Idioma de la interfaz. */
  locale: Locale;
  ir: Sitio;
  /** Idioma del contenido que se está editando. */
  idioma: Idioma;
  paginaId: Id;
  datosRender: DatosRender;
  /** Vuelve a pedir los ficheros del sitio tras subir o borrar uno. */
  recargarRecursos: () => Promise<void>;
}

export type Traductor = (k: ClaveMensaje, p?: Record<string, string | number>) => string;

export const traductorDe =
  (locale: Locale): Traductor =>
  (k, p) =>
    t(locale, k, p);

/** El texto en el idioma pedido o, si falta, en el principal del sitio. */
export const enIdioma = (
  textos: Partial<Record<string, string>> | undefined,
  { idioma, ir }: Pick<ContextoEditor, 'idioma' | 'ir'>,
): string => textos?.[idioma] || textos?.[ir.languages.default] || '';

/** Alto táctil de los controles pequeños de un panel. */
export const TACTIL = 'pointer-coarse:min-h-[max(44px,2.75rem)]';
