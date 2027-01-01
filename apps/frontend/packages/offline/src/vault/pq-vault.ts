/* SPDX-License-Identifier: Apache-2.0 */
/**
 * Bóveda post-cuántica directa (ADR 0086).
 *
 * Sustituye a Synapse/Matrix para el almacenamiento cifrado de extremo a extremo
 * de las apps de la suite (todo salvo Rooms, que mantiene Matrix para chat en
 * tiempo real):
 *
 * - Criptografía híbrida post-cuántica (`age-MLKEM768-X25519-v1`, ML-KEM-768 +
 *   X25519 + ChaCha20-Poly1305) ejecutada en el núcleo Go/Wasm (`pqc-wasm`), sin
 *   implementar primitivas en JS ni cargar `matrix-js-sdk` ni RustCrypto WASM.
 * - La identidad PQ y la clave de propietario (`owner_key`) se envuelven en el
 *   puente de Sytue ID (`id.<dominio>`) con la clave de desbloqueo de la cuenta
 *   (ADR 0084/0085), con separación de dominio (`sytue-pq-vault-wrap-v1`).
 * - Los registros cifrados y los envoltorios públicos viven en `services/drive`
 *   (`/api/pq-vault/*`) bajo aislamiento RLS por `(tenant, owner_sub, product)`.
 */
import {
  encodeStorageScopeHeader,
  storageScopeHeader,
  type MatrixStorageProduct,
  type MatrixStorageScope,
} from '@sytue/config/matrix';
import { sessionOwnerHeader } from '@sytue/config/session-owner';
import { EncryptedOfflineValues, type EncryptedOfflinePort } from '../encrypted-storage.js';
import {
  errorCode,
  fetchPqVaultBootstrap,
  normalizeBase,
  PqVaultError,
  pqVaultUnavailable,
  type PqVaultExpect,
} from './bootstrap.js';
import { VaultRecordMirror, type MirrorServerHead } from './record-mirror.js';
import { RememberedUnlock, type RememberedSigning } from './remembered-unlock.js';
import { vaultCoreModule } from '@sytue/config/client-core';
import { PqcRuntime, prewarmClientCore, type PqcIdentityMaterial } from '../pqc/runtime.js';
import { StorageJobs } from '../matrix/storage-jobs.js';
import { StoragePq, type StoragePqKeySource } from '../matrix/storage-pq.js';
import { StorageRepository, type StorageRecordTransport } from '../matrix/storage-repository.js';
import type { StorageBlobPort } from '../matrix/storage-files.js';
import type { StorageErasureTransport } from '../matrix/storage-erasure.js';
import {
  createStorageRecord,
  decodeStorageRecord,
  sameStorageRecord,
  storageJSONBytes,
  StorageRecordError,
  type StorageRecord,
  type StoragePublicationTarget,
} from '../matrix/storage.js';
import { MatrixSecurityError, type MatrixReference } from '../matrix/types.js';
import {
  closeUnlockBridge,
  pqVaultProfile,
  unwrapVaultInBridge,
  wrapVaultInBridge,
  type PqVaultSecret,
  type PqVaultWrapper,
  type UnlockBridgeOptions,
} from '../matrix/unlock-bridge.js';

export {
  fetchPqVaultBootstrap,
  PqVaultDisabledError,
  PqVaultError,
  pqVaultUnavailable,
  type PqVaultBootstrap,
  type PqVaultExpect,
  type PqVaultReason,
} from './bootstrap.js';

/**
 * La fuente del Drive que suelta el mismo vaciado (ADR 0091, D17): la época que la
 * persona vio al confirmar. El servidor la compara, con lo visto de la bóveda, en una
 * sola transacción: o suelta y vacía, o no toca nada.
 */
export interface PqVaultRelease {
  epoch: string;
  /**
   * La generación de la sesión con la que se leyó esa época. Va en
   * `X-Sytue-Session-Generation`, como iba el POST de soltar: soltar la fuente queda
   * atado a la sesión comprobada, y el BFF lo rechaza si la sesión cambió o si falta.
   */
  session: string;
  /**
   * Soltar esa época por su ruta de siempre (el POST de soltar), para un servicio de
   * Drive anterior a D17: no conoce `release` y lo rechaza (400 `bad_request`) sin
   * tocar nada. Con esto se suelta y se vacía en dos pasos, como antes de D17; sin
   * esto, una web nueva frente a ese servicio (un despliegue a medias, una vuelta
   * atrás) se quedaba sin «Vaciar» del Drive.
   */
  apart?: (signal?: AbortSignal) => Promise<'released' | 'reauth' | 'stale' | 'merging' | 'failed'>;
}

/**
 * La marca «copia en curso» de una bóveda (ADR 0086, «pasa Matrix a ella»): la
 * pone un cliente nativo mientras copia en ella el Drive de Matrix. Mientras está
 * activa, solo él publica o vacía; caduca si no la renueva.
 */
export interface PqVaultCopyMarker {
  id: string;
  holder: string;
  kind: string;
  epoch: string;
  started_at: string;
  expires_at: string;
  active: boolean;
}

export interface PqVaultStateResponse {
  vault_id: string;
  active_key_id: string;
  keys: PqVaultWrapper[];
  /** Sube con cada registro y cada vaciado (servidores de antes: ausente). */
  version?: number;
  copy?: PqVaultCopyMarker;
  /** Último registro de la bóveda (0 / "" si está vacía; servidores anteriores: ausente). */
  head_seq?: number;
  head_event_id?: string;
}

interface PqVaultRecordResponse {
  event_id: string;
  vault_id: string;
  seq: number;
  payload: Record<string, unknown>;
}

interface PqVaultRecordPageResponse {
  entries: PqVaultRecordResponse[];
  next_cursor?: string;
  version?: number;
}

interface PqOwnerProof {
  v: 1;
  alg: 'hmac-sha256';
  key_id: string;
  mac: string;
}

export interface PqVaultBridgePort {
  unwrap: typeof unwrapVaultInBridge;
  wrap: typeof wrapVaultInBridge;
}

export interface PqVaultOpenOptions {
  actor: string;
  tenant?: string | undefined;
  product: MatrixStorageProduct;
  /** Prefijo HTTP de la app (p. ej. `""` o `"/drive"`). Por defecto `""`. */
  basePath?: string | undefined;
  signal?: AbortSignal | undefined;
  fetchImpl?: typeof fetch | undefined;
  bridge?: PqVaultBridgePort | undefined;
  bridgeOptions?: Partial<UnlockBridgeOptions> | undefined;
  /** Sustituible en pruebas para evitar instanciar un Web Worker real. */
  createCore?: ((lease: { signal: AbortSignal; assertOpen: () => void }) => PqcRuntime) | undefined;
  offlinePort?: EncryptedOfflinePort | undefined;
  /**
   * Traspaso de la autoridad del correo de Matrix a esta bóveda (ADR 0087): la
   * clave de firma se registra con la marca `handover`, que Sytue ID solo acepta
   * con identificación reciente. Solo para `mail`, y solo cuando la persona lo
   * confirma en la puerta de Matrix («vaciar y pasar a la bóveda»).
   */
  handover?: boolean | undefined;
  /**
   * Solo con `reset`: lo que se vio de la bóveda al decidir vaciarla (el `expect`
   * de un PqVaultError `wrong`). Si ya no es esa, `changed` y no se vacía nada.
   */
  expect?: PqVaultExpect | undefined;
  /**
   * Solo con `reset`, y solo en Drive: suelta la fuente congelada en la MISMA
   * petición que vacía (ADR 0091, D17). Antes se soltaba primero y se vaciaba
   * después, y si el vaciado se negaba (otro dispositivo escribió en la bóveda) la
   * fuente quedaba suelta y la bóveda llena. Sus rechazos: `source_reauth` y
   * `source_changed`.
   */
  release?: PqVaultRelease | undefined;
  /**
   * Abrir solo una bóveda que ya existe (ADR 0086, «Photos sube a la bóveda de
   * Drive»): la usa una app que consume la bóveda de OTRO producto. Nunca la crea,
   * nunca la reinicia (ni en silencio con la clave equivocada) y nunca vuelve a
   * sellar ni registra su clave de firma: eso es cosa de la app dueña. Sin bóveda,
   * `PqVaultError('missing')`.
   */
  existing?: boolean | undefined;
  /**
   * Si se asegura y registra en Sytue ID la clave de firma híbrida de la bóveda
   * (ADR 0087). Solo `mail` firma acciones de entrada contra Sytue ID; con `false`,
   * abrir la bóveda omite `addSigningKey` y `registerSigningKey` (sin petición HTTP a
   * `/api/pq-vault/signing-key` ni expansión ML-DSA-65 en Wasm). Por defecto `true`
   * cuando se omite para mantener compatibilidad con llamantes y pruebas existentes.
   */
  registerSigningKey?: boolean | undefined;
}

/** Lo que hace falta para hablar con la bóveda sin abrirla. */
export type PqVaultCopyOptions = Pick<
  PqVaultOpenOptions,
  'actor' | 'tenant' | 'product' | 'basePath' | 'signal' | 'fetchImpl'
>;

/**
 * Un registro con una carga (base64) de hasta este tamaño cupo entero en su mensaje: los
 * fragmentos empiezan mucho más arriba (`storage.message.fits`, 40 KiB ya cifrado). Al
 * eliminar, solo a los mayores se les pregunta por sus fragmentos.
 */
const maxWholePayload = 16 << 10;

const encoder = new TextEncoder();
const decoder = new TextDecoder('utf-8', { fatal: true });
const ownerProofDomain = 'org.sytue.storage.auth.v1';
const vaultProofPrefix = 'sytue-pq-vault-proof-v1\0';

function toBase64(bytes: Uint8Array): string {
  let out = '';
  for (let i = 0; i < bytes.length; i++) out += String.fromCharCode(bytes[i]!);
  return btoa(out);
}

