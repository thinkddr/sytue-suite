/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La cookie de sesión de Docus, Calcus, Diapos y CertiPDF (el BFF de esta ofimática) lleva
 * `Secure` en los mismos despliegues que cuando se decidía a mano con
 * `SYTUE_SECURE_COOKIES !== 'false'`, antes de pasar a la pieza común (`cookiesSeguras`,
 * D25). Si cambiara de variable, cambiaría el nombre de la cookie (`__Host-` solo va con
 * `Secure`) y toda sesión abierta se perdería. Ninguna de las cuatro apps tiene
 * `.env.example`: `local` es `astro dev` sin variables. Ejecutar: `bun test`.
 */
import { expect, test } from 'bun:test';
import { cookieSeguraPorDespliegue } from '@sytue/auth/pruebas';
import type * as Auth from './auth.js';

// VISTO EN ROJO (2026-12-14): con la ofimática en `SYTUE_COOKIES_SECURE`, el compose salía
// `Secure`; con el modo del build, la build por http lo era y `local` dejaba de serlo.
test('la cookie de la ofimática es Secure en los mismos despliegues que antes', async () => {
  expect(
    await cookieSeguraPorDespliegue(
      new URL('./auth.ts', import.meta.url),
      (m: typeof Auth) => m.bff,
    ),
  ).toEqual({ produccion: true, compose: false, porHttp: false, local: true });
});
