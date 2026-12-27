/* SPDX-License-Identifier: Apache-2.0 */
/**
 * Eliminar definitivamente en el Drive de la bóveda: qué se va y qué se queda.
 *
 * El servidor no sabe qué contiene cada registro, así que lo decide este equipo con el
 * historial entero. Es código que destruye datos: ante la duda no se borra y se devuelve
 * el error. Dejar bytes de más tiene arreglo; perder el fichero vivo de alguien, no.
 *
 * - Solo se elimina lo que está en la papelera y tiene una sola cabeza. Una carpeta se
 *   lleva todo lo que cuelga de ella, y un fichero, sus versiones.
 * - Un contenido que usa cualquier revisión de algo que NO se elimina (una copia, una
 *   versión de otro fichero, algo que sigue en la papelera) se conserva entero, con todas
 *   sus revisiones, hasta que se elimine lo último que lo usa. Los demás quedan también
 *   como eliminados: un contenido vivo es siempre uno que se puede leer.
 * - Con una foto se van la miniatura y la ficha que la galería cifrada de Photos guarda de
 *   ella (`galleryFiles`). No cuentan como eliminados, y si no se pueden leer se quedan.
 * - Cada tanda se decide desde cero contra la versión de la bóveda leída antes de cargar:
 *   si alguien escribe entre medias, el servidor no toca nada y se vuelve a decidir.
 */
import { legacySourceCursor } from '@sytue/config/matrix';
import {
  erasureChanged,
  erasureRetries,
  maxErasureCommits,
  maxErasureParts,
  missingRecord,
  settled,
  type StorageErasable,
  type StorageErasure,
  type StorageErasureSource,
} from './storage-erasure.js';
import type { StorageRepository } from './storage-repository.js';
import { decodeStorageObject, storageJSONBytes, type StorageObjectVersion } from './storage.js';
import { hash, invalid } from './storage-file-codec.js';
import {
  binary,
  driveBodyKind,
  driveItemKind,
  driveMigrationKind,
  driveObject,
  entry,
  json,
  summary,
  text,
  type DriveEntry,
  type DriveSummary,
} from './private-drive-codec.js';

export interface DriveEraseTarget {
  kind: 'file' | 'folder';
  id: string;
}
export interface DriveEraseNode {
  item: DriveSummary;
  version: StorageObjectVersion;
}
type Nodes = ReadonlyMap<string, readonly DriveEraseNode[]>;
interface Tree {
  nodes: Nodes;
  /** Los objetos que cuelgan de cada carpeta y de cada fichero. */
  children: ReadonlyMap<string, readonly string[]>;
}
/** Los ficheros de la galería cifrada, por el id de su foto. */
type Gallery = ReadonlyMap<string, readonly string[]>;
/** Todas las revisiones de cada objeto. */
type History = ReadonlyMap<string, readonly StorageObjectVersion[]>;
export interface DriveEraseHost {
  repository: StorageRepository;
  /** Vuelve a cargar el catálogo y da las cabezas de cada objeto, con lo eliminado ya resuelto. */
  load: (signal: AbortSignal) => Promise<Nodes>;
  /** El error del dominio para lo que no se puede eliminar. */
  refuse: (reason: 'not_found' | 'conflict' | 'immutable_root') => Error;
}
/** El contenido de un elemento: un objeto aparte, con una revisión por cada subida. */
interface Body {
  object: string;
  versions: readonly StorageObjectVersion[];
}
/** Lo que se elimina junto: un fichero con sus versiones, o una carpeta. */
interface Unit {
  items: readonly DriveEraseNode[];
  contents: StorageErasable[];
  bodies: (Body & { contents: StorageErasable[] })[];
}
interface Batch {
  /** Lo pedido, con lo que cuelga de ello. Sin la limpieza. */
  objects: Set<string>;
  roots: string[];
  /** Lleva también restos de borrados anteriores. */
  swept: boolean;
  erasure: StorageErasure;
}

/** Los contenidos que puede tener un elemento: el del fichero y el de sus metadatos. */
const purposes = ['binary', 'metadata'] as const;
/** La suma de nada: la forma pide una, y la de lo eliminado no se guarda. */
const emptySum = 'e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855';

