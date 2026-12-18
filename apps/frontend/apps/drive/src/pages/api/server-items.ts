/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * BFF de Sytue Drive — «Lo que sigue en el servidor» (ADR 0091).
 *
 *   GET /api/server-items   Lo personal de quien ya está en la bóveda que el servidor
 *                           sigue sirviendo (compartido o sin capturar) o que cambió
 *                           desde la captura, con los shares vivos de cada raíz.
 *
 * Proxy fino sobre DriveClient.serverItems() con el access token de la sesión httpOnly.
 * Es lo que deja ver y dejar de compartir sin abrir la bóveda: quien no puede abrirla
 * (sin PRF, o tras soltar) no se queda sin forma de retirar un acceso.
 */
import type { APIRoute } from 'astro';
import { upstreamStatus } from '@sytue/api-clients';
import { respuestaSinSesion } from '@sytue/auth/server';
import { driveClientFor } from '../../lib/auth';
import { resolverPersonas } from '../../lib/directorio';
import { conCara, subsDePersonas } from '../../lib/caras';

export const prerender = false;

function json(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'content-type': 'application/json; charset=utf-8', 'cache-control': 'no-store' },
  });
}

export const GET: APIRoute = async (ctx) => {
  const client = await driveClientFor(ctx);
  if (!client) return respuestaSinSesion();
  try {
    const items = await client.serverItems();
    // Una sola consulta al directorio para todas las personas de todas las raíces.
    const personas = await resolverPersonas(
      ctx,
      items.flatMap((it) => subsDePersonas(it.shares)),
    );
    return json({
      items: items.map((it) => ({ ...it, shares: it.shares.map((s) => conCara(s, personas)) })),
    });
  } catch (e) {
    return json({ error: 'list_failed' }, upstreamStatus(e));
  }
};
