/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * POST /api/drive-copiar?file_id=<id> — otra copia del original de una foto, en su misma
 * carpeta, y se devuelve su id, para que la galería la indexe como otra foto. La hace Drive, sin
 * mover ni un byte. Pasa por aquí por lo mismo que `drive-subir.ts`.
 */
import type { APIRoute } from 'astro';
import { cuerpoDeError } from '@sytue/api-clients';
import { respuestaSinSesion, serverEnv } from '@sytue/auth/server';
import { bff, toBffContext } from '../../lib/bff.js';
import { ERROR_DRIVE_CIFRADO, esUnidadCifrada } from '../../lib/unidadCifrada.js';

export const prerender = false;

const env = serverEnv(import.meta.env);
// Por el Service del clúster, como en drive-subir.ts (ahí está el porqué).
const drive = (
  env.SYTUE_DRIVE_INTERNAL_URL ??
  env.SYTUE_DRIVE_API_URL ??
  'http://drive:8082'
).replace(/\/$/, '');

function json(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'content-type': 'application/json; charset=utf-8', 'cache-control': 'no-store' },
  });
}

export const POST: APIRoute = async (ctx) => {
  const sesion = await bff.getSession(toBffContext(ctx));
  if (!sesion) return respuestaSinSesion();

  const id = new URL(ctx.request.url).searchParams.get('file_id')?.trim() ?? '';
  if (!id) return json({ error: 'missing_file_id' }, 400);

  const res = await fetch(`${drive}/api/v1/files/${encodeURIComponent(id)}/copy`, {
    method: 'POST',
    headers: { authorization: `Bearer ${sesion.tokens.accessToken}` },
  });
  if (!res.ok) {
    const { code } = cuerpoDeError(await res.text().catch(() => ''));
    if (esUnidadCifrada(res.status, code)) return json({ error: ERROR_DRIVE_CIFRADO }, 409);
    return json({ error: 'copy_failed' }, res.status >= 500 ? 502 : res.status);
  }
  const copia = (await res.json()) as { id?: string };
  if (!copia.id) return json({ error: 'copy_failed' }, 502);
  return json({ id: copia.id }, 201);
};
