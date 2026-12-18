/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La puerta de permisos del almacenamiento externo de la organización, tal como la
 * contesta Drive (`GET /api/v1/storage/external`): con un 200, quien pide puede conectar
 * una nube. La consulta el consentimiento OAuth (`/api/storage-external-consent`) antes
 * de pedir nada a Sytue Integrations.
 *
 * Tres respuestas distintas porque se arreglan de tres maneras:
 *
 *  - SIN SESIÓN, el 401 de toda la suite (`respuestaSinSesion`, D25). Es el caso de
 *    `driveFetch` en `null` (la cookie ya no da sesión) y el de un 401 de Drive: el token
 *    se revocó —«cerrar sesión en todos los dispositivos», o desde la consola— aunque la
 *    cookie del BFF siga viva. Antes salía `{ error: 'forbidden' }` con 401 (o con 403, si
 *    `driveFetch` daba `null`), que `esSesionCaida` no reconoce: el asistente decía «No se
 *    ha podido guardar» de algo que no se guardaba, y reintentar daba lo mismo.
 *  - SIN PERMISO, el 403 `forbidden` de siempre: falta el rol, y volver a entrar no lo da.
 *  - LO DEMÁS (Drive caído o un 5xx), un 502: no se ha podido preguntar, que no es lo
 *    mismo que un «no».
 */
import { respuestaSinSesion } from '@sytue/auth/server';

function json(body: unknown, status: number): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'content-type': 'application/json; charset=utf-8', 'cache-control': 'no-store' },
  });
}

/** `null` si la puerta deja pasar; si no, lo que contesta la ruta. */
export function rechazoDeLaPuerta(acceso: Response | null): Response | null {
  if (!acceso || acceso.status === 401) return respuestaSinSesion();
  if (acceso.ok) return null;
  if (acceso.status === 403) return json({ error: 'forbidden' }, 403);
  return json({ error: 'upstream' }, 502);
}
