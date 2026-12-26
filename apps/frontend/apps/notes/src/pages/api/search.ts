/**
 * GET /api/search?q= — busca en las notas indexables visibles. Sin `q`, las
 * recientes. Lo que el usuario dejó fuera del índice no sale de aquí: el filtro
 * lo aplica el servicio, no esta capa.
 */
import type { APIRoute } from 'astro';
import { consulta } from '@sytue/auth/server';
import { conCliente, fallo, json } from '../../lib/notes.js';

export const prerender = false;

const buscar: APIRoute = async (ctx) => {
  const c = await conCliente(ctx);
  if (c instanceof Response) return c;
  const p = await consulta(ctx.request, ctx.url);
  try {
    // `limit`: la página «Buscar» pide 100, el máximo del servicio, para poder filtrar.
    const pedidas = Math.trunc(Number(p.get('limit')));
    const limite = pedidas > 0 ? Math.min(pedidas, 100) : 30;
    // `archived=1`: el filtro «Incluir archivados»; sin él lo archivado no sale.
    const notes = await c.client.search(p.get('q') ?? '', limite, p.get('archived') === '1');
    return json({ notes });
  } catch (err) {
    return fallo(err);
  }
};

// GET y QUERY, el mismo handler. QUERY es el preferente del cliente y GET el
// respaldo para quien no lo hable; ver `consulta` en @sytue/auth/server.
export const GET: APIRoute = buscar;
export const QUERY: APIRoute = buscar;
