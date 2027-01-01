/* SPDX-License-Identifier: Apache-2.0 */
/**
 * The Sytue ID bridge (ADR 0084, 0085): a hidden iframe of `id.<apex>` that answers only
 * this origin, by postMessage. It holds the unlock key of the person's Sytue ID sign-in in
 * this browser as a non-extractable key and never hands it out: this page asks it to
 * open (or seal) the recovery-key wrapper of one of the person's Matrix accounts and gets
 * only that result back. No app, and no script injected into one, can read the unlock
 * key; no server ever sees it.
 *
 * One sign-in in Sytue ID unlocks every app of this browser: the suite's subdomains are
 * one site, so the iframe sees the storage the Sytue ID sign-in page wrote.
 */
import type { RecoveryWrapper } from './recovery-wrap.js';

/** The bridge protocol this page speaks; an older bridge (which handed the key out) is not used. */
export const unlockBridgeVersion = 2;

/**
 * - `signin`: this browser has no unlock key from Sytue ID for this person.
 * - `wrong`: the account's wrappers were sealed with an unlock key the person no longer has.
 * - `account`: the bridge refuses this account for this app (not the person's, or another product's).
 * - `busy`: too many operations in a second.
 * - `unavailable`: no answer, an older bridge, or the operation failed.
 */
export type UnlockBridgeError = 'signin' | 'wrong' | 'account' | 'busy' | 'unavailable';

export interface UnlockBridgeOptions {
  /** `https://id.<apex>`. */
  idOrigin: string;
  /** The Sytue ID subject whose key is used. */
  subject: string;
  timeoutMs?: number;
  /** Test seams; the page's own by default. */
  win?: Pick<Window, 'addEventListener' | 'removeEventListener' | 'location'>;
  doc?: Pick<Document, 'createElement' | 'body'>;
}

type Answer = { ok: true; data: Record<string, unknown> } | { ok: false; error: UnlockBridgeError };

const errors: readonly UnlockBridgeError[] = ['signin', 'wrong', 'account', 'busy', 'unavailable'];

/*
 * THE WAY BACK FROM A SIGN-IN (bridge.js, `handoff`). Safari keeps what an iframe stores
 * apart for every ORIGIN that embeds it, so the bridge inside this app does not see the
 * unlock key the relay left in Sytue ID's own window: after signing in, the app asked to
 * sign in again, forever (production, v3.21.0). When the bridge has no key it answers
 * `signin` with the public half of a one-time key of its own (`handoff_key`); the app
 * takes it to the sign-in (`/auth/login?unlock=1&key=…`) and the relay sends the unlock
 * key back sealed for it, in the FRAGMENT of the return (`#sytue_unlock=…`: no server
 * sees it). This page cannot open it; it hands it to its bridge with the next request.
 */
const keyOperations: ReadonlySet<string> = new Set([
  'sytue-e2e-unwrap',
  'sytue-e2e-wrap',
  'sytue-e2e-vault-unwrap',
  'sytue-e2e-vault-wrap',
]);
const handoffShape = /^[A-Za-z0-9_-]{1,16384}$/;
const handoffKeyShape = /^[A-Za-z0-9_-]{87}$/;
let handoff: string | null = null;
let handoffKey = '';

/*
 * «SEGUIR SIN DESBLOQUEAR» (D4). Cuando la persona elige entrar en la app sin abrir sus
 * datos cifrados —el aviso del relevo, o el alta de una passkey sin PRF—, Sytue ID
 * vuelve con `#sytue_unlock_skip=1` en el fragmento (entregarCodigo y relevoPage en
 * services/id/internal/http/desbloqueo.go). La puerta lo lee para no volver sola a
 * Sytue ID (PqVaultGate, `autoSignIn`): sin la marca, pasados los minutos de su
 * ventana, la app mandaba otra vez al inicio de sesión y al mismo aviso, en bucle.
 *
 * Una clave PROPIA y no un valor de `sytue_unlock`: «skip» cuadra con `handoffShape`,
 * y una versión de esta página que no conociera la marca la habría tomado por la
 * entrega sellada y se la habría pasado a su puente. Con otra clave, esa versión la
 * ignora.
 */
const skipParam = 'sytue_unlock_skip';
let skipped = false;

/**
 * Takes the sealed return of a Sytue ID sign-in out of this page's address, so that
 * nothing (history, a copied link) keeps it. Runs once when this module loads.
 * Also takes the mark of a return without unlocking (`sytue_unlock_skip`).
 */
