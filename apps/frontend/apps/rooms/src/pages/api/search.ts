/* SPDX-License-Identifier: Apache-2.0 */
import type { APIRoute } from 'astro';
import { respuestaSinSesion } from '@sytue/auth/server';
import { getApiSession } from '../../lib/session.js';
export const prerender = false;
// Old clients must update instead of forwarding private search terms to Rooms.
const localSearchRequired: APIRoute = async (ctx) => {
  if (!(await getApiSession(ctx))) return respuestaSinSesion();
  return new Response(JSON.stringify({ error: 'local_search_required' }), {
    status: 410,
    headers: { 'content-type': 'application/json; charset=utf-8', 'cache-control': 'no-store' },
  });
};
export const GET: APIRoute = localSearchRequired;
export const QUERY: APIRoute = localSearchRequired;
