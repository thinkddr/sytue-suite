/* SPDX-License-Identifier: Apache-2.0 */
/**
 * Drive sobre la bóveda post-cuántica (ADR 0086), compartido por las apps web que
 * lo usan: la propia Drive y las que guardan ficheros en el Drive de la persona
 * (Photos sube ahí sus originales). Aparte de `./vault` para que las demás apps de
 * la bóveda no carguen el motor de Drive.
 *
 * Antes vivía en `apps/drive/src/client/private-drive.ts`; Drive lo reexporta tal
 * cual. Lo nuevo es `importar: false`: una app que solo CONSUME el Drive de la
 * bóveda nunca importa ni congela la fuente del servidor. Abre el repositorio solo
 * si la bóveda ya tiene el recibo de la migración (`initialize`, que no lee nada
 * en claro); si no, `PrivateDriveError('not_ready')` y la migración la hace Drive.
 *
 * `openConsumerPrivateDrive` y los ayudantes de carpetas y nombres de abajo son lo
 * que comparten esas apps consumidoras (Photos y la ofimática): abrir la bóveda
 * solo si existe, encontrar o crear su carpeta en la raíz y no pisar un nombre.
 */
import type { DriveClient } from '@sytue/api-clients';
import {
  MatrixSecurityError,
  PrivateDriveError,
  PrivateDriveRepository,
  type StorageFileSink,
  type StorageRepository,
} from '../matrix/index.js';
import {
  fitDriveName as fitPrivateDriveName,
  freeDriveName as freePrivateDriveName,
} from '../matrix/private-drive-codec.js';
import { fusionEnCurso } from './failure-code.js';
import { PqVault, PqVaultError, type PqVaultOpenOptions } from './pq-vault.js';

/**
 * Una subida que sigue en el diario de la bóveda tras reanudar: el nombre del fichero
 * (vacío si su entrada no se pudo leer), su tamaño en bytes (si se pudo leer) y si la
 * paró una fusión de la organización, que no es un fallo y se dice sin rojo. El nombre
 * no lleva la carpeta: con el tamaño, la app no toma por la misma dos subidas que solo
 * se llaman igual.
 */
export interface SubidaPendiente {
  readonly nombre: string;
  readonly tamano?: number;
  readonly fusion: boolean;
}

/** One private presenter per opened post-quantum vault; never rebound to another owner. */
export interface PrivateDriveSession {
  readonly client: { readonly isClosed: boolean };
  readonly vault?: PqVault;
  readonly storage: StorageRepository;
  readonly repository: PrivateDriveRepository;
  readonly signal: AbortSignal;
  readonly events: EventTarget;
  /**
   * A retained upload needs attention: something other than a merge in progress stopped
   * it. Provider messages stay out of notices; file names go in `pendientes`.
   */
  uploadFailed: boolean;
  /**
   * Lo que la última reanudación dejó en el diario, con su nombre y su porqué. Antes
   * `resumeUploads` devolvía lo que no terminó y nadie lo miraba: `uploadFailed` quedaba
   * en falso y la app no decía nada de lo que seguía esperando. Sigue en el diario: se
   * reanuda otra vez al volver a abrir Drive o con «Reintentar».
   */
  pendientes: readonly SubidaPendiente[];
  resume: () => Promise<void>;
}

interface Entry {
  value: PrivateDriveSession;
  ready: boolean;
  started: boolean;
}

export interface PrivateDriveVaultHost {
  prepare: (vault: PqVault, signal: AbortSignal) => Promise<void>;
  /**
   * Reanuda lo que hay en el diario. Devuelve esa reanudación (sin lanzar: lo que quede
   * lo dice la sesión), o nada si ya estaba lanzada o la bóveda no está lista.
   */
  activate: (vault: PqVault) => Promise<void> | undefined;
  close: (vault: PqVault) => Promise<void>;
}

/** Lo que el puente usa del cliente de Drive: bloques cifrados y el estado de la fuente. */
export type PrivateDriveSource = Pick<
  DriveClient,
  | 'readCipherBlob'
  | 'putCipherBlob'
  | 'privateStorageState'
  | 'beginPrivateStorageMigration'
  | 'privateStorageSourcePage'
  | 'openPrivateStorageSource'
>;

