/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Sytue Drive — SDK al servicio Go propio (drive.sytue.eu, dev :8082).
 * API REST propia (JSON) para navegar/subir/descargar/compartir + endpoint
 * WebDAV (RFC 4918) para clientes de sincronizacion. Estado en PostgreSQL,
 * blobs en Object Storage S3. NO es Nextcloud: implementacion clean-room sobre
 * estandares abiertos. Autorizacion Bearer (JWT de Sytue ID).
 *
 * REST base:    /api/v1 — API POR ID/árbol (/folders/{id}/children, /files/{id});
 *               este SDK ofrece una fachada POR RUTA (list('/docs')) y resuelve
 *               ruta→ID caminando el árbol desde /folders/root.
 * WebDAV base:  /dav
 */
import {
  CipherBlobError,
  decodeCipherBlobReceipt,
  isCipherBlobID,
  encodeStorageScopeHeader,
  storageScopeHeader,
  maxCipherBlockBytes,
  type MatrixStorageScope,
  type CipherBlobReceipt,
  decodeLegacyMigrationState,
  decodeLegacySourcePage,
  isMigrationEpoch,
  legacySourceCursor,
  StorageMigrationError,
  type LegacyMigrationState,
  type LegacySourcePage,
  type LegacySourceCursor,
} from '@sytue/config/matrix';
// El recibo del cable es la plomería compartida de config/matrix: el SDK lo
// reexporta para quien consuma la superficie pública de api-clients.
export type { CipherBlobReceipt } from '@sytue/config/matrix';
import {
  HttpClient,
  HttpError,
  ResponseTooLargeError,
  exactResponseLength,
  type AuthProvider,
} from '../core/http.js';
export {
  driveQuotaFromResponse,
  hasCompleteExternalCapacity,
  type DriveQuota,
  type DriveQuotaResponse,
  type ExternalStorageCapacity,
} from './quota.js';

export const CIPHER_STORAGE_PRODUCTS = [
  'hub',
  'mail',
  'drive',
  'docs',
  'sheets',
  'slides',
  'pdf',
  'calendar',
  'contacts',
  'notes',
  'photos',
  'rooms',
  'cast',
  'erp',
  'bases',
] as const;

export type CipherStorageProduct = (typeof CIPHER_STORAGE_PRODUCTS)[number];

/** Maximum size of a single encrypted block accepted by `/cipher/blobs/{product}/{id}` (8 MiB). */
export const MAX_CIPHER_BLOB_BYTES = maxCipherBlockBytes;

export function isCipherStorageProduct(value: unknown): value is CipherStorageProduct {
  return (
    typeof value === 'string' && (CIPHER_STORAGE_PRODUCTS as readonly string[]).includes(value)
  );
}

export function isCipherBlobId(value: unknown): value is string {
  return typeof value === 'string' && /^[A-Z2-7]{26,64}$/.test(value);
}

export function isValidCipherBlobReceipt(
  value: unknown,
  expectedProduct: CipherStorageProduct,
  expectedId: string,
): value is CipherBlobReceipt {
  if (!value || typeof value !== 'object' || Array.isArray(value)) return false;
  const record = value as Record<string, unknown>;
  return (
    isCipherStorageProduct(expectedProduct) &&
    isCipherBlobId(expectedId) &&
    record.product === expectedProduct &&
    record.id === expectedId &&
    typeof record.size_bytes === 'number' &&
    Number.isSafeInteger(record.size_bytes) &&
    record.size_bytes >= 0 &&
    record.size_bytes <= MAX_CIPHER_BLOB_BYTES &&
    typeof record.sha256 === 'string' &&
    /^[0-9a-f]{64}$/.test(record.sha256)
  );
}

async function readBoundedBytes(res: Response, maxBytes: number): Promise<Uint8Array<ArrayBuffer>> {
  const advertised = res.headers.get('content-length')?.trim();
  const encoding = res.headers.get('content-encoding');
  if (
    (!encoding || encoding.toLowerCase() === 'identity') &&
    advertised &&
    /^\d+$/.test(advertised) &&
    Number(advertised) > maxBytes
  ) {
    await res.body?.cancel().catch(() => undefined);
    throw new ResponseTooLargeError(maxBytes);
  }
  if (!res.body) return new Uint8Array(0);
  const reader = res.body.getReader();
  const chunks: Uint8Array[] = [];
  let total = 0;
  try {
    for (;;) {
      const { done, value } = await reader.read();
      if (done) break;
      if (value.byteLength > maxBytes - total) {
        throw new ResponseTooLargeError(maxBytes);
      }
      total += value.byteLength;
      chunks.push(value);
    }
    const out = new Uint8Array(total);
    let offset = 0;
    for (const chunk of chunks) {
      out.set(chunk, offset);
      offset += chunk.byteLength;
    }
    return out;
  } catch (error) {
    await reader.cancel(error).catch(() => undefined);
    throw error;
  } finally {
    reader.releaseLock();
  }
}

export interface BffCipherBlobGateway {
  put: (
    product: CipherStorageProduct,
    id: string,
    ciphertext: Uint8Array<ArrayBuffer>,
    signal?: AbortSignal,
  ) => Promise<CipherBlobReceipt>;
  read: (
    product: CipherStorageProduct,
    id: string,
    signal?: AbortSignal,
  ) => Promise<Uint8Array<ArrayBuffer>>;
  get: (
    product: CipherStorageProduct,
    id: string,
    signal?: AbortSignal,
  ) => Promise<CipherBlobReceipt | null>;
  delete: (product: CipherStorageProduct, id: string, signal?: AbortSignal) => Promise<void>;
}

/**
 * Browser-side gateway against the surface's authenticated BFF (`/api/cipher-blobs`),
 * compatible with `@sytue/offline/matrix` `CipherBlobGateway`.
 */
