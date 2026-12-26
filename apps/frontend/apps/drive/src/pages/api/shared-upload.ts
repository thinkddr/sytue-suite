/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * BFF de Sytue Drive — subir a una carpeta compartida (solo editor).
 *
 *   PUT /api/shared-upload?id=<raíz>&subpath=<carpeta>&name=<fichero>&type=<mime>
 *       (cuerpo = bytes)   → { resource: DriveResource } | 403 si viewer
 *
 * Proxya la subida gated del servicio Go: la verja de acceso exige permiso de
 * escritura (un viewer recibe 403; sin share vigente, 404). El token NUNCA llega al
 * cliente. La mutación va por POST al servicio con el nombre en ?name= (el hilo sube
 * octet-stream para no disparar la protección CSRF de Astro tras el proxy).
 */
import type { APIRoute } from 'astro';
import { respuestaSinSesion } from '@sytue/auth/server';
import { driveFetch } from '../../lib/auth';
import { cuerpoEnFlujo } from '../../lib/respuesta-contenido';

export const prerender = false;

function json(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'content-type': 'application/json; charset=utf-8', 'cache-control': 'no-store' },
  });
}

export const PUT: APIRoute = async (ctx) => {
  const url = new URL(ctx.request.url);
  const id = url.searchParams.get('id')?.trim() || '';
  const name = url.searchParams.get('name')?.trim() || '';
  if (!id) return json({ error: 'missing_id' }, 400);
  if (!name) return json({ error: 'missing_name' }, 400);
  const subpath = url.searchParams.get('subpath') ?? '';
  const contentType = url.searchParams.get('type') || 'application/octet-stream';

  const qs = new URLSearchParams({ name });
  if (subpath) qs.set('subpath', subpath);
  const res = await driveFetch(ctx, `/api/v1/shared/${encodeURIComponent(id)}/files?${qs}`, {
    method: 'POST',
    headers: { 'content-type': contentType },
    ...cuerpoEnFlujo(ctx.request),
  });
  if (!res) return respuestaSinSesion();
  // El 507 (sin sitio) se dice tal cual: la pantalla lo distingue de un fallo.
  if (!res.ok) {
    const status = res.status >= 500 && res.status !== 507 ? 502 : res.status;
    return json({ error: 'upload_failed' }, status);
  }
  const resource = (await res.json()) as unknown;
  return json({ resource }, 201);
};
