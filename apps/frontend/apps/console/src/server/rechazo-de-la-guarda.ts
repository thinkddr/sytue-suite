/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que contesta una ruta XHR de la consola cuando `requireSession` la para.
 *
 * La guarda devuelve la redirección al login (302) si no hay sesión y la página de «no
 * tienes acceso» (403) si falta el rol o el permiso: las dos son para una página, no
 * para un `fetch`. Cada ruta lo traducía a mano, de cuatro formas:
 * `{ error: status === 403 ? 'forbidden' : 'unauthenticated' }` (ochenta líneas),
 * `{ error: 'forbidden' }` también con 401 (las apps conectadas, las migraciones,
 * cumplimiento, el SIEM), un 403 `forbidden` fijo para cualquier rechazo, también sin
 * sesión (los tokens SCIM y el editor de documentos), y el estado de la guarda tal cual
 * (`rooms-channels`, `erp-permisos` y la política de fuera): sin sesión, un 302 sin
 * `Location` que el navegador no seguía.
 *
 * Sin sesión, el 401 se dice como en toda la suite (`respuestaSinSesion`, D25): el
 * código en el sobre de httpx, que leen `codigoDeError` y `sesionCaida`. Con
 * `forbidden` y 401, `esSesionCaida` decía que no era una sesión caída. El 403 se
 * queda como estaba, `{ error: 'forbidden' }`.
 *
 * Va en su propio módulo y no en `bff.ts` porque las pruebas de las rutas sustituyen
 * `bff.ts` entero (`mock.module`), y con él se irían también estas dos respuestas.
 */
import { respuestaSinSesion } from '@sytue/auth/server';

export function rechazoDeLaGuarda(guard: Response): Response {
  if (guard.status !== 403) return respuestaSinSesion();
  return new Response(JSON.stringify({ error: 'forbidden' }), {
    status: 403,
    headers: { 'content-type': 'application/json; charset=utf-8', 'cache-control': 'no-store' },
  });
}
