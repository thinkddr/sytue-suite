/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * BFF de Sytue Docs — los medios de un documento: el audio de la narración de Diapos.
 *
 *   GET  /api/media?id=<uuid>&media=<sha-256>  →  GET  /documents/{id}/media/{mediaId}
 *   POST /api/media?id=<uuid>  (el audio)      →  POST /documents/{id}/media
 *
 * Son BYTES en los dos sentidos, así que no pasan por proxyDocs, que los trataría como texto.
 * Quién puede oírlos y quién guardarlos lo decide el servicio, que comprueba también qué son;
 * aquí se rechaza por tamaño antes de tenerlos en memoria. El cuerpo va CRUDO y como
 * octet-stream por lo mismo que en `/api/import`: un multipart dispararía el checkOrigin.
 */
import type { APIContext, APIRoute } from 'astro';
import { respuestaSinSesion } from '@sytue/auth/server';
import { bff, toBffContext, docsBaseUrl } from '../../lib/auth';
import { json, requireId } from '../../lib/docsProxy';
import { MAX_MEDIO, esIdDeMedio } from '../../lib/medios';

export const prerender = false;

type Destino = { url: string; authorization: string };

/** La ruta de los medios del documento con el token de la sesión, o la respuesta que toca. */
async function destino(ctx: APIContext): Promise<Destino | Response> {
  const session = await bff.getSession(toBffContext(ctx));
  if (!session) return respuestaSinSesion();
  const id = requireId(ctx);
  if (!id) return json({ error: 'missing_id' }, 400);
  return {
    url: `${docsBaseUrl()}/api/v1/documents/${encodeURIComponent(id)}/media`,
    authorization: `Bearer ${session.tokens.accessToken}`,
  };
}

export const GET: APIRoute = async (ctx) => {
  const d = await destino(ctx);
  if (d instanceof Response) return d;
  const media = new URL(ctx.request.url).searchParams.get('media') ?? '';
  if (!esIdDeMedio(media)) return json({ error: 'missing_media' }, 400);

  let upstream: Response;
  try {
    upstream = await fetch(`${d.url}/${media}`, { headers: { authorization: d.authorization } });
  } catch {
    return json({ error: 'upstream_unreachable' }, 502);
  }
  const tipo = upstream.headers.get('content-type') ?? '';
  if (!upstream.ok || !/^audio\/[a-z0-9.+-]+$/.test(tipo)) {
    return json({ error: 'no_media' }, upstream.ok ? 502 : upstream.status);
  }
  return new Response(upstream.body, {
    status: 200,
    headers: {
      'content-type': tipo,
      'x-content-type-options': 'nosniff',
      'content-security-policy': "default-src 'none'; sandbox",
      // Lo que hay bajo una huella no cambia nunca. Privada: es contenido del documento.
      'cache-control': 'private, max-age=31536000, immutable',
    },
  });
};

export const POST: APIRoute = async (ctx) => {
  const d = await destino(ctx);
  if (d instanceof Response) return d;
  const largo = Number(ctx.request.headers.get('content-length') ?? '0');
  if (Number.isFinite(largo) && largo > MAX_MEDIO) return json({ error: 'media_too_large' }, 413);
  const bytes = await ctx.request.arrayBuffer();
  if (bytes.byteLength === 0) return json({ error: 'media_invalid' }, 400);
  if (bytes.byteLength > MAX_MEDIO) return json({ error: 'media_too_large' }, 413);

  let upstream: Response;
  try {
    upstream = await fetch(d.url, {
      method: 'POST',
      headers: { authorization: d.authorization, 'content-type': 'application/octet-stream' },
      body: bytes,
    });
  } catch {
    return json({ error: 'upstream_unreachable' }, 502);
  }
  return new Response(await upstream.text(), {
    status: upstream.status,
    headers: { 'content-type': 'application/json; charset=utf-8', 'cache-control': 'no-store' },
  });
};
