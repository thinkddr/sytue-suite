/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * BFF de Sytue PDF — LO QUE CAMBIA el documento: anotar, rellenar, organizar,
 * proteger, censurar y firmar.
 *
 *   POST /api/pdf-aplicar  { path, op, …, destino: 'guardar' | 'copia' }
 *   POST /api/pdf-aplicar  { path, pasos: [{ op, … }, …], numeros, firmados }
 *
 * Con `pasos` el documento pasa por todos (`encadenar`) bajándose y subiéndose una sola
 * vez, y lo que sale es una copia.
 *
 * DÓNDE VA EL RESULTADO, que es la decisión importante:
 *
 *   - `guardar` sobrescribe el fichero de Drive. Es lo correcto para anotar y
 *     rellenar —es el MISMO documento y Drive conserva la versión anterior en su
 *     historial, así que quien se arrepienta la recupera—.
 *   - `copia` deja un fichero nuevo al lado. Es lo obligado para lo que NO tiene
 *     vuelta atrás: censurar destruye contenido, aplanar quita los campos y
 *     firmar ata el fichero a un momento. Pisar el original ahí sería tirar algo
 *     que no se puede recuperar.
 *
 * Censurar y aplanar fuerzan `copia` aunque pidan otra cosa: la interfaz lo
 * avisa, y el servidor no se fía de que lo haya hecho.
 *
 * CSRF: POST con content-type application/json + cookie same-origin.
 */
import { ErrorPDF } from '../../pdf/api';
import {
  convertidoDe,
  encadenar,
  type Convertido,
  type Hecho,
  type Numeros,
  type Paso,
} from '../../pdf/encadenar';
import { losDemas, marcadoresParaElMotor } from '../../pdf/losDemas';
import { comentariosTraidos } from '../../pdf/intercambio';
import type { APIRoute } from 'astro';
import { respuestaSinSesion } from '@sytue/auth/server';
import { DriveClient, HttpError, bearer, cuerpoDeError } from '@sytue/api-clients';
import { bff, toBffContext, docsBaseUrl, driveBaseUrl } from '../../lib/auth';
import { base64ABytes } from '../../lib/base64';

export const prerender = false;

/** El tope del motor (`domain.MaxPDFBytes`), que vale por fichero Y para el
 *  cuerpo entero. Ver la explicación larga en `pdf.ts`. */
const MAX_BYTES = 100 * 1024 * 1024;

