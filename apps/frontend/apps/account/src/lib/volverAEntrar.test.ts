/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import { pideVolverAEntrar } from './volverAEntrar.js';

const respuesta = (estado: number, code?: string): Response =>
  Response.json(code ? { error: { code, message: 'x' } } : {}, { status: estado });

// Cambiar con qué se entra pide haberse identificado hace poco, con un código por
// cosa: `passkey_reauth` (añadir o quitar una passkey) y `mfa_reauth` (activar el
// segundo factor o sacar códigos de recuperación). Los dos se arreglan igual,
// volviendo a entrar; cualquier otro 403, o un 401, no.
// VISTO EN ROJO (2026-12-07): mfa_reauth no se reconocía y la interfaz lo enseñaba como «no se pudo».
test('reconoce los dos códigos que piden volver a entrar, y solo esos', async () => {
  expect(await pideVolverAEntrar(respuesta(403, 'passkey_reauth'))).toBe(true);
  expect(await pideVolverAEntrar(respuesta(403, 'mfa_reauth'))).toBe(true);
  expect(await pideVolverAEntrar(respuesta(403, 'forbidden'))).toBe(false);
  expect(await pideVolverAEntrar(respuesta(403))).toBe(false);
  expect(await pideVolverAEntrar(respuesta(401, 'mfa_reauth'))).toBe(false);
  // Lee una copia: quien llama puede seguir leyendo el cuerpo.
  const r = respuesta(403, 'mfa_reauth');
  await pideVolverAEntrar(r);
  expect(((await r.json()) as { error: { code: string } }).error.code).toBe('mfa_reauth');
});
