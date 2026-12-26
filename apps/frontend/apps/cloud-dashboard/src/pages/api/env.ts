/*
 * POST /api/env
 *   { project, key, value, secret?, scope?, id? } -> crea/actualiza (PUT en el control-plane);
 *                                                   `id`, la que se está editando
 *   { id, delete: true }                          -> elimina
 *
 * `scope` (all|production|preview) es lo que permite que una rama sin revisar
 * corra con una credencial distinta de la de producción; se omitía, así que TODA
 * variable acababa en los dos entornos.
 *
 * BFF de variables y secretos del proyecto. El borrado tambien viaja por POST
 * porque el checkOrigin CSRF de Astro rechaza DELETE con 403 (mismo patron que
 * Mail /api/drafts). Devuelve { ok, live, variable? }: live=false cuando no hay backend
 * vivo (dev/local) y el cambio queda en demostracion. NUNCA expone tokens.
 */
import type { APIRoute } from 'astro';
import type { EnvScope } from '@sytue/api-clients';
import { respuestaSinSesion } from '@sytue/auth/server';
import { bff, toBffContext } from '../../lib/auth.js';
import { saveEnv, deleteEnv, httpErrorInfo, loadEnv } from '../../lib/cloud.js';

export const prerender = false;

/** Clave de variable de entorno valida (letras/digitos/_, sin empezar por digito). */
const KEY_RE = /^[A-Za-z_][A-Za-z0-9_]{0,127}$/;
/** Ambitos que acepta el control-plane (domain.EnvScope). */
const SCOPES: EnvScope[] = ['all', 'production', 'preview'];

/**
 * GET /api/env?project=<slug> -> { keys }: SOLO los nombres de las variables de otro
 * proyecto, para comparar. Ni los valores enmascarados salen de aquí: no hacen falta.
 */
export const GET: APIRoute = async (ctx) => {
  const session = await bff.getSession(toBffContext(ctx));
  if (!session) return respuestaSinSesion();
  const project = ctx.url.searchParams.get('project')?.trim() ?? '';
  if (!project) return json({ error: 'missing_project' }, 400);
  const { live, data, error } = await loadEnv(session, project);
  if (error) return json({ error: error.code }, error.status);
  // Sin control-plane lo que hay son las variables de ejemplo: compararse con ellas miente.
  if (!live) return json({ error: 'control_plane_unavailable' }, 503);
  return json({ keys: data.map((v) => v.key) });
};

export const POST: APIRoute = async (ctx) => {
  const session = await bff.getSession(toBffContext(ctx));
  if (!session) return respuestaSinSesion();

  let body: {
    project?: unknown;
    id?: unknown;
    key?: unknown;
    value?: unknown;
    secret?: unknown;
    scope?: unknown;
    delete?: unknown;
  };
  try {
    body = (await ctx.request.json()) as typeof body;
  } catch {
    return json({ error: 'invalid_body' }, 400);
  }

  const project = typeof body.project === 'string' ? body.project.trim() : '';
  const id = typeof body.id === 'string' ? body.id.trim() : '';
  const key = typeof body.key === 'string' ? body.key.trim() : '';

  try {
    if (body.delete === true) {
      if (!id) return json({ error: 'missing_id' }, 400);
      return json({ ok: true, live: await deleteEnv(session, id) });
    }
    if (!project) return json({ error: 'missing_project' }, 400);
    if (!KEY_RE.test(key)) return json({ error: 'invalid_key' }, 400);

    const value = typeof body.value === 'string' ? body.value : '';
    if (!value.trim()) return json({ error: 'empty_value' }, 400);

    // Un ámbito que la API no conoce se rechaza aquí: dejarlo pasar haría que el
    // control-plane cayera a su defecto («los dos») justo cuando el usuario pidió
    // acotarlo, que es lo contrario de lo que creería haber guardado.
    const scope = typeof body.scope === 'string' ? body.scope : '';
    if (scope && !SCOPES.includes(scope as EnvScope)) return json({ error: 'invalid_scope' }, 400);

    const variable = await saveEnv(session, project, {
      ...(id ? { id } : {}),
      key,
      value,
      secret: body.secret === true,
      ...(scope ? { scope: scope as EnvScope } : {}),
    });
    return json({ ok: true, live: variable !== null, ...(variable ? { variable } : {}) });
  } catch (err) {
    // Error REAL del control-plane (quota_exceeded/forbidden/...): status real a la UI.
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
