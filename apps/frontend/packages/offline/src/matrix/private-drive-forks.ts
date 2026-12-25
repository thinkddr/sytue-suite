/* SPDX-License-Identifier: Apache-2.0 */
/**
 * Dos cambios a la vez sobre lo mismo (dos equipos, o uno que retoma tarde lo que dejó a
 * medias) dejan un objeto con dos cabezas. El servidor no puede evitarlo: solo ve registros
 * cifrados. Antes eso era `conflict` y no se podía abrir ni la carpeta, ni Recientes, ni la
 * Papelera, y nada lo deshacía.
 *
 * Ahora se enseña una y, en cuanto hay red, se publica una revisión que las une a todas sin
 * tirar nada: cada campo vale lo que diga quien lo cambió (el último, si fueron varios); lo
 * que alguien dejó fuera de la papelera se queda fuera; y si las dos traían contenido, manda
 * el más nuevo y el otro queda en «Versiones anteriores». Gemelo de `apps/nucleo/drive/forks.go`.
 */
import { encodeStorageJSON, type StorageObjectVersion } from './storage.js';
import type { MatrixReference } from './types.js';
import { digest } from './storage-file-codec.js';
import {
  compareDriveTime,
  driveRow,
  patchDriveJSON,
  sameDriveValue,
  summarizeDriveRow,
  summary,
  type DriveSourceKind,
  type DriveSummary,
} from './private-drive-codec.js';
import {
  publishDriveEntry,
  type DriveEntryHost,
  type DriveMetadataRead,
} from './private-drive-metadata.js';

export interface DriveHead {
  item: DriveSummary;
  version: StorageObjectVersion;
}
/** Lo que se cambia desde Drive; el resto de filas solo las escribe la importación. */
const joined: readonly DriveSourceKind[] = ['file', 'folder', 'favorite'];
/**
 * El tope de padres de una revisión. Con más cabezas se unen las más antiguas, y en la
 * siguiente escritura las que queden.
 */
const maxHeads = 16,
  maxAncestors = 256;
/** Van juntos: describen un contenido, y salen todos de la misma cabeza. */
const content = ['size_bytes', 'content_type', 'checksum', 'version', 'author_sub'],
  owned = new Set(['id', 'deleted_at', 'updated_at', ...content]);
const encoder = new TextEncoder(),
  id = (ref: MatrixReference) => ref.room_id + '\0' + ref.event_id;
/** El orden no puede depender del dispositivo: dos que unen lo mismo a la vez dicen lo mismo. */
const later = (a: DriveHead, b: DriveHead) =>
    compareDriveTime(a.item.updated_at, b.item.updated_at) ||
    (id(a.version.reference) < id(b.version.reference) ? -1 : 1),
  newer = (a: DriveHead, b: DriveHead) => a.item.version - b.item.version || later(a, b);

export const driveForked = (heads: readonly DriveHead[]): boolean =>
  heads.length > 1 && joined.includes(heads[0]!.item.source_kind);

/** La que se enseña mientras no se unen: fuera de la papelera, y con el contenido más nuevo. */
export function driveShown(heads: readonly DriveHead[]): DriveHead {
  return heads.reduce((best, head) => {
    const alive = Number(head.item.deleted_at === null) - Number(best.item.deleted_at === null);
    return (alive || newer(head, best)) > 0 ? head : best;
  });
}

/** Todo lo que hay detrás de una cabeza, ella primero, de lo más cercano a lo más lejano. */
async function lineage(
  host: DriveEntryHost,
  head: DriveHead,
  signal: AbortSignal,
): Promise<DriveHead[]> {
  const found = [head],
    seen = new Set([id(head.version.reference)]);
  for (let at = 0; at < found.length; at++)
    for (const parent of found[at]!.version.commit.parents ?? []) {
      if (seen.has(id(parent)) || found.length >= maxAncestors) continue;
      seen.add(id(parent));
      const version = await host.repository.object(parent, head.version.object_id, signal);
      found.push({ item: await summary(version), version });
    }
  return found;
}

/**
 * Publica la unión de las cabezas de UN objeto, o de las más antiguas si no caben todas.
 * Quien llama tiene la cola del catálogo.
 */
