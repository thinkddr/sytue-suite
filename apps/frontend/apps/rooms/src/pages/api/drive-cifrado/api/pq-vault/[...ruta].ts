/* SPDX-License-Identifier: Apache-2.0 */
/*
 * La bóveda de DRIVE vista desde Rooms (ADR 0086): «Guardar en mi Drive» cifra el adjunto
 * en el navegador y lo sube ahí (`client/driveCifrado.ts`). Es la misma puerta que la de
 * Drive, con el ámbito atado a `drive`, bajo un prefijo propio.
 *
 * Sin PUT: Rooms solo abre la bóveda que ya existe; crearla o cambiar sus claves es de Drive.
 */
import { rutaBovedaPq } from '@sytue/auth/server';
import { bff } from '../../../../../lib/bff.js';
export const prerender = false;
export const GET = rutaBovedaPq({ bff, env: import.meta.env, product: 'drive' });
export const POST = GET;