export function createPrivateDriveGate(options: {
  actor: string;
  tenant?: string | undefined;
  /** Lazy: SSR never touches window, fetch or the browser store. */
  source: () => PrivateDriveSource;
  /**
   * `true` (Drive): importa la fuente del servidor a la bóveda si aún no lo está.
   * `false` (las apps que solo consumen el Drive): nunca la importa ni la congela;
   * sin recibo en la bóveda, `PrivateDriveError('not_ready')`.
   */
  importar?: boolean | undefined;
  /** Estado de la fuente ya leído por quien abre (evita duplicar `GET .../migration`). */
  initialState?: Awaited<ReturnType<PrivateDriveSource['privateStorageState']>> | undefined;
}) {
  const owner = Object.freeze({ actor: options.actor, tenant: options.tenant });
  const newSource = options.source;
  const importar = options.importar ?? true;
  const entries = new Map<PqVault, Entry>();

  const current = (vault: PqVault): PrivateDriveSession => {
    const entry = entries.get(vault);
    if (!entry?.ready || vault.isClosed || entry.value.signal.aborted)
      throw new MatrixSecurityError('device');
    return entry.value;
  };

  const host: PrivateDriveVaultHost = {
    prepare: async (vault, signal) => {
      const scope = vault.scope;
      if (
        scope.subject !== owner.actor ||
        (owner.tenant !== undefined && scope.tenant !== owner.tenant) ||
        scope.product !== 'drive'
      )
        throw new MatrixSecurityError('identity');
      signal.throwIfAborted();
      const source = newSource();
      const boundScope = Object.freeze({
        tenant: scope.tenant,
        subject: owner.actor,
        product: 'drive' as const,
      });
      const storage = vault.storage({
        read: (id, child) => source.readCipherBlob(boundScope, id, child),
        write: (id, bytes, child) => source.putCipherBlob(boundScope, id, bytes, child),
      });
      if (
        storage.scope.subject !== owner.actor ||
        storage.scope.tenant !== scope.tenant ||
        storage.scope.product !== 'drive'
      )
        throw new MatrixSecurityError('identity');
      const repository = new PrivateDriveRepository(storage, () =>
        value.events.dispatchEvent(new Event('displaced')),
      );
      const value: PrivateDriveSession = {
        client: vault,
        vault,
        storage,
        repository,
        signal,
        events: new EventTarget(),
        uploadFailed: false,
        pendientes: [],
        resume: async () => {
          signal.throwIfAborted();
          if (vault.isClosed || entries.get(vault)?.value !== value)
            throw new MatrixSecurityError('device');
          try {
            const { failed } = await repository.resumeUploads(signal);
            value.pendientes = failed.map(({ name, size, error }) => ({
              nombre: name ?? '',
              ...(size === undefined ? {} : { tamano: size }),
              fusion: fusionEnCurso(error),
            }));
            value.uploadFailed = value.pendientes.some((p) => !p.fusion);
          } catch (error) {
            // Reanudar entero no pudo ni empezar: lo que había sigue en el diario. Una
            // fusión no es un fallo; cualquier otra cosa, sí.
            if (!fusionEnCurso(error)) value.uploadFailed = true;
            throw error;
          } finally {
            if (!signal.aborted && !vault.isClosed && entries.get(vault)?.value === value)
              value.events.dispatchEvent(new Event('change'));
          }
        },
      };
      const previous = entries.get(vault);
      if (previous) {
        entries.delete(vault);
        await previous.value.repository.close();
        signal.throwIfAborted();
      }
      const entry: Entry = { value, ready: false, started: false };
      entries.set(vault, entry);
      try {
        if (importar) {
          // Aprovechamos la marca ya leída en `GET /keys` al abrir la bóveda para no
          // repetir esa petición; si no venía (pruebas / mocks antiguos), se lee en vivo.
          const initialCopy =
            typeof vault.initialCopyMarker === 'function' ? vault.initialCopyMarker() : undefined;
          const marker =
            initialCopy !== undefined
              ? initialCopy
              : await vault.copyMarker(signal).catch((error: unknown) => {
                  if (
                    error instanceof PqVaultError &&
                    (error.reason === 'unavailable' || error.reason === 'merging')
                  )
                    return null;
                  throw error;
                });
          if (marker?.active) throw new PqVaultError('copy');
          signal.throwIfAborted();
          // migrate prepares the vault before it can read the retained source.
          await repository.migrate(source, signal);
        } else {
          // Solo el estado (sin contenido): la bóveda abre si ya tiene su recibo.
          const state =
            options.initialState &&
            options.initialState.scope.tenant === boundScope.tenant &&
            options.initialState.scope.subject === boundScope.subject &&
            options.initialState.scope.product === boundScope.product
              ? options.initialState
              : await source.privateStorageState(boundScope, signal);
          await repository.initialize(state, signal);
        }
        signal.throwIfAborted();
        if (entries.get(vault) !== entry || vault.isClosed) throw new MatrixSecurityError('device');
        entry.ready = true;
        // Con el recibo ya leído, una marca caducada no dice nada: se retira.
        if (importar)
          void vault
            .clearStaleCopy(
              signal,
              typeof vault.initialCopyMarker === 'function' ? vault.initialCopyMarker() : undefined,
            )
            .catch(() => {});
      } catch (error) {
        if (entries.get(vault) === entry) entries.delete(vault);
        await repository.close();
        throw error;
      }
    },
    activate: (vault) => {
      const entry = entries.get(vault);
      if (!entry?.ready || entry.started) return undefined;
      entry.started = true;
      // Replays run after the verified presenter can mount; closing drains them.
      return current(vault)
        .resume()
        .catch(() => {});
    },
    close: async (vault) => {
      const entry = entries.get(vault);
      entries.delete(vault);
      await entry?.value.repository.close();
    },
  };

  return { host, current };
}

