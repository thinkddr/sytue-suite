/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «FIRMAR EN EL DISPOSITIVO» con el Drive en la bóveda (ADR 0086).
 *
 * Con el Drive de la persona en la bóveda post-cuántica, el servidor ya no puede leer
 * sus PDF: CertiPDF no puede abrirlos por ruta ni firmarlos en el motor. Su PROPIA
 * firma se hace aquí: el PDF se baja cifrado y se descifra en memoria con la misma
 * puerta que Docs y Photos (`@sytue/offline/vault/drive`: la bóveda solo si existe,
 * el repositorio solo con su recibo, `importar: false`), se firma con el `.p12` de la
 * persona (`pades.ts`) y el firmado vuelve CIFRADO a la bóveda, junto al original:
 * un fichero NUEVO «nombre (firmado).pdf» sin pisar ninguno —firmar ata el fichero a
 * un momento y en el servidor también deja copia (`siempreCopia`)—. A ningún servidor
 * le llega en claro ni el PDF ni el certificado ni su contraseña.
 *
 * Pedir firma a otras personas u organizaciones NO va por aquí: el servicio tiene que
 * leer el PDF para mandarlo, y comprobar lo que vuelve contra él. Eso sigue
 * necesitando el Drive del servidor (`pdf.device.requests`).
 */
import type { PrivateDriveRepository } from '@sytue/offline/matrix';
import {
  collectPrivateDriveFile,
  consumerPrivateDriveFailure,
  freePrivateDriveName,
  privateDriveFolderEntries,
} from '@sytue/offline/vault/drive';
import { ErrorPkcs12, type Identidad } from './pkcs12';
import { DocumentoPdf, ErrorPdf, type MotivoPdf, type PaginaPdf } from './pdfObjetos';
import { firmarPdfConDetalle, type FirmaVisible, type OpcionesFirmaLocal } from './pades';
import {
  ALTO_LIENZO,
  ANCHO_LIENZO,
  rectFirma,
  trazosAPagina,
  type PosicionFirma,
} from '../firmaPosicion';
import { paginasPedidas } from '../visor';
import { ErrorSello } from './sello';

/** El tope de un PDF que se firma en memoria: el mismo del motor (`domain.MaxPDFBytes`). */
export const MAX_PDF_LOCAL = 100 * 1024 * 1024;
/** Cuántos PDF se enseñan, como la portada del servidor (`pdf-recientes.ts`). */
const MAXIMO = 48;
/** Cuántas páginas de recientes se recorren buscándolos. */
const PAGINAS = 10;

/** Lo que el firmado usa del repositorio de Drive de la bóveda. */
export type RepositorioFirma = Pick<
  PrivateDriveRepository,
  'recent' | 'file' | 'download' | 'children' | 'upload'
>;

/** Un PDF del Drive de la bóveda, tal y como se enseña. */
export interface PdfDeBoveda {
  id: string;
  nombre: string;
  /** La ruta dentro del Drive («/Contratos/acta.pdf»), para reconocerlo. */
  ruta: string;
  modificado: string | null;
}

const texto = (fila: Record<string, unknown>, clave: string): string => {
  const v = fila[clave];
  return typeof v === 'string' ? v : '';
};

const esPdf = (fila: Record<string, unknown>) =>
  /\.pdf$/i.test(texto(fila, 'name')) || texto(fila, 'content_type') === 'application/pdf';

/** Los PDF de la bóveda, del más reciente al más antiguo (el orden del repositorio). */
export async function pdfsDeBoveda(
  repositorio: Pick<RepositorioFirma, 'recent'>,
  signal?: AbortSignal,
): Promise<PdfDeBoveda[]> {
  const out: PdfDeBoveda[] = [];
  let cursor = '';
  for (let i = 0; i < PAGINAS && out.length < MAXIMO; i++) {
    const pagina = await repositorio.recent(cursor, signal);
    for (const { row, path } of pagina.items) {
      if (!esPdf(row) || out.length >= MAXIMO) continue;
      out.push({
        id: texto(row, 'id'),
        nombre: texto(row, 'name'),
        ruta: path,
        modificado: texto(row, 'updated_at') || null,
      });
    }
    cursor = pagina.next_cursor;
    if (!cursor) break;
  }
  return out;
}

