/* SPDX-License-Identifier: Apache-2.0 */
/** Device-owned Drive uploads: captured source, pinned revisions and authenticated completion. */
import { isStorageText, legacySourceCursor, maxLegacySourceBytes } from '@sytue/config/matrix';
import {
  storageJSONBytes,
  encodeStorageJSON,
  storageScope,
  storageReference,
  storageIdentifier,
  type StorageObjectVersion,
  type StoragePublicationTarget,
} from './storage.js';
import { storageStagedFile, type StorageStagedFile } from './storage-staged-files.js';
import { fields, digest, invalid, maxStorageFileBytes } from './storage-file-codec.js';
import {
  parseSummary,
  driveItemKind,
  driveName,
  driveObject,
  verifyProjection,
  patchDriveJSON,
  bodyPointer,
  fileView,
  json,
  type DriveSummary,
} from './private-drive-codec.js';
import {
  saveDriveWriteIntent,
  publishDriveEntry,
  publishDriveBody,
  decodeDriveBodyWork,
  driveIntentBase,
  type DriveWriteIntent,
  type DriveEntryHost,
  type DriveIntentHost,
} from './private-drive-metadata.js';
export interface DriveUploadRequest {
  folder: string;
  name: string;
  content_type: string;
  size_bytes: number;
}
export interface DriveUploadHost extends DriveIntentHost {
  destination: (
    request: DriveUploadRequest,
    signal: AbortSignal,
  ) => Promise<StorageObjectVersion | undefined>;
  validate: (
    item: DriveSummary,
    base: DriveWriteIntent['base'],
    revision: string,
    signal: AbortSignal,
  ) => Promise<void>;
  refresh: (signal: AbortSignal) => Promise<void>;
  /** Lanza si, tras `refresh`, otro equipo eliminó el fichero o la carpeta donde iba. */
  settled: (id: string) => Promise<void>;
  /** Si lo que iba a cambiar, o la carpeta donde iba, está eliminado del todo. */
  purged: (item: DriveSummary, known: boolean) => Promise<boolean>;
  /** Dónde puede ir lo que esperaba si su carpeta ya no está o su nombre lo tiene otro. */
  room: (request: DriveUploadRequest, id: string) => Promise<DriveUploadRequest>;
}
interface UploadIntent extends DriveWriteIntent {
  v: 1;
  operation: 'upload';
  input: string;
  request: DriveUploadRequest;
  staged: StorageStagedFile;
}
const encoder = new TextEncoder(),
  equal = (a: unknown, b: unknown) => JSON.stringify(a) === JSON.stringify(b);