/**
 * Dónde guarda la galería cifrada de Photos lo que sabe de cada foto, dentro de «Fotos» de
 * la raíz (`galeriaCifrada.ts` en la web y `photos/galeriacifrada` en Go): en cada carpeta,
 * un fichero que se llama como el id de la foto. Los álbumes no están: son de la persona.
 */
export const photoGallery = Object.freeze({
  path: Object.freeze(['Fotos', '.sytue-galeria']),
  files: Object.freeze({ miniaturas: '.jpg', indice: '.json' }),
});

const deleted = (nodes: readonly DriveEraseNode[]): boolean =>
  nodes.some((node) => node.version.commit.state === 'deleted');
/** El único elemento que es, o nada si está eliminado o con revisiones en conflicto. */
const known = (nodes: readonly DriveEraseNode[] | undefined): DriveEraseNode | undefined =>
  nodes?.length === 1 && !deleted(nodes) ? nodes[0] : undefined;

/**
 * Elimina definitivamente `targets`, en tandas. Devuelve cuántos se eliminaron (también si
 * ya lo estaban) y cuántos no; si no se eliminó ninguno, lanza el motivo.
 */
export async function eraseDriveItems(
  host: DriveEraseHost,
  targets: readonly DriveEraseTarget[],
  signal: AbortSignal,
): Promise<{ erased: number; failed: number; sourceRetained?: number }> {
  const wanted = new Set<string>();
  for (const { kind, id } of targets) {
    if (kind !== 'file' && kind !== 'folder') invalid();
    legacySourceCursor({ kind, id });
    wanted.add(await driveObject(kind, id));
  }
  const planner = new Planner(host, wanted),
    { done, failed } = planner;
  let sourceRetained = 0;
  try {
    for (let refused = 0; ;) {
      signal.throwIfAborted();
      // La versión, ANTES del catálogo: lo que se publique desde aquí la cambia, y
      // entonces el servidor no borra nada.
      const version = await host.repository.erasureVersion(signal),
        nodes = await host.load(signal),
        batch = await planner.next(nodes, signal);
      if (!batch) break;
      try {
        const result = await host.repository.erase(version, batch.erasure, signal);
        sourceRetained += result.sourceRetained ?? 0;
        refused = 0;
      } catch (error) {
        signal.throwIfAborted();
        if (erasureChanged(error)) {
          if (refused++ === erasureRetries) throw error;
          continue;
        }
        // Solo quedaba limpieza: lo que se pidió ya está eliminado.
        if (batch.objects.size === 0) break;
        // La respuesta pudo perderse con el borrado hecho. No se repite: se mira.
        const now = await host.load(signal).catch(() => null);
        if (!now || ![...batch.objects].every((object) => deleted(now.get(object) ?? []))) {
          if (!batch.swept) throw error;
          // Quizá fue por la limpieza, que no puede impedir lo que se pidió: sin ella.
          planner.sweep = false;
          continue;
        }
        await host.repository.forgetErased(batch.erasure);
      }
      for (const root of batch.roots) done.add(root);
    }
  } catch (error) {
    signal.throwIfAborted();
    if (done.size === 0) throw error;
    return {
      erased: done.size,
      failed: wanted.size - done.size,
      ...(sourceRetained > 0 ? { sourceRetained } : {}),
    };
  }
  if (done.size === 0 && failed.size > 0) throw failed.values().next().value;
  return {
    erased: done.size,
    failed: failed.size,
    ...(sourceRetained > 0 ? { sourceRetained } : {}),
  };
}

class Planner {
  readonly done = new Set<string>();
  readonly failed = new Map<string, unknown>();
  /** Los commits de índice no cambian: los de una tanda sirven para la siguiente. */
  private readonly decoded = new Map<string, StorageObjectVersion>();
  /** Quedó contenido suelto por borrar que no cupo en la última tanda. */
  private more = false;
  /** Si se aprovecha cada tanda para limpiar lo que dejaron otros borrados. */
  sweep = true;
  constructor(
    private readonly host: DriveEraseHost,
    private readonly wanted: ReadonlySet<string>,
  ) {}