function fromBase64(value: string): Uint8Array<ArrayBuffer> {
  const bin = atob(value);
  const out = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) out[i] = bin.charCodeAt(i);
  return out;
}

async function computeRecordDigest(
  vaultId: string,
  input: StorageRecord,
  scope: MatrixStorageScope,
): Promise<string> {
  const record = decodeStorageRecord(input, scope);
  const tuple = [
    ownerProofDomain,
    ...[
      vaultId,
      record.scope.tenant,
      record.scope.subject,
      record.scope.product,
      record.object_id,
      record.revision_id,
      record.role,
    ].map((value) => toBase64(encoder.encode(value))),
    record.payload,
    ...(record.previous ?? []).map((value) => toBase64(encoder.encode(value))),
  ];
  const digest = new Uint8Array(
    await crypto.subtle.digest('SHA-256', encoder.encode(JSON.stringify(tuple))),
  );
  return Array.from(digest, (byte) => byte.toString(16).padStart(2, '0')).join('');
}

async function importHmacKey(ownerKeyB64: string): Promise<CryptoKey> {
  const raw = fromBase64(ownerKeyB64);
  try {
    if (raw.byteLength !== 32) throw new PqVaultError('identity');
    return await crypto.subtle.importKey('raw', raw, { name: 'HMAC', hash: 'SHA-256' }, false, [
      'sign',
      'verify',
    ]);
  } finally {
    raw.fill(0);
  }
}

/**
 * Lo visto de una bóveda que vuelve de fuera (la marca de un vaciado pendiente en
 * sessionStorage), si tiene la forma de `PqVaultExpect`; si no, `null`.
 */
export function parsePqVaultExpect(value: unknown): PqVaultExpect | null {
  if (!value || typeof value !== 'object') return null;
  const { vault_id: vaultId, version } = value as { vault_id?: unknown; version?: unknown };
  if (typeof vaultId !== 'string' || vaultId.length > 255) return null;
  if (typeof version !== 'number' || !Number.isSafeInteger(version) || version < 0) return null;
  return { vault_id: vaultId, version };
}

function seenState(state: PqVaultStateResponse): PqVaultExpect {
  return {
    vault_id: typeof state.vault_id === 'string' ? state.vault_id : '',
    version: typeof state.version === 'number' ? state.version : 0,
  };
}

function copyMarker(state: PqVaultStateResponse): PqVaultCopyMarker | null {
  const copy = state.copy;
  if (!copy || typeof copy !== 'object' || typeof copy.id !== 'string' || !copy.id) return null;
  return copy;
}

/** El texto con el que el servicio explica un rechazo (`{"error":{"message"}}`), si lo da. */
async function errorMessage(res: Response): Promise<string | undefined> {
  try {
    const body = (await res.json()) as { error?: { message?: unknown } } | null;
    const message = body?.error?.message;
    return typeof message === 'string' && message !== '' ? message : undefined;
  } catch {
    return undefined;
  }
}

/**
 * El 503 de la valla de admisión (`private_storage_admission_closed`): una fusión
 * tiene cerrada la organización y el servicio no deja escribir en la bóveda. No es un
 * fallo de nadie ni de lo guardado: basta con esperar a que acabe. Antes solo se
 * reconocía al vaciar soltando la fuente; en un registro, en la clave de firma o en la
 * marca de copia salía como un fallo más (`record.invalid.post_503_…`, en rojo).
 */
function admissionClosed(status: number, code: string): boolean {
  return status === 503 && code === 'private_storage_admission_closed';
}

/** `merging` si es la valla de una fusión (`admissionClosed`); si no, `unavailable`. */
function unavailableOrMerging(where: string, status: number, code: string): PqVaultError {
  return admissionClosed(status, code)
    ? new PqVaultError('merging')
    : pqVaultUnavailable(where, status, code);
}

/**
 * Un registro que el servicio rechazó, con la operación, el estado y su código. La
 * valla de una fusión no es un registro mal hecho: es `merging`, que la puerta enseña
 * sin tono de error y sin repetir sola.
 */
function recordHttpError(
  op: 'post' | 'get' | 'list' | 'find',
  status: number,
  code: string,
): StorageRecordError | PqVaultError {
  if (admissionClosed(status, code)) return new PqVaultError('merging');
  const error = new StorageRecordError();
  error.check = `${op}_${status}` + (/^[a-z0-9_]{1,40}$/u.test(code) ? `_${code}` : '');
  return error;
}

/** Los rechazos de la bóveda que el cliente distingue (los de vaciar soltando la
 * fuente incluidos); si no, `unavailable`. `seen` es lo visto de la bóveda en un
 * vaciado: va con `source_reauth`, para repetirlo a la vuelta contra lo mismo. */
async function pqVaultFailure(
  res: Response,
  where = 'keys_put',
  seen?: PqVaultExpect,
): Promise<PqVaultError> {
  const mensaje = where === 'erase' ? await errorMessage(res.clone()) : undefined;
  const code = await errorCode(res);
  if (res.status === 409) {
    if (code === 'legal_hold') return new PqVaultError('held', mensaje);
    if (code === 'pq_vault_copy_in_progress') return new PqVaultError('copy');
    if (code === 'pq_vault_changed') return new PqVaultError('changed');
    if (code === 'private_storage_release_stale') return new PqVaultError('source_changed');
  }
  if (res.status === 401 && code === 'insufficient_user_authentication')
    return new PqVaultError('source_reauth', undefined, seen);
  // El mismo 503 que ya distingue soltar por su ruta (source-release.ts, `merging`).
  return unavailableOrMerging(where, res.status, code);
}

async function copyRequest(
  options: PqVaultCopyOptions,
): Promise<{ f: typeof fetch; base: string; scopeHeader: string }> {
  const f = options.fetchImpl ?? fetch;
  const base = normalizeBase(options.basePath);
  const bootstrap = await fetchPqVaultBootstrap({ ...options, basePath: base, fetchImpl: f });
  const scopeHeader = encodeStorageScopeHeader({
    tenant: bootstrap.tenant,
    subject: bootstrap.actor,
    product: bootstrap.product,
  });
  return { f, base, scopeHeader };
}

async function readCopy(
  f: typeof fetch,
  base: string,
  scopeHeader: string,
  signal: AbortSignal | undefined,
): Promise<PqVaultCopyMarker | null> {
  const res = await f(`${base}/api/pq-vault/keys`, {
    method: 'GET',
    credentials: 'same-origin',
    headers: { [storageScopeHeader]: scopeHeader },
    ...(signal ? { signal } : {}),
  });
  if (!res.ok) throw unavailableOrMerging('copy_keys_get', res.status, await errorCode(res));
  return copyMarker((await res.json()) as PqVaultStateResponse);
}

async function releaseCopy(
  f: typeof fetch,
  base: string,
  scopeHeader: string,
  id: string,
  signal: AbortSignal | undefined,
): Promise<void> {
  const params = new URLSearchParams({ id });
  const res = await f(`${base}/api/pq-vault/copy?${params.toString()}`, {
    method: 'DELETE',
    credentials: 'same-origin',
    headers: { [storageScopeHeader]: scopeHeader },
    ...(signal ? { signal } : {}),
  });
  // Otra marca distinta (`changed`) es que la que se quería retirar ya no está.
  if (!res.ok) throw await pqVaultFailure(res, 'copy_delete');
}

/** La marca de copia en curso de la bóveda (o `null`), sin abrirla. */
export async function readPqVaultCopy(
  options: PqVaultCopyOptions,
): Promise<PqVaultCopyMarker | null> {
  const { f, base, scopeHeader } = await copyRequest(options);
  return readCopy(f, base, scopeHeader, options.signal);
}

/**
 * Cancela la marca de copia `id` («Cancelar la copia»). No borra nada: la copia
 * del otro dispositivo se para en su siguiente escritura, lo que ya copió se queda
 * en la bóveda sin recibo y Matrix sigue entero; desde ese dispositivo se repite.
 */
export async function cancelPqVaultCopy(options: PqVaultCopyOptions, id: string): Promise<void> {
  const { f, base, scopeHeader } = await copyRequest(options);
  await releaseCopy(f, base, scopeHeader, id, options.signal);
}

/**
 * ¿La bóveda no guarda ni un registro? Ante cualquier duda —error de red, respuesta
 * rara— contesta que no: un reinicio silencioso solo es aceptable si no hay nada que
 * perder.
 */
async function vaultIsEmpty(
  f: typeof fetch,
  base: string,
  vaultId: string,
  scopeHeader: string,
  signal: AbortSignal | undefined,
): Promise<boolean> {
  try {
    const params = new URLSearchParams({ vault_id: vaultId, limit: '1' });
    const res = await f(`${base}/api/pq-vault/records?${params.toString()}`, {
      method: 'GET',
      credentials: 'same-origin',
      headers: { [storageScopeHeader]: scopeHeader },
      ...(signal ? { signal } : {}),
    });
    if (!res.ok) return false;
    const page = (await res.json()) as PqVaultRecordPageResponse;
    return Array.isArray(page.entries) && page.entries.length === 0 && !page.next_cursor;
  } catch {
    return false;
  }
}

/**
 * La identidad con la que una bóveda aparece ante el correo (ADR 0087): el prefijo
 * aislado del ámbito, como una cuenta de Matrix, y un servidor que no existe en
 * Matrix. Es exactamente Go `vaultproof.UserID`.
 */
export function pqVaultUserID(scope: MatrixStorageScope): string {
  return `@sytue_storage_${scope.product}_${scope.tenant}_${scope.subject}:sytue-vault`;
}

/** Los secretos de entrada del correo (Go `keyring.SecretName`). */
const ingressSecretName = /^org\.sytue\.ingress\.key\.v1\.([0-9a-f]{64})$/u;
const maxIngressSecretBytes = 2048;

/** Dónde vive un secreto con nombre dentro de la bóveda, y cuánto puede ocupar. */
export interface VaultSecretRef {
  transaction: string;
  object: string;
  maximum: number;
}