/** Cada cuánto pasa lo descifrado a un `Blob`, que el navegador puede tener en el disco. */
const blobPartBytes = 8 << 20;
/**
 * Junta un fichero de Drive descifrado, con el tamaño que dice su fila: solo sale tras el
 * compromiso autenticado completo, y lo que quedó en memoria se borra al terminar, salga
 * bien o mal. `run` hace la descarga con el sumidero que recibe. Va pasando a trozos de
 * `Blob`: con todo en memoria, un vídeo grande no se podía descargar desde la web.
 */
export async function collectPrivateDriveFile(options: {
  size: unknown;
  maximum: number;
  type: string;
  run: (sink: StorageFileSink) => Promise<unknown>;
  check?: (() => void) | undefined;
  progress?: ((bytes: number) => void) | undefined;
}): Promise<Blob> {
  const { size, maximum } = options;
  if (typeof size !== 'number' || !Number.isSafeInteger(size) || size < 0 || size > maximum)
    throw new MatrixSecurityError('unsupported');
  const chunks: Uint8Array<ArrayBuffer>[] = [];
  const parts: Blob[] = [];
  let bytes = 0,
    held = 0,
    committed = false;
  const clear = () => {
    for (const chunk of chunks) chunk.fill(0);
    chunks.length = held = 0;
  };
  const flush = () => {
    if (chunks.length) parts.push(new Blob(chunks));
    clear();
  };
  try {
    const sink: StorageFileSink = {
      write: (chunk) => {
        options.check?.();
        if (bytes + chunk.byteLength > size) throw new MatrixSecurityError('unsupported');
        bytes += chunk.byteLength;
        chunks.push(chunk.slice());
        held += chunk.byteLength;
        if (held >= blobPartBytes) flush();
        options.progress?.(bytes);
        return Promise.resolve();
      },
      commit: () => {
        if (bytes !== size) throw new MatrixSecurityError('reference');
        committed = true;
        return Promise.resolve();
      },
      abort: () => {
        clear();
        parts.length = 0;
        return Promise.resolve();
      },
    };
    await options.run(sink);
    options.check?.();
    if (!committed) throw new MatrixSecurityError('reference');
    flush();
    return new Blob(parts, { type: options.type });
  } finally {
    clear();
  }
}

/**
 * Por qué una app consumidora no pudo usar el Drive de la bóveda: `signin`, volver a
 * entrar para desbloquearlo; `pending`, Drive aún no ha terminado de pasar a la
 * bóveda (o no la tiene); `merging`, una fusión tiene cerrada la organización y no
 * deja escribir (no se guardó nada y basta con esperar: se dice sin tono de error,
 * con `vault.releaseMerging`, como la puerta); `failed`, cualquier otra cosa.
 */
export type ConsumerPrivateDriveFailure = 'signin' | 'pending' | 'merging' | 'failed';

