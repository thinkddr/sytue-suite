/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La cookie de sesión de Cloud lleva `Secure` en los mismos despliegues que antes de
 * montar el BFF con la pieza común (`cookiesSeguras`, D25). Cloud la decide con
 * `SYTUE_COOKIES_SECURE`, no con la `SYTUE_SECURE_COOKIES` del resto: en el compose de
 * desarrollo sigue siendo `Secure`. Tiene DOS BFF, el de las páginas y el login
 * (`server/bff.ts`) y el de las rutas de datos (`lib/auth.ts`), y los dos tienen que
 * decir lo mismo: si no, la cookie que pone uno no la encontraría el otro. Cloud no tiene
 * `.env.example`: en `local` es `astro dev` sin variables. Ejecutar: `bun test`.
 */
import { expect, test } from 'bun:test';
import { cookieSeguraPorDespliegue } from '@sytue/auth/pruebas';
import type * as ServerBff from '../src/server/bff.js';
import type * as LibAuth from '../src/lib/auth.js';

const ANTES = { produccion: true, compose: true, porHttp: false, local: true };

// VISTO EN ROJO (2026-12-14): con `lib/auth.ts` en `cookiesSeguras(env, 'modo')`, el
// compose y `local` dejaban de ser `Secure` y `porHttp` pasaba a serlo.
test('la cookie de Cloud es Secure en los mismos despliegues que antes, en sus dos BFF', async () => {
  expect(
    await cookieSeguraPorDespliegue(
      new URL('../src/server/bff.ts', import.meta.url),
      (m: typeof ServerBff) => m.getBff(),
    ),
  ).toEqual(ANTES);
  expect(
    await cookieSeguraPorDespliegue(
      new URL('../src/lib/auth.ts', import.meta.url),
      (m: typeof LibAuth) => m.bff,
    ),
  ).toEqual(ANTES);
});
