/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * POST /api/pdf-datos — los datos de unos formularios y una hoja de cálculo.
 *
 *   { op: 'reunir', rutas: string[], ficheros: [{ nombre, datos }], formato, … }
 *   { op: 'repartir' | 'mirar-hoja', path, hoja, columna, unir, … }
 *   { op: 'pdfs', rutas: string[] } → las de los PDF de esas carpetas
 *
 * `reunir` baja de Drive los PDF de `rutas` —una carpeta, acabada en «/», son todos los
 * suyos— y añade los que llegan del equipo; `repartir` rellena el formulario `path` una vez
 * por fila de la hoja. Lo que sale se descarga: aquí no se guarda ni se escribe en Drive.
 * Contesta un formulario con `datos` y el `informe`, que puede no caber en una cabecera.
 */
import type { APIRoute } from 'astro';
import { respuestaSinSesion } from '@sytue/auth/server';
import { DriveClient, bearer, cuerpoDeError } from '@sytue/api-clients';
import { bff, toBffContext, docsBaseUrl, driveBaseUrl } from '../../lib/auth';
import { base64ABytes } from '../../lib/base64';
import {
  esCarpeta,
  informeDeDatos,
  MAX_DOCUMENTOS,
  porNombre,
  type DocumentoOmitido,
} from '../../pdf/hojas';

export const prerender = false;

/** El tope del motor (`pdf.MaxPDFBytes`). */
const MAX_BYTES = 100 * 1024 * 1024;
/** Cuántos se bajan de Drive a la vez. */
const A_LA_VEZ = 6;

/** Los campos que se pasan tal cual (`pdf.FormSheetFields`). */
const CAMPOS = ['idioma', 'formato', 'fichero', 'firmado', 'columna', 'unir', 'invalidar_firmas'];

export const POST: APIRoute = async (ctx) => {
  const session = await bff.getSession(toBffContext(ctx));
  if (!session) return respuestaSinSesion();

  let cuerpo: Record<string, unknown>;
  try {
    cuerpo = (await ctx.request.json()) as Record<string, unknown>;
  } catch {
    return json({ error: 'invalid_json' }, 400);
  }
  const op = texto(cuerpo.op);
  const reunir = op === 'reunir';
  if (!reunir && !['repartir', 'mirar-hoja', 'pdfs'].includes(op))
    return json({ error: 'bad_op' }, 400);

  const client = new DriveClient({
    baseUrl: driveBaseUrl(),
    auth: bearer(session.tokens.accessToken),
  });
  if (op === 'pdfs') {
    const omitidos: DocumentoOmitido[] = [];
    const rutas = await conCarpetas(client, lista(cuerpo.rutas).map(texto), omitidos);
    return json({ rutas, omitidos }, 200);
  }
  const form = new FormData();
  form.append('op', op);
  for (const campo of CAMPOS) {
    if (typeof cuerpo[campo] === 'string') form.append(campo, cuerpo[campo]);
  }
  if (texto(cuerpo.clave) !== '') form.append('clave', texto(cuerpo.clave));

  const omitidos: DocumentoOmitido[] = [];
  let total = 0;
  let van = 0;
  const anadir = (campo: string, datos: Blob, nombre: string): void => {
    form.append(campo, new File([datos], nombre));
    total += datos.size;
    van += 1;
  };
  try {
    if (reunir) {
      const rutas = await conCarpetas(client, lista(cuerpo.rutas).map(texto), omitidos);
      const sueltos = lista(cuerpo.ficheros);
      if (rutas.length + sueltos.length > MAX_DOCUMENTOS) {
        const details = { max: String(MAX_DOCUMENTOS) };
        return json({ error: 'pdf_too_many_documents', details }, 413);
      }
      for (let i = 0; i < rutas.length && total <= MAX_BYTES; i += A_LA_VEZ) {
        const tanda = rutas.slice(i, i + A_LA_VEZ);
        const bajados = await Promise.allSettled(tanda.map((p) => client.download(p)));
        for (const [k, r] of bajados.entries()) {
          const nombre = nombreDe(tanda[k]!);
          if (r.status === 'fulfilled') anadir('file', r.value, nombre);
          else omitidos.push({ nombre, motivo: 'download_failed' });
        }
      }
      for (const f of sueltos as { nombre?: unknown; datos?: unknown }[]) {
        anadir('file', new Blob([base64ABytes(String(f.datos))]), texto(f.nombre));
      }
      if (van === 0) return json({ error: 'download_failed' }, 404);
    } else {
      const path = texto(cuerpo.path);
      if (path === '') return json({ error: 'missing_path' }, 400);
      const original = await client.download(path).catch(() => null);
      if (!original) return json({ error: 'download_failed' }, 404);
      anadir('file', original, nombreDe(path));
      anadir('datos', new Blob([base64ABytes(texto(cuerpo.hoja))]), 'hoja.csv');
    }
  } catch {
    return json({ error: 'bad_request' }, 400); // base64 mal formado
  }
  if (total > MAX_BYTES) return json({ error: 'too_large' }, 413);

  let res: Response;
  try {
    res = await fetch(`${docsBaseUrl()}/api/v1/pdf/form`, {
      method: 'POST',
      headers: { authorization: `Bearer ${session.tokens.accessToken}` },
      body: form,
    });
  } catch {
    return json({ error: 'docs_unreachable' }, 502);
  }
  if (!res.ok) {
    const { code, message, params } = cuerpoDeError(await res.text().catch(() => ''));
    const status = res.status >= 500 ? 502 : res.status;
    return json({ error: 'pdf_failed', code, message, details: params }, status);
  }
  const informe = informeDeDatos(res.headers.get('x-sytue-informe'));
  informe.omitidos.push(...omitidos);
  const salida = new FormData();
  salida.append('informe', JSON.stringify(informe));
  salida.append('datos', await res.blob());
  return new Response(salida, { headers: { 'cache-control': 'no-store' } });
};

/** Las rutas con cada carpeta cambiada por sus PDF, sin repetir ninguno. */
async function conCarpetas(
  client: DriveClient,
  rutas: string[],
  omitidos: DocumentoOmitido[],
): Promise<string[]> {
  const todas = new Set<string>();
  for (const ruta of rutas) {
    if (!esCarpeta(ruta)) {
      if (ruta !== '') todas.add(ruta);
      continue;
    }
    const suyos: string[] = [];
    try {
      let cursor: string | undefined;
      do {
        const pagina = await client.listPage(ruta.replace(/\/+$/, '') || '/', {
          cursor,
          limit: 500,
        });
        for (const x of pagina.items)
          if (!x.isDirectory && /\.pdf$/i.test(x.name)) suyos.push(x.path);
        cursor = pagina.nextCursor;
      } while (cursor && todas.size + suyos.length <= MAX_DOCUMENTOS);
    } catch {
      omitidos.push({ nombre: ruta, motivo: 'download_failed' });
    }
    for (const suyo of suyos.sort(porNombre)) todas.add(suyo);
  }
  return [...todas];
}

const lista = (v: unknown): unknown[] => (Array.isArray(v) ? v : []);
const texto = (v: unknown): string => (typeof v === 'string' ? v.trim() : '');
const nombreDe = (path: string): string => path.split('/').filter(Boolean).pop() ?? 'documento.pdf';

function json(body: unknown, status: number): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'content-type': 'application/json; charset=utf-8', 'cache-control': 'no-store' },
  });
}
