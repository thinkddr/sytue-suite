/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «GUARDAR EN DRIVE» CON EL DRIVE EN LA BÓVEDA (ADR 0086).
 *
 * Con el Drive de la persona en la bóveda post-cuántica, el Drive del servidor está
 * congelado: ni el servicio de Docs ni el BFF pueden dejar ahí el fichero de un
 * documento (Drive contesta 409 y el BFF lo traduce a `drive_private_vault`). Solo
 * el navegador puede: exporta el documento (el contenido ya está en Docs, que no es
 * de extremo a extremo), lo CIFRA aquí y lo sube al Drive de la bóveda con el mismo
 * repositorio y la misma puerta que Drive web y Photos (`@sytue/offline/vault/drive`).
 * A ningún servidor le llega el fichero en claro; al de Docs, solo el ancla.
 *
 * Dónde va:
 *
 * - Si el documento ya está anclado («drive:<id>» de antes de pasar a la bóveda, que
 *   conserva su id, o «vault:<id>») y ese fichero sigue vivo en la bóveda, a ESE
 *   fichero, con su nombre y en su carpeta: una versión nueva, como hace el BFF con
 *   el Drive del servidor. El formato es el de su extensión; si no tiene ida y
 *   vuelta (.pdf, .txt), no se guarda (`formato`), igual que en el servidor.
 * - Si no (sin ancla, o su fichero ya no está), a un fichero NUEVO en «Sytue Docs»
 *   de la raíz —la carpeta del servidor (`drive.CarpetaDocumentos`)—, en ODF —el
 *   formato con que el servidor crea el hogar—, sin pisar ningún nombre. El dueño
 *   ancla entonces el documento a él («vault:<id>») si podía (`sePuedeAnclarEnBoveda`).
 *
 * Lo que NO se hace, y por qué: escribir el fichero «hogar» al crear el documento.
 * Exigiría abrir la bóveda (y quizá pedir volver a entrar) en cada creación, desde
 * todas las que hay (portada, plantillas, copias, Drive), y aun así el fichero no
 * seguiría al documento: tampoco lo hace el del servidor, que solo se reescribe al
 * guardar. El ancla se crea en el primer «Guardar en Drive», que es explícito.
 */
import type { DocKind } from '@sytue/api-clients';
import { registerLogoutCleanup, rutaDeLogin } from '@sytue/auth/client';
import { PrivateDriveError, type PrivateDriveRepository } from '@sytue/offline/matrix';
import { bridgeHandoffKey, type PqVault, type PqVaultOpenOptions } from '@sytue/offline/vault';
import {
  closeSharedConsumerPrivateDrives,
  consumerPrivateDriveFailure,
  freePrivateDriveName,
  openConsumerPrivateDrive,
  openSharedConsumerPrivateDrive,
  privateDriveFolderEntries,
  privateDriveRootFolder,
  type ConsumerPrivateDrive,
  type DiarioDeDrive,
  type PrivateDriveSource,
} from '@sytue/offline/vault/drive';
import { withBase } from '@sytue/ui';
import type { ExportFormat } from '../types';
import { exportFilename } from '../exportName';
import { anclaDeBoveda, leerAncla, sePuedeAnclarEnBoveda } from './anclaDrive';
import { baseDelBff, fuenteDelNavegador } from './driveEnBoveda';

// La pregunta de si el Drive está en la bóveda va aparte, sin el Drive de la bóveda: el
// editor la hace al abrir y este módulo lo baja solo al guardar (`useDocument`).
export { driveEnBoveda, RUTA_DRIVE_CIFRADO } from './driveEnBoveda';
/** La carpeta de los documentos: la misma que en el Drive del servidor. */
export const CARPETA_DOCUMENTOS = 'Sytue Docs';

/**
 * Extensión del fichero → familia de exportación de Docs (la misma tabla que
 * `pages/api/save-to-drive.ts`). Solo los formatos con ida y vuelta.
 */
export const FORMATO_POR_EXTENSION: Readonly<Record<string, ExportFormat>> = {
  docx: 'ooxml',
  xlsx: 'ooxml',
  pptx: 'ooxml',
  odt: 'odf',
  ods: 'odf',
  odp: 'odf',
  md: 'markdown',
  markdown: 'markdown',
  html: 'html',
  htm: 'html',
};