export function consumerPrivateDriveFailure(error: unknown): ConsumerPrivateDriveFailure {
  // Con la app ya abierta, subir o guardar choca con la valla de la fusión (el 503
  // `private_storage_admission_closed` de cualquier escritura en la bóveda), y también
  // abrir, si la bóveda escribe su clave de firma. Antes caía en `failed` y cada app
  // lo enseñaba como su fallo propio, en rojo. Lo reconoce la misma pieza que la puerta.
  if (fusionEnCurso(error)) return 'merging';
  if (error instanceof PqVaultError) {
    if (error.reason === 'signin') return 'signin';
    if (error.reason === 'missing') return 'pending';
  }
  if (error instanceof PrivateDriveError && error.reason === 'not_ready') return 'pending';
  return 'failed';
}

const motivos = {
  signin: 'entrar',
  pending: 'pendiente',
  merging: 'fusion',
  failed: 'fallo',
} as const satisfies Record<ConsumerPrivateDriveFailure, string>;

/** `consumerPrivateDriveFailure` con los nombres que usan las apps. */
export type MotivoDeDrive = (typeof motivos)[ConsumerPrivateDriveFailure];
export const motivoDeDrive = (error: unknown): MotivoDeDrive =>
  motivos[consumerPrivateDriveFailure(error)];

/**
 * El diario de Drive de este dispositivo, visto desde una app que consume el Drive: lo
 * que la última reanudación dejó sin subir y por qué (`pendientes`, `uploadFailed`),
 * el evento `change` de cada reanudación y cómo volver a reanudarlo. Es la misma sesión
 * de la puerta de Drive, así que los valores están siempre al día.
 */
export type DiarioDeDrive = Pick<
  PrivateDriveSession,
  'pendientes' | 'uploadFailed' | 'events' | 'resume'
>;

/** El Drive de la bóveda abierto por una app consumidora. `close` lo suelta todo. */
export interface ConsumerPrivateDrive {
  readonly repository: PrivateDriveRepository;
  readonly signal: AbortSignal;
  /**
   * Abrir el Drive reanuda lo que otra app (o Drive) dejó en el diario del dispositivo.
   * Antes lo hacía en silencio: Photos y la ofimática no decían nada de lo que seguía
   * sin subir, y solo Drive lo enseñaba. Ahora la app lo lee aquí y lo dice con la
   * misma franja que Drive (`FranjaDelDiario` de `@sytue/shell/vault`).
   */
  readonly diario: DiarioDeDrive;
  /** Termina cuando acaba la reanudación que se lanzó al abrir, salga como salga. */
  readonly reanudado: Promise<void>;
  close: () => Promise<void>;
}

/** Opciones para abrir el Drive de la bóveda desde una app consumidora. */
export interface OpenConsumerPrivateDriveOptions {
  actor: string;
  tenant?: string | undefined;
  /** Las rutas del BFF de la app para la bóveda de `drive`. */
  basePath: string;
  source: () => PrivateDriveSource;
  signal?: AbortSignal | undefined;
  /**
   * Si reanudar al abrir las subidas pendientes del diario de Drive en este dispositivo.
   * Por defecto `true` (Mail, Photos, la ofimática). Con `false` (solo lectura, como la
   * actividad reciente de la portada), no toca el diario ni escribe nada en la bóveda, y
   * `reanudado` llega ya resuelta.
   */
  reanudar?: boolean | undefined;
  /** Sustituible en pruebas. */
  open?: ((options: PqVaultOpenOptions) => Promise<PqVault>) | undefined;
  /** Estado de la fuente ya leído (p. ej. por `driveEnBoveda`), evita una 2.ª petición. */
  initialState?: Awaited<ReturnType<PrivateDriveSource['privateStorageState']>> | undefined;
}

/**
 * Abre el Drive de la bóveda para una app que solo lo CONSUME: la bóveda solo si
 * ya existe (`existing`: nunca se crea, se vacía ni se vuelve a sellar desde aquí)
 * y el repositorio solo con el recibo de la migración (`importar: false`). Lanza lo
 * que haya que contar (`consumerPrivateDriveFailure`).
 */
