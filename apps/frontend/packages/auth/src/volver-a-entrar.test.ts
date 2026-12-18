/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import { SIN_SESION, esSesionCaida, pideVolverAEntrar, sesionCaida } from './volver-a-entrar.js';

const respuesta = (estado: number, code?: string): Response =>
  Response.json(code ? { error: { code, message: 'x' } } : {}, { status: estado });

// Lo que pide haberse identificado hace poco lo dice con un código por cosa:
// `passkey_reauth` (añadir o quitar una passkey), `mfa_reauth` (activar el segundo
// factor o sacar códigos de recuperación) y `app_password_reauth` (crear una
// contraseña de aplicación, también la del perfil de Apple). Los tres se arreglan
// igual, volviendo a entrar; cualquier otro 403, o un 401, no.
// VISTO EN ROJO (2026-12-07): mfa_reauth no se reconocía y la interfaz lo enseñaba como «no se pudo».
// VISTO EN ROJO (2026-12-13): sin app_password_reauth en la lista, crear una contraseña de
// aplicación con la sesión vieja no se reconocía.
test('reconoce los códigos que piden volver a entrar, y solo esos', async () => {
  expect(await pideVolverAEntrar(respuesta(403, 'passkey_reauth'))).toBe(true);
  expect(await pideVolverAEntrar(respuesta(403, 'mfa_reauth'))).toBe(true);
  expect(await pideVolverAEntrar(respuesta(403, 'app_password_reauth'))).toBe(true);
  expect(await pideVolverAEntrar(respuesta(403, 'forbidden'))).toBe(false);
  expect(await pideVolverAEntrar(respuesta(403))).toBe(false);
  expect(await pideVolverAEntrar(respuesta(401, 'mfa_reauth'))).toBe(false);
  // Lee una copia: quien llama puede seguir leyendo el cuerpo.
  const r = respuesta(403, 'mfa_reauth');
  await pideVolverAEntrar(r);
  expect(((await r.json()) as { error: { code: string } }).error.code).toBe('mfa_reauth');
});

// Una sesión caída se arregla volviendo a entrar, no reescribiendo nada: el 401 del
// BFF sin sesión (`unauthenticated`), el de Sytue ID a un token que ya no vale
// (`unauthorized`) y el 401 sin cuerpo. Lo tecleado que no vale es otro 401 con su
// propio código, y tomarlo por sesión caída mandaría a entrar a quien solo se ha
// equivocado de contraseña (D25).
// VISTO EN ROJO (2026-12-13): con «cualquier 401 es sesión caída», wrong_password salía
// como sesión caída («Expected: false Received: true»); con solo `unauthenticated`, el
// `unauthorized` de Sytue ID no («Expected: true Received: false»).
test('reconoce la sesión caída, y no lo tecleado que no vale', async () => {
  expect(SIN_SESION).toBe('unauthenticated');
  expect(await sesionCaida(respuesta(401, SIN_SESION))).toBe(true);
  expect(await sesionCaida(respuesta(401, 'unauthorized'))).toBe(true);
  expect(await sesionCaida(new Response(null, { status: 401 }))).toBe(true);
  // La raíz también cuenta (`{ "error": "…" }` de texto no es el sobre).
  expect(await sesionCaida(Response.json({ code: SIN_SESION }, { status: 401 }))).toBe(true);
  expect(await sesionCaida(respuesta(401, 'wrong_password'))).toBe(false);
  expect(await sesionCaida(respuesta(401, 'mfa_not_verified'))).toBe(false);
  expect(await sesionCaida(respuesta(403, SIN_SESION))).toBe(false);
  expect(esSesionCaida(401, undefined)).toBe(true);
  expect(esSesionCaida(401, 'wrong_password')).toBe(false);
  expect(esSesionCaida(400, '')).toBe(false);
  // Lee una copia: quien llama puede seguir leyendo el cuerpo.
  const r = respuesta(401, 'unauthorized');
  await sesionCaida(r);
  expect(((await r.json()) as { error: { code: string } }).error.code).toBe('unauthorized');
});

// Las rutas antiguas de @sytue/auth y @sytue/office contestan sin sesión con el código
// como texto en `error` (`{ error: 'unauthenticated' }`), que `cuerpoDeError` no lee
// como código: cuenta como un 401 sin código, que también es sesión caída.
// VISTO EN ROJO (2026-12-13): sin el código vacío entre los de sesión caída,
// «Expected: true Received: false».
test('la forma antigua de «sin sesión» también es sesión caída', async () => {
  expect(await sesionCaida(Response.json({ error: SIN_SESION }, { status: 401 }))).toBe(true);
  expect(await sesionCaida(Response.json({ error: 'wrong_password' }, { status: 403 }))).toBe(
    false,
  );
});
