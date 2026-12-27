/* SPDX-License-Identifier: Apache-2.0 */
/** Private Drive on verified web devices. No legacy content fallback. */
import {
  decodeLegacyMigrationState,
  legacySourceCursor,
  type LegacyMigrationState,
  maxLegacySourceBytes,
  compareLegacySourceCursor,
} from '@sytue/config/matrix';
import {
  mutateDriveMetadata,
  metadataPatch,
  type DriveMetadataRequest,
  type DriveMetadataCapture,
} from './private-drive-metadata.js';
import {
  uploadDriveFile,
  discardDriveUpload,
  resumeDriveUploads,
  driveUploadRequest,
  driveUploadRetained,
  type DriveUploadHost,
} from './private-drive-upload.js';
import { migrateDriveSource, type DriveMigrationSource } from './private-drive-migration.js';
import { createDriveFolder } from './private-drive-create.js';
import { restoreDriveVersion } from './private-drive-restore.js';
import { eraseDriveItems, type DriveEraseTarget } from './private-drive-erase.js';
import { missingRecord, unreadableRecord } from './storage-erasure.js';
import {
  driveForked,
  driveLoopExit,
  driveShown,
  joinDriveFork,
  placeDriveNode,
} from './private-drive-forks.js';
import {
  driveFavoriteRow,
  prepareDriveFavorite,
  setDriveFavorite,
  type DriveFavoriteRow,
} from './private-drive-favorites.js';
import { driveCursor, encodeDriveCursor } from './private-drive-cursor.js';
import type { StorageRepository } from './storage-repository.js';
import { StorageJobs } from './storage-jobs.js';
import { storageJSONBytes, type StorageObjectVersion } from './storage.js';
import {
  hash,
  digest,
  invalid,
  type StorageFileSink,
  type StorageFileRequest,
} from './storage-file-codec.js';
import {
  driveName,
  freeDriveName,
  compareDriveTime,
  patchDriveJSON,
  driveItem,
  driveBodyKind,
  driveMigrationKind,
  driveObject,
  summary,
  entry,
  verifyProjection,
  fileView,
  json,
  text,
  type DriveSummary,
  type DriveEntry,
  type DriveBodyPointer,
  type DriveSourceKind,
} from './private-drive-codec.js';

export class PrivateDriveError extends Error {
  constructor(
    readonly reason: 'not_ready' | 'not_found' | 'conflict' | 'cycle' | 'closed' | 'immutable_root',
    /** Qué comprobación lo dijo, si hace falta distinguirla (`roots`, `receipt`): código fijo. */
    readonly check?: 'roots' | 'receipt',
  ) {
    super('drive_private_' + reason);
    this.name = 'PrivateDriveError';
  }
}
type Node = { item: DriveSummary; version: StorageObjectVersion };
type HistoryEntry = {
  node: Node;
  binary: DriveBodyPointer;
  checksum: string;
  view: {
    version: number;
    size_bytes: number;
    content_type: string;
    author_sub: string;
    created_at: string;
    is_current: boolean;
  };
};
type Projection = {
  heads: Map<string, StorageObjectVersion[]>;
  nodes: Map<string, Node[]>;
  /** Lo que dos equipos cambiaron a la vez, con todas sus cabezas; en `nodes` va una sola. */
  forks: Node[][];
  /** Carpetas que se contienen unas a otras: no cuelgan de «Mi unidad». */
  loops: Node[][];
  /** Los que otro equipo creó a la vez con el mismo nombre en la misma carpeta. */
  twins: Node[];
  /** Los que cuelgan de una carpeta eliminada del todo, o que no está en este Drive. */
  orphans: Node[];
  /** Lo que esta versión no entiende, con su nombre: ni se enseña ni impide ver lo demás. */
  strange: Map<string, string>;
};
const empty = (): Projection => ({
  heads: new Map(),
  nodes: new Map(),
  forks: [],
  loops: [],
  twins: [],
  orphans: [],
  strange: new Map(),
});
/**
 * Los que cuelgan de una carpeta eliminada del todo —otro equipo los metió ahí mientras se
 * eliminaba— o que no está en este Drive: la importación trae lo que es de la persona, y lo
 * suyo que estaba dentro de la carpeta de otra llega sin ella. No salían en ningún sitio.
 * Sin el recibo de la importación entera no se carga nada, así que una carpeta que falta no
 * está por llegar. La que está y no se entiende no cuenta: puede entenderla una versión más
 * nueva.
 */
async function folderOrphans({ nodes, strange }: Projection): Promise<Node[]> {
  const there = new Set<string>(),
    inside: Node[] = [];
  for (const [node] of nodes.values()) {
    const { source_kind, source_id, is_root } = node!.item;
    if (source_kind !== 'file' && source_kind !== 'folder') continue;
    if (node!.version.commit.state === 'deleted') continue;
    if (source_kind === 'folder') there.add(source_id);
    if (!is_root) inside.push(node!);
  }
  const orphans: Node[] = [];
  for (const node of inside) {
    const { parent_id } = node.item;
    if (!there.has(parent_id) && !strange.has(await driveObject('folder', parent_id)))
      orphans.push(node);
  }
  return orphans;
}
/** El nombre que dice un registro que no se entiende, si es que lo dice. */
function strangeName(version: StorageObjectVersion): string {
  try {
    return text(json(storageJSONBytes(version.commit.metadata, 8 << 10)), 'name');
  } catch {
    return '';
  }
}
/** Las carpetas vivas que, subiendo de una a otra, vuelven a ellas mismas. */
function folderLoops(nodes: Projection['nodes']): Node[][] {
  const folders = new Map<string, Node>(),
    done = new Set<string>(),
    loops: Node[][] = [];
  for (const [node] of nodes.values())
    if (node?.item.source_kind === 'folder' && node.version.commit.state === 'live')
      folders.set(node.item.source_id, node);
  for (const start of folders.keys()) {
    const path: string[] = [];
    let at = start;
    while (folders.has(at) && !done.has(at)) {
      done.add(at);
      path.push(at);
      at = folders.get(at)!.item.parent_id;
    }
    const from = path.indexOf(at);
    if (from >= 0) loops.push(path.slice(from).map((id) => folders.get(id)!));
  }
  return loops;
}
/**
 * Los que comparten carpeta, tipo y nombre con otro porque dos equipos los crearon a la vez.
 * Se queda con el nombre el que más versiones lleva o el más antiguo; los demás, un nombre
 * libre: por la ruta no se podía abrir ninguno.
 */
function nameTwins(nodes: Projection['nodes']): Node[] {
  const first = new Map<string, Node>(),
    later: Node[] = [];
  for (const [node] of nodes.values()) {
    const item = node!.item;
    if (
      node!.version.commit.state !== 'live' ||
      (item.source_kind !== 'file' && item.source_kind !== 'folder') ||
      item.is_root
    )
      continue;
    const key = JSON.stringify([item.source_kind, item.parent_id, item.name]),
      other = first.get(key);
    if (!other) {
      first.set(key, node!);
      continue;
    }
    const stays =
      (item.version - other.item.version ||
        compareDriveTime(other.item.updated_at, item.updated_at) ||
        (item.source_id < other.item.source_id ? 1 : -1)) > 0;
    if (stays) first.set(key, node!);
    later.push(stays ? other : node!);
  }
  return later;
}
const notFound = (): never => {
  throw new PrivateDriveError('not_found');
};
const sameReference = (
  a: StorageObjectVersion['reference'],
  b: StorageObjectVersion['reference'],
): boolean => a.room_id === b.room_id && a.event_id === b.event_id;
const conflict = (): never => {
  throw new PrivateDriveError('conflict');
};
/**
 * Una entrada por número. Si dos equipos subieron a la vez la misma «siguiente» versión, la
 * más antigua se queda con el número y la otra toma uno de los que la unión dejó libres
 * (`private-drive-forks.ts`). Sin sitio para una que no esté en otro número, es un conflicto.
 */
