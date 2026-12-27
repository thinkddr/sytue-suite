/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * GUARDAR EN LA BÓVEDA LO EDITADO EN EL DISPOSITIVO (ADR 0086, tercera entrega).
 *
 * Lo que el estudio de la bóveda anota, rellena u organiza con el motor local
 * (`motorPdf.ts`) vuelve CIFRADO al Drive de la bóveda por el mismo repositorio que el
 * firmado (`firmarEnBoveda.ts`), y de una de dos formas, nunca pisando un nombre:
 *
 * - como VERSIÓN NUEVA del mismo fichero: mismo nombre y misma carpeta, y el
 *   repositorio la sube como versión (la anterior queda en su historial), como hace el
 *   estudio del servidor al aplicar un cambio;
 * - como fichero NUEVO a su lado, «nombre (sufijo).pdf» con un nombre libre
 *   (`freePrivateDriveName`): combinar, o cuando la persona prefiere no tocar el
 *   original.
 */
import {
  freePrivateDriveName,
  privateDriveFolderEntries,
  privateDriveRootFolder,
  type PrivateDriveFolders,
} from '@sytue/offline/vault/drive';
import type { PrivateDriveRepository } from '@sytue/offline/matrix';
import type { Convertido } from '../encadenar';
import { camposDePlantilla, type OpcionesPlantillaPdf } from '../crear';
import { nadaCopiado, type Copiado } from '../portapapeles';
import { ErrorPdf } from './pdfObjetos';
import { bajarPdf, MAX_PDF_LOCAL, nombreFirmado, type RepositorioFirma } from './firmarEnBoveda';
import type { MotorPdf } from './motorPdf';

export interface GuardadoEnBoveda {
  nombre: string;
  id: string;
  /** ¿Fichero nuevo (y no una versión nueva del mismo)? */
  nuevo: boolean;
}

const CARPETA_PDF = 'PDF';

const texto = (fila: Record<string, unknown>, clave: string): string => {
  const v = fila[clave];
  return typeof v === 'string' ? v : '';
};

/**
 * Sube `datos` cifrado a la bóveda: versión nueva del fichero `id` o, con `sufijo`,
 * fichero nuevo en su carpeta. Los bytes son de quien llama: no se borran aquí.
 */
export async function guardarPdfEnBoveda(options: {
  repositorio: RepositorioFirma;
  id: string;
  datos: Uint8Array<ArrayBuffer>;
  /** Con él, un fichero nuevo «nombre (sufijo).pdf»; sin él, una versión nueva. */
  sufijo?: string | undefined;
  /** El de uno del equipo, que se deja en la carpeta de `id`. */
  nombre?: string | undefined;
  /** Con él, lo que se guarda ya no es un PDF; siempre es un fichero nuevo. */
  convertido?: Convertido | undefined;
  signal?: AbortSignal | undefined;
}): Promise<GuardadoEnBoveda> {
  const { repositorio, id, signal } = options;
  const fila = await repositorio.file(id, signal);
  const carpeta = texto(fila, 'folder_id');
  const nombreActual = options.nombre ?? texto(fila, 'name');
  if (!carpeta || !nombreActual) throw new ErrorPdf('ilegible', 'sin carpeta');
  const { extension = 'pdf', tipo = 'application/pdf' } = options.convertido ?? {};
  let nombre = nombreActual;
  if (options.sufijo) {
    const { folders, files } = await privateDriveFolderEntries(repositorio, carpeta, signal);
    nombre = freePrivateDriveName(
      nombreFirmado(nombreActual, options.sufijo, extension),
      new Set([...folders, ...files].map((f) => texto(f, 'name'))),
    );
  }
  signal?.throwIfAborted();
  const nueva = await repositorio.upload(
    carpeta,
    nombre,
    tipo,
    new Blob([options.datos], { type: tipo }),
    signal,
  );
  return {
    nombre: texto(nueva, 'name') || nombre,
    id: texto(nueva, 'id') || id,
    nuevo: Boolean(options.sufijo),
  };
}

/** Baja y descifra en memoria el PDF `id` de la bóveda (para combinarlo con otro). */
export async function descifrarPdfDeBoveda(
  repositorio: Pick<RepositorioFirma, 'file' | 'download'>,
  id: string,
  signal?: AbortSignal,
): Promise<Uint8Array<ArrayBuffer>> {
  return bajarPdf(repositorio, await repositorio.file(id, signal), signal);
}

/** Comprueba los primeros cinco bytes de un PDF (`%PDF-`). */
export const tieneCabeceraPdf = (datos: Uint8Array): boolean =>
  datos.byteLength >= 5 &&
  datos[0] === 0x25 &&
  datos[1] === 0x50 &&
  datos[2] === 0x44 &&
  datos[3] === 0x46 &&
  datos[4] === 0x2d;

