/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * BFF de Sytue PDF — LO QUE SE LEE del documento.
 *
 *   POST /api/pdf  { path, op: 'contenido' | 'render' | 'texto' | 'campos' | 'comparar' | 'verificar', … }
 *   POST /api/pdf  { path, op: 'certificado', pkcs12, clavePkcs12 }  → { clave }
 *
 * `certificado` abre un PDF cifrado PARA un certificado (Adobe.PubSec, el «Proteger con
 * certificado» de Acrobat y Foxit): el `.p12` y su contraseña pasan por aquí una vez,
 * hacia el motor, y lo que vuelve es la ficha que desde entonces viaja como `clave`.
 * Ni el `.p12` ni la contraseña se guardan, ni aquí ni en el servicio.
 *
 * El fichero vive en Drive y el motor en el servicio Docs, así que este puente
 * descarga el original con el token de la sesión y lo pasa por `/api/v1/pdf/*`.
 * El token NUNCA llega al navegador.
 *
 * POR QUÉ SE DESCARGA EN CADA LLAMADA en vez de subirlo desde el navegador: el
 * PDF ya está en Drive, y hacer que el usuario lo suba otra vez para verlo sería
 * devolverle el trabajo. El coste se acota pidiendo LOTES de páginas —el visor
 * pide la ventana que se está mirando de una vez— en vez de una llamada por
 * página.
 *
 * CSRF: POST con content-type application/json (fuerza preflight) + cookie
 * same-origin, igual que el resto de BFF de la suite.
 */
import type { APIRoute } from 'astro';
import { respuestaSinSesion } from '@sytue/auth/server';
import { DriveClient, bearer, cuerpoDeError } from '@sytue/api-clients';
import { bff, toBffContext, docsBaseUrl, driveBaseUrl } from '../../lib/auth';
import { base64ABytes } from '../../lib/base64';

export const prerender = false;

/** Operaciones de lectura y a qué endpoint del motor van. */
const RUTAS: Record<string, string> = {
  contenido: '/pdf/content',
  render: '/pdf/render',
  texto: '/pdf/text',
  campos: '/pdf/form',
  indice: '/pdf/inspect',
  comparar: '/pdf/compare',
  verificar: '/pdf/verify',
  'analizar-edicion': '/pdf/edit',
  'comprobar-archivo': '/pdf/tools',
  optimizable: '/pdf/tools',
  'comprobar-imprenta': '/pdf/tools',
  tintas: '/pdf/tools',
  'texto-marcado': '/pdf/tools',
  'texto-paginas': '/pdf/tools',
  'estado-ocr': '/pdf/ocr',
  repasar: '/pdf/ocr',
  adjunto: '/pdf/attachment',
  'detectar-campos': '/pdf/form',
  calcular: '/pdf/form',
  'exportar-datos': '/pdf/form',
  'exportar-comentarios': '/pdf/form',
  'buscar-texto': '/pdf/edit',
  'buscar-zonas': '/pdf/edit',
  'capas-puestas': '/pdf/edit',
  'censura-pendiente': '/pdf/edit',
  'proponer-indice': '/pdf/edit',
  'proponer-division': '/pdf/edit',
  articulos: '/pdf/edit',
  acciones: '/pdf/edit',
  destinos: '/pdf/edit',
  contar: '/pdf/edit',
  espacio: '/pdf/edit',
  fuentes: '/pdf/edit',
  imagenes: '/pdf/edit',
  objetos: '/pdf/edit',
  refluido: '/pdf/edit',
  textos: '/pdf/edit',
  exportar: '/pdf/edit',
  accesibilidad: '/pdf/edit',
  certificado: '/pdf/certificate',
};

/**
 * Cota de lo que se acepta procesar, y ahora sí alineada con el motor: el
 * servicio corta en `domain.MaxPDFBytes` = 100 MiB, por fichero y también en
 * el cuerpo entero de la petición. El BFF rechaza antes de descargar de Drive y
 * reenviar al motor un fichero que éste nunca podrá abrir. A diferencia del
 * importador ofimático, el PDF tiene una cota propia: su lectura es perezosa y
 * no descomprime el documento entero al abrirlo.
 */
const MAX_BYTES = 100 * 1024 * 1024;

/** Para qué papel se comprueba, y lo que se le pide, o qué página se separa y cómo. */
const CAMPOS_DE_IMPRENTA: Record<string, readonly string[]> = {
  'comprobar-imprenta': ['condicion', 'ppp', 'ppplinea', 'sangre', 'margen', 'tinta'],
  tintas: ['condicion', 'perfil', 'pagina', 'escala', 'anotaciones', 'sobreimpresion'],
};

