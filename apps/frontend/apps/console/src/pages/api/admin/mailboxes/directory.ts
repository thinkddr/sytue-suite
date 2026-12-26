/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * BFF de Sytue Admin — todas las direcciones de la organización, con su persona.
 *
 *   GET /api/admin/mailboxes/directory -> { items: [{ address, primary, userId, name, email }] }
 *
 * Junta `GET /api/v1/admin/mailboxes` con el directorio de Sytue ID en el servidor: la
 * pregunta «¿de quién es facturas@?» no la contestaba ninguna pantalla sin abrir las
 * fichas una a una. Mismo permiso que la lista de direcciones (users.manage).
 */
import type { APIRoute } from 'astro';
import { requireSession } from '@sytue/auth/server';
import { getBff, toBffContext } from '../../../../server/bff.js';
import { rechazoDeLaGuarda } from '../../../../server/rechazo-de-la-guarda.js';
import { loadMailboxDirectory, proxyError, proxyStatus } from '../../../../lib/admin.js';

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
  try {
    return json({ items: await loadMailboxDirectory(guard.session) });
  } catch (e) {
    return json(proxyError(e), proxyStatus(e));
  }
};
