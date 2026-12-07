/*
 * BFF de Sytue Admin — pedirle a la persona la copia de sus datos.
 *
 *   POST /api/admin/privacy/requests/:id/copy   → { request }
 *        Solo en acceso y portabilidad abiertas y con cuenta en la organización.
 *        No genera nada: Sytue ID le manda un correo con el enlace a «Tus datos» y
 *        es ella quien la genera con su sesión, porque lo cifrado de extremo a
 *        extremo solo se abre en sus dispositivos y la organización no debe verla
 *        (ADR 0089). Una vez cada 24 h, para que el botón no sea un buzón de spam.
 *
 * Proxya a Sytue ID con el token httpOnly; owner/admin.
 */
import type { APIRoute } from 'astro';
import { requireSession } from '@sytue/auth/server';
import { getBff, toBffContext } from '../../../../../../server/bff.js';
import { proxyError, proxyStatus } from '../../../../../../lib/admin.js';
import { pedirCopia } from '../../../../../../lib/privacidad-api.js';

export const prerender = false;

function json(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'content-type': 'application/json; charset=utf-8', 'cache-control': 'no-store' },
  });
}

export const POST: APIRoute = async (ctx) => {
  const guard = await requireSession(getBff(), toBffContext(ctx), { roles: ['admin', 'owner'] });
  if (guard instanceof Response) {
    return json(
      { error: guard.status === 403 ? 'forbidden' : 'unauthenticated' },
      guard.status === 403 ? 403 : 401,
    );
  }
  const id = ctx.params.id;
  if (!id) return json({ error: 'bad_request' }, 400);
  try {
    return json(await pedirCopia(guard.session, id));
  } catch (e) {
    return json(proxyError(e), proxyStatus(e));
  }
};
