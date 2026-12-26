/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * GET /api/almacenamiento — cuánto espacio lleva usado la persona, según Drive, que es quien
 * lleva la cuenta de toda la suite. Solo lectura: aquí no hay planes ni compras.
 */
import type { APIRoute } from 'astro';
import { driveQuotaFromResponse, type DriveQuotaResponse } from '@sytue/api-clients/drive';
import { respuestaSinSesion } from '@sytue/auth/server';
import { driveInternalUrl, getApiSession } from '../../lib/auth';

export const prerender = false;

export const GET: APIRoute = async (ctx) => {
  const session = await getApiSession(ctx);
  if (!session) return respuestaSinSesion();
  try {
    const res = await fetch(`${driveInternalUrl().replace(/\/+$/, '')}/api/v1/quota`, {
      headers: { authorization: `Bearer ${session.accessToken}` },
      signal: AbortSignal.timeout(5000),
    });
    if (!res.ok) return json({ error: 'quota_failed' }, 502);
    const { usedBytes, limitBytes } = driveQuotaFromResponse(
      (await res.json()) as DriveQuotaResponse,
    );
    return json({ usedBytes, limitBytes });
  } catch {
    return json({ error: 'quota_failed' }, 502);
  }
};

function json(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'content-type': 'application/json; charset=utf-8', 'cache-control': 'no-store' },
  });
}