function ingressSecret(name: string): VaultSecretRef {
  const hex = ingressSecretName.exec(name)?.[1];
  if (!hex) throw new StorageRecordError();
  return {
    transaction: `ingress_secret_${hex}`,
    object: `ingress_${hex}`,
    maximum: maxIngressSecretBytes,
  };
}

function sameBytes(left: Uint8Array, right: Uint8Array): boolean {
  if (left.byteLength !== right.byteLength) return false;
  let diff = 0;
  for (let i = 0; i < left.byteLength; i++) diff |= left[i]! ^ right[i]!;
  return diff === 0;
}

export type PqVaultSigningKeyStatus = 'registered' | 'reauth' | 'missing' | 'unavailable';

/** El resultado de registrar la clave de firma, con el porqué si no quedó registrada. */
interface SigningKeyOutcome {
  status: PqVaultSigningKeyStatus;
  /** Ver `PqVaultError.check`: `signing_put_409_vault_key_stale`, `signing_get_502`… */
  check?: string | undefined;
  /** Identificador público y raíz Ed25519 ya calculados (para no repetir `vault.signing.public`). */
  signing?: RememberedSigning | undefined;
  /** `true` si la comprobación se adelantó con lo recordado y debe confirmarse en segundo plano. */
  verifyLater?: boolean | undefined;
}

type CoreInvoker = Pick<PqcRuntime, 'invoke'>;

function bytesToText(value: unknown): string {
  if (value instanceof Uint8Array) {
    try {
      return decoder.decode(value);
    } finally {
      value.fill(0);
    }
  }
  if (typeof value === 'string') return value;
  throw new PqVaultError('unavailable');
}

/** Una clave de firma nueva del núcleo, en la forma en que va dentro del secreto. */
async function createSigningKey(core: CoreInvoker): Promise<string> {
  const created = await core.invoke<{ signing_key: unknown }>({
    operation: 'vault.signing.create',
  });
  const key = bytesToText(created.signing_key);
  if (!/^[A-Za-z0-9+/]{86}==$/.test(key)) throw new PqVaultError('unavailable');
  return key;
}

/** Añade la clave de firma a un secreto que no la tiene y guarda el envoltorio nuevo. */
async function addSigningKey(o: {
  core: CoreInvoker;
  bridge: PqVaultBridgePort;
  bridgeOpts: UnlockBridgeOptions;
  scope: MatrixStorageScope;
  keyId: string;
  recipient: string;
  secret: PqVaultSecret;
  put: (wrapper: PqVaultWrapper) => Promise<Response>;
}): Promise<PqVaultSecret> {
  const next: PqVaultSecret = { ...o.secret, signing_key: await createSigningKey(o.core) };
  const wrapped = await o.bridge.wrap(o.bridgeOpts, {
    tenant: o.scope.tenant,
    product: o.scope.product,
    profile: pqVaultProfile,
    keyID: o.keyId,
    recipient: o.recipient,
    secret: next,
  });
  if (!wrapped.ok) throw new PqVaultError(wrapped.error);
  const res = await o.put(wrapped.wrapper);
  if (!res.ok) throw unavailableOrMerging('signing_keys_put', res.status, await errorCode(res));
  return next;
}

interface SigningKeyView {
  generation: number;
  key_id: string;
  /** `traspaso` si se registró pasando el correo de Matrix a la bóveda (ADR 0087). */
  reason?: string;
  retired_at?: string;
}

/**
 * Registra en Sytue ID la clave de firma de la bóveda si no es ya la activa
 * (ADR 0087). Sin clave activa es un alta; con otra activa, que esta bóveda ya
 * no puede aprobar porque no la tiene, es un vaciado, y Sytue ID pide entonces
 * una identificación reciente (`reauth`).
 *
 * Los rechazos de Sytue ID llegan en el sobre de `platform/pkg/httpx`
 * (`{"error":{"code":…}}`). Aquí se leía `code` en la raíz, así que el `403
 * vault_key_reauth` de un vaciado salía como `unavailable`: el correo enseñaba
 * «no se pudieron abrir los datos cifrados» (`prepare/vault.unavailable`) en vez
 * de llevar a identificarse otra vez, y ni volver a entrar ni vaciar lo arreglaban.
 * Si otro dispositivo registró entre la lectura y el registro (`409
 * vault_key_stale`), se vuelve a leer la activa y se repite una vez.
 */
async function registerSigningKey(o: {
  core: CoreInvoker;
  scope: MatrixStorageScope;
  signingKey: string;
  handover?: boolean | undefined;
  rememberedSigning?: RememberedSigning | undefined;
  call: (method: 'GET' | 'PUT', body?: unknown) => Promise<Response>;
}): Promise<SigningKeyOutcome> {
  if (o.handover && o.scope.product !== 'mail')
    return { status: 'unavailable', check: 'signing_handover' };
  for (let attempt = 0; ; attempt++) {
    const outcome = await registerSigningKeyOnce(o);
    if (outcome !== 'stale') return outcome;
    if (attempt > 0) return { status: 'unavailable', check: 'signing_put_409_vault_key_stale' };
  }
}

async function registerSigningKeyOnce(o: {
  core: CoreInvoker;
  scope: MatrixStorageScope;
  signingKey: string;
  handover?: boolean | undefined;
  rememberedSigning?: RememberedSigning | undefined;
  call: (method: 'GET' | 'PUT', body?: unknown) => Promise<Response>;
}): Promise<SigningKeyOutcome | 'stale'> {
  const listed = await o.call('GET');
  if (!listed.ok)
    return {
      status: 'unavailable',
      check: pqVaultUnavailable('signing_get', listed.status, await errorCode(listed)).check,
    };
  const { keys } = (await listed.json()) as { keys?: SigningKeyView[] };
  const active = (Array.isArray(keys) ? keys : []).find((k) => !k.retired_at);
  // Con clave de firma recordada en este equipo y ya activa en Sytue ID, la bóveda de
  // Mail abre sin bloquear esperando a que compile el WASM (como `identity` en ADR 0105):
  // se vuelve a verificar en segundo plano y, si no cuadra, se cierra y se olvida.
  if (
    active &&
    o.rememberedSigning &&
    active.key_id === o.rememberedSigning.keyID &&
    (!o.handover || active.reason === 'traspaso')
  ) {
    return {
      status: 'registered',
      signing: o.rememberedSigning,
      verifyLater: true,
    };
  }
  const raw = encoder.encode(o.signingKey);
  try {
    // Primero, de quién es la activa. Si es ESTA clave, no hay nada que registrar (con
    // traspaso, solo si ya se hizo con él), y la declaración ni se pide: una clave no se
    // sucede a sí misma y el núcleo la rechaza (`previousKeyID == keyID`). Se pedía
    // antes de comparar, con la activa como anterior, y el correo se quedaba en
    // `prepare/vault.unavailable.signing_failed` en cuanto se volvía a abrir una
    // bóveda ya registrada. Es lo que ya hacía el cliente nativo (`pqvault`).
    if (active) {
      const own = await o.core.invoke<{ key_id: string; ed25519?: unknown }>({
        operation: 'vault.signing.public',
        signing_key: raw.slice(),
      });
      if (own.key_id === active.key_id) {
        const rootKey =
          own.ed25519 instanceof Uint8Array && own.ed25519.byteLength === 32
            ? toBase64(own.ed25519).replace(/=+$/u, '')
            : undefined;
        if (!o.handover || active.reason === 'traspaso')
          return {
            status: 'registered',
            ...(rootKey ? { signing: { keyID: own.key_id, rootKey } } : {}),
          };
        return { status: 'unavailable', check: 'signing_handover_taken' };
      }
    }
    const enroll = await o.core.invoke<{
      profile: string;
      key_id: string;
      ed25519: Uint8Array;
      mldsa65: Uint8Array;
      proof: Uint8Array;
      previous_key_id: string;
    }>({
      operation: 'vault.signing.enroll',
      signing_key: raw.slice(),
      subject: o.scope.subject,
      tenant: o.scope.tenant,
      product: o.scope.product,
      generation: active ? active.generation + 1 : 1,
      ...(active ? { previous_key_id: active.key_id } : {}),
    });
    const res = await o.call('PUT', {
      public_key: {
        profile: enroll.profile,
        ed25519: toBase64(enroll.ed25519),
        mldsa65: toBase64(enroll.mldsa65),
      },
      previous_key_id: enroll.previous_key_id,
      proof: toBase64(enroll.proof),
      ...(o.handover ? { handover: true } : {}),
    });
    if (res.ok) {
      const rootKey =
        enroll.ed25519 instanceof Uint8Array && enroll.ed25519.byteLength === 32
          ? toBase64(enroll.ed25519).replace(/=+$/u, '')
          : undefined;
      return {
        status: 'registered',
        ...(rootKey ? { signing: { keyID: enroll.key_id, rootKey } } : {}),
      };
    }
    const code = await errorCode(res);
    if (res.status === 403 && code === 'vault_key_reauth') return { status: 'reauth' };
    if (res.status === 409 && code === 'vault_key_stale') return 'stale';
    return {
      status: 'unavailable',
      check: pqVaultUnavailable('signing_put', res.status, code).check,
    };
  } finally {
    raw.fill(0);
  }
}

/**
 * Sesión abierta de bóveda post-cuántica directa para `(tenant, subject, product)`.
 *
 * Mantiene en memoria la identidad híbrida `age-MLKEM768-X25519-v1` y la clave
 * HMAC `ownerKey` (no extraíble) durante la vida de la pestaña, y borra todo el
 * material privado al cerrarse (`close()` / `closeAndDrain()`).
 */
/** El espejo local de los registros (`record-mirror.ts`): de una cuenta y una bóveda. */
const mirrorNamespace = 'pq-vault-mirror-v1';
function mirrorOwner(scope: MatrixStorageScope, vaultId: string): string {
  return JSON.stringify([scope.tenant, scope.subject, scope.product, vaultId]);
}