export async function joinDriveFork(
  host: DriveEntryHost,
  forked: readonly DriveHead[],
  signal: AbortSignal,
): Promise<void> {
  const heads = [...forked].sort(later).slice(0, maxHeads),
    lines: DriveHead[][] = [];
  for (const head of heads) lines.push(await lineage(host, head, signal));
  const has = (line: DriveHead[], ref: MatrixReference) =>
      line.some((node) => id(node.version.reference) === id(ref)),
    base = lines[0]!.find((node) => lines.every((line) => has(line, node.version.reference))),
    winner = heads.reduce((best, head) => (newer(head, best) > 0 ? head : best)),
    main = lines[heads.indexOf(winner)]!;
  // Contenidos con un número que en la línea de la ganadora es otro: se les deja sitio.
  const lost = new Set<string>();
  if (winner.item.source_kind === 'file')
    for (const { item, version } of lines.flat())
      if (
        !has(main, version.reference) &&
        main.some((node) => node.item.version === item.version) &&
        !main.some((node) => node.item.checksum === item.checksum)
      )
        lost.add(item.version + '\0' + item.checksum);

  const reads: DriveMetadataRead[] = [];
  let before: DriveMetadataRead | undefined;
  try {
    for (const head of heads) reads.push(await host.read(head.version, signal));
    if (base) before = await host.read(base.version, signal);
    const chosen = reads[heads.indexOf(winner)]!,
      patch: Record<string, unknown> = {};
    if (before) {
      const old = driveRow(before.raw);
      // De la más antigua a la más nueva: si dos cambiaron lo mismo, queda la última.
      for (const read of reads) {
        const row = driveRow(read.raw);
        for (const key of new Set([...Object.keys(old), ...Object.keys(row)]))
          if (!owned.has(key) && !sameDriveValue(row[key], old[key])) patch[key] = row[key] ?? null;
      }
    }
    if (heads.some((head) => head.item.deleted_at === null)) patch.deleted_at = null;
    patch.updated_at = heads.at(-1)!.item.updated_at;
    if (lost.size)
      patch.version = Math.min(
        Math.max(...lines.flat().map((node) => node.item.version)) + lost.size + 1,
        0x7fffffff,
      );
    await publish(host, chosen, heads, patch, signal);
  } finally {
    before?.raw.fill(0);
    for (const read of reads) read.raw.fill(0);
  }
}

/**
 * Cambia de sitio algo que no lleva a «Mi unidad»: una carpeta metida dentro de otra en un
 * equipo mientras en otro se hacía al revés, o lo que se metió en una carpeta mientras otro
 * la eliminaba. Con ellas desaparecía todo lo que llevan dentro.
 */
export async function placeDriveNode(
  host: DriveEntryHost,
  node: DriveHead,
  { parent, name }: { parent?: string; name: string },
  signal: AbortSignal,
): Promise<void> {
  const read = await host.read(node.version, signal),
    field = node.item.source_kind === 'folder' ? 'parent_id' : 'folder_id';
  try {
    await publish(
      host,
      read,
      [node],
      { name, ...(parent === undefined ? {} : { [field]: parent }) },
      signal,
    );
  } finally {
    read.raw.fill(0);
  }
}
/** La última que se movió, para que dos equipos saquen la misma. */
export const driveLoopExit = (loop: readonly DriveHead[]): DriveHead =>
  loop.reduce((best, folder) => (later(folder, best) > 0 ? folder : best));

/** Una revisión con lo de `chosen` y esos cambios, y todas las cabezas por padres. */
async function publish(
  host: DriveEntryHost,
  chosen: DriveMetadataRead,
  heads: readonly DriveHead[],
  patch: Record<string, unknown>,
  signal: AbortSignal,
): Promise<void> {
  const current = driveRow(chosen.raw),
    changes = Object.entries(patch).filter(([key, value]) => !sameDriveValue(current[key], value)),
    parents = heads.map((head) => head.version.reference),
    { source_kind, source_id, epoch, baseline_sha256 } = chosen.item;
  // Dos copias iguales se unen tal cual: siguen siendo lo que eran.
  const raw = changes.length
    ? patchDriveJSON(chosen.raw, Object.fromEntries(changes))
    : chosen.raw.slice();
  try {
    const item: DriveSummary = changes.length
      ? {
          ...(await summarizeDriveRow(source_kind, source_id, epoch, raw)),
          seed: false,
          baseline_sha256,
        }
      : chosen.item;
    await publishDriveEntry(
      host,
      // Sin diario: todo sale de lo que se une, y repetirlo tras un corte da lo mismo.
      { write: async () => {} },
      '',
      {
        scope: { ...host.repository.scope },
        target: host.repository.publicationTarget(),
        // La misma en todos los dispositivos web que unan esto mismo.
        revision:
          'join_web_' +
          (await digest(
            encoder.encode([heads[0]!.version.object_id, ...parents.map(id)].join('\0')),
          )),
        parents,
        item,
        raw: encodeStorageJSON(raw),
        ...(chosen.entry.binary ? { binary: chosen.entry.binary } : {}),
      },
      signal,
    );
  } finally {
    raw.fill(0);
  }
}
