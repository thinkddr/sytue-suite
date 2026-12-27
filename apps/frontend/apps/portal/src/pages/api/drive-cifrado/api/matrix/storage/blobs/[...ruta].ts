/* SPDX-License-Identifier: Apache-2.0 */
/*
 * Los bloques cifrados del Drive de la bóveda, vistos desde la portada: solo lectura
 * (metadatos desbordados de una fila al listar recientes; ver `../../../pq-vault/[...ruta].ts`).
 * Sin PUT ni DELETE: la portada nunca sube ni borra bloques de Drive.
 */
import { rutaBlobsMatrixPrivados } from '@sytue/auth/server';
import { bff } from '../../../../../../../lib/auth.js';
export const prerender = false;
export const GET = rutaBlobsMatrixPrivados({ bff, env: import.meta.env, product: 'drive' });