export function createBffCipherBlobGateway(
  endpointBase = '/api/cipher-blobs',
  fetchImpl: typeof fetch = globalThis.fetch.bind(globalThis),
): BffCipherBlobGateway {
  const cleanBase = endpointBase.replace(/\/$/, '');
  const blobUrl = (product: CipherStorageProduct, id: string, suffix = ''): string => {
    if (!isCipherStorageProduct(product) || !isCipherBlobId(id)) {
      throw new RangeError('Invalid cipher blob product or identifier');
    }
    return `${cleanBase}/${encodeURIComponent(product)}/${encodeURIComponent(id)}${suffix}`;
  };
  return {
    put: async (product, id, ciphertext, signal) => {
      if (ciphertext.byteLength > MAX_CIPHER_BLOB_BYTES) {
        throw new RangeError('Cipher blob exceeds 8 MiB maximum');
      }
      const target = blobUrl(product, id);
      const res = await fetchImpl(target, {
        method: 'PUT',
        headers: {
          'content-type': 'application/octet-stream',
          accept: 'application/json',
        },
        body: ciphertext,
        credentials: 'same-origin',
        cache: 'no-store',
        ...(signal ? { signal } : {}),
      });
      if (!res.ok) throw new HttpError(res.status, res.statusText, target, await res.text());
      const receipt: unknown = await res.json();
      if (
        !isValidCipherBlobReceipt(receipt, product, id) ||
        receipt.size_bytes !== ciphertext.byteLength
      ) {
        throw new Error('Invalid cipher blob receipt');
      }
      return receipt;
    },
    read: async (product, id, signal) => {
      const target = blobUrl(product, id, '/content');
      const res = await fetchImpl(target, {
        method: 'GET',
        credentials: 'same-origin',
        cache: 'no-store',
        ...(signal ? { signal } : {}),
      });
      if (!res.ok) throw new HttpError(res.status, res.statusText, target, await res.text());
      return readBoundedBytes(res, MAX_CIPHER_BLOB_BYTES);
    },
    get: async (product, id, signal) => {
      const target = blobUrl(product, id);
      const res = await fetchImpl(target, {
        method: 'GET',
        headers: { accept: 'application/json' },
        credentials: 'same-origin',
        cache: 'no-store',
        ...(signal ? { signal } : {}),
      });
      if (res.status === 404) return null;
      if (!res.ok) throw new HttpError(res.status, res.statusText, target, await res.text());
      const receipt: unknown = await res.json();
      if (!isValidCipherBlobReceipt(receipt, product, id)) {
        throw new Error('Invalid cipher blob receipt');
      }
      return receipt;
    },
    delete: async (product, id, signal) => {
      const target = blobUrl(product, id);
      const res = await fetchImpl(target, {
        method: 'DELETE',
        credentials: 'same-origin',
        cache: 'no-store',
        ...(signal ? { signal } : {}),
      });
      if (!res.ok && res.status !== 404) {
        throw new HttpError(res.status, res.statusText, target, await res.text());
      }
    },
  };
}

export interface DriveOptions {
  /** URL base, p.ej. https://drive.sytue.eu */
  baseUrl: string;
  /** Bearer for native/server clients; omit only for the app's same-origin cookie BFF. */
  auth?: AuthProvider;
  fetchImpl?: typeof fetch | undefined;
}

/**
 * Etiqueta de sensibilidad de un fichero (snapshot del servicio). Solo lo que la
 * UI necesita para decidir ANTES de intentar algo: cómo se llama y si prohíbe
 * compartir fuera de la organización.
 */
export interface SensitivityLabel {
  name: string;
  /** true: el servicio rechaza (403) crear un enlace público para este fichero. */
  blocksExternalShare: boolean;
}

export interface DriveResource {
  /** Ruta absoluta dentro del Drive del usuario/tenant (p.ej. /docs/plan.pdf). */
  path: string;
  name: string;
  isDirectory: boolean;
  size?: number;
  contentType?: string;
  modifiedAt?: string;
  etag?: string;
  /** Identificador estable del recurso (UUID). */
  id?: string;
  /** Etiqueta de sensibilidad, si el fichero lleva una (las carpetas nunca). */
  label?: SensitivityLabel;
}

export interface ShareLink {
  id: string;
  url: string;
  path: string;
  hasPassword: boolean;
  expiresAt?: string;
  /** Qué permite el enlace: 'view' (mirar/descargar) o 'edit' (además escribir). */
  permission: 'view' | 'edit';
  /**
   * Con quién se comparte: 'link' es el enlace público con token, 'user' una
   * persona concreta y 'group' un grupo de Sytue ID. El servicio lo acepta desde
   * la migración 0001; el nombre `ShareLink` se queda por compatibilidad, aunque
   * ya no todo lo que devuelve es un enlace.
   */
  kind: 'link' | 'user' | 'group';
  /** Identificador del destinatario (`sub` o slug del grupo). Vacío en 'link'. */
  subject: string;
}

/**
 * Una entrada de «Lo que sigue en el servidor» (ADR 0091): lo personal de quien ya
 * está en la bóveda que el servidor sigue sirviendo —porque está compartido o porque
 * no se capturó— o que ha cambiado desde que se capturó. Solo las raíces: lo que no
 * tiene su carpeta en la lista, más lo que tiene un share propio.
 */
export interface ServerItem {
  id: string;
  kind: 'file' | 'folder';
  name: string;
  /** Ruta en el Drive del servidor; vacía si su carpeta no se pudo resolver. */
  path: string;
  /** Él o una carpeta por encima tiene un share vivo: la valla lo deja escribir. */
  shared: boolean;
  /** Los shares vivos de ESTE elemento, para revocarlos (no los heredados). */
  shares: ShareLink[];
  /** Se capturó al empezar la bóveda: hay una copia allí, de ese momento. */
  enBoveda: boolean;
  /** Capturado, pero hoy distinto de la captura: la versión nueva solo está aquí. */
  cambiado: boolean;
}

export interface CreateShareInput {
  path: string;
  password?: string;
  expiresAt?: string;
  /** 'view' (solo lectura) | 'edit'. */
  permission?: 'view' | 'edit';
  /**
   * Compartir con una PERSONA (o un grupo) en vez de crear un enlace público.
   *
   * Es el `sub` de Sytue ID, no un correo: una dirección cambia, se reasigna y
   * tiene alias, y un permiso guardado contra ella dejaría de significar lo
   * mismo. Quien llama resuelve el correo con `POST /api/v1/directory:resolve`
   * del servicio de identidad.
   */
  subject?: string;
  /** Qué es `subject`. Por defecto 'user'. */
  subjectKind?: 'user' | 'group';
}

/** Elemento en la papelera (borrado recuperable). */
export interface TrashItem {
  /** Identificador estable (UUID) para restaurar/purgar. */
  id: string;
  name: string;
  isDirectory: boolean;
  size?: number;
  /** Cuándo se envió a la papelera (ISO-8601). */
  deletedAt?: string;
  /** Dónde estaba. Solo lo dice la bóveda. */
  path?: string;
  /**
   * Cuándo lo borrará DEFINITIVAMENTE el worker de auto-purga (ISO-8601):
   * deletedAt + retención del servicio. Ausente si la auto-purga está desactivada
   * (se conserva hasta que alguien lo elimine a mano).
   */
  purgesAt?: string;
}