/** «acta.pdf» → «acta (firmado).pdf». La palabra viene traducida. */
export function nombreFirmado(nombre: string, sufijo: string, extension = 'pdf'): string {
  const base = nombre.replace(/\.pdf$/i, '');
  return `${base} (${sufijo}).${extension}`;
}

/**
 * La firma VISIBLE tal y como se elige en el diálogo: la página (desde 1), una de las
 * cuatro posiciones del estudio y, si se dibujó, la rúbrica en coordenadas del lienzo.
 */
export interface EleccionVisible {
  pagina: number;
  /** En varias («1-3,7», «:pares»; vacío, todas): firma en la primera y repite el dibujo. */
  paginas?: string | undefined;
  posicion: PosicionFirma;
  trazos?: [number, number][][] | undefined;
}

/**
 * Pasa la elección a coordenadas del PDF con el tamaño REAL de la página (el mismo
 * cálculo que el estudio, `rectFirma` y `trazosAPagina`), en el orden del documento.
 * `ErrorPdf('pagina')` si alguna página no existe, y `ErrorPdf('ninguna')` si ninguna es así.
 */
export async function colocarFirma(pdf: Uint8Array, e: EleccionVisible): Promise<FirmaVisible[]> {
  const paginas = await (await DocumentoPdf.abrir(pdf)).paginas();
  const pedidas =
    e.paginas === undefined
      ? [e.pagina]
      : paginasPedidas(e.paginas, paginas.length, paginas.map(comoSeVe));
  if (!pedidas) throw new ErrorPdf('pagina', `páginas ${e.paginas}`);
  if (pedidas.length === 0) throw new ErrorPdf('ninguna', `páginas ${e.paginas}`);
  const trazos = (e.trazos ?? []).filter((t) => t.length > 1);
  return [...new Set(pedidas)]
    .sort((a, b) => a - b)
    .map((pagina) => {
      const p = paginas[pagina - 1];
      if (!p) throw new ErrorPdf('pagina', `página ${pagina}`);
      const rect = rectFirma(e.posicion, p.caja, p.rotacion);
      return {
        pagina,
        rect,
        trazos: trazos.length ? trazosAPagina(trazos, ANCHO_LIENZO, ALTO_LIENZO, rect) : undefined,
      };
    });
}

/** El ancho y el alto de una página como se ve, que es por lo que está apaisada o no. */
function comoSeVe({ caja: [x0, y0, x1, y1], rotacion }: PaginaPdf): {
  ancho: number;
  alto: number;
} {
  const [ancho, alto] = [x1 - x0, y1 - y0];
  return rotacion % 180 === 0 ? { ancho, alto } : { ancho: alto, alto: ancho };
}

export interface FirmadoEnBoveda {
  /** El nombre con el que quedó el PDF firmado. */
  nombre: string;
  id: string;
  /** La hora del sello de tiempo (B-T), o `null` si va sin él (B-B). */
  sello: Date | null;
  /** Se pidió sello y la autoridad no lo dio. */
  selloFallido: boolean;
}

/**
 * Firma en el dispositivo el PDF `id` de la bóveda y deja el firmado, cifrado, en su
 * misma carpeta con un nombre libre. Si algo falla antes de subir, no se escribe nada.
 */