export class PqVault {
  readonly scope: Readonly<MatrixStorageScope>;
  readonly profile = pqVaultProfile;
  readonly idOrigin: string;
  readonly vaultId: string;
  readonly keyId: string;
  readonly recipient: string;
  /**
   * Si la clave de firma de esta bóveda es la activa en Sytue ID (ADR 0087).
   * `reauth`: hay otra registrada y sustituirla pide identificarse otra vez; la
   * bóveda funciona igual, solo lo que firma (el correo entrante) espera.
   */
  readonly signingKeyStatus: PqVaultSigningKeyStatus;
  /** Si no quedó registrada, por qué (ver `PqVaultError.check`). */
  readonly signingKeyCheck: string | undefined;
  private readonly base: string;
  private readonly fetchImpl: typeof fetch;
  private readonly core: PqcRuntime;
  private readonly lifetime: AbortController;
  private readonly identityBytes: Uint8Array;
  private readonly hmacKey: CryptoKey;
  private readonly jobs = new StorageJobs();
  private readonly storagePq: StoragePq;
  private readonly uploadCache: EncryptedOfflineValues;
  /** Lo ya visto de esta bóveda, en memoria y en el almacén cifrado del equipo. */
  private readonly mirrorStore: EncryptedOfflineValues;
  private mirror: VaultRecordMirror | undefined;
  /** El secreto de esta bóveda, recordado en este equipo (ver `forgetUnlock`). */
  private readonly remembered: RememberedUnlock;
  /** Registros abiertos del servidor y publicados en esta sesión (ver `activity`). */
  private readCount = 0;
  private writeCount = 0;
  /** La clave de firma (ADR 0087), en la forma del secreto; se borra al cerrar. */
  private readonly signingKey: Uint8Array<ArrayBuffer> | undefined;
  /** Raíz Ed25519 ya calculada/verificada de la clave de firma (evita repetir `vault.signing.public`). */
  private cachedIngressRootKey: string | undefined;
  /** Marca de copia en curso leída en `GET /keys` al abrir (evita re-pedir `/keys`). */
  private initialCopy: PqVaultCopyMarker | null | undefined;
  /** Versión y cabeza leídas en `GET /keys` al abrir (para saltar o acotar el espejo). */
  private readonly initialServerHead: MirrorServerHead | undefined;
  private exclusiveQueue: Promise<void> = Promise.resolve();
  private closed = false;

  private constructor(params: {
    scope: MatrixStorageScope;
    idOrigin: string;
    vaultId: string;
    keyId: string;
    recipient: string;
    base: string;
    fetchImpl: typeof fetch;
    core: PqcRuntime;
    lifetime: AbortController;
    identityBytes: Uint8Array;
    hmacKey: CryptoKey;
    offlinePort?: EncryptedOfflinePort | undefined;
    signingKeyStatus?: PqVaultSigningKeyStatus | undefined;
    signingKeyCheck?: string | undefined;
    signingKey?: string | undefined;
    ingressRootKey?: string | undefined;
    initialCopy?: PqVaultCopyMarker | null | undefined;
    initialServerHead?: MirrorServerHead | undefined;
    remembered: RememberedUnlock;
  }) {
    this.signingKeyStatus = params.signingKeyStatus ?? 'missing';
    this.signingKeyCheck =
      this.signingKeyStatus === 'registered' ? undefined : params.signingKeyCheck;
    this.signingKey = params.signingKey ? encoder.encode(params.signingKey) : undefined;
    this.cachedIngressRootKey = params.ingressRootKey;
    this.initialCopy = params.initialCopy;
    this.initialServerHead = params.initialServerHead;
    this.remembered = params.remembered;
    this.scope = Object.freeze({ ...params.scope });
    this.idOrigin = params.idOrigin;
    this.vaultId = params.vaultId;
    this.keyId = params.keyId;
    this.recipient = params.recipient;
    this.base = params.base;
    // Se llama sin objeto delante. El `fetch` del navegador exige `this` ===
    // `window` (o ninguno): guardado tal cual y llamado como `this.fetchImpl(...)`
    // lanzaba «Illegal invocation», un TypeError que la puerta contaba como
    // `network`. Mail y Drive se quedaban en `prepare/network` al publicar su
    // primer registro, con la bóveda ya abierta.
    const send = params.fetchImpl;
    this.fetchImpl = ((input, init) => send(input, init)) as typeof fetch;
    this.core = params.core;
    this.lifetime = params.lifetime;
    this.identityBytes = params.identityBytes;
    this.hmacKey = params.hmacKey;
    const assertOpen = (): void => {
      if (this.closed || this.lifetime.signal.aborted) throw new MatrixSecurityError('device');
    };
    const keySource: StoragePqKeySource = {
      prepare: () => {
        assertOpen();
        return Promise.resolve();
      },
      key: (requested = ''): Promise<PqcIdentityMaterial> => {
        assertOpen();
        if (requested && requested !== this.keyId)
          return Promise.reject(new MatrixSecurityError('recovery'));
        return Promise.resolve({
          profile: this.profile,
          key_id: this.keyId,
          recipient: this.recipient,
          identity: this.identityBytes.slice(),
        });
      },
      close: () => {
        this.identityBytes.fill(0);
      },
      destroy: () => {
        this.identityBytes.fill(0);
        return Promise.resolve();
      },
    };
    this.storagePq = new StoragePq(this.core, keySource, this.scope, assertOpen);
    this.uploadCache = new EncryptedOfflineValues(
      JSON.stringify([this.scope.tenant, this.scope.subject, this.scope.product, this.vaultId]),
      'pq-vault-upload-v1',
      () => !this.closed,
      params.offlinePort,
    );
    this.mirrorStore = new EncryptedOfflineValues(
      mirrorOwner(this.scope, this.vaultId),
      mirrorNamespace,
      () => !this.closed,
      params.offlinePort,
    );
  }

  get isClosed(): boolean {
    return this.closed;
  }

  /**
   * Cuánto ha trabajado esta bóveda desde que se abrió: registros leídos del servidor
   * (abiertos y comprobados) y registros publicados. Solo cuentas, nada del contenido.
   * La puerta lo enseña cuando la apertura es larga —la primera vez en un equipo, una
   * importación—, para que se vea que avanza y no parezca colgada.
   */
  get activity(): Readonly<{ read: number; written: number }> {
    return { read: this.readCount, written: this.writeCount };
  }

  /**
   * Olvida el desbloqueo recordado en este equipo (ADR 0098): la siguiente apertura
   * vuelve a pasar por Sytue ID. Es para cerrar sesión; cerrar la bóveda no olvida
   * nada, que si no cada carga de página volvería a pedirlo.
   */
  forgetUnlock(): Promise<void> {
    closeUnlockBridge();
    return this.remembered.forget();
  }

  /**
   * Empieza a leer lo que este equipo guarda de la bóveda y a preguntar qué hay de nuevo,
   * sin esperar a que lo pida la app: lo primero que hace todo repositorio es recorrerla.
   */
  private warm(): void {
    this.recordTransport();
    this.mirror?.warm();
  }

  /** Abre la bóveda PQ del usuario, creando e inscribiendo su identidad en el primer uso. */
  static async open(options: PqVaultOpenOptions): Promise<PqVault> {
    return PqVault.openInternal(options, false);
  }

  /** Genera una identidad PQ nueva y reinicia la bóveda cuando se perdió la AUK anterior. */
  static async reset(options: PqVaultOpenOptions): Promise<PqVault> {
    return PqVault.openInternal(options, true);
  }

  /**
   * El núcleo (`vault`) empieza a bajar YA, en paralelo con el bootstrap, las claves y el
   * puente, y no con el primer `invoke`, tras los tres. Lo hacía solo la puerta
   * (`PqVaultGate`); aquí lo tiene también quien abre la bóveda por su cuenta (Photos y
   * Docs con el Drive de la bóveda). El worker nace sin cuenta: solo sabe la URL pública
   * de los artefactos y sus resúmenes. El `PqcRuntime` de esta apertura lo adopta, una
   * sola vez; si la apertura acaba sin adoptarlo (falla, o no llegó a usar el núcleo),
   * se termina. Con un núcleo propio (`createCore`, las pruebas) no se arranca nada.
   */
  private static async openInternal(
    options: PqVaultOpenOptions,
    forceReset: boolean,
  ): Promise<PqVault> {
    if (forceReset && options.existing) throw new PqVaultError('missing');
    const soltarNucleo = options.createCore ? undefined : prewarmClientCore(vaultCoreModule);
    try {
      return await PqVault.abrir(options, forceReset);
    } finally {
      soltarNucleo?.();
    }
  }

