/* SPDX-License-Identifier: Apache-2.0 */
/**
 * EL DRIVE DE LA BÓVEDA DESDE MAIL (ADR 0086): «Guardar en Drive» y «Adjuntar de
 * Drive» con el correo en la bóveda.
 *
 * Con el correo en la bóveda, el adjunto solo existe en claro en este navegador: el
 * servidor no lo tiene, así que no puede pasarlo a Drive como hacía
 * `/api/attachment-to-drive`. Aquí se hace lo que hacen Photos y la ofimática con el
 * Drive de la bóveda (`@sytue/offline/vault/drive`): el adjunto descifrado de la
 * bóveda del correo se CIFRA aquí para la bóveda de Drive y se sube; y para adjuntar,
 * el fichero se baja cifrado de la bóveda de Drive, se descifra aquí y entra en el
 * correo como un adjunto más (no como enlace: un enlace al Drive del servidor no
 * apunta a nada con el Drive en la bóveda). A ningún servidor le llega nada en claro.
 *
 * Va aparte de `driveDeLaBoveda.ts` porque trae el motor de Drive entero: Mail lo baja
 * con `import()` solo cuando abre el Drive de la bóveda.
 */
import { DriveClient } from '@sytue/api-clients';
import type { PrivateDriveRepository } from '@sytue/offline/matrix';
import {
  collectPrivateDriveFile,
  consumerPrivateDriveFailure,
  freePrivateDriveName,
  openConsumerPrivateDrive,
  privateDriveFolderEntries,
  privateDriveRootFolder,
  type PrivateDriveSource,
} from '@sytue/offline/vault/drive';
import type { PqVault, PqVaultOpenOptions } from '@sytue/offline/vault';
import type { PickerItem, PaginaDeFicheros } from '@sytue/shell';
import { baseDelBffDrive, type DriveAbierto, type MotivoDrive } from './driveDeLaBoveda.js';

/**
 * La carpeta de los adjuntos guardados: la misma que con el Drive del servidor
 * (`pages/api/attachment-to-drive.ts`), fija y sin traducir, para que la misma
 * persona no acabe con una carpeta por idioma.
 */
export const CARPETA_ADJUNTOS = 'Attachments';

/** Lo que Mail usa del repositorio de Drive de la bóveda. */
export type RepositorioMail = Pick<
  PrivateDriveRepository,
  'root' | 'children' | 'createFolder' | 'upload' | 'file' | 'download'
>;

const texto = (fila: Record<string, unknown>, clave: string): string => {
  const valor = fila[clave];
  return typeof valor === 'string' ? valor : '';
};

export function motivoDrive(error: unknown): MotivoDrive {
  const motivo = consumerPrivateDriveFailure(error);
  return motivo === 'signin' ? 'entrar' : motivo === 'pending' ? 'pendiente' : 'fallo';
}

/** El cliente de Drive del navegador sobre las rutas de la bóveda de Drive de Mail. */
function fuenteDelNavegador(): PrivateDriveSource {
  return new DriveClient({ baseUrl: window.location.origin + baseDelBffDrive() });
}

/**
 * Abre el Drive de la bóveda: solo si ya existe y tiene el recibo de la migración
 * (nunca lo crea ni lo migra: eso es de Drive). Lanza lo que haya que contar
 * (`motivoDrive`).
 */
export async function abrirDriveCifrado(options: {
  actor: string;
  tenant?: string | undefined;
  /** Sustituibles en pruebas. */
  abrir?: (options: PqVaultOpenOptions) => Promise<PqVault>;
  fuente?: () => PrivateDriveSource;
}): Promise<DriveAbierto<RepositorioMail>> {
  const drive = await openConsumerPrivateDrive({
    actor: options.actor,
    tenant: options.tenant,
    basePath: baseDelBffDrive(),
    source: options.fuente ?? fuenteDelNavegador,
    open: options.abrir,
  });
  return { repositorio: drive.repository, signal: drive.signal, cerrar: drive.close };
}

/**
 * Guarda un adjunto en «Attachments» del Drive de la bóveda (creándola si falta), sin
 * pisar nada: con el mismo nombre que otro, «factura (2).pdf». Devuelve el nombre con
 * que quedó, que hay que decir: es el que la persona va a buscar.
 */