  /** TODAS las revisiones de cada objeto, no solo sus cabezas. */
  private async history(signal: AbortSignal): Promise<Map<string, StorageObjectVersion[]>> {
    const repository = this.host.repository,
      objects = new Map<string, StorageObjectVersion[]>();
    for (const room of repository.binding().rooms) {
      let cursor: string | null = null;
      do {
        const page = await repository.rawCatalogHistory(room, cursor, 100, signal);
        for (const found of page.entries) {
          const event = found.reference.event_id;
          let version = this.decoded.get(event);
          if (!version) {
            version = decodeStorageObject(found, repository.scope);
            this.decoded.set(event, version);
          }
          const list = objects.get(version.object_id);
          if (list) list.push(version);
          else objects.set(version.object_id, [version]);
        }
        cursor = page.next;
      } while (cursor !== null);
    }
    return objects;
  }

  /** La siguiente tanda que cabe en una petición, o `null` si no queda nada. */
  async next(nodes: Nodes, signal: AbortSignal): Promise<Batch | null> {
    const pending: { root: string; units: DriveEraseNode[][] }[] = [];
    let children: Map<string, string[]> | undefined;
    for (const root of this.wanted) {
      if (this.done.has(root) || this.failed.has(root)) continue;
      const heads = nodes.get(root) ?? [];
      if (deleted(heads)) {
        // Lo eliminó otro equipo, o una tanda anterior.
        this.done.add(root);
        continue;
      }
      try {
        pending.push({ root, units: this.units(nodes, (children ??= byParent(nodes)), heads) });
      } catch (error) {
        this.failed.set(root, error);
      }
    }
    if (pending.length === 0 && !this.more) return null;
    const tree = { nodes, children: (children ??= byParent(nodes)) },
      gallery = galleryFiles(tree),
      history = await this.history(signal),
      chosen: { root: string; units: Unit[] }[] = [],
      total = { commits: 0, records: 0, blobs: 0 };
    let full = false;
    for (const { root, units } of pending) {
      if (full) break;
      const own: Unit[] = [],
        before = { ...total },
        // Lo que ya se lleva otro elemento de esta tanda: la carpeta en la que está este.
        taken = itemsOf(chosen.flatMap((target) => target.units)),
        rest = units
          .map((items) => items.filter((node) => !taken.has(node.version.object_id)))
          .filter((items) => items.length > 0);
      // Y lo que se lleva este por sí mismo no es de la galería de ninguna foto suya.
      for (const node of units.flat()) taken.add(node.version.object_id);
      chosen.push({ root, units: own });
      try {
        for await (const result of settled(rest, (items) =>
          this.withGallery(tree, gallery, history, items, taken, signal),
        )) {
          signal.throwIfAborted();
          if (result.status === 'rejected') throw result.reason;
          if (!fits(total, sizeOf(result.value))) {
            full = true;
            break;
          }
          own.push(result.value);
        }
      } catch (error) {
        signal.throwIfAborted();
        // Algo de este elemento no se pudo leer: no se elimina nada de él, y los demás siguen.
        this.failed.set(root, error);
        chosen.pop();
        Object.assign(total, before);
      }
    }
    const units = chosen.flatMap((target) => target.units);
    if (units.length === 0 && !this.more) return null;
    this.more = false;
    const objects = itemsOf(units),
      swept = this.sweep
        ? await this.leftovers(tree, gallery, history, objects, total, signal)
        : { units: [], bodies: [] },
      own = units.flatMap((unit) => unit.bodies),
      used = await this.used(
        nodes,
        history,
        new Set([...objects, ...itemsOf(swept.units)]),
        own,
        signal,
      ),
      all = [...units, ...swept.units],
      bodies = [...own.filter((body) => !used.has(body.object)), ...swept.bodies];
    if (all.length === 0 && bodies.length === 0) return null;
    return {
      objects,
      roots: chosen.map((target) => target.root).filter((root) => objects.has(root)),
      swept: swept.units.length + swept.bodies.length > 0,
      erasure: {
        objects: [...all.flatMap((unit) => unit.items.map(tombstone)), ...bodies.map(emptied)],
        contents: [...all, ...bodies].flatMap((part) => part.contents),
        source: all.flatMap((unit) => unit.items.flatMap(imported)),
      },
    };
  }

