/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * BFF de Sytue Admin — las direcciones de la organización en CSV.
 *
 *   GET /api/admin/mailboxes/export.csv
 *
 * Solo administradores y propietarios, no el permiso delegado con el que se ven: el
 * fichero saca de la consola el correo y el nombre de toda la plantilla. Sin Sytue ID,
 * error: no se entrega un fichero vacío como si no hubiera direcciones.
 */
import type { APIRoute } from 'astro';
import { requireSession } from '@sytue/auth/server';
import { getBff, toBffContext } from '../../../../server/bff.js';
import { rechazoDeLaGuarda } from '../../../../server/rechazo-de-la-guarda.js';
import { loadMailboxDirectory, proxyError, proxyStatus } from '../../../../lib/admin.js';
import { aCsv } from '@sytue/config/csv';

export const prerender = false;

export const GET: APIRoute = async (ctx) => {
  const guard = await requireSession(getBff(), toBffContext(ctx), { roles: ['admin', 'owner'] });
  if (guard instanceof Response) {
    return rechazoDeLaGuarda(guard);
  }
  try {
    const filas = await loadMailboxDirectory(guard.session);
    const csv = aCsv([
      ['address', 'kind', 'name', 'email'],
      ...filas.map((f) => [f.address, f.primary ? 'primary' : 'alias', f.name, f.email]),
    ]);
    const fecha = new Date().toISOString().slice(0, 10);
    return new Response(csv, {
      status: 200,
      headers: {
        'content-type': 'text/csv; charset=utf-8',
        'content-disposition': `attachment; filename="direcciones-${fecha}.csv"`,
        'cache-control': 'no-store',
      },
    });
  } catch (e) {
    return new Response(JSON.stringify(proxyError(e)), {
      status: proxyStatus(e),
      headers: { 'content-type': 'application/json; charset=utf-8', 'cache-control': 'no-store' },
    });
  }
};