/** op → endpoint del motor y el `op` que espera dentro. */
const OPERACIONES: Record<string, { ruta: string; motor?: string; siempreCopia?: boolean }> = {
  anotar: { ruta: '/pdf/annotate', motor: 'poner' },
  'borrar-anotacion': { ruta: '/pdf/annotate', motor: 'borrar' },
  'aplanar-anotaciones': { ruta: '/pdf/annotate', motor: 'aplanar', siempreCopia: true },
  // Responder NO deja copia: un hilo de revisión se sigue sobre el mismo
  // documento, y una copia por réplica haría ilegible la conversación.
  responder: { ruta: '/pdf/annotate', motor: 'responder' },
  marcar: { ruta: '/pdf/annotate', motor: 'marcar' },
  enlaces: { ruta: '/pdf/annotate', motor: 'enlaces' },
  'cambiar-comentario': { ruta: '/pdf/annotate', motor: 'cambiar' },
  'borrar-trazos': { ruta: '/pdf/annotate', motor: 'goma' },
  'guardar-censura': { ruta: '/pdf/annotate', motor: 'censura' },
  'crear-campos': { ruta: '/pdf/form', motor: 'crear', siempreCopia: true },
  'cambiar-campos': { ruta: '/pdf/form', motor: 'cambiar' },
  'ordenar-campos': { ruta: '/pdf/form', motor: 'ordenar' },
  'duplicar-campos': { ruta: '/pdf/form', motor: 'duplicar' },
  'importar-datos': { ruta: '/pdf/form', motor: 'importar-datos', siempreCopia: true },
  // Traer comentarios es como anotar: el mismo documento con más notas.
  'importar-comentarios': { ruta: '/pdf/form', motor: 'importar-comentarios' },
  rellenar: { ruta: '/pdf/form', motor: 'rellenar' },
  'aplanar-formulario': { ruta: '/pdf/form', motor: 'aplanar', siempreCopia: true },
  'exportar-formulario': { ruta: '/pdf/form', motor: 'exportar-datos', siempreCopia: true },
  proteger: { ruta: '/pdf/protect', motor: 'proteger', siempreCopia: true },
  'proteger-certificado': {
    ruta: '/pdf/protect',
    motor: 'proteger-certificado',
    siempreCopia: true,
  },
  desproteger: { ruta: '/pdf/protect', motor: 'desproteger', siempreCopia: true },
  sanear: { ruta: '/pdf/protect', motor: 'sanear', siempreCopia: true },
  metadatos: { ruta: '/pdf/protect', motor: 'metadatos' },
  redactar: { ruta: '/pdf/protect', motor: 'redactar', siempreCopia: true },
  firmar: { ruta: '/pdf/sign', motor: 'dibujada', siempreCopia: true },
  'firmar-certificado': { ruta: '/pdf/sign', motor: 'certificado', siempreCopia: true },
  paginas: { ruta: '/pdf/pages', siempreCopia: true },
  comprimir: { ruta: '/pdf/tools', motor: 'comprimir', siempreCopia: true },
  recortar: { ruta: '/pdf/tools', motor: 'recortar', siempreCopia: true },
  archivo: { ruta: '/pdf/tools', motor: 'archivo', siempreCopia: true },
  tamano: { ruta: '/pdf/tools', motor: 'tamano', siempreCopia: true },
  grises: { ruta: '/pdf/tools', motor: 'grises', siempreCopia: true },
  // Enderezar y limpiar escaneos cambia la prueba: el original se queda como estaba.
  escaneos: { ruta: '/pdf/tools', motor: 'escaneos', siempreCopia: true },
  imprenta: { ruta: '/pdf/tools', motor: 'imprenta', siempreCopia: true },
  'resumen-comentarios': { ruta: '/pdf/tools', motor: 'resumir-comentarios', siempreCopia: true },
  // Una cartera lleva los ficheros de `rutas` tal cual —las imágenes NO se
  // convierten en página— y cada uno en su carpeta (`carpetas`).
  cartera: { ruta: '/pdf/tools', motor: 'cartera', siempreCopia: true },
  'editar-texto': { ruta: '/pdf/edit', motor: 'texto', siempreCopia: true },
  'reemplazar-texto': { ruta: '/pdf/edit', motor: 'buscar-reemplazar', siempreCopia: true },
  // Las imágenes se mueven y se estiran sobre la página, un gesto tras otro: una copia por
  // gesto no se podría seguir. Drive guarda la versión de antes.
  'editar-imagen': { ruta: '/pdf/edit', motor: 'imagen' },
  'poner-imagen': { ruta: '/pdf/edit', motor: 'poner-imagen' },
  // El texto, igual: se escribe sobre la página, un bloque tras otro.
  'editar-bloque': { ruta: '/pdf/edit', motor: 'bloque' },
  'poner-texto': { ruta: '/pdf/edit', motor: 'poner-texto' },
  capas: { ruta: '/pdf/edit', motor: 'capas' },
  // Reescribe el árbol de marcadores entero: deja copia porque perder el índice
  // que traía un documento ajeno no se recupera de otra forma.
  indice: { ruta: '/pdf/edit', motor: 'indice', siempreCopia: true },
  rotulos: { ruta: '/pdf/edit', motor: 'rotulos' },
  apertura: { ruta: '/pdf/edit', motor: 'apertura' },
  'cambiar-articulo': { ruta: '/pdf/edit', motor: 'cambiar-articulo' },
  'cambiar-destino': { ruta: '/pdf/edit', motor: 'cambiar-destino' },
  'quitar-acciones': { ruta: '/pdf/edit', motor: 'quitar-acciones' },
  transiciones: { ruta: '/pdf/edit', motor: 'transiciones' },
  'escala-pagina': { ruta: '/pdf/edit', motor: 'escala-pagina' },
  // Etiquetar anexa: no se ve en la página ni se pierde nada de lo que había.
  etiquetar: { ruta: '/pdf/edit', motor: 'etiquetar' },
  etiquetas: { ruta: '/pdf/edit', motor: 'etiquetas' },
  // Adjuntar y quitar un adjunto se quedan en el mismo fichero, como anotar y
  // borrar una anotación: Drive guarda la versión de antes, y un clip de una
  // página ES una anotación.
  adjuntar: { ruta: '/pdf/edit', motor: 'adjuntar' },
  'quitar-adjunto': { ruta: '/pdf/edit', motor: 'quitar-adjunto' },
  'poner-multimedia': { ruta: '/pdf/edit', motor: 'poner-multimedia' },
  'cambiar-multimedia': { ruta: '/pdf/edit', motor: 'cambiar-multimedia' },
  'quitar-multimedia': { ruta: '/pdf/edit', motor: 'quitar-multimedia' },
  // Lo que sale no es un PDF: la copia lleva la extensión de su formato.
  exportar: { ruta: '/pdf/edit', motor: 'exportar', siempreCopia: true },
  'capa-de-texto': { ruta: '/pdf/ocr', motor: 'capa', siempreCopia: true },
  // Reconocer SIEMPRE deja copia: el original escaneado es la prueba, y una capa
  // de texto mal reconocida encima del único ejemplar no se deshace.
  'reconocer-texto': { ruta: '/pdf/ocr', motor: 'reconocer', siempreCopia: true },
  // Corregir una palabra de lo reconocido anexa y no toca la hoja escaneada.
  'corregir-texto': { ruta: '/pdf/ocr', motor: 'corregir' },
  // Añadir validación a largo plazo: anexa al final sin tocar lo firmado, como
  // Acrobat y Foxit, así que se queda en el mismo fichero.
  validacion: { ruta: '/pdf/ltv' },
};

