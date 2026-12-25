/*
 * POST /api/github { project }                   -> { ok, live, authorize_url }
 * POST /api/github { project, disconnect: true } -> { ok, live }
 *
 * BFF de la conexión del repositorio con GitHub. Proxy PURO al control-plane
 * (POST /projects/{id}/github:install, DELETE /projects/{id}/github), que es quien exige
 * admin/owner. «Desconectar» viaja por POST porque el checkOrigin CSRF de Astro rechaza
 * DELETE con 403 (mismo patrón que /api/preview-protection).
 */
import type { APIRoute } from 'astro';
import { respuestaSinSesion } from '@sytue/auth/server';
import { bff, toBffContext } from '../../../lib/auth.js';
import { disconnectGitHub, startGitHub, httpErrorInfo } from '../../../lib/cloud.js';

export const prerender = false;

export const GET: APIRoute = () => json({ error: 'method_not_allowed' }, 405);

export const POST: APIRoute = async (ctx) => {
  const session = await bff.getSession(toBffContext(ctx));
  if (!session) return respuestaSinSesion();

  let body: { project?: unknown; disconnect?: unknown };
  try {
    body = (await ctx.request.json()) as typeof body;
  } catch {
    return json({ error: 'invalid_body' }, 400);
  }
  const project = typeof body.project === 'string' ? body.project.trim() : '';
  if (!project) return json({ error: 'missing_project' }, 400);

  try {
    if (body.disconnect === true) {
      return json({ ok: true, live: await disconnectGitHub(session, project) });
    }
    const url = await startGitHub(session, project);
    return json({ ok: true, live: Boolean(url), ...(url ? { authorize_url: url } : {}) });
  } catch (err) {
    const info = httpErrorInfo(err);
    if (info) return json({ error: info.code }, info.status);
    throw err;
  }
};

function json(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'content-type': 'application/json; charset=utf-8', 'cache-control': 'no-store' },
  });
}
