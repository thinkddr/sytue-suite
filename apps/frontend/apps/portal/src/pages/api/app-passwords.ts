/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * POST /api/app-passwords — la contraseña de aplicación del botón de un clic de
 * «Conectar tus dispositivos» (Thunderbird, Outlook, Android). Es el mismo
 * `POST /api/v1/me/app-passwords` de Sytue ID que usa Mi cuenta; aquí solo se le
 * pone el token de la sesión, como en `apple-profile.ts`.
 *
 * La respuesta trae la contraseña EN CLARO y es la única vez que existe: no se
 * cachea, y la pantalla la enseña una vez. El access token no llega al navegador.
 *
 * Crearla pide haberse identificado hace menos de cinco minutos (D21): pasado ese
 * plazo Sytue ID contesta 403 `app_password_reauth`, y ese 403 pasa tal cual —con su
 * código— para que la pantalla ofrezca volver a entrar.
 *
 * Sin sesión contesta el 401 de `respuestaSinSesion` (D25), con su código: sin él, la
 * pantalla lo tomaba por un fallo pasajero y decía «inténtalo de nuevo», que no lo
 * arregla nunca. Lo mismo si la cookie vale pero Sytue ID ya no acepta el token (su 401
 * es solo eso: el token caducado o revocado): para la persona es la misma sesión caída.
 * Cualquier otro fallo sigue siendo un 502: no hay nada que la persona pueda hacer con él.
 */
import type { APIRoute } from 'astro';
import { pideVolverAEntrar } from '@sytue/auth';
import { respuestaSinSesion } from '@sytue/auth/server';
import { getApiSession, idBaseUrl } from '../../lib/auth';

export const prerender = false;

export const POST: APIRoute = async (ctx) => {
  const session = await getApiSession(ctx);
  if (!session) return respuestaSinSesion();
  let label = '';
  try {
    const body = (await ctx.request.json()) as { label?: unknown };
    label = typeof body.label === 'string' ? body.label.trim() : '';
  } catch {
    return new Response(null, { status: 400 });
  }
  let upstream: Response;
  try {
    upstream = await fetch(`${idBaseUrl()}/api/v1/me/app-passwords`, {
      method: 'POST',
      headers: {
        authorization: `Bearer ${session.accessToken}`,
        'content-type': 'application/json',
      },
      body: JSON.stringify({ label }),
      signal: ctx.request.signal,
    });
  } catch {
    return new Response(null, { status: 502 });
  }
  if (!upstream.ok) {
    if (await pideVolverAEntrar(upstream)) {
      return Response.json(
        { error: { code: 'app_password_reauth' } },
        { status: 403, headers: { 'cache-control': 'no-store' } },
      );
    }
    if (upstream.status === 401) return respuestaSinSesion();
    return new Response(null, { status: upstream.status === 429 ? 429 : 502 });
  }
  const { password } = (await upstream.json()) as { password?: string };
  return Response.json({ password: password ?? '' }, { headers: { 'cache-control': 'no-store' } });
};