interface Cuerpo {
  path?: unknown;
  op?: unknown;
  destino?: unknown;
  clave?: unknown;
  sufijo?: unknown;
  /** Carga útil de la operación, ya en la forma que espera el motor. */
  datos?: unknown;
  /** Campos sueltos del formulario (op de páginas, contraseñas, permisos). */
  campos?: unknown;
  /** Certificado y clave privada en PEM, para firmar. */
  certificado?: unknown;
  clavePrivada?: unknown;
  /** Certificado .p12/.pfx en base64 y su contraseña. Manda sobre los PEM. */
  pkcs12?: unknown;
  clavePkcs12?: unknown;
  /** La imagen que se pone, como dataURL (`editar-imagen` y `poner-imagen`). */
  imagen?: unknown;
  /** El fichero que se adjunta, en base64 (op `adjuntar`); su nombre y
   *  descripción van en `campos`. */
  adjunto?: unknown;
  /** La imagen o el PDF de una marca de agua o un fondo, en base64 (op `paginas`). */
  fichero?: unknown;
  /** Datos de formulario o comentarios en XFDF (`importar-datos`, `importar-comentarios`). */
  xfdf?: unknown;
  /** O en FDF, que es binario: como dataURL o base64. */
  fdf?: unknown;
  /** Qué buscar y por qué cambiarlo (op `reemplazar-texto`). */
  busqueda?: unknown;
  /** Coincidencias marcadas; vacío = todas (op `reemplazar-texto`). */
  elegidas?: unknown;
  /**
   * Rutas de Drive de lo que se añade DETRÁS del actual, para `combinar`, o
   * `{pdf}` en base64 con lo que se ha pegado (`losDemas.ts`).
   * Acepta PDF e imágenes; las imágenes se convierten antes (ver abajo).
   *
   * El motor acepta varios ficheros en el mismo campo `file` desde que existe
   * (`CombinarPDF(docs...)`, y rechaza con «Combining needs at least two files»
   * si le llega uno), pero este puente mandaba SIEMPRE uno solo: la operación
   * estaba implementada de punta a punta y era inalcanzable desde la aplicación.
   */
  rutas?: unknown;
  /** Con qué marcador entra cada fichero al combinar, el actual primero; vacío, sin él. */
  marcadores?: unknown;
  /** La carpeta de cada una de `rutas` en una cartera, en paralelo; «» la raíz. */
  carpetas?: unknown;
  /** Varias operaciones seguidas, en vez de `op`. */
  pasos?: unknown;
  /** Con `pasos`: por qué número va cada numeración, y si se pierden las firmas. */
  numeros?: unknown;
  firmados?: unknown;
  /** Con `pasos`: el documento en base64, si está en el equipo y no en `path`. */
  original?: unknown;
}

/** Lo que se contesta en vez del resultado. */
class Rechazo extends ErrorPDF {
  constructor(
    readonly cuerpo: Record<string, unknown> & { error: string },
    estado: number,
  ) {
    const { error, code, message, details } = cuerpo;
    super(texto(message), texto(code) || error, estado, details as Record<string, string>);
  }
}

/** Cuántas operaciones se encadenan: cada una es una llamada al motor. */
const MAX_PASOS = 30;

/** Tope de ficheros por combinación. */
const MAX_COMBINAR = 20;

/** Lo que el motor sabe convertir a página (`op=imagenes-a-pdf`). */
const IMAGENES = /\.(jpe?g|png|gif|webp|bmp|tiff?)$/i;