export async function openConsumerPrivateDrive(
  options: OpenConsumerPrivateDriveOptions,
): Promise<ConsumerPrivateDrive> {
  const open = options.open ?? ((o: PqVaultOpenOptions) => PqVault.open(o));
  const vault = await open({
    actor: options.actor,
    tenant: options.tenant,
    product: 'drive',
    basePath: options.basePath,
    signal: options.signal,
    existing: true,
  });
  const life = new AbortController();
  const gate = createPrivateDriveGate({
    actor: options.actor,
    tenant: options.tenant,
    source: options.source,
    importar: false,
    initialState: options.initialState,
  });
  const close = async () => {
    life.abort();
    try {
      await gate.host.close(vault);
    } finally {
      vault.close();
      await vault.closeAndDrain();
    }
  };
  try {
    if (vault.scope.product !== 'drive') throw new PqVaultError('identity');
    const signals: AbortSignal[] = [life.signal];
    if (vault.signal) signals.push(vault.signal);
    if (options.signal) signals.push(options.signal);
    const signal = signals.length === 1 ? life.signal : AbortSignal.any(signals);
    await gate.host.prepare(vault, signal);
    // Lo que quedó a medias de otra sesión (en el diario de la bóveda) se reanuda, y lo
    // que no termine queda en `diario` para que la app lo diga. Con `reanudar: false`
    // (solo lectura) no se reanuda nada ni se toca el diario.
    const reanudado =
      options.reanudar === false
        ? Promise.resolve()
        : (gate.host.activate(vault) ?? Promise.resolve());
    const sesion = gate.current(vault);
    return { repository: sesion.repository, signal, diario: sesion, reanudado, close };
  } catch (error) {
    await close().catch(() => {});
    throw error;
  }
}

interface SharedConsumerEntry {
  readonly key: string;
  readonly identity: string;
  readonly opener: Promise<ConsumerPrivateDrive>;
  readonly reanudadoEnApertura: boolean;
  drive: ConsumerPrivateDrive | null;
  closed: boolean;
  evicting: Promise<void> | null;
}

function normalizeSharedBase(basePath: string): string {
  if (!basePath || basePath === '/') return '';
  let end = basePath.length;
  while (end > 0 && basePath.charCodeAt(end - 1) === 47) end--;
  return basePath.slice(0, end);
}

function sharedIdentityKey(actor: string, tenant: string | undefined): string {
  return JSON.stringify([actor, tenant ?? '']);
}

function sharedConsumerKey(actor: string, tenant: string | undefined, basePath: string): string {
  return JSON.stringify([actor, tenant ?? '', normalizeSharedBase(basePath)]);
}

function abortError(signal: AbortSignal): Error {
  return signal.reason instanceof Error ? signal.reason : new DOMException('Aborted', 'AbortError');
}

async function waitWithSignal<T>(promise: Promise<T>, signal?: AbortSignal): Promise<T> {
  if (!signal) return promise;
  if (signal.aborted) throw abortError(signal);
  let onAbort: (() => void) | undefined;
  const aborted = new Promise<never>((_resolve, reject) => {
    onAbort = () => reject(abortError(signal));
    signal.addEventListener('abort', onAbort, { once: true });
  });
  try {
    return await Promise.race([promise, aborted]);
  } finally {
    if (onAbort) signal.removeEventListener('abort', onAbort);
  }
}

/**
 * Pool de sesión para el Drive de la bóveda en apps consumidoras (ADR 0095),
 * indexado por `(actor, tenant, basePath)`:
 *
 * - Agrupa aperturas concurrentes en la misma pestaña para no arrancar varios
 *   workers `pqc-wasm` ni repetir el viaje al puente `id.<dominio>/e2e/bridge`.
 * - Mantiene vivo el repositorio abierto entre acciones repetidas («Guardar en
 *   Drive», abrir/firmar PDFs) devolviendo un préstamo ligero cuyo `close()`
 *   aborta solo ese préstamo.
 * - Expulsa y cierra automáticamente cualquier entrada si la bóveda se cierra o
 *   falla, si cambia la identidad `(actor, tenant)` o al cerrar sesión (`closeAll`).
 */
export class SharedConsumerPrivateDrive {
  private readonly entries = new Map<string, SharedConsumerEntry>();
  private readonly openImpl: (
    options: OpenConsumerPrivateDriveOptions,
  ) => Promise<ConsumerPrivateDrive>;