  /**
   * Lo que se lleva un elemento de la papelera, de abajo arriba: así, si algo se corta, la
   * carpeta sigue en la papelera con lo que falte y basta con volver a eliminarla.
   */
  private units(
    nodes: Nodes,
    children: ReadonlyMap<string, readonly string[]>,
    heads: readonly DriveEraseNode[],
  ): DriveEraseNode[][] {
    const refuse = this.host.refuse,
      units: DriveEraseNode[][] = [],
      seen = new Set<string>();
    const only = (object: string): DriveEraseNode | null => {
      const list = nodes.get(object) ?? [];
      if (deleted(list) || seen.has(object)) return null;
      // Con revisiones en conflicto no se sabe qué es: puede estar vivo en otro sitio.
      if (list.length !== 1) throw refuse('conflict');
      if (list[0]!.item.is_root) throw refuse('immutable_root');
      seen.add(object);
      return list[0]!;
    };
    const under = (node: DriveEraseNode): DriveEraseNode[] =>
      (children.get(node.item.source_kind + '\0' + node.item.source_id) ?? []).flatMap(
        (object) => only(object) ?? [],
      );
    const visit = (node: DriveEraseNode): void => {
      if (node.item.source_kind === 'folder') {
        for (const child of under(node)) visit(child);
        units.push([node]);
        return;
      }
      const versions = under(node);
      // Un fichero y sus versiones, en la misma petición siempre que quepan con sus contenidos.
      if ((versions.length + 1) * (purposes.length + 1) <= maxErasureCommits)
        units.push([node, ...versions]);
      else units.push(...versions.map((version) => [version]), [node]);
    };
    if (heads.length === 0) throw refuse('not_found');
    const root = only(heads[0]!.version.object_id);
    if (!root || root.version.commit.state !== 'trash' || root.item.deleted_at === null)
      throw refuse('not_found');
    visit(root);
    return units;
  }

  private async entry(
    version: StorageObjectVersion,
    item: DriveSummary,
    signal: AbortSignal,
  ): Promise<DriveEntry> {
    const pointer = version.commit.content;
    if (pointer?.kind !== 'record') return invalid();
    const record = await this.host.repository.readRecord(
      pointer.reference,
      version.object_id,
      'content',
      signal,
    );
    if (record.revision_id !== pointer.revision_id) return invalid();
    const data = await entry(record.payload, item);
    data.raw?.fill(0);
    return data;
  }

  /** Todo lo que ocupa un contenido, en todas sus revisiones. */
  private async contents(body: Body, signal: AbortSignal): Promise<StorageErasable[]> {
    const found: StorageErasable[] = [];
    for (const { object_id, commit } of body.versions) {
      if (!commit.content) continue;
      if (commit.content.kind !== 'file') return invalid();
      try {
        found.push(await this.host.repository.erasable(object_id, commit.content, signal));
      } catch (error) {
        // Un contenido que ya no está en el servidor no tiene nada que borrar.
        if (!missingRecord(error)) throw error;
      }
    }
    return found;
  }

  /** Todo lo que ocupan unos elementos y sus contenidos. */
  private async read(
    history: History,
    items: readonly DriveEraseNode[],
    signal: AbortSignal,
  ): Promise<Unit> {
    const unit: Unit = { items, contents: [], bodies: [] };
    for (const { item, version } of items) {
      for (const { object_id, commit } of history.get(version.object_id) ?? []) {
        signal.throwIfAborted();
        if (commit.content)
          unit.contents.push(
            await this.host.repository.erasable(object_id, commit.content, signal),
          );
      }
      for (const purpose of purposes) {
        const object = await driveObject(item.source_kind + '_' + purpose, item.source_id),
          body = { object, versions: history.get(object) ?? [] };
        if (left(body.versions))
          unit.bodies.push({ ...body, contents: await this.contents(body, signal) });
      }
    }
    return unit;
  }