export function driveUploadRequest(input: unknown): DriveUploadRequest {
  const row = fields(input);
  legacySourceCursor({ kind: 'folder', id: row.folder });
  if (
    typeof row.name !== 'string' ||
    typeof row.content_type !== 'string' ||
    !Number.isSafeInteger(row.size_bytes) ||
    (row.size_bytes as number) < 0 ||
    (row.size_bytes as number) > maxStorageFileBytes
  )
    invalid();
  const type = row.content_type || 'application/octet-stream';
  if (!isStorageText(type, 1024) || /[\r\n\0]/.test(type)) invalid();
  return {
    folder: row.folder as string,
    name: driveName(row.name),
    content_type: type,
    size_bytes: row.size_bytes as number,
  };
}
async function identity(host: DriveEntryHost, request: DriveUploadRequest) {
  const scope = host.repository.scope,
    prefix = 'drive_upload_' + (await digest(encoder.encode(JSON.stringify(scope)))) + '_',
    input = await digest(encoder.encode(JSON.stringify({ scope, request })));
  return { prefix, input, key: prefix + input };
}
function patch(
  request: DriveUploadRequest,
  sum: string,
  version: number,
  now: string,
  author: string,
) {
  return {
    size_bytes: request.size_bytes,
    content_type: request.content_type,
    checksum: sum,
    version,
    updated_at: now,
    author_sub: author,
  };
}
function fresh(request: DriveUploadRequest, sum: string, id: string, now: string, owner: string) {
  return encoder.encode(
    JSON.stringify({
      id,
      folder_id: request.folder,
      name: request.name,
      size_bytes: request.size_bytes,
      content_type: request.content_type,
      checksum: sum,
      version: 1,
      owner_sub: owner,
      created_at: now,
      updated_at: now,
    }),
  );
}
async function capture(
  host: DriveUploadHost,
  request: DriveUploadRequest,
  staged: StorageStagedFile,
  input: string,
  signal: AbortSignal,
): Promise<UploadIntent> {
  const repository = host.repository,
    base = await host.destination(request, signal),
    now = new Date().toISOString();
  let raw: Uint8Array<ArrayBuffer> | undefined;
  try {
    let item: DriveSummary;
    if (base) {
      const old = await host.read(base, signal);
      try {
        if (old.item.version < 1 || old.item.version >= 0x7fffffff) invalid();
        raw = patchDriveJSON(
          old.raw,
          patch(request, staged.sha256, old.item.version + 1, now, repository.scope.subject),
        );
        item = {
          ...old.item,
          seed: false,
          size_bytes: request.size_bytes,
          content_type: request.content_type,
          checksum: staged.sha256,
          version: old.item.version + 1,
          updated_at: now,
          raw_sha256: await digest(raw),
        };
      } finally {
        old.raw.fill(0);
      }
    } else {
      const id = crypto.randomUUID();
      raw = fresh(request, staged.sha256, id, now, repository.scope.subject);
      item = parseSummary({
        kind: driveItemKind,
        source_kind: 'file',
        source_id: id,
        parent_id: request.folder,
        name: request.name,
        size_bytes: request.size_bytes,
        content_type: request.content_type,
        checksum: staged.sha256,
        version: 1,
        updated_at: now,
        raw_sha256: await digest(raw),
      });
    }
    return {
      v: 1,
      operation: 'upload',
      scope: { ...repository.scope },
      input,
      request: { ...request },
      staged,
      target: repository.publicationTarget(),
      revision: crypto.randomUUID(),
      item,
      raw: encodeStorageJSON(raw),
      ...(base ? { base: base.reference } : {}),
    };
  } finally {
    raw?.fill(0);
  }
}
async function decode(
  bytes: Uint8Array<ArrayBuffer>,
  host: DriveUploadHost,
  request: DriveUploadRequest,
  input: string,
  signal: AbortSignal,
  late = false,
): Promise<UploadIntent> {
  if (bytes.length > 256 << 10) invalid();
  const value = fields(
      JSON.parse(new TextDecoder('utf-8', { fatal: true }).decode(bytes)) as unknown,
    ),
    scope = storageScope(value.scope),
    item = parseSummary(value.item),
    staged = storageStagedFile(value.staged, host.repository.scope);
  if (
    value.v !== 1 ||
    value.operation !== 'upload' ||
    value.input !== input ||
    !equal(value.request, request) ||
    !equal(scope, host.repository.scope) ||
    !storageIdentifier(value.revision) ||
    item.source_kind !== 'file' ||
    item.parent_id !== request.folder ||
    item.name !== request.name ||
    item.content_type !== request.content_type ||
    item.size_bytes !== request.size_bytes ||
    item.checksum !== staged.sha256 ||
    item.size_bytes !== staged.size_bytes ||
    item.seed ||
    item.is_root ||
    item.deleted_at !== null
  )
    invalid();
  const intent: UploadIntent = {
    v: 1,
    operation: 'upload',
    scope,
    input,
    request: { ...request },
    staged,
    target: host.repository.publicationTarget(value.target as StoragePublicationTarget),
    revision: value.revision,
    item,
    raw: value.raw as string,
    ...(value.base != null ? { base: storageReference(value.base) } : {}),
  };
  const raw = storageJSONBytes(value.raw, maxLegacySourceBytes);
  let expected: Uint8Array<ArrayBuffer> | undefined;
  try {
    if (intent.base) {
      const old = await host.read(
        await host.repository.object(
          intent.base,
          await driveObject('file', item.source_id),
          signal,
        ),
        signal,
      );
      try {
        if (
          old.item.version < 1 ||
          old.item.version >= 0x7fffffff ||
          item.version !== old.item.version + 1 ||
          item.epoch !== old.item.epoch ||
          item.baseline_sha256 !== old.item.baseline_sha256 ||
          old.item.parent_id !== request.folder ||
          old.item.name !== request.name ||
          old.item.deleted_at !== null
        )
          invalid();
        expected = patchDriveJSON(
          old.raw,
          patch(request, staged.sha256, item.version, item.updated_at, scope.subject),
        );
      } finally {
        old.raw.fill(0);
      }
    } else {
      if (item.epoch !== '' || item.baseline_sha256 !== '' || item.version !== 1) invalid();
      expected = fresh(request, staged.sha256, item.source_id, item.updated_at, scope.subject);
    }
    if (encodeStorageJSON(expected) !== value.raw) invalid();
    await verifyProjection(item, 'live', raw);
    if (value.metadata != null) intent.metadata = decodeDriveBodyWork(value.metadata);
    if (value.binary_work != null) intent.binary_work = decodeDriveBodyWork(value.binary_work);
    if (value.binary != null) {
      intent.binary = await bodyPointer(value.binary, item, 'binary');
      if (
        intent.binary.origin ||
        !intent.binary_work?.catalog ||
        !equal(intent.binary.reference, intent.binary_work.catalog)
      )
        invalid();
    }
    if (value.content != null) intent.content = storageReference(value.content);
    if (value.catalog != null) intent.catalog = storageReference(value.catalog);
    if (
      (intent.content && !intent.binary) ||
      (intent.catalog && !intent.content) ||
      (raw.length <= 16 << 10 && intent.metadata) ||
      (raw.length > 16 << 10 && intent.content && !intent.metadata?.catalog)
    )
      invalid();
    // Lo que se retoma sobre una versión que otro ya cambió se publica junto a la suya, y
    // la escritura las une (`private-drive-forks.ts`): ni se pisa ni se queda para siempre.
    if (!late || !intent.base) await host.validate(item, intent.base, intent.revision, signal);
    return intent;
  } finally {
    raw.fill(0);
    expected?.fill(0);
  }
}
async function finish(
  host: DriveUploadHost,
  key: string,
  intent: UploadIntent,
  signal: AbortSignal,
): Promise<Record<string, unknown>> {
  const repository = host.repository,
    { journal } = repository.writeContext(),
    stager = repository.stagedFiles();
  const source = intent.binary_work?.file ? undefined : await stager.open(intent.staged, signal);
  const binary = await publishDriveBody(
    host,
    journal,
    key,
    intent,
    'binary',
    intent.item.size_bytes,
    source,
    signal,
  );
  if (intent.binary && !equal(intent.binary, binary)) invalid();
  intent.binary = binary;
  await saveDriveWriteIntent(journal, key, intent, signal);
  await publishDriveEntry(host, journal, key, intent, signal);
  await stager.discard(intent.staged, signal);
  await journal.delete(key);
  const raw = storageJSONBytes(intent.raw, maxLegacySourceBytes);
  try {
    return fileView(json(raw), intent.item.source_id);
  } finally {
    raw.fill(0);
  }
}
/** Olvida una subida a medias: lo que lleva cifrado, su copia y su entrada del diario. */
async function forget(
  host: DriveUploadHost,
  key: string,
  value: Record<string, unknown>,
  signal: AbortSignal,
): Promise<void> {
  const repository = host.repository;
  await repository
    .uploads(repository.publicationTarget(value.target as StoragePublicationTarget))
    .forget('drive_binary_body_' + String(value.revision));
  await repository.stagedFiles().discard(storageStagedFile(value.staged, repository.scope), signal);
  await repository.writeContext().journal.delete(key);
}
/**
 * La subida igual que quedó a medias, si vale para la que la persona pide ahora: el mismo
 * contenido y sobre lo que hay. Si no, se olvida y se sube lo que acaba de elegir. (Antes un
 * fichero cambiado que pesaba lo mismo no se podía volver a subir nunca.)
 */