  private static async abrir(options: PqVaultOpenOptions, forceReset: boolean): Promise<PqVault> {
    const f = options.fetchImpl ?? fetch;
    const base = normalizeBase(options.basePath);
    const bridge: PqVaultBridgePort = options.bridge ?? {
      unwrap: unwrapVaultInBridge,
      wrap: wrapVaultInBridge,
    };
    options.signal?.throwIfAborted();
    const readKeys = (header: string): Promise<Response> =>
      f(`${base}/api/pq-vault/keys`, {
        method: 'GET',
        credentials: 'same-origin',
        headers: { [storageScopeHeader]: header },
        ...(options.signal ? { signal: options.signal } : {}),
      });
    // Con la organización ya sabida, los envoltorios se piden a la vez que el bootstrap y
    // no detrás: es un viaje menos al abrir. El BFF contrasta el ámbito con la sesión, y
    // abajo solo se usan si el bootstrap confirma ese mismo.
    const early =
      options.tenant === undefined
        ? undefined
        : {
            header: encodeStorageScopeHeader({
              tenant: options.tenant,
              subject: options.actor,
              product: options.product,
            }),
            response: undefined as Promise<Response> | undefined,
          };
    const callSigningKey = (method: 'GET' | 'PUT', body?: unknown): Promise<Response> =>
      f(`${base}/api/pq-vault/signing-key`, {
        method,
        credentials: 'same-origin',
        ...(body
          ? { headers: { 'content-type': 'application/json' }, body: JSON.stringify(body) }
          : {}),
        ...(options.signal ? { signal: options.signal } : {}),
      });
    // Quien firma (Mail) pregunta en cada apertura si su clave sigue siendo la activa: a la
    // vez que lo demás, y no al final. Si entretanto cambió, el registro da 409 y se relee.
    let signingKeys: Promise<Response> | undefined;
    if (early) {
      early.response = readKeys(early.header);
      // Si el bootstrap falla antes, nadie la espera.
      early.response.catch(() => {});
      if (options.registerSigningKey === true && !options.existing && !forceReset) {
        signingKeys = callSigningKey('GET');
        signingKeys.catch(() => {});
      }
    }
    const bootstrap = await fetchPqVaultBootstrap({
      basePath: base,
      product: options.product,
      actor: options.actor,
      tenant: options.tenant,
      signal: options.signal,
      fetchImpl: f,
    });
    options.signal?.throwIfAborted();

    const scope: MatrixStorageScope = {
      tenant: bootstrap.tenant,
      subject: bootstrap.actor,
      product: bootstrap.product,
    };
    const scopeHeader = encodeStorageScopeHeader(scope);
    const lifetime = new AbortController();
    const core = options.createCore
      ? options.createCore({
          signal: lifetime.signal,
          assertOpen: () => {
            if (lifetime.signal.aborted) throw new PqVaultError('closed');
          },
        })
      : new PqcRuntime({
          signal: lifetime.signal,
          assertOpen: () => {
            if (lifetime.signal.aborted) throw new PqVaultError('closed');
          },
        });

    const remembered = new RememberedUnlock(
      scope,
      base,
      bootstrap.session_seal,
      options.offlinePort,
    );
    /** El secreto es el que dice ser: el núcleo saca de él la clave y el destinatario. */
    const matches = async (
      identity: Uint8Array,
      found: { keyID: string; recipient: string },
    ): Promise<boolean> => {
      const pub = await core.invoke<{ profile: string; recipient: string; key_id: string }>({
        operation: 'identity.public',
        identity: identity.slice(),
      });
      return (
        pub.profile === pqVaultProfile &&
        pub.key_id === found.keyID &&
        pub.recipient === found.recipient
      );
    };

    let identityBytes: Uint8Array | undefined;
    try {
      const bridgeOpts: UnlockBridgeOptions = {
        ...options.bridgeOptions,
        idOrigin: bootstrap.id_origin,
        subject: scope.subject,
      };
      const keysRes = await (early?.response && early.header === scopeHeader
        ? early.response
        : readKeys(scopeHeader));
      if (!keysRes.ok)
        throw pqVaultUnavailable('keys_get', keysRes.status, await errorCode(keysRes));
      const state = (await keysRes.json()) as PqVaultStateResponse;
      options.signal?.throwIfAborted();
      // Lo que se vacía, si se vacía: lo que vio quien decidió vaciar, que tiene
      // que seguir siendo lo que hay, o lo que se acaba de leer.
      const seen = seenState(state);
      if (
        forceReset &&
        options.expect &&
        (options.expect.vault_id !== seen.vault_id || options.expect.version !== seen.version)
      )
        throw new PqVaultError('changed');

      let vaultId = state.vault_id;
      let keyId: string;
      let recipient: string;
      let secret: PqVaultSecret;
      let currentState: PqVaultStateResponse = state;

      let reset = forceReset;
      let opened: Awaited<ReturnType<PqVaultBridgePort['unwrap']>> | null = null;
      // Lo que recuerda este equipo, antes que el puente (ADR 0098): sin iframe y sin
      // volver a Sytue ID. Vale solo para el envoltorio que hay ahora en el servidor.
      const known = reset ? null : await remembered.read(state);
      options.signal?.throwIfAborted();
      if (known) {
        // Sin esperar al núcleo (ADR 0105): solo se recuerda un secreto que el núcleo ya
        // comprobó, y lo guardado va autenticado con la clave, el destinatario y el
        // envoltorio exactos. Se vuelve a comprobar detrás, con la bóveda ya abierta.
        identityBytes = encoder.encode(known.secret.identity);
        opened = { ok: true, profile: pqVaultProfile, ...known };
      }
      // El estado del servidor con el que se recordará lo que abra el puente.
      let remember: PqVaultStateResponse | null = null;
      if (
        !opened &&
        !reset &&
        Array.isArray(state.keys) &&
        state.keys.length > 0 &&
        state.vault_id
      ) {
        // Priorizar la clave activa si aparece en la lista.
        const ordered = [...state.keys].sort((a, b) =>
          a.key_id === state.active_key_id ? -1 : b.key_id === state.active_key_id ? 1 : 0,
        );
        opened = await bridge.unwrap(bridgeOpts, {
          tenant: scope.tenant,
          product: scope.product,
          wrappers: ordered,
        });
        options.signal?.throwIfAborted();
        // La clave se envolvió con otra clave de desbloqueo (la de antes de ADR 0086 o
        // una que ya no existe). Si la bóveda no guarda ni un registro, no hay nada que
        // perder: se reinicia en silencio en vez de dejar la app bloqueada. Es el caso
        // de las doce apps que pasan por la puerta sin guardar nada en la bóveda.
        if (!opened.ok && opened.error === 'wrong' && !options.existing) {
          const empty = await vaultIsEmpty(f, base, state.vault_id, scopeHeader, options.signal);
          options.signal?.throwIfAborted();
          if (empty) reset = true;
        }
      }

      if (opened && !reset) {
        if (!opened.ok)
          throw new PqVaultError(
            opened.error,
            undefined,
            opened.error === 'wrong' ? seen : undefined,
          );
        secret = opened.secret;
        if (!identityBytes) {
          identityBytes = encoder.encode(secret.identity);
          // Verificar en el núcleo Go/Wasm que la identidad privada coincide con key_id y recipient.
          if (!(await matches(identityBytes, opened))) throw new PqVaultError('identity');
          remember = state;
        }
        keyId = opened.keyID;
        recipient = opened.recipient;
      } else if (options.existing) {
        throw new PqVaultError('missing');
      } else {
        // Primer uso o reinicio explícito: generar identidad ML-KEM-768 + X25519 en Go/Wasm.
        const created = await core.invoke<{
          profile: string;
          recipient: string;
          key_id: string;
          identity: Uint8Array;
        }>({ operation: 'identity.create' });
        options.signal?.throwIfAborted();
        if (created.profile !== pqVaultProfile || !(created.identity instanceof Uint8Array)) {
          throw new PqVaultError('unavailable');
        }
        identityBytes = created.identity.slice();
        created.identity.fill(0);
        const ownerRaw = crypto.getRandomValues(new Uint8Array(32));
        const ownerB64 = toBase64(ownerRaw);
        ownerRaw.fill(0);
        secret = {
          v: 1,
          profile: pqVaultProfile,
          identity: decoder.decode(identityBytes),
          owner_key: ownerB64,
        };
        // La clave de firma nace con la bóveda (ADR 0087). Si `registerSigningKey` es
        // `false` (Drive, ADR 0095) no se genera ni se registra; si el núcleo no la da,
        // la bóveda se crea igual y se añadirá cuando toque.
        const signing =
          options.registerSigningKey === false
            ? undefined
            : await createSigningKey(core).catch(() => undefined);
        if (signing) secret.signing_key = signing;
        const wrapped = await bridge.wrap(bridgeOpts, {
          tenant: scope.tenant,
          product: scope.product,
          profile: pqVaultProfile,
          keyID: created.key_id,
          recipient: created.recipient,
          secret,
        });
        options.signal?.throwIfAborted();
        // En un vaciado confirmado, con lo visto: si hay que volver a entrar, la
        // vuelta repite el vaciado contra esa misma bóveda, no contra la que haya.
        if (!wrapped.ok)
          throw new PqVaultError(wrapped.error, undefined, forceReset ? seen : undefined);
        // Con `release`, el mismo vaciado suelta la fuente del Drive (D17).
        const release = reset && forceReset ? options.release : undefined;
        const putKeys = (releasing: PqVaultRelease | undefined) =>
          f(`${base}/api/pq-vault/keys`, {
            method: 'PUT',
            credentials: 'same-origin',
            headers: {
              'content-type': 'application/json',
              [storageScopeHeader]: scopeHeader,
              ...(releasing ? { [sessionOwnerHeader]: releasing.session } : {}),
            },
            // Vaciar va con lo visto: si alguien publicó algo después (el recibo de
            // una importación, por ejemplo), el servidor no vacía nada.
            body: JSON.stringify({
              wrapper: wrapped.wrapper,
              set_active: true,
              reset,
              ...(reset ? { expect: seen } : {}),
              ...(releasing
                ? { release: { epoch: releasing.epoch, discard_private_writes: true } }
                : {}),
            }),
            ...(options.signal ? { signal: options.signal } : {}),
          });
        let putRes = await putKeys(release);
        // Un servicio anterior a D17 no conoce `release` (400 `bad_request`, sin tocar
        // nada): a un vaciado con `release` bien formado no le da ese 400 nadie más.
        // Se suelta por la ruta de siempre y se vacía después, con lo mismo visto.
        if (
          release?.apart &&
          putRes.status === 400 &&
          (await errorCode(putRes.clone())) === 'bad_request'
        ) {
          const outcome = await release.apart(options.signal);
          options.signal?.throwIfAborted();
          if (outcome === 'reauth') throw new PqVaultError('source_reauth', undefined, seen);
          if (outcome === 'stale') throw new PqVaultError('source_changed');
          if (outcome === 'merging') throw new PqVaultError('merging');
          if (outcome !== 'released') throw pqVaultUnavailable('source_release_apart');
          putRes = await putKeys(undefined);
        }
        if (!putRes.ok)
          throw await pqVaultFailure(putRes, 'keys_put', forceReset ? seen : undefined);
        const saved = (await putRes.json()) as PqVaultStateResponse;
        if (!saved.vault_id) throw pqVaultUnavailable('keys_put_no_vault');
        // La bóveda anterior ya no existe (se vació): lo que este equipo guardaba de
        // ella no lo abre nadie. Es limpieza: si falla, se va al cerrar sesión.
        if (state.vault_id && state.vault_id !== saved.vault_id)
          await new EncryptedOfflineValues(
            mirrorOwner(scope, state.vault_id),
            mirrorNamespace,
            () => true,
            options.offlinePort,
          )
            .destroy()
            .catch(() => {});
        remember = saved;
        currentState = saved;
        vaultId = saved.vault_id;
        keyId = created.key_id;
        recipient = created.recipient;
      }

      // Una bóveda de antes de la ADR 0087 gana su clave de firma: se vuelve a sellar
      // el mismo secreto con ella y se guarda el envoltorio. Nada de esto impide
      // abrir la bóveda: si falla, se intenta en la siguiente apertura. Con
      // `registerSigningKey === false` (Drive, ADR 0095) se omite por completo: ni
      // petición a Sytue ID ni trabajo ML-DSA-65 en el núcleo.
      const wantSigningKey = options.registerSigningKey !== false && !options.existing;
      if (!secret.signing_key && wantSigningKey) {
        // El envoltorio cambia: lo de antes ya no vale, y se recuerda en la siguiente.
        remember = null;
        secret = await addSigningKey({
          core,
          bridge,
          bridgeOpts,
          scope,
          keyId,
          recipient,
          secret,
          put: (wrapper) =>
            f(`${base}/api/pq-vault/keys`, {
              method: 'PUT',
              credentials: 'same-origin',
              headers: { 'content-type': 'application/json', [storageScopeHeader]: scopeHeader },
              body: JSON.stringify({ wrapper, set_active: true, reset: false }),
              ...(options.signal ? { signal: options.signal } : {}),
            }),
        }).catch(() => secret);
        options.signal?.throwIfAborted();
      }
      const signing: SigningKeyOutcome = options.existing
        ? { status: 'unavailable', check: 'signing_existing' }
        : options.registerSigningKey === false
          ? { status: 'unavailable', check: 'signing_skipped' }
          : secret.signing_key
            ? await registerSigningKey({
                core,
                scope,
                signingKey: secret.signing_key,
                handover: options.handover,
                rememberedSigning: known?.signing,
                call: (method, body) => {
                  const listed = method === 'GET' ? signingKeys : undefined;
                  if (!listed) return callSigningKey(method, body);
                  // Una sola vez: releer es preguntar de nuevo.
                  signingKeys = undefined;
                  return listed;
                },
              }).catch((error: unknown): SigningKeyOutcome => ({
                status: 'unavailable',
                // Con el código fijo del fallo cuando lo hay (`signing_failed_crypto_rejected`):
                // `signing_failed` a secas no decía si fue el núcleo, la red o Sytue ID.
                check:
                  error instanceof PqVaultError && error.check
                    ? error.check
                    : error instanceof Error && /^[a-z0-9_]{1,40}$/u.test(error.message)
                      ? `signing_failed_${error.message}`
                      : 'signing_failed',
              }))
            : { status: 'missing', check: 'signing_missing' };
      options.signal?.throwIfAborted();

      const hmacKey = await importHmacKey(secret.owner_key);
      options.signal?.throwIfAborted();
      const keptIdentity = identityBytes;
      identityBytes = undefined;
      // Recordamos también la clave pública de firma si acaba de calcularse para una
      // bóveda recordada sin ella, así la siguiente apertura de Mail no bloquea en WASM.
      const toRememberState =
        remember ?? (known && signing.signing && !known.signing ? currentState : null);
      if (toRememberState) void remembered.write(toRememberState, keyId, secret, signing.signing);
      const initialServerHead: MirrorServerHead | undefined =
        typeof currentState.version === 'number'
          ? {
              version: currentState.version,
              headSeq: currentState.head_seq,
              headEventId: currentState.head_event_id,
            }
          : undefined;
      const vault = new PqVault({
        scope,
        idOrigin: bootstrap.id_origin,
        vaultId,
        keyId,
        recipient,
        base,
        fetchImpl: f,
        core,
        lifetime,
        identityBytes: keptIdentity,
        hmacKey,
        offlinePort: options.offlinePort,
        signingKeyStatus: signing.status,
        signingKeyCheck: signing.check,
        signingKey: secret.signing_key,
        ingressRootKey: signing.signing?.rootKey,
        initialCopy: currentState.copy ?? null,
        initialServerHead,
        remembered,
      });
      const hasRecords = typeof currentState.head_seq === 'number' && currentState.head_seq > 0;
      if (scope.product !== 'notes' && (known || (!reset && !!state.vault_id && hasRecords))) {
        vault.warm();
      }
      if (known) {
        // Pedirlo arranca además el núcleo, que hará falta para lo primero que no esté ya
        // en este equipo. Un «no» no debería poder darse: si se da, ni se usa ni se guarda.
        void matches(keptIdentity, known).then(
          async (ok) => {
            if (ok) return;
            vault.close();
            await remembered.forget();
          },
          () => {}, // Se cerró antes, o el núcleo no arrancó: lo dirá quien lo use.
        );
        if (signing.verifyLater && signing.signing && secret.signing_key) {
          const expectedSigning = signing.signing;
          const rawSigning = encoder.encode(secret.signing_key);
          void core
            .invoke<{ key_id: string; ed25519?: unknown }>({
              operation: 'vault.signing.public',
              signing_key: rawSigning,
            })
            .then(
              async (own) => {
                const rootKey =
                  own?.ed25519 instanceof Uint8Array && own.ed25519.byteLength === 32
                    ? toBase64(own.ed25519).replace(/=+$/u, '')
                    : '';
                if (own?.key_id === expectedSigning.keyID && rootKey === expectedSigning.rootKey)
                  return;
                vault.close();
                await remembered.forget();
              },
              () => {},
            )
            .finally(() => rawSigning.fill(0));
        }
      }
      return vault;
    } catch (error) {
      identityBytes?.fill(0);
      lifetime.abort();
      core.close();
      throw error;
    }
  }