  /** Un fichero de la galería y sus versiones. Con revisiones en conflicto, no se sabe qué es. */
  private async galleryFile(
    { nodes, children }: Tree,
    history: History,
    object: string,
    signal: AbortSignal,
  ): Promise<Unit> {
    const heads = [nodes.get(object) ?? []];
    for (const { item } of heads[0]!)
      for (const version of children.get('file\0' + item.source_id) ?? [])
        if (!deleted(nodes.get(version) ?? [])) heads.push(nodes.get(version) ?? []);
    const items = heads.flatMap((list) => known(list) ?? []);
    if (items.length !== heads.length) throw this.host.refuse('conflict');
    return this.read(history, items, signal);
  }

  /**
   * Lo que ocupan unos elementos y, de cada foto, su miniatura y su ficha: en la misma
   * petición. La que no se pueda leer, o no quepa con ella, se queda para la limpieza.
   */
  private async withGallery(
    tree: Tree,
    gallery: Gallery,
    history: History,
    items: readonly DriveEraseNode[],
    taken: ReadonlySet<string>,
    signal: AbortSignal,
  ): Promise<Unit> {
    const unit = await this.read(history, items, signal);
    for (const { item } of items) {
      if (item.source_kind !== 'file') continue;
      for (const object of gallery.get(item.source_id) ?? []) {
        if (taken.has(object)) continue;
        try {
          const file = await this.galleryFile(tree, history, object, signal);
          if (!fits(sizeOf(unit), sizeOf(file))) continue;
          unit.items = [...unit.items, ...file.items];
          unit.contents.push(...file.contents);
          unit.bodies.push(...file.bodies);
        } catch {
          signal.throwIfAborted();
        }
      }
    }
    return unit;
  }

  /**
   * Lo que dejaron otros borrados y aún cabe en esta tanda: la miniatura y la ficha de una
   * foto que ya no está, y los contenidos sueltos. Es limpieza: si algo de ello no se puede
   * leer, se queda, y lo que se pidió eliminar sigue adelante.
   */
  private async leftovers(
    tree: Tree,
    gallery: Gallery,
    history: History,
    doomed: ReadonlySet<string>,
    total: Size,
    signal: AbortSignal,
  ): Promise<{ units: Unit[]; bodies: Unit['bodies'] }> {
    const units: Unit[] = [],
      bodies: Unit['bodies'] = [],
      gone = new Set(doomed),
      before = { ...total },
      orphans: string[] = [];
    for (const [object, heads] of tree.nodes)
      if (doomed.has(object) || deleted(heads))
        for (const { item } of heads.slice(0, 1))
          if (item.source_kind === 'file')
            orphans.push(
              ...(gallery.get(item.source_id) ?? []).filter((found) => !doomed.has(found)),
            );
    try {
      for await (const result of settled(orphans, (object) =>
        this.galleryFile(tree, history, object, signal),
      )) {
        signal.throwIfAborted();
        if (result.status === 'rejected') continue;
        if (!fits(total, sizeOf(result.value))) {
          this.more = true;
          break;
        }
        units.push(result.value);
      }
      for (const object of itemsOf(units)) gone.add(object);
      const own = units.flatMap((unit) => unit.bodies),
        used = await this.used(tree.nodes, history, gone, own, signal);
      bodies.push(...own.filter((body) => !used.has(body.object)));
    } catch {
      signal.throwIfAborted();
      // No se sabe si otro usa lo de alguna: ninguna.
      this.more = false;
      Object.assign(total, before);
      return { units: [], bodies: await this.loose(tree.nodes, history, doomed, total, signal) };
    }
    bodies.push(...(await this.loose(tree.nodes, history, gone, total, signal)));
    return { units, bodies };
  }