/** Carpeta tal y como la emite el servicio Go. */
interface RawFolder {
  id: string;
  parent_id?: string;
  name: string;
  is_root: boolean;
  created_at: string;
  updated_at: string;
  /** Solo en los listados de papelera: cuándo se borró. */
  deleted_at?: string;
}

/** Etiqueta de sensibilidad tal y como la emite el servicio Go. */
interface RawLabel {
  id: string;
  name: string;
  rank: number;
  block_external_share: boolean;
}

/** Versión del historial de un fichero tal y como la emite el servicio Go. */
export interface RawVersion {
  version: number;
  size_bytes?: number;
  content_type?: string;
  author_sub?: string;
  is_current?: boolean;
  created_at?: string;
}

/**
 * Versión del historial en el vocabulario de las interfaces (camelCase). Vive aquí y
 * no en cada app porque la leen el explorador de Drive y CertiPDF: dos mapeos a mano
 * acabarían diciendo cosas distintas de la misma versión.
 */
export interface FileVersion {
  version: number;
  sizeBytes: number;
  isCurrent: boolean;
  contentType?: string;
  /** El `sub` de quien la subió, tal cual lo guarda el servicio. */
  author?: string;
  createdAt?: string;
}

export function toFileVersion(v: RawVersion): FileVersion {
  return {
    version: v.version,
    sizeBytes: v.size_bytes ?? 0,
    isCurrent: Boolean(v.is_current),
    ...(v.content_type ? { contentType: v.content_type } : {}),
    ...(v.author_sub ? { author: v.author_sub } : {}),
    ...(v.created_at ? { createdAt: v.created_at } : {}),
  };
}

/** Una página del historial: la primera empieza por la versión actual. */
export interface FileVersionPage {
  versions: FileVersion[];
  nextCursor?: string;
}

/** Fichero tal y como lo emite el servicio Go. */
interface RawFile {
  id: string;
  folder_id: string;
  name: string;
  size_bytes: number;
  content_type: string;
  checksum?: string;
  version: number;
  created_at: string;
  updated_at: string;
  label?: RawLabel;
  /** Solo en los listados de papelera: cuándo se borró. */
  deleted_at?: string;
  /**
   * Ruta absoluta del fichero. SOLO la trae la respuesta de pedirlo por id:
   * el servicio la resuelve aparte (sabe de qué carpeta cuelga) y la añade
   * aditivamente. Los listados de carpeta y de papelera NO la llevan.
   */
  path?: string;
}

/** Compartición tal y como la emite el servicio Go. */
interface RawShare {
  id: string;
  file_id?: string;
  folder_id?: string;
  kind: 'link' | 'user' | 'group';
  /** Destinatario: `sub` del usuario o slug del grupo; vacío en 'link'. */
  subject?: string;
  token?: string;
  /** Nivel concedido: 'read' | 'write' (vocabulario del servicio). */
  permission?: 'read' | 'write';
  /** true si el enlace está protegido por contraseña (el hash nunca viaja). */
  has_password?: boolean;
  expires_at?: string;
}

/** Entrada de /private-storage/server-items tal y como la emite el servicio Go. */
interface RawServerItem {
  id: string;
  kind: 'file' | 'folder';
  name: string;
  path: string;
  shared: boolean;
  shares?: RawShare[];
  en_boveda: boolean;
  cambiado: boolean;
}

/** Hijos de una carpeta (respuesta de /folders/{id}/children). */
interface RawChildren {
  folders: RawFolder[];
  files: RawFile[];
  /** Presente cuando quedan más ficheros (paginación keyset del servicio Go). */
  next_cursor?: string;
}

function joinPath(parent: string, name: string): string {
  return parent === '/' ? `/${name}` : `${parent}/${name}`;
}

function segments(path: string): string[] {
  return path.split('/').filter(Boolean).map(decodeURIComponent);
}

/**
 * La vista plana de un nodo («nodeView» del servicio Go: fichero o carpeta con su
 * RUTA ya resuelta, snake_case). La devuelven los listados que cruzan el árbol
 * —búsqueda, recientes, favoritos, compartidos—, que no se pueden navegar por
 * carpeta y por eso traen la ruta en la respuesta.
 */
export interface RawNode {
  id: string;
  name: string;
  is_directory: boolean;
  path: string;
  size_bytes?: number;
  content_type?: string;
  updated_at?: string;
  /**
   * Snapshot de etiqueta de sensibilidad, con la MISMA forma que en el listado
   * principal (/folders/{id}/children). Ausente si el fichero no lleva ninguna.
   */
  label?: { name: string; block_external_share?: boolean };
}

/** Un nodeView como DriveResource: mismo criterio que file/folderResource. */
export function nodeResource(n: RawNode): DriveResource {
  return {
    path: n.path,
    name: n.name,
    isDirectory: n.is_directory,
    id: n.id,
    ...(n.is_directory ? {} : { size: n.size_bytes ?? 0 }),
    ...(n.content_type ? { contentType: n.content_type } : {}),
    ...(n.updated_at ? { modifiedAt: n.updated_at } : {}),
    // Mismo mapeo que DriveClient.fileResource: la etiqueta llega a la UI y el
    // diálogo de compartir avisa antes de intentarlo.
    ...(n.label
      ? {
          label: { name: n.label.name, blocksExternalShare: n.label.block_external_share === true },
        }
      : {}),
  };
}

/** Un número de versión que puede ir en la ruta: entero positivo, nada más. */
function versionValida(version: number): number {
  if (!Number.isInteger(version) || version <= 0) {
    throw new HttpError(400, 'Bad Request', String(version), 'Versión inválida.');
  }
  return version;
}

export class DriveClient {
  private readonly http: HttpClient;
  private readonly cipherHttp: HttpClient;
  private readonly cipherPrefix: string;
  private readonly migrationPrefix: string;
  private readonly base: string;
  /** Raiz WebDAV (RFC 4918) para clientes de sync. */
  readonly davRoot: string;
  /** Cache ruta→id de carpeta (vida = la de la instancia; en BFF, una petición). */
  private readonly folderIds = new Map<string, string>();

  constructor(options: DriveOptions) {
    this.base = options.baseUrl.replace(/\/$/, '');
    this.http = new HttpClient({
      baseUrl: `${this.base}/api/v1`,
      auth: options.auth,
      fetchImpl: options.fetchImpl,
    });
    // /api/v1 belongs to the Go ingress. Cookie clients must stay on the BFF
    // namespace, while authenticated native/server clients use the backend API.
    this.cipherHttp = options.auth
      ? this.http
      : new HttpClient({
          baseUrl: `${this.base}/api/matrix/storage`,
          fetchImpl: options.fetchImpl,
        });
    this.cipherPrefix = options.auth ? '/cipher/blobs' : '/blobs';
    this.migrationPrefix = options.auth ? '/private-storage/migration' : '/migration';
    this.davRoot = `${this.base}/dav`;
  }