interface Cuerpo {
  campos?: unknown;
  /** Qué buscar y por qué cambiarlo (op `buscar-texto`). */
  busqueda?: unknown;
  /** Cómo se divide: `DivisionPedida` del motor. */
  division?: unknown;
  /** Nombre del fichero incrustado a extraer (op `adjunto`)… */
  nombre?: unknown;
  /** …y cuál de los que se llaman así (`Adjunto.cual`). */
  cual?: unknown;
  /** En vez de los dos, el `id` de un vídeo o un sonido de una página. */
  multimedia?: unknown;
  /** Lo escrito en el formulario y sin guardar (op `calcular`). */
  valores?: unknown;
  path?: unknown;
  path2?: unknown; // el segundo documento, solo para comparar
  op?: unknown;
  clave?: unknown; // contraseña de apertura, si el PDF la pide
  clave2?: unknown; // la del segundo, al comparar
  texto?: unknown; // lo seleccionado, para contarlo
  idioma?: unknown; // los del texto marcado, que sale en `txt`, `csv` o `md`
  rotulos?: unknown;
  lista?: unknown; // `comentarios`: todos en una hoja, en vez del texto marcado
  paginas?: unknown; // «1-4» para el render por lotes y las imágenes
  /** A qué formato y cómo (op `exportar`). */
  exportar?: unknown;
  pagina?: unknown;
  escala?: unknown;
  /** Dibujar para el papel: `sin-comentarios` o `solo-pagina`. */
  anotaciones?: unknown;
  pintada?: unknown;
  /** Dibujar los trazos a un píxel: `finas`. */
  lineas?: unknown;
  /** Comparar: `lado` (lo que dicen, con dónde), `visual` (por píxeles) o `texto` (por páginas). */
  modo?: unknown;
  /** Comparar en modo visual: qué página va con cuál, «1-1 0-2 2-3». */
  parejas?: unknown;
  /** Comparar: `comentarios` da los cambios como anotaciones del segundo. */
  salida?: unknown;
  /** Comparar y dibujar lo que se firmó con esa firma, contada desde uno. */
  firma?: unknown;
  /** Comparar en modo visual: diferencia de tono por canal (1-255) que se ignora. */
  tolerancia?: unknown;
  /**
   * `svg` (lo de siempre, y lo que usa esta web) o `png`. El PNG existe para el
   * cliente que no tiene un motor de SVG con texto detrás —el escritorio Fyne—;
   * pierde la selección y la lectura en voz alta, así que aquí no se usa.
   */
  formato?: unknown;
  /** Al buscar en uno del equipo, sus bytes en base64: no se guarda. */
  original?: unknown;
  /** Abrir con certificado: el `.p12`/`.pfx` en base64 y su contraseña. */
  pkcs12?: unknown;
  clavePkcs12?: unknown;
}

