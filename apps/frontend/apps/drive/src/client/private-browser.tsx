/* SPDX-License-Identifier: Apache-2.0 */
import { createContext, type ComponentChildren } from 'preact';
import { useContext, useEffect, useMemo } from 'preact/hooks';
import { HttpClient, nodeResource, type DriveResource, type RawNode } from '@sytue/api-clients';
import { contiene } from '@sytue/i18n';
import { MatrixSecurityError, PrivateDriveError, safeAttachmentType } from '@sytue/offline/matrix';
import { encodeStorageScopeHeader, storageScopeHeader } from '@sytue/config/matrix';
import type { DriveBrowserAPI } from '../components/FileBrowser.js';
import { collectPrivateDriveFile } from '@sytue/offline/vault/drive';
import type { PrivateDriveSession } from './private-drive.js';
import { nombreDelZip, RutasZip, zipAlmacenado, type EntradaZip } from '../lib/zipAlmacenado.js';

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
  readonly entry: { readonly file: File; readonly dir: string };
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
  ): readonly SubidaEnEspera[] {
    this.enEspera = cambio(this.enEspera);
    return this.enEspera;
  }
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
        const parent = await this.resolve(parentPath(path));
        const row = await session.repository.createFolder(parent.id!, name, this.signal);
        return { resource: resource(row, join(parent.path, text(row, 'name')), true) };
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
        const name = parts(path).at(-1);
        if (!name) unavailable();
        const parent = await this.resolve(parentPath(path));
        if (!parent.isDirectory) unavailable();
        progress?.(0);
        const row = await session.repository.upload(
          parent.id!,
          name,
          file.type || 'application/octet-stream',
          file,
          this.signal,
        );
        this.check();
        progress?.(1);
        return { resource: resource(row, join(parent.path, text(row, 'name')), false) };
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
      purge: unavailable,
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
  async resolve(path: string, child?: AbortSignal): Promise<DriveResource> {
    this.check();
    const signal = this.scope(child);
    const names = parts(path),
      root = await this.session.repository.root(signal);
    let current = resource(root, '/', true);
    for (const name of names) {
      if (!current.isDirectory) throw new MatrixSecurityError('reference');
      let found: DriveResource | undefined, cursor: string | undefined;
      do {
        const page = await this.listChildren(current, cursor, signal);
        for (const item of page.items)
          if (item.name === name) {
            if (found) throw new MatrixSecurityError('reference');
            found = item;
          }
        cursor = page.nextCursor;
      } while (cursor);
      if (!found) throw new PrivateDriveError('not_found');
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
      current = await this.session.repository.folder(
        text(current, currentKind === 'file' ? 'folder_id' : 'parent_id'),
        signal,
      );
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
    return this.listChildren(await this.resolve(path, signal), cursor, signal);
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
      };
    });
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
    const pending = [await this.resolve('/', signal)],
      seen = new Set<string>(),
      result: DriveResource[] = [];
    for (let index = 0; index < pending.length; index++) {
      const folder = pending[index]!;
      if (!folder.id || seen.has(folder.id)) throw new MatrixSecurityError('reference');
      seen.add(folder.id);
      let cursor: string | undefined;
      do {
        const page = await this.listChildren(folder, cursor, signal);
        for (const item of page.items) {
          if (contiene(item.name, query)) result.push(item);
          if (item.isDirectory) pending.push(item);
        }
        cursor = page.nextCursor;
      } while (cursor);
    }
    this.check();
    signal.throwIfAborted();
    return result;
  }
  /** Bytes reach a preview/download only after the complete authenticated commit. */
  async blob(
    item: DriveResource,
    maximum = 128 * 1024 * 1024,
    child?: AbortSignal,
    version?: number,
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
  ): Promise<string> {
    const blob = await this.blob(item, maximum, child, version);
    this.scope(child).throwIfAborted();
    this.check();
    const url = URL.createObjectURL(blob);
    this.urls.add(url);
    return url;
  }
  releaseURL(url: string): void {
    URL.revokeObjectURL(url);
    this.urls.delete(url);
  }
  async download(item: DriveResource, child?: AbortSignal, version?: number): Promise<void> {
    this.entregar(await this.blobURL(item, undefined, child, version), item.name, child);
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
