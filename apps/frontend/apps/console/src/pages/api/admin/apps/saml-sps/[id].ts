/*
 * BFF de Sytue Admin — un proveedor de servicio SAML de la organización.
 *
 *   PATCH  /api/admin/apps/saml-sps/:id   body { enabled }   Corta o restablece la
 *          federación con esa app sin perder su configuración. O los datos del alta que
 *          cambien (`name`, `entity_id`, `acs_url`, `cert_pem`…): los que no vienen se
 *          quedan como están, y se comprueban con las reglas del alta (`lib/saml-sp.ts`).
 *   DELETE /api/admin/apps/saml-sps/:id   La app deja de poder federar con la org.
 *
 * Proxya a Sytue ID (PATCH/DELETE /api/v1/admin/apps/saml-sps/:id, Go) y propaga su
 * status. Aislamiento por org en el servicio: el SP de otra organización responde 404.
 */
import type { APIRoute } from 'astro';
import { requireSession } from '@sytue/auth/server';
import { getBff, toBffContext } from '../../../../../server/bff.js';
import { rechazoDeLaGuarda } from '../../../../../server/rechazo-de-la-guarda.js';
import { deleteSamlSp, proxyError, proxyStatus, updateSamlSp } from '../../../../../lib/admin.js';
import { cambiosDesdeCuerpo } from '../../../../../lib/saml-sp.js';

export const prerender = false;

function json(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'content-type': 'application/json; charset=utf-8', 'cache-control': 'no-store' },
  });
}

export const PATCH: APIRoute = async (ctx) => {
  const guard = await requireSession(getBff(), toBffContext(ctx), {
    roles: ['admin', 'owner'],
    perms: ['apps.manage'],
  });
  if (guard instanceof Response) return rechazoDeLaGuarda(guard);
  const body = (await ctx.request.json().catch(() => null)) as { enabled?: unknown } | null;
  const cambios = cambiosDesdeCuerpo(body);
  if (!cambios.ok) return json({ error: 'bad_request', code: cambios.fallo }, 400);
  const input = {
    ...cambios.input,
    ...(typeof body?.enabled === 'boolean' ? { enabled: body.enabled } : {}),
  };
  if (Object.keys(input).length === 0) return json({ error: 'bad_request' }, 400);
  try {
    return json(await updateSamlSp(guard.session, ctx.params.id ?? '', input));
  } catch (e) {
    return json(proxyError(e), proxyStatus(e));
  }
};

export const DELETE: APIRoute = async (ctx) => {
  const guard = await requireSession(getBff(), toBffContext(ctx), {
    roles: ['admin', 'owner'],
    perms: ['apps.manage'],
  });
  if (guard instanceof Response) return rechazoDeLaGuarda(guard);
  const id = ctx.params.id ?? '';
  try {
    await deleteSamlSp(guard.session, id);
    return json({ id, deleted: true });
  } catch (e) {
    return json({ error: 'upstream' }, proxyStatus(e));
  }
};
