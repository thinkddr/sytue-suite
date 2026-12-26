/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Qué adjuntos se ven sin bajarlos y cómo. Lo que no está aquí, se descarga.
 *
 * Lo manda cualquiera, así que se elige lo que NO puede hacer nada: imágenes de mapa de
 * bits, un PDF dibujado por nuestro motor y texto. El HTML y el SVG se ven como texto: son
 * documentos con código, no fotos.
 *
 * Gemelo de `tipoDeVista` en `apps/fyne/apps/mail/vista_previa.go`; los casos, en
 * `apps/fyne/apps/mail/testdata/vista-previa.json`.
 */
export type TipoDeVista = 'imagen' | 'pdf' | 'texto';

/** Más grande no se abre aquí: descifrarlo y dibujarlo pararía la página. */
export const TOPE_VISTA = 25 * 1024 * 1024;
/** De un texto se enseña el principio: nadie lee aquí un volcado de cien megas. */
export const TOPE_TEXTO = 200_000;

const IMAGEN = /^image\/(?:p?jpe?g|(?:x-)?png|gif|webp|bmp)$/;
const TEXTO = /^text\/|^application\/(?:json|xml|x-yaml|yaml|javascript|sql)$|\+(?:xml|json)$/;
const POR_EXTENSION: Record<string, string> = {
  jpg: 'image/jpeg',
  jpeg: 'image/jpeg',
  png: 'image/png',
  gif: 'image/gif',
  webp: 'image/webp',
  bmp: 'image/bmp',
  pdf: 'application/pdf',
};
const EXTENSIONES_DE_TEXTO = new Set(
  'txt csv tsv md log json xml html htm svg css js ts yml yaml ini toml sql ics vcf eml'.split(' '),
);

/** El tipo MIME sin parámetros; el genérico se sustituye por el que dice la extensión. */
export function tipoReal(nombre: string, tipo: string): string {
  const mime = tipo.split(';')[0]!.trim().toLowerCase();
  if (mime && mime !== 'application/octet-stream') return mime;
  const extension = nombre.slice(nombre.lastIndexOf('.') + 1).toLowerCase();
  if (!nombre.includes('.')) return mime;
  return POR_EXTENSION[extension] ?? (EXTENSIONES_DE_TEXTO.has(extension) ? 'text/plain' : mime);
}

export function tipoDeVista(nombre: string, tipo: string): TipoDeVista | null {
  const mime = tipoReal(nombre, tipo);
  if (IMAGEN.test(mime)) return 'imagen';
  if (mime === 'application/pdf') return 'pdf';
  return TEXTO.test(mime) ? 'texto' : null;
}