export const POST: APIRoute = async (ctx) => {
  const session = await bff.getSession(toBffContext(ctx));
  if (!session) return respuestaSinSesion();

  let cuerpo: Cuerpo;
  try {
    cuerpo = (await ctx.request.json()) as Cuerpo;
  } catch {
    return json({ error: 'invalid_json' }, 400);
  }

  const pasos = Array.isArray(cuerpo.pasos) ? (cuerpo.pasos as Paso[]) : undefined;
  const conocidas = (pasos ?? [cuerpo]).every((p) => Object.hasOwn(OPERACIONES, texto(p.op)));
  if (!conocidas || pasos?.length === 0) return json({ error: 'bad_op' }, 400);
  if (pasos && pasos.length > MAX_PASOS) return json({ error: 'too_many_steps' }, 400);
  const path = texto(cuerpo.path);
  if (!path) return json({ error: 'missing_path' }, 400);

  const token = session.tokens.accessToken;
  const client = new DriveClient({ baseUrl: driveBaseUrl(), auth: bearer(token) });
  let original: Blob;
  try {
    original =
      pasos && texto(cuerpo.original) !== ''
        ? new Blob([base64ABytes(texto(cuerpo.original))])
        : await client.download(path);
  } catch {
    return json({ error: 'download_failed' }, 404);
  }
  if (original.size > MAX_BYTES) return json({ error: 'too_large' }, 413);

  try {
    if (pasos) return await seguidos(cuerpo, pasos, original, path, client, token);
    const op = texto(cuerpo.op);
    const { datos, tipo = '', avisos } = await operar(cuerpo, op, original, path, client, token);
    // Imprimir con marcas, sangrado, sobreimpresión o marcadores genera un PDF listo para el papel
    // que se imprime sin dejar una copia nueva en Drive.
    const camposOp =
      cuerpo.campos && typeof cuerpo.campos === 'object'
        ? texto((cuerpo.campos as Record<string, unknown>).op)
        : '';
    if (op === 'paginas' && camposOp === 'imprimir' && texto(cuerpo.destino) === 'imprimir') {
      return new Response(await datos.arrayBuffer(), {
        status: 200,
        headers: {
          'content-type': 'application/pdf',
          'x-content-type-options': 'nosniff',
          'cache-control': 'no-store',
        },
      });
    }
    const convertido = convertidoDe(
      op,
      cuerpo.datos,
      tipo,
      cuerpo.campos as Record<string, unknown> | undefined,
    );
    const enCopia = OPERACIONES[op]!.siempreCopia || texto(cuerpo.destino) === 'copia';
    const destino = enCopia
      ? await destinoLibre(client, path, op, cuerpo.sufijo, convertido)
      : path;
    const resource = await subir(client, destino, datos, convertido);
    return json({ resource, path: destino, copia: enCopia, ...avisos }, enCopia ? 201 : 200);
  } catch (e) {
    if (e instanceof Rechazo) return json(e.cuerpo, e.estado);
    throw e;
  }
};

/** Todas las operaciones de `pasos`, una detrás de otra, y el resultado en una copia. */
async function seguidos(
  cuerpo: Cuerpo,
  pasos: Paso[],
  original: Blob,
  path: string,
  client: DriveClient,
  token: string,
): Promise<Response> {
  let r;
  try {
    r = await encadenar({
      datos: original,
      ruta: path,
      pasos,
      clave: texto(cuerpo.clave),
      numeros: (cuerpo.numeros ?? {}) as Numeros,
      firmados: cuerpo.firmados === true,
      aplicar: (datos, paso, clave) =>
        operar({ ...paso, clave }, paso.op, datos, path, client, token),
      sinTexto: (datos, clave) => sinTexto(datos, clave, token),
    });
  } catch (e) {
    if (!(e instanceof ErrorPDF)) throw e;
    const { codigo: code, message, detalles: details } = e;
    return json({ error: 'pdf_failed', code, message, details }, e.estado);
  }
  const { numeros, avisos, convertido } = r;
  if (r.hechos === 0) return json({ path, copia: false, numeros, ...avisos });
  const destino = await destinoLibre(client, path, 'copia', cuerpo.sufijo, convertido);
  await subir(client, destino, r.datos, convertido);
  return json({ path: destino, copia: true, numeros, ...avisos }, 201);
}

async function subir(
  client: DriveClient,
  destino: string,
  datos: Blob,
  convertido?: Convertido,
): Promise<unknown> {
  try {
    return await client.upload(destino, datos, convertido?.tipo ?? 'application/pdf');
  } catch {
    throw new Rechazo({ error: 'upload_failed' }, 502);
  }
}