export function takeHandoff(
  loc: Pick<Location, 'hash' | 'pathname' | 'search'> | undefined = typeof location !== 'undefined'
    ? location
    : undefined,
  hist: Pick<History, 'replaceState' | 'state'> | undefined = typeof history !== 'undefined'
    ? history
    : undefined,
): void {
  if (!loc?.hash) return;
  const params = new URLSearchParams(loc.hash.slice(1));
  const blob = params.get('sytue_unlock');
  const skip = params.get(skipParam);
  if (!blob && skip === null) return;
  if (blob && handoffShape.test(blob)) handoff = blob;
  if (skip === '1') skipped = true;
  params.delete('sytue_unlock');
  params.delete(skipParam);
  const rest = params.toString();
  try {
    hist?.replaceState(hist.state, '', loc.pathname + loc.search + (rest ? '#' + rest : ''));
  } catch {
    // An address that cannot be rewritten keeps working; the return is still taken.
  }
}
takeHandoff();

/**
 * Si esta página llegó de Sytue ID con la persona eligiendo seguir sin desbloquear.
 * Una sola lectura: quien la toma (la puerta) la guarda para su pestaña y su producto.
 */
export function takeUnlockSkip(): boolean {
  const value = skipped;
  skipped = false;
  return value;
}

/** The bridge's one-time public key for the next sign-in, if it asked for one. */
export function bridgeHandoffKey(): string {
  return handoffKey;
}

const bridgeIdleMs = 15_000;

interface PooledBridge {
  readonly idOrigin: string;
  readonly frame: HTMLIFrameElement;
  readonly win: Pick<Window, 'addEventListener' | 'removeEventListener' | 'location'>;
  readonly listen: (event: MessageEvent) => void;
  ready: boolean;
  readonly waitingReady: Array<() => void>;
  readonly pending: Map<string, (data: Record<string, unknown>) => void>;
  idleTimer: ReturnType<typeof setTimeout> | undefined;
}

const pooledBridges = new Map<string, PooledBridge>();
let pagehideBound = false;

function teardownBridge(origin: string): void {
  const entry = pooledBridges.get(origin);
  if (!entry) return;
  pooledBridges.delete(origin);
  if (entry.idleTimer !== undefined) clearTimeout(entry.idleTimer);
  entry.win.removeEventListener('message', entry.listen);
  entry.frame.remove();
  for (const finish of entry.pending.values()) finish({ ok: false, error: 'unavailable' });
  entry.pending.clear();
  entry.waitingReady.length = 0;
}

/** Cierra los iframes calientes del puente (p. ej. al cerrar sesión). */
export function closeUnlockBridge(): void {
  for (const origin of pooledBridges.keys()) teardownBridge(origin);
}

function scheduleBridgeIdle(entry: PooledBridge): void {
  if (entry.idleTimer !== undefined) clearTimeout(entry.idleTimer);
  entry.idleTimer = undefined;
  if (entry.pending.size > 0) return;
  entry.idleTimer = setTimeout(() => teardownBridge(entry.idOrigin), bridgeIdleMs);
  (entry.idleTimer as { unref?: () => void }).unref?.();
}

function getOrCreateBridge(idOrigin: string): PooledBridge {
  const existing = pooledBridges.get(idOrigin);
  if (existing && existing.frame.isConnected && existing.frame.contentWindow) {
    if (existing.idleTimer !== undefined) {
      clearTimeout(existing.idleTimer);
      existing.idleTimer = undefined;
    }
    return existing;
  }
  if (existing) teardownBridge(idOrigin);
  if (!pagehideBound && typeof window !== 'undefined') {
    pagehideBound = true;
    window.addEventListener('pagehide', closeUnlockBridge);
  }
  const frame = document.createElement('iframe');
  const entry: PooledBridge = {
    idOrigin,
    frame,
    win: window,
    listen: () => {},
    ready: false,
    waitingReady: [],
    pending: new Map(),
    idleTimer: undefined,
  };
  const listen = (event: MessageEvent) => {
    if (event.origin !== idOrigin || event.source !== frame.contentWindow) return;
    const data = event.data as Record<string, unknown> | null;
    if (!data || typeof data !== 'object') return;
    if (data.type === 'sytue-e2e-ready') {
      if (data.v !== unlockBridgeVersion) {
        teardownBridge(idOrigin);
        return;
      }
      entry.ready = true;
      const queued = entry.waitingReady.splice(0, entry.waitingReady.length);
      for (const send of queued) send();
    } else if (data.type === 'sytue-e2e-result' && typeof data.id === 'string') {
      const resolve = entry.pending.get(data.id);
      if (!resolve) return;
      entry.pending.delete(data.id);
      resolve(data);
      scheduleBridgeIdle(entry);
    }
  };
  (entry as { listen: (event: MessageEvent) => void }).listen = listen;
  window.addEventListener('message', listen);
  frame.hidden = true;
  frame.setAttribute('aria-hidden', 'true');
  frame.tabIndex = -1;
  frame.src =
    window.location.origin === idOrigin
      ? `${idOrigin}/e2e/cuenta`
      : `${idOrigin}/e2e/bridge?o=${encodeURIComponent(window.location.origin)}`;
  document.body.appendChild(frame);
  pooledBridges.set(idOrigin, entry);
  return entry;
}

