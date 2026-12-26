/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { DocsKey } from '../i18n';

/**
 * Nombres de anotación que sabemos traducir. Un PDF puede traer un subtipo que
 * no esté en la lista —los hay propios de un fabricante—, y en ese caso se
 * enseña tal cual en vez de una clave sin traducir, que es peor que el nombre
 * técnico.
 */
const TIPOS_CONOCIDOS = new Set([
  'Highlight',
  'Underline',
  'StrikeOut',
  'Squiggly',
  'Text',
  'Ink',
  'Square',
  'Circle',
  'Line',
  'Polygon',
  'PolyLine',
  'Caret',
  'FileAttachment',
  'FreeText',
  'Stamp',
]);

/** Cómo se llama ese comentario. */
export function claveDeTipo(tipo: string): DocsKey {
  return (TIPOS_CONOCIDOS.has(tipo) ? `pdf.kind.${tipo}` : 'pdf.kind.Text') as DocsKey;
}