export const POST: APIRoute = async (ctx) => {
  const session = await bff.getSession(toBffContext(ctx));
  if (!session) return respuestaSinSesion();

  let cuerpo: Cuerpo;
  try {
    cuerpo = (await ctx.request.json()) as Cuerpo;
  } catch {
    return json({ error: 'invalid_json' }, 400);
  }

  const op = typeof cuerpo.op === 'string' ? cuerpo.op.trim() : '';
  const ruta = RUTAS[op];
  if (!ruta) return json({ error: 'bad_op' }, 400);

  const formato = texto(cuerpo.formato);
  if (op !== 'texto-marcado' && formato !== '' && formato !== 'svg' && formato !== 'png') {
    return json({ error: 'bad_format' }, 400);
  }

  const rutas = [texto(cuerpo.path), texto(cuerpo.path2)].filter((p) => p !== '');
  if (rutas.length === 0) return json({ error: 'missing_path' }, 400);
  const firma = entero(cuerpo.firma);
  // Con una firma, uno: se compara con lo que se firmó.
  if (op === 'comparar' && rutas.length !== (firma === '' ? 2 : 1)) {
    return json({ error: 'need_two_files' }, 400);
  }

  const client = new DriveClient({
    baseUrl: driveBaseUrl(),
    auth: bearer(session.tokens.accessToken),
  });
  const form = new FormData();
  let total = 0;
  for (const p of rutas) {
    let original: Blob;
    try {
      original =
        texto(cuerpo.original) !== ''
          ? new Blob([base64ABytes(texto(cuerpo.original))])
          : await client.download(p);
    } catch {
      return json({ error: 'download_failed' }, 404);
    }
    total += original.size;
    if (total > MAX_BYTES) return json({ error: 'too_large' }, 413);
    form.append('file', original, nombreDe(p));
  }

  // Al comparar, una por fichero y en su orden, aunque alguno no la pida.
  const claves = [texto(cuerpo.clave)];
  if (cuerpo.clave2 !== undefined) claves.push(texto(cuerpo.clave2));
  if (claves.some((c) => c !== '')) for (const c of claves) form.append('clave', c);
  if (op === 'render') {
    if (texto(cuerpo.paginas) !== '') form.append('paginas', texto(cuerpo.paginas));
    if (entero(cuerpo.pagina) !== '') form.append('pagina', entero(cuerpo.pagina));
    if (typeof cuerpo.escala === 'number' && cuerpo.escala > 0) {
      form.append('escala', String(cuerpo.escala));
    }
    if (formato !== '') form.append('formato', formato);
    for (const campo of ['anotaciones', 'lineas'] as const)
      if (texto(cuerpo[campo]) !== '') form.append(campo, texto(cuerpo[campo]));
    if (cuerpo.pintada === '1') form.append('pintada', '1');
    if (firma !== '') form.append('firma', firma);
  }
  if (op === 'comparar' && texto(cuerpo.modo) !== '') {
    if (!['texto', 'lado', 'visual'].includes(texto(cuerpo.modo))) {
      return json({ error: 'bad_mode' }, 400);
    }
    form.append('modo', texto(cuerpo.modo));
    // Los límites de verdad los pone el motor, que rechaza lo que se pase; aquí solo
    // se deja pasar lo que tiene forma de número.
    if (firma !== '') form.append('firma', firma);
    for (const campo of ['parejas', 'salida', 'rotulos'] as const)
      if (texto(cuerpo[campo]) !== '') form.append(campo, texto(cuerpo[campo]));
    if (entero(cuerpo.pagina) !== '') form.append('pagina', entero(cuerpo.pagina));
    if (entero(cuerpo.tolerancia) !== '') form.append('tolerancia', entero(cuerpo.tolerancia));
    if (typeof cuerpo.escala === 'number' && cuerpo.escala > 0) {
      form.append('escala', String(cuerpo.escala));
    }
  }
  if (op === 'campos') form.append('op', 'leer');
  if (op === 'exportar-datos') form.append('op', 'exportar-datos');
  if (op === 'exportar-comentarios') {
    // En FDF, que lleva también el dibujo de cada uno: en un XFDF solo viaja el de los sellos.
    form.append('op', 'exportar-comentarios');
    form.append('formato', 'fdf');
  }
  if (op === 'buscar-texto') {
    form.append('op', 'buscar-reemplazar');
    form.append('busqueda', JSON.stringify(cuerpo.busqueda ?? {}));
  }
  if (op === 'proponer-division') {
    form.append('op', op);
    form.append('division', JSON.stringify(cuerpo.division ?? {}));
  }
  if (op === 'buscar-zonas') {
    form.append('op', 'buscar-zonas');
    form.append('busqueda', JSON.stringify(cuerpo.busqueda ?? {}));
  }
  if (
    [
      'capas-puestas',
      'censura-pendiente',
      'accesibilidad',
      'proponer-indice',
      'articulos',
      'acciones',
      'destinos',
      'espacio',
      'fuentes',
    ].includes(op)
  ) {
    form.append('op', op);
  }
  if (['imagenes', 'objetos', 'refluido', 'textos', 'repasar', 'exportar'].includes(op)) {
    form.append('op', op);
    if (texto(cuerpo.paginas) !== '') form.append('paginas', texto(cuerpo.paginas));
    if (op === 'exportar') form.append('exportar', JSON.stringify(cuerpo.exportar ?? {}));
  }
  if (op === 'contar' || op === 'texto-marcado') {
    form.append('op', op);
    for (const campo of ['paginas', 'texto', 'formato', 'idioma', 'rotulos', 'lista'] as const)
      if (texto(cuerpo[campo]) !== '') form.append(campo, texto(cuerpo[campo]));
  }
  if (op === 'detectar-campos') {
    form.append('op', 'detectar');
    if (entero(cuerpo.pagina) !== '') form.append('pagina', entero(cuerpo.pagina));
  }
  if (op === 'calcular') {
    form.append('op', 'calcular');
    form.append('valores', JSON.stringify(cuerpo.valores ?? {}));
  }
  if (op === 'analizar-edicion') {
    form.append('op', 'analizar');
    if (entero(cuerpo.pagina) !== '') form.append('pagina', entero(cuerpo.pagina));
  }
  if (op === 'comprobar-archivo' || op === 'optimizable' || op === 'texto-paginas')
    form.append('op', op);
  if (CAMPOS_DE_IMPRENTA[op]) {
    form.append('op', op);
    const campos = (cuerpo.campos ?? {}) as Record<string, unknown>;
    for (const campo of CAMPOS_DE_IMPRENTA[op]) {
      const v = campos[campo];
      if (typeof v === 'string' || typeof v === 'number') form.append(campo, String(v));
    }
  }
  if (op === 'estado-ocr') form.append('op', 'estado');
  if (op === 'certificado') {
    const p12 = texto(cuerpo.pkcs12);
    if (p12 === '') return json({ error: 'missing_certificate' }, 400);
    let binario: Uint8Array<ArrayBuffer>;
    try {
      binario = base64ABytes(p12);
    } catch {
      return json({ error: 'missing_certificate' }, 400);
    }
    form.append('pkcs12', new Blob([binario]), 'certificado.p12');
    // Sin `trim`: una contraseña puede acabar en espacio.
    form.append('clave_p12', typeof cuerpo.clavePkcs12 === 'string' ? cuerpo.clavePkcs12 : '');
  }
  if (op === 'adjunto') {
    // Uno de la lista, por su nombre, o el de un recuadro de una página.
    const multimedia = texto(cuerpo.multimedia);
    const nombre = texto(cuerpo.nombre);
    if (nombre === '' && multimedia === '') return json({ error: 'missing_name' }, 400);
    if (multimedia === '') form.append('nombre', nombre);
    else form.append('multimedia', multimedia);
    // Cuál de los que se llaman igual. Lo que no sea un entero ≥ 0 no se reenvía
    // tal cual: el motor lo rechaza con su error.
    if (cuerpo.cual !== undefined) {
      const cual =
        typeof cuerpo.cual === 'number' && Number.isSafeInteger(cuerpo.cual) && cuerpo.cual >= 0
          ? cuerpo.cual
          : -1;
      form.append('cual', String(cual));
    }
  }

  let res: Response;
  try {
    res = await fetch(`${docsBaseUrl()}/api/v1${ruta}`, {
      method: 'POST',
      headers: { authorization: `Bearer ${session.tokens.accessToken}` },
      body: form,
    });
  } catch {
    return json({ error: 'docs_unreachable' }, 502);
  }
  // Una página en PNG también es binaria, pero es una IMAGEN que el cliente
  // pinta, no una descarga: se reenvía con su tipo y sin `content-disposition`.
  // Un lote de PNG viene en JSON con base64 y sigue el camino normal.
  if (op === 'render' && formato === 'png' && res.ok && texto(cuerpo.paginas) === '') {
    return new Response(await res.arrayBuffer(), {
      status: 200,
      headers: {
        'content-type': 'image/png',
        'x-content-type-options': 'nosniff',
        'cache-control': 'no-store',
      },
    });
  }
  // El adjunto es BINARIO: `reenviar` lee la respuesta como texto y eso
  // destrozaría cualquier fichero que no sea UTF-8 —un ZIP, una imagen—.
  if (['adjunto', 'exportar', 'exportar-datos', 'exportar-comentarios'].includes(op) && res.ok) {
    return new Response(await res.arrayBuffer(), {
      status: 200,
      headers: {
        // Se REESCRIBEN las dos cabeceras que deciden qué hace el navegador, sin
        // mirar lo que venga: el fichero lo eligió quien hizo el PDF, y honrar un
        // `text/html` suyo sería servir HTML ajeno desde el origen de la sesión.
        'content-type': 'application/octet-stream',
        'content-disposition':
          res.headers.get('content-disposition') ?? 'attachment; filename="descarga"',
        'x-content-type-options': 'nosniff',
        'cache-control': 'no-store',
      },
    });
  }
  return await reenviar(res);
};

