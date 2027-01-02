/*
 * BFF de Sytue Admin — el color por defecto de la organización (ADR 0071).
 *
 *   PUT /api/admin/org/color   body { color }
 *       Fija lo que ve quien no ha elegido lo suyo. Rol admin/owner.
 *
 * Proxy PURO, como el del logotipo: qué valores existen lo decide Sytue ID
 * (domain.OrgColors) y aquí no se repite la lista. Existe porque el navegador nunca ve
 * el access token.
 */
import type { APIRoute } from 'astro';
import { requireSession } from '@sytue/auth/server';
import { getBff, toBffContext } from '../../../../server/bff.js';
import { rechazoDeLaGuarda } from '../../../../server/rechazo-de-la-guarda.js';
import { adminBaseUrl } from '../../../../lib/auth.js';

export const prerender = false;

const cabeceras = {
  'content-type': 'application/json; charset=utf-8',
  'cache-control': 'no-store',
};

export const PUT: APIRoute = async (ctx) => {
  const guard = await requireSession(getBff(), toBffContext(ctx), { roles: ['admin', 'owner'] });
  if (guard instanceof Response) return rechazoDeLaGuarda(guard);
  try {
    const res = await fetch(`${adminBaseUrl()}/api/v1/admin/org/color`, {
      method: 'PUT',
      headers: {
        authorization: `Bearer ${guard.session.tokens.accessToken}`,
        'content-type': 'application/json',
      },
      body: await ctx.request.text(),
    });
    return new Response(res.body, { status: res.status, headers: cabeceras });
  } catch {
    return new Response(JSON.stringify({ error: 'upstream' }), { status: 502, headers: cabeceras });
  }
};