/** Nombre utilizable en `/PDF`, igual que `pdf-abrir.ts`. */
function nombrePdfSeguro(crudo: string): string {
  let n = crudo.trim();
  const corte = Math.max(n.lastIndexOf('/'), n.lastIndexOf('\\'));
  if (corte >= 0) n = n.slice(corte + 1);
  // eslint-disable-next-line no-control-regex
  n = n.replace(/[\x00-\x1f\x7f"*:<>?|]/g, '_').trim();
  if (!/\.pdf$/i.test(n)) n += '.pdf';
  if (n.length > 120) n = n.slice(-120);
  return n === '.pdf' ? 'documento.pdf' : n;
}

/**
 * Sube un PDF nuevo a la carpeta `/PDF` de la bóveda (creándola si falta), evitando pisar
 * nombres existentes, y devuelve su ruta (`/PDF/…`). Nada pasa en claro por el servidor.
 */
export async function subirPdfABoveda(options: {
  repositorio: PrivateDriveFolders & Pick<PrivateDriveRepository, 'upload'>;
  nombre: string;
  datos: Uint8Array<ArrayBuffer>;
  signal?: AbortSignal | undefined;
  comprobarCabecera?: boolean | undefined;
}): Promise<string> {
  const { repositorio, datos, signal } = options;
  if (datos.byteLength === 0) throw new Error('empty');
  if (datos.byteLength > MAX_PDF_LOCAL) throw new Error('too_large');
  if (options.comprobarCabecera !== false && !tieneCabeceraPdf(datos)) {
    throw new Error('not_a_pdf');
  }
  const carpeta = await privateDriveRootFolder(repositorio, CARPETA_PDF, true, signal);
  if (!carpeta) throw new Error('upload_failed');
  const { folders, files } = await privateDriveFolderEntries(repositorio, carpeta, signal);
  const libre = freePrivateDriveName(
    nombrePdfSeguro(options.nombre),
    new Set([...folders, ...files].map((f) => texto(f, 'name'))),
  );
  signal?.throwIfAborted();
  const nueva = await repositorio.upload(
    carpeta,
    libre,
    'application/pdf',
    new Blob([datos], { type: 'application/pdf' }),
    signal,
  );
  return `/${CARPETA_PDF}/${texto(nueva, 'name') || libre}`;
}

/**
 * Convierte unas imágenes (escanear) o un texto/imágenes copiados en PDF con el motor local y lo
 * guarda cifrado en `/PDF` de la bóveda. Borra todos los buffers en claro al terminar.
 */
export async function guardarCopiadoEnBoveda(options: {
  repositorio: PrivateDriveFolders & Pick<PrivateDriveRepository, 'upload'>;
  motor: MotorPdf;
  copiado: Copiado;
  nombre: string;
  signal?: AbortSignal | undefined;
}): Promise<{ path: string; incompleto: boolean }> {
  const { repositorio, motor, copiado, nombre, signal } = options;
  if (copiado.pdf) {
    const datos = new Uint8Array(await copiado.pdf.arrayBuffer());
    try {
      const path = await subirPdfABoveda({
        repositorio,
        nombre: copiado.pdf.name || nombre,
        datos,
        signal,
      });
      return { path, incompleto: false };
    } finally {
      datos.fill(0);
    }
  }
  const { texto: txt, imagenes = [] } = copiado;
  if (!txt && imagenes.length === 0) throw nadaCopiado();
  const entradas: Uint8Array<ArrayBuffer>[] = txt
    ? [new TextEncoder().encode(txt)]
    : await Promise.all(imagenes.map(async (f) => new Uint8Array(await f.arrayBuffer())));
  let hecho: Awaited<ReturnType<MotorPdf['crear']>> | undefined;
  try {
    hecho = await motor.crear(txt ? 'texto-a-pdf' : 'imagenes-a-pdf', entradas);
    const path = await subirPdfABoveda({
      repositorio,
      nombre,
      datos: hecho.datos,
      signal,
      comprobarCabecera: false,
    });
    return { path, incompleto: hecho.letrasPerdidas === true };
  } finally {
    for (const e of entradas) e.fill(0);
    hecho?.datos.fill(0);
  }
}

/**
 * Crea un PDF nuevo desde una plantilla con el motor local (`op="plantilla"`) y lo guarda
 * cifrado en `/PDF` de la bóveda. Borra los bytes en claro al terminar.
 */
export async function guardarPlantillaEnBoveda(options: {
  repositorio: PrivateDriveFolders & Pick<PrivateDriveRepository, 'upload'>;
  motor: MotorPdf;
  opciones: OpcionesPlantillaPdf;
  nombre: string;
  signal?: AbortSignal | undefined;
}): Promise<string> {
  const { repositorio, motor, opciones, nombre, signal } = options;
  let hecho: Awaited<ReturnType<MotorPdf['crear']>> | undefined;
  try {
    hecho = await motor.crear('plantilla', [], camposDePlantilla(opciones));
    return await subirPdfABoveda({
      repositorio,
      nombre,
      datos: hecho.datos,
      signal,
      comprobarCabecera: false,
    });
  } finally {
    hecho?.datos.fill(0);
  }
}
