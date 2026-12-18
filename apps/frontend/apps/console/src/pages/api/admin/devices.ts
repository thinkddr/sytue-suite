/*
 * BFF de Sytue Admin — dispositivos de la organización (vista admin).
 *
 *   GET /api/admin/devices   Lista los dispositivos registrados en la org activa.
 *
 * Proxya a Sytue ID (GET /api/v1/admin/devices, Go) con el access token httpOnly. Rol
 * admin/owner. Sytue ID acota por la org del token (aislamiento tenant).
 */
import type { APIRoute } from 'astro';
import { requireSession } from '@sytue/auth/server';
import { getBff, toBffContext } from '../../../server/bff.js';
import { rechazoDeLaGuarda } from '../../../server/rechazo-de-la-guarda.js';
import { loadOrgDevices } from '../../../lib/admin.js';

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
    perms: ['users.read', 'users.manage'],
  });
  if (guard instanceof Response) return rechazoDeLaGuarda(guard);
  const { live, data } = await loadOrgDevices(guard.session);
  return json({ live, devices: data });
};