  constructor(
    openImpl: (
      options: OpenConsumerPrivateDriveOptions,
    ) => Promise<ConsumerPrivateDrive> = openConsumerPrivateDrive,
  ) {
    this.openImpl = openImpl;
  }

  get size(): number {
    return this.entries.size;
  }

  async open(options: OpenConsumerPrivateDriveOptions): Promise<ConsumerPrivateDrive> {
    options.signal?.throwIfAborted();
    const identity = sharedIdentityKey(options.actor, options.tenant);
    const key = sharedConsumerKey(options.actor, options.tenant, options.basePath);

    // Aislamiento estricto por identidad: si cambia la cuenta en la misma pestaña,
    // se cierran y vacían de inmediato las bóvedas de la anterior.
    for (const existing of this.entries.values()) {
      if (existing.identity !== identity) void this.evict(existing);
    }

    for (let attempt = 0; attempt < 2; attempt++) {
      let entry = this.entries.get(key);
      if (entry && (entry.closed || entry.drive?.signal.aborted)) {
        await this.evict(entry);
        entry = undefined;
      }
      // Ya estaba abierta por una acción anterior: su reanudación del diario ya pasó.
      const reutilizada = !!entry?.drive;
      if (!entry) {
        const created: SharedConsumerEntry = {
          key,
          identity,
          opener: undefined as unknown as Promise<ConsumerPrivateDrive>,
          reanudadoEnApertura: options.reanudar !== false,
          drive: null,
          closed: false,
          evicting: null,
        };
        const opener = this.openImpl({
          actor: options.actor,
          tenant: options.tenant,
          basePath: options.basePath,
          source: options.source,
          ...(options.reanudar === undefined ? {} : { reanudar: options.reanudar }),
          ...(options.initialState === undefined ? {} : { initialState: options.initialState }),
          open: options.open,
        }).then(
          async (drive) => {
            if (created.closed || this.entries.get(key) !== created || drive.signal.aborted) {
              await drive.close().catch(() => {});
              throw new PqVaultError('closed');
            }
            created.drive = drive;
            drive.signal.addEventListener(
              'abort',
              () => {
                void this.evict(created);
              },
              { once: true },
            );
            return drive;
          },
          (error: unknown) => {
            created.closed = true;
            if (this.entries.get(key) === created) this.entries.delete(key);
            throw error;
          },
        );
        // Evita rechazos sin capturar si el llamante abortó antes de que la apertura fallara.
        void opener.catch(() => {});
        (created as { opener: Promise<ConsumerPrivateDrive> }).opener = opener;
        this.entries.set(key, created);
        entry = created;
      }

      const shared = await waitWithSignal(entry.opener, options.signal);
      if (entry.closed || shared.signal.aborted || this.entries.get(key) !== entry) {
        await this.evict(entry);
        if (attempt === 0) continue;
        throw new PqVaultError('closed');
      }

      const lease = new AbortController();
      const signals: AbortSignal[] = [lease.signal, shared.signal];
      if (options.signal) signals.push(options.signal);
      return {
        repository: shared.repository,
        signal: AbortSignal.any(signals),
        diario: shared.diario,
        // Quien abre el Drive cuenta con que lo que quedó en el diario se reanude (y va
        // delante de lo suyo en la cola de escrituras). Con la bóveda ya abierta no hay
        // apertura que lo haga: sin esto, lo que chocó con una fusión no volvía a
        // intentarse hasta recargar la página. Con `reanudar: false` no se toca el diario.
        reanudado:
          options.reanudar === false
            ? Promise.resolve()
            : reutilizada || !entry.reanudadoEnApertura
              ? shared.diario.resume().catch(() => {})
              : shared.reanudado,
        close: () => {
          lease.abort();
          return Promise.resolve();
        },
      };
    }
    throw new PqVaultError('closed');
  }

  private evict(entry: SharedConsumerEntry): Promise<void> {
    if (entry.evicting) return entry.evicting;
    if (this.entries.get(entry.key) === entry) this.entries.delete(entry.key);
    entry.closed = true;
    const readyDrive = entry.drive;
    entry.drive = null;
    let resolveDone!: () => void;
    // Se asigna antes de invocar `close()` porque `close()` dispara `signal` de forma
    // síncrona y su listener volvería a llamar a `evict` antes de salir del IIFE.
    const task = new Promise<void>((resolve) => {
      resolveDone = resolve;
    });
    entry.evicting = task;
    void (async () => {
      try {
        const drive = readyDrive ?? (await entry.opener.catch(() => null));
        if (drive) await drive.close().catch(() => {});
      } finally {
        resolveDone();
      }
    })();
    return task;
  }