function numbered(
  all: ReadonlyMap<number, HistoryEntry[]>,
  current: number,
  shown: string,
): HistoryEntry[] {
  const result: HistoryEntry[] = [],
    extra: HistoryEntry[] = [];
  for (const number of [...all.keys()].sort((a, b) => a - b)) {
    const entries = all
        .get(number)!
        .sort(
          (a, b) =>
            compareDriveTime(a.view.created_at, b.view.created_at) ||
            (a.node.version.reference.event_id < b.node.version.reference.event_id ? -1 : 1),
        ),
      kept =
        (number === current && entries.find((entry) => entry.checksum === shown)) || entries[0]!;
    result.push(kept);
    extra.push(...entries.filter((entry) => entry !== kept));
  }
  let free = 1;
  for (const entry of extra) {
    while (free < current && all.has(free)) free++;
    if (free >= current) {
      if (result.some((other) => other.checksum === entry.checksum)) continue;
      conflict();
    }
    result.push({ ...entry, view: { ...entry.view, version: free, is_current: false } });
    free++;
  }
  return result;
}
const zero = (value: Uint8Array) => value.fill(0);
/**
 * La fila de algo cuyo contenido no se deja leer: lo que dice de él su versión del catálogo,
 * que se validó entera. Sigue en su sitio y con su nombre, y es al abrirlo cuando falla.
 */
const catalogRow = (item: DriveSummary, owner: string): Record<string, unknown> => ({
  id: item.source_id,
  owner_sub: owner,
  name: item.name,
  updated_at: item.updated_at,
  ...(item.deleted_at === null ? {} : { deleted_at: item.deleted_at }),
  ...(item.source_kind === 'folder'
    ? { is_root: item.is_root, ...(item.parent_id ? { parent_id: item.parent_id } : {}) }
    : {
        folder_id: item.parent_id,
        size_bytes: item.size_bytes,
        content_type: item.content_type,
        checksum: item.checksum,
        version: item.version,
      }),
});
/** Go uses simple lowercasing; ECMAScript's contextual/full mappings differ. */
const childKey = (item: DriveSummary) =>
  Array.from(item.name, (c) => (c === 'İ' ? 'i' : c.toLowerCase())).join('') +
  '\0' +
  item.source_id;
const compare = (a: string, b: string) =>
  compareLegacySourceCursor({ kind: '', id: a }, { kind: '', id: b });