async function retained(
  host: DriveUploadHost,
  key: string,
  staged: StorageStagedFile,
  signal: AbortSignal,
): Promise<Uint8Array<ArrayBuffer> | null> {
  const bytes = await host.repository.writeContext().journal.read(key);
  if (bytes === null) return null;
  let kept = false;
  try {
    const { value, item, base, revision } = driveIntentBase(bytes),
      before = storageStagedFile(value.staged, host.repository.scope);
    kept =
      before.sha256 === staged.sha256 &&
      before.size_bytes === staged.size_bytes &&
      !(await host.superseded(item, base, revision));
    if (!kept) await forget(host, key, value, signal);
    return kept ? bytes : null;
  } finally {
    if (!kept) bytes.fill(0);
  }
}
/**
 * Lo que ya está ahí, si es byte a byte lo que se sube: repetir una subida cuya respuesta
 * se perdió, o volver a soltar la misma carpeta, no deja una versión nueva idéntica.
 */
async function unchanged(
  host: DriveUploadHost,
  request: DriveUploadRequest,
  staged: StorageStagedFile,
  signal: AbortSignal,
): Promise<Record<string, unknown> | undefined> {
  const base = await host.destination(request, signal);
  if (!base) return undefined;
  const old = await host.read(base, signal);
  try {
    return old.item.checksum === staged.sha256 &&
      old.item.size_bytes === request.size_bytes &&
      old.item.content_type === request.content_type
      ? fileView(json(old.raw), old.item.source_id)
      : undefined;
  } finally {
    old.raw.fill(0);
  }
}
export async function uploadDriveFile(
  host: DriveUploadHost,
  request: DriveUploadRequest,
  source: Blob,
  signal: AbortSignal,
): Promise<Record<string, unknown>> {
  const repository = host.repository,
    { journal } = repository.writeContext(),
    { input, key } = await identity(host, request),
    stager = repository.stagedFiles();
  // Capture independently on explicit retry: retained keys must never encrypt a changed original.
  const staged = await stager.capture(source, signal);
  let kept = false;
  try {
    let bytes = await retained(host, key, staged, signal);
    if (bytes === null) {
      const same = await unchanged(host, request, staged, signal);
      if (same) return same;
      const intent = await capture(host, request, staged, input, signal);
      kept = true;
      await saveDriveWriteIntent(journal, key, intent, signal);
      bytes = encoder.encode(JSON.stringify(intent));
    }
    let intent: UploadIntent;
    try {
      intent = await decode(bytes, host, request, input, signal);
    } finally {
      bytes.fill(0);
    }
    return await finish(host, key, intent, signal);
  } finally {
    if (!kept) await stager.discard(staged, signal);
  }
}
/**
 * Olvida una subida que la persona canceló: su copia cifrada y su entrada del diario, para
 * que la próxima reanudación no la termine por su cuenta. Lo último que se publica de un
 * fichero es su entrada, así que antes de eso nadie lo ve; si `publicada` dice que llegó a
 * publicarse justo antes de parar, ya está subido: se termina y se devuelve su fila.
 */