export async function firmarEnBoveda(options: {
  repositorio: RepositorioFirma;
  id: string;
  identidad: Identidad;
  opciones?: OpcionesFirmaLocal;
  /** La firma visible elegida; sin ella, invisible. */
  visible?: EleccionVisible | undefined;
  /** La palabra del nombre del firmado, en el idioma de quien firma. */
  sufijo: string;
  /**
   * Los bytes que se firman, si no son los del fichero tal cual (el estudio da los de
   * un PDF protegido ya reescrito sin su contraseña). Se borran al terminar.
   */
  original?: Uint8Array<ArrayBuffer> | undefined;
  signal?: AbortSignal | undefined;
}): Promise<FirmadoEnBoveda> {
  const { repositorio, id, signal } = options;
  const fila = await repositorio.file(id, signal);
  const carpeta = texto(fila, 'folder_id');
  if (!carpeta) {
    options.original?.fill(0);
    throw new ErrorPdf('ilegible', 'sin carpeta');
  }
  const original = options.original ?? (await bajarPdf(repositorio, fila, signal));
  let firmado: Uint8Array<ArrayBuffer>;
  let sello: Date | null;
  let selloFallido: boolean;
  try {
    const [visible, ...copias] = options.visible
      ? await colocarFirma(original, options.visible)
      : [];
    ({
      datos: firmado,
      sello,
      selloFallido,
    } = await firmarPdfConDetalle(original, options.identidad, {
      ...options.opciones,
      visible,
      copias,
      signal,
    }));
  } finally {
    original.fill(0);
  }
  try {
    signal?.throwIfAborted();
    const { folders, files } = await privateDriveFolderEntries(repositorio, carpeta, signal);
    const nombre = freePrivateDriveName(
      nombreFirmado(texto(fila, 'name') || 'documento.pdf', options.sufijo),
      new Set([...folders, ...files].map((f) => texto(f, 'name'))),
    );
    const nueva = await repositorio.upload(
      carpeta,
      nombre,
      'application/pdf',
      new Blob([firmado], { type: 'application/pdf' }),
      signal,
    );
    return { nombre: texto(nueva, 'name') || nombre, id: texto(nueva, 'id'), sello, selloFallido };
  } finally {
    firmado.fill(0);
  }
}

/**
 * Por qué no se pudo firmar, para decirlo con su frase: el certificado (`contrasena`,
 * `certificado`), el PDF (`cifrado`, `bloqueado`, `ilegible`), la bóveda (`entrar`,
 * `pendiente`) o cualquier otra cosa (`fallo`).
 */
const IMAGENES_BOVEDA = /\.(jpe?g|png|gif|webp|bmp|tiff?)$/i;

/** Si una fila de la bóveda es una imagen que el motor sabe convertir a PDF. */
export const esImagenDeBoveda = (fila: Record<string, unknown>): boolean => {
  const tipo = texto(fila, 'content_type').toLowerCase();
  return tipo.startsWith('image/') || IMAGENES_BOVEDA.test(texto(fila, 'name'));
};

/** Baja y descifra en memoria el fichero de la fila `fila` (con el tope de siempre). */
export async function bajarFichero(
  repositorio: Pick<RepositorioFirma, 'download'>,
  fila: Record<string, unknown>,
  tipo: string,
  signal?: AbortSignal,
): Promise<Uint8Array<ArrayBuffer>> {
  const blob = await collectPrivateDriveFile({
    size: fila.size_bytes,
    maximum: MAX_PDF_LOCAL,
    type: tipo,
    run: (sink) => repositorio.download(texto(fila, 'id'), sink, signal),
  });
  return new Uint8Array(await blob.arrayBuffer());
}

/** Baja y descifra en memoria el PDF de la fila `fila` (con el tope de siempre). */
export async function bajarPdf(
  repositorio: Pick<RepositorioFirma, 'download'>,
  fila: Record<string, unknown>,
  signal?: AbortSignal,
): Promise<Uint8Array<ArrayBuffer>> {
  return bajarFichero(repositorio, fila, 'application/pdf', signal);
}

/** Un PDF de la bóveda abierto en memoria para el estudio: solo verlo y firmarlo. */
export interface PdfAbierto extends PdfDeBoveda {
  /** Los bytes en claro: NO salen del navegador; quien los usa los borra al terminar. */
  datos: Uint8Array<ArrayBuffer>;
}

/** Un PDF o una imagen de la bóveda abiertos en memoria (p. ej. para combinar). */
export interface FicheroAbierto extends PdfAbierto {
  tipo: 'pdf' | 'imagen';
}

/** «/Contratos/acta.pdf» → ['Contratos', 'acta.pdf'], sin vacíos ni «.»/«..». */
export function trozosDeRuta(ruta: string): string[] | null {
  const trozos = ruta.split('/').filter((t) => t !== '');
  if (trozos.length === 0 || trozos.some((t) => t === '.' || t === '..')) return null;
  return trozos;
}

/** El identificador de una carpeta de la bóveda, bajando desde la raíz; `null` si no está. */
async function carpetaDeBoveda(
  repositorio: Pick<PrivateDriveRepository, 'children' | 'root'>,
  trozos: readonly string[],
  signal?: AbortSignal,
): Promise<string | null> {
  let carpeta = texto(await repositorio.root(signal), 'id');
  for (const nombre of trozos) {
    const { folders } = await privateDriveFolderEntries(repositorio, carpeta, signal);
    const siguiente = folders.find((f) => texto(f, 'name') === nombre);
    if (!siguiente) return null;
    carpeta = texto(siguiente, 'id');
  }
  return carpeta;
}

