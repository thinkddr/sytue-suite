/* SPDX-License-Identifier: Apache-2.0 */
/*
 * La bóveda de DRIVE vista desde Mail (ADR 0086): con el Drive de la persona en la
 * bóveda, «Guardar en Drive» cifra el adjunto en el navegador y lo sube ahí, y
 * «Adjuntar de Drive» baja y descifra aquí el fichero elegido
 * (`client/driveCifrado.ts`). Es la misma puerta que la de Drive, con el ámbito atado
 * a `drive`, bajo un prefijo propio para no mezclarla con la bóveda del correo.
 *
 * Sin PUT: Mail solo abre la bóveda que ya existe; crearla, vaciarla o cambiar sus
 * claves es cosa de Drive.
 */
import { rutaBovedaPq } from '@sytue/auth/server';
import { bff } from '../../../../../lib/bff.js';
export const prerender = false;
export const GET = rutaBovedaPq({ bff, env: import.meta.env, product: 'drive' });
export const POST = GET;