  /**
   * Repositorio completo (`StorageRepository`) respaldado por `age-MLKEM768-X25519-v1`
   * directo sobre `/api/pq-vault/records`, sin pasar por Synapse/Matrix.
   */
  storage(blobs?: StorageBlobPort): StorageRepository {
    return new StorageRepository(
      this.scope,
      this.recordTransport().transport,
      blobs,
      this.uploadCache,
    );
  }

  /** El destino de publicación de la bóveda: su sala y su «dispositivo». */
  get publicationTarget(): Readonly<StoragePublicationTarget> {
    return Object.freeze({ room_id: this.vaultId, device_id: `pq-${this.keyId.slice(0, 24)}` });
  }

  /** La marca de copia en curso leída al abrir la bóveda (sin repetir `GET /keys`). */
  initialCopyMarker(): PqVaultCopyMarker | null | undefined {
    if (this.closed || this.lifetime.signal.aborted) throw new MatrixSecurityError('device');
    return this.initialCopy;
  }

  /** La marca de copia en curso de esta bóveda, o `null` (ADR 0086). */
  async copyMarker(signal?: AbortSignal): Promise<PqVaultCopyMarker | null> {
    if (this.closed || this.lifetime.signal.aborted) throw new MatrixSecurityError('device');
    const marker = await readCopy(
      this.fetchImpl,
      this.base,
      encodeStorageScopeHeader(this.scope),
      signal,
    );
    this.initialCopy = marker;
    return marker;
  }

  /**
   * Retira una marca de copia ya caducada. Solo después de abrir la bóveda con
   * su recibo: la copia que la puso terminó o se paró, y la marca ya no dice nada.
   */
  async clearStaleCopy(signal?: AbortSignal, known?: PqVaultCopyMarker | null): Promise<void> {
    const marker = known !== undefined ? known : await this.copyMarker(signal);
    if (!marker || marker.active) return;
    await releaseCopy(
      this.fetchImpl,
      this.base,
      encodeStorageScopeHeader(this.scope),
      marker.id,
      signal,
    );
    this.initialCopy = null;
  }

  /** Se aborta al cerrar la bóveda: lo que dependa de ella se retira con ella. */
  get signal(): AbortSignal {
    return this.lifetime.signal;
  }

  /**
   * La raíz con la que la bóveda aparece ante el correo (Go `vaultproof.RootKey`):
   * la mitad Ed25519 de su clave de firma, en base64 sin relleno.
   */
  async ingressRootKey(signal?: AbortSignal): Promise<string> {
    if (this.closed || this.lifetime.signal.aborted) throw new MatrixSecurityError('device');
    if (!this.signingKey) throw new MatrixSecurityError('recovery');
    if (this.cachedIngressRootKey) return this.cachedIngressRootKey;
    const out = await this.core.invoke<{ ed25519: unknown }>(
      { operation: 'vault.signing.public', signing_key: this.signingKey.slice() },
      signal,
    );
    if (!(out?.ed25519 instanceof Uint8Array) || out.ed25519.byteLength !== 32)
      throw new MatrixSecurityError('unverified');
    const rootKey = toBase64(out.ed25519).replace(/=+$/u, '');
    this.cachedIngressRootKey = rootKey;
    return rootKey;
  }

  /** La identidad de la bóveda ante el correo (Go `vaultproof.UserID`). */
  get ingressUserID(): string {
    return pqVaultUserID(this.scope);
  }

