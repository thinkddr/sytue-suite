/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Una sola pieza para leer el código de un error de la suite. Va sola en su módulo,
 * sin nada del cliente HTTP, para que la importen también quienes no deben arrastrarlo
 * (la bóveda de `@sytue/offline` y su código corto de fallo), por
 * `@sytue/api-clients/codigo-de-error`. Antes cada uno tenía su copia, y ya no
 * coincidían en qué manda cuando un cuerpo trae un `error` de texto y un `code` en la
 * raíz.
 */

/**
 * El código de error de un cuerpo YA LEÍDO, en cualquiera de las formas con que
 * contestan los BFF de la suite: el sobre de httpx (`{ error: { code } }`, el de
 * `respuestaSinSesion`), el `error` como texto en la raíz (`{ error: 'too_large' }`, la
 * de los errores propios de muchos BFF) y el `code` en la raíz, que manda sobre ese texto
 * como en `cuerpoDeError`.
 *
 * Para quien traduce el código en el navegador. Cada pantalla leía UNA de las formas:
 * el asistente de la ofimática solo el texto y CertiPDF tomaba el sobre entero por
 * código, así que al pasar el 401 sin sesión al sobre (D25) la sesión caída habría
 * salido como un fallo genérico en vez de como volver a entrar.
 */
export function codigoDeError(cuerpo: unknown): string | undefined {
  if (!cuerpo || typeof cuerpo !== 'object') return undefined;
  const { error, code } = cuerpo as { error?: unknown; code?: unknown };
  // El mismo orden que `cuerpoDeError`: el sobre, luego el `code` de la raíz.
  if (error && typeof error === 'object') {
    const delSobre = (error as { code?: unknown }).code;
    if (typeof delSobre === 'string') return delSobre;
  }
  if (typeof code === 'string') return code;
  return typeof error === 'string' ? error : undefined;
}
