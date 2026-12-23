/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * GET /api/sin-leer — los avisos sin leer de cada producto, para la esquina de su tesela.
 * UNA petición al Hub y no una por app. `hayMas` dice que solo se han contado los cien
 * últimos.
 */
import type { APIRoute } from 'astro';
import { respuestaSinSesion } from '@sytue/auth/server';
import { getApiSession } from '../../lib/auth';
import { sinLeerPorProducto } from '../../lib/bandeja';
import { hubClient } from '../../lib/hub';

export const prerender = false;

const TOPE = 100;

export const GET: APIRoute = async (ctx) => {
  const session = await getApiSession(ctx);
  if (!session) return respuestaSinSesion();
  try {
    const avisos = await hubClient(session.accessToken).notifications({
      unreadOnly: true,
      limit: TOPE,
    });
    return json({ porProducto: sinLeerPorProducto(avisos), hayMas: avisos.length >= TOPE });
  } catch {
    return json({ error: 'hub_unreachable' }, 502);
  }
};

function json(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'content-type': 'application/json; charset=utf-8', 'cache-control': 'no-store' },
  });
}
