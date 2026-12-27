/* SPDX-License-Identifier: Apache-2.0 */
import { createContext, type ComponentChildren } from 'preact';
import { useContext, useEffect, useMemo } from 'preact/hooks';
import { HttpClient, nodeResource, type DriveResource, type RawNode } from '@sytue/api-clients';
import { contiene } from '@sytue/i18n';
import { MatrixSecurityError, PrivateDriveError, safeAttachmentType } from '@sytue/offline/matrix';
import { encodeStorageScopeHeader, storageScopeHeader } from '@sytue/config/matrix';
import type { DriveBrowserAPI } from '../components/FileBrowser.js';
import { collectPrivateDriveFile, freePrivateDriveName } from '@sytue/offline/vault/drive';
import type { Detalles } from '../lib/detalles.js';
import type { Ocupante } from '../lib/espacio.js';
import type { MotivoEspera } from '../lib/subida.js';
import type { EntradaCarpeta } from '../lib/subir-carpeta.js';
import { cerrarTexto, leerTexto, type FormaTexto } from '../lib/lectura.js';
import type { PrivateDriveSession } from './private-drive.js';
import { nombreDelZip, RutasZip, zipAlmacenado, type EntradaZip } from '@sytue/ui/browser/zip';

/**
 * Lo que cabe en un ZIP armado en la página. Todo lo descifrado vive en memoria hasta
 * que se entrega, así que el tope es de memoria y no de formato (el ZIP sin ZIP64 llega
 * a 4 GiB): 512 MiB caben en un navegador de escritorio sin que la pestaña se caiga. Lo
 * que pase de ahí se descarga por partes o desde la app de escritorio, que escribe el ZIP
 * en el disco mientras descifra (`apps/nucleo/drive/zip.go`).
 */
export const MAX_ZIP_BOVEDA = 512 * 1024 * 1024;
/**
 * Entradas del ZIP y elementos elegidos: los de la suite para el ZIP de Drive, en el
 * servicio y en el dispositivo (`MaxDriveZipFiles` y `MaxDriveSelectionItems` de
 * `apps/nucleo/storage/drive_zip.go`).
 */
export const MAX_ENTRADAS_ZIP_BOVEDA = 5000;
export const MAX_ELEGIDOS_ZIP_BOVEDA = 1000;

/**
 * Lo que se descarga desde la página: el navegador guarda en el disco los trozos ya
 * descifrados de un `Blob` grande, así que el tope no es el de la memoria. Más, con la app.
 */
export const MAX_DESCARGA_BOVEDA = 4 * 1024 * 1024 * 1024;

/** Lo que se edita como texto: el mismo tope que el visor. */
export const MAX_TEXTO = 1_000_000;

/** El fichero tal y como se abrió: si ya no es ese, no se escribe encima. */
export interface VersionEsperada {
  id: string;
  version: number;
  checksum: string;
}

/** Lo que cambió al mover o renombrar: con qué estaba y con qué quedó, para deshacerlo. */
export interface Cambio {
  id: string;
  kind: 'file' | 'folder';
  nombre?: { antes: string; ahora: string };
  /** Por id: la carpeta puede haber cambiado de nombre entre medias. */
  carpeta?: { antes: string; ahora: string };
}

/** La selección no cabe en un ZIP de la página. Se sabe antes de descifrar nada. */
export class ZipDemasiadoGrande extends Error {
  constructor() {
    super('drive_private_zip_too_large');
    this.name = 'ZipDemasiadoGrande';
  }
}

function unavailable(): never {
  throw new MatrixSecurityError('unsupported');
}
function text(row: Record<string, unknown>, key: string): string {
  const value = row[key];
  if (typeof value !== 'string' || !value) throw new MatrixSecurityError('reference');
  return value;
}
function resource(row: Record<string, unknown>, path: string, directory: boolean): DriveResource {
  const value: RawNode = {
    id: text(row, 'id'),
    name:
      directory && path === '/' && row.is_root === true && row.name === ''
        ? '/'
        : text(row, 'name'),
    path,
    is_directory: directory,
  };
  if (typeof row.size_bytes === 'number') value.size_bytes = row.size_bytes;
  if (typeof row.content_type === 'string') value.content_type = row.content_type;
  if (typeof row.updated_at === 'string') value.updated_at = row.updated_at;
  if (
    row.label &&
    typeof row.label === 'object' &&
    'name' in row.label &&
    typeof row.label.name === 'string'
  )
    value.label = {
      name: row.label.name,
      block_external_share:
        'block_external_share' in row.label && row.label.block_external_share === true,
    };
  return nodeResource(value);
}
const join = (parent: string, name: string) => (parent === '/' ? '/' + name : parent + '/' + name);
const parentPath = (path: string) => path.slice(0, path.lastIndexOf('/')) || '/';
const clase = (item: DriveResource): 'file' | 'folder' => (item.isDirectory ? 'folder' : 'file');
/** La carpeta que contiene una fila: los ficheros y las carpetas la llaman distinto. */
const carpetaDe = (row: Record<string, unknown>, kind: 'file' | 'folder'): string =>
  text(row, kind === 'file' ? 'folder_id' : 'parent_id');