  /**
   * Los contenidos que quedaron de algo eliminado antes y que ya no usa nadie: los guardaba
   * una copia que se elimina ahora, o una subida que llegó tarde. Es limpieza: si algo de
   * ellos no se puede leer, se quedan, y lo que se pidió eliminar sigue adelante.
   */
  private async loose(
    nodes: Nodes,
    history: History,
    doomed: ReadonlySet<string>,
    total: Size,
    signal: AbortSignal,
  ): Promise<Unit['bodies']> {
    const found: Unit['bodies'] = [];
    try {
      const candidates: Body[] = [];
      for (const [object, versions] of history) {
        const row = json(storageJSONBytes(versions[0]!.commit.metadata, 8 << 10));
        if (row.kind !== driveBodyKind || !left(versions)) continue;
        const kind = text(row, 'source_kind'),
          id = text(row, 'source_id');
        if (
          deleted(nodes.get(await driveObject(kind, id)) ?? []) &&
          object === (await driveObject(kind + '_' + text(row, 'purpose'), id))
        )
          candidates.push({ object, versions });
      }
      const used = await this.used(nodes, history, doomed, candidates, signal);
      for (const body of candidates) {
        if (used.has(body.object)) continue;
        const contents = await this.contents(body, signal),
          size = {
            commits: 1,
            records: count(contents, 'records'),
            blobs: count(contents, 'blobs'),
          };
        if (!fits(total, size)) {
          this.more = true;
          break;
        }
        found.push({ ...body, contents });
      }
    } catch {
      signal.throwIfAborted();
    }
    return found;
  }

  /**
   * De `bodies`, los que cita alguna revisión de algo que no se elimina ahora. Basta con
   * leer las entradas del mismo tamaño y con la misma suma, o sin ella. Si una no se puede
   * leer, no se sabe si lo usa: se lanza el error y no se borra nada.
   */
  private async used(
    nodes: Nodes,
    history: History,
    doomed: ReadonlySet<string>,
    bodies: readonly Body[],
    signal: AbortSignal,
  ): Promise<Set<string>> {
    const sums = new Map<number, Set<string>>(),
      used = new Set<string>();
    for (const { versions } of bodies)
      for (const { commit } of versions) {
        if (!commit.content) continue;
        const row = json(storageJSONBytes(commit.metadata, 8 << 10));
        if (row.kind !== driveBodyKind || !hash(row.sha256) || typeof row.size_bytes !== 'number')
          return invalid();
        sums.set(row.size_bytes, (sums.get(row.size_bytes) ?? new Set()).add(row.sha256));
      }
    if (sums.size === 0) return used;
    const suspects: StorageObjectVersion[] = [];
    for (const [object, versions] of history) {
      if (doomed.has(object) || deleted(nodes.get(object) ?? [])) continue;
      for (const version of versions) {
        if (!version.commit.content) continue;
        const row = json(storageJSONBytes(version.commit.metadata, 8 << 10));
        if (row.kind === driveBodyKind || row.kind === driveMigrationKind) continue;
        // Algo que esta versión no conoce puede citar un fichero: ante la duda, no.
        if (row.kind !== driveItemKind) return invalid();
        if (!binary(text(row, 'source_kind'))) continue;
        const candidates = sums.get(typeof row.size_bytes === 'number' ? row.size_bytes : 0),
          sum = text(row, 'checksum');
        if (candidates && (sum === '' || candidates.has(sum))) suspects.push(version);
      }
    }
    for await (const result of settled(suspects, async (version) =>
      this.entry(version, await summary(version), signal),
    )) {
      if (result.status === 'rejected') throw result.reason;
      if (result.value.binary) used.add(result.value.binary.object_id);
    }
    return used;
  }
}

function itemsOf(units: readonly Unit[]): Set<string> {
  return new Set(units.flatMap((unit) => unit.items.map((node) => node.version.object_id)));
}

/** Las cabezas de un objeto: las revisiones que no son padre de ninguna otra. */
function tips(versions: readonly StorageObjectVersion[]): StorageObjectVersion[] {
  const parents = new Set(
    versions.flatMap(({ commit }) => (commit.parents ?? []).map((parent) => parent.event_id)),
  );
  return versions.filter((version) => !parents.has(version.reference.event_id));
}
/** Si a un contenido le queda algo: no lo hay, o ya está eliminado, si no. */
function left(versions: readonly StorageObjectVersion[]): boolean {
  return tips(versions).some((version) => version.commit.state !== 'deleted');
}