export async function guardarAdjuntoEnDrive(
  drive: Pick<DriveAbierto<RepositorioMail>, 'repositorio' | 'signal'>,
  datos: Blob,
  nombre: string,
  tipo: string,
): Promise<string> {
  const { repositorio, signal } = drive;
  const carpeta = await privateDriveRootFolder(repositorio, CARPETA_ADJUNTOS, true, signal);
  if (!carpeta) throw new Error('attachments_folder');
  const { folders, files } = await privateDriveFolderEntries(repositorio, carpeta, signal);
  const libre = freePrivateDriveName(
    nombre.trim() || 'adjunto',
    new Set([...folders, ...files].map((f) => texto(f, 'name'))),
  );
  const fila = await repositorio.upload(
    carpeta,
    libre,
    tipo || datos.type || 'application/octet-stream',
    datos,
    signal,
  );
  return texto(fila, 'name') || libre;
}

/**
 * Lo que el selector de ficheros necesita del Drive de la bóveda, por RUTAS como el
 * del servidor («/Contratos/2026»): las carpetas se recuerdan por su ruta al
 * listarlas, y una ruta que no se ha visto se busca bajando desde la raíz.
 */
export function listadoDeDrive(
  drive: Pick<DriveAbierto<RepositorioMail>, 'repositorio' | 'signal'>,
) {
  const { repositorio, signal } = drive;
  const carpetas = new Map<string, string>();
  const unir = (ruta: string, nombre: string): string =>
    `${ruta === '/' ? '' : ruta}/${encodeURIComponent(nombre)}`;

  const idDe = async (ruta: string): Promise<string> => {
    const visto = carpetas.get(ruta);
    if (visto) return visto;
    let id = texto(await repositorio.root(signal), 'id');
    let actual = '/';
    carpetas.set(actual, id);
    for (const trozo of ruta.split('/').filter(Boolean)) {
      const nombre = decodeURIComponent(trozo);
      const { folders } = await privateDriveFolderEntries(repositorio, id, signal);
      const hija = folders.find((f) => texto(f, 'name') === nombre);
      if (!hija) throw new Error('not_found');
      id = texto(hija, 'id');
      actual = unir(actual, nombre);
      carpetas.set(actual, id);
    }
    return id;
  };

  return async (ruta: string, cursor?: string): Promise<PaginaDeFicheros> => {
    const id = await idDe(ruta);
    const pagina = await repositorio.children(id, cursor ?? '', signal);
    const items: PickerItem[] = [];
    // Las carpetas vienen en cada página: solo en la primera, para no repetirlas.
    if (!cursor)
      for (const f of pagina.folders) {
        const camino = unir(ruta, texto(f, 'name'));
        carpetas.set(camino, texto(f, 'id'));
        items.push({ id: texto(f, 'id'), name: texto(f, 'name'), isDirectory: true, path: camino });
      }
    for (const f of pagina.files) {
      const tamano = f.size_bytes;
      items.push({
        id: texto(f, 'id'),
        name: texto(f, 'name'),
        isDirectory: false,
        path: unir(ruta, texto(f, 'name')),
        ...(typeof tamano === 'number' ? { size: tamano } : {}),
        contentType: texto(f, 'content_type') || 'application/octet-stream',
      });
    }
    return pagina.next_cursor ? { items, nextCursor: pagina.next_cursor } : { items };
  };
}

/**
 * Baja y descifra en memoria el fichero `id` del Drive de la bóveda como un `File`
 * para adjuntarlo. `maximo` es el tope de un adjunto: lo que pase no se baja.
 */
export async function bajarDeDrive(
  drive: Pick<DriveAbierto<RepositorioMail>, 'repositorio' | 'signal'>,
  id: string,
  maximo: number,
): Promise<File> {
  const { repositorio, signal } = drive;
  const fila = await repositorio.file(id, signal);
  const tipo = texto(fila, 'content_type') || 'application/octet-stream';
  const datos = await collectPrivateDriveFile({
    size: fila.size_bytes,
    maximum: maximo,
    type: tipo,
    run: (sink) => repositorio.download(id, sink, signal),
  });
  return new File([datos], texto(fila, 'name') || 'adjunto', { type: tipo });
}