/** Una operación del motor sobre `original`: lo que sale y lo que cuenta de ello. */
async function operar(
  cuerpo: Cuerpo,
  op: string,
  original: Blob,
  path: string,
  client: DriveClient,
  token: string,
): Promise<Hecho<Blob>> {
  const conf = OPERACIONES[op]!;
  const form = new FormData();
  form.append('file', original, nombreDe(path));
  // Lo que llevamos en memoria. Va sumando porque el tope del motor es del CUERPO
  // ENTERO, no de cada fichero: ver el bucle de la combinación.
  let total = original.size;

  // LOS DEMÁS PDF DE UNA COMBINACIÓN, en el mismo campo `file` y en orden: el
  // motor los une tal como llegan, así que el orden que el usuario ve en la
  // lista es el que manda. El actual va primero por eso mismo.
  //
  // Se descargan aquí y no en el navegador porque el token de Drive no sale al
  // cliente —igual que el original—, y se acota el número: cada uno es una
  // descarga entera en memoria, y sin tope una petición podría pedir el Drive
  // completo.
  //
  // EL TAMAÑO SE MIRA SOBRE LA MARCHA, como en `pdf-escanear.ts`. Comprobarlo
  // solo fichero a fichero dejaba pasar veinte de 100 MiB —dos gigas en la
  // memoria del frontal— para que el motor los rechazara después por pasarse del
  // cuerpo: quien tenga sesión puede tirar el proceso pidiendo una combinación
  // que nunca iba a caber.
  const demas = losDemas(cuerpo, path);
  if (demas.length > MAX_COMBINAR) throw new Rechazo({ error: 'too_many_files' }, 400);
  for (const { de: extra } of demas) {
    if (typeof extra !== 'string') {
      // Lo que se ha pegado: ya es un PDF, y viene en el propio cuerpo.
      const pegado = enBytes(extra.pdf);
      total += pegado.size;
      if (total > MAX_BYTES) throw new Rechazo({ error: 'too_large' }, 413);
      form.append('file', pegado, 'portapapeles.pdf');
      continue;
    }
    let doc: Blob;
    try {
      doc = await client.download(extra);
    } catch {
      // Se nombra CUÁL falló: con cinco ficheros, «download_failed» a secas
      // obliga a probarlos de uno en uno para saber a cuál se le ha perdido
      // el permiso o lo han movido.
      throw new Rechazo({ error: 'download_failed', path: extra }, 404);
    }
    total += doc.size;
    if (total > MAX_BYTES) throw new Rechazo({ error: 'too_large', path: extra }, 413);

    // UNA IMAGEN TAMBIÉN VALE, y es la mitad del caso real: añadir la foto de
    // un recibo al final del informe. El motor ya sabe hacerlo
    // (`op=imagenes-a-pdf`, una página por imagen) pero es otro endpoint, así
    // que se convierte aquí y lo que se combina es el PDF resultante.
    //
    // Una llamada POR IMAGEN, no una con todas: el orden que escribe el
    // usuario mezcla PDF e imágenes, y agruparlas las sacaría de su sitio.
    // Son como mucho `MAX_COMBINAR` y el motor ya las procesa de una en una.
    if (op !== 'cartera' && IMAGENES.test(extra)) {
      const conv = new FormData();
      conv.append('file', doc, nombreDe(extra));
      conv.append('op', 'imagenes-a-pdf');
      let hecho: Response;
      try {
        hecho = await fetch(`${docsBaseUrl()}/api/v1/pdf/tools`, {
          method: 'POST',
          headers: { authorization: `Bearer ${token}` },
          body: conv,
        });
      } catch {
        throw new Rechazo({ error: 'docs_unreachable' }, 502);
      }
      if (!hecho.ok) throw new Rechazo({ error: 'image_failed', path: extra }, 400);
      form.append('file', await hecho.blob(), `${nombreDe(extra)}.pdf`);
      continue;
    }

    form.append('file', doc, nombreDe(extra));
  }

  if (conf.motor) form.append('op', conf.motor);
  if (op === 'cartera') {
    form.append('carpetas', JSON.stringify(['', ...demas.map((d) => d.carpeta)]));
  }
  const { marcadores } = marcadoresParaElMotor(cuerpo, demas);
  if (marcadores) form.append('marcadores', marcadores);
  if (texto(cuerpo.clave) !== '') form.append('clave', texto(cuerpo.clave));

  // `datos` es el JSON de la operación (anotaciones, valores, áreas, firma). El
  // nombre del campo lo fija el motor, así que se deduce de la operación en vez
  // de dejar que el cliente elija: un nombre libre desde el navegador sería un
  // parámetro más que validar.
  const campoDatos = CAMPO_DATOS[op];
  if (campoDatos && cuerpo.datos !== undefined) {
    form.append(campoDatos, JSON.stringify(cuerpo.datos));
  }
  if (cuerpo.campos && typeof cuerpo.campos === 'object') {
    for (const [k, v] of Object.entries(cuerpo.campos as Record<string, unknown>)) {
      if (typeof v === 'string' || typeof v === 'number') form.append(k, String(v));
    }
  }
  // La imagen viaja como dataURL dentro del JSON —el resto del cuerpo también es
  // JSON— y se convierte aquí en el fichero que espera el motor.
  if (
    ['editar-imagen', 'poner-imagen', 'cambiar-multimedia'].includes(op) &&
    typeof cuerpo.imagen === 'string' &&
    cuerpo.imagen !== ''
  ) {
    const coma = cuerpo.imagen.indexOf(',');
    const cabecera = coma > 0 ? cuerpo.imagen.slice(0, coma) : '';
    if (!cabecera.startsWith('data:image/') || !cabecera.includes(';base64')) {
      throw new Rechazo({ error: 'bad_image' }, 400);
    }
    let binario: Uint8Array;
    try {
      binario = Uint8Array.from(atob(cuerpo.imagen.slice(coma + 1)), (c) => c.charCodeAt(0));
    } catch {
      throw new Rechazo({ error: 'bad_image' }, 400);
    }
    const tipo = cabecera.slice('data:'.length, cabecera.indexOf(';'));
    form.append('imagen', new Blob([binario.buffer as ArrayBuffer], { type: tipo }), 'imagen');
  }
  // El fichero que se adjunta, o con el que se hace una marca de agua, llega en base64
  // dentro del JSON, como el `.p12`, y cuenta para el tope del cuerpo entero.
  const adjunta = op === 'adjuntar' || op === 'poner-multimedia';
  const parte = adjunta ? 'adjunto' : 'fichero';
  const suelto = adjunta || op === 'paginas' ? texto(cuerpo[parte]) : '';
  if (adjunta && suelto === '') throw new Rechazo({ error: 'missing_data' }, 400);
  if (suelto !== '') {
    const adjunto = enBytes(suelto);
    total += adjunto.size;
    if (total > MAX_BYTES) throw new Rechazo({ error: 'too_large' }, 413);
    form.append(parte, adjunto, parte);
  }
  // Los datos de formulario llegan como texto XFDF y se mandan como fichero: es
  // lo que espera el motor, y así el BFF sigue hablando JSON con la app.
  if (op === 'reemplazar-texto') {
    form.append('aplicar', '1');
    form.append('busqueda', JSON.stringify(cuerpo.busqueda ?? {}));
    if (Array.isArray(cuerpo.elegidas)) {
      form.append('elegidas', JSON.stringify(cuerpo.elegidas));
    }
  }
  if (op === 'importar-datos' || op === 'importar-comentarios') {
    // Un FDF es binario y este cuerpo es JSON: llega en base64. El motor
    // distingue los dos formatos por su cabecera.
    const fdf = texto(cuerpo.fdf);
    const xfdf = texto(cuerpo.xfdf);
    if (fdf !== '') form.append('datos', new Blob([base64ABytes(fdf)]), 'datos.fdf');
    else if (xfdf !== '') form.append('datos', new Blob([xfdf]), 'datos.xfdf');
    else throw new Rechazo({ error: 'missing_data' }, 400);
  }
  if (op === 'firmar-certificado') {
    // Un `.p12`/`.pfx` trae certificado y clave dentro y es como lo entregan la
    // FNMT y las autoridades de certificación, así que va primero: quien tiene
    // uno no debería tener que partirlo en dos PEM para poder firmar.
    const p12 = texto(cuerpo.pkcs12);
    if (p12) {
      form.append('pkcs12', new Blob([base64ABytes(p12)]), 'certificado.p12');
      form.append('clave_p12', texto(cuerpo.clavePkcs12));
    } else {
      const cert = texto(cuerpo.certificado);
      const clave = texto(cuerpo.clavePrivada);
      if (!cert || !clave) throw new Rechazo({ error: 'missing_certificate' }, 400);
      form.append('certificado', new Blob([cert]), 'certificado.pem');
      form.append('clave_priv', new Blob([clave]), 'clave.pem');
    }
  }
  if (op === 'firmar') {
    // La rúbrica escaneada. Viaja en base64 porque este cuerpo es JSON; el
    // servicio la recibe ya como fichero del formulario.
    const imagen = texto(cuerpo.imagen);
    if (imagen) form.append('imagen', new Blob([base64ABytes(imagen)]), 'firma.png');
  }

  const res = await alMotor(conf.ruta, form, token);
  const siguiente = res.headers.get('x-sytue-siguiente') ?? undefined;
  const tipo = res.headers.get('content-type') ?? '';
  return { datos: await res.blob(), siguiente, tipo, avisos: avisosDe(res) };
}