/**
 * Por qué no se pudo guardar en el Drive de la bóveda: `entrar`, volver a entrar
 * para desbloquearlo; `pendiente`, Drive aún no ha terminado de pasar a la bóveda;
 * `formato`, el fichero anclado no tiene ida y vuelta; `fusion`, la organización se
 * está fusionando y la bóveda no admite escrituras hasta que acabe (no es un fallo);
 * `diario`, lo mismo, pero el documento ya quedó cifrado en el diario de Drive del
 * dispositivo y se subirá sin volver a guardar (`GuardadoEnElDiario`); `fallo`,
 * cualquier otra cosa.
 */
export type MotivoDriveCifrado = 'entrar' | 'pendiente' | 'formato' | 'fusion' | 'diario' | 'fallo';

/** El fichero anclado no se puede reescribir con su formato. */
export class FormatoSinVuelta extends Error {
  constructor() {
    super('unsupported_format');
    this.name = 'FormatoSinVuelta';
  }
}

/** Dónde iba un guardado que se quedó en el diario: su carpeta y su nombre. */
export interface DestinoEnElDiario {
  readonly carpeta: string;
  readonly nombre: string;
}

/**
 * El guardado chocó con una fusión de la organización, pero su intención y el documento
 * ya cifrado quedaron en el diario de Drive del dispositivo (lo normal: se guardan antes
 * de publicar). Lo publica la próxima reanudación: la de Drive, Photos o CertiPDF al
 * abrirse, o la de abrir para el siguiente «Guardar en Drive».
 *
 * Antes se pedía «Inténtalo cuando termine», y volver a guardar tras esa reanudación
 * sacaba otra versión del mismo documento o, sin ancla, un «Acta (2).odt» al que se
 * anclaba el documento. Ahora se dice que se subirá sin volver a guardar, y el editor
 * pasa `destino` al siguiente guardado (`pendiente`) para que vaya a ESE fichero. Una
 * subida, en un solo sitio, como en Drive y en Photos (`FotoEnElDiario`).
 */
export class GuardadoEnElDiario extends Error {
  readonly destino: DestinoEnElDiario;
  /** Si iba a un fichero nuevo (sin ancla): solo entonces sirve como `pendiente`. */
  readonly nuevo: boolean;
  constructor(destino: DestinoEnElDiario, nuevo: boolean, options?: { cause?: unknown }) {
    super('office: el guardado quedó en el diario de Drive', options);
    this.name = 'GuardadoEnElDiario';
    this.destino = destino;
    this.nuevo = nuevo;
  }
}

export function motivoDriveCifrado(error: unknown): MotivoDriveCifrado {
  if (error instanceof FormatoSinVuelta) return 'formato';
  if (error instanceof GuardadoEnElDiario) return 'diario';
  const motivo = consumerPrivateDriveFailure(error);
  return motivo === 'signin'
    ? 'entrar'
    : motivo === 'pending'
      ? 'pendiente'
      : motivo === 'merging'
        ? 'fusion'
        : 'fallo';
}

/** Lo que guardar usa del repositorio de Drive de la bóveda. */
export type RepositorioDocs = Pick<
  PrivateDriveRepository,
  'root' | 'children' | 'createFolder' | 'upload' | 'uploadRetained' | 'file'
>;

/**
 * Sube al repositorio y, si choca con una fusión, mira si la subida quedó en el diario:
 * entonces es `GuardadoEnElDiario`. Ante la duda (no se pudo mirar), sigue siendo la
 * fusión, que pide volver a guardar: una versión de más antes que un guardado perdido.
 */
async function subir(
  repositorio: RepositorioDocs,
  destino: DestinoEnElDiario,
  nuevo: boolean,
  tipo: string,
  datos: Blob,
  signal: AbortSignal | undefined,
): Promise<Record<string, unknown>> {
  try {
    return await repositorio.upload(destino.carpeta, destino.nombre, tipo, datos, signal);
  } catch (error) {
    if (
      motivoDriveCifrado(error) === 'fusion' &&
      (await repositorio
        .uploadRetained(destino.carpeta, destino.nombre, tipo, datos.size)
        .catch(() => false))
    )
      throw new GuardadoEnElDiario(destino, nuevo, { cause: error });
    throw error;
  }
}

const texto = (fila: Record<string, unknown>, clave: string): string => {
  const valor = fila[clave];
  return typeof valor === 'string' ? valor : '';
};