  private cipherRequest(scope: MatrixStorageScope, id: string) {
    const value = encodeStorageScopeHeader(scope),
      product = scope.product;
    if (!isCipherBlobID(id)) throw new CipherBlobError();
    return {
      path: `${this.cipherPrefix}/${product}/${id}`,
      headers: { [storageScopeHeader]: value },
      product,
    };
  }
  /** The suite gateway receives ciphertext only; metadata and attachment keys stay in Matrix. */
  async putCipherBlob(
    scope: MatrixStorageScope,
    id: string,
    ciphertext: Uint8Array,
    signal?: AbortSignal,
  ): Promise<CipherBlobReceipt> {
    const { path, headers, product } = this.cipherRequest(scope, id);
    if (ciphertext.byteLength > maxCipherBlockBytes) throw new CipherBlobError();
    const data = ciphertext.slice();
    const result = decodeCipherBlobReceipt(
      await this.cipherHttp.json<unknown>({
        method: 'PUT',
        path,
        body: data,
        headers: { ...headers, 'content-type': 'application/octet-stream' },
        maxResponseBytes: 4096,
        ...(signal ? { signal } : {}),
      }),
      product,
      id,
    );
    if (result.size_bytes !== data.byteLength) throw new CipherBlobError();
    return result;
  }
  async cipherBlob(
    scope: MatrixStorageScope,
    id: string,
    signal?: AbortSignal,
  ): Promise<CipherBlobReceipt> {
    const { path, headers, product } = this.cipherRequest(scope, id);
    return decodeCipherBlobReceipt(
      await this.cipherHttp.json<unknown>({
        path,
        headers,
        maxResponseBytes: 4096,
        ...(signal ? { signal } : {}),
      }),
      product,
      id,
    );
  }
  async readCipherBlob(
    scope: MatrixStorageScope,
    id: string,
    signal?: AbortSignal,
  ): Promise<Uint8Array<ArrayBuffer>> {
    const { path, headers } = this.cipherRequest(scope, id);
    return this.cipherHttp.bytes({
      path: path + '/content',
      headers,
      maxResponseBytes: maxCipherBlockBytes,
      ...(signal ? { signal } : {}),
    });
  }
  async deleteCipherBlob(
    scope: MatrixStorageScope,
    id: string,
    signal?: AbortSignal,
  ): Promise<void> {
    const { path, headers } = this.cipherRequest(scope, id);
    const result = await this.cipherHttp.request({
      method: 'DELETE',
      path,
      headers,
      maxResponseBytes: 4096,
      ...(signal ? { signal } : {}),
    });
    await result.body?.cancel();
  }

  private migrationRequest(scope: MatrixStorageScope) {
    const value = encodeStorageScopeHeader(scope);
    if (scope.product !== 'drive') throw new StorageMigrationError();
    return {
      path: this.migrationPrefix,
      headers: { [storageScopeHeader]: value },
      pinned: { ...scope },
    };
  }
  async privateStorageState(
    scope: MatrixStorageScope,
    signal?: AbortSignal,
  ): Promise<LegacyMigrationState> {
    const { path, headers, pinned } = this.migrationRequest(scope);
    return decodeLegacyMigrationState(
      await this.cipherHttp.json<unknown>({
        path,
        headers,
        maxResponseBytes: 4096,
        ...(signal ? { signal } : {}),
      }),
      pinned,
    );
  }
  async beginPrivateStorageMigration(
    scope: MatrixStorageScope,
    epoch: string,
    signal?: AbortSignal,
  ): Promise<LegacyMigrationState> {
    const { path, headers, pinned } = this.migrationRequest(scope);
    if (!isMigrationEpoch(epoch)) throw new StorageMigrationError();
    const state = decodeLegacyMigrationState(
      await this.cipherHttp.json<unknown>({
        path,
        headers: { ...headers, 'content-type': 'application/json' },
        method: 'POST',
        body: JSON.stringify({ epoch }),
        maxResponseBytes: 4096,
        ...(signal ? { signal } : {}),
      }),
      pinned,
    );
    if (state.mode !== 'frozen' || state.epoch !== epoch) throw new StorageMigrationError();
    return state;
  }
  async privateStorageSourcePage(
    scope: MatrixStorageScope,
    epoch: string,
    after?: LegacySourceCursor,
    signal?: AbortSignal,
  ): Promise<LegacySourcePage> {
    const { path, headers, pinned } = this.migrationRequest(scope);
    if (!isMigrationEpoch(epoch)) throw new StorageMigrationError();
    const cursor = after === undefined ? undefined : legacySourceCursor(after);
    const query = cursor
      ? {
          after: btoa(String.fromCharCode(...new TextEncoder().encode(JSON.stringify(cursor))))
            .replaceAll('+', '-')
            .replaceAll('/', '_')
            .replace(/=+$/, ''),
        }
      : {};
    return decodeLegacySourcePage(
      await this.cipherHttp.json<unknown>({
        path: path + '/' + epoch + '/rows',
        headers,
        query,
        maxResponseBytes: 5 << 20,
        ...(signal ? { signal } : {}),
      }),
      pinned,
      epoch,
      cursor,
    );
  }
  /** Stream the retained original; the importer verifies length and both hashes before any retirement. */
  async openPrivateStorageSource(
    scope: MatrixStorageScope,
    epoch: string,
    kind: 'file' | 'version',
    id: string,
    size: number,
    signal?: AbortSignal,
  ): Promise<Response> {
    const { path, headers } = this.migrationRequest(scope);
    if (
      !isMigrationEpoch(epoch) ||
      (kind !== 'file' && kind !== 'version') ||
      !isMigrationEpoch(id) ||
      !Number.isSafeInteger(size) ||
      size < 0
    )
      throw new StorageMigrationError();
    const response = await this.cipherHttp.request({
      path: path + '/' + epoch + '/blobs/' + kind + '/' + id,
      headers,
      maxResponseBytes: 4096,
      ...(signal ? { signal } : {}),
    });
    if (
      response.status !== 200 ||
      response.headers.get('content-type') !== 'application/octet-stream' ||
      response.headers.has('content-encoding')
    ) {
      await response.body?.cancel().catch(() => undefined);
      throw new StorageMigrationError();
    }
    return exactResponseLength(response, size);
  }