/** Un fichero que llega en base64 dentro del JSON. */
function enBytes(b64: string): Blob {
  try {
    return new Blob([base64ABytes(b64)]);
  } catch {
    throw new Rechazo({ error: 'bad_attachment' }, 400);
  }
}

/** Las páginas de `original` sin texto, por su número. */
async function sinTexto(original: Blob, clave: string, token: string): Promise<number[]> {
  const form = new FormData();
  form.append('file', original, 'documento.pdf');
  form.append('op', 'estado');
  if (clave !== '') form.append('clave', clave);
  const estado = (await (await alMotor('/pdf/ocr', form, token)).json()) as {
    paginas_sin_texto?: number[] | null;
  };
  return (estado.paginas_sin_texto ?? []).map((n) => n + 1);
}

async function alMotor(ruta: string, form: FormData, token: string): Promise<Response> {
  let res: Response;
  try {
    res = await fetch(`${docsBaseUrl()}/api/v1${ruta}`, {
      method: 'POST',
      headers: { authorization: `Bearer ${token}` },
      body: form,
    });
  } catch {
    throw new Rechazo({ error: 'docs_unreachable' }, 502);
  }
  if (!res.ok) {
    const detalle = cuerpoDeError(await res.text().catch(() => ''));
    // Los params de texto (el campo que el formulario no admite) pasan como
    // `details`: es lo que la pantalla lee para señalar ese campo.
    const details = Object.fromEntries(
      Object.entries(detalle.params ?? {}).filter(([, v]) => typeof v === 'string'),
    );
    throw new Rechazo(
      {
        error: 'pdf_failed',
        code: detalle.code,
        message: detalle.message,
        ...(Object.keys(details).length ? { details } : {}),
      },
      res.status >= 500 ? 502 : res.status,
    );
  }
  return res;
}

