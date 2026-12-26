/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * GET /api/original?file_id=a — el fichero de una foto tal como se subió, desde Drive y
 * sin la edición. Lo usan «Descargar el original» y los ajustes de la toma, que solo
 * piden el principio (`Range`) para leer el EXIF.
 *
 * Pasa por aquí por lo mismo que `zip.ts`: Drive vive en otro host sin CORS y el token de
 * la sesión no sale del servidor. En streaming, y el permiso lo decide Drive (RLS): pedir
 * un id ajeno no filtra nada.
 */
import type { APIRoute } from 'astro';
import { respuestaSinSesion, serverEnv } from '@sytue/auth/server';
import { bff, toBffContext } from '../../lib/bff.js';

export const prerender = false;

const env = serverEnv(import.meta.env);
// Por el Service del clúster, como en drive-subir.ts (ahí está el porqué).
const drive = (
  env.SYTUE_DRIVE_INTERNAL_URL ??
  env.SYTUE_DRIVE_API_URL ??
  'http://drive:8082'
).replace(/\/$/, '');

function json(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'content-type': 'application/json; charset=utf-8', 'cache-control': 'no-store' },
  });
}

export const GET: APIRoute = async (ctx) => {
  const sesion = await bff.getSession(toBffContext(ctx));
  if (!sesion) return respuestaSinSesion();

  const id = new URL(ctx.request.url).searchParams.get('file_id')?.trim() ?? '';
  if (!id) return json({ error: 'missing_file_id' }, 400);

  const tramo = ctx.request.headers.get('range');
  const res = await fetch(`${drive}/api/v1/files/${encodeURIComponent(id)}/content`, {
    headers: {
      authorization: `Bearer ${sesion.tokens.accessToken}`,
      // Sin comprimir: `fetch` la descomprimiría y el `content-length` reenviado mentiría.
      'accept-encoding': 'identity',
      ...(tramo ? { range: tramo } : {}),
    },
  });
  // 416 es del que pidió el tramo, no un fallo de Drive: se devuelve como es.
  if (res.status !== 416 && (!res.ok || !res.body)) {
    return json({ error: 'original_failed' }, res.status >= 500 || res.ok ? 502 : res.status);
  }

  const headers = new Headers({
    'content-type': res.headers.get('content-type') ?? 'application/octet-stream',
    // Siempre adjunto: un SVG o un HTML disfrazado no se abre en el origen de la app.
    'content-disposition': adjunto(res.headers.get('content-disposition')),
    'x-content-type-options': 'nosniff',
    'cache-control': 'no-store',
  });
  for (const h of ['content-length', 'content-range', 'accept-ranges']) {
    const valor = res.headers.get(h);
    if (valor) headers.set(h, valor);
  }
  return new Response(res.body, { status: res.status, headers });
};

/** La disposición de Drive (con su filename*) como `attachment`, aunque viniera `inline`. */
function adjunto(deDrive: string | null): string {
  const resto = deDrive?.includes(';') ? deDrive.slice(deDrive.indexOf(';')) : '';
  return `attachment${resto}`;
}