/** Asks the bridge, reusing a warm iframe in the real browser (tears down on idle/logout). */
function ask(options: UnlockBridgeOptions, request: Record<string, unknown>): Promise<Answer> {
  const unavailable: Answer = { ok: false, error: 'unavailable' };
  const useCustom = options.win !== undefined || options.doc !== undefined;
  const win = options.win ?? (typeof window !== 'undefined' ? window : undefined);
  const doc = options.doc ?? (typeof document !== 'undefined' ? document : undefined);
  if (!win || !doc?.body) return Promise.resolve(unavailable);
  let idOrigin: string;
  try {
    idOrigin = new URL(options.idOrigin).origin;
  } catch {
    return Promise.resolve(unavailable);
  }
  const carries = keyOperations.has(request.type as string) ? handoff : null;
  if (!useCustom) {
    const entry = getOrCreateBridge(idOrigin);
    return new Promise((resolve) => {
      const id = crypto.randomUUID();
      let done = false;
      const finish = (value: Answer) => {
        if (done) return;
        done = true;
        clearTimeout(timer);
        entry.pending.delete(id);
        scheduleBridgeIdle(entry);
        resolve(value);
      };
      const handle = (data: Record<string, unknown>) => {
        if (carries && handoff === carries && data.error !== 'busy') handoff = null;
        if (typeof data.handoff_key === 'string' && handoffKeyShape.test(data.handoff_key))
          handoffKey = data.handoff_key;
        if (data.ok === true) finish({ ok: true, data });
        else
          finish({
            ok: false,
            error: errors.includes(data.error as UnlockBridgeError)
              ? (data.error as UnlockBridgeError)
              : 'unavailable',
          });
      };
      const send = () => {
        if (done) return;
        entry.frame.contentWindow?.postMessage(
          { ...request, ...(carries ? { handoff: carries } : {}), id, sub: options.subject },
          idOrigin,
        );
      };
      const timer = setTimeout(() => {
        teardownBridge(idOrigin);
        finish(unavailable);
      }, options.timeoutMs ?? 8000);
      entry.pending.set(id, handle);
      if (entry.ready) send();
      else entry.waitingReady.push(send);
    });
  }
  return new Promise((resolve) => {
    const frame = doc.createElement('iframe');
    const id = crypto.randomUUID();
    let done = false;
    const finish = (value: Answer) => {
      if (done) return;
      done = true;
      clearTimeout(timer);
      win.removeEventListener('message', listen);
      frame.remove();
      resolve(value);
    };
    // Only the bridge's own window, from Sytue ID's exact origin, is listened to.
    const listen = (event: MessageEvent) => {
      if (event.origin !== idOrigin || event.source !== frame.contentWindow) return;
      const data = event.data as Record<string, unknown> | null;
      if (!data || typeof data !== 'object') return;
      if (data.type === 'sytue-e2e-ready') {
        // A bridge from before ADR 0085 would hand the unlock key out: not spoken to.
        if (data.v !== unlockBridgeVersion) {
          finish(unavailable);
          return;
        }
        frame.contentWindow?.postMessage(
          { ...request, ...(carries ? { handoff: carries } : {}), id, sub: options.subject },
          idOrigin,
        );
      } else if (data.type === 'sytue-e2e-result' && data.id === id) {
        // The bridge answered: keep the handoff only if rate-limited before the bridge read it.
        if (carries && handoff === carries && data.error !== 'busy') handoff = null;
        if (typeof data.handoff_key === 'string' && handoffKeyShape.test(data.handoff_key))
          handoffKey = data.handoff_key;
        if (data.ok === true) finish({ ok: true, data });
        else
          finish({
            ok: false,
            error: errors.includes(data.error as UnlockBridgeError)
              ? (data.error as UnlockBridgeError)
              : 'unavailable',
          });
      }
    };
    const timer = setTimeout(() => finish(unavailable), options.timeoutMs ?? 8000);
    win.addEventListener('message', listen);
    frame.hidden = true;
    frame.setAttribute('aria-hidden', 'true');
    frame.tabIndex = -1;
    // «Mi cuenta» se sirve en el propio origen de Sytue ID: su puente es /e2e/cuenta.
    frame.src =
      win.location.origin === idOrigin
        ? `${idOrigin}/e2e/cuenta`
        : `${idOrigin}/e2e/bridge?o=${encodeURIComponent(win.location.origin)}`;
    doc.body.appendChild(frame);
  });
}