/** Lo que el motor cuenta en las cabeceras de lo que ha hecho. */
function avisosDe(res: Response) {
  // Comprimir devuelve su resumen en cabeceras: sin él la interfaz no puede
  // decir cuánto se ahorró, que es lo único que el usuario quería saber.
  const ahorro = res.headers.get('x-sytue-ahorro');
  const bytesDespues = res.headers.get('x-sytue-bytes-despues');

  // Reconocer devuelve el suyo por la misma vía: cuántas páginas se leyeron y
  // cuántas se saltaron por no tener imagen que reconocer. Sin esto, un
  // expediente de veinte páginas del que solo se reconocen doce se anuncia igual
  // que uno completo, y nadie revisa las ocho que faltan.
  const ocrPaginas = res.headers.get('x-sytue-ocr-paginas');
  const ocrSinImagen = res.headers.get('x-sytue-ocr-sin-imagen');
  // Cuántos campos entraron al importar: sin esto, un fichero de OTRO impreso
  // —que no casa con ningún campo— se anuncia igual que uno que sí encajó.
  const camposImportados = res.headers.get('x-sytue-campos-importados');
  const comentarios = comentariosTraidos(res.headers.get('x-sytue-comentarios'));
  // El documento guarda sus propiedades también en un XMP que no se entiende, y ese se
  // queda como estaba: otro lector puede seguir enseñando las de antes.
  const metadatosXmp = res.headers.get('x-sytue-metadatos-xmp');
  const reemplazos = res.headers.get('x-sytue-reemplazos');
  // Editar con letras que la fuente no tenía, y censurar quitando imágenes enteras:
  // las dos cosas cambian el documento más de lo pedido, y la pantalla lo dice.
  const letrasSustituidas = res.headers.get('x-sytue-letras-sustituidas');
  // Las que no se han podido convertir en trazados.
  const letrasComoTexto = res.headers.get('x-sytue-letras-como-texto');
  const imagenesQuitadas = res.headers.get('x-sytue-imagenes-quitadas');
  // Las páginas donde quedó algo en color al pasar a grises.
  const conColor = res.headers.get('x-sytue-con-color');
  // Las que se han enderezado y limpiado al mejorar escaneos.
  const enderezadas = res.headers.get('x-sytue-enderezadas');
  // Qué pasó con la marca PDF/A: «perdido» si el cambio no cumplía la norma de
  // archivo y se quitó, «rebajado» si bajó de nivel «a» a «b» al censurar.
  const pdfa = res.headers.get('x-sytue-pdfa');
  // Validación a largo plazo: cuántas firmas quedaron con su /VRI, cuánto se
  // preguntó en línea y cuántos certificados siguen sin revocación. Sin esto,
  // un documento al que no se le pudo reunir nada se anuncia como listo.
  const ltvFirmas = res.headers.get('x-sytue-ltv-firmas');

  return {
    ...(ahorro !== null ? { ahorro: Number(ahorro), bytes: Number(bytesDespues) } : {}),
    ...(camposImportados !== null ? { camposImportados: Number(camposImportados) } : {}),
    ...(comentarios ? { comentarios } : {}),
    ...(metadatosXmp !== null ? { metadatosXmp: true } : {}),
    ...(reemplazos !== null ? { reemplazos: Number(reemplazos) } : {}),
    ...(letrasSustituidas !== null ? { letrasSustituidas: Number(letrasSustituidas) } : {}),
    ...(letrasComoTexto !== null ? { letrasComoTexto: Number(letrasComoTexto) } : {}),
    ...(imagenesQuitadas !== null ? { imagenesQuitadas: Number(imagenesQuitadas) } : {}),
    ...(conColor !== null ? { conColor } : {}),
    ...(enderezadas !== null
      ? { escaneos: { enderezadas, limpias: res.headers.get('x-sytue-limpias') ?? '' } }
      : {}),
    ...(pdfa === 'perdido' || pdfa === 'rebajado' ? { pdfa } : {}),
    ...(ltvFirmas !== null
      ? {
          ltv: {
            firmas: Number(ltvFirmas),
            preguntados: Number(res.headers.get('x-sytue-ltv-preguntados') ?? 0),
            sinRevocacion: Number(res.headers.get('x-sytue-ltv-sin-revocacion') ?? 0),
            sellado: res.headers.get('x-sytue-ltv-sellado') === 'true',
            enLinea: res.headers.get('x-sytue-ltv-en-linea') === 'true',
          },
        }
      : {}),
    ...(ocrPaginas !== null
      ? { ocrPaginas: Number(ocrPaginas), ocrSinImagen: Number(ocrSinImagen ?? 0) }
      : {}),
  };
}