/** Los PDF de una carpeta de la bóveda, sin bajarlos; `null` si no está. */
export async function pdfsDeCarpeta(
  repositorio: Pick<PrivateDriveRepository, 'children' | 'root'>,
  ruta: string,
  signal?: AbortSignal,
): Promise<Record<string, unknown>[] | null> {
  const trozos = ruta === '/' ? [] : trozosDeRuta(ruta);
  const carpeta = trozos && (await carpetaDeBoveda(repositorio, trozos, signal));
  if (carpeta === null) return null;
  return (await privateDriveFolderEntries(repositorio, carpeta, signal)).files.filter(esPdf);
}

/**
 * Busca por su RUTA un PDF o una imagen del Drive de la bóveda, bajando carpeta a carpeta desde
 * la raíz, y lo descifra en memoria. `null` si no está o no es ni PDF ni imagen admitida.
 */
export async function abrirFicheroDeBoveda(
  repositorio: Pick<RepositorioFirma, 'download' | 'children'> &
    Pick<PrivateDriveRepository, 'root'>,
  ruta: string,
  signal?: AbortSignal,
): Promise<FicheroAbierto | null> {
  const trozos = trozosDeRuta(ruta);
  if (!trozos) return null;
  const carpeta = await carpetaDeBoveda(repositorio, trozos.slice(0, -1), signal);
  if (carpeta === null) return null;
  const { files } = await privateDriveFolderEntries(repositorio, carpeta, signal);
  const fila = files.find((f) => texto(f, 'name') === trozos[trozos.length - 1]);
  if (!fila) return null;
  const tipo: 'pdf' | 'imagen' | null = esPdf(fila)
    ? 'pdf'
    : esImagenDeBoveda(fila)
      ? 'imagen'
      : null;
  if (!tipo) return null;
  const mime =
    tipo === 'pdf' ? 'application/pdf' : texto(fila, 'content_type') || 'application/octet-stream';
  const datos = await bajarFichero(repositorio, fila, mime, signal);
  return {
    id: texto(fila, 'id'),
    nombre: texto(fila, 'name'),
    ruta: `/${trozos.join('/')}`,
    modificado: texto(fila, 'updated_at') || null,
    tipo,
    datos,
  };
}

/**
 * Busca por su RUTA (la de `/pdf?path=`) un PDF del Drive de la bóveda, bajando
 * carpeta a carpeta desde la raíz, y lo descifra en memoria. `null` si no está (o no
 * es un PDF). Nada de esto toca el servidor en claro: se leen registros cifrados.
 */
export async function abrirPdfDeBoveda(
  repositorio: Pick<RepositorioFirma, 'download' | 'children'> &
    Pick<PrivateDriveRepository, 'root'>,
  ruta: string,
  signal?: AbortSignal,
): Promise<PdfAbierto | null> {
  const encontrado = await abrirFicheroDeBoveda(repositorio, ruta, signal);
  if (!encontrado) return null;
  if (encontrado.tipo !== 'pdf') {
    encontrado.datos.fill(0);
    return null;
  }
  const { tipo: _, ...pdf } = encontrado;
  return pdf;
}

export type MotivoFirmaLocal =
  'contrasena' | 'certificado' | MotivoPdf | 'entrar' | 'pendiente' | 'fusion' | 'fallo';

export function motivoFirmaLocal(error: unknown): MotivoFirmaLocal {
  if (error instanceof ErrorSello) return 'fallo';
  if (error instanceof ErrorPkcs12)
    return error.motivo === 'contrasena' ? 'contrasena' : 'certificado';
  if (error instanceof ErrorPdf) return error.motivo;
  const boveda = consumerPrivateDriveFailure(error);
  // `fusion`: la organización se está fusionando y la bóveda no deja escribir la
  // copia firmada hasta que acabe. No es un fallo de la firma.
  return boveda === 'signin'
    ? 'entrar'
    : boveda === 'pending'
      ? 'pendiente'
      : boveda === 'merging'
        ? 'fusion'
        : 'fallo';
}
