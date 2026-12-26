/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * BFF de Sytue Drive — contenido de un fichero DENTRO de un recurso compartido.
 *
 *   GET /api/shared-content?id=<raíz>&subpath=<fichero>                 Descarga.
 *   GET /api/shared-content?id=<raíz>&subpath=<fichero>&disposition=inline  Vista previa.
 *
 * Proxya el contenido gated del servicio Go (verja de acceso por share). Misma
 * política de disposition que /api/content: inline SOLO para tipos seguros
 * (imagen/PDF/texto plano), con CSP sandbox; el resto baja como adjunto. El token
 * NUNCA llega al cliente.
 */
import type { APIRoute } from 'astro';
import { respuestaSinSesion } from '@sytue/auth/server';
import { driveFetch } from '../../lib/auth';
import { respuestaDeContenido, tramoPedido } from '../../lib/respuesta-contenido';

export const prerender = false;

function json(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'content-type': 'application/json; charset=utf-8', 'cache-control': 'no-store' },
  });
}

export const GET: APIRoute = async (ctx) => {
  const url = new URL(ctx.request.url);
  const id = url.searchParams.get('id')?.trim() || '';
  if (!id) return json({ error: 'missing_id' }, 400);
  const subpath = url.searchParams.get('subpath') ?? '';

  const qs = subpath ? `?subpath=${encodeURIComponent(subpath)}` : '';
  const res = await driveFetch(ctx, `/api/v1/shared/${encodeURIComponent(id)}/content${qs}`, {
    headers: tramoPedido(ctx.request),
  });
  if (!res) return respuestaSinSesion();
  if (!res.ok) return json({ error: 'download_failed' }, res.status >= 500 ? 502 : res.status);

  // STREAMING: se reenvía el cuerpo sin leerlo (memoria O(1)). Antes se materializaba el
  // fichero ENTERO en un Blob antes de contestar, así que un share de 2 GB reservaba 2 GB
  // en el app-server. Aquí muerde más que en /api/content: un enlace público lo abre
  // cualquiera, sin sesión, así que el pico de memoria no está acotado por el nº de
  // usuarios del tenant.
  const { status, headers } = respuestaDeContenido(res, {
    inline: url.searchParams.get('disposition') === 'inline',
  });
  return new Response(res.body, { status, headers });
};
