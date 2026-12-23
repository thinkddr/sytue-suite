/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * BFF de Sytue Admin — dar de baja una cuenta.
 *
 *   POST /api/admin/users/:id/close   body { reason } -> { id, status, restorable_until }
 *
 * Proxya a Sytue ID (POST /api/v1/admin/users/:id/close), que cierra la cuenta entera
 * —en toda la suite— y la deja recuperable hasta
 * `restorable_until`. El motivo es obligatorio y queda en la auditoría.
 *
 * Exige users.manage y, en Sytue ID, autenticación reciente (step-up). Sus «no» viajan
 * con el `code` (`proxyError`): último propietario, ya cerrada, la persona está también en
 * otra organización (409 `in_other_organization`), o Rooms sin confirmar
 * (503 `matrix_revocation_unconfirmed`, y entonces no ha cambiado nada).
 */
import type { APIRoute } from 'astro';
import { requireSession } from '@sytue/auth/server';
import { getBff, toBffContext } from '../../../../../server/bff.js';
import { rechazoDeLaGuarda } from '../../../../../server/rechazo-de-la-guarda.js';
import { closeUser, proxyError, proxyStatus } from '../../../../../lib/admin.js';
import { MAX_MOTIVO_BAJA } from '../../../../../lib/gestion.js';

export const prerender = false;

function json(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'content-type': 'application/json; charset=utf-8', 'cache-control': 'no-store' },
  });
}

export const POST: APIRoute = async (ctx) => {
  const guard = await requireSession(getBff(), toBffContext(ctx), {
    roles: ['admin', 'owner'],
    perms: ['users.manage'],
  });
  if (guard instanceof Response) {
    return rechazoDeLaGuarda(guard);
  }
  const id = ctx.params.id;
  const body = (await ctx.request.json().catch(() => null)) as { reason?: unknown } | null;
  const reason = typeof body?.reason === 'string' ? body.reason.trim() : '';
  if (!id || !reason || Array.from(reason).length > MAX_MOTIVO_BAJA) {
    return json({ error: 'bad_request' }, 400);
  }
  try {
    return json(await closeUser(guard.session, id, reason));
  } catch (e) {
    return json(proxyError(e), proxyStatus(e));
  }
};