function parts(path: string): string[] {
  if (!path.startsWith('/') || /[\0\r\n\\]/.test(path)) throw new MatrixSecurityError('reference');
  const names = path.split('/').filter(Boolean);
  if (names.some((name) => name === '.' || name === '..'))
    throw new MatrixSecurityError('reference');
  return names;
}

/** Per-presenter data port. Unsupported content operations never reach a BFF. */
/** Un fichero que una fusión dejó sin subir y la carpeta en que se pidió subirlo. */
export type SubidaEnEspera = {
  readonly base: string;
  readonly entry: EntradaCarpeta;
};
export class PrivateDriveBrowser {
  readonly api: DriveBrowserAPI;
  /**
   * Lo que una fusión de la organización dejó sin subir, esperando a que la persona lo
   * reintente cuando acabe (la franja de `PrivateFileBrowser`). Vive aquí, con la
   * bóveda abierta, y no en el explorador: el explorador se vuelve a montar en cada
   * clic del menú (`key` de Shell), y lo que esperaba desaparecía sin decir nada al ir
   * a Recientes y volver. Con la bóveda cerrada se va con ella: los originales siguen
   * en el disco, y el que chocó con la fusión, en el diario de la bóveda.
   */
  get subidasEnEspera(): readonly SubidaEnEspera[] {
    return this.enEspera;
  }
  /** Cambia lo que espera y devuelve cómo queda (para volver a pintar la franja). */
  cambiarSubidasEnEspera(
    cambio: (antes: readonly SubidaEnEspera[]) => readonly SubidaEnEspera[],
    motivo: MotivoEspera | null,
  ): readonly SubidaEnEspera[] {
    this.enEspera = cambio(this.enEspera);
    if (motivo) this.motivo = motivo;
    return this.enEspera;
  }
  /** Por qué espera lo último que se quedó sin subir. */
  get motivoEnEspera(): MotivoEspera {
    return this.motivo;
  }
  /**
   * Los nombres de lo que esta versión no puede enseñar (vacío, el que no se sabe), si hay
   * algo. Se dice una vez, no en cada pantalla.
   */
  async apartado(): Promise<string[]> {
    if (this.apartadoDicho) return [];
    this.apartadoDicho = true;
    return this.session.repository.setAside(this.scope());
  }
  private apartadoDicho = false;
  private motivo: MotivoEspera = 'fallo';
  private enEspera: readonly SubidaEnEspera[] = [];
  private readonly lifetime = new AbortController();
  private readonly urls = new Set<string>();
  private readonly signal: AbortSignal;
  private readonly controls: HttpClient;
  constructor(
    readonly session: PrivateDriveSession,
    baseURL: string,
    fetchImpl?: typeof fetch,
  ) {
    this.signal = AbortSignal.any([session.signal, this.lifetime.signal]);
    this.controls = new HttpClient({
      baseUrl: baseURL + '/api',
      fetchImpl,
      defaultHeaders: { [storageScopeHeader]: encodeStorageScopeHeader(session.storage.scope) },
    });
    this.api = {
      list: (path, cursor) => this.list(path, cursor),
      createFolder: async (path) => {
        const names = parts(path),
          name = names.at(-1);
        if (!name) unavailable();
        const parent = await this.resolve(parentPath(path), undefined, 'folder');
        const row = await session.repository.createFolder(parent.id!, name, this.signal);
        return { resource: resource(row, await this.ruta('folder', row, parent), true) };
      },
      rename: async (path, name) => {
        const item = await this.resolve(path);
        await session.repository.rename(
          item.isDirectory ? 'folder' : 'file',
          item.id!,
          name,
          this.signal,
        );
        return { ok: true };
      },
      move: async (path, target) => {
        const item = await this.resolve(path),
          parent = await this.resolve(parentPath(target));
        if (parts(target).at(-1) !== item.name || !parent.isDirectory) unavailable();
        await session.repository.move(
          item.isDirectory ? 'folder' : 'file',
          item.id!,
          parent.id!,
          this.signal,
        );
        return { ok: true };
      },
      remove: async (path) => {
        const item = await this.resolve(path);
        await session.repository.delete(
          item.isDirectory ? 'folder' : 'file',
          item.id!,
          this.signal,
        );
        return { ok: true };
      },
      restore: async (id, kind) => {
        this.check();
        await session.repository.restore(kind, id, this.signal);
        return { ok: true };
      },
      upload: async (path, file, progress) => {
        progress?.(0);
        const subido = await this.subir(path, file);
        progress?.(1);
        return { resource: subido };
      },
      quota: () => this.controls.json({ path: '/quota', signal: this.signal }),
      myGroups: async () =>
        (await this.controls.json<{ groups: string[] }>({ path: '/groups', signal: this.signal }))
          .groups,
      sensitivityLabels: () => this.controls.json({ path: '/label', signal: this.signal }),
      batch: unavailable,
      newDoc: unavailable,
      importBases: unavailable,
      setLabel: unavailable,
      zipHref: unavailable,
      copy: unavailable,
      createShare: unavailable,
      shareWithPerson: unavailable,
      shareWithGroup: unavailable,
      listShares: unavailable,
      revokeShare: unavailable,
      listTrash: () => this.trash(),
      purge: async (id, kind) => {
        const { sourceRetained } = await this.purge([{ id, kind }]);
        return { ok: true as const, ...(sourceRetained ? { sourceRetained } : {}) };
      },
      recent: (cursor) => this.recent(cursor),
      favorites: () => this.favorites(),
      setFavorite: async (item, on) => {
        if (!item.id) unavailable();
        await session.repository.setFavorite(
          item.isDirectory ? 'folder' : 'file',
          item.id,
          on,
          this.scope(),
        );
        this.check();
        session.events.dispatchEvent(new Event('change'));
        return { ok: true };
      },
      sharedWithMe: unavailable,
      sharedList: unavailable,
      sharedUpload: unavailable,
      // «Lo que sigue en el servidor» es del servidor por definición: se pinta fuera
      // de la bóveda (ContenidoDrive.tsx) y nunca se le pide a ella.
      serverItems: unavailable,
    };
  }
  private check(): void {
    this.signal.throwIfAborted();
    if (this.session.client.isClosed) throw new MatrixSecurityError('device');
  }
  private scope(child?: AbortSignal): AbortSignal {
    this.check();
    const signal = child ? AbortSignal.any([this.signal, child]) : this.signal;
    signal.throwIfAborted();
    return signal;
  }
  close(): void {
    this.lifetime.abort();
    for (const url of this.urls) URL.revokeObjectURL(url);
    this.urls.clear();
  }
  /** La carpeta, el nombre y el tipo con que se sube `file` a `path`: los de su identidad. */
  private async destinoDeSubida(
    path: string,
    file: File,
    child?: AbortSignal,
  ): Promise<{ parent: DriveResource; name: string; type: string }> {
    const name = parts(path).at(-1);
    if (!name) unavailable();
    const parent = await this.resolve(parentPath(path), child, 'folder');
    return { parent, name, type: file.type || 'application/octet-stream' };
  }
  /**
   * Si la subida de `file` a `path` quedó a cargo del diario de la bóveda: la intención,
   * con el fichero ya cifrado, está en el dispositivo y la termina cualquier reanudación
   * (la de esta pestaña, la de otra o la de una app que consume el Drive). Entonces no
   * hay que volver a subirla con el fichero: saldría como una versión de más.
   */
  async subidaEnElDiario(path: string, file: File): Promise<boolean> {
    const { parent, name, type } = await this.destinoDeSubida(path, file);
    this.check();
    return this.session.repository.uploadRetained(parent.id!, name, type, file.size);
  }
  /**
   * Lo que hay en esa ruta. Un fichero y una carpeta pueden llamarse igual: con `kind`, ese;
   * sin él, la carpeta. Un nombre con la tilde en dos piezas (así las da un Mac) vale por el
   * que se ve igual, si no hay otro exacto.
   */
  async resolve(
    path: string,
    child?: AbortSignal,
    kind?: 'file' | 'folder',
  ): Promise<DriveResource> {
    this.check();
    const signal = this.scope(child);
    const names = parts(path),
      root = await this.session.repository.root(signal);
    let current = resource(root, '/', true);
    for (const [i, name] of names.entries()) {
      const wanted = i < names.length - 1 ? 'folder' : kind,
        same: DriveResource[] = [],
        alike: DriveResource[] = [],
        shown = name.normalize('NFC');
      let cursor: string | undefined;
      do {
        const page = await this.listChildren(current, cursor, signal);
        for (const item of page.items) {
          if (wanted && clase(item) !== wanted) continue;
          if (item.name === name) same.push(item);
          else if (item.name.normalize('NFC') === shown) alike.push(item);
        }
        cursor = page.nextCursor;
      } while (cursor);
      const all = same.length > 0 ? same : alike,
        folders = all.filter((item) => item.isDirectory),
        [found, other] = folders.length > 0 ? folders : all;
      if (!found) throw new PrivateDriveError('not_found');
      if (other) throw new MatrixSecurityError('reference');
      current = found;
    }
    this.check();
    signal.throwIfAborted();
    return current;
  }
  async byID(kind: 'file' | 'folder', id: string, child?: AbortSignal): Promise<DriveResource> {
    this.check();
    const signal = this.scope(child);
    const row =
      kind === 'file'
        ? await this.session.repository.file(id, signal)
        : await this.session.repository.folder(id, signal);
    const names: string[] = [],
      seen = new Set<string>();
    let current = row,
      currentKind = kind;
    for (;;) {
      const currentID = text(current, 'id');
      if (seen.has(currentID)) throw new MatrixSecurityError('reference');
      seen.add(currentID);
      if (currentKind === 'folder' && current.is_root === true) break;
      names.unshift(text(current, 'name'));
      current = await this.session.repository.folder(carpetaDe(current, currentKind), signal);
      currentKind = 'folder';
    }
    this.check();
    signal.throwIfAborted();
    return resource(row, '/' + names.join('/'), kind === 'folder');
  }
  private async listChildren(folder: DriveResource, cursor?: string, signal = this.signal) {
    this.check();
    if (!folder.isDirectory || !folder.id) throw new MatrixSecurityError('reference');
    const page = await this.session.repository.children(folder.id, cursor, signal);
    this.check();
    signal.throwIfAborted();
    // Folders accompany every engine page; expose them only on the first UI page.
    const items = [
      ...(cursor
        ? []
        : page.folders.map((row) => resource(row, join(folder.path, text(row, 'name')), true))),
      ...page.files.map((row) => resource(row, join(folder.path, text(row, 'name')), false)),
    ];
    return { items, ...(page.next_cursor ? { nextCursor: page.next_cursor } : {}) };
  }
  async list(path: string, cursor?: string, child?: AbortSignal) {
    const signal = this.scope(child);
    return this.listChildren(await this.resolve(path, signal, 'folder'), cursor, signal);
  }
  isConflict(error: unknown): boolean {
    return error instanceof PrivateDriveError && error.reason === 'conflict';
  }
  async trash(child?: AbortSignal) {
    const signal = this.scope(child),
      entries = await this.session.repository.trash(signal);
    this.check();
    signal.throwIfAborted();
    return entries.map(({ kind, row, path }) => {
      const item = resource(row, path, kind === 'folder');
      return {
        id: text(row, 'id'),
        name: item.name,
        isDirectory: item.isDirectory,
        ...(item.size === undefined ? {} : { size: item.size }),
        deletedAt: text(row, 'deleted_at'),
        path: item.path,
      };
    });
  }
  /**
   * Elimina definitivamente, todo de una vez: cada petición de la bóveda se decide contra
   * el historial entero, y elemento a elemento se pisarían unas a otras. Devuelve cuántos
   * siguen en la papelera y, si el servidor conserva algo de la copia anterior, cuántos
   * elementos retuvo; si no se eliminó ninguno, lanza el motivo.
   */
  async purge(
    items: readonly { id: string; kind: 'file' | 'folder' }[],
  ): Promise<{ failed: number; sourceRetained?: number }> {
    this.check();
    const { failed, sourceRetained } = await this.session.repository.purge(items, this.signal);
    return { failed, ...(sourceRetained ? { sourceRetained } : {}) };
  }
  async recent(cursor?: string, child?: AbortSignal) {
    const signal = this.scope(child),
      page = await this.session.repository.recent(cursor, signal);
    this.check();
    signal.throwIfAborted();
    return {
      items: page.items.map(({ row, path }) => resource(row, path, false)),
      ...(page.next_cursor ? { nextCursor: page.next_cursor } : {}),
    };
  }
  async versions(id: string, cursor?: string, child?: AbortSignal) {
    const signal = this.scope(child),
      page = await this.session.repository.versions(id, cursor, signal);
    this.check();
    signal.throwIfAborted();
    return {
      versions: page.versions,
      ...(page.next_cursor ? { nextCursor: page.next_cursor } : {}),
    };
  }
  async restoreVersion(id: string, version: number, child?: AbortSignal): Promise<void> {
    const signal = this.scope(child);
    await this.session.repository.restoreVersion(id, version, signal);
    this.check();
    signal.throwIfAborted();
    this.session.events.dispatchEvent(new Event('change'));
  }
  async favorites(child?: AbortSignal): Promise<DriveResource[]> {
    const signal = this.scope(child),
      entries = await this.session.repository.favorites(signal);
    this.check();
    signal.throwIfAborted();
    return entries.map(({ kind, row, path }) => resource(row, path, kind === 'folder'));
  }
  async search(query: string, child?: AbortSignal): Promise<DriveResource[]> {
    this.check();
    const signal = this.scope(child);
    if (!query.trim()) return [];
    const result: DriveResource[] = [];
    for await (const item of this.recorrer(await this.resolve('/', signal), signal))
      if (contiene(item.name, query)) result.push(item);
    this.check();
    signal.throwIfAborted();
    return result;
  }
  /** Lo que cuelga de `raiz`, carpetas incluidas, con la huella de cada fichero. Solo filas
   *  del repositorio de aquí: no descifra ni pide un fichero. */
  private async *recorrer(raiz: DriveResource, signal: AbortSignal): AsyncGenerator<Ocupante> {
    const pending = [raiz],
      seen = new Set<string>();
    for (let index = 0; index < pending.length; index++) {
      const folder = pending[index]!;
      if (!folder.id || !folder.isDirectory || seen.has(folder.id))
        throw new MatrixSecurityError('reference');
      seen.add(folder.id);
      let cursor: string | undefined;
      do {
        this.check();
        signal.throwIfAborted();
        const page = await this.session.repository.children(folder.id, cursor, signal);
        const hijo = (row: Record<string, unknown>, directory: boolean) =>
          resource(row, join(folder.path, text(row, 'name')), directory);
        if (!cursor)
          for (const row of page.folders) {
            const item = hijo(row, true);
            pending.push(item);
            yield item;
          }
        for (const row of page.files)
          yield {
            ...hijo(row, false),
            ...(typeof row.checksum === 'string' ? { checksum: row.checksum } : {}),
          };
        cursor = page.next_cursor || undefined;
      } while (cursor);
    }
  }
  /** Todos los ficheros de la bóveda: «Qué ocupa más» y «Duplicados» se calculan con ellos. */
  async ficheros(child?: AbortSignal): Promise<Ocupante[]> {
    const signal = this.scope(child),
      out: Ocupante[] = [];
    for await (const item of this.recorrer(await this.resolve('/', signal), signal))
      if (!item.isDirectory) out.push(item);
    return out;
  }
  /** La carpeta entera, sin páginas. */
  async hijos(carpeta: string | DriveResource, child?: AbortSignal): Promise<DriveResource[]> {
    const signal = this.scope(child),
      folder =
        typeof carpeta === 'string' ? await this.resolve(carpeta, signal, 'folder') : carpeta,
      out: DriveResource[] = [];
    let cursor: string | undefined;
    do {
      const page = await this.listChildren(folder, cursor, signal);
      out.push(...page.items);
      cursor = page.nextCursor;
    } while (cursor);
    return out;
  }
  /** Lo que el panel de detalles enseña de la bóveda: aquí no hay a quién preguntar por el
   *  propietario ni por con quién se comparte. De una carpeta, además, qué hay dentro. */
  async detalles(item: DriveResource, child?: AbortSignal): Promise<Detalles> {
    const signal = this.scope(child),
      kind = clase(item);
    if (!item.id) throw new MatrixSecurityError('reference');
    const actual = await this.byID(kind, item.id, signal),
      row = await (kind === 'file'
        ? this.session.repository.file(item.id, signal)
        : this.session.repository.folder(item.id, signal));
    const cadena = (k: string) => (typeof row[k] === 'string' && row[k] ? row[k] : undefined);
    const createdAt = cadena('created_at'),
      modifiedAt = cadena('updated_at'),
      checksum = kind === 'file' ? cadena('checksum') : undefined;
    const contenido = { files: 0, folders: 0, bytes: 0 };
    if (item.isDirectory)
      for await (const x of this.recorrer(actual, signal)) {
        if (x.isDirectory) contenido.folders++;
        else contenido.files++;
        contenido.bytes += x.size ?? 0;
      }
    return {
      kind,
      name: actual.name,
      path: actual.path,
      ...(actual.contentType ? { contentType: actual.contentType } : {}),
      ...(actual.size === undefined ? {} : { size: actual.size }),
      owner: null,
      modifiedBy: null,
      access: null,
      ...(createdAt ? { createdAt } : {}),
      ...(modifiedAt ? { modifiedAt } : {}),
      ...(checksum ? { checksum } : {}),
      ...(typeof row.version === 'number' && row.version > 0 ? { version: row.version } : {}),
      ...(actual.label
        ? {
            label: {
              name: actual.label.name,
              blockExternalShare: !!actual.label.blocksExternalShare,
            },
          }
        : {}),
      ...(item.isDirectory ? { contenido } : {}),
    };
  }
  /**
   * Sube un fichero que se puede cancelar. Cancelado a medias se olvida del diario de la
   * bóveda (si no, la próxima apertura lo terminaría solo) y no queda nada a la vista; si
   * al cancelar ya estaba publicado, está subido y se dice así.
   *
   * Con `esperada` (guardar un texto) solo escribe encima de esa versión. Si falla también
   * se olvida: el siguiente intento lleva otro contenido, y el diario lo tomaría por el
   * mismo si midiera igual.
   */
  private async subirFila(
    path: string,
    file: File,
    child?: AbortSignal,
    esperada?: VersionEsperada,
  ): Promise<{ row: Record<string, unknown>; path: string }> {
    const { parent, name, type: tipo } = await this.destinoDeSubida(path, file, child),
      repository = this.session.repository;
    let row: Record<string, unknown> | undefined;
    try {
      row = await repository.upload(parent.id!, name, tipo, file, this.scope(child), esperada);
    } catch (error) {
      if (this.signal.aborted || !(child?.aborted || esperada)) throw error;
      try {
        row = await repository.discardUpload(parent.id!, name, tipo, file.size, this.signal);
      } catch {
        // Sin poder mirarlo se queda en el diario, que lo termina o lo dice al reanudar.
      }
      if (!row) throw error;
    }
    this.check();
    return { row, path: await this.ruta('file', row, parent) };
  }
  /** La ruta de lo que se acaba de poner en `parent`, o donde haya quedado (`displaced`). */
  private async ruta(
    kind: 'file' | 'folder',
    row: Record<string, unknown>,
    parent: DriveResource,
  ): Promise<string> {
    return carpetaDe(row, kind) === parent.id
      ? join(parent.path, text(row, 'name'))
      : (await this.byID(kind, text(row, 'id'), this.signal)).path;
  }
  async subir(path: string, file: File, child?: AbortSignal): Promise<DriveResource> {
    const { row, path: ruta } = await this.subirFila(path, file, child);
    return resource(row, ruta, false);
  }
  /** Un texto para editarlo, con la versión que se abrió. */
  async abrirTexto(
    item: DriveResource,
    child?: AbortSignal,
  ): Promise<{ texto: string; forma: FormaTexto; esperada: VersionEsperada }> {
    const signal = this.scope(child);
    if (!item.id || item.isDirectory) unavailable();
    const version = async (): Promise<VersionEsperada> =>
      this.versionDe(await this.session.repository.file(item.id!, signal));
    const esperada = await version(),
      blob = await this.blob(item, MAX_TEXTO, signal),
      despues = await version();
    // Cambió mientras bajaba: no se sabe de qué versión es lo leído.
    if (despues.version !== esperada.version || despues.checksum !== esperada.checksum)
      throw new PrivateDriveError('conflict');
    return { ...leerTexto(await blob.arrayBuffer()), esperada };
  }
  /** Guarda como versión nueva, o `conflict` si el fichero ya no es el que se abrió. */
  async guardarTexto(
    item: DriveResource,
    texto: string,
    forma: FormaTexto,
    esperada: VersionEsperada,
    child?: AbortSignal,
  ): Promise<VersionEsperada> {
    // Donde esté ahora: pudo cambiar de carpeta o de nombre con el editor abierto.
    const actual = await this.byID('file', esperada.id, child);
    const { row } = await this.subirFila(
      actual.path,
      this.ficheroDeTexto(actual.name, actual.contentType ?? item.contentType, texto, forma),
      child,
      esperada,
    );
    return this.versionDe(row);
  }
  /** Un texto nuevo. Quien llama ya ha mirado que el nombre está libre. */
  async crearTexto(
    path: string,
    texto: string,
    forma: FormaTexto,
    child?: AbortSignal,
  ): Promise<{ item: DriveResource; esperada: VersionEsperada }> {
    const nombre = parts(path).at(-1) ?? '',
      tipo = /\.(md|markdown)$/i.test(nombre) ? 'text/markdown' : 'text/plain';
    const { row, path: ruta } = await this.subirFila(
      path,
      this.ficheroDeTexto(nombre, tipo, texto, forma),
      child,
    );
    return { item: resource(row, ruta, false), esperada: this.versionDe(row) };
  }
  private ficheroDeTexto(
    nombre: string,
    tipo: string | undefined,
    texto: string,
    forma: FormaTexto,
  ): File {
    const file = new File([cerrarTexto(texto, forma)], nombre, { type: tipo ?? 'text/plain' });
    // Más grande no se podría volver a abrir para editarlo.
    if (file.size > MAX_TEXTO) unavailable();
    return file;
  }
  private versionDe(row: Record<string, unknown>): VersionEsperada {
    if (typeof row.version !== 'number') throw new MatrixSecurityError('reference');
    return { id: text(row, 'id'), version: row.version, checksum: text(row, 'checksum') };
  }
  /**
   * Copia un fichero o una carpeta entera junto al original, con `nombre` o el primero
   * libre. El servicio no ve la bóveda, así que se descifra aquí y se vuelve a subir. Si se
   * para o falla a medias, lo copiado hasta ahí va a la papelera: media carpeta con nombre
   * de copia entera engaña.
   */
  async copiar(
    item: DriveResource,
    nombre: string,
    child?: AbortSignal,
    progreso?: (hechos: number, total: number, nombre: string) => void,
  ): Promise<DriveResource> {
    const signal = this.scope(child),
      padre = await this.resolve(parentPath(item.path), signal, 'folder'),
      nombres = new Set((await this.hijos(padre, signal)).map((x) => x.name)),
      destino = join(padre.path, freePrivateDriveName(nombre, nombres));
    const dentro: DriveResource[] = [];
    // Antes de crear nada: así la copia no se encuentra a sí misma.
    if (item.isDirectory) for await (const x of this.recorrer(item, signal)) dentro.push(x);
    const lote = item.isDirectory ? dentro.filter((x) => !x.isDirectory) : [item];
    if (lote.some((x) => (x.size ?? 0) > MAX_ZIP_BOVEDA)) throw new ZipDemasiadoGrande();
    let hechos = 0;
    const uno = async (x: DriveResource, ruta: string): Promise<DriveResource> => {
      progreso?.(++hechos, lote.length, x.name);
      const datos = await this.blob(x, MAX_ZIP_BOVEDA, signal);
      return this.subir(
        ruta,
        new File([datos], x.name, { type: x.contentType ?? '' }),
        child ?? this.signal,
      );
    };
    if (!item.isDirectory) return uno(item, destino);
    const { resource: copia } = await this.api.createFolder(destino);
    try {
      for (const x of dentro) {
        signal.throwIfAborted();
        const ruta = copia.path + x.path.slice(item.path.length);
        if (x.isDirectory) await this.api.createFolder(ruta);
        else await uno(x, ruta);
      }
    } catch (error) {
      await this.session.repository.delete('folder', copia.id!, this.signal).catch(() => {});
      throw error;
    }
    return copia;
  }
  /** Mueve y dice de dónde a dónde, para poder deshacerlo. */
  async mover(item: DriveResource, carpeta: string): Promise<Cambio> {
    const kind = clase(item),
      destino = await this.resolve(carpeta, undefined, 'folder');
    if (!item.id) unavailable();
    const row = await this.fila(kind, item.id);
    await this.session.repository.move(kind, item.id, destino.id!, this.signal);
    return { id: item.id, kind, carpeta: { antes: carpetaDe(row, kind), ahora: destino.id! } };
  }
  /**
   * Saca algo de la papelera. Si su carpeta ya no está o su nombre lo tiene otro, vuelve a
   * otro sitio o con otro nombre: devuelve cuáles, para decirlo.
   */
  async restaurar(item: {
    id: string;
    isDirectory: boolean;
    path?: string | undefined;
  }): Promise<{ name: string; folder: string } | null> {
    this.check();
    const kind = item.isDirectory ? 'folder' : 'file';
    await this.session.repository.restore(kind, item.id, this.signal);
    const ahora = await this.byID(kind, item.id);
    return item.path === undefined || ahora.path === item.path
      ? null
      : { name: ahora.name, folder: parentPath(ahora.path).split('/').pop() ?? '' };
  }
  /** A la papelera. Por id: la ruta puede ser ya la de otro. */
  async tirar(item: DriveResource): Promise<void> {
    this.check();
    if (!item.id) unavailable();
    await this.session.repository.delete(clase(item), item.id, this.signal);
  }
  /** Por id y no por ruta: al renombrar varios, la ruta de uno puede ser ya la de otro. */
  async renombrar(item: DriveResource, nombre: string): Promise<Cambio> {
    if (!item.id) unavailable();
    const kind = clase(item),
      row = await this.fila(kind, item.id);
    await this.session.repository.rename(kind, item.id, nombre, this.signal);
    return {
      id: item.id,
      kind,
      // Como quedó de verdad: el repositorio recorta los espacios.
      nombre: {
        antes: text(row, 'name'),
        ahora: text(await this.fila(kind, item.id), 'name'),
      },
    };
  }
  /** Lo deja como estaba, salvo que después lo haya cambiado alguien: entonces `conflict`. */
  async revertir({ id, kind, nombre, carpeta }: Cambio): Promise<void> {
    const row = await this.fila(kind, id);
    if (
      (nombre && text(row, 'name') !== nombre.ahora) ||
      (carpeta && carpetaDe(row, kind) !== carpeta.ahora)
    )
      throw new PrivateDriveError('conflict');
    if (nombre) await this.session.repository.rename(kind, id, nombre.antes, this.signal);
    if (carpeta) await this.session.repository.move(kind, id, carpeta.antes, this.signal);
  }
  private fila(kind: 'file' | 'folder', id: string): Promise<Record<string, unknown>> {
    this.check();
    return kind === 'file'
      ? this.session.repository.file(id, this.signal)
      : this.session.repository.folder(id, this.signal);
  }
  /** Bytes reach a preview/download only after the complete authenticated commit. */
  async blob(
    item: DriveResource,
    maximum = 128 * 1024 * 1024,
    child?: AbortSignal,
    version?: number,
    progress?: (bytes: number) => void,
  ): Promise<Blob> {
    this.check();
    const signal = this.scope(child);
    if (!item.id || item.isDirectory) unavailable();
    const file =
      version === undefined
        ? await this.session.repository.file(item.id, signal)
        : (
            await this.session.repository.versions(item.id, String(version + 1), signal)
          ).versions.find((v) => v.version === version);
    if (!file) throw new PrivateDriveError('not_found');
    const blob = await collectPrivateDriveFile({
      size: file.size_bytes,
      maximum,
      type: safeAttachmentType(typeof file.content_type === 'string' ? file.content_type : ''),
      check: () => this.check(),
      progress,
      run: (sink) =>
        version === undefined
          ? this.session.repository.download(item.id!, sink, signal)
          : this.session.repository.downloadVersion(item.id!, version, sink, signal),
    });
    signal.throwIfAborted();
    return blob;
  }
  async blobURL(
    item: DriveResource,
    maximum?: number,
    child?: AbortSignal,
    version?: number,
    progress?: (bytes: number) => void,
  ): Promise<string> {
    const blob = await this.blob(item, maximum, child, version, progress);
    this.scope(child).throwIfAborted();
    this.check();
    const url = URL.createObjectURL(blob);
    this.urls.add(url);
    return url;
  }
  /**
   * Un PDF para el visor del navegador. El visor no arranca dentro de un `sandbox`, así
   * que lo que lo hace seguro es el TIPO, que se pone aquí y no sale del fichero: con
   * `application/pdf` el navegador se lo da a su visor o no lo pinta, pero nunca lo lee
   * como una página. Lo que no empieza como un PDF es un fichero dañado, y se dice.
   */
  async pdfURL(item: DriveResource, maximum?: number, child?: AbortSignal): Promise<string> {
    const blob = await this.blob(item, maximum, child);
    const inicio = new TextDecoder('latin1').decode(await blob.slice(0, 1024).arrayBuffer());
    this.scope(child).throwIfAborted();
    this.check();
    if (!inicio.includes('%PDF-')) throw new Error('drive_pdf_invalid');
    const url = URL.createObjectURL(blob.slice(0, blob.size, 'application/pdf'));
    this.urls.add(url);
    return url;
  }
  releaseURL(url: string): void {
    URL.revokeObjectURL(url);
    this.urls.delete(url);
  }
  async download(
    item: DriveResource,
    child?: AbortSignal,
    version?: number,
    progress?: (bytes: number) => void,
  ): Promise<void> {
    this.entregar(
      await this.blobURL(item, MAX_DESCARGA_BOVEDA, child, version, progress),
      item.name,
      child,
    );
  }
  /**
   * Lo elegido (ficheros y carpetas enteras, con todo lo que llevan dentro) en un ZIP
   * armado aquí con los ficheros ya descifrados: el de `/api/zip` lo arma el servicio,
   * que no ve los de la bóveda. Primero se recorre y se suma, y solo si cabe se descifra:
   * pasarse del tope se dice antes de bajar un byte.
   *
   * Lo elegido dos veces (una subcarpeta marcada también suelta, desde una búsqueda) entra
   * una sola: lo de arriba de la selección se apunta antes que lo de dentro de las carpetas.
   */
  async zip(
    items: DriveResource[],
    child?: AbortSignal,
    topes = { bytes: MAX_ZIP_BOVEDA, entradas: MAX_ENTRADAS_ZIP_BOVEDA },
  ): Promise<Blob> {
    const signal = this.scope(child);
    if (items.length > MAX_ELEGIDOS_ZIP_BOVEDA) throw new ZipDemasiadoGrande();
    const rutas = new RutasZip(),
      vistos = new Set<string>(),
      plan: { ruta: string; item?: DriveResource; fecha?: Date }[] = [],
      carpetas: { item: DriveResource; ruta: string }[] = [];
    let total = 0;
    const anotar = (item: DriveResource, padre: string) => {
      if (!item.id) throw new MatrixSecurityError('reference');
      if (vistos.has(item.id)) return;
      vistos.add(item.id);
      if (plan.length >= topes.entradas) throw new ZipDemasiadoGrande();
      const ruta = rutas.unica(padre, item.name),
        fecha = item.modifiedAt ? { fecha: new Date(item.modifiedAt) } : {};
      if (item.isDirectory) {
        plan.push({ ruta: ruta + '/', ...fecha });
        carpetas.push({ item, ruta: ruta + '/' });
        return;
      }
      const tamano = item.size;
      if (typeof tamano !== 'number' || !Number.isSafeInteger(tamano) || tamano < 0)
        throw new MatrixSecurityError('unsupported');
      total += tamano;
      if (total > topes.bytes) throw new ZipDemasiadoGrande();
      plan.push({ ruta, item, ...fecha });
    };
    for (const item of items) anotar(item, '');
    for (let i = 0; i < carpetas.length; i++) {
      const { item, ruta } = carpetas[i]!;
      let cursor: string | undefined;
      do {
        const page = await this.listChildren(item, cursor, signal);
        for (const hijo of page.items) anotar(hijo, ruta);
        cursor = page.nextCursor;
      } while (cursor);
    }
    const entradas: EntradaZip[] = [];
    let restante = topes.bytes;
    for (const { ruta, item, fecha } of plan) {
      const conFecha = fecha ? { fecha } : {};
      if (!item) {
        entradas.push({ ruta, ...conFecha });
        continue;
      }
      // El tamaño de la fila puede haber cambiado desde que se listó: el tope es lo que
      // queda del total, no lo que decía la lista.
      const datos = await this.blob(item, restante, signal);
      restante -= datos.size;
      entradas.push({ ruta, datos, ...conFecha });
    }
    const zip = await zipAlmacenado(entradas, () => {
      this.check();
      signal.throwIfAborted();
    });
    this.check();
    return zip;
  }
  /** Descarga {@link zip}: con el nombre de la carpeta si es lo único elegido. */
  async downloadZip(items: DriveResource[], child?: AbortSignal): Promise<void> {
    const solo = items.length === 1 && items[0]!.isDirectory ? items[0]!.name : undefined;
    const zip = await this.zip(items, child);
    this.scope(child).throwIfAborted();
    const url = URL.createObjectURL(zip);
    this.urls.add(url);
    this.entregar(url, nombreDelZip(solo), child);
  }
  /** Entrega un fichero hecho aquí (una entrada de un ZIP, el listado en CSV). */
  entregarBlob(datos: Blob, name: string): void {
    const url = URL.createObjectURL(datos);
    this.urls.add(url);
    this.entregar(url, name);
  }
  private entregar(url: string, name: string, child?: AbortSignal): void {
    try {
      this.scope(child).throwIfAborted();
    } catch (error) {
      this.releaseURL(url);
      throw error;
    }
    const anchor = document.createElement('a');
    anchor.href = url;
    anchor.download = name;
    anchor.rel = 'noopener';
    anchor.click();
    setTimeout(() => this.releaseURL(url), 60000);
  }
}
const PrivateDriveContext = createContext<PrivateDriveBrowser | null>(null);
export function PrivateDriveProvider({
  session,
  baseURL,
  children,
}: {
  session: PrivateDriveSession;
  baseURL: string;
  children: ComponentChildren;
}) {
  const data = useMemo(() => new PrivateDriveBrowser(session, baseURL), [session, baseURL]);
  useEffect(() => () => data.close(), [data]);
  return <PrivateDriveContext.Provider value={data}>{children}</PrivateDriveContext.Provider>;
}
export function useOptionalPrivateDrive(): PrivateDriveBrowser | null {
  return useContext(PrivateDriveContext);
}
export function usePrivateDrive(): PrivateDriveBrowser {
  const value = useContext(PrivateDriveContext);
  if (!value) throw new MatrixSecurityError('device');
  return value;
}
