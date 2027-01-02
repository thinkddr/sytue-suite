/* SPDX-License-Identifier: Apache-2.0 */
/*
 * El estado de la fuente del Drive del servidor, visto desde la portada. Solo GET: se lee
 * para saber si el Drive de la persona está en la bóveda y abrirlo con su recibo; nunca
 * empieza ni suelta una migración (eso lo hace Drive).
 */
import { rutaMigracionMatrixPrivada } from '@sytue/auth/server';
import { bff } from '../../../../../../../lib/auth.js';
export const prerender = false;
export const GET = rutaMigracionMatrixPrivada({ bff, env: import.meta.env, product: 'drive' });
