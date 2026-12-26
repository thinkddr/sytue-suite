/*
 * BFF de Sytue Admin — un lote con su informe por persona.
 *
 *   GET  /api/admin/jobs/:id -> { id, action, total, done, status, …, results[{id, ok, code?}] }
 *   POST /api/admin/jobs/:id   body { action: 'cancel' } -> { id, cancel_requested }
 *        Pide pararlo antes de la siguiente persona; 409 si ya no estaba corriendo.
 *
 * Proxya a Sytue ID (GET /api/v1/admin/jobs/:id y POST …/cancel). users.manage, como el
 * listado.
 */
import type { APIRoute } from 'astro';
import { requireSession } from '@sytue/auth/server';
import { getBff, toBffContext } from '../../../../server/bff.js';
import { rechazoDeLaGuarda } from '../../../../server/rechazo-de-la-guarda.js';
import { cancelBulkJob, loadBulkJob, proxyError, proxyStatus } from '../../../../lib/admin.js';

export const prerender = false;

function json(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'content-type': 'application/json; charset=utf-8', 'cache-control': 'no-store' },
  });
}

export const GET: APIRoute = async (ctx) => {
  const guard = await requireSession(getBff(), toBffContext(ctx), {
    roles: ['admin', 'owner'],
    perms: ['users.manage'],
  });
  if (guard instanceof Response) {
    return rechazoDeLaGuarda(guard);
  }
  const id = ctx.params.id;
  if (!id) return json({ error: 'bad_request' }, 400);
  try {
    return json(await loadBulkJob(guard.session, id));
  } catch (e) {
    return json({ error: 'upstream' }, proxyStatus(e));
  }
};

export const POST: APIRoute = async (ctx) => {
  const guard = await requireSession(getBff(), toBffContext(ctx), {
    roles: ['admin', 'owner'],
    perms: ['users.manage'],
  });
  if (guard instanceof Response) {
    return rechazoDeLaGuarda(guard);
  }
  const id = ctx.params.id;
  const body = (await ctx.request.json().catch(() => null)) as { action?: unknown } | null;
  if (!id || body?.action !== 'cancel') return json({ error: 'bad_request' }, 400);
  try {
    return json(await cancelBulkJob(guard.session, id));
  } catch (e) {
    return json(proxyError(e), proxyStatus(e));
  }
};