export type UnwrapResult =
  | { ok: true; recoveryKey: string; kind: RecoveryWrapper['kind'] }
  | { ok: false; error: UnlockBridgeError };

/** Opens one of the account's wrappers in Sytue ID's origin; only the recovery key comes back. */
export async function unwrapInBridge(
  options: UnlockBridgeOptions,
  input: { account: string; wrappers: readonly RecoveryWrapper[] },
): Promise<UnwrapResult> {
  const answer = await ask(options, {
    type: 'sytue-e2e-unwrap',
    account: input.account,
    wrappers: input.wrappers.slice(0, 32),
  });
  if (!answer.ok) return answer;
  const { recovery_key: recoveryKey, kind } = answer.data;
  if (
    typeof recoveryKey !== 'string' ||
    (kind !== 'sytue-id' && kind !== 'password' && kind !== 'passkey')
  )
    return { ok: false, error: 'unavailable' };
  return { ok: true, recoveryKey, kind };
}

export type WrapResult =
  { ok: true; wrapper: RecoveryWrapper; legacy: boolean } | { ok: false; error: UnlockBridgeError };

/** Seals the account's recovery key in Sytue ID's origin; only the (public) wrapper comes back. */
export async function wrapInBridge(
  options: UnlockBridgeOptions,
  input: { account: string; keyID: string; recoveryKey: string },
): Promise<WrapResult> {
  const answer = await ask(options, {
    type: 'sytue-e2e-wrap',
    account: input.account,
    key_id: input.keyID,
    recovery_key: input.recoveryKey,
  });
  if (!answer.ok) return answer;
  const wrapper = answer.data.wrapper as RecoveryWrapper | undefined;
  if (
    !wrapper ||
    wrapper.v !== 1 ||
    wrapper.kind !== 'sytue-id' ||
    wrapper.key_id !== input.keyID ||
    wrapper.credential_id !== '' ||
    wrapper.kdf?.alg !== 'sytue-id-unlock-hkdf-sha256' ||
    typeof wrapper.kdf.hint !== 'string' ||
    typeof wrapper.nonce !== 'string' ||
    typeof wrapper.ciphertext !== 'string'
  )
    return { ok: false, error: 'unavailable' };
  return {
    ok: true,
    wrapper: {
      v: 1,
      kind: 'sytue-id',
      key_id: wrapper.key_id,
      credential_id: '',
      kdf: { alg: 'sytue-id-unlock-hkdf-sha256', hint: wrapper.kdf.hint },
      nonce: wrapper.nonce,
      ciphertext: wrapper.ciphertext,
    },
    legacy: answer.data.legacy === true,
  };
}

/** Drops what opens the ADR 0082 wrappers once they have been moved to the new kind. */
export async function forgetLegacyMaterial(options: UnlockBridgeOptions): Promise<void> {
  await ask(options, { type: 'sytue-e2e-forget-legacy' });
}

export type PasswordEnvelopeResult =
  { ok: true; envelope: Record<string, unknown> } | { ok: false; error: UnlockBridgeError };

/**
 * «Mi cuenta» only: the Sytue ID envelope of the unlock key for the NEW password, sealed
 * in Sytue ID's origin when the CURRENT one opens the envelope this browser holds. It
 * goes to the service with the password change, which keeps it only if the change
 * succeeds: from then on the new password unlocks everywhere (ADR 0085). Anyone who
 * knows the current password could open the envelope already; anyone else gets nothing.
 */
export async function passwordEnvelopeInBridge(
  options: UnlockBridgeOptions,
  input: { current: string; next: string },
): Promise<PasswordEnvelopeResult> {
  const answer = await ask(
    { ...options, timeoutMs: options.timeoutMs ?? 30000 },
    { type: 'sytue-e2e-password', current: input.current, next: input.next },
  );
  if (!answer.ok) return answer;
  const envelope = answer.data.envelope as Record<string, unknown> | undefined;
  if (
    !envelope ||
    envelope.v !== 1 ||
    envelope.kind !== 'password' ||
    envelope.credential_id !== '' ||
    typeof envelope.hint !== 'string' ||
    typeof envelope.nonce !== 'string' ||
    typeof envelope.ciphertext !== 'string' ||
    !envelope.kdf ||
    typeof envelope.kdf !== 'object'
  )
    return { ok: false, error: 'unavailable' };
  return { ok: true, envelope };
}

