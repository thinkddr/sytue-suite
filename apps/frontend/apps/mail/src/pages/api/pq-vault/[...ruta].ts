/* SPDX-License-Identifier: Apache-2.0 */
// La bóveda post-cuántica del correo (ADR 0087, entrega 4). Se sirve siempre, como
// en el resto de las apps: el conmutador SYTUE_MAIL_BOVEDA decide quién ENTRA en la
// bóveda (las altas y el traspaso), no quién la abre. Con la ruta detrás de él,
// apagarlo dejaba sin correo a quien ya lo tenía en la bóveda.
import { rutaBovedaPq } from '@sytue/auth/server';
import { bff } from '../../../lib/bff.js';
export const prerender = false;
export const GET = rutaBovedaPq({ bff, env: import.meta.env, product: 'mail', borrar: true });
export const PUT = GET;
export const POST = GET;
