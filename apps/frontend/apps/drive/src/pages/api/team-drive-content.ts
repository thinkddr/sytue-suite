/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * BFF de Sytue Drive — CONTENIDO de una unidad de equipo. El servicio Go aísla el
 * contenido por unidad (RLS) y gatea por rol (viewer lee; editor+ escribe).
 *
 *   GET    /api/team-drive-content?id=&folder=&cursor=   → navegar (subcarpetas+ficheros+rol)
 *          [&orden=nombre|modificado|tamano&sentido=asc|desc]  orden del servicio
 *   GET    /api/team-drive-content?id=&file=<id>         → descargar un fichero (blob)
 *   GET    /api/team-drive-content?id=&papelera=1        → la papelera de la unidad (editor+)
 *   POST   /api/team-drive-content?id=&restaurar=<id>[&carpeta=1] → sacarlo de ella (editor+)
 *   POST   /api/team-drive-content?id=  { parent_id?, name }  → crear subcarpeta (editor+)
 *   PUT    /api/team-drive-content?id=&folder=&name=&type=    → subir fichero (editor+)
 *   DELETE /api/team-drive-content?id=&file=<id> | &folder=<id> → enviar a papelera (editor+)
 *
 * El cliente usa POST/PUT/DELETE con octet-stream o JSON para no disparar el
 * checkOrigin CSRF de Astro. El token NUNCA llega al cliente.
 */
import type { APIRoute } from 'astro';
import { respuestaSinSesion } from '@sytue/auth/server';
import { driveFetch } from '../../lib/auth';
import { ordenDeLaPeticion } from '../../lib/orden';
import { cuerpoEnFlujo, respuestaDeContenido, tramoPedido } from '../../lib/respuesta-contenido';

export const prerender = false;

function json(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'content-type': 'application/json; charset=utf-8', 'cache-control': 'no-store' },
  });
}

/** Nodo de una unidad tal y como lo consume la isla (carpeta o fichero por id). */
interface TeamNode {
  id: string;
  name: string;
  isDirectory: boolean;
  size?: number;
  contentType?: string;
  modifiedAt?: string;
}

interface RawFolder {
  id: string;
  name: string;
  updated_at?: string;
}
interface RawFile {
  id: string;
  name: string;
  size_bytes?: number;
  content_type?: string;
  updated_at?: string;
}

function folderNode(f: RawFolder): TeamNode {
  return {
    id: f.id,
    name: f.name,
    isDirectory: true,
    ...(f.updated_at ? { modifiedAt: f.updated_at } : {}),
  };
}
function fileNode(f: RawFile): TeamNode {
  return {
    id: f.id,
    name: f.name,
    isDirectory: false,
    size: f.size_bytes ?? 0,
    ...(f.content_type ? { contentType: f.content_type } : {}),
    ...(f.updated_at ? { modifiedAt: f.updated_at } : {}),
  };
}

function query(ctx: Parameters<APIRoute>[0]): URLSearchParams {
  return new URL(ctx.request.url).searchParams;
}

export const GET: APIRoute = async (ctx) => {
  const params = query(ctx);
  const id = params.get('id')?.trim() || '';
  if (!id) return json({ error: 'missing_id' }, 400);
  const fileId = params.get('file')?.trim() || '';

  // Descarga de un fichero: transmite el blob del servicio (attachment, nosniff).
  if (fileId) {
    const res = await driveFetch(
      ctx,
      `/api/v1/team-drives/${encodeURIComponent(id)}/files/${encodeURIComponent(fileId)}/content`,
      { headers: tramoPedido(ctx.request) },
    );
    if (!res) return respuestaSinSesion();
    if (!res.ok) return json({ error: 'download_failed' }, res.status >= 500 ? 502 : res.status);
    const { status, headers } = respuestaDeContenido(res, {
      inline: params.get('disposition') === 'inline',
    });
    return new Response(res.body, { status, headers });
  }

  if (params.has('papelera')) {
    const res = await driveFetch(ctx, `/api/v1/team-drives/${encodeURIComponent(id)}/trash`);
    if (!res) return respuestaSinSesion();
    if (!res.ok) return json({ error: 'trash_failed' }, res.status >= 500 ? 502 : res.status);
    const body = (await res.json()) as { folders?: RawFolder[]; files?: RawFile[] };
    return json({
      items: [...(body.folders ?? []).map(folderNode), ...(body.files ?? []).map(fileNode)],
    });
  }

  // Navegar una carpeta de la unidad (raíz si ?folder= ausente).
  const qs = new URLSearchParams();
  const folder = params.get('folder')?.trim();
  if (folder) qs.set('folder', folder);
  const cursor = params.get('cursor')?.trim();
  if (cursor) qs.set('cursor', cursor);
  // El orden lo aplica el servicio (keyset por columna); solo pasan valores conocidos.
  const { orden, sentido } = ordenDeLaPeticion(params);
  if (orden) qs.set('orden', orden);
  if (sentido) qs.set('sentido', sentido);
  const suffix = qs.toString() ? `?${qs.toString()}` : '';
  const res = await driveFetch(
    ctx,
    `/api/v1/team-drives/${encodeURIComponent(id)}/children${suffix}`,
  );
  if (!res) return respuestaSinSesion();
  if (!res.ok) return json({ error: 'list_failed' }, res.status >= 500 ? 502 : res.status);
  const body = (await res.json()) as {
    role?: string;
    can_write?: boolean;
    folders?: RawFolder[];
    files?: RawFile[];
    next_cursor?: string;
  };
  const items: TeamNode[] = [
    ...(body.folders ?? []).map(folderNode),
    ...(body.files ?? []).map(fileNode),
  ];
  return json({
    role: body.role ?? 'viewer',
    canWrite: body.can_write === true,
    items,
    ...(body.next_cursor ? { nextCursor: body.next_cursor } : {}),
  });
};