/** Nombre del campo multipart que lleva el JSON de cada operación. */
const CAMPO_DATOS: Record<string, string> = {
  anotar: 'anotaciones',
  enlaces: 'anotaciones',
  'cambiar-comentario': 'anotaciones',
  'borrar-trazos': 'anotaciones',
  'guardar-censura': 'anotaciones',
  'crear-campos': 'campos',
  'cambiar-campos': 'campos',
  'ordenar-campos': 'campos',
  'duplicar-campos': 'campos',
  metadatos: 'metadatos',
  comprimir: 'cambio',
  rellenar: 'valores',
  redactar: 'areas',
  firmar: 'firma',
  'firmar-certificado': 'firma',
  'editar-texto': 'cambios',
  'editar-imagen': 'cambio',
  'poner-imagen': 'rect',
  'poner-multimedia': 'rect',
  'cambiar-multimedia': 'rect',
  'editar-bloque': 'cambio',
  'poner-texto': 'cambio',
  'capa-de-texto': 'textos',
  'corregir-texto': 'cambios',
  indice: 'marcadores',
  rotulos: 'tramos',
  apertura: 'apertura',
  'cambiar-articulo': 'cambio',
  'cambiar-destino': 'cambio',
  'quitar-acciones': 'cambio',
  transiciones: 'transicion',
  etiquetas: 'cambios',
  exportar: 'exportar',
  'escala-pagina': 'escala',
};

/**
 * Ruta del resultado: junto al original, con una palabra que dice qué se hizo y
 * —si ya existe— un número, como cualquier gestor de archivos.
 *
 * Solo un 404 confirma que un nombre está libre. Cualquier otro fallo —red,
 * permiso— NO lo confirma, y darlo por libre sobreescribiría un fichero ajeno,
 * así que ahí se cae al sello de tiempo, que no choca con nada.
 */
async function destinoLibre(
  client: DriveClient,
  path: string,
  op: string,
  sufijo: unknown,
  { extension = 'pdf' }: Partial<Convertido> = {},
): Promise<string> {
  const partes = path.split('/').filter(Boolean);
  const nombre = partes.pop() ?? 'documento.pdf';
  const base = nombre.replace(/\.pdf$/i, '');
  const etiqueta = limpiarSufijo(sufijo) || op;
  const ruta = (cola: string): string =>
    '/' + [...partes, `${base} (${etiqueta}${cola}).${extension}`].join('/');

  for (let n = 1; n <= 10; n++) {
    const candidato = ruta(n === 1 ? '' : ` ${n}`);
    try {
      await client.stat(candidato);
    } catch (e) {
      if (e instanceof HttpError && e.status === 404) return candidato;
      break;
    }
  }
  const sello = new Date().toISOString().slice(0, 19).replace(/[:T]/g, '-');
  return ruta(` ${sello}`);
}

/**
 * La palabra del nombre la escribe el CLIENTE (va traducida a su idioma), así
 * que se acota a letras, números, espacios y guiones: ni «/», ni «..», ni saltos
 * de línea pueden llegar a formar parte de una ruta.
 */
function limpiarSufijo(v: unknown): string {
  if (typeof v !== 'string') return '';
  return v
    .normalize('NFC')
    .replace(/[^\p{L}\p{N} -]/gu, '')
    .replace(/\s+/g, ' ')
    .trim()
    .slice(0, 24)
    .trim();
}

function texto(v: unknown): string {
  return typeof v === 'string' ? v.trim() : '';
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