interface Size {
  commits: number;
  records: number;
  blobs: number;
}
/** Si cabe en la petición, lo suma. Lo primero cabe siempre: lo que sobre va en otras. */
function fits(total: Size, size: Size): boolean {
  const next = {
    commits: total.commits + size.commits,
    records: total.records + size.records,
    blobs: total.blobs + size.blobs,
  };
  if (
    total.commits > 0 &&
    (next.commits > maxErasureCommits ||
      next.records > maxErasureParts ||
      next.blobs > maxErasureParts)
  )
    return false;
  Object.assign(total, next);
  return true;
}
function sizeOf({ items, contents, bodies }: Unit): Size {
  const all = [...contents, ...bodies.flatMap((body) => body.contents)];
  return {
    commits: items.length + bodies.length,
    records: count(all, 'records'),
    blobs: count(all, 'blobs'),
  };
}
function count(contents: readonly StorageErasable[], part: 'records' | 'blobs'): number {
  return contents.reduce((total, content) => total + content[part].length, 0);
}

/** De qué cuelga cada fichero, carpeta y versión. Con varias cabezas, de todas ellas. */
function byParent(nodes: Nodes): Map<string, string[]> {
  const result = new Map<string, string[]>();
  for (const [object, heads] of nodes)
    for (const { item } of heads) {
      if (item.is_root || !['file', 'folder', 'version'].includes(item.source_kind)) continue;
      const key = (item.source_kind === 'version' ? 'file' : 'folder') + '\0' + item.parent_id,
        list = result.get(key);
      if (list) list.push(object);
      else result.set(key, [object]);
    }
  return result;
}

/**
 * La miniatura y la ficha de cada foto, por el id de la foto: los ficheros que están
 * exactamente en su carpeta de la galería y se llaman exactamente como ella. Nada de
 * buscar por parecido: un fichero de la persona con ese nombre en otra carpeta no lo es.
 * Dos dispositivos pudieron crear a la vez la misma carpeta, así que valen las dos.
 */
function galleryFiles({ nodes, children }: Tree): Gallery {
  const found = new Map<string, string[]>(),
    inside = (parent: string, kind: 'file' | 'folder') =>
      (children.get('folder\0' + parent) ?? []).flatMap((object) => {
        const item = known(nodes.get(object))?.item;
        return item?.source_kind === kind ? [{ object, item }] : [];
      }),
    enter = (parents: readonly string[], name: string) =>
      parents.flatMap((parent) =>
        inside(parent, 'folder').flatMap(({ item }) =>
          item.name === name ? [item.source_id] : [],
        ),
      ),
    root = [...nodes.values()].flatMap((heads) => {
      const item = known(heads)?.item;
      return item?.is_root ? [item.source_id] : [];
    }),
    folder = photoGallery.path.reduce(enter, root);
  for (const [name, extension] of Object.entries(photoGallery.files))
    for (const parent of enter(folder, name))
      for (const { object, item } of inside(parent, 'file')) {
        if (!item.name.endsWith(extension)) continue;
        const photo = item.name.slice(0, -extension.length),
          list = found.get(photo);
        if (list) list.push(object);
        else found.set(photo, [object]);
      }
  return found;
}

/**
 * Lo mínimo que saben leer también las apps ya publicadas: qué elemento era. Sin nombre,
 * sin carpeta y sin la suma de lo eliminado.
 */
function tombstone({ item, version }: DriveEraseNode) {
  return {
    object: version.object_id,
    parents: [version.reference],
    metadata: JSON.stringify({
      kind: driveItemKind,
      source_kind: item.source_kind,
      source_id: item.source_id,
      raw_sha256: emptySum,
    }),
  };
}
/** Lo mismo para el contenido de un elemento: de quién era. */
function emptied({ object, versions }: Body) {
  const row = json(storageJSONBytes(versions[0]!.commit.metadata, 8 << 10));
  return {
    object,
    parents: tips(versions).map((version) => version.reference),
    metadata: JSON.stringify({
      kind: driveBodyKind,
      source_kind: text(row, 'source_kind'),
      source_id: text(row, 'source_id'),
      purpose: text(row, 'purpose'),
      sha256: emptySum,
    }),
  };
}

/** Lo importado sigue también en la copia que el servidor congeló, con el mismo id. */
function imported({ item }: DriveEraseNode): StorageErasureSource[] {
  const kind = item.source_kind;
  return item.epoch !== '' && (binary(kind) || kind === 'folder')
    ? [{ kind, id: item.source_id }]
    : [];
}
