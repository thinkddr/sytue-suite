/*
 * GET /api/github/callback?state&code[&setup_action] -> 302
 *
 * Donde GitHub devuelve al NAVEGADOR al conectar un repositorio (`callback_urls` de la
 * GitHub App). Está aquí y no en el control-plane porque quien vuelve trae la cookie de
 * sesión, no un Bearer: apuntando a la API contestaba 401 siempre y no se conectaba nada.
 *
 * Es un GET que cambia algo, y no lo puede disparar otro sitio: el `state` lo emitió el
 * control-plane para esta persona y esta organización, vale una vez y caduca. La cookie es
 * `SameSite=Lax`, que viaja en una navegación como esta.
 */
import type { APIRoute } from 'astro';
import { requireSession } from '@sytue/auth/server';
import { getBff, toBffContext } from '../../../server/bff.js';
import { alPanel, irA } from '../../../server/vuelta.js';
import { finishGitHub } from '../../../lib/cloud.js';

export const prerender = false;

export const GET: APIRoute = async (ctx) => {
  const guard = await requireSession(getBff(), toBffContext(ctx));
  if (guard instanceof Response) return guard;
  const q = ctx.url.searchParams;
  const state = q.get('state') ?? '';
  // GitHub también devuelve aquí a quien cambia en su web a qué repositorios llega la
  // aplicación, y entonces no hay autorización que canjear.
  if (!state) return alPanel('/?github=again');
  try {
    // El `installation_id` que añade GitHub no se manda: en la dirección lo escribe
    // cualquiera, y el control-plane averigua el suyo.
    const { status, project, install_url } = await finishGitHub(guard.session, {
      state,
      code: q.get('code') ?? '',
      setup_action: q.get('setup_action') ?? '',
    });
    if (status === 'install' && install_url?.startsWith('https://github.com/')) {
      return irA(install_url);
    }
    const aviso = status === 'install' ? 'failed' : status;
    return alPanel(`/projects/${encodeURIComponent(project)}/settings?github=${aviso}#github`);
  } catch {
    return alPanel('/?github=failed');
  }
};