  // --- Resolución ruta→ID (el backend indexa por ID/árbol) -------------------

  /** ID de la carpeta raíz (el backend la auto-aprovisiona en /folders/root). */
  private async rootId(): Promise<string> {
    const cached = this.folderIds.get('/');
    if (cached) return cached;
    const root = await this.http.json<RawFolder>({ path: '/folders/root' });
    this.folderIds.set('/', root.id);
    return root.id;
  }

  private children(folderId: string, cursor?: string): Promise<RawChildren> {
    return this.http.json<RawChildren>({
      path: `/folders/${encodeURIComponent(folderId)}/children`,
      query: { cursor: cursor || undefined },
    });
  }

  /**
   * Resuelve la carpeta de una ruta caminando el árbol desde la raíz.
   * ponytail: O(profundidad) peticiones por resolución; si el perfil lo pide,
   * el paso siguiente es un endpoint /resolve?path= en el servicio Go.
   */
  private async resolveFolderId(path: string): Promise<string> {
    const cached = this.folderIds.get(path || '/');
    if (cached) return cached;
    let id = await this.rootId();
    let current = '/';
    for (const seg of segments(path)) {
      const kids = await this.children(id);
      const next = kids.folders.find((f) => f.name === seg);
      if (!next) {
        throw new HttpError(404, 'Not Found', path, `La carpeta ${seg} no existe.`);
      }
      id = next.id;
      current = joinPath(current, seg);
      this.folderIds.set(current, id);
    }
    return id;
  }

  /** Resuelve una entrada (carpeta o fichero) por su ruta. */
  private async resolveEntry(
    path: string,
  ): Promise<{ kind: 'folder'; folder: RawFolder } | { kind: 'file'; file: RawFile }> {
    const segs = segments(path);
    if (segs.length === 0) {
      const root = await this.http.json<RawFolder>({ path: '/folders/root' });
      return { kind: 'folder', folder: root };
    }
    const name = segs[segs.length - 1]!;
    const parentId = await this.resolveFolderId('/' + segs.slice(0, -1).join('/'));
    // Las carpetas van completas en la primera página; los ficheros llegan en
    // páginas keyset (≤500) → hay que seguir next_cursor hasta encontrar el nombre.
    // ponytail: O(n/500) peticiones en el peor caso; si el perfil lo pide, el
    // paso siguiente es un endpoint /resolve?path= (o actuar por id) en el Go.
    let cursor: string | undefined;
    do {
      const kids = await this.children(parentId, cursor);
      const folder = kids.folders.find((f) => f.name === name);
      if (folder) return { kind: 'folder', folder };
      const file = kids.files.find((f) => f.name === name);
      if (file) return { kind: 'file', file };
      cursor = kids.next_cursor;
    } while (cursor);
    throw new HttpError(404, 'Not Found', path, 'El recurso no existe.');
  }

  private folderResource(parentPath: string, f: RawFolder): DriveResource {
    return {
      path: f.is_root ? '/' : joinPath(parentPath, f.name),
      name: f.name,
      isDirectory: true,
      modifiedAt: f.updated_at,
      id: f.id,
    };
  }

  private fileResource(parentPath: string, f: RawFile): DriveResource {
    return {
      path: joinPath(parentPath, f.name),
      name: f.name,
      isDirectory: false,
      size: f.size_bytes,
      contentType: f.content_type,
      modifiedAt: f.updated_at,
      etag: f.checksum || String(f.version),
      id: f.id,
      ...(f.label
        ? {
            label: {
              name: f.label.name,
              blocksExternalShare: f.label.block_external_share === true,
            },
          }
        : {}),
    };
  }

  // --- API pública por ruta ---------------------------------------------------

  /** Lista el contenido de una carpeta (primera página del servicio, ≤500 ficheros). */
  async list(path = '/'): Promise<DriveResource[]> {
    return (await this.listPage(path)).items;
  }

  /**
   * Lista una carpeta con paginación keyset (ListFilesPage en el servicio Go):
   * las subcarpetas van completas en la primera página; los ficheros llegan ya
   * ordenados por (lower(name), id) en páginas de `limit` (el servicio acota a
   * ≤500). `nextCursor` presente cuando hay más; es un token opaco que se pasa
   * tal cual para pedir la página siguiente.
   */
  async listPage(
    path = '/',
    opts: {
      cursor?: string | undefined;
      limit?: number | undefined;
      /** `nombre` (por defecto), `modificado` o `tamano`: lo ordena el servicio, keyset. */
      orden?: string | undefined;
      sentido?: 'asc' | 'desc' | undefined;
    } = {},
  ): Promise<{ items: DriveResource[]; nextCursor?: string }> {
    const id = await this.resolveFolderId(path);
    const r = await this.http.json<RawChildren>({
      path: `/folders/${encodeURIComponent(id)}/children`,
      query: {
        cursor: opts.cursor || undefined,
        limit: opts.limit,
        orden: opts.orden || undefined,
        sentido: opts.sentido,
      },
    });
    const base = path === '' ? '/' : path;
    return {
      items: [
        ...(r.folders ?? []).map((f) => this.folderResource(base, f)),
        ...(r.files ?? []).map((f) => this.fileResource(base, f)),
      ],
      ...(r.next_cursor ? { nextCursor: r.next_cursor } : {}),
    };
  }

  /**
   * Busca por nombre en TODA la unidad (`GET /search?q=`): ficheros y carpetas,
   * cada uno con su ruta resuelta por el servicio, que es lo único que sitúa un
   * resultado cuando la búsqueda cruza el árbol.
   */
  async search(q: string, opts: { limit?: number | undefined } = {}): Promise<DriveResource[]> {
    const r = await this.http.json<{ files?: RawNode[] }>({
      path: '/search',
      query: { q, limit: opts.limit },
    });
    return (r.files ?? []).map(nodeResource);
  }