/** El fichero anclado, vivo en la bóveda, o `null` si no está (o está en la papelera). */
async function ficheroAnclado(
  repositorio: RepositorioDocs,
  ancla: string,
  signal?: AbortSignal,
): Promise<Record<string, unknown> | null> {
  const a = leerAncla(ancla);
  if (!a) return null;
  try {
    return await repositorio.file(a.id, signal);
  } catch (error) {
    if (error instanceof PrivateDriveError && error.reason === 'not_found') return null;
    throw error;
  }
}

export interface GuardadoCifrado {
  /** El nombre con el que quedó el fichero. */
  nombre: string;
  /** El ancla del fichero escrito («drive:» o «vault:» si era el anclado). */
  ancla: string;
  /** ¿Es un fichero nuevo (y no una versión nueva del anclado)? */
  nuevo: boolean;
}

/**
 * Escribe el documento en el Drive de la bóveda (ver arriba dónde). `exportar`
 * devuelve sus bytes en el formato pedido; se llama una sola vez. `pendiente` es el
 * destino de un guardado anterior que quedó en el diario (`GuardadoEnElDiario`): sin
 * ancla, el documento va ahí y no a un nombre libre nuevo.
 */
export async function guardarEnDriveCifrado(options: {
  repositorio: RepositorioDocs;
  ancla: string;
  titulo: string;
  kind: DocKind;
  exportar: (formato: ExportFormat) => Promise<Blob>;
  signal?: AbortSignal | undefined;
  pendiente?: DestinoEnElDiario | undefined;
}): Promise<GuardadoCifrado> {
  const { repositorio, signal } = options;
  const anclado = await ficheroAnclado(repositorio, options.ancla, signal);
  if (anclado) {
    const nombre = texto(anclado, 'name');
    const carpeta = texto(anclado, 'folder_id');
    const formato = FORMATO_POR_EXTENSION[nombre.slice(nombre.lastIndexOf('.') + 1).toLowerCase()];
    if (!formato || !carpeta) throw new FormatoSinVuelta();
    const datos = await options.exportar(formato);
    // Mismo nombre en la misma carpeta: el repositorio lo sube como versión nueva
    // de ese fichero (la anterior queda en su historial), no como otro fichero.
    const fila = await subir(
      repositorio,
      { carpeta, nombre },
      false,
      datos.type || texto(anclado, 'content_type') || 'application/octet-stream',
      datos,
      signal,
    );
    return { nombre: texto(fila, 'name') || nombre, ancla: options.ancla, nuevo: false };
  }
  // Un guardado anterior quedó en el diario: la reanudación (la de abrir, que va delante
  // en la cola de escrituras) ya lo habrá publicado con ese nombre, así que este va al
  // mismo fichero como versión nueva; si aún no está, lo crea ahí. Con un nombre libre
  // nuevo salía «Acta (2).odt» y el documento se anclaba a esa copia.
  const destino = options.pendiente ?? (await destinoNuevo(repositorio, options, signal));
  const datos = await options.exportar('odf');
  const fila = await subir(
    repositorio,
    destino,
    true,
    datos.type || 'application/octet-stream',
    datos,
    signal,
  );
  return {
    nombre: texto(fila, 'name') || destino.nombre,
    ancla: anclaDeBoveda(texto(fila, 'id')),
    nuevo: true,
  };
}

/** Un fichero nuevo en «Sytue Docs», en ODF y sin pisar ningún nombre. */
async function destinoNuevo(
  repositorio: RepositorioDocs,
  options: { titulo: string; kind: DocKind },
  signal: AbortSignal | undefined,
): Promise<DestinoEnElDiario> {
  const carpeta = await privateDriveRootFolder(repositorio, CARPETA_DOCUMENTOS, true, signal);
  if (!carpeta) throw new PrivateDriveError('not_found');
  const { folders, files } = await privateDriveFolderEntries(repositorio, carpeta, signal);
  const nombre = freePrivateDriveName(
    exportFilename(options.titulo, options.kind, 'odf'),
    new Set([...folders, ...files].map((f) => texto(f, 'name'))),
  );
  return { carpeta, nombre };
}

/**
 * El Drive de la bóveda abierto para guardar. `cerrar` lo suelta todo. Abrirlo reanuda
 * el diario de Drive del dispositivo (`openConsumerPrivateDrive`): `reanudado` acaba
 * cuando termina esa reanudación y `diario` dice lo que dejó sin subir. Las pruebas
 * que abren un repositorio suelto no los traen.
 */