/**
 * Reenvía la respuesta del motor. Un 4xx suyo es ACCIONABLE por el usuario —el
 * PDF pide contraseña, la página no existe— así que su mensaje y su código se
 * propagan tal cual en vez de aplanarse a un «error» que no dice nada: el código
 * `pdf_password_required` es lo que hace que la interfaz abra el diálogo de
 * contraseña en lugar de enseñar un aviso rojo y quedarse ahí.
 */
async function reenviar(res: Response): Promise<Response> {
  const bruto = await res.text().catch(() => '');
  if (res.ok) {
    return new Response(bruto, {
      status: res.status,
      headers: {
        'content-type': res.headers.get('content-type') ?? 'application/json; charset=utf-8',
        'cache-control': 'no-store',
      },
    });
  }
  const detalle = cuerpoDeError(bruto);
  return json(
    { error: 'pdf_failed', code: detalle.code, message: detalle.message },
    res.status >= 500 ? 502 : res.status,
  );
}

function texto(v: unknown): string {
  return typeof v === 'string' ? v.trim() : '';
}

function entero(v: unknown): string {
  if (typeof v === 'number' && Number.isFinite(v)) return String(Math.trunc(v));
  if (typeof v === 'string' && /^\d+$/.test(v.trim())) return v.trim();
  return '';
}

function nombreDe(path: string): string {
  const partes = path.split('/').filter(Boolean);
  return partes[partes.length - 1] ?? 'documento.pdf';
}

function json(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'content-type': 'application/json; charset=utf-8', 'cache-control': 'no-store' },
  });
}