  /**
   * Metadatos de un fichero por su ID, con su RUTA REAL.
   *
   * `stat()` resuelve por ruta recorriendo carpetas; aquí solo se tiene el id
   * —es lo que viaja en los deep-links canónicos `/files/{id}` que componen el
   * Hub y la búsqueda federada—, y recorrer el árbol entero para encontrar su
   * nombre sería absurdo teniendo el endpoint directo.
   *
   * El servicio ACOMPAÑA la ruta absoluta en la respuesta (la resuelve él, que
   * sabe de qué carpeta cuelga: `GetFile` en services/drive). Ignorarla y
   * colgar el nombre de la raíz hacía que quien consumiera esta ruta buscara el
   * fichero donde NO está: «abrir en Docus/Calcus/Diapos» (open-from-drive →
   * openDownload) y «guardar en Drive» (upload) solo funcionaban con ficheros
   * de la raíz, y el resto volvía a la lista de documentos con un error.
   *
   * Si el servicio no logra resolver la ruta responde SIN ella —la hizo aditiva
   * a propósito—, y aquí queda colgado de la raíz: el metadato sigue siendo
   * válido, que es lo que el propio servicio decidió al no dejar caer la
   * respuesta entera por no poder situar el fichero.
   */
  async statById(id: string): Promise<DriveResource> {
    const f = await this.http.json<RawFile>({ path: `/files/${encodeURIComponent(id)}` });
    const padre = f.path ? f.path.slice(0, f.path.lastIndexOf('/')) || '/' : '/';
    return this.fileResource(padre, f);
  }

  /** Metadatos de un recurso concreto. */
  async stat(path: string): Promise<DriveResource> {
    const entry = await this.resolveEntry(path);
    const parent = '/' + segments(path).slice(0, -1).join('/');
    return entry.kind === 'folder'
      ? this.folderResource(parent, entry.folder)
      : this.fileResource(parent, entry.file);
  }

  /**
   * Abre el contenido de un fichero SIN leerlo: devuelve la respuesta cruda, cuyo
   * `body` es un stream. El servicio Go transmite el blob desde S3 con `io.Copy`, así
   * que quien solo tenga que reenviarlo (un BFF) puede encadenar los streams y gastar
   * memoria O(1) en vez de O(tamaño del fichero).
   *
   * Cabeceras útiles ya resueltas por el servicio: `content-type`, `content-length`
   * (exacto, del metadato) y `etag` (checksum).
   *
   * `range`/`ifRange` se reenvían tal cual al servicio, que responde 206 con el tramo
   * pedido: es lo que necesita un `<video>` o `<audio>` para buscar sin bajarse todo.
   */
  async openDownload(
    path: string,
    opts: { range?: string | null; ifRange?: string | null } = {},
  ): Promise<Response> {
    const entry = await this.resolveEntry(path);
    if (entry.kind !== 'file') {
      throw new HttpError(400, 'Bad Request', path, 'No es un fichero.');
    }
    const headers: Record<string, string> = {};
    if (opts.range) headers['range'] = opts.range;
    if (opts.ifRange) headers['if-range'] = opts.ifRange;
    return this.http.request({
      path: `/files/${encodeURIComponent(entry.file.id)}/content`,
      headers,
    });
  }

  /**
   * Descarga un archivo como Blob, es decir, ENTERO en memoria. Para reenviarlo tal
   * cual usa `openDownload()`: esto solo compensa cuando hay que mirar los bytes
   * (p. ej. manipular un PDF).
   */
  async download(path: string): Promise<Blob> {
    return (await this.openDownload(path)).blob();
  }

  /** Sube un archivo (la carpeta destino debe existir). */
  async upload(
    path: string,
    data: Blob | ArrayBuffer | string,
    contentType?: string,
  ): Promise<DriveResource> {
    const segs = segments(path);
    const name = segs[segs.length - 1];
    if (!name) throw new HttpError(400, 'Bad Request', path, 'Ruta de fichero inválida.');
    const parentPath = '/' + segs.slice(0, -1).join('/');
    const folderId = await this.resolveFolderId(parentPath);
    // EL NOMBRE VA EN `?name=`, NO EN UNA CABECERA. Una cabecera HTTP es una
    // ByteString: no puede llevar un nombre de fichero, que es Unicode. Con
    // `x-file-name` pasaban las dos cosas, y ninguna daba la cara:
    //
    //   - Con una tilde («PDF sin título.pdf»), `fetch` la mandaba en Latin-1
    //     —la í como un solo byte 0xED—, así que al servicio le llegaba una
    //     cadena que NO es UTF-8 válido y Postgres rechazaba el insert. Subir
    //     fallaba, y crear un PDF en blanco no hacía nada… en castellano: en
    //     inglés y en alemán el nombre por defecto no lleva acentos.
    //   - Con algo fuera de Latin-1 (漢, un emoji), `fetch` LANZA antes de
    //     enviar nada: «character has a value greater than 255».
    //
    // En el query no pasa: `URLSearchParams` lo escapa en UTF-8 y el servicio
    // lo lee ya decodificado. Es lo que `team-drive-content.ts` hacía desde el
    // principio, con esta misma razón escrita al lado.
    const file = await this.http.json<RawFile>({
      method: 'POST',
      path: `/folders/${encodeURIComponent(folderId)}/files?${new URLSearchParams({ name })}`,
      headers: { 'content-type': contentType ?? 'application/octet-stream' },
      body: data as BodyInit,
    });
    return this.fileResource(parentPath, file);
  }

  /**
   * Deja en la carpeta un CSV con la vista de Sytue Bases que abarca el token de una
   * conexión de solo lectura concedida a Sytue Drive. El servicio lee de Bases, no guarda
   * el token y anota la procedencia. 422 `bases_connection_invalid` si la conexión no vale.
   */
  async importBasesView(folderPath: string, token: string): Promise<DriveResource> {
    const folderId = await this.resolveFolderId(folderPath);
    const r = await this.http.postJson<{ file: RawFile }>(
      `/folders/${encodeURIComponent(folderId)}/imports/bases`,
      { token },
    );
    return this.fileResource(folderPath, r.file);
  }

  /** Crea una carpeta (su carpeta padre debe existir). */
  async createFolder(path: string): Promise<DriveResource> {
    const segs = segments(path);
    const name = segs[segs.length - 1];
    if (!name) throw new HttpError(400, 'Bad Request', path, 'Ruta de carpeta inválida.');
    const parentPath = '/' + segs.slice(0, -1).join('/');
    const parentId = await this.resolveFolderId(parentPath);
    const folder = await this.http.postJson<RawFolder>('/folders', {
      parent_id: parentId,
      name,
    });
    this.folderIds.set(joinPath(parentPath, name), folder.id);
    return this.folderResource(parentPath, folder);
  }

  /** Elimina un recurso (a la papelera). */
  async removeFileById(id: string, signal?: AbortSignal): Promise<void> {
    await this.http.request({
      method: 'DELETE',
      path: `/files/${encodeURIComponent(id)}`,
      ...(signal ? { signal } : {}),
    });
  }