export interface DriveCifradoAbierto {
  readonly repositorio: RepositorioDocs;
  readonly signal: AbortSignal;
  readonly diario?: DiarioDeDrive;
  readonly reanudado?: Promise<void>;
  cerrar: () => Promise<void>;
}

/** Lo que una reanudación del diario de Drive dejó sin subir, ya leído. */
export type LoQueDejoElDiario = Pick<DiarioDeDrive, 'pendientes' | 'uploadFailed'>;

export interface ResultadoGuardadoCifrado extends GuardadoCifrado {
  /** El ancla que el documento tiene ahora en el servicio (la nueva si se ancló). */
  anclaDelDocumento: string;
}

/**
 * Todo el «Guardar en Drive» cifrado: abre el Drive de la bóveda, escribe y lo
 * suelta; si el fichero es nuevo y quien guarda es el dueño, ancla el documento a
 * él. Que el ancla no se pueda poner (otra pestaña ancló antes, sin red) no deshace
 * lo guardado: el fichero ya está en la bóveda y el siguiente guardado lo intenta.
 */
export async function guardarDocumentoEnBoveda(options: {
  ancla: string;
  esDueno: boolean;
  titulo: string;
  kind: DocKind;
  abrir: () => Promise<DriveCifradoAbierto>;
  exportar: (formato: ExportFormat) => Promise<Blob>;
  /** Cambia el ancla en el servicio si sigue siendo `antes`; `true` si quedó puesta. */
  anclar: (nueva: string, antes: string) => Promise<boolean>;
  /** El destino de un guardado anterior que quedó en el diario (`GuardadoEnElDiario`). */
  pendiente?: DestinoEnElDiario | undefined;
  /**
   * Lo que el diario de Drive sigue sin subir tras la reanudación de abrir, salga como
   * salga el guardado. Antes la ofimática lo reanudaba en silencio y nadie sabía qué
   * seguía sin subir; ahora el editor lo dice (`avisosDelDiario`). Llega cuando acaba esa
   * reanudación, que puede ser después de que el guardado haya dicho su resultado.
   */
  alDiario?: (diario: LoQueDejoElDiario) => void;
}): Promise<ResultadoGuardadoCifrado> {
  const drive = await options.abrir();
  let guardado: GuardadoCifrado;
  try {
    guardado = await guardarEnDriveCifrado({
      repositorio: drive.repositorio,
      ancla: options.ancla,
      titulo: options.titulo,
      kind: options.kind,
      exportar: options.exportar,
      signal: drive.signal,
      pendiente: options.pendiente,
    });
  } finally {
    void soltarTrasLaReanudacion(drive, options.alDiario);
  }
  let anclaDelDocumento = options.ancla;
  if (
    guardado.nuevo &&
    options.esDueno &&
    guardado.ancla !== options.ancla &&
    sePuedeAnclarEnBoveda(options.ancla)
  ) {
    const puesta = await options.anclar(guardado.ancla, options.ancla).catch(() => false);
    if (puesta) anclaDelDocumento = guardado.ancla;
  }
  return { ...guardado, anclaDelDocumento };
}

/**
 * Suelta el Drive cuando acaba la reanudación que lanzó abrirlo, y antes cuenta lo que
 * dejó en el diario (`alDiario`).
 *
 * No se cierra antes porque cerrar la cortaba a medias, y no se hace esperar al resultado
 * del guardado porque la reanudación puede ser larga (una subida grande que Drive dejó en
 * el diario, o esperar a otra pestaña): la escritura del guardado ya va detrás de ella en
 * la cola, pero lo que falla antes de escribir (sin ida y vuelta, la exportación) no, y
 * el editor no decía nada hasta que acababa. Nunca lanza: lo que quede lo dice el diario.
 */
async function soltarTrasLaReanudacion(
  drive: DriveCifradoAbierto,
  alDiario: ((diario: LoQueDejoElDiario) => void) | undefined,
): Promise<void> {
  try {
    if (drive.diario) {
      await drive.reanudado;
      alDiario?.({ pendientes: drive.diario.pendientes, uploadFailed: drive.diario.uploadFailed });
    }
  } catch {
    // `reanudado` no rechaza, y lo que haga quien escucha no es cosa del guardado.
  } finally {
    await drive.cerrar().catch(() => {});
  }
}

/* --- Lo del navegador: el BFF de la ofimática y la apertura de la bóveda --- */

