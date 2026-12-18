/*
 * BFF de Sytue Admin — las apps congeladas de quien ya no es miembro (D6).
 *
 *   GET  /api/admin/retained-sources -> { people[{subject, name?, email?, situation,
 *                                         sources[{product, epoch, mode, started_at,
 *                                         releasable}]}], more }
 *   POST /api/admin/retained-sources {subject, items[{product, epoch}],
 *                                     discard_private_writes: true}
 *                                    -> { subject, results[{product, result, epoch?}] }
 *
 * Proxya a Sytue ID (GET /api/v1/admin/retained-sources y POST
 * /api/v1/admin/retained-sources/release). Las dos en una ruta para no repetir la
 * guarda ni el sobre de respuesta.
 *
 * Exige users.manage en los dos métodos: el listado enseña quién se fue con qué,
 * y Sytue ID tampoco lo da con menos. El POST pide además identificación reciente
 * en Sytue ID; su 401 `insufficient_user_authentication` viaja con el `code` para
 * que la pantalla lleve a confirmarla, y los 400, 403, 404 y 409 con el suyo. Mail
 * no se suelta por ninguna vía: Sytue ID lo rechaza con `retained_source_mail`.
 */
import type { APIRoute } from 'astro';
import { requireSession } from '@sytue/auth/server';
import { getBff, toBffContext } from '../../../server/bff.js';
import { rechazoDeLaGuarda } from '../../../server/rechazo-de-la-guarda.js';
import {
  loadRetainedSources,
  proxyError,
  proxyStatus,
  releaseRetainedSources,
} from '../../../lib/admin.js';

export const prerender = false;

function json(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'content-type': 'application/json; charset=utf-8', 'cache-control': 'no-store' },
  });
}

async function guardia(ctx: Parameters<APIRoute>[0]) {
  const guard = await requireSession(getBff(), toBffContext(ctx), {
    roles: ['admin', 'owner'],
    perms: ['users.manage'],
  });
  if (guard instanceof Response) {
    return rechazoDeLaGuarda(guard);
  }
  return guard;
}

export const GET: APIRoute = async (ctx) => {
  const guard = await guardia(ctx);
  if (guard instanceof Response) return guard;
  try {
    return json(await loadRetainedSources(guard.session));
  } catch (e) {
    return json(proxyError(e), proxyStatus(e));
  }
};

export const POST: APIRoute = async (ctx) => {
  const guard = await guardia(ctx);
  if (guard instanceof Response) return guard;
  const body = (await ctx.request.json().catch(() => null)) as {
    subject?: unknown;
    items?: unknown;
    discard_private_writes?: unknown;
  } | null;
  // Se reenvía SOLO la forma conocida: lo que valga cada campo lo decide Sytue ID
  // (producto, época, la casilla), que es quien conoce las reglas y las audita.
  if (!body || typeof body !== 'object' || !Array.isArray(body.items)) {
    return json({ error: 'bad_request', code: 'invalid_items' }, 400);
  }
  const items = (body.items as unknown[]).map((i) => {
    const it = (i && typeof i === 'object' ? i : {}) as { product?: unknown; epoch?: unknown };
    return {
      product: typeof it.product === 'string' ? it.product : '',
      epoch: typeof it.epoch === 'string' ? it.epoch : '',
    };
  });
  try {
    return json(
      await releaseRetainedSources(guard.session, {
        subject: typeof body.subject === 'string' ? body.subject : '',
        items,
        // Solo `true` cuenta como casilla marcada; cualquier otra cosa llega como
        // `false` y Sytue ID contesta `discard_private_writes_required`.
        discard_private_writes: body.discard_private_writes === true,
      }),
    );
  } catch (e) {
    return json(proxyError(e), proxyStatus(e));
  }
};