export class PrivateDriveRepository {
  private readonly jobs = new StorageJobs();
  private closed = false;
  private state: LegacyMigrationState | undefined;
  private projection = empty();
  /** Cuántos recibos idénticos de la época dejó la última carga (más de uno: dos importaciones). */
  private receipts = 0;
  private tail: Promise<unknown> = Promise.resolve();
  constructor(
    private readonly repository: StorageRepository,
    /** Lo que se acaba de poner en una carpeta que otro equipo quitó ha quedado en «Mi unidad». */
    private readonly displaced?: () => void,
  ) {
    if (repository.scope.product !== 'drive') invalid();
  }
  private check(ready = true): void {
    if (this.closed) throw new PrivateDriveError('closed');
    this.repository.assertOpen();
    if (ready && !this.state) throw new PrivateDriveError('not_ready');
  }
  private work<T>(
    action: (signal: AbortSignal) => Promise<T>,
    signal?: AbortSignal,
    ready = true,
  ): Promise<T> {
    this.check(ready);
    return this.jobs.run(
      crypto.randomUUID(),
      (child) =>
        this.repository.withJob(async (signal) => {
          this.check(ready);
          const result = await action(signal);
          this.check(ready);
          return result;
        }, child),
      signal,
    );
  }
  async close(): Promise<void> {
    this.closed = true;
    await this.jobs.close();
    this.projection = empty();
    this.receipts = 0;
    this.state = undefined;
  }
  private serialized<T>(action: () => Promise<T>): Promise<T> {
    const next = this.tail.then(action);
    this.tail = next.catch(() => {});
    return next;
  }
  /** A native device may already have imported. Missing completion never starts a plaintext read. */
  initialize(input: unknown, signal?: AbortSignal): Promise<void> {
    const state = decodeLegacyMigrationState(input, this.repository.scope);
    return this.work((signal) => this.serialized(() => this.load(state, signal)), signal, false);
  }
  migrate(source: DriveMigrationSource, signal?: AbortSignal): Promise<LegacyMigrationState> {
    return this.work(
      (signal) =>
        this.repository.exclusive(
          (signal) =>
            this.serialized(() =>
              migrateDriveSource(
                {
                  repository: this.repository,
                  read: async (version, signal) =>
                    this.read({ item: await summary(version), version }, signal),
                  completed: async (state, inventory, signal) => {
                    try {
                      await this.load(state, signal, inventory);
                      return true;
                    } catch (error) {
                      if (error instanceof PrivateDriveError && error.reason === 'not_ready')
                        return false;
                      throw error;
                    }
                  },
                  duplicated: () =>
                    this.receipts > 1 ||
                    this.projection.forks.length > 0 ||
                    [...this.projection.nodes.values()].some((nodes) => nodes.length > 1),
                  verifyBinary: async (item, pointer, signal) => {
                    await this.readBody(
                      pointer,
                      item,
                      'binary',
                      {
                        write: () => Promise.resolve(),
                        commit: () => Promise.resolve(),
                        abort: () => Promise.resolve(),
                      },
                      signal,
                    );
                  },
                },
                source,
                signal,
              ),
            ),
          signal,
        ),
      signal,
      false,
    );
  }
  refresh(signal?: AbortSignal): Promise<void> {
    return this.work(async (signal) => {
      await this.serialized(() => this.load(this.state!, signal));
      await this.settle(signal);
    }, signal);
  }
  /** Unir es escribir: con su cola, y sin que no poder ahora impida leer. */
  private async settle(signal: AbortSignal): Promise<void> {
    if (!this.tangled()) return;
    try {
      await this.repository.exclusive(
        (signal) => this.serialized(() => this.untangle(signal)),
        signal,
      );
    } catch {
      signal.throwIfAborted();
    }
  }
  private tangled(): boolean {
    const { forks, loops, twins, orphans } = this.projection;
    return forks.length + loops.length + twins.length + orphans.length > 0;
  }
  /**
   * Une lo que dos equipos cambiaron a la vez y vuelve a cargar. Cada objeto por su cuenta:
   * uno que ahora no se pueda unir se sigue viendo, y no impide escribir en los demás.
   */
  private async untangle(signal: AbortSignal): Promise<void> {
    await this.load(this.state!, signal);
    if (!this.tangled()) return;
    const each = async <T>(items: readonly T[], join: (item: T) => Promise<void>) => {
      for (const item of items)
        try {
          await join(item);
        } catch {
          signal.throwIfAborted();
          this.check();
        }
      if (items.length) await this.load(this.state!, signal);
    };
    await each(this.projection.forks, (heads) => joinDriveFork(this.entryHost(), heads, signal));
    await each(this.projection.orphans, (node) => this.toRoot(node, signal));
    await each(this.projection.loops, (loop) => this.toRoot(driveLoopExit(loop), signal));
    await each(this.projection.twins, async (twin) => {
      const { source_kind, source_id, parent_id } = twin.item,
        name = this.freeName(source_kind, source_id, parent_id, twin.item.name);
      await placeDriveNode(this.entryHost(), twin, { name }, signal);
    });
  }
  /** Saca a «Mi unidad», con un nombre libre, algo cuya carpeta no lleva a ella. */
  private async toRoot(node: Node, signal: AbortSignal): Promise<void> {
    const { source_kind, source_id, parent_id, name } = node.item,
      parent = await this.liveOrRoot(parent_id);
    await placeDriveNode(
      this.entryHost(),
      node,
      { parent, name: this.freeName(source_kind, source_id, parent, name) },
      signal,
    );
  }
  private entryHost() {
    return {
      repository: this.repository,
      read: async (version: StorageObjectVersion, signal: AbortSignal) =>
        this.read({ item: await summary(version), version }, signal),
      superseded: async (
        item: DriveSummary,
        base: StorageObjectVersion['reference'] | undefined,
        revision: string,
      ): Promise<boolean> => {
        const heads =
          this.projection.heads.get(await driveObject(item.source_kind, item.source_id)) ?? [];
        if (heads.some((head) => head.revision_id === revision + '_index')) return false;
        return base ? !heads.some((head) => sameReference(head.reference, base)) : heads.length > 0;
      },
    };
  }
  /**
   * Una lectura contra lo ya cargado. Si falta un registro es que otro equipo o la misma
   * persona en otra app eliminó algo definitivamente después de cargar: se carga otra vez,
   * una, y se repite. Sin esto, un solo fichero eliminado dejaba sin abrir la carpeta entera.
   * Lo que entonces sigue faltando no va a volver: `row` recibe esa segunda vuelta en `gone`.
   */
  private reading<T>(
    action: (signal: AbortSignal, gone: (error: unknown) => boolean) => Promise<T>,
    signal?: AbortSignal,
  ): Promise<T> {
    return this.work(async (signal) => {
      try {
        return await action(signal, unreadableRecord);
      } catch (error) {
        if (!missingRecord(error)) throw error;
        await this.serialized(() => this.load(this.state!, signal));
        return action(signal, (error) => unreadableRecord(error) || missingRecord(error));
      }
    }, signal);
  }
  /** La fila de un fichero o una carpeta; la del catálogo si su contenido no se deja leer. */
  private async row(
    node: Node,
    signal: AbortSignal,
    gone: (error: unknown) => boolean,
  ): Promise<Record<string, unknown>> {
    try {
      const read = await this.read(node, signal);
      try {
        return node.item.source_kind === 'file'
          ? fileView(read.row, node.item.source_id)
          : read.row;
      } finally {
        zero(read.raw);
      }
    } catch (error) {
      signal.throwIfAborted();
      if (!gone(error)) throw error;
      return catalogRow(node.item, this.repository.scope.subject);
    }
  }
  /**
   * Lo que hay en Drive y no se puede enseñar en ningún sitio: lo que esta versión no
   * entiende y lo que cuelga de una carpeta que no se entiende. Son sus nombres, para decir
   * cuál es; vacío el de lo que ni eso deja leer. Antes, a su sitio lo que lo tiene: al abrir
   * se pregunta a la vez que se retoman las subidas, que es lo que lo pone.
   */
  setAside(signal?: AbortSignal): Promise<string[]> {
    return this.work(async (signal) => {
      await this.settle(signal);
      const { nodes, strange } = this.projection;
      const aside = [...strange].flatMap(([object, name]) => (nodes.has(object) ? [] : [name]));
      for (const [node] of nodes.values()) {
        const { source_kind, is_root, parent_id, name } = node!.item;
        if (
          (source_kind === 'file' || source_kind === 'folder') &&
          !is_root &&
          node!.version.commit.state !== 'deleted' &&
          !nodes.has(await driveObject('folder', parent_id))
        )
          aside.push(name);
      }
      return aside.sort();
    }, signal);
  }
  private async load(
    state: LegacyMigrationState,
    signal: AbortSignal,
    inventory?: string,
  ): Promise<void> {
    this.check(false);
    signal.throwIfAborted();
    if (state.mode === 'legacy' || !state.epoch) throw new PrivateDriveError('not_ready');
    const catalog = await this.repository.catalog(signal),
      next = empty();
    for (const version of catalog) {
      const list = next.heads.get(version.object_id) ?? [];
      list.push(version);
      next.heads.set(version.object_id, list);
    }
    const completion =
      next.heads.get('drive_migration_' + (await digest(new TextEncoder().encode(state.epoch)))) ??
      [];
    if (completion.length === 0) throw new PrivateDriveError('not_ready');
    // Dos importaciones de la misma fuente congelada que terminan a la vez dejan
    // dos recibos. Valen si CADA uno es válido y todos dicen lo mismo (época,
    // filas, ficheros e inventario): no hay nada que elegir. Distintos, conflicto.
    if (completion.length > 16) throw new PrivateDriveError('conflict', 'receipt');
    const proofs = completion.map((receipt) =>
      json(storageJSONBytes(receipt.commit.metadata, 8 << 10)),
    );
    const claims = new Set(
      proofs.map((p) => JSON.stringify([p.kind, p.epoch, p.rows, p.blobs, p.inventory_sha256])),
    );
    if (claims.size !== 1) throw new PrivateDriveError('conflict', 'receipt');
    for (const [i, receipt] of completion.entries()) {
      const proof = proofs[i]!;
      if (
        proof.kind !== driveMigrationKind ||
        proof.epoch !== state.epoch ||
        proof.rows !== state.rows ||
        proof.blobs !== state.blobs ||
        !hash(proof.inventory_sha256) ||
        (inventory !== undefined && proof.inventory_sha256 !== inventory) ||
        receipt.commit.state !== 'live'
      )
        invalid();
      const pointer = receipt.commit.content;
      if (!pointer || pointer.kind !== 'record') invalid();
      const content = await this.repository.readRecord(
        pointer.reference,
        receipt.object_id,
        'content',
        signal,
      );
      if (
        content.revision_id !== pointer.revision_id ||
        content.payload !== receipt.commit.metadata
      )
        invalid();
    }
    // Las raíces se cuentan por objeto: dos copias idénticas de la misma raíz (dos
    // importaciones) son una raíz con dos cabezas, que la importación junta; dos
    // carpetas distintas que dicen ser la raíz son un conflicto de verdad.
    const roots = new Set<string>();
    for (const version of catalog) {
      let item: DriveSummary | null;
      try {
        item = await driveItem(version);
      } catch (error) {
        // Estropeada, o de una versión más nueva de la app: se aparta ella sola. Antes una
        // bastaba para no abrir Drive. Apartar no es darla por buena.
        if (!unreadableRecord(error)) throw error;
        next.strange.set(version.object_id, strangeName(version));
        continue;
      }
      if (!item) continue;
      const list = next.nodes.get(version.object_id) ?? [];
      list.push({ item, version });
      next.nodes.set(version.object_id, list);
      if (item.source_kind === 'folder' && item.is_root && version.commit.state === 'live')
        roots.add(version.object_id);
    }
    // «Eliminado» manda: si otro equipo cambió algo que a la vez se eliminaba, queda una
    // cabeza `deleted` junto a otra viva. No es un conflicto: su contenido ya no está.
    for (const [object, nodes] of next.nodes) {
      const gone = nodes.find((node) => node.version.commit.state === 'deleted');
      if (gone && nodes.length > 1) next.nodes.set(object, [gone]);
      else if (driveForked(nodes)) {
        next.forks.push(nodes);
        next.nodes.set(object, [driveShown(nodes)]);
      }
    }
    if (roots.size > 1) throw new PrivateDriveError('conflict', 'roots');
    if (roots.size !== 1) invalid();
    next.loops = folderLoops(next.nodes);
    next.twins = nameTwins(next.nodes);
    next.orphans = await folderOrphans(next);
    this.check(false);
    signal.throwIfAborted();
    this.projection = next;
    this.receipts = completion.length;
    this.state = { ...state, scope: { ...state.scope } };
  }
  private async node(projection: Projection, kind: DriveSourceKind, id: string): Promise<Node> {
    const versions = projection.nodes.get(await driveObject(kind, id)) ?? [];
    if (versions.length === 0) notFound();
    if (versions.length !== 1) conflict();
    const node = versions[0]!;
    if (node.version.commit.state === 'deleted') notFound();
    return node;
  }
  private async live(projection: Projection, node: Node, signal: AbortSignal): Promise<void> {
    if (node.version.commit.state !== 'live' || node.item.deleted_at !== null) notFound();
    let id = node.item.source_kind === 'folder' ? node.item.source_id : node.item.parent_id;
    const seen = new Set<string>();
    for (;;) {
      signal.throwIfAborted();
      if (id === '') invalid();
      if (seen.has(id)) throw new PrivateDriveError('cycle');
      seen.add(id);
      const parent = await this.node(projection, 'folder', id);
      if (parent.version.commit.state !== 'live' || parent.item.deleted_at !== null) notFound();
      if (parent.item.is_root) {
        if (parent.item.parent_id !== '') invalid();
        return;
      }
      id = parent.item.parent_id;
    }
  }
  private async read(
    node: Node,
    signal: AbortSignal,
  ): Promise<{
    item: DriveSummary;
    entry: DriveEntry;
    raw: Uint8Array<ArrayBuffer>;
    row: Record<string, unknown>;
  }> {
    const pointer = node.version.commit.content;
    if (!pointer || pointer.kind !== 'record') invalid();
    const record = await this.repository.readRecord(
      pointer.reference,
      node.version.object_id,
      'content',
      signal,
    );
    if (record.revision_id !== pointer.revision_id) invalid();
    const data = await entry(record.payload, node.item);
    let raw = data.raw;
    try {
      if (data.metadata) {
        const chunks: Uint8Array<ArrayBuffer>[] = [];
        let size = 0;
        try {
          await this.readBody(
            data.metadata,
            node.item,
            'metadata',
            {
              write: (chunk) => {
                if ((size += chunk.length) > maxLegacySourceBytes) invalid();
                chunks.push(chunk.slice());
                return Promise.resolve();
              },
              commit: async () => {},
              abort: () => {
                for (const chunk of chunks) zero(chunk);
                return Promise.resolve();
              },
            },
            signal,
          );
          raw = new Uint8Array(size);
          let offset = 0;
          for (const chunk of chunks) {
            raw.set(chunk, offset);
            offset += chunk.length;
          }
        } finally {
          for (const chunk of chunks) zero(chunk);
        }
      }
      if (!raw) invalid();
      const row = await verifyProjection(node.item, node.version.commit.state, raw);
      signal.throwIfAborted();
      this.check(false);
      return { item: node.item, entry: data, raw, row };
    } catch (error) {
      raw?.fill(0);
      throw error;
    }
  }
  private async bodyCommitment(
    pointer: DriveBodyPointer,
    item: DriveSummary,
    purpose: 'binary' | 'metadata',
    signal: AbortSignal,
  ) {
    const version = await this.repository.object(pointer.reference, pointer.object_id, signal),
      description = json(storageJSONBytes(version.commit.metadata, 8 << 10));
    const physical = pointer.origin ?? {
      kind: item.source_kind,
      id: item.source_id,
      epoch: item.epoch,
    };
    const size = description.size_bytes;
    if (
      description.kind !== driveBodyKind ||
      description.source_kind !== physical.kind ||
      description.source_id !== physical.id ||
      text(description, 'epoch') !== physical.epoch ||
      description.purpose !== purpose ||
      !hash(description.sha256) ||
      typeof size !== 'number' ||
      !Number.isSafeInteger(size) ||
      size < 0 ||
      (purpose === 'binary' &&
        (size !== item.size_bytes ||
          (item.checksum !== '' && description.sha256 !== item.checksum))) ||
      (purpose === 'metadata' && size > maxLegacySourceBytes) ||
      version.commit.state !== 'live'
    )
      invalid();
    const content = version.commit.content;
    if (!content || content.kind !== 'file') invalid();
    const files = this.repository.files(),
      commitment = await files.commitment(
        content.reference,
        pointer.object_id,
        content.revision_id,
        signal,
      ),
      info = commitment.request;
    if (
      info.object_id !== pointer.object_id ||
      info.revision_id !== content.revision_id ||
      info.size_bytes !== size ||
      commitment.sha256 !== description.sha256
    )
      invalid();
    return { files, content, info, size, checksum: description.sha256 };
  }
  private async readBody(
    pointer: DriveBodyPointer,
    item: DriveSummary,
    purpose: 'binary' | 'metadata',
    sink: StorageFileSink,
    signal: AbortSignal,
  ): Promise<StorageFileRequest> {
    let aborted = false;
    const abort = async () => {
      if (!aborted) {
        aborted = true;
        await sink.abort();
      }
    };
    try {
      const { files, content, info, size } = await this.bodyCommitment(
        pointer,
        item,
        purpose,
        signal,
      );
      let copied = 0,
        verified = false;
      const got = await files.download(
        content.reference,
        pointer.object_id,
        content.revision_id,
        {
          write: async (chunk) => {
            if ((copied += chunk.length) > size) invalid();
            await sink.write(chunk);
          },
          commit: () => {
            if (copied !== size) invalid();
            verified = true;
            return Promise.resolve();
          },
          abort,
        },
        signal,
      );
      if (
        !verified ||
        got.object_id !== info.object_id ||
        got.revision_id !== info.revision_id ||
        got.size_bytes !== size ||
        got.metadata !== info.metadata
      )
        invalid();
      signal.throwIfAborted();
      this.check(false);
      await sink.commit();
      return got;
    } catch (error) {
      try {
        await abort();
      } catch (cleanup) {
        throw new AggregateError([error, cleanup], 'drive_private_incomplete');
      }
      throw error;
    }
  }
  rename(kind: 'file' | 'folder', id: string, value: string, signal?: AbortSignal): Promise<void> {
    return this.mutate({ operation: 'rename', kind, id, value: driveName(value) }, signal);
  }
  move(kind: 'file' | 'folder', id: string, parent: string, signal?: AbortSignal): Promise<void> {
    return this.mutate({ operation: 'move', kind, id, value: parent }, signal);
  }
  delete(kind: 'file' | 'folder', id: string, signal?: AbortSignal): Promise<void> {
    return this.mutate({ operation: 'trash', kind, id, value: '' }, signal);
  }
  restore(kind: 'file' | 'folder', id: string, signal?: AbortSignal): Promise<void> {
    return this.mutate({ operation: 'restore', kind, id, value: '' }, signal);
  }
  /**
   * Elimina definitivamente elementos de la papelera, en una sola operación: su contenido
   * se borra del servidor y no hay vuelta atrás (`private-drive-erase.ts`). Para vaciarla se
   * pasan los elementos que la persona vio al confirmar. Devuelve cuántos se eliminaron y
   * cuántos no; si no se eliminó ninguno, lanza el motivo.
   */
  purge(
    targets: readonly DriveEraseTarget[],
    signal?: AbortSignal,
  ): Promise<{ erased: number; failed: number; sourceRetained?: number }> {
    return this.work(
      (signal) =>
        this.repository.exclusive(
          (signal) =>
            this.serialized(() =>
              eraseDriveItems(
                {
                  repository: this.repository,
                  load: async (signal) => {
                    await this.untangle(signal);
                    // Lo que no se pudo unir sigue con todas sus cabezas: eso no se elimina.
                    const nodes = new Map(this.projection.nodes);
                    for (const heads of this.projection.forks)
                      nodes.set(heads[0]!.version.object_id, heads);
                    return nodes;
                  },
                  refuse: (reason) => new PrivateDriveError(reason),
                },
                targets,
                signal,
              ),
            ),
          signal,
        ),
      signal,
    );
  }
  private mutate(request: DriveMetadataRequest, signal?: AbortSignal): Promise<void> {
    if (!['file', 'folder'].includes(request.kind)) invalid();
    legacySourceCursor({ kind: request.kind, id: request.id });
    if (request.operation === 'move') legacySourceCursor({ kind: 'folder', id: request.value });
    return this.write(
      (signal) =>
        mutateDriveMetadata(
          {
            ...this.entryHost(),
            capture: (request, signal) => this.captureMetadata(request, signal),
          },
          request,
          signal,
        ),
      signal,
      () => ({ kind: request.kind, id: request.id }),
      request.operation === 'move'
        ? { parent: request.value, moved: () => undefined }
        : request.operation === 'restore'
          ? { moved: () => undefined }
          : undefined,
    );
  }
  createFolder(
    parent: string,
    value: string,
    signal?: AbortSignal,
  ): Promise<Record<string, unknown>> {
    legacySourceCursor({ kind: 'folder', id: parent });
    const name = driveName(value);
    return this.write(
      (signal) =>
        createDriveFolder(
          {
            ...this.entryHost(),
            validate: async (item, revision, signal) => {
              await this.live(
                this.projection,
                await this.node(this.projection, 'folder', parent),
                signal,
              );
              this.unique(item, parent, name);
              const heads =
                this.projection.heads.get(await driveObject('folder', item.source_id)) ?? [];
              if (heads.some((head) => head.revision_id !== revision + '_index')) conflict();
            },
          },
          parent,
          name,
          signal,
        ),
      signal,
      (row) => ({ kind: 'folder', id: text(row, 'id') }),
      { parent, moved: (row) => row },
    );
  }
  upload(
    parent: string,
    name: string,
    contentType: string,
    input: Blob,
    signal?: AbortSignal,
    /**
     * La versión que se estaba editando: si el fichero ya no es esa, `conflict` y no se
     * escribe nada. Sin ella, el mismo nombre en la misma carpeta es una versión nueva.
     */
    expected?: { id: string; version: number; checksum: string },
  ): Promise<Record<string, unknown>> {
    const source = Blob.prototype.slice.call(input, 0, input.size),
      request = driveUploadRequest({
        folder: parent,
        name,
        content_type: contentType,
        size_bytes: source.size,
      });
    return this.write(
      (signal) => uploadDriveFile(this.uploadHost(expected), request, source, signal),
      signal,
      (row) => ({ kind: 'file', id: text(row, 'id') }),
      { parent, moved: (row) => row },
    );
  }
  /** Olvida una subida cancelada, o devuelve su fila si ya estaba publicada. */
  discardUpload(
    parent: string,
    name: string,
    contentType: string,
    size: number,
    signal?: AbortSignal,
  ): Promise<Record<string, unknown> | undefined> {
    const request = driveUploadRequest({
      folder: parent,
      name,
      content_type: contentType,
      size_bytes: size,
    });
    return this.write(
      (signal) =>
        discardDriveUpload(
          this.uploadHost(),
          request,
          async (item, revision) =>
            (this.projection.heads.get(await driveObject('file', item.source_id)) ?? []).some(
              (head) => head.revision_id === revision + '_index',
            ),
          signal,
        ),
      signal,
    );
  }
  resumeUploads(signal?: AbortSignal) {
    return this.write((signal) => resumeDriveUploads(this.uploadHost(), signal), signal);
  }
  /**
   * Si el diario de este dispositivo sigue guardando la subida de `name` a `parent` con
   * ese tipo y tamaño (`driveUploadRetained`). Fuera de la cola de escrituras: solo lee
   * una clave del almacén local.
   *
   * `async` para que la comprobación del estado (`check`, con el repositorio cerrado o
   * sin abrir) rechace la promesa en vez de lanzar antes de devolverla: quien la llama
   * recoge el fallo con `.catch` y, en la duda, deja la subida esperando.
   */
  async uploadRetained(
    parent: string,
    name: string,
    contentType: string,
    size: number,
  ): Promise<boolean> {
    this.check();
    const request = driveUploadRequest({
      folder: parent,
      name,
      content_type: contentType,
      size_bytes: size,
    });
    return await driveUploadRetained(this.uploadHost(), request);
  }
  private uploadHost(expected?: {
    id: string;
    version: number;
    checksum: string;
  }): DriveUploadHost {
    return {
      ...this.entryHost(),
      refresh: (signal) => this.load(this.state!, signal),
      settled: (id) => this.settled({ kind: 'file', id }),
      purged: (item, known) =>
        this.purged(
          known ? { kind: 'file', id: item.source_id } : { kind: 'folder', id: item.parent_id },
        ),
      room: async (request, id) => {
        const folder = await this.liveOrRoot(request.folder);
        if (folder !== request.folder) this.displaced?.();
        return { ...request, folder, name: this.freeName('file', id, folder, request.name) };
      },
      destination: async (request, signal) => {
        await this.live(
          this.projection,
          await this.node(this.projection, 'folder', request.folder),
          signal,
        );
        let result: StorageObjectVersion | undefined;
        for (const nodes of this.projection.nodes.values())
          for (const node of nodes) {
            if (
              node.item.source_kind !== 'file' ||
              node.item.parent_id !== request.folder ||
              node.item.name !== request.name ||
              node.version.commit.state !== 'live'
            )
              continue;
            if (nodes.length !== 1 || result) conflict();
            if (
              expected &&
              (node.item.source_id !== expected.id ||
                node.item.version !== expected.version ||
                node.item.checksum !== expected.checksum)
            )
              conflict();
            result = node.version;
          }
        // Lo que se editaba ya no está aquí con ese nombre: guardarlo sería crear otro.
        if (expected && !result) conflict();
        return result;
      },
      validate: async (item, base, revision, signal) => {
        await this.live(
          this.projection,
          await this.node(this.projection, 'folder', item.parent_id),
          signal,
        );
        this.unique(item, item.parent_id, item.name);
        const heads = this.projection.heads.get(await driveObject('file', item.source_id)) ?? [];
        for (const head of heads)
          if (
            head.revision_id !== revision + '_index' &&
            (!base ||
              head.reference.room_id !== base.room_id ||
              head.reference.event_id !== base.event_id)
          )
            conflict();
      },
    };
  }
  /**
   * «Eliminado» gana, también a lo que se estaba escribiendo: si mientras tanto otro equipo
   * eliminó el elemento o la carpeta donde iba, lo escrito no se ve en ningún sitio. Se
   * dice, en vez de dar por guardado algo que la persona no va a volver a encontrar.
   */
  private async settled(target: DriveEraseTarget): Promise<void> {
    if (await this.purged(target)) notFound();
  }
  /** Si algo, o alguna carpeta de las que lo contienen, está eliminado del todo. */
  private async purged({ kind, id }: DriveEraseTarget): Promise<boolean> {
    const seen = new Set<string>();
    for (let at: [DriveSourceKind, string] = [kind, id]; ;) {
      const object = await driveObject(...at),
        nodes = this.projection.nodes.get(object) ?? [];
      if (nodes.some((node) => node.version.commit.state === 'deleted')) return true;
      const parent = nodes[0]?.item.parent_id;
      if (!parent || seen.has(object)) return false;
      seen.add(object);
      at = ['folder', parent];
    }
  }
  private write<T>(
    action: (signal: AbortSignal) => Promise<T>,
    signal?: AbortSignal,
    written?: (value: T) => DriveEraseTarget,
    /**
     * Si lo escrito se acaba de poner en una carpeta: en cuál, y qué se devuelve si no quedó
     * ahí. Al restaurar no se sabe en cuál: lo busca y lo dice quien restaura.
     */
    put?: { parent?: string; moved: (row: Record<string, unknown>) => T },
  ): Promise<T> {
    return this.work(
      (signal) =>
        this.repository.exclusive(
          (signal) =>
            this.serialized(async () => {
              await this.untangle(signal);
              const value = await action(signal);
              await this.untangle(signal);
              if (!written) return value;
              const target = written(value);
              await this.settled(target);
              const row = put && (await this.landed(target, put.parent, signal));
              return put && row ? put.moved(row) : value;
            }),
          signal,
        ),
      signal,
    );
  }
  /**
   * Remata lo que se acaba de poner en una carpeta. Si entretanto otro equipo la tiró o la
   * eliminó, sale a «Mi unidad»: ahí dentro no lo encontraría quien lo ha puesto. Devuelve
   * cómo quedó si no está donde se puso. Ya está publicado: que ahora no se pueda mover no
   * es un fallo de lo que se pidió.
   */
  private async landed(
    { kind, id }: DriveEraseTarget,
    parent: string | undefined,
    signal: AbortSignal,
  ): Promise<Record<string, unknown> | undefined> {
    try {
      let node = await this.node(this.projection, kind, id);
      const { parent_id } = node.item;
      if ((await this.liveOrRoot(parent_id)) !== parent_id) {
        await this.toRoot(node, signal);
        await this.load(this.state!, signal);
        node = await this.node(this.projection, kind, id);
      }
      if (parent !== undefined && node.item.parent_id !== parent) {
        const row = await this.row(node, signal, unreadableRecord),
          home = await this.liveOrRoot(parent);
        if (home !== parent && home === node.item.parent_id) this.displaced?.();
        return row;
      }
    } catch {
      signal.throwIfAborted();
      this.check();
    }
    return undefined;
  }
  /** Esa carpeta, o «Mi unidad» si ella o alguna de las suyas ya no está. */
  private async liveOrRoot(id: string): Promise<string> {
    const projection = this.projection,
      seen = new Set<string>();
    for (let at = id; !seen.has(at);) {
      seen.add(at);
      const parent = (projection.nodes.get(await driveObject('folder', at)) ?? [])[0];
      if (!parent || parent.version.commit.state !== 'live' || parent.item.deleted_at !== null)
        break;
      if (parent.item.is_root) return id;
      at = parent.item.parent_id;
    }
    for (const nodes of projection.nodes.values())
      for (const node of nodes)
        if (node.item.is_root && node.version.commit.state === 'live') return node.item.source_id;
    return invalid();
  }
  /** `name`, o el siguiente libre entre lo que `id` tiene al lado de su mismo tipo. */
  private freeName(kind: DriveSourceKind, id: string, parent: string, name: string): string {
    const taken = new Set<string>();
    for (const nodes of this.projection.nodes.values())
      for (const { item, version } of nodes)
        if (
          item.source_kind === kind &&
          item.source_id !== id &&
          item.parent_id === parent &&
          version.commit.state === 'live'
        )
          taken.add(item.name);
    return freeDriveName(name, taken);
  }
  private unique(item: DriveSummary, parent: string, name: string): void {
    for (const nodes of this.projection.nodes.values())
      for (const node of nodes) {
        if (
          node.item.source_kind === item.source_kind &&
          node.item.source_id !== item.source_id &&
          node.item.parent_id === parent &&
          node.item.name === name &&
          node.version.commit.state === 'live'
        )
          conflict();
      }
  }
  private async captureMetadata(
    request: DriveMetadataRequest,
    signal: AbortSignal,
  ): Promise<DriveMetadataCapture | null> {
    const projection = this.projection,
      node = await this.node(projection, request.kind, request.id),
      item = node.item;
    if (item.is_root) throw new PrivateDriveError('immutable_root');
    const now = new Date().toISOString();
    let place: { parent_id: string; name: string } | undefined;
    switch (request.operation) {
      case 'rename':
        await this.live(projection, node, signal);
        if (item.name === request.value) return null;
        this.unique(item, item.parent_id, request.value);
        break;
      case 'move': {
        await this.live(projection, node, signal);
        const destination = await this.node(projection, 'folder', request.value);
        await this.live(projection, destination, signal);
        if (request.kind === 'folder') {
          let id = destination.item.source_id;
          const seen = new Set<string>();
          for (;;) {
            if (id === item.source_id || seen.has(id)) throw new PrivateDriveError('cycle');
            seen.add(id);
            const parent = await this.node(projection, 'folder', id);
            if (parent.item.is_root) break;
            id = parent.item.parent_id;
          }
        }
        if (item.parent_id === request.value) return null;
        this.unique(item, request.value, item.name);
        break;
      }
      case 'trash':
        if (item.deleted_at !== null) return null;
        break;
      case 'restore':
        if (item.deleted_at === null) return null;
        place = { parent_id: await this.liveOrRoot(item.parent_id), name: item.name };
        place.name = this.freeName(item.source_kind, item.source_id, place.parent_id, item.name);
        break;
    }
    const previous = await this.read(node, signal);
    let raw: Uint8Array<ArrayBuffer> | undefined;
    try {
      const next = {
        ...item,
        seed: false,
        updated_at: now,
        ...(request.operation === 'rename' ? { name: request.value } : {}),
        ...(request.operation === 'move' ? { parent_id: request.value } : {}),
        ...(request.operation === 'trash' ? { deleted_at: now } : {}),
        ...(place ? { ...place, deleted_at: null } : {}),
      };
      raw = patchDriveJSON(previous.raw, metadataPatch(request, next, item));
      next.raw_sha256 = await digest(raw);
      await verifyProjection(next, next.deleted_at === null ? 'live' : 'trash', raw);
      return {
        base: node.version,
        item: next,
        raw,
        ...(previous.entry.binary ? { binary: previous.entry.binary } : {}),
      };
    } catch (error) {
      raw?.fill(0);
      throw error;
    } finally {
      previous.raw.fill(0);
    }
  }
  async readRaw(
    kind: DriveSourceKind,
    id: string,
    signal?: AbortSignal,
  ): Promise<Uint8Array<ArrayBuffer>> {
    let returned: Uint8Array<ArrayBuffer> | undefined;
    try {
      return await this.work(async (signal) => {
        returned = (await this.read(await this.node(this.projection, kind, id), signal)).raw;
        return returned;
      }, signal);
    } catch (error) {
      returned?.fill(0);
      throw error;
    }
  }
  root(signal?: AbortSignal): Promise<Record<string, unknown>> {
    return this.work(async (signal) => {
      const candidates = [...this.projection.nodes.values()]
        .flat()
        .filter(
          (n) =>
            n.item.source_kind === 'folder' && n.item.is_root && n.version.commit.state === 'live',
        );
      if (candidates.length === 0) notFound();
      if (candidates.length !== 1) conflict();
      if (candidates[0]!.item.parent_id !== '') invalid();
      return this.row(candidates[0]!, signal, unreadableRecord);
    }, signal);
  }
  private resource(
    kind: 'file' | 'folder',
    id: string,
    signal?: AbortSignal,
  ): Promise<Record<string, unknown>> {
    return this.reading(async (signal, gone) => {
      const projection = this.projection,
        node = await this.node(projection, kind, id);
      await this.live(projection, node, signal);
      if (kind === 'folder') return this.row(node, signal, gone);
      const result = await this.read(node, signal);
      try {
        return fileView(result.row, id);
      } finally {
        zero(result.raw);
      }
    }, signal);
  }
  folder(id: string, signal?: AbortSignal): Promise<Record<string, unknown>> {
    return this.resource('folder', id, signal);
  }
  file(id: string, signal?: AbortSignal): Promise<Record<string, unknown>> {
    return this.resource('file', id, signal);
  }
  children(
    id: string,
    cursor = '',
    signal?: AbortSignal,
  ): Promise<{
    folders: Record<string, unknown>[];
    files: Record<string, unknown>[];
    next_cursor: string;
  }> {
    return this.reading(async (signal, gone) => {
      const projection = this.projection,
        parent = await this.node(projection, 'folder', id);
      await this.live(projection, parent, signal);
      let after = '';
      if (cursor) {
        const pin = driveCursor(cursor);
        if (pin.Folder !== id || typeof pin.After !== 'string') invalid();
        const last = await this.node(projection, 'file', pin.After);
        if (last.item.parent_id !== id) invalid();
        after = childKey(last.item);
      }
      const candidates: Node[] = [];
      for (const nodes of projection.nodes.values())
        for (const node of nodes) {
          if (
            !['file', 'folder'].includes(node.item.source_kind) ||
            node.item.parent_id !== id ||
            node.version.commit.state !== 'live'
          )
            continue;
          if (nodes.length !== 1) conflict();
          candidates.push(node);
        }
      candidates.sort((a, b) =>
        a.item.source_kind === b.item.source_kind
          ? compare(childKey(a.item), childKey(b.item))
          : a.item.source_kind === 'folder'
            ? -1
            : 1,
      );
      const result: {
        folders: Record<string, unknown>[];
        files: Record<string, unknown>[];
        next_cursor: string;
      } = { folders: [], files: [], next_cursor: '' };
      for (const node of candidates) {
        if (node.item.source_kind === 'file') {
          if (compare(childKey(node.item), after) <= 0) continue;
          if (result.files.length === 500) {
            result.next_cursor = encodeDriveCursor({ Folder: id, After: result.files.at(-1)!.id });
            break;
          }
        }
        const row = await this.row(node, signal, gone);
        if (node.item.source_kind === 'folder') result.folders.push(row);
        else result.files.push(row);
      }
      return result;
    }, signal);
  }
  /** Resolve one captured private tree; hidden descendants never enter query results. */
  private async queryPath(
    projection: Projection,
    node: Node,
    signal: AbortSignal,
  ): Promise<string | null> {
    const names = [node.item.name],
      seen = new Set<string>();
    if (node.item.source_kind === 'folder') seen.add(node.item.source_id);
    let id = node.item.parent_id;
    for (;;) {
      signal.throwIfAborted();
      // Se deshace al escribir o al refrescar (`driveLoopExit`); no impide ver lo demás.
      if (!id || seen.has(id)) return null;
      seen.add(id);
      const parents = projection.nodes.get(await driveObject('folder', id));
      // Su carpeta no se entiende (`strange`): no se sabe dónde está, y se dice aparte.
      if (!parents?.length) return null;
      if (parents.length !== 1) conflict();
      const parent = parents[0]!;
      if (parent.version.commit.state !== 'live' || parent.item.deleted_at !== null) return null;
      if (parent.item.is_root) {
        if (parent.item.parent_id !== '') invalid();
        return '/' + names.join('/');
      }
      names.unshift(parent.item.name);
      id = parent.item.parent_id;
    }
  }
  /** Same timestamp/ID order and account-pinned cursor as the native private repository. */
  recent(
    cursor = '',
    signal?: AbortSignal,
  ): Promise<{ items: { row: Record<string, unknown>; path: string }[]; next_cursor: string }> {
    return this.reading(async (signal, gone) => {
      const projection = this.projection,
        scope = this.repository.scope;
      const account = await digest(
        new TextEncoder().encode(scope.tenant + '\0' + scope.subject + '\0' + scope.product),
      );
      const decoded = cursor ? driveCursor(cursor) : undefined;
      let pin: { before: string; id: string } | undefined;
      if (decoded) {
        if (
          decoded.v !== 1 ||
          decoded.account !== account ||
          decoded.kind !== 'drive_recent' ||
          typeof decoded.before !== 'string' ||
          typeof decoded.id !== 'string'
        )
          invalid();
        legacySourceCursor({ kind: 'file', id: decoded.id });
        compareDriveTime(decoded.before, decoded.before);
        if (compareDriveTime(decoded.before, '0001-01-01T00:00:00Z') === 0) invalid();
        pin = { before: decoded.before, id: decoded.id };
      }
      const nodes: { node: Node; path: string }[] = [];
      for (const heads of projection.nodes.values())
        for (const node of heads) {
          signal.throwIfAborted();
          if (
            node.item.source_kind !== 'file' ||
            node.item.deleted_at !== null ||
            node.version.commit.state !== 'live'
          )
            continue;
          if (heads.length !== 1) conflict();
          if (pin) {
            const order = compareDriveTime(node.item.updated_at, pin.before);
            if (order > 0 || (order === 0 && compare(node.item.source_id, pin.id) >= 0)) continue;
          }
          const path = await this.queryPath(projection, node, signal);
          if (path !== null) nodes.push({ node, path });
        }
      nodes.sort(
        (a, b) =>
          compareDriveTime(b.node.item.updated_at, a.node.item.updated_at) ||
          compare(b.node.item.source_id, a.node.item.source_id),
      );
      const result: {
        items: { row: Record<string, unknown>; path: string }[];
        next_cursor: string;
      } = { items: [], next_cursor: '' };
      for (const { node, path } of nodes.slice(0, 50)) {
        result.items.push({ row: await this.row(node, signal, gone), path });
      }
      if (nodes.length > 50) {
        const last = nodes[49]!.node.item;
        result.next_cursor = encodeDriveCursor({
          v: 1,
          account,
          kind: 'drive_recent',
          before: last.updated_at,
          id: last.source_id,
        });
      }
      return result;
    }, signal);
  }
  private async favoriteMarks(
    projection: Projection,
    signal: AbortSignal,
    gone = unreadableRecord,
  ) {
    const marks = new Map<string, { node: Node; row: DriveFavoriteRow }>();
    for (const heads of projection.nodes.values())
      for (const node of heads) {
        signal.throwIfAborted();
        if (node.item.source_kind !== 'favorite') continue;
        if (heads.length !== 1) conflict();
        if (node.version.commit.state === 'deleted') continue;
        try {
          const read = await this.read(node, signal);
          try {
            const row = driveFavoriteRow(node.item, read.row, this.repository.scope.subject),
              key = await driveObject(row.kind, row.id),
              other = marks.get(key);
            // Dos marcas de lo mismo: dice la verdad la última.
            if (!other || compareDriveTime(node.item.updated_at, other.node.item.updated_at) > 0)
              marks.set(key, { node, row });
          } finally {
            zero(read.raw);
          }
        } catch (error) {
          signal.throwIfAborted();
          // Una marca que no se deja leer no puede cerrar las demás.
          if (!gone(error)) throw error;
        }
      }
    return marks;
  }
  /** Personal favorites resolve only inside this account's authenticated tree. */
  favorites(
    signal?: AbortSignal,
  ): Promise<{ kind: 'file' | 'folder'; row: Record<string, unknown>; path: string }[]> {
    return this.reading(async (signal, gone) => {
      const projection = this.projection,
        marks = await this.favoriteMarks(projection, signal, gone),
        selected: { node: Node; path: string; created: string }[] = [];
      for (const heads of projection.nodes.values())
        for (const node of heads) {
          const mark = marks.get(node.version.object_id);
          if (
            !mark ||
            mark.row.removed ||
            node.item.is_root ||
            node.item.deleted_at !== null ||
            node.version.commit.state !== 'live'
          )
            continue;
          if (heads.length !== 1) conflict();
          const path = await this.queryPath(projection, node, signal);
          if (path !== null) selected.push({ node, path, created: mark.row.created });
        }
      selected.sort((a, b) =>
        a.node.item.source_kind === b.node.item.source_kind
          ? compareDriveTime(b.created, a.created) ||
            compare(a.node.item.source_id, b.node.item.source_id)
          : a.node.item.source_kind === 'folder'
            ? -1
            : 1,
      );
      const result: { kind: 'file' | 'folder'; row: Record<string, unknown>; path: string }[] = [];
      for (const { node, path } of selected) {
        const kind = node.item.source_kind;
        if (kind !== 'file' && kind !== 'folder') invalid();
        result.push({ kind, row: await this.row(node, signal, gone), path });
      }
      return result;
    }, signal);
  }
  setFavorite(
    kind: 'file' | 'folder',
    id: string,
    on: boolean,
    signal?: AbortSignal,
  ): Promise<void> {
    legacySourceCursor({ kind, id });
    if ((kind !== 'file' && kind !== 'folder') || typeof on !== 'boolean') invalid();
    return this.write(
      (signal) =>
        setDriveFavorite(
          {
            ...this.entryHost(),
            capture: async (request, signal) => {
              if (request.on) await this.favoriteTarget(request.kind, request.id, signal);
              const marks = await this.favoriteMarks(this.projection, signal),
                previous = marks.get(await driveObject(request.kind, request.id));
              if ((!previous && !request.on) || (previous && previous.row.removed !== request.on))
                return null;
              if (!previous) return prepareDriveFavorite(this.repository.scope, request);
              const read = await this.read(previous.node, signal);
              try {
                return await prepareDriveFavorite(this.repository.scope, request, {
                  ...read,
                  version: previous.node.version,
                });
              } finally {
                zero(read.raw);
              }
            },
            validate: async (request, intent, signal) => {
              if (request.on) await this.favoriteTarget(request.kind, request.id, signal);
              const marks = await this.favoriteMarks(this.projection, signal),
                prior = marks.get(await driveObject(request.kind, request.id));
              if (prior && prior.node.item.source_id !== intent.item.source_id) conflict();
              const heads =
                this.projection.heads.get(await driveObject('favorite', intent.item.source_id)) ??
                [];
              for (const head of heads)
                if (
                  head.revision_id !== intent.revision + '_index' &&
                  (!intent.base ||
                    head.reference.room_id !== intent.base.room_id ||
                    head.reference.event_id !== intent.base.event_id)
                )
                  conflict();
            },
          },
          { kind, id, on },
          signal,
        ),
      signal,
    );
  }
  private async favoriteTarget(
    kind: 'file' | 'folder',
    id: string,
    signal: AbortSignal,
  ): Promise<void> {
    const node = await this.node(this.projection, kind, id);
    if (node.item.is_root) throw new PrivateDriveError('immutable_root');
    await this.live(this.projection, node, signal);
  }
  /** Only top-level recoverable deletions; nothing here expires on its own (see `purge`). */
  trash(
    signal?: AbortSignal,
  ): Promise<{ kind: 'file' | 'folder'; row: Record<string, unknown>; path: string }[]> {
    return this.reading(async (signal, gone) => {
      const projection = this.projection,
        nodes: { node: Node; path: string }[] = [];
      for (const heads of projection.nodes.values())
        for (const node of heads) {
          signal.throwIfAborted();
          if (
            (node.item.source_kind !== 'file' && node.item.source_kind !== 'folder') ||
            node.item.is_root ||
            node.item.deleted_at === null ||
            node.version.commit.state !== 'trash'
          )
            continue;
          if (heads.length !== 1) conflict();
          const path = await this.queryPath(projection, node, signal);
          if (path !== null) nodes.push({ node, path });
        }
      nodes.sort(
        (a, b) =>
          compareDriveTime(b.node.item.deleted_at!, a.node.item.deleted_at!) ||
          compare(childKey(a.node.item), childKey(b.node.item)),
      );
      const result: { kind: 'file' | 'folder'; row: Record<string, unknown>; path: string }[] = [];
      for (const { node, path } of nodes) {
        const kind = node.item.source_kind;
        if (kind !== 'file' && kind !== 'folder') invalid();
        result.push({ kind, row: await this.row(node, signal, gone), path });
      }
      return result;
    }, signal);
  }
  private async fileVersions(
    projection: Projection,
    id: string,
    signal: AbortSignal,
  ): Promise<HistoryEntry[]> {
    const current = await this.node(projection, 'file', id);
    await this.live(projection, current, signal);
    const queue = [current.version],
      seen = new Set<string>(),
      indexes: Node[] = [];
    while (queue.length) {
      signal.throwIfAborted();
      const version = queue.pop()!,
        key = JSON.stringify(version.reference);
      if (seen.has(key)) continue;
      if (seen.size >= 1_000_000 || version.object_id !== current.version.object_id) invalid();
      seen.add(key);
      indexes.push({ item: await summary(version), version });
      for (const parent of version.commit.parents ?? [])
        queue.push(await this.repository.object(parent, version.object_id, signal));
    }
    for (const heads of projection.nodes.values())
      for (const node of heads) {
        if (node.item.source_kind !== 'version' || node.item.parent_id !== id) continue;
        if (heads.length !== 1) conflict();
        if (node.version.commit.state === 'deleted') continue;
        if (node.version.commit.state !== 'live') invalid();
        indexes.push(node);
      }
    const byNumber = new Map<number, HistoryEntry[]>();
    let shown = '';
    for (const node of indexes) {
      const read = await this.read(node, signal);
      try {
        const item = read.item,
          binary = read.entry.binary;
        if (
          !binary ||
          item.version < 1 ||
          item.version > current.item.version ||
          !(
            (item.source_kind === 'file' && item.source_id === id) ||
            (item.source_kind === 'version' && item.parent_id === id)
          )
        )
          invalid();
        const { checksum } = await this.bodyCommitment(binary, item, 'binary', signal),
          priors = byNumber.get(item.version) ?? [],
          same = priors.findIndex(
            (prior) =>
              prior.checksum === checksum &&
              prior.node.item.size_bytes === item.size_bytes &&
              prior.node.item.content_type === item.content_type,
          );
        if (node.version === current.version) shown = checksum;
        // Dos equipos que subieron a la vez «la siguiente» versión: valen las dos.
        if (same < 0) byNumber.set(item.version, priors);
        else if (compareDriveTime(item.updated_at, priors[same]!.node.item.updated_at) >= 0)
          continue;
        priors.splice(same < 0 ? priors.length : same, 1, {
          node,
          binary,
          checksum,
          view: {
            version: item.version,
            size_bytes: item.size_bytes,
            content_type: item.content_type,
            author_sub: text(read.row, 'author_sub') || text(read.row, 'owner_sub'),
            created_at: item.updated_at,
            is_current: item.version === current.item.version,
          },
        });
      } finally {
        zero(read.raw);
      }
    }
    return numbered(byNumber, current.item.version, shown).sort(
      (a, b) => b.view.version - a.view.version,
    );
  }
  versions(id: string, cursor = '', signal?: AbortSignal) {
    legacySourceCursor({ kind: 'file', id });
    let before = 0;
    if (cursor) {
      if (!/^\d+$/.test(cursor)) invalid();
      before = Number(cursor);
      if (!Number.isSafeInteger(before) || before < 1) invalid();
    }
    return this.reading(async (signal) => {
      const all = (await this.fileVersions(this.projection, id, signal)).filter(
          (v) => !before || v.view.version < before,
        ),
        page = all.slice(0, 500);
      return {
        versions: page.map((v) => v.view),
        next_cursor: all.length > 500 ? String(page.at(-1)!.view.version) : '',
      };
    }, signal);
  }
  downloadVersion(
    id: string,
    version: number,
    sink: StorageFileSink,
    signal?: AbortSignal,
  ): Promise<StorageFileRequest> {
    return this.downloadSelected(
      async (signal) => {
        legacySourceCursor({ kind: 'file', id });
        if (!Number.isSafeInteger(version) || version < 1) invalid();
        const selected =
          (await this.fileVersions(this.projection, id, signal)).find(
            (v) => v.view.version === version && !v.view.is_current,
          ) ?? notFound();
        return { item: selected.node.item, binary: selected.binary };
      },
      sink,
      signal,
    );
  }
  download(id: string, sink: StorageFileSink, signal?: AbortSignal): Promise<StorageFileRequest> {
    return this.downloadSelected(
      async (signal) => {
        const projection = this.projection,
          node = await this.node(projection, 'file', id);
        await this.live(projection, node, signal);
        const read = await this.read(node, signal);
        zero(read.raw);
        return { item: read.item, binary: read.entry.binary ?? notFound() };
      },
      sink,
      signal,
    );
  }
  restoreVersion(id: string, version: number, signal?: AbortSignal): Promise<void> {
    legacySourceCursor({ kind: 'file', id });
    if (!Number.isSafeInteger(version) || version < 1) invalid();
    return this.write(
      (signal) =>
        restoreDriveVersion(
          {
            ...this.entryHost(),
            capture: async (request, signal) => {
              const projection = this.projection,
                candidates = await this.fileVersions(projection, request.id, signal),
                selected =
                  candidates.find(
                    (v) => v.view.version === request.version && !v.view.is_current,
                  ) ?? notFound(),
                node = await this.node(projection, 'file', request.id),
                read = await this.read(node, signal);
              return {
                ...read,
                base: node.version,
                source: {
                  item: selected.node.item,
                  binary: selected.binary,
                  checksum: selected.checksum,
                },
                restored: selected.node.version,
              };
            },
            source: async (version, signal) => {
              const read = await this.read({ item: await summary(version), version }, signal);
              try {
                const binary = read.entry.binary ?? invalid(),
                  { checksum } = await this.bodyCommitment(binary, read.item, 'binary', signal);
                return { item: read.item, binary, checksum };
              } finally {
                zero(read.raw);
              }
            },
            validate: this.uploadHost().validate,
          },
          { id, version },
          signal,
        ),
      signal,
      () => ({ kind: 'file', id }),
    );
  }
  private async downloadSelected(
    select: (signal: AbortSignal) => Promise<{ item: DriveSummary; binary: DriveBodyPointer }>,
    sink: StorageFileSink,
    signal?: AbortSignal,
  ): Promise<StorageFileRequest> {
    let aborted = false;
    const guarded: StorageFileSink = {
      write: (chunk) => sink.write(chunk),
      commit: () => sink.commit(),
      abort: async () => {
        if (!aborted) {
          aborted = true;
          await sink.abort();
        }
      },
    };
    try {
      return await this.work(async (signal) => {
        const { item, binary } = await select(signal);
        return this.readBody(binary, item, 'binary', guarded, signal);
      }, signal);
    } catch (error) {
      try {
        await guarded.abort();
      } catch (cleanup) {
        throw new AggregateError([error, cleanup], 'drive_private_incomplete');
      }
      throw error;
    }
  }
}
