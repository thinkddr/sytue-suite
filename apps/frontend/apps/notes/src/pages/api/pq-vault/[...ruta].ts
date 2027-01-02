/* SPDX-License-Identifier: Apache-2.0 */
// La bóveda de la persona en Notepads (ADR 0100): solo guarda las claves de sus
// cuadernos cifrados, para no volver a escribir la contraseña en cada equipo. Sin
// `borrar`: aquí no hay nada que vaciar por su cuenta.
import { rutaBovedaPq } from '@sytue/auth/server';
import { bff } from '../../../lib/bff.js';
export const prerender = false;
export const GET = rutaBovedaPq({ bff, env: import.meta.env, product: 'notes' });
export const PUT = GET;
export const POST = GET;
