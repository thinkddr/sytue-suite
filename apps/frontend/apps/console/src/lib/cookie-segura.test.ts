/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La cookie de sesión de la consola lleva `Secure` en los mismos despliegues que antes de
 * montar el BFF con la pieza común (`cookiesSeguras`, D25). La consola la decide con
 * `SYTUE_COOKIES_SECURE`, no con la `SYTUE_SECURE_COOKIES` del resto: en el compose de
 * desarrollo sigue siendo `Secure`. Si cambiara de variable, cambiaría el nombre de la
 * cookie (`__Host-` solo va con `Secure`) y toda sesión abierta se perdería. Ejecutar:
 * `bun test`.
 */
import { expect, test } from 'bun:test';
import { cookieSeguraPorDespliegue } from '@sytue/auth/pruebas';
import type * as ServerBff from '../server/bff.js';

// VISTO EN ROJO (2026-12-14): con la consola en `SYTUE_SECURE_COOKIES`, el compose dejaba
// de ser `Secure` y `local` pasaba a serlo.
test('la cookie de la consola es Secure en los mismos despliegues que antes', async () => {
  const ejemplo = await Bun.file(new URL('../../.env.example', import.meta.url)).text();
  expect(
    await cookieSeguraPorDespliegue(
      new URL('../server/bff.ts', import.meta.url),
      (m: typeof ServerBff) => m.getBff(),
      ejemplo,
    ),
  ).toEqual({ produccion: true, compose: true, porHttp: false, local: false });
});