  /**
   * Firma una acción de entrada del correo (ADR 0087) con la clave de la bóveda, en
   * el núcleo: `request` son los bytes `{expected, action}` del puerto
   * `ingress.action.sign`, tal cual. Sin clave registrada en Sytue ID no firma: el
   * servidor no la aceptaría.
   */
  async signIngressAction(
    request: Uint8Array,
    signal?: AbortSignal,
  ): Promise<Uint8Array<ArrayBuffer>> {
    if (this.closed || this.lifetime.signal.aborted) throw new MatrixSecurityError('device');
    if (!this.signingKey || this.signingKeyStatus !== 'registered')
      throw new MatrixSecurityError('recovery');
    const out = await this.core.invoke<{ proof: unknown }>(
      {
        operation: 'vault.ingress.sign',
        signing_key: this.signingKey.slice(),
        request: request.slice(),
      },
      signal,
    );
    if (!(out?.proof instanceof Uint8Array)) throw new MatrixSecurityError('unverified');
    const proof = new Uint8Array(out.proof);
    out.proof.fill(0);
    if (this.closed) {
      proof.fill(0);
      throw new MatrixSecurityError('device');
    }
    return proof;
  }

  /**
   * Lee un secreto con nombre: un registro `content` cifrado como los demás, escrito una
   * sola vez. `null` si no existe. Es Go `pqvault.leerSecreto`.
   */
  async readSecret(
    ref: VaultSecretRef,
    signal?: AbortSignal,
  ): Promise<Uint8Array<ArrayBuffer> | null> {
    const record = await this.recordTransport().find(ref.transaction, signal);
    if (!record) return null;
    if (
      record.object_id !== ref.object ||
      record.revision_id !== 'v1' ||
      record.role !== 'content' ||
      (record.previous ?? []).length
    )
      throw new MatrixSecurityError('unverified');
    return storageJSONBytes(record.payload, ref.maximum);
  }

  /**
   * Guarda un secreto con nombre. Es de una sola escritura: repetirla con los mismos
   * bytes no hace nada; con otros, falla.
   */
  async writeSecret(ref: VaultSecretRef, value: Uint8Array, signal?: AbortSignal): Promise<void> {
    if (value.byteLength > ref.maximum) throw new StorageRecordError();
    const records = this.recordTransport();
    const record = createStorageRecord(this.scope, ref.object, 'v1', 'content', value);
    try {
      await records.transport.put(ref.transaction, record, this.publicationTarget, signal);
    } catch (error) {
      // Un reintento tras una escritura que sí llegó choca con su propio cifrado:
      // vale si lo guardado es lo mismo.
      const saved = await this.readSecret(ref, signal).catch(() => null);
      if (!saved) throw error;
      const same = sameBytes(saved, value);
      saved.fill(0);
      if (!same) throw error;
    }
  }

  /** Un secreto de entrada del correo (ADR 0087), o `null` si no existe. */
  async readIngressSecret(
    name: string,
    signal?: AbortSignal,
  ): Promise<Uint8Array<ArrayBuffer> | null> {
    return this.readSecret(ingressSecret(name), signal);
  }

  /**
   * Guarda un secreto de entrada del correo: nunca se sustituye una clave con la que ya
   * se ha podido cifrar correo.
   */
  async writeIngressSecret(name: string, value: Uint8Array, signal?: AbortSignal): Promise<void> {
    await this.writeSecret(ingressSecret(name), value, signal);
  }