export async function discardDriveUpload(
  host: DriveUploadHost,
  request: DriveUploadRequest,
  publicada: (item: DriveSummary, revision: string) => Promise<boolean>,
  signal: AbortSignal,
): Promise<Record<string, unknown> | undefined> {
  const { journal } = host.repository.writeContext(),
    { input, key } = await identity(host, request),
    bytes = await journal.read(key);
  if (bytes === null) return undefined;
  try {
    const value = fields(
        JSON.parse(new TextDecoder('utf-8', { fatal: true }).decode(bytes)) as unknown,
      ),
      item = parseSummary(value.item);
    if (value.input !== input || !storageIdentifier(value.revision)) invalid();
    if (await publicada(item, value.revision))
      return await finish(host, key, await decode(bytes, host, request, input, signal), signal);
    await forget(host, key, value, signal);
    return undefined;
  } finally {
    bytes.fill(0);
  }
}
/**
 * ¿Guarda el diario de este dispositivo la intención de ESTA subida (misma carpeta,
 * nombre, tipo y tamaño, que es su identidad)? Solo mira la clave, sin descifrar nada.
 *
 * Es lo que deja a la app saber si una subida que chocó con una fusión quedó a cargo
 * del diario: si está, la termina cualquier reanudación (la de Drive, la de una app
 * que consume el Drive o la de otra pestaña), y la app no debe volver a subirla con su
 * fichero, que la reanudación ya habría publicado y saldría como una versión de más.
 * Una entrada solo sale del diario cuando se publicó (`finish`).
 */