let limpiezaAlSalirRegistrada = false;

function asegurarLimpiezaAlSalir(): void {
  if (limpiezaAlSalirRegistrada) return;
  limpiezaAlSalirRegistrada = true;
  registerLogoutCleanup(() => closeSharedConsumerPrivateDrives());
}

/** Cierra las sesiones compartidas de Drive cifrado abiertas en esta página. */
export const cerrarDriveCifradoCompartido = closeSharedConsumerPrivateDrives;

/**
 * URL de Sytue ID para traer la clave de desbloqueo al puente de esta app, con la
 * clave efímera del puente (`clavePuente: bridgeHandoffKey()`): en Safari permite
 * `entregaSinTeclear` en un solo salto sin volver a teclear la contraseña.
 */
export function urlDeDesbloqueo(): string {
  const returnTo = window.location.pathname + window.location.search;
  return withBase(
    import.meta.env.BASE_URL ?? '/',
    rutaDeLogin(returnTo, {
      desbloquear: true,
      clavePuente: bridgeHandoffKey(),
    }),
  );
}

/**
 * Abre el Drive de la bóveda (solo si existe y tiene el recibo de la migración).
 * En el navegador reutiliza la sesión compartida de la pestaña (ADR 0095) para que
 * pulsar «Guardar en Drive» o trabajar con PDFs cifrados no vuelva a arrancar el
 * worker `pqc-wasm` ni a reabrir el puente en cada acción; con dobles de prueba
 * (`abrir` o `fuente`) abre una instancia aislada.
 */
export async function abrirDriveCifrado(options: {
  actor: string;
  tenant?: string | undefined;
  signal?: AbortSignal | undefined;
  /** Sustituibles en pruebas. */
  abrir?: (options: PqVaultOpenOptions) => Promise<PqVault>;
  fuente?: () => PrivateDriveSource;
  base?: string;
}): Promise<DriveCifradoAbierto> {
  const usarCompartido = options.abrir === undefined && options.fuente === undefined;
  if (usarCompartido) asegurarLimpiezaAlSalir();
  const drive = usarCompartido
    ? await openSharedConsumerPrivateDrive({
        actor: options.actor,
        tenant: options.tenant,
        basePath: options.base ?? baseDelBff(),
        source: fuenteDelNavegador,
        signal: options.signal,
      })
    : await openConsumerPrivateDrive({
        actor: options.actor,
        tenant: options.tenant,
        basePath: options.base ?? baseDelBff(),
        source: options.fuente ?? fuenteDelNavegador,
        signal: options.signal,
        open: options.abrir,
      });
  return {
    repositorio: drive.repository,
    signal: drive.signal,
    diario: drive.diario,
    reanudado: drive.reanudado,
    cerrar: drive.close,
  };
}

/**
 * Lo mismo que `abrirDriveCifrado`, con el repositorio ENTERO: CertiPDF lista los PDF
 * de la bóveda y los baja para firmarlos en el dispositivo (`pdf/dispositivo`).
 */
export function abrirRepositorioCifrado(options: {
  actor: string;
  tenant?: string | undefined;
  signal?: AbortSignal | undefined;
}): Promise<ConsumerPrivateDrive> {
  asegurarLimpiezaAlSalir();
  return openSharedConsumerPrivateDrive({
    actor: options.actor,
    tenant: options.tenant,
    basePath: baseDelBff(),
    source: fuenteDelNavegador,
    signal: options.signal,
  });
}

/** Los bytes del documento en `formato`, por el mismo BFF que la descarga. */
export async function exportarDocumento(id: string, formato: ExportFormat): Promise<Blob> {
  const res = await fetch(`/api/export?id=${encodeURIComponent(id)}`, {
    method: 'POST',
    credentials: 'include',
    headers: { 'content-type': 'application/json' },
    body: JSON.stringify({ format: formato }),
  });
  if (!res.ok) throw new Error(`export ${res.status}`);
  return res.blob();
}

/** Pone el ancla de la bóveda en el servicio si sigue siendo `antes`. */
export async function anclarEnServicio(id: string, nueva: string, antes: string): Promise<boolean> {
  const res = await fetch('/api/vault-anchor', {
    method: 'POST',
    credentials: 'include',
    headers: { 'content-type': 'application/json' },
    body: JSON.stringify({ id, source_ref: nueva, expect: antes }),
  });
  return res.ok;
}
