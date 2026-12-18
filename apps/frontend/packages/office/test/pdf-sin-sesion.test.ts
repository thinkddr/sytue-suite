/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * CertiPDF lee el código de un error en las formas con que contestan sus BFF: el texto
 * de los propios (`{ error: 'too_large' }`), el `code` en la raíz y el sobre de httpx, que
 * es el del 401 sin sesión desde D25 (`respuestaSinSesion`). Con el sobre entero tomado
 * por código, la sesión caída salía como un fallo genérico y no como volver a entrar.
 *
 * Ejecutar: `bun test`.
 */
import { afterEach, expect, test } from 'bun:test';
import { respuestaSinSesion } from '@sytue/auth/server';
import { ErrorPDF, firmas } from '../src/pdf/api';
import { mensajeDeError } from '../src/pdf/errores';
import type { DocsT } from '../src/i18n';

/** Devuelve la clave: lo que se mira es CUÁL elige, no su texto. */
const clave = ((k: string) => k) as unknown as DocsT;

const fetchOriginal = globalThis.fetch;
afterEach(() => {
  globalThis.fetch = fetchOriginal;
});

async function fallo(respuesta: Response): Promise<ErrorPDF> {
  globalThis.fetch = (async () => respuesta) as unknown as typeof fetch;
  try {
    await firmas.abrir('p1');
  } catch (e) {
    if (e instanceof ErrorPDF) return e;
    throw e;
  }
  throw new Error('no falló');
}

// VISTO EN ROJO (2026-12-14): con `codigo = j.code ?? j.error`, el código era el sobre
// entero (`{ code, message }`) y el mensaje, «[object Object]».
test('el 401 sin sesión es «vuelve a entrar», con el código del sobre', async () => {
  const e = await fallo(respuestaSinSesion());
  expect(e.codigo).toBe('unauthenticated');
  expect(e.estado).toBe(401);
  expect(e.message).toBe('Sign in again.');
  expect(mensajeDeError(e, clave, 'pdf.error.offline')).toBe('pdf.error.session');
});

// De no regresión: estas dos formas ya se leían con `j.code ?? j.error`, y pasar a
// `codigoDeError` no puede perderlas. VISTO EN ROJO (2026-12-14): con `codigoDeError`
// sin leer el `code` de la raíz, «Received: undefined» en vez de «pdf_password_required»;
// y sin leer el `error` de texto, en vez de «too_large».
test('los códigos de siempre: el texto del BFF y el `code` de la raíz', async () => {
  const texto = await fallo(Response.json({ error: 'too_large' }, { status: 413 }));
  expect(texto.codigo).toBe('too_large');
  expect(texto.message).toBe('too_large');
  const raiz = await fallo(
    Response.json({ code: 'pdf_password_required', message: 'x' }, { status: 400 }),
  );
  expect(raiz.codigo).toBe('pdf_password_required');
  expect(raiz.message).toBe('x');
});