  private recordTransport(): {
    transport: StorageRecordTransport;
    find: (transaction: string, signal?: AbortSignal) => Promise<StorageRecord | null>;
  } {
    const assertOpen = (): void => {
      if (this.closed || this.lifetime.signal.aborted) throw new MatrixSecurityError('device');
    };
    assertOpen();
    const scopeHeader = encodeStorageScopeHeader(this.scope);

    const signProof = async (room: string, record: StorageRecord): Promise<Uint8Array> => {
      const digest = await computeRecordDigest(room, record, this.scope);
      const mac = new Uint8Array(
        await crypto.subtle.sign('HMAC', this.hmacKey, encoder.encode(vaultProofPrefix + digest)),
      );
      const proof: PqOwnerProof = {
        v: 1,
        alg: 'hmac-sha256',
        key_id: this.keyId,
        mac: toBase64(mac),
      };
      return encoder.encode(JSON.stringify(proof));
    };

    const verifyProof = async (
      room: string,
      record: StorageRecord,
      raw: unknown,
    ): Promise<void> => {
      if (!raw || typeof raw !== 'object' || Array.isArray(raw))
        throw new MatrixSecurityError('unverified');
      const proof = raw as Record<string, unknown>;
      if (
        proof.v !== 1 ||
        proof.alg !== 'hmac-sha256' ||
        typeof proof.key_id !== 'string' ||
        typeof proof.mac !== 'string'
      )
        throw new MatrixSecurityError('unverified');
      const digest = await computeRecordDigest(room, record, this.scope);
      const macBytes = fromBase64(proof.mac);
      const ok = await crypto.subtle.verify(
        'HMAC',
        this.hmacKey,
        macBytes,
        encoder.encode(vaultProofPrefix + digest),
      );
      if (!ok) throw new MatrixSecurityError('unverified');
    };

    const sendRaw = async (
      room: string,
      transaction: string,
      content: Record<string, unknown>,
      signal?: AbortSignal,
    ): Promise<MatrixReference> => {
      assertOpen();
      // Lo que se preguntó antes de publicar ya no es lo último.
      this.mirror?.dropWarm();
      const res = await this.fetchImpl(`${this.base}/api/pq-vault/records`, {
        method: 'POST',
        credentials: 'same-origin',
        headers: {
          'content-type': 'application/json',
          [storageScopeHeader]: scopeHeader,
        },
        body: JSON.stringify({
          vault_id: room,
          transaction_id: transaction,
          payload: content,
        }),
        ...(signal ? { signal } : {}),
      });
      if (!res.ok) {
        const code = await errorCode(res);
        // Otro dispositivo copia en la bóveda: nada se publicó; se dice tal cual.
        if (res.status === 409 && code === 'pq_vault_copy_in_progress')
          throw new PqVaultError('copy');
        throw recordHttpError('post', res.status, code);
      }
      const saved = (await res.json()) as PqVaultRecordResponse;
      if (saved.vault_id !== room || typeof saved.event_id !== 'string')
        throw new MatrixSecurityError('reference');
      this.writeCount++;
      return { room_id: saved.vault_id, event_id: saved.event_id };
    };

    const readRaw = async (reference: MatrixReference): Promise<Record<string, unknown>> => {
      assertOpen();
      const params = new URLSearchParams({ vault_id: reference.room_id });
      // El `$` del id (`$pqe_…`) va tal cual, que en una ruta es válido. Codificado
      // (`%24`) no llegaba: Astro descodifica la ruta con `decodeURI`, que deja los
      // reservados como están, y el BFF no reconocía `records/%24pqe_…` (404). Drive
      // se quedaba en `prepare/record.invalid` al releer lo que acababa de publicar.
      const res = await this.fetchImpl(
        `${this.base}/api/pq-vault/records/${encodeURIComponent(reference.event_id).replace(/%24/gu, '$')}?${params.toString()}`,
        {
          method: 'GET',
          credentials: 'same-origin',
          headers: { [storageScopeHeader]: scopeHeader },
        },
      );
      if (!res.ok) throw recordHttpError('get', res.status, await errorCode(res));
      const rec = (await res.json()) as PqVaultRecordResponse;
      if (
        rec.vault_id !== reference.room_id ||
        rec.event_id !== reference.event_id ||
        !rec.payload ||
        typeof rec.payload !== 'object'
      )
        throw new MatrixSecurityError('reference');
      return rec.payload;
    };

    // Otro cliente publicó ya este `transaction_id` (dos pestañas o dos equipos
    // importando a la vez): el servicio contesta 409 `conflict` porque el mismo registro,
    // cifrado otra vez, no es byte a byte el mismo. Si el que está es EL MISMO registro,
    // la publicación ya está hecha y vale la suya; si es otro, sigue siendo un fallo.
    // Antes Drive se quedaba en `prepare/record.invalid.post_409_conflict` (barrido de
    // producción, 2026-11-26).
    const yaPublicado = async (
      error: unknown,
      transaction: string,
      record: StorageRecord,
      signal?: AbortSignal,
    ): Promise<MatrixReference> => {
      const yaEsta =
        error instanceof StorageRecordError && error.check === 'post_409_conflict'
          ? await findPublished(transaction, signal).catch(() => null)
          : null;
      if (yaEsta && sameStorageRecord(yaEsta.record, record)) return yaEsta.reference;
      throw error;
    };

    const publication = this.publicationTarget;

    // El espejo es de la bóveda, no de cada repositorio que se le pida: uno solo.
    const mirror = (this.mirror ??= new VaultRecordMirror({
      vaultId: this.vaultId,
      scope: this.scope,
      store: this.mirrorStore,
      serverHead: this.initialServerHead,
      fetchPage: async (cursor, limit, minSeq) => {
        assertOpen();
        const params = new URLSearchParams({ vault_id: this.vaultId, limit: String(limit) });
        if (cursor) params.set('cursor', cursor);
        if (minSeq !== undefined && minSeq > 0) params.set('min_seq', String(minSeq));
        const res = await this.fetchImpl(`${this.base}/api/pq-vault/records?${params.toString()}`, {
          method: 'GET',
          credentials: 'same-origin',
          headers: { [storageScopeHeader]: scopeHeader },
        });
        if (!res.ok) throw recordHttpError('list', res.status, await errorCode(res));
        const page = (await res.json()) as PqVaultRecordPageResponse;
        return {
          entries: Array.isArray(page.entries) ? page.entries : [],
          next: page.next_cursor || null,
          ...(typeof page.version === 'number' ? { version: page.version } : {}),
        };
      },
      open: async (raw, sibling) => {
        assertOpen();
        const reference: MatrixReference = { room_id: raw.vault_id, event_id: raw.event_id };
        // Los fragmentos de un registro grande suelen venir en la misma página.
        const opened = await this.storagePq.open(raw.payload, reference, (ref) => {
          const here = ref.room_id === raw.vault_id ? sibling(ref.event_id) : undefined;
          return here ? Promise.resolve(here) : readRaw(ref);
        });
        if (!opened || 'fragment' in opened) return null;
        await verifyProof(reference.room_id, opened.record, opened.proof);
        this.readCount++;
        return opened.record;
      },
    }));

    const runExclusive = <T>(
      action: (signal: AbortSignal) => Promise<T>,
      parent?: AbortSignal,
    ): Promise<T> => {
      assertOpen();
      parent?.throwIfAborted();
      const prev = this.exclusiveQueue;
      let release!: () => void;
      this.exclusiveQueue = new Promise<void>((resolve) => {
        release = resolve;
      });
      // Cada turno es un trabajo propio. Con un nombre fijo, el segundo que llegaba
      // mientras corría el primero se rechazaba (`locked`) sin soltar su turno, y
      // todo lo exclusivo que viniera después esperaba para siempre.
      const turn = this.jobs.run(
        crypto.randomUUID(),
        async (child) => {
          try {
            await prev;
            child.throwIfAborted();
            assertOpen();
            return await action(child);
          } finally {
            release();
          }
        },
        parent,
      );
      // Si ni siquiera llegó a empezar (bóveda cerrada, señal ya abortada), el turno
      // se suelta igual cuando le toque.
      void turn.catch(() => {
        void prev.then(release, release);
      });
      return turn;
    };

    // Borrado definitivo (`POST …/erase`). El servidor no sabe qué registro es de índice
    // y borrar uno deja la bóveda sin abrir en todos los clientes, así que además del
    // tipo (`StorageErasable`) se comprueba aquí contra el historial ya recorrido.
    const erasure: StorageErasureTransport = {
      version: async (signal) => {
        assertOpen();
        const res = await this.fetchImpl(`${this.base}/api/pq-vault/keys`, {
          method: 'GET',
          credentials: 'same-origin',
          headers: { [storageScopeHeader]: scopeHeader },
          signal,
        });
        if (!res.ok) throw await pqVaultFailure(res, 'erase_keys');
        const state = (await res.json()) as PqVaultStateResponse;
        if (state.vault_id !== this.vaultId) throw new PqVaultError('changed');
        // Un servidor sin versión no puede asegurar que nadie escribió entre medias.
        if (typeof state.version !== 'number') throw pqVaultUnavailable('erase', 'version');
        return state.version;
      },
      parts: async (reference, record) => {
        assertOpen();
        if (record.payload.length <= maxWholePayload) return [reference];
        const payload = await readRaw(reference);
        return [reference, ...(await this.storagePq.fragmentsOf(payload, reference))];
      },
      send: async (request, signal) => {
        assertOpen();
        if (!(await mirror.onlyContent(request.records))) throw new StorageRecordError();
        const commits: { transaction_id: string; payload: Record<string, unknown> }[] = [];
        for (const { transaction, record } of request.commits) {
          const proof = await signProof(this.vaultId, record);
          try {
            await this.storagePq.write(
              this.vaultId,
              transaction,
              record,
              proof,
              (tx, payload) => {
                // Un commit `deleted` es mínimo: si no cupiera entero, sus fragmentos no
                // irían en la misma transacción que el borrado.
                if (tx !== transaction) throw new StorageRecordError();
                commits.push({ transaction_id: tx, payload });
                return Promise.resolve({ room_id: this.vaultId, event_id: '$pending' });
              },
              readRaw,
            );
          } finally {
            proof.fill(0);
          }
        }
        signal.throwIfAborted();
        mirror.dropWarm();
        const res = await this.fetchImpl(`${this.base}/api/pq-vault/erase`, {
          method: 'POST',
          credentials: 'same-origin',
          headers: { 'content-type': 'application/json', [storageScopeHeader]: scopeHeader },
          body: JSON.stringify({
            vault_id: this.vaultId,
            version: request.version,
            commits,
            records: request.records,
            blobs: request.blobs,
            ...(request.source.length > 0 ? { source: request.source } : {}),
          }),
          signal,
        });
        if (!res.ok) throw await pqVaultFailure(res, 'erase');
        const done = (await res.json()) as {
          version?: unknown;
          commits?: unknown;
          source_retained?: unknown;
        };
        if (
          typeof done.version !== 'number' ||
          !Array.isArray(done.commits) ||
          done.commits.length !== commits.length ||
          (done.source_retained !== undefined &&
            (typeof done.source_retained !== 'number' ||
              !Number.isSafeInteger(done.source_retained) ||
              done.source_retained < 0))
        )
          throw pqVaultUnavailable('erase', 'answer');
        this.writeCount += commits.length;
        const sourceRetained = typeof done.source_retained === 'number' ? done.source_retained : 0;
        return { version: done.version, ...(sourceRetained > 0 ? { sourceRetained } : {}) };
      },
      forget: (events) => mirror.erase(events),
    };

    const transport: StorageRecordTransport = {
      rooms: [this.vaultId],
      publication,
      erasure,
      assertOpen,
      prepare: (signal) => {
        signal.throwIfAborted();
        assertOpen();
        return Promise.resolve();
      },
      recoverable: (target, signal) => {
        signal.throwIfAborted();
        assertOpen();
        if (target.room_id !== this.vaultId || target.device_id !== publication.device_id)
          return Promise.reject(new MatrixSecurityError('room'));
        return Promise.resolve();
      },
      exclusive: runExclusive,
      run: (name, task, parent) => this.jobs.run(name, task, parent),
      put: async (transaction, record, target, signal) => {
        assertOpen();
        const room = target?.room_id ?? this.vaultId;
        if (room !== this.vaultId) throw new MatrixSecurityError('room');
        const proof = await signProof(room, record);
        try {
          return await this.storagePq.write(
            room,
            transaction,
            record,
            proof,
            (tx, content) => sendRaw(room, tx, content, signal),
            readRaw,
          );
        } catch (error) {
          return await yaPublicado(error, transaction, record, signal);
        } finally {
          proof.fill(0);
        }
      },
      putAuthorized: async (transaction, record, target, policy, signal) => {
        assertOpen();
        if (target.room_id !== this.vaultId || target.device_id !== publication.device_id)
          throw new MatrixSecurityError('room');
        const proof = await signProof(this.vaultId, record);
        try {
          return await this.storagePq.write(
            this.vaultId,
            transaction,
            record,
            proof,
            async (tx, content) => {
              const current = signal ?? policy.signal;
              policy.assertOpen();
              await policy.authorize(tx, target, current);
              return sendRaw(this.vaultId, tx, content, current);
            },
            readRaw,
          );
        } catch (error) {
          return await yaPublicado(error, transaction, record, signal ?? policy.signal);
        } finally {
          proof.fill(0);
        }
      },
      read: async (reference) => {
        assertOpen();
        if (reference.room_id !== this.vaultId) throw new MatrixSecurityError('room');
        // Un registro no cambia nunca: el que ya se abrió y se comprobó (al recorrer
        // el historial o al leerlo antes) no se vuelve a pedir ni a descifrar.
        const known = mirror.get(reference.event_id);
        if (known) return known;
        const payload = await readRaw(reference);
        const opened = await this.storagePq.open(payload, reference, readRaw);
        if (!opened || 'fragment' in opened) throw new StorageRecordError();
        await verifyProof(reference.room_id, opened.record, opened.proof);
        this.readCount++;
        mirror.remember(reference.event_id, opened.record);
        return opened.record;
      },
      history: async (room, cursor, limit) => {
        assertOpen();
        if (room !== this.vaultId) throw new MatrixSecurityError('room');
        const page = await mirror.history(cursor, limit);
        assertOpen();
        return page;
      },
    };

    // El registro publicado con ese `transaction_id`, abierto y comprobado, con su
    // referencia; `null` si no hay ninguno.
    const findPublished = async (
      transaction: string,
      signal?: AbortSignal,
    ): Promise<{ record: StorageRecord; reference: MatrixReference } | null> => {
      assertOpen();
      const params = new URLSearchParams({ vault_id: this.vaultId, transaction_id: transaction });
      const res = await this.fetchImpl(`${this.base}/api/pq-vault/records?${params.toString()}`, {
        method: 'GET',
        credentials: 'same-origin',
        headers: { [storageScopeHeader]: scopeHeader },
        ...(signal ? { signal } : {}),
      });
      if (!res.ok) throw recordHttpError('find', res.status, await errorCode(res));
      const page = (await res.json()) as PqVaultRecordPageResponse;
      const entries = Array.isArray(page.entries) ? page.entries : [];
      if (entries.length === 0) return null;
      const item = entries[0]!;
      if (entries.length !== 1 || item.vault_id !== this.vaultId)
        throw new MatrixSecurityError('reference');
      const reference: MatrixReference = { room_id: item.vault_id, event_id: item.event_id };
      const opened = await this.storagePq.open(item.payload, reference, readRaw);
      if (!opened || 'fragment' in opened) throw new StorageRecordError();
      await verifyProof(reference.room_id, opened.record, opened.proof);
      return { record: opened.record, reference };
    };
    const find = async (transaction: string, signal?: AbortSignal): Promise<StorageRecord | null> =>
      (await findPublished(transaction, signal))?.record ?? null;

    return { transport, find };
  }

  close(): void {
    if (this.closed) return;
    this.closed = true;
    this.lifetime.abort();
    void this.jobs.close();
    this.identityBytes.fill(0);
    this.signingKey?.fill(0);
    this.storagePq.close();
    this.uploadCache.close();
    this.mirrorStore.close();
    this.mirror?.close();
    this.core.close();
  }

  async closeAndDrain(): Promise<void> {
    // Lo último que entró en el espejo se guarda antes de cerrar su almacén.
    await this.mirror?.flush();
    this.close();
    await Promise.all([this.jobs.close(), this.core.closeAndDrain()]);
  }
}