  async closeAll(): Promise<void> {
    const all = [...this.entries.values()];
    this.entries.clear();
    for (const entry of all) entry.closed = true;
    await Promise.all(all.map((entry) => this.evict(entry)));
  }
}

const sharedConsumerPrivateDrives = new SharedConsumerPrivateDrive();

/** Abre (o reutiliza) el Drive de la bóveda compartido en la sesión de la página. */
export function openSharedConsumerPrivateDrive(
  options: OpenConsumerPrivateDriveOptions,
): Promise<ConsumerPrivateDrive> {
  return sharedConsumerPrivateDrives.open(options);
}

/** Cierra todas las sesiones compartidas de Drive consumidor y borra sus claves de memoria. */
export function closeSharedConsumerPrivateDrives(): Promise<void> {
  return sharedConsumerPrivateDrives.closeAll();
}

export { fitPrivateDriveName, freePrivateDriveName };

/** Lo que los ayudantes de carpetas usan del repositorio. */
export type PrivateDriveFolders = Pick<
  PrivateDriveRepository,
  'root' | 'children' | 'createFolder'
>;

const field = (row: Record<string, unknown>, key: string): string => {
  const value = row[key];
  return typeof value === 'string' ? value : '';
};

/** Todos los hijos de una carpeta (las carpetas vienen en cada página: sin repetir). */
export async function privateDriveFolderEntries(
  repository: Pick<PrivateDriveRepository, 'children'>,
  id: string,
  signal?: AbortSignal,
): Promise<{ folders: Record<string, unknown>[]; files: Record<string, unknown>[] }> {
  const folders = new Map<string, Record<string, unknown>>();
  const files: Record<string, unknown>[] = [];
  let cursor = '';
  do {
    const page = await repository.children(id, cursor, signal);
    for (const f of page.folders) folders.set(field(f, 'id'), f);
    files.push(...page.files);
    cursor = page.next_cursor;
  } while (cursor);
  return { folders: [...folders.values()], files };
}

/** La carpeta `name` de la raíz: su id, o `null` si no está y no se pide crearla. */
export async function privateDriveRootFolder(
  repository: PrivateDriveFolders,
  name: string,
  create: boolean,
  signal?: AbortSignal,
): Promise<string | null> {
  const root = field(await repository.root(signal), 'id');
  const { folders } = await privateDriveFolderEntries(repository, root, signal);
  const found = folders.find((f) => field(f, 'name') === name);
  if (found) return field(found, 'id');
  if (!create) return null;
  return field(await repository.createFolder(root, name, signal), 'id');
}

/**
 * La carpeta de los adjuntos que otra app guarda en el Drive de la bóveda (Mail, Rooms): la
 * misma que con el Drive del servidor, fija y sin traducir, para que la misma persona no
 * acabe con una carpeta por idioma.
 */
export const CARPETA_ADJUNTOS = 'Attachments';

/**
 * Guarda un adjunto en `CARPETA_ADJUNTOS` (creándola si falta), sin pisar nada: con el
 * mismo nombre que otro, «factura (2).pdf». Devuelve el nombre con que quedó, que hay que
 * decir: es el que la persona va a buscar.
 */
export async function guardarAdjuntoPrivado(
  repository: PrivateDriveFolders & Pick<PrivateDriveRepository, 'upload'>,
  datos: Blob,
  nombre: string,
  tipo: string,
  signal: AbortSignal,
): Promise<string> {
  const carpeta = await privateDriveRootFolder(repository, CARPETA_ADJUNTOS, true, signal);
  if (!carpeta) throw new Error('attachments_folder');
  const { folders, files } = await privateDriveFolderEntries(repository, carpeta, signal);
  const libre = freePrivateDriveName(
    nombre.trim() || 'adjunto',
    new Set([...folders, ...files].map((f) => field(f, 'name'))),
  );
  const fila = await repository.upload(
    carpeta,
    libre,
    tipo || datos.type || 'application/octet-stream',
    datos,
    signal,
  );
  return field(fila, 'name') || libre;
}
