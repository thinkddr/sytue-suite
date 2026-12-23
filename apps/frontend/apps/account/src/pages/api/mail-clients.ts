/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * GET /api/mail-clients: si los clientes de correo (IMAP y SMTP) están cortados para esta
 * persona porque su correo está en la bóveda. Lo piden los datos de conexión que salen
 * junto a una contraseña de aplicación recién creada (`DatosParaConfigurar`).
 */
import type { APIRoute } from 'astro';
import { clientesDeCorreoCortados, respuestaSinSesion } from '@sytue/auth/server';
import { getApiSession } from '../../lib/bff.js';

export const prerender = false;

export const GET: APIRoute = async (ctx) => {
  const session = await getApiSession(ctx);
  if (!session) return respuestaSinSesion();
  return Response.json(
    { cortados: await clientesDeCorreoCortados({ env: import.meta.env, ...session }) },
    { headers: { 'cache-control': 'no-store' } },
  );
};
