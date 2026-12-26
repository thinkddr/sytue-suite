/*
 * GET /api/forge/callback?state&code -> 302
 *
 * Donde Sytue Git devuelve al NAVEGADOR después de autorizar la creación de un repositorio.
 * El porqué de que esté aquí, y de que sea seguro que un GET cree algo, en la vuelta de
 * GitHub (`../github/callback.ts`).
 */
import type { APIRoute } from 'astro';
import { requireSession } from '@sytue/auth/server';
import { getBff, toBffContext } from '../../../server/bff.js';
import { alPanel } from '../../../server/vuelta.js';
import { finishScaffold } from '../../../lib/cloud.js';

export const prerender = false;

export const GET: APIRoute = async (ctx) => {
  const guard = await requireSession(getBff(), toBffContext(ctx));
  if (guard instanceof Response) return guard;
  const code = ctx.url.searchParams.get('code');
  // Decir que no también es una respuesta.
  if (!code) return alPanel('/templates?forge=denied');
  try {
    const slug = await finishScaffold(guard.session, {
      state: ctx.url.searchParams.get('state') ?? '',
      code,
    });
    return alPanel(`/projects/${encodeURIComponent(slug)}`);
  } catch {
    return alPanel('/templates?forge=failed');
  }
};
