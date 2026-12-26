/* SPDX-License-Identifier: Apache-2.0 */
/*
 * El estado de la fuente del Drive del servidor, visto desde Rooms. Solo GET: Rooms lo lee
 * para abrir la bóveda con su recibo; nunca empieza una migración (eso lo hace Drive).
 */
import { rutaMigracionMatrixPrivada } from '@sytue/auth/server';
import { bff } from '../../../../../../../lib/bff.js';
export const prerender = false;
export const GET = rutaMigracionMatrixPrivada({ bff, env: import.meta.env, product: 'drive' });