  /** Elimina un recurso (a la papelera). */
  async remove(path: string): Promise<void> {
    const entry = await this.resolveEntry(path);
    const target =
      entry.kind === 'folder'
        ? `/folders/${encodeURIComponent(entry.folder.id)}`
        : `/files/${encodeURIComponent(entry.file.id)}`;
    await this.http.request({ method: 'DELETE', path: target });
    this.folderIds.clear(); // rutas cacheadas bajo el borrado quedan inválidas
  }

  // --- Papelera (trash) -------------------------------------------------------

  /**
   * Lista los elementos en la papelera (borrados de nivel superior: una carpeta
   * borrada aparece como una entrada, no su contenido suelto). El servicio devuelve
   * el `deleted_at` de cada elemento y su RETENCIÓN vigente (retention_seconds, 0 =
   * auto-purga desactivada): aquí se combinan en `purgesAt`, la fecha en la que el
   * worker lo borrará de verdad.
   */
  async listTrash(): Promise<TrashItem[]> {
    const r = await this.http.json<RawChildren & { retention_seconds?: number }>({
      path: '/trash',
    });
    const retention = typeof r.retention_seconds === 'number' ? r.retention_seconds : 0;
    const when = (deletedAt?: string): { deletedAt?: string; purgesAt?: string } => {
      if (!deletedAt) return {};
      if (retention <= 0) return { deletedAt };
      const purge = new Date(new Date(deletedAt).getTime() + retention * 1000);
      return Number.isNaN(purge.getTime())
        ? { deletedAt }
        : { deletedAt, purgesAt: purge.toISOString() };
    };
    return [
      ...(r.folders ?? []).map((f) => ({
        id: f.id,
        name: f.name,
        isDirectory: true,
        ...when(f.deleted_at),
      })),
      ...(r.files ?? []).map((f) => ({
        id: f.id,
        name: f.name,
        isDirectory: false,
        size: f.size_bytes,
        ...when(f.deleted_at),
      })),
    ];
  }

  // --- Versiones de un fichero (por ID) ----------------------------------------

  /**
   * Una página del historial de versiones de un fichero, la ACTUAL primero y luego
   * las archivadas de la más nueva a la más antigua. `cursor` es el `nextCursor` de
   * la página anterior.
   */
  async versions(
    id: string,
    opts: { cursor?: string | undefined; limit?: number | undefined } = {},
  ): Promise<FileVersionPage> {
    const r = await this.http.json<{ versions?: RawVersion[]; next_cursor?: string }>({
      path: `/files/${encodeURIComponent(id)}/versions`,
      query: { cursor: opts.cursor || undefined, limit: opts.limit },
    });
    return {
      versions: (r.versions ?? []).map(toFileVersion),
      ...(r.next_cursor ? { nextCursor: r.next_cursor } : {}),
    };
  }

  /**
   * Abre el contenido de una versión ARCHIVADA sin leerlo (como `openDownload`): quien
   * solo la reenvía encadena el stream. La actual se baja por su ruta.
   */
  async openVersionDownload(id: string, version: number): Promise<Response> {
    return this.http.request({
      path: `/files/${encodeURIComponent(id)}/versions/${versionValida(version)}/content`,
    });
  }

  /**
   * Hace actual una versión archivada. No destruye nada: lo que era actual pasa a ser
   * una versión más del historial, así que se puede volver atrás otra vez. El servicio
   * solo deja hacerlo a quien puede editar (403 al resto).
   */
  async restoreVersion(id: string, version: number): Promise<void> {
    await this.http.request({
      method: 'POST',
      path: `/files/${encodeURIComponent(id)}/versions/${versionValida(version)}/restore`,
    });
  }

  /** Restaura un elemento de la papelera a su carpeta original (por ID). */
  async restore(id: string, kind: 'file' | 'folder'): Promise<void> {
    const base = kind === 'folder' ? 'folders' : 'files';
    await this.http.request({ method: 'POST', path: `/${base}/${encodeURIComponent(id)}/restore` });
    this.folderIds.clear(); // el árbol cambió: rutas cacheadas quedan invalidadas
  }

  /** Elimina DEFINITIVAMENTE un elemento de la papelera (borra el blob). */
  async purge(id: string, kind: 'file' | 'folder'): Promise<void> {
    const base = kind === 'folder' ? 'folders' : 'files';
    await this.http.request({ method: 'DELETE', path: `/${base}/${encodeURIComponent(id)}/purge` });
  }

  /** Mueve o renombra un recurso. */
  async move(from: string, to: string): Promise<void> {
    const entry = await this.resolveEntry(from);
    const toSegs = segments(to);
    const newName = toSegs[toSegs.length - 1];
    if (!newName) throw new HttpError(400, 'Bad Request', to, 'Ruta destino inválida.');
    const newParentId = await this.resolveFolderId('/' + toSegs.slice(0, -1).join('/'));
    const fromParent = '/' + segments(from).slice(0, -1).join('/');
    const sameParent = (await this.resolveFolderId(fromParent)) === newParentId;
    if (entry.kind === 'folder') {
      // El backend trata rename y move como operaciones separadas (PATCH excluyente).
      if (!sameParent) {
        await this.http.request({
          method: 'PATCH',
          path: `/folders/${encodeURIComponent(entry.folder.id)}`,
          headers: { 'content-type': 'application/json' },
          body: JSON.stringify({ new_parent_id: newParentId }),
        });
      }
      if (newName !== entry.folder.name) {
        await this.http.request({
          method: 'PATCH',
          path: `/folders/${encodeURIComponent(entry.folder.id)}`,
          headers: { 'content-type': 'application/json' },
          body: JSON.stringify({ name: newName }),
        });
      }
    } else {
      if (!sameParent) {
        await this.http.request({
          method: 'PATCH',
          path: `/files/${encodeURIComponent(entry.file.id)}`,
          headers: { 'content-type': 'application/json' },
          body: JSON.stringify({ new_folder_id: newParentId }),
        });
      }
      if (newName !== entry.file.name) {
        await this.http.request({
          method: 'PATCH',
          path: `/files/${encodeURIComponent(entry.file.id)}`,
          headers: { 'content-type': 'application/json' },
          body: JSON.stringify({ name: newName }),
        });
      }
    }
    this.folderIds.clear();
  }

  /**
   * Guarda en el espacio del usuario una copia de un adjunto de canal («Guardar en mi
   * Drive»). Autoriza la MEMBRESÍA del canal, no el permiso de «Mi unidad»: el adjunto
   * vive en la carpeta del canal y no es visible fuera de él.
   *
   * No duplica bytes: el servidor referencia el mismo blob y crea solo el metadato.
   */
  async saveChannelFileToMyDrive(
    channelId: string,
    fileId: string,
  ): Promise<{ id: string; name: string }> {
    const res = await this.http.request({
      method: 'POST',
      path: `/channels/${encodeURIComponent(channelId)}/files/${encodeURIComponent(fileId)}/copy`,
    });
    return (await res.json()) as { id: string; name: string };
  }