export const pqVaultProfile = 'age-MLKEM768-X25519-v1' as const;

export interface PqVaultSecret {
  v: 1;
  profile: typeof pqVaultProfile;
  identity: string;
  owner_key: string;
  /**
   * The vault's hybrid signing key (ADR 0087, Ed25519 + ML-DSA-65): its two 32-byte
   * seeds in base64. Optional: vaults sealed before it do not have one.
   */
  signing_key?: string;
}

const signingKeyShape = /^[A-Za-z0-9+/]{86}==$/;

export interface PqVaultWrapper {
  v: 1;
  kind: 'sytue-id';
  profile: typeof pqVaultProfile;
  key_id: string;
  recipient: string;
  kdf: { alg: 'sytue-id-unlock-hkdf-sha256'; hint: string };
  nonce: string;
  ciphertext: string;
}

export type VaultUnwrapResult =
  | {
      ok: true;
      secret: PqVaultSecret;
      keyID: string;
      recipient: string;
      profile: typeof pqVaultProfile;
    }
  | { ok: false; error: UnlockBridgeError };

export type VaultWrapResult =
  { ok: true; wrapper: PqVaultWrapper } | { ok: false; error: UnlockBridgeError };

export function isPqVaultSecret(value: unknown): value is PqVaultSecret {
  if (!value || typeof value !== 'object') return false;
  const s = value as Record<string, unknown>;
  return (
    s.v === 1 &&
    s.profile === pqVaultProfile &&
    typeof s.identity === 'string' &&
    s.identity.length > 0 &&
    typeof s.owner_key === 'string' &&
    s.owner_key.length > 0 &&
    (s.signing_key === undefined ||
      (typeof s.signing_key === 'string' && signingKeyShape.test(s.signing_key)))
  );
}

/** Opens a direct PQ vault wrapper (ADR 0086) in Sytue ID's origin. */
export async function unwrapVaultInBridge(
  options: UnlockBridgeOptions,
  input: { tenant: string; product: string; wrappers: readonly PqVaultWrapper[] },
): Promise<VaultUnwrapResult> {
  const answer = await ask(options, {
    type: 'sytue-e2e-vault-unwrap',
    tenant: input.tenant,
    product: input.product,
    wrappers: input.wrappers.slice(0, 32),
  });
  if (!answer.ok) return answer;
  const { secret, key_id: keyID, recipient, profile } = answer.data;
  if (
    !isPqVaultSecret(secret) ||
    typeof keyID !== 'string' ||
    !keyID ||
    typeof recipient !== 'string' ||
    !recipient ||
    profile !== pqVaultProfile
  )
    return { ok: false, error: 'unavailable' };
  return { ok: true, secret, keyID, recipient, profile };
}

/** Wraps a direct PQ vault identity + owner key (ADR 0086) in Sytue ID's origin. */
export async function wrapVaultInBridge(
  options: UnlockBridgeOptions,
  input: {
    tenant: string;
    product: string;
    profile: typeof pqVaultProfile;
    keyID: string;
    recipient: string;
    secret: PqVaultSecret;
  },
): Promise<VaultWrapResult> {
  const answer = await ask(options, {
    type: 'sytue-e2e-vault-wrap',
    tenant: input.tenant,
    product: input.product,
    profile: input.profile,
    key_id: input.keyID,
    recipient: input.recipient,
    secret: input.secret,
  });
  if (!answer.ok) return answer;
  const wrapper = answer.data.wrapper as PqVaultWrapper | undefined;
  if (
    !wrapper ||
    wrapper.v !== 1 ||
    wrapper.kind !== 'sytue-id' ||
    wrapper.profile !== pqVaultProfile ||
    wrapper.key_id !== input.keyID ||
    wrapper.recipient !== input.recipient ||
    wrapper.kdf?.alg !== 'sytue-id-unlock-hkdf-sha256' ||
    typeof wrapper.kdf.hint !== 'string' ||
    typeof wrapper.nonce !== 'string' ||
    typeof wrapper.ciphertext !== 'string'
  )
    return { ok: false, error: 'unavailable' };
  return {
    ok: true,
    wrapper: {
      v: 1,
      kind: 'sytue-id',
      profile: pqVaultProfile,
      key_id: wrapper.key_id,
      recipient: wrapper.recipient,
      kdf: { alg: 'sytue-id-unlock-hkdf-sha256', hint: wrapper.kdf.hint },
      nonce: wrapper.nonce,
      ciphertext: wrapper.ciphertext,
    },
  };
}
