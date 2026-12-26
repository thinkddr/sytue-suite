/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * POST /api/db/explain  { project: <slug>, sql: <string> }
 *
 * Plan de ejecución de una consulta, sin ejecutarla. Qué se puede explicar lo decide
 * el control-plane, que es quien abre la transacción; aquí solo se comprueba la forma.
 * Ruta propia y no un campo más de /api/db/query: contra un control-plane anterior esto
 * es un 404, mientras que un campo que no conoce lo ignoraría y EJECUTARÍA la consulta.
 */
import type { APIRoute } from 'astro';
import { respuestaSinSesion } from '@sytue/auth/server';
import { bff, toBffContext } from '../../../lib/auth.js';
import { explainSql, httpErrorInfo } from '../../../lib/cloud.js';

export const prerender = false;

export const GET: APIRoute = () => json({ error: 'method_not_allowed' }, 405);

export const POST: APIRoute = async (ctx) => {
  const session = await bff.getSession(toBffContext(ctx));
  if (!session) return respuestaSinSesion();

  let body: { project?: unknown; sql?: unknown };
  try {
    body = (await ctx.request.json()) as typeof body;
  } catch {
    return json({ error: 'invalid_body' }, 400);
  }

  const project = typeof body.project === 'string' ? body.project.trim() : '';
  const sql = typeof body.sql === 'string' ? body.sql : '';
  if (!project) return json({ error: 'missing_project' }, 400);
  if (!sql.trim()) return json({ error: 'empty_sql' }, 400);

  try {
    const plan = await explainSql(session, project, sql);
    // Sin control-plane no se inventa un plan: 503 y la pantalla lo dice.
    return plan ? json(plan) : json({ error: 'control_plane_unavailable' }, 503);
  } catch (err) {
    const info = httpErrorInfo(err);
    if (info) return json({ error: info.code }, info.status);
    throw err;
  }
};

function json(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'content-type': 'application/json; charset=utf-8', 'cache-control': 'no-store' },
  });
}
