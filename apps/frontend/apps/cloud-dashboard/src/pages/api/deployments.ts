/*
 * GET /api/deployments?project=<slug>                   -> { live, deployment? }
 * GET /api/deployments?project=<slug>&list=1[&cursor=]  -> { live, deployments, nextCursor, caras }
 *
 * El despliegue MÁS RECIENTE del proyecto (estado y URL). Lo pregunta el asistente
 * de nuevo proyecto mientras enseña el log del primer build, para saber cuándo
 * dejar de mirar y decir «ya está en línea» o «ha fallado».
 *
 * Sin control-plane vivo NO se devuelve el despliegue de demostración: el
 * asistente diría que una app que no existe está publicada. Errores reales del
 * control-plane (403, 404…) llegan con su status. NUNCA expone tokens.
 */
import type { APIRoute } from 'astro';
import { respuestaSinSesion } from '@sytue/auth/server';
import { bff, toBffContext } from '../../lib/auth.js';
import { loadDeployments } from '../../lib/cloud.js';
import { caras } from '../../lib/personas.js';

export const prerender = false;

export const GET: APIRoute = async (ctx) => {
  const session = await bff.getSession(toBffContext(ctx));
  if (!session) return respuestaSinSesion();

  const params = new URL(ctx.request.url).searchParams;
  const project = params.get('project')?.trim();
  if (!project) return json({ error: 'missing_project' }, 400);

  const cursor = params.get('cursor') ?? '';
  const { live, data, nextCursor, error } = await loadDeployments(session, project, cursor);
  if (error) return json({ error: error.code }, error.status);
  // `list=1`: una página del historial. Sin cursor es la primera, que el panel repite
  // mientras algo compila: ahí no se pregunta por nadie, que ya se sabe quién es.
  if (params.get('list') === '1')
    return json({
      live,
      deployments: live ? data : [],
      nextCursor,
      caras:
        live && cursor
          ? await caras(
              ctx,
              data.map((d) => d.author),
            )
          : {},
    });
  const latest = live ? data[0] : undefined;
  return json({
    live,
    ...(latest ? { deployment: { id: latest.id, status: latest.status, url: latest.url } } : {}),
  });
};

function json(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'content-type': 'application/json; charset=utf-8', 'cache-control': 'no-store' },
  });
}