export const POST: APIRoute = async (ctx) => {
  const params = query(ctx);
  const id = params.get('id')?.trim() || '';
  if (!id) return json({ error: 'missing_id' }, 400);
  const restaurar = params.get('restaurar')?.trim();
  if (restaurar) {
    const clase = params.has('carpeta') ? 'folders' : 'files';
    const res = await driveFetch(
      ctx,
      `/api/v1/team-drives/${encodeURIComponent(id)}/${clase}/${encodeURIComponent(restaurar)}/restore`,
      { method: 'POST' },
    );
    if (!res) return respuestaSinSesion();
    if (!res.ok) return json({ error: 'restore_failed' }, res.status >= 500 ? 502 : res.status);
    const r = (await res.json()) as RawFolder & RawFile;
    return json({ resource: params.has('carpeta') ? folderNode(r) : fileNode(r) });
  }
  let body: { parent_id?: unknown; name?: unknown };
  try {
    body = (await ctx.request.json()) as typeof body;
  } catch {
    return json({ error: 'invalid_body' }, 400);
  }
  const name = typeof body.name === 'string' ? body.name.trim() : '';
  if (!name) return json({ error: 'missing_name' }, 400);
  const parent = typeof body.parent_id === 'string' ? body.parent_id.trim() : '';
  const res = await driveFetch(ctx, `/api/v1/team-drives/${encodeURIComponent(id)}/folders`, {
    method: 'POST',
    headers: { 'content-type': 'application/json' },
    body: JSON.stringify(parent ? { parent_id: parent, name } : { name }),
  });
  if (!res) return respuestaSinSesion();
  if (!res.ok) return json({ error: 'folder_failed' }, res.status >= 500 ? 502 : res.status);
  return json({ resource: folderNode((await res.json()) as RawFolder) }, 201);
};

export const PUT: APIRoute = async (ctx) => {
  const params = query(ctx);
  const id = params.get('id')?.trim() || '';
  if (!id) return json({ error: 'missing_id' }, 400);
  const name = params.get('name')?.trim() || '';
  if (!name) return json({ error: 'missing_name' }, 400);
  const folder = params.get('folder')?.trim() || '';
  const type = params.get('type') || 'application/octet-stream';
  // El nombre viaja en ?name= (el servicio lo decodifica con Query().Get, como
  // shared-upload); X-File-Name NO se decodifica, así que evitaría acentos/espacios.
  const goQs = new URLSearchParams();
  if (folder) goQs.set('folder', folder);
  goQs.set('name', name);
  const res = await driveFetch(
    ctx,
    `/api/v1/team-drives/${encodeURIComponent(id)}/files?${goQs.toString()}`,
    { method: 'POST', headers: { 'content-type': type }, ...cuerpoEnFlujo(ctx.request) },
  );
  if (!res) return respuestaSinSesion();
  // Preserva 4xx del servicio y el 507 de cuota (la UI de subida lo distingue).
  if (!res.ok) {
    const status = (res.status >= 400 && res.status < 500) || res.status === 507 ? res.status : 502;
    return json({ error: 'upload_failed' }, status);
  }
  return json({ resource: fileNode((await res.json()) as RawFile) }, 201);
};

export const DELETE: APIRoute = async (ctx) => {
  const params = query(ctx);
  const id = params.get('id')?.trim() || '';
  const fileId = params.get('file')?.trim() || '';
  const folderId = params.get('folder')?.trim() || '';
  if (!id || (!fileId && !folderId)) return json({ error: 'missing_target' }, 400);
  const path = fileId
    ? `/api/v1/team-drives/${encodeURIComponent(id)}/files/${encodeURIComponent(fileId)}`
    : `/api/v1/team-drives/${encodeURIComponent(id)}/folders/${encodeURIComponent(folderId)}`;
  const res = await driveFetch(ctx, path, {
    method: 'DELETE',
    headers: { 'content-type': 'application/octet-stream' },
  });
  if (!res) return respuestaSinSesion();
  if (!res.ok) return json({ error: 'delete_failed' }, res.status >= 500 ? 502 : res.status);
  return json({ ok: true });
};
