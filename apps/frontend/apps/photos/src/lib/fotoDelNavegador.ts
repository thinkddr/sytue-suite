/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Aparte de `visionIA.ts` para poder probarse: aquel lee el entorno del servidor al
 * cargarse, y esta comprobación no depende de él.
 */

/** El tope de la imagen en la petición de IA (`AI_MAX_CONTEXT_BYTES`), ya en base64. */
const MAX_IMAGEN = 256 * 1024;

/**
 * La foto que manda el propio navegador, ya reducida (ADR 0098): la de la bóveda, que el
 * servidor no puede abrir. Se comprueba que es un JPEG en base64 y que cabe; no se guarda
 * en ningún sitio ni se apunta. `null` si no vale.
 */
export function fotoDelNavegador(imagen: unknown): string | null {
  if (typeof imagen !== 'string' || imagen.length > MAX_IMAGEN) return null;
  // `/9j/` es FF D8 FF, con lo que empieza todo JPEG.
  if (!imagen.startsWith('/9j/') || imagen.length % 4 !== 0) return null;
  return /^[A-Za-z0-9+/]+={0,2}$/.test(imagen) ? imagen : null;
}