export async function driveUploadRetained(
  host: DriveEntryHost,
  request: DriveUploadRequest,
): Promise<boolean> {
  const { journal } = host.repository.writeContext(),
    { key } = await identity(host, request);
  return (await journal.listIDs(1, key)).includes(key);
}
/** Lo que esperaba era para algo que en otro equipo se eliminó del todo. */
export class DriveUploadPurged extends Error {
  readonly reason = 'not_found';
  constructor() {
    super('drive_upload_purged');
    this.name = 'DriveUploadPurged';
  }
}
/** Lo mismo que esperaba, con otra carpeta u otro nombre; lo ya cifrado sigue valiendo. */
async function moved(
  host: DriveUploadHost,
  id: string,
  value: Record<string, unknown>,
  item: DriveSummary,
  request: DriveUploadRequest,
  signal: AbortSignal,
): Promise<Uint8Array<ArrayBuffer>> {
  const { journal } = host.repository.writeContext(),
    { input, key } = await identity(host, request);
  if ((await journal.listIDs(1, key)).includes(key)) invalid();
  const raw = fresh(
    request,
    item.checksum,
    item.source_id,
    item.updated_at,
    host.repository.scope.subject,
  );
  try {
    // Lo de la entrada sería con el nombre de antes: se publica de nuevo, con otra revisión
    // si pudo llegar a salir algo. El contenido, que no lleva el nombre, se aprovecha.
    const rest = { ...value };
    for (const key of ['content', 'catalog', 'metadata']) delete rest[key];
    const bytes = encoder.encode(
      JSON.stringify({
        ...rest,
        input,
        request,
        revision: value.binary == null ? value.revision : crypto.randomUUID(),
        item: {
          ...item,
          parent_id: request.folder,
          name: request.name,
          raw_sha256: await digest(raw),
        },
        raw: encodeStorageJSON(raw),
      }),
    );
    signal.throwIfAborted();
    await journal.write(key, bytes);
    await journal.delete(id);
    return bytes;
  } finally {
    raw.fill(0);
  }
}
/**
 * Lo que sigue en el diario tras reanudar: su clave, el nombre y el tamaño del fichero
 * si la entrada se pudo leer (para que la app diga QUÉ espera; nunca el mensaje del
 * proveedor) y el porqué. El tamaño es para que la app no confunda dos subidas con el
 * mismo nombre: el nombre no lleva la carpeta. La entrada se queda en el diario:
 * reanudar no borra nada que no haya terminado.
 */
export type DriveUploadPending = { id: string; name?: string; size?: number; error: unknown };
export async function resumeDriveUploads(
  host: DriveUploadHost,
  signal: AbortSignal,
): Promise<{ completed: Record<string, unknown>[]; failed: DriveUploadPending[] }> {
  const { journal } = host.repository.writeContext(),
    prefix =
      'drive_upload_' + (await digest(encoder.encode(JSON.stringify(host.repository.scope)))) + '_',
    ids = await journal.listIDs(10000, prefix),
    completed: Record<string, unknown>[] = [],
    failed: DriveUploadPending[] = [];
  for (const id of ids) {
    signal.throwIfAborted();
    let bytes = await journal.read(id);
    if (bytes === null) continue;
    let leida: { name: string; size: number } | undefined;
    try {
      const { value, item, base, revision } = driveIntentBase(bytes);
      let request = driveUploadRequest(value.request),
        { key, input } = await identity(host, request);
      leida = { name: request.name, size: request.size_bytes };
      if (id !== key) invalid();
      const known = base !== undefined;
      if (await host.purged(item, known)) {
        // Eliminado del todo en otro equipo: no se va a poder terminar. Se dice una vez.
        await forget(host, id, value, signal);
        throw new DriveUploadPurged();
      }
      if (!known && (await host.superseded(item, base, revision))) {
        // Llegó a subirse, no se supo, y después se cambió: ya está donde tiene que estar.
        await forget(host, id, value, signal);
        continue;
      }
      const place = known ? request : await host.room(request, item.source_id);
      if (place.folder !== request.folder || place.name !== request.name) {
        bytes.fill(0);
        bytes = await moved(host, id, value, item, place, signal);
        request = place;
        ({ key, input } = await identity(host, request));
      }
      const intent = await decode(bytes, host, request, input, signal, true);
      const row = await finish(host, key, intent, signal);
      await host.refresh(signal);
      await host.settled(intent.item.source_id);
      completed.push(row);
    } catch (error) {
      signal.throwIfAborted();
      failed.push({ id, ...leida, error });
    } finally {
      bytes?.fill(0);
    }
  }
  return { completed, failed };
}
