/* SPDX-License-Identifier: Apache-2.0 */
/*
 * La bóveda de DRIVE vista desde la portada (ADR 0078, ADR 0086): solo lectura para la
 * actividad reciente de «Mi unidad» (`client/driveReciente.ts`). Es la misma puerta que la
 * de Drive, con el ámbito atado a `drive`, bajo un prefijo propio para no mezclarla con
 * nada del portal.
 *
 * Solo GET: la portada solo abre una bóveda que ya existe para leer recientes; nunca crea,
 * vacía, borra ni escribe registros ni claves (ni siquiera reanuda el diario).
 */
import { rutaBovedaPq } from '@sytue/auth/server';
import { bff } from '../../../../../lib/auth.js';
export const prerender = false;
export const GET = rutaBovedaPq({ bff, env: import.meta.env, product: 'drive' });
