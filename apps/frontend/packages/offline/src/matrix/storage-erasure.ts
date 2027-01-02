/* SPDX-License-Identifier: Apache-2.0 */
/**
 * Borrado definitivo en una bóveda: qué se puede pedir borrar y cómo se pide.
 *
 * Aquí se destruyen datos, así que el tipo impide el error más caro: borrar un commit
 * de índice deja la bóveda entera sin abrir en todos los clientes, y el servidor no
 * puede distinguirlo de un registro de contenido. Por eso nadie pasa identificadores
 * sueltos: solo se borra un `StorageErasable`, y uno de esos solo sale de
 * `StorageRepository.erasable`, que lee cada registro y exige que sea contenido o
 * manifiesto.
 *
 * No sabe nada de Drive ni de Mail: qué objetos se eliminan y qué contenido usa otro lo
 * decide cada dominio.
 */
import type { MatrixReference } from './types.js';
import { StorageRecordError, type StorageRecord } from './storage.js';

/** Lo que cabe en una petición de borrado (contrato de `POST …/erase`). */
export const maxErasureCommits = 500;
export const maxErasureParts = 20_000;
/** Veces que se vuelve a intentar cuando otro cliente escribe entre la lectura y el borrado. */
export const erasureRetries = 3;
/** Contenidos que se leen a la vez: con la papelera llena, de uno en uno no acababa. */
const lanes = 8;

/** La versión de la bóveda leída ANTES de cargar el catálogo con el que se decide. */
export interface StorageErasureVersion {
  readonly version: number;
}

/** Lo que contesta el servidor tras un borrado definitivo. */
export interface StorageErasureResult extends StorageErasureVersion {
  /** Elementos de la copia congelada (`source`) que el servidor sigue conservando. */
  readonly sourceRetained?: number;
}

/** Un objeto que queda como eliminado: su commit `deleted` cuelga de estas cabezas. */
export interface StorageErasureTombstone {
  object: string;
  parents: MatrixReference[];
  /** Los metadatos mínimos del dominio: JSON sin nombres ni nada de lo eliminado. */
  metadata: string;
}

/** Un elemento que se importó de la copia que el servidor congeló (solo Drive). */
export interface StorageErasureSource {
  kind: string;
  id: string;
}

export interface StorageErasure {
  objects: readonly StorageErasureTombstone[];
  contents: readonly StorageErasable[];
  source?: readonly StorageErasureSource[];
}

export interface StorageErasureRequest {
  version: number;
  commits: { transaction: string; record: StorageRecord }[];
  records: string[];
  blobs: string[];
  source: StorageErasureSource[];
}

/** Lo que tiene que saber hacer el transporte. Sin esto (Matrix) no se borra nada. */
export interface StorageErasureTransport {
  version: (signal: AbortSignal) => Promise<number>;
  /** Los registros que ocupa uno ya leído: él y, si es grande, sus fragmentos. */
  parts: (reference: MatrixReference, record: StorageRecord) => Promise<MatrixReference[]>;
  /** O todo o nada. Devuelve la versión en la que queda la bóveda y lo retenido de `source`. */
  send: (request: StorageErasureRequest, signal: AbortSignal) => Promise<StorageErasureResult>;
  /** Olvida en este equipo registros que ya no están en el servidor. */
  forget: (events: readonly string[]) => Promise<void>;
}

/**
 * El contenido de una revisión: sus registros (nunca de índice), con la raíz la primera, y
 * sus trozos.
 */
export class StorageErasable {
  readonly #records: readonly string[];
  readonly #blobs: readonly string[];
  constructor(records: readonly string[], blobs: readonly string[]) {
    this.#records = Object.freeze([...records]);
    this.#blobs = Object.freeze([...blobs]);
  }
  get records(): readonly string[] {
    return this.#records;
  }
  get blobs(): readonly string[] {
    return this.#blobs;
  }
}

/** Otro cliente escribió en la bóveda entre la lectura y el borrado: no se tocó nada. */
export function erasureChanged(error: unknown): boolean {
  return error instanceof Error && (error as { reason?: unknown }).reason === 'changed';
}

/**
 * El servidor contestó que no tiene `POST …/erase` (404 o 405), o no dice en qué versión
 * está la bóveda: es anterior al borrado definitivo y no se tocó nada.
 */
export function erasureUnavailable(error: unknown): boolean {
  const { reason, check } = (error ?? {}) as { reason?: unknown; check?: unknown };
  return (
    reason === 'unavailable' &&
    typeof check === 'string' &&
    /^erase_(?:404|405|version)(?:_|$)/u.test(check)
  );
}

/** El registro ya no está en el servidor (no «no se pudo leer»). */
export function missingRecord(error: unknown): boolean {
  return error instanceof StorageRecordError && (error.check?.startsWith('get_404') ?? false);
}

/** Lo que hay en el servidor no es lo que se selló. No poder leerlo ahora no lo es. */
export function unreadableRecord(error: unknown): boolean {
  return error instanceof StorageRecordError && error.reason === 'invalid' && !error.check;
}

/** Lo mismo con cada uno, de `lanes` en `lanes` y en orden. */
export async function* settled<T, R>(
  list: readonly T[],
  run: (value: T) => Promise<R>,
): AsyncGenerator<PromiseSettledResult<R>> {
  for (let at = 0; at < list.length; at += lanes)
    yield* await Promise.allSettled(list.slice(at, at + lanes).map(run));
}

/**
 * Todo lo de `contents`, sin repetir. Las raíces van delante: si se parte en varias
 * peticiones, la primera deja ya todo sin poder abrirse y el resto son solo bytes.
 */
export function erasureParts(contents: readonly StorageErasable[]): {
  roots: number;
  records: string[];
  blobs: string[];
} {
  const roots = new Set(contents.flatMap((content) => content.records.slice(0, 1)));
  return {
    roots: roots.size,
    records: [...new Set([...roots, ...contents.flatMap((content) => content.records)])],
    blobs: [...new Set(contents.flatMap((content) => content.blobs))],
  };
}