  /**
   * Copia un fichero EN EL SERVIDOR: `POST /files/{id}/copy` referencia el mismo blob y
   * solo crea el metadato nuevo.
   *
   * Antes descargaba y volvía a subir, con un comentario que afirmaba que «el servicio no
   * expone copia nativa» — y sí la expone desde hace tiempo. Para un fichero grande eso
   * eran sus bytes cruzando la red dos veces, y además rompía la cuota: la resubida
   * contaba almacenamiento nuevo que no se estaba ocupando.
   */
  async copy(from: string, to: string): Promise<void> {
    const entry = await this.resolveEntry(from);
    if (entry.kind !== 'file') {
      throw new HttpError(400, 'Bad Request', from, 'Copiar carpetas no está soportado.');
    }
    const segs = segments(to);
    const destName = segs[segs.length - 1] ?? entry.file.name;
    const destFolderId = await this.resolveFolderId('/' + segs.slice(0, -1).join('/'));

    const copia = await this.http.json<RawFile>({
      method: 'POST',
      path: `/files/${encodeURIComponent(entry.file.id)}/copy`,
      headers: { 'content-type': 'application/json' },
      body: JSON.stringify({ dest_folder_id: destFolderId }),
    });
    // El servicio nombra la copia él («Copia de X» si hay colisión), así que el nombre
    // pedido se aplica después y solo si difiere: `copy(a, b)` promete dejarlo en `b`.
    if (copia.name !== destName) {
      await this.http.request({
        method: 'PATCH',
        path: `/files/${encodeURIComponent(copia.id)}`,
        headers: { 'content-type': 'application/json' },
        body: JSON.stringify({ name: destName }),
      });
    }
    this.folderIds.clear();
  }

  /** Crea un enlace compartido publico. Devuelve el enlace. */
  async createShare(input: CreateShareInput): Promise<ShareLink> {
    const entry = await this.resolveEntry(input.path);
    // Con destinatario es una compartición con una persona; sin él, el enlace
    // público de siempre. Contraseña y caducidad solo tienen sentido en el
    // enlace: a una persona ya la identifica su sesión.
    const conPersona = Boolean(input.subject);
    const body: Record<string, unknown> = {
      kind: conPersona ? (input.subjectKind ?? 'user') : 'link',
      permission: input.permission === 'edit' ? 'write' : 'read',
    };
    if (conPersona) body.subject = input.subject;
    if (input.expiresAt) body.expires_at = input.expiresAt;
    // El servicio hashea la contraseña (Argon2id); nunca se guarda en claro.
    if (!conPersona && input.password) body.password = input.password;
    if (entry.kind === 'file') body.file_id = entry.file.id;
    else body.folder_id = entry.folder.id;
    // El servicio Go compone la URL con SU `PublicURL` configurado y solo la manda
    // aquí, en la creación (única vez que emite el token). Recomponerla en el
    // cliente con `this.base` sale mal cuando quien llama es un BFF: pasa la URL
    // INTERNA del clúster como `baseUrl` (evita el 502 de un nombre que no resuelve
    // desde un pod) y esa URL interna se colaba en el enlace público.
    const r = await this.http.postJson<{ share: RawShare; url?: string }>('/shares', body);
    return this.toShareLink(r.share, input.path, r.url);
  }

  /** Enlaces compartidos de un recurso concreto. */
  async listShares(path?: string): Promise<ShareLink[]> {
    if (!path) return []; // el servicio no expone un listado global de shares
    const entry = await this.resolveEntry(path);
    const target =
      entry.kind === 'file'
        ? `/files/${encodeURIComponent(entry.file.id)}/shares`
        : `/folders/${encodeURIComponent(entry.folder.id)}/shares`;
    const r = await this.http.json<{ shares: RawShare[] }>({ path: target });
    return (r.shares ?? []).map((s) => this.toShareLink(s, path));
  }

  /** Revoca un enlace compartido. */
  async revokeShare(shareId: string): Promise<void> {
    await this.http.request({ method: 'DELETE', path: `/shares/${encodeURIComponent(shareId)}` });
  }

  /**
   * «Lo que sigue en el servidor» de quien ya está en la bóveda (ADR 0091). Es lo que
   * le deja ver y dejar de compartir lo que comparte aunque no pueda abrir la bóveda,
   * así que no lleva la cabecera de ámbito del transporte de la migración: es una
   * lectura más de su Drive. Fuera de la bóveda el servicio contesta con la lista vacía.
   */
  async serverItems(): Promise<ServerItem[]> {
    const r = await this.http.json<{ items?: RawServerItem[] }>({
      path: '/private-storage/server-items',
    });
    return (r.items ?? []).map((it) => ({
      id: it.id,
      kind: it.kind,
      name: it.name,
      path: it.path,
      shared: it.shared,
      // Cada share con la ruta de SU elemento: es la que pinta la lista de compartir.
      shares: (it.shares ?? []).map((s) => this.toShareLink(s, it.path)),
      enBoveda: it.en_boveda,
      cambiado: it.cambiado,
    }));
  }

  private toShareLink(s: RawShare, path: string, url?: string): ShareLink {
    return {
      id: s.id,
      // El token solo se emite al crear; los listados no lo devuelven (sin URL).
      // Con `url` del servicio (creación) se usa tal cual; de lo contrario se
      // recompone con `this.base`, que basta para el caso sin token (cadena vacía).
      url: url ?? (s.token ? `${this.base}/public/${encodeURIComponent(s.token)}` : ''),
      path,
      hasPassword: !!s.has_password,
      // 'write' del servicio = editar; cualquier otra cosa, solo lectura.
      permission: s.permission === 'write' ? 'edit' : 'view',
      kind: s.kind,
      subject: s.subject ?? '',
      ...(s.expires_at ? { expiresAt: s.expires_at } : {}),
    };
  }

  /**
   * URL WebDAV (RFC 4918) de un recurso, para montar el Drive en clientes de
   * sincronizacion. La autenticacion la negocia el cliente WebDAV (Bearer).
   */
  davUrl(path = '/'): string {
    const clean = path.startsWith('/') ? path : `/${path}`;
    return `${this.davRoot}${clean.split('/').map(encodeURIComponent).join('/')}`;
  }
}
