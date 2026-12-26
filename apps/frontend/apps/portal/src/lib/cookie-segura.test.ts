/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La cookie de sesión del portal lleva `Secure` en los mismos despliegues que antes de
 * montar el BFF con la pieza común (`cookiesSeguras`, D25). El portal la decide con
 * `SYTUE_SECURE_COOKIES`; si cambiara de variable, cambiaría el nombre de la cookie
 * (`__Host-` solo va con `Secure`) y toda sesión abierta se perdería. Ejecutar: `bun test`.
 */
import { expect, test } from 'bun:test';
import { cookieSeguraPorDespliegue } from '@sytue/auth/pruebas';
import type * as Auth from './auth.js';

// VISTO EN ROJO (2026-12-14): con el portal en `cookiesSeguras(env, 'modo')`, la build
// servida por http (`porHttp`) salía `Secure`.
test('la cookie del portal es Secure en los mismos despliegues que antes', async () => {
  const ejemplo = await Bun.file(new URL('../../.env.example', import.meta.url)).text();
  expect(
    await cookieSeguraPorDespliegue(
      new URL('./auth.ts', import.meta.url),
      (m: typeof Auth) => m.bff,
      ejemplo,
    ),
  ).toEqual({ produccion: true, compose: false, porHttp: false, local: false });
});
