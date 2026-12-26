/*
 * GET /api/services/status?project=<slug>&kind=<tipo> -> { status }: en qué está ese
 * servicio del proyecto, o `none` si no lo tiene. Es lo que mira la pantalla mientras uno
 * recién creado arranca.
 */
import type { APIRoute } from 'astro';
import { respuestaSinSesion } from '@sytue/auth/server';
import { bff, toBffContext } from '../../../lib/auth.js';
import { loadService } from '../../../lib/cloud.js';

export const prerender = false;

export const GET: APIRoute = async (ctx) => {
  const session = await bff.getSession(toBffContext(ctx));
  if (!session) return respuestaSinSesion();
  const project = ctx.url.searchParams.get('project')?.trim();
  const kind = ctx.url.searchParams.get('kind');
  if (!project || (kind !== 'postgres' && kind !== 'storage')) {
    return json({ error: 'missing_params' }, 400);
  }
  const { data, live, error } = await loadService(session, project, kind);
  if (error) return json({ error: error.code }, error.status);
  if (!live) return json({ error: 'control_plane_unavailable' }, 503);
  return json({ status: data?.status ?? 'none' });
};

function json(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'content-type': 'application/json; charset=utf-8', 'cache-control': 'no-store' },
  });
}
