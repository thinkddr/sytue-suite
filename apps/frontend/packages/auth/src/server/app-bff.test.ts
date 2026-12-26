/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La bandera `Secure` del BFF que monta `crearBffDeApp`, el de once apps (Mi cuenta,
 * Bases, Calendar, Cast, Contactos, ERP, Mail, Notes, Pages, Photos y Rooms, medido el
 * 2026-12-14): sale del modo del build, no de una variable. Desde que la lee
 * `cookiesSeguras` (D25) la comparte con el portal, Drive, la ofimática de `@sytue/office`,
 * la consola y Cloud, que la leen de otra variable (sus pruebas, en cada una). Lo que no puede cambiar es lo que sale en cada despliegue: con la bandera
 * cambia el nombre de la cookie de sesión. Ejecutar: `bun test`.
 */
import { expect, test } from 'bun:test';
import { DESPLIEGUES, OIDC_DE_PRUEBA, cookieSeguraDe } from '../pruebas.js';
import { crearBffDeApp } from './app-bff.js';

// VISTO EN ROJO (2026-12-14): con `crearBffDeApp` en `cookiesSeguras(env,
// 'SYTUE_SECURE_COOKIES')`, la build servida por http (`porHttp`) dejaba de ser `Secure` y
// `astro dev` sin variables (`local`) pasaba a serlo.
test('el BFF de crearBffDeApp es Secure salvo en el modo de desarrollo', async () => {
  const secure = async (despliegue: Record<string, string>) =>
    cookieSeguraDe(crearBffDeApp({ ...despliegue, ...OIDC_DE_PRUEBA }).bff);
  expect({
    produccion: await secure(DESPLIEGUES.produccion),
    compose: await secure(DESPLIEGUES.compose),
    porHttp: await secure(DESPLIEGUES.porHttp),
    local: await secure({ MODE: 'development' }),
  }).toEqual({ produccion: true, compose: false, porHttp: true, local: false });
});
