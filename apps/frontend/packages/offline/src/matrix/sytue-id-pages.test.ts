/* SPDX-License-Identifier: Apache-2.0 */
/**
 * The browser scripts of the Sytue ID pages (ADR 0084, 0085): login, relay and bridge.
 * They are plain scripts served inline by the Go service, so this test loads them
 * as the browser would and checks them against the shared Go vectors
 * (apps/nucleo/recoverywrap/testdata/desbloqueo.json), checks what they send
 * to the server (only the salt request and envelopes the server cannot open), what
 * they keep in this browser (non-extractable keys and ciphertext only) and what the
 * bridge hands to an app (never the unlock key).
 */
import { beforeAll, describe, expect, test } from 'bun:test';
import { readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { openRecoveryWrapper, type RecoveryWrapper } from './recovery-wrap.js';

const pages = join(import.meta.dir, '../../../../../../services/id/internal/http/e2e');
const source = (name: string) => readFileSync(join(pages, name), 'utf8');

interface Envelope {
  v: 1;
  kind: 'password' | 'passkey';
  credential_id: string;
  kdf: Record<string, unknown>;
  hint: string;
  nonce: string;
  ciphertext: string;
}
interface Vectors {
  unlock_key: string;
  hint: string;
  user_id: string;
  password: string;
  password_kek: string;
  password_envelope: Envelope;
  credential_id: string;
  prf_input: string;
  prf_output: string;
  passkey_kek: string;
  passkey_envelope: Envelope;
  native: {
    app: { d: string; x: string; y: string };
    app_public: string;
    ephemeral: { d: string; x: string; y: string };
    nonce: string;
    plaintext: string;
    blob: string;
    info: string;
  };
  legacy_password_ikm: string;
  account: string;
  key_id: string;
  recovery_key: string;
  sytue_id_wrapper: RecoveryWrapper;
}
const vectors = JSON.parse(
  readFileSync(
    join(import.meta.dir, '../../../../../nucleo/recoverywrap/testdata/desbloqueo.json'),
    'utf8',
  ),
) as Vectors;

const b64 = (bytes: Uint8Array) => Buffer.from(bytes).toString('base64');
const unb64 = (s: string) => new Uint8Array(Buffer.from(s, 'base64'));
const hex = (bytes: Uint8Array) => Buffer.from(bytes).toString('hex');
const b64u = (bytes: Uint8Array) => Buffer.from(bytes).toString('base64url');

type Listener = (event: unknown) => void;
interface FakeWindow extends Record<string, unknown> {
  listeners: Record<string, Listener[]>;
  addEventListener: (type: string, fn: Listener) => void;
}
type Store = {
  get: (k: string) => Promise<unknown>;
  put: (k: string, v: unknown) => Promise<void>;
  putIfAbsent: (k: string, v: unknown) => Promise<unknown>;
  del: (k: string) => Promise<void>;
  keys: () => Promise<string[]>;
  clear: () => Promise<void>;
};
interface E2E {
  store: Store;
  hint: (key: Uint8Array) => Promise<Uint8Array>;
  passwordIKM: (pw: string, kdf: Record<string, unknown>) => Promise<Uint8Array>;
  passwordKEK: (pw: string, kdf: Record<string, unknown>) => Promise<CryptoKey>;
  passkeyKEK: (prf: Uint8Array) => Promise<CryptoKey>;
  passkeyPRFInput: () => Promise<Uint8Array>;
  sealEnvelope: (o: Record<string, unknown>) => Promise<Envelope>;
  openEnvelope: (kek: CryptoKey, user: string, env: Envelope) => Promise<Uint8Array>;
  sealDelivery: (
    pub: string,
    payload: unknown,
    eph?: { d: string; x: string; y: string },
    nonce?: Uint8Array,
  ) => Promise<string>;
  derivePassword: (email: string, pw: string, f: typeof fetch) => Promise<Record<string, unknown>>;
  rememberPasskey: (credential: unknown) => Promise<void>;
  relay: (cfg: Record<string, unknown>, opts?: Record<string, unknown>) => Promise<RelayResult>;
  bridge: (cfg: Record<string, unknown>, win: FakeWindow, now?: () => number) => boolean;
  saveUnlock: (sub: string, key: Uint8Array) => Promise<unknown>;
  legacyKey: (item: Record<string, unknown>, ikm: Uint8Array) => Promise<unknown>;
  legacyBox: (item: Record<string, unknown>, ikm: Uint8Array) => Promise<unknown>;
  load: (name: string) => Promise<Record<string, unknown> | null>;
  migrate: () => Promise<void>;
  accountAllowed: (origin: string, sub: string, account: string) => boolean;
  productAllowed: (origin: string, product: string) => boolean;
  productOpenAllowed: (origin: string, product: string) => boolean;
  bridgeVaultUnwrap: (m: Record<string, unknown>) => Promise<Record<string, unknown>>;
  bridgeVaultWrap: (m: Record<string, unknown>) => Promise<Record<string, unknown>>;
  /** `"noprf"`: the passkey was asked for and gave no PRF, so it cannot open anything. */
  passkeyEnroll: (
    cfg: Record<string, unknown>,
    opts?: Record<string, unknown>,
  ) => Promise<boolean | 'noprf'>;
  putEnvelope: (f: typeof fetch, sub: string, env: Envelope, reset: boolean) => Promise<void>;
  passwordEnvelope: (o: {
    sub: string;
    current: string;
    next: string;
  }) => Promise<{ envelope?: Envelope; error?: string }>;
  keepPassword: (sub: string, env: Envelope) => Promise<void>;
  returnTo: (next: string, blob: string, ua: string) => { auto: string; manual: string };
  relayOutcome: (
    cfg: Record<string, unknown>,
    r: RelayResult,
  ) => 'enroll' | 'lost' | 'go' | 'login' | 'failed';
  safeReturn: (url: string) => string;
  navigableReturn: (url: string) => string;
  passwordChangeForm: (form: unknown, opts?: Record<string, unknown>) => void;
  PENDING_TTL: number;
}
interface RelayResult {
  unlocked?: boolean;
  blob?: string;
  lost?: boolean;
  enroll?: boolean;
  /** The delivery came from the key this browser already held: nothing was typed now. */
  stored?: boolean;
  /** With `lost`: the password envelope exists and no longer opens (it was reset). */
  changed?: boolean;
  /** With `lost`: a passkey the person still has opens the key. */
  passkey?: boolean;
  startOver?: () => Promise<RelayResult>;
}

/**
 * The store as IndexedDB keeps it: every value goes through the structured clone, so
 * a CryptoKey stays a CryptoKey and nothing else survives by reference.
 */
function memoryStore(): Store & { data: Map<string, unknown> } {
  const data = new Map<string, unknown>();
  return {
    data,
    get: async (k) => structuredClone(data.get(k)),
    put: async (k, v) => void data.set(k, structuredClone(v)),
    putIfAbsent: async (k, v) => {
      if (!data.has(k)) data.set(k, structuredClone(v));
      return structuredClone(data.get(k));
    },
    del: async (k) => void data.delete(k),
    keys: async () => [...data.keys()],
    clear: async () => data.clear(),
  };
}

/**
 * Nothing in this browser's store can be read: every key is a non-extractable
 * CryptoKey, nothing is raw bytes, and no text is a secret in any encoding.
 */
async function expectSealedStore(store: Store, secrets: Uint8Array[], extra: string[] = []) {
  let keys = 0;
  const walk = (value: unknown, path: string): void => {
    if (value instanceof CryptoKey) {
      keys++;
      expect({ path, extractable: value.extractable }).toEqual({ path, extractable: false });
      return;
    }
    if (ArrayBuffer.isView(value) || value instanceof ArrayBuffer)
      throw new Error(`raw bytes in the store at ${path}`);
    if (typeof value === 'string') {
      for (const secret of secrets) {
        for (const encoded of [b64(secret), b64u(secret), hex(secret)])
          expect(value.includes(encoded)).toBe(false);
      }
      for (const text of extra) expect(value.includes(text)).toBe(false);
      return;
    }
    if (Array.isArray(value)) value.forEach((v, i) => walk(v, `${path}[${i}]`));
    else if (value && typeof value === 'object')
      for (const [k, v] of Object.entries(value)) walk(v, `${path}.${k}`);
  };
  for (const name of await store.keys()) walk(await store.get(name), name);
  return keys;
}

/** A raw KEK of the vectors as the login page keeps it: a non-extractable AES-GCM key. */
const kekKey = (raw: Uint8Array) =>
  crypto.subtle.importKey('raw', new Uint8Array(raw), 'AES-GCM', false, ['encrypt', 'decrypt']);

function fakeWindow(extra: Record<string, unknown> = {}): FakeWindow {
  const listeners: Record<string, Listener[]> = {};
  return {
    crypto: globalThis.crypto,
    hashwasm: (globalThis as { hashwasm?: unknown }).hashwasm,
    location: { origin: 'https://id.sytue.eu' },
    setTimeout: globalThis.setTimeout,
    clearTimeout: globalThis.clearTimeout,
    listeners,
    addEventListener: (type: string, fn: Listener) => {
      (listeners[type] ??= []).push(fn);
    },
    ...extra,
  };
}

/** Runs the page scripts in a window of their own, as the browser does. */
function load(win: FakeWindow, ...names: string[]): E2E {
  for (const name of names) new Function('window', source(name))(win);
  const e2e = win.SytueE2E as E2E;
  e2e.store = memoryStore();
  return e2e;
}

beforeAll(() => {
  // The vendored Argon2id sets `hashwasm` on the global object, as in the page.
  new Function(source('argon2.umd.min.js'))();
});

/** Recorded requests: what reaches the server. */
function recorder(respond: (url: string, init: RequestInit) => unknown = () => ({})) {
  const calls: { url: string; body: string }[] = [];
  const f = (async (url: string, init: RequestInit) => {
    calls.push({ url, body: String(init?.body ?? '') });
    const out = respond(url, init);
    return new Response(out === null ? null : JSON.stringify(out), {
      status: out === null ? 409 : 200,
    });
  }) as unknown as typeof fetch;
  return { f, calls };
}

/** Nothing secret travels: the server only ever sees what it already may see. */
function expectNoSecrets(calls: { body: string }[], secrets: Uint8Array[], extra: string[] = []) {
  for (const call of calls) {
    for (const secret of secrets) {
      expect(call.body).not.toContain(b64(secret));
      expect(call.body).not.toContain(b64u(secret));
      expect(call.body).not.toContain(hex(secret));
    }
    for (const text of extra) expect(call.body).not.toContain(text);
  }
}

const passwordKDF = vectors.password_envelope.kdf;
const key = unb64(vectors.unlock_key);
const passwordKEK = Uint8Array.from(Buffer.from(vectors.password_kek, 'hex'));
const passkeyKEK = Uint8Array.from(Buffer.from(vectors.passkey_kek, 'hex'));

describe('shared vectors', () => {
  test('the vendored Argon2id is hash-wasm from node_modules, byte for byte', () => {
    const vendored = source('argon2.umd.min.js');
    const upstream = readFileSync(
      join(dirname(require.resolve('hash-wasm')), 'argon2.umd.min.js'),
      'utf8',
    );
    expect(vendored).toBe(upstream);
  });

  test('hint, KEKs, envelopes and the PRF input match Go; the KEKs are never bytes', async () => {
    const e2e = load(fakeWindow(), 'comun.js');
    expect(b64(await e2e.hint(key))).toBe(vectors.hint);
    expect(b64(await e2e.passkeyPRFInput())).toBe(vectors.prf_input);
    const prf = unb64(vectors.prf_output);
    const derived = {
      password: await e2e.passwordKEK(vectors.password, passwordKDF),
      passkey: await e2e.passkeyKEK(prf),
    };
    // The PRF output is wiped as soon as it is a key.
    expect(prf.every((b) => b === 0)).toBe(true);
    for (const [env, kek] of [
      [vectors.password_envelope, derived.password],
      [vectors.passkey_envelope, derived.passkey],
    ] as const) {
      expect(kek).toBeInstanceOf(CryptoKey);
      expect(kek.extractable).toBe(false);
      expect([...kek.usages].sort()).toEqual(['decrypt', 'encrypt']);
      await expect(crypto.subtle.exportKey('raw', kek)).rejects.toThrow();
      // The derived (non-extractable) KEK seals exactly the Go envelope: it is the vector KEK.
      const sealed = await e2e.sealEnvelope({
        kek,
        kind: env.kind,
        user: vectors.user_id,
        cred: env.credential_id,
        kdf: env.kdf,
        key,
        nonce: unb64(env.nonce),
      });
      expect(sealed.ciphertext).toBe(env.ciphertext);
      expect(sealed.hint).toBe(env.hint);
      expect(b64(await e2e.openEnvelope(kek, vectors.user_id, env))).toBe(vectors.unlock_key);
      await expect(e2e.openEnvelope(kek, 'another-user', env)).rejects.toThrow();
      await expect(
        e2e.openEnvelope(
          kek === derived.passkey ? derived.password : derived.passkey,
          vectors.user_id,
          env,
        ),
      ).rejects.toThrow();
    }
  });

  test('the native delivery is the Go blob, and the legacy Argon2id opens 0082 wrappers', async () => {
    const e2e = load(fakeWindow(), 'comun.js');
    const blob = await e2e.sealDelivery(
      vectors.native.app_public,
      JSON.parse(vectors.native.plaintext),
      vectors.native.ephemeral,
      unb64(vectors.native.nonce),
    );
    expect(blob).toBe(vectors.native.blob);
    const legacy = await e2e.passwordIKM(vectors.password, {
      ...passwordKDF,
      salt: b64(Uint8Array.from({ length: 16 }, (_, i) => 0x10 + i)),
    });
    expect(b64(legacy)).toBe(vectors.legacy_password_ikm);
  });
});

/** Opens a native delivery as the app does (recoverywrap.OpenDelivery). */
async function openDelivery(
  blob: string,
): Promise<{ sub: string; key: string; legacy?: { ikm: string }[] }> {
  const raw = new Uint8Array(Buffer.from(blob, 'base64url'));
  const curve = { name: 'ECDH', namedCurve: 'P-256' };
  const app = vectors.native.app;
  const priv = await crypto.subtle.importKey(
    'jwk',
    { kty: 'EC', crv: 'P-256', ...app },
    curve,
    false,
    ['deriveBits'],
  );
  const eph = await crypto.subtle.importKey('raw', raw.slice(0, 65), curve, false, []);
  const shared = new Uint8Array(
    await crypto.subtle.deriveBits({ name: 'ECDH', public: eph }, priv, 256),
  );
  const base = await crypto.subtle.importKey('raw', shared, 'HKDF', false, ['deriveKey']);
  const salt = new Uint8Array([...raw.slice(0, 65), ...unb64url(vectors.native.app_public)]);
  const aes = await crypto.subtle.deriveKey(
    { name: 'HKDF', hash: 'SHA-256', salt, info: new TextEncoder().encode(vectors.native.info) },
    base,
    { name: 'AES-GCM', length: 256 },
    false,
    ['decrypt'],
  );
  const plain = await crypto.subtle.decrypt(
    {
      name: 'AES-GCM',
      iv: raw.slice(65, 77),
      additionalData: new TextEncoder().encode(vectors.native.info),
    },
    aes,
    raw.slice(77),
  );
  return JSON.parse(new TextDecoder().decode(plain));
}
const unb64url = (s: string) => new Uint8Array(Buffer.from(s, 'base64url'));

/** The ADR 0082 password wrapper of the Rooms account, and what opens it. */
const oldVectors = JSON.parse(
  readFileSync(
    join(import.meta.dir, '../../../../../nucleo/recoverywrap/testdata/vectors.json'),
    'utf8',
  ),
) as { kind: string; account: string; recovery_key: string; wrapper: RecoveryWrapper }[];
const oldPassword = oldVectors.find((v) => v.kind === 'password')!;
const legacyIKM = unb64(vectors.legacy_password_ikm);
const oldSalt = (oldPassword.wrapper.kdf as { salt: string }).salt;

describe('login page', () => {
  test('derives the KEK in the browser as a key nobody can read; the server only sees the e-mail', async () => {
    const win = fakeWindow({ document: { querySelector: () => null } });
    const e2e = load(win, 'comun.js', 'login.js');
    const { f, calls } = recorder(() => ({ kdf: passwordKDF }));
    const pending = await e2e.derivePassword('ana@acme.example', vectors.password, f);
    const kek = pending.kek as CryptoKey;
    expect(kek).toBeInstanceOf(CryptoKey);
    expect(kek.extractable).toBe(false);
    const sealed = await e2e.sealEnvelope({
      kek,
      kind: 'password',
      user: vectors.user_id,
      kdf: passwordKDF,
      key,
      nonce: unb64(vectors.password_envelope.nonce),
    });
    expect(sealed.ciphertext).toBe(vectors.password_envelope.ciphertext);
    expect(calls.map((c) => c.url)).toEqual(['/login/unlock/salt']);
    expect(JSON.parse(calls[0]!.body)).toEqual({ email: 'ana@acme.example' });
  });

  test('the legacy request in return_to adds the 0082 Argon2id, sealed; the form is sent after deriving', async () => {
    const salt = Buffer.from(Uint8Array.from({ length: 16 }, (_, i) => 0x10 + i)).toString(
      'base64url',
    );
    const returnTo = `/oauth2/authorize?client_id=x&sytue_legacy=${encodeURIComponent('p.' + salt)}`;
    const handlers: Record<string, (e: unknown) => void> = {};
    const fields: Record<string, { value: string; disabled?: boolean }> = {
      'input[name=password]': { value: vectors.password },
      'input[name=email]': { value: 'ana@acme.example' },
      'button[type=submit]': { value: '' },
    };
    let submitted = 0;
    const form = {
      addEventListener: (type: string, fn: (e: unknown) => void) => (handlers[type] = fn),
      querySelector: (q: string) => fields[q] ?? null,
    };
    const doc = {
      querySelector: (q: string) =>
        q === 'input[name=return_to]'
          ? { value: returnTo }
          : q === 'form[action="/login/"]'
            ? form
            : null,
    };
    const { f, calls } = recorder(() => ({ kdf: passwordKDF }));
    const win = fakeWindow({
      document: doc,
      fetch: f,
      indexedDB: {},
      HTMLFormElement: { prototype: { submit: () => submitted++ } },
    });
    // The page scripts read `global.fetch` when they run: provide it before loading.
    const e2e = (() => {
      new Function('window', source('comun.js'))(win);
      const e = win.SytueE2E as E2E;
      e.store = memoryStore();
      new Function('window', source('login.js'))(win);
      return e;
    })();
    let prevented = false;
    handlers.submit!({ defaultPrevented: false, preventDefault: () => (prevented = true) });
    expect(prevented).toBe(true);
    for (let i = 0; i < 200 && !submitted; i++) await new Promise((r) => setTimeout(r, 25));
    expect(submitted).toBe(1);
    const pending = (await e2e.load('pending')) as {
      kek: CryptoKey;
      legacy: { salt: string; box: unknown }[];
    };
    expect(pending.kek.extractable).toBe(false);
    expect(pending.legacy).toHaveLength(1);
    expect(pending.legacy[0]!.salt).toBe(oldSalt);
    // Nothing readable in this browser: not the KEK, not the 0082 Argon2id, not the password.
    expect(
      await expectSealedStore(e2e.store, [passwordKEK, legacyIKM], [vectors.password]),
    ).toBeGreaterThan(0);
    expectNoSecrets(calls, [passwordKEK, legacyIKM], [vectors.password]);
  });

  test('a passkey sign-in keeps the PRF only as a key, and wipes what the authenticator gave', async () => {
    const win = fakeWindow({ document: { querySelector: () => null } });
    const e2e = load(win, 'comun.js', 'login.js');
    const prf = unb64(vectors.prf_output);
    const first = prf.slice().buffer;
    await e2e.rememberPasskey({
      rawId: unb64url(vectors.credential_id).buffer,
      getClientExtensionResults: () => ({ prf: { results: { first } } }),
    });
    expect(new Uint8Array(first).every((b) => b === 0)).toBe(true);
    const pending = (await e2e.load('pending')) as { kek: CryptoKey; cred: string };
    expect(pending.cred).toBe(vectors.credential_id);
    const sealed = await e2e.sealEnvelope({
      kek: pending.kek,
      kind: 'passkey',
      user: vectors.user_id,
      cred: vectors.credential_id,
      kdf: vectors.passkey_envelope.kdf,
      key,
      nonce: unb64(vectors.passkey_envelope.nonce),
    });
    expect(sealed.ciphertext).toBe(vectors.passkey_envelope.ciphertext);
    await expectSealedStore(e2e.store, [prf, passkeyKEK]);
  });
});

describe('relay', () => {
  const now = 1_000_000_000;
  const base = {
    sub: vectors.user_id,
    next: 'https://mail.sytue.eu/auth/callback?code=c&state=s',
    app_key: '',
    salt: passwordKDF.salt,
    creds: [vectors.credential_id],
    auth_age: 5_000,
    hint: '',
    envelopes: [] as Envelope[],
  };
  const pendingPassword = async (kek?: CryptoKey, at = now - 10_000, legacy: unknown[] = []) => ({
    v: 2,
    kind: 'password',
    kek: kek ?? (await kekKey(passwordKEK)),
    kdf: passwordKDF,
    legacy,
    at,
  });
  /** The unlock key this browser keeps, opened the only way an app can: through the bridge's key. */
  async function storedOpens(e2e: E2E, sub: string, expected: Uint8Array) {
    const rec = (await e2e.load('auk:' + sub)) as { hint: string; wrap: CryptoKey } | null;
    expect(rec).not.toBeNull();
    expect(rec!.hint).toBe(b64(await e2e.hint(expected)));
    expect(rec!.wrap.extractable).toBe(false);
  }

  test('the first sign-in creates the unlock key, keeps it sealed and uploads only its envelope', async () => {
    const e2e = load(fakeWindow(), 'comun.js', 'relay.js');
    await e2e.store.put('pending', await pendingPassword());
    const { f, calls } = recorder();
    const r = await e2e.relay(
      { ...base, app_key: vectors.native.app_public },
      { fetch: f, now: () => now },
    );
    expect(r.unlocked).toBe(true);
    expect('key' in r).toBe(false);
    expect(calls.map((c) => c.url)).toEqual(['/e2e/envelopes']);
    const body = JSON.parse(calls[0]!.body) as { envelope: Envelope; reset: boolean; sub: string };
    expect(body.reset).toBe(false);
    expect(body.sub).toBe(vectors.user_id);
    const created = await e2e.openEnvelope(
      await kekKey(passwordKEK),
      vectors.user_id,
      body.envelope,
    );
    expectNoSecrets(calls, [created, passwordKEK]);
    expect(await e2e.load('pending')).toBeNull();
    await storedOpens(e2e, vectors.user_id, created);
    await expectSealedStore(e2e.store, [created, passwordKEK]);
    const delivered = await openDelivery(r.blob!);
    expect(delivered.sub).toBe(vectors.user_id);
    expect(delivered.key).toBe(b64(created));
  });

  test('an existing envelope opens with the password just typed: nothing is uploaded', async () => {
    const e2e = load(fakeWindow(), 'comun.js', 'relay.js');
    await e2e.store.put('pending', await pendingPassword());
    const { f, calls } = recorder();
    const r = await e2e.relay(
      { ...base, hint: vectors.hint, envelopes: [vectors.password_envelope] },
      { fetch: f, now: () => now },
    );
    expect(r.unlocked).toBe(true);
    expect(calls).toEqual([]);
    await storedOpens(e2e, vectors.user_id, key);
    await expectSealedStore(e2e.store, [key, passwordKEK]);
  });

  test('a native app gets the key this browser already holds, sealed for it only', async () => {
    const e2e = load(fakeWindow(), 'comun.js', 'relay.js');
    await e2e.saveUnlock(vectors.user_id, key.slice());
    const { f, calls } = recorder();
    const r = await e2e.relay(
      { ...base, hint: vectors.hint, app_key: vectors.native.app_public },
      { fetch: f, now: () => now },
    );
    expect(calls).toEqual([]);
    expect((await openDelivery(r.blob!)).key).toBe(vectors.unlock_key);
    // The web gets nothing in the URL.
    const web = await e2e.relay({ ...base, hint: vectors.hint }, { fetch: f, now: () => now });
    expect(web).toEqual({ unlocked: true, blob: '' });
  });

  test("a web app's bridge gets the key this browser already holds without asking anything", async () => {
    const e2e = load(fakeWindow(), 'comun.js', 'relay.js');
    await e2e.saveUnlock(vectors.user_id, key.slice());
    const { f, calls } = recorder();
    const login = '/oauth2/authorize?prompt=login&sytue_unlock_typed=1';
    const cfg = {
      ...base,
      hint: vectors.hint,
      app_key: vectors.native.app_public,
      web: true,
      login,
      auth_age: 3_600_000,
    };
    // One key for the whole account: no password is typed again for each app.
    const r = await e2e.relay(cfg, { fetch: f, now: () => now });
    expect(calls).toEqual([]);
    expect(r.stored).toBe(true);
    expect((await openDelivery(r.blob!)).key).toBe(vectors.unlock_key);
    // The key belongs to the account and lives in Sytue ID: no click per app.
    expect(e2e.relayOutcome(cfg, r)).toBe('go');
    // A key just opened with the password that was typed needs no question either.
    expect(e2e.relayOutcome(cfg, { unlocked: true, blob: r.blob! })).toBe('go');
    // A native app and an ordinary web sign-in leave as they always did.
    expect(e2e.relayOutcome({ ...cfg, web: false }, r)).toBe('go');
    expect(e2e.relayOutcome({ ...cfg, app_key: '' }, { unlocked: true, blob: '' })).toBe('go');
  });

  test("a web app's bridge never gets an empty return: the password is asked for, then it is explained", async () => {
    const e2e = load(fakeWindow(), 'comun.js', 'relay.js');
    const { f } = recorder();
    const login = '/oauth2/authorize?prompt=login&sytue_unlock_typed=1';
    const cfg = {
      ...base,
      hint: vectors.hint,
      app_key: vectors.native.app_public,
      web: true,
      login,
      auth_age: 3_600_000,
    };
    // No key here and nothing typed: going back empty-handed was the endless «sign in».
    const r = await e2e.relay(cfg, { fetch: f, now: () => now });
    expect(r).toEqual({ unlocked: false, blob: '' });
    expect(e2e.relayOutcome(cfg, r)).toBe('login');
    // After the typed sign-in (or one made a moment ago) asking again changes nothing.
    expect(e2e.relayOutcome({ ...cfg, typed: true }, r)).toBe('failed');
    expect(e2e.relayOutcome({ ...cfg, auth_age: 5_000 }, r)).toBe('failed');
    expect(e2e.relayOutcome({ ...cfg, login: '' }, r)).toBe('failed');
    // The ways out that already existed keep their own screens.
    expect(e2e.relayOutcome(cfg, { ...r, enroll: true })).toBe('enroll');
    expect(e2e.relayOutcome(cfg, { lost: true })).toBe('lost');
    const relay = source('relay.js');
    expect(relay).toContain('global.location.replace(login)');
    expect(relay).toContain('show("e2e-failed")');
    expect(relay).not.toContain('e2e-confirm');
  });

  test('a native app asks for the password in the same trip, and never stays stuck without the key', async () => {
    const e2e = load(fakeWindow(), 'comun.js', 'relay.js');
    const { f } = recorder();
    const login = '/oauth2/authorize?prompt=login&sytue_unlock_typed=1';
    const cfg = {
      ...base,
      hint: vectors.hint,
      app_key: vectors.native.app_public,
      web: false,
      login,
      auth_age: 3_600_000,
    };
    // No key in this browser: it used to go back empty and the app had to come back
    // with `prompt=login`. Now the password is asked for here, once.
    const r = await e2e.relay(cfg, { fetch: f, now: () => now });
    expect(r).toEqual({ unlocked: false, blob: '' });
    expect(e2e.relayOutcome(cfg, r)).toBe('login');
    // Still without it after typing (or just signed in): back to the app, not a dead end.
    expect(e2e.relayOutcome({ ...cfg, typed: true }, r)).toBe('go');
    expect(e2e.relayOutcome({ ...cfg, auth_age: 5_000 }, r)).toBe('go');
    expect(e2e.relayOutcome({ ...cfg, login: '' }, r)).toBe('go');
    // With the key here, it goes straight back with it.
    expect(e2e.relayOutcome(cfg, { unlocked: true, blob: 'x' })).toBe('go');
  });

  test('after a password change, the browser that holds the key re-wraps it with the new password', async () => {
    const e2e = load(fakeWindow(), 'comun.js', 'relay.js');
    const otherKEK = await e2e.passwordKEK('una contraseña nueva', passwordKDF);
    await e2e.store.put('pending', await pendingPassword(otherKEK));
    await e2e.saveUnlock(vectors.user_id, key.slice());
    const { f, calls } = recorder();
    const r = await e2e.relay(
      { ...base, hint: vectors.hint, envelopes: [vectors.password_envelope] },
      { fetch: f, now: () => now },
    );
    expect(r.unlocked).toBe(true);
    const body = JSON.parse(calls[0]!.body) as { envelope: Envelope; reset: boolean };
    expect(body.envelope.hint).toBe(vectors.hint);
    expect(b64(await e2e.openEnvelope(otherKEK, vectors.user_id, body.envelope))).toBe(
      vectors.unlock_key,
    );
    expectNoSecrets(calls, [key]);
    await expectSealedStore(e2e.store, [key]);
  });

  test('a password that no longer opens it, with no key here, asks before starting over', async () => {
    const e2e = load(fakeWindow(), 'comun.js', 'relay.js');
    const otherKEK = await e2e.passwordKEK('restablecida', passwordKDF);
    await e2e.store.put('pending', await pendingPassword(otherKEK));
    const { f, calls } = recorder();
    const r = await e2e.relay(
      { ...base, hint: vectors.hint, envelopes: [vectors.password_envelope] },
      { fetch: f, now: () => now },
    );
    expect(r.lost).toBe(true);
    expect(calls).toEqual([]);
    const restarted = await r.startOver!();
    expect(restarted.unlocked).toBe(true);
    const body = JSON.parse(calls[0]!.body) as { envelope: Envelope; reset: boolean };
    expect(body.reset).toBe(true);
    expect(body.envelope.hint).not.toBe(vectors.hint);
    const fresh = await e2e.openEnvelope(otherKEK, vectors.user_id, body.envelope);
    await storedOpens(e2e, vectors.user_id, fresh);
    await expectSealedStore(e2e.store, [fresh]);
  });

  test('a pending KEK from an attempt after this session opened, or for another account, is ignored', async () => {
    const e2e = load(fakeWindow(), 'comun.js', 'relay.js');
    const { f, calls } = recorder();
    // Derived 1 s ago, but the session is 5 min old: a failed attempt, not this login.
    await e2e.store.put('pending', await pendingPassword(undefined, now - 1_000));
    let r = await e2e.relay({ ...base, auth_age: 300_000 }, { fetch: f, now: () => now });
    expect(r.unlocked).toBe(false);
    await e2e.store.put('pending', await pendingPassword());
    r = await e2e.relay({ ...base, salt: b64(new Uint8Array(16)) }, { fetch: f, now: () => now });
    expect(r.unlocked).toBe(false);
    expect(calls).toEqual([]);
  });

  test('a new passkey enrols with the key this browser holds; without it, nothing happens', async () => {
    const e2e = load(fakeWindow(), 'comun.js', 'relay.js');
    const pending = async () => ({
      v: 2,
      kind: 'passkey',
      kek: await kekKey(passkeyKEK),
      cred: vectors.credential_id,
      legacy: [],
      at: now - 1_000,
    });
    await e2e.store.put('pending', await pending());
    const { f, calls } = recorder();
    let r = await e2e.relay(
      { ...base, hint: vectors.hint, envelopes: [vectors.password_envelope] },
      { fetch: f, now: () => now },
    );
    expect(r.unlocked).toBe(false);
    // The page says to sign in once with the password here.
    expect(r.enroll).toBe(true);
    expect(calls).toEqual([]);
    await e2e.store.put('pending', await pending());
    await e2e.saveUnlock(vectors.user_id, key.slice());
    r = await e2e.relay(
      { ...base, hint: vectors.hint, envelopes: [vectors.password_envelope] },
      { fetch: f, now: () => now },
    );
    expect(r.unlocked).toBe(true);
    const body = JSON.parse(calls[0]!.body) as { envelope: Envelope };
    expect(body.envelope.kind).toBe('passkey');
    expect(body.envelope.credential_id).toBe(vectors.credential_id);
    expect(
      b64(await e2e.openEnvelope(await kekKey(passkeyKEK), vectors.user_id, body.envelope)),
    ).toBe(vectors.unlock_key);
    expectNoSecrets(calls, [key, passkeyKEK]);
  });

  // Hallazgo 28: la clave solo la cerraba una passkey (cuenta que se desbloqueó por
  // primera vez con ella, o un admin restableció el MFA y su sobre quedó). Entrar con
  // la contraseña en un navegador sin la clave volvía sin nada, sin «Empezar de cero»:
  // la cuenta se quedaba sin bóveda para siempre.
  // VISTO EN ROJO (2026-12-06): expect(received).toBe(expected) Expected: true Received: undefined (r.lost)
  test('a password sign-in where only passkeys sealed the key offers to start over, and says if one still opens it', async () => {
    const e2e = load(fakeWindow(), 'comun.js', 'relay.js');
    const { f, calls } = recorder();
    const cfg = { ...base, hint: vectors.hint, envelopes: [vectors.passkey_envelope] };
    await e2e.store.put('pending', await pendingPassword());
    let r = await e2e.relay(cfg, { fetch: f, now: () => now });
    expect(r.lost).toBe(true);
    expect(r.passkey).toBe(true);
    expect(r.changed).toBeFalsy();
    expect(e2e.relayOutcome(cfg, r)).toBe('lost');
    // Sin esa passkey (ya no es de la persona) o con solo la huella de la clave (la
    // lápida que deja borrar la última passkey): lo mismo, sin nombrar ninguna passkey.
    for (const rest of [{ creds: [] }, { envelopes: [] }]) {
      await e2e.store.put('pending', await pendingPassword());
      r = await e2e.relay({ ...cfg, ...rest }, { fetch: f, now: () => now });
      expect(r.lost).toBe(true);
      expect(r.passkey).toBe(false);
    }
    expect(calls).toEqual([]);
    const restarted = await r.startOver!();
    expect(restarted.unlocked).toBe(true);
    const body = JSON.parse(calls[0]!.body) as { envelope: Envelope; reset: boolean };
    expect(body.reset).toBe(true);
    expect(body.envelope.kind).toBe('password');
    const fresh = await e2e.openEnvelope(await kekKey(passwordKEK), vectors.user_id, body.envelope);
    await storedOpens(e2e, vectors.user_id, fresh);
    expectNoSecrets(calls, [fresh, passwordKEK]);
  });

  // Hallazgo 28: una cuenta sin sobre de contraseña (SSO sin contraseña, o que solo
  // se desbloqueó con passkeys) que entra con una passkey sin sobre recibía «inicia
  // sesión una vez con tu contraseña», que no abre nada: ni salida ni empezar de cero.
  // VISTO EN ROJO (2026-12-06): expect(received).toBeFalsy() Received: true (r.enroll)
  test('a passkey with no envelope, in an account without a password envelope, offers to start over', async () => {
    const e2e = load(fakeWindow(), 'comun.js', 'relay.js');
    const other = b64u(new TextEncoder().encode('otra-passkey'));
    const otherEnvelope = await e2e.sealEnvelope({
      kek: await kekKey(passkeyKEK),
      kind: 'passkey',
      user: vectors.user_id,
      cred: other,
      kdf: vectors.passkey_envelope.kdf,
      key,
    });
    const pending = async () => ({
      v: 2,
      kind: 'passkey',
      kek: await kekKey(passkeyKEK),
      cred: vectors.credential_id,
      legacy: [],
      at: now - 1_000,
    });
    const { f, calls } = recorder();
    await e2e.store.put('pending', await pending());
    let r = await e2e.relay(
      {
        ...base,
        hint: vectors.hint,
        creds: [vectors.credential_id, other],
        envelopes: [otherEnvelope],
      },
      { fetch: f, now: () => now },
    );
    expect(r.enroll).toBeFalsy();
    expect(r.lost).toBe(true);
    expect(r.passkey).toBe(true);
    await e2e.store.put('pending', await pending());
    r = await e2e.relay(
      { ...base, hint: vectors.hint, envelopes: [] },
      { fetch: f, now: () => now },
    );
    expect(r.lost).toBe(true);
    expect(r.passkey).toBe(false);
    expect(calls).toEqual([]);
    const restarted = await r.startOver!();
    expect(restarted.unlocked).toBe(true);
    const body = JSON.parse(calls[0]!.body) as { envelope: Envelope; reset: boolean };
    expect(body.reset).toBe(true);
    expect(body.envelope.kind).toBe('passkey');
    expect(body.envelope.credential_id).toBe(vectors.credential_id);
    const fresh = await e2e.openEnvelope(await kekKey(passkeyKEK), vectors.user_id, body.envelope);
    await storedOpens(e2e, vectors.user_id, fresh);
    expectNoSecrets(calls, [fresh, passkeyKEK]);
  });

  // Hallazgo 41: con la contraseña restablecida y una passkey que aún abre la clave,
  // el aviso solo ofrecía empezar de cero, que borra también el sobre de la passkey.
  // VISTO EN ROJO (2026-12-06): expect(received).toBe(expected) Expected: true Received: undefined (r.changed)
  test('a password that no longer opens it says when a passkey of the person still does', async () => {
    const e2e = load(fakeWindow(), 'comun.js', 'relay.js');
    const otherKEK = await e2e.passwordKEK('restablecida', passwordKDF);
    const { f, calls } = recorder();
    const cfg = {
      ...base,
      hint: vectors.hint,
      envelopes: [vectors.password_envelope, vectors.passkey_envelope],
    };
    await e2e.store.put('pending', await pendingPassword(otherKEK));
    let r = await e2e.relay(cfg, { fetch: f, now: () => now });
    expect(r.lost).toBe(true);
    expect(r.changed).toBe(true);
    expect(r.passkey).toBe(true);
    // Una passkey que ya no es de la persona no abre nada: no se nombra.
    await e2e.store.put('pending', await pendingPassword(otherKEK));
    r = await e2e.relay({ ...cfg, creds: [] }, { fetch: f, now: () => now });
    expect(r.passkey).toBe(false);
    expect(calls).toEqual([]);
    const relay = source('relay.js');
    expect(relay).toContain('"e2e-lost-passkey"');
    expect(relay).toContain('"e2e-lost-new"');
  });

  // Revisión de 28 y 41: empezar de cero pide identificación reciente con el segundo
  // factor verificado, y una llave sin PIN en una cuenta sin contraseña no la da
  // nunca. El 403 se trataba como cualquier fallo: vuelta a la app sin decir nada, y
  // la persona repetía lo mismo sin fin. Ahora la página dice qué falta (volver a
  // entrar, o entrar con algo que verifique) y se queda con las dos salidas.
  // VISTO EN ROJO (2026-12-06): expect(received).toEqual(expected) - "replaced": [] + "replaced": ["https://mail.sytue.eu/auth/callback?code=c&state=s"], - "verify": false + "verify": true, - "ways": false + "ways": true
  test('when the server refuses to start over, the page says what is missing and stays', async () => {
    const next = 'https://mail.sytue.eu/auth/callback?code=c&state=s';
    async function refused(status: number, code: string) {
      const replaced: string[] = [];
      const listeners: Record<string, () => void> = {};
      const el = (extra: Record<string, unknown> = {}) => ({ hidden: true, ...extra });
      const control = (name: string, extra: Record<string, unknown>) => ({
        ...extra,
        addEventListener: (type: string, fn: () => void) =>
          void (listeners[name + ':' + type] = fn),
      });
      const els: Record<string, Record<string, unknown>> = {
        'e2e-relay': {
          textContent: JSON.stringify({
            ...base,
            next,
            hint: vectors.hint,
            envelopes: [],
            auth_age: 5_000,
          }),
        },
        'e2e-next': { href: '' },
        'e2e-working': el({ hidden: false }),
        'e2e-lost': el(),
        'e2e-lost-changed': el({ hidden: false }),
        'e2e-lost-new': el(),
        'e2e-lost-passkey': el(),
        'e2e-understood': control('check', { checked: false }),
        'e2e-restart': control('restart', { disabled: true }),
        'e2e-reset-reauth': el(),
        'e2e-reset-verify': el(),
        'e2e-reset-ways': el(),
      };
      const puts: string[] = [];
      const win = fakeWindow({
        document: { getElementById: (id: string) => els[id] ?? null },
        location: { origin: 'https://id.sytue.eu', replace: (u: string) => void replaced.push(u) },
        navigator: { userAgent: 'Safari' },
        fetch: async (url: string) => {
          puts.push(url);
          return new Response(code ? JSON.stringify({ error: { code, message: 'x' } }) : null, {
            status,
            headers: { 'Content-Type': 'application/json' },
          });
        },
        setTimeout: () => 0,
        clearTimeout: () => {},
      });
      new Function('window', source('comun.js'))(win);
      const e2e = win.SytueE2E as E2E;
      e2e.store = memoryStore();
      await e2e.store.put('pending', {
        v: 2,
        kind: 'passkey',
        kek: await kekKey(passkeyKEK),
        cred: vectors.credential_id,
        legacy: [],
        at: Date.now() - 1_000,
      });
      new Function('window', source('relay.js'))(win);
      const settle = () => new Promise((resolve) => globalThis.setTimeout(resolve, 50));
      await settle();
      expect(els['e2e-lost']!.hidden).toBe(false);
      els['e2e-understood']!.checked = true;
      listeners['check:change']!();
      listeners['restart:click']!();
      await settle();
      return {
        puts,
        replaced,
        reauth: els['e2e-reset-reauth']!.hidden,
        verify: els['e2e-reset-verify']!.hidden,
        ways: els['e2e-reset-ways']!.hidden,
      };
    }
    expect(await refused(403, 'unlock_reset_verify')).toEqual({
      puts: ['/e2e/envelopes'],
      replaced: [],
      reauth: true,
      verify: false,
      ways: false,
    });
    expect(await refused(403, 'unlock_reset_reauth')).toEqual({
      puts: ['/e2e/envelopes'],
      replaced: [],
      reauth: false,
      verify: true,
      ways: false,
    });
    // Cualquier otro fallo, como antes: a la app, sin desbloquear.
    expect(await refused(500, '')).toEqual({
      puts: ['/e2e/envelopes'],
      replaced: [next],
      reauth: true,
      verify: true,
      ways: true,
    });
  });

  test('the 0082 transition: the bridge gets keys for the old wrappers, a native app their IKM', async () => {
    const e2e = load(fakeWindow(), 'comun.js', 'relay.js');
    const boxed = await e2e.legacyBox({ kind: 'password', salt: oldSalt }, legacyIKM.slice());
    await e2e.store.put('pending', await pendingPassword(undefined, now - 10_000, [boxed]));
    const { f } = recorder();
    const r = await e2e.relay(
      {
        ...base,
        hint: vectors.hint,
        envelopes: [vectors.password_envelope],
        app_key: vectors.native.app_public,
      },
      { fetch: f, now: () => now },
    );
    const delivered = await openDelivery(r.blob!);
    expect(delivered.legacy?.[0]?.ikm).toBe(vectors.legacy_password_ikm);
    const legacy = (await e2e.load('legacy:' + vectors.user_id)) as {
      items: { salt: string; key: CryptoKey }[];
    };
    expect(legacy.items[0]!.salt).toBe(oldSalt);
    expect(legacy.items[0]!.key.extractable).toBe(false);
    await expectSealedStore(e2e.store, [key, legacyIKM, passwordKEK]);
  });
});

describe('the store of the ADR 0084 pages', () => {
  test('what they wrote in clear becomes non-extractable keys on first use; the clear copy is overwritten', async () => {
    const win = fakeWindow();
    const e2e = load(win, 'comun.js', 'relay.js', 'bridge.js');
    const clearKey = key.slice();
    const clearKEK = passwordKEK.slice();
    const clearIKM = legacyIKM.slice();
    await e2e.store.put('auk:0f3c', { key: clearKey, hint: unb64(vectors.hint) });
    await e2e.store.put('pending', {
      kind: 'password',
      kek: clearKEK,
      kdf: passwordKDF,
      legacy: [{ kind: 'password', salt: oldSalt, credential_id: '', ikm: clearIKM }],
      at: Date.now(),
    });
    await e2e.store.put('legacy:0f3c', {
      items: [{ kind: 'password', salt: oldSalt, credential_id: '', ikm: legacyIKM.slice() }],
      at: Date.now(),
    });
    await e2e.store.put('junk', 'ICEiIyQl');
    await e2e.migrate();
    await expectSealedStore(e2e.store, [key, passwordKEK, legacyIKM]);
    expect(await e2e.store.get('junk')).toBeUndefined();
    const rec = (await e2e.load('auk:0f3c')) as { hint: string };
    expect(rec.hint).toBe(vectors.hint);
    const pending = (await e2e.load('pending')) as { kek: CryptoKey };
    expect(
      (
        await e2e.sealEnvelope({
          kek: pending.kek,
          kind: 'password',
          user: vectors.user_id,
          kdf: passwordKDF,
          key,
          nonce: unb64(vectors.password_envelope.nonce),
        })
      ).ciphertext,
    ).toBe(vectors.password_envelope.ciphertext);
  });

  test('the vault key is created once, even when two pages race for it', async () => {
    const e2e = load(fakeWindow(), 'comun.js');
    const [a, b] = await Promise.all([
      e2e.saveUnlock('ana', key.slice()),
      e2e.saveUnlock('bea', key.slice()),
    ]);
    expect(a).toBeTruthy();
    expect(b).toBeTruthy();
    const keys = await e2e.store.keys();
    expect(keys.filter((k) => k === 'vault')).toHaveLength(1);
    // Both boxes open with the one vault that stayed.
    const relay = load(fakeWindow(), 'comun.js', 'relay.js');
    relay.store = e2e.store;
    for (const sub of ['ana', 'bea']) {
      const { f } = recorder();
      const r = await relay.relay(
        { sub, next: '', app_key: vectors.native.app_public, hint: '', creds: [], envelopes: [] },
        { fetch: f },
      );
      expect((await openDelivery(r.blob!)).key).toBe(vectors.unlock_key);
    }
  });
});

describe('bridge', () => {
  const sub = '0f3c';
  function bridgeWindow(origin = 'https://mail.sytue.eu') {
    const sent: { msg: Record<string, unknown>; origin: string }[] = [];
    const parent = {
      postMessage: (msg: Record<string, unknown>, target: string) =>
        sent.push({ msg: structuredClone(msg), origin: target }),
    };
    const win = fakeWindow({ parent });
    const e2e = load(win, 'comun.js', 'bridge.js');
    const message = (data: unknown, from = origin, source: unknown = parent) => {
      for (const fn of win.listeners.message ?? []) fn({ data, origin: from, source });
    };
    return { win, e2e, parent, sent, message, origin };
  }
  const settle = async (sent: unknown[], n: number) => {
    for (let i = 0; i < 200 && sent.length < n; i++) await new Promise((r) => setTimeout(r, 5));
    await new Promise((r) => setTimeout(r, 10));
  };
  /** Nothing the bridge posts is, or contains, the unlock key: not as bytes, not encoded. */
  function expectNoUnlockKey(sent: { msg: Record<string, unknown> }[]) {
    const walk = (value: unknown): void => {
      if (ArrayBuffer.isView(value) || value instanceof ArrayBuffer)
        throw new Error('the bridge posted raw bytes');
      if (value instanceof CryptoKey) throw new Error('the bridge posted a key');
      if (typeof value === 'string')
        for (const encoded of [b64(key), b64u(key), hex(key)])
          expect(value.includes(encoded)).toBe(false);
      else if (value && typeof value === 'object') Object.values(value).forEach(walk);
    };
    for (const { msg } of sent) walk(msg);
  }

  test('opens the wrapper of the account the app asks for and returns only its recovery key', async () => {
    const { win, e2e, sent, message } = bridgeWindow();
    await e2e.saveUnlock(sub, key.slice());
    expect(e2e.bridge({ origin: 'https://mail.sytue.eu' }, win)).toBe(true);
    expect(sent).toEqual([
      { msg: { type: 'sytue-e2e-ready', v: 2 }, origin: 'https://mail.sytue.eu' },
    ]);
    message({
      type: 'sytue-e2e-unwrap',
      id: '1',
      sub,
      account: vectors.account,
      wrappers: [vectors.sytue_id_wrapper],
    });
    await settle(sent, 2);
    expect(sent[1]!.origin).toBe('https://mail.sytue.eu');
    expect(sent[1]!.msg).toEqual({
      type: 'sytue-e2e-result',
      id: '1',
      ok: true,
      recovery_key: vectors.recovery_key,
      kind: 'sytue-id',
    });
    expectNoUnlockKey(sent);
  });

  test('seals a wrapper that opens with the unlock key, without ever posting the key', async () => {
    const { win, e2e, sent, message } = bridgeWindow();
    await e2e.saveUnlock(sub, key.slice());
    e2e.bridge({ origin: 'https://mail.sytue.eu' }, win);
    message({
      type: 'sytue-e2e-wrap',
      id: 'w',
      sub,
      account: vectors.account,
      key_id: vectors.key_id,
      recovery_key: vectors.recovery_key,
    });
    await settle(sent, 2);
    const out = sent[1]!.msg as { ok: boolean; wrapper: RecoveryWrapper; legacy: boolean };
    expect(out.ok).toBe(true);
    expect(out.legacy).toBe(false);
    expect(out.wrapper.kdf).toEqual({ alg: 'sytue-id-unlock-hkdf-sha256', hint: vectors.hint });
    // Go and the earlier web code open it with the unlock key (recoverywrap.UnwrapSytueID).
    expect(await openRecoveryWrapper(out.wrapper, vectors.account, key)).toBe(vectors.recovery_key);
    expectNoUnlockKey(sent);
  });

  test('answers only its parent, from the origin the server validated, for that person and their accounts', async () => {
    const { win, e2e, sent, message } = bridgeWindow();
    await e2e.saveUnlock(sub, key.slice());
    e2e.bridge({ origin: 'https://mail.sytue.eu' }, win);
    const unwrap = {
      type: 'sytue-e2e-unwrap',
      id: '1',
      sub,
      account: vectors.account,
      wrappers: [vectors.sytue_id_wrapper],
    };
    message(unwrap, 'https://evil.example');
    message(unwrap, 'https://x.apps.sytue.eu');
    message(unwrap, 'https://mail.sytue.eu', { postMessage: () => undefined });
    // The protocol before ADR 0085, which handed the key out, gets no answer at all.
    message({ type: 'sytue-e2e-get', id: 'old', sub });
    await settle(sent, 2);
    expect(sent).toHaveLength(1);
    // Another person: this browser has no key for them.
    message({ ...unwrap, id: '2', sub: 'bea', account: '@sytue_bea:sytue.eu' });
    // Another person's account with this person's key: refused before trying.
    message({ ...unwrap, id: '3', account: '@sytue_bea:sytue.eu' });
    // Another product's isolated account from Mail: refused.
    message({ ...unwrap, id: '4', account: `@sytue_storage_drive_acme_${sub}:sytue.eu` });
    await settle(sent, 4);
    const byID = Object.fromEntries(sent.slice(1).map((s) => [s.msg.id, s.msg]));
    expect(byID['2']).toMatchObject({ ok: false, error: 'signin' });
    expect(byID['3']).toMatchObject({ ok: false, error: 'account' });
    expect(byID['4']).toMatchObject({ ok: false, error: 'account' });
    expectNoUnlockKey(sent);
  });

  test('without a key it offers a one-time key; a return sealed for it is kept once, for that person only', async () => {
    const { win, e2e, sent, message } = bridgeWindow();
    e2e.bridge({ origin: 'https://mail.sytue.eu' }, win);
    const unwrap = {
      type: 'sytue-e2e-unwrap',
      sub,
      account: vectors.account,
      wrappers: [vectors.sytue_id_wrapper],
    };
    message({ ...unwrap, id: '1' });
    await settle(sent, 2);
    const first = sent[1]!.msg as { error: string; handoff_key: string };
    expect(first.error).toBe('signin');
    expect(first.handoff_key).toMatch(/^[A-Za-z0-9_-]{87}$/);
    // Its private half is a key nobody can read, in this bridge's own store.
    await expectSealedStore(e2e.store, [key]);
    // The relay seals the unlock key for it; for another person it is not kept.
    const sealed = (who: string) =>
      e2e.sealDelivery(first.handoff_key, { v: 1, sub: who, key: b64(key), legacy: [] });
    message({ ...unwrap, id: '2', handoff: await sealed('bea') });
    await settle(sent, 3);
    expect(sent[2]!.msg).toMatchObject({ ok: false, error: 'signin' });
    expect(await e2e.load('auk:bea')).toBeNull();
    const blob = await sealed(sub);
    message({ ...unwrap, id: '3', handoff: blob });
    await settle(sent, 4);
    expect(sent[3]!.msg).toMatchObject({ ok: true, recovery_key: vectors.recovery_key });
    expect(await e2e.store.get('handoff')).toBeUndefined();
    expectNoUnlockKey(sent);
    await expectSealedStore(e2e.store, [key]);
  });

  test('an isolated account only from its own product, and a few operations a second at most', async () => {
    const e2e = load(fakeWindow(), 'comun.js', 'bridge.js');
    const drive = `@sytue_storage_drive_acme_${sub}:sytue.eu`;
    expect(e2e.accountAllowed('https://drive.sytue.eu', sub, drive)).toBe(true);
    expect(e2e.accountAllowed('https://mail.sytue.eu', sub, drive)).toBe(false);
    expect(
      e2e.accountAllowed('https://docus.sytue.eu', sub, `@sytue_storage_docs_a_${sub}:x`),
    ).toBe(true);
    expect(e2e.accountAllowed('https://docs.sytue.eu', sub, `@sytue_storage_docs_a_${sub}:x`)).toBe(
      false,
    );
    expect(e2e.accountAllowed('https://drive.sytue.eu', sub, '@sytue_storage_drive_acme_x:x')).toBe(
      false,
    );
    expect(e2e.accountAllowed('https://drive.sytue.eu', sub, `@sytue_storage_drive_${sub}:x`)).toBe(
      false,
    );
    expect(e2e.accountAllowed('https://mail.sytue.eu', sub, `@sytue_${sub}:sytue.eu`)).toBe(true);
    // A host of an organisation serves every app under one origin (`acme.sytue.eu/drive`,
    // `/mail`…): its apps open their isolated accounts there too.
    expect(e2e.accountAllowed('https://acme.sytue.eu', sub, drive)).toBe(true);
    expect(
      e2e.accountAllowed('https://acme.sytue.eu', sub, `@sytue_storage_docs_acme_${sub}:x`),
    ).toBe(true);
    // Still only that person's accounts.
    expect(e2e.accountAllowed('https://acme.sytue.eu', sub, '@sytue_storage_drive_acme_x:x')).toBe(
      false,
    );
    expect(e2e.accountAllowed('https://mail.sytue.eu', sub, `@sytue_${sub}x:sytue.eu`)).toBe(false);

    const { win, e2e: b, sent, message } = bridgeWindow();
    await b.saveUnlock(sub, key.slice());
    let t = 5_000;
    b.bridge({ origin: 'https://mail.sytue.eu' }, win, () => t);
    for (let i = 0; i < 12; i++) message({ type: 'sytue-e2e-forget-legacy', id: `f${i}`, sub });
    await settle(sent, 13);
    const busy = sent.filter((s) => s.msg.error === 'busy');
    expect(busy).toHaveLength(2);
    t += 1_001;
    message({ type: 'sytue-e2e-forget-legacy', id: 'later', sub });
    await settle(sent, 14);
    expect(sent.at(-1)!.msg).toMatchObject({ id: 'later', ok: true });
  });

  test('opens an ADR 0082 wrapper with what the sign-in page computed, and tells the app to forget it', async () => {
    const { win, e2e, sent, message } = bridgeWindow();
    await e2e.saveUnlock(sub, key.slice());
    await e2e.store.put('legacy:' + sub, {
      v: 2,
      at: Date.now(),
      items: [await e2e.legacyKey({ kind: 'password', salt: oldSalt }, legacyIKM.slice())],
    });
    e2e.bridge({ origin: 'https://mail.sytue.eu' }, win);
    message({
      type: 'sytue-e2e-unwrap',
      id: 'old',
      sub,
      account: oldPassword.account,
      wrappers: [oldPassword.wrapper],
    });
    message({
      type: 'sytue-e2e-wrap',
      id: 'new',
      sub,
      account: oldPassword.account,
      key_id: oldPassword.wrapper.key_id,
      recovery_key: oldPassword.recovery_key,
    });
    await settle(sent, 3);
    const byID = Object.fromEntries(sent.slice(1).map((s) => [s.msg.id, s.msg]));
    expect(byID.old).toMatchObject({
      ok: true,
      kind: 'password',
      recovery_key: oldPassword.recovery_key,
    });
    expect(byID.new).toMatchObject({ ok: true, legacy: true });
    message({ type: 'sytue-e2e-forget-legacy', id: 'f', sub });
    await settle(sent, 4);
    expect(await e2e.store.get('legacy:' + sub)).toBeUndefined();
    expectNoUnlockKey(sent);
    await expectSealedStore(e2e.store, [key, legacyIKM]);
  });

  test('does nothing outside an iframe', () => {
    const win = fakeWindow();
    win.parent = win;
    const e2e = load(win, 'comun.js', 'bridge.js');
    expect(e2e.bridge({ origin: 'https://mail.sytue.eu' }, win)).toBe(false);
  });
});

describe('a new passkey unlocks from the moment it is added (ADR 0085)', () => {
  const cfg = {
    sub: vectors.user_id,
    cred: vectors.credential_id,
    rp_id: 'sytue.eu',
    next: '/account?pk=ok',
  };
  /** The authenticator: it records what it is asked and answers with the vector PRF. */
  function authenticator(prf: Uint8Array | null = unb64(vectors.prf_output)) {
    const asked: Record<string, unknown>[] = [];
    return {
      asked,
      credentials: {
        get: async (options: { publicKey: Record<string, unknown> }) => {
          asked.push(options.publicKey);
          return {
            getClientExtensionResults: () =>
              prf ? { prf: { results: { first: prf.slice().buffer } } } : {},
          };
        },
      },
    };
  }

  test('the PRF given at creation seals the envelope right away, with no second touch', async () => {
    const e2e = load(fakeWindow(), 'comun.js', 'passkey.js');
    await e2e.saveUnlock(vectors.user_id, key.slice());
    await e2e.store.put('enroll', {
      v: 2,
      cred: vectors.credential_id,
      kek: await kekKey(passkeyKEK),
      at: Date.now() - 1_000,
    });
    const a = authenticator();
    const { f, calls } = recorder();
    expect(await e2e.passkeyEnroll(cfg, { credentials: a.credentials, fetch: f })).toBe(true);
    expect(a.asked).toEqual([]);
    expect(calls.map((c) => c.url)).toEqual(['/e2e/envelopes']);
    const body = JSON.parse(calls[0]!.body) as { envelope: Envelope; sub: string };
    expect(body.sub).toBe(vectors.user_id);
    expect(body.envelope).toMatchObject({ kind: 'passkey', credential_id: vectors.credential_id });
    expect(
      b64(await e2e.openEnvelope(await kekKey(passkeyKEK), vectors.user_id, body.envelope)),
    ).toBe(vectors.unlock_key);
    expectNoSecrets(calls, [key, passkeyKEK]);
    // The KEK left by the creation is used once.
    expect(await e2e.store.get('enroll')).toBeUndefined();
    await expectSealedStore(e2e.store, [key, passkeyKEK]);
  });

  test('otherwise the passkey is asked once in Sytue ID, for that credential and with the PRF', async () => {
    const e2e = load(fakeWindow(), 'comun.js', 'passkey.js');
    await e2e.saveUnlock(vectors.user_id, key.slice());
    const a = authenticator();
    const { f, calls } = recorder();
    expect(await e2e.passkeyEnroll(cfg, { credentials: a.credentials, fetch: f })).toBe(true);
    expect(a.asked).toHaveLength(1);
    const asked = a.asked[0] as {
      rpId: string;
      allowCredentials: { id: Uint8Array }[];
      extensions: { prf: { eval: { first: Uint8Array } } };
    };
    expect(asked.rpId).toBe('sytue.eu');
    expect(b64u(asked.allowCredentials[0]!.id)).toBe(vectors.credential_id);
    expect(b64(asked.extensions.prf.eval.first)).toBe(vectors.prf_input);
    const body = JSON.parse(calls[0]!.body) as { envelope: Envelope };
    expect(
      b64(await e2e.openEnvelope(await kekKey(passkeyKEK), vectors.user_id, body.envelope)),
    ).toBe(vectors.unlock_key);
  });

  // Una passkey que se pidió y no dio PRF lo dice («noprf») en vez de volver como si
  // nada: la página avisa de que sirve para entrar pero no abre los datos cifrados.
  // VISTO EN ROJO (2026-12-07): con el autenticador sin PRF devolvía false, igual que
  // un navegador sin la clave.
  test('a browser without the unlock key, or an authenticator without PRF, uploads nothing', async () => {
    const e2e = load(fakeWindow(), 'comun.js', 'passkey.js');
    const a = authenticator();
    const { f, calls } = recorder();
    expect(await e2e.passkeyEnroll(cfg, { credentials: a.credentials, fetch: f })).toBe(false);
    expect(a.asked).toEqual([]);
    await e2e.saveUnlock(vectors.user_id, key.slice());
    expect(
      await e2e.passkeyEnroll(cfg, { credentials: authenticator(null).credentials, fetch: f }),
    ).toBe('noprf');
    // Sin ceremonia no hay nada que decir de la PRF: vuelve como siempre.
    expect(await e2e.passkeyEnroll(cfg, { fetch: f })).toBe(false);
    expect(calls).toEqual([]);
  });

  // D4: una cuenta que no ha tenido nunca clave (ni contraseña: entra por el SSO de
  // su organización) la crea con su primera passkey con PRF, en este origen y en el
  // mismo alta. Antes salía sin hacer nada y la clave solo nacía si la persona volvía
  // a entrar con esa passkey.
  // VISTO EN ROJO (2026-12-07): passkeyEnroll devolvía false y no subía ningún sobre.
  test('an account that never had a key creates it with its first passkey, and keeps it here', async () => {
    for (const ceremony of [false, true]) {
      const e2e = load(fakeWindow(), 'comun.js', 'passkey.js');
      if (!ceremony)
        await e2e.store.put('enroll', {
          v: 2,
          cred: vectors.credential_id,
          kek: await kekKey(passkeyKEK),
          at: Date.now() - 1_000,
        });
      const a = authenticator();
      const { f, calls } = recorder();
      expect(
        await e2e.passkeyEnroll({ ...cfg, first: true }, { credentials: a.credentials, fetch: f }),
      ).toBe(true);
      expect(a.asked).toHaveLength(ceremony ? 1 : 0);
      expect(calls.map((c) => c.url)).toEqual(['/e2e/envelopes']);
      const body = JSON.parse(calls[0]!.body) as {
        envelope: Envelope;
        reset: boolean;
        sub: string;
      };
      expect(body.reset).toBe(false);
      expect(body.sub).toBe(vectors.user_id);
      expect(body.envelope).toMatchObject({
        kind: 'passkey',
        credential_id: vectors.credential_id,
      });
      // Se abre con la KEK de esa passkey, y es la clave que este navegador guarda.
      const created = await e2e.openEnvelope(
        await kekKey(passkeyKEK),
        vectors.user_id,
        body.envelope,
      );
      const rec = (await e2e.load('auk:' + vectors.user_id)) as { hint: string } | null;
      expect(rec?.hint).toBe(body.envelope.hint);
      expect(rec?.hint).toBe(b64(await e2e.hint(created)));
      expectNoSecrets(calls, [created, passkeyKEK]);
      await expectSealedStore(e2e.store, [created, passkeyKEK]);
    }
  });

  // Otro dispositivo creó la suya a la vez (el almacén contesta 409): esta no se
  // guarda, y el siguiente inicio de sesión abre la de aquel, como en el relevo.
  // VISTO EN ROJO (2026-12-07): antes de `first`, no subía ningún sobre; y guardando
  // la clave antes del PUT, quedaba `auk:` de una clave que el servidor rechazó.
  test('a first key the server refuses (another device made one) is not kept', async () => {
    const e2e = load(fakeWindow(), 'comun.js', 'passkey.js');
    const { f, calls } = recorder(() => null);
    expect(
      await e2e.passkeyEnroll(
        { ...cfg, first: true },
        { credentials: authenticator().credentials, fetch: f },
      ),
    ).toBe(false);
    expect(calls.map((c) => c.url)).toEqual(['/e2e/envelopes']);
    expect(await e2e.load('auk:' + vectors.user_id)).toBeNull();
    // Y una sin PRF no crea nada: lo dice.
    const otra = load(fakeWindow(), 'comun.js', 'passkey.js');
    const vacio = recorder();
    expect(
      await otra.passkeyEnroll(
        { ...cfg, first: true },
        { credentials: authenticator(null).credentials, fetch: vacio.f },
      ),
    ).toBe('noprf');
    expect(vacio.calls).toEqual([]);
    expect(await otra.load('auk:' + vectors.user_id)).toBeNull();
  });

  /** The /e2e/passkey page over a document with its block, the sections and an authenticator. */
  async function passkeyPage(prf: Uint8Array | null) {
    const replaced: string[] = [];
    const el = (extra: Record<string, unknown> = {}) => ({ hidden: true, ...extra });
    const els: Record<string, Record<string, unknown>> = {
      'e2e-passkey': {
        textContent: JSON.stringify({ ...cfg, next: '/account?pk=ok#claves', first: true }),
      },
      'e2e-working': el({ hidden: false }),
      'e2e-passkey-ask': el(),
      'e2e-passkey-go': el({ addEventListener: () => {} }),
      'e2e-passkey-noprf': el(),
    };
    const win = fakeWindow({
      document: { getElementById: (id: string) => els[id] ?? null },
      location: { origin: 'https://id.sytue.eu', replace: (u: string) => void replaced.push(u) },
      navigator: { credentials: authenticator(prf).credentials },
      PublicKeyCredential: function () {},
      fetch: recorder().f,
    });
    new Function('window', source('comun.js'))(win);
    (win.SytueE2E as E2E).store = memoryStore();
    new Function('window', source('passkey.js'))(win);
    await new Promise((resolve) => globalThis.setTimeout(resolve, 50));
    return {
      replaced,
      noprf: els['e2e-passkey-noprf']!.hidden,
      working: els['e2e-working']!.hidden,
    };
  }

  // La página no vuelve en silencio con una passkey que no abre nada: enseña el aviso
  // con «Añadir otra passkey» y «Seguir sin desbloquear».
  // VISTO EN ROJO (2026-12-07): volvía a «Mi cuenta» sin enseñar nada.
  test('the page says when the new passkey cannot open the encrypted data, and stays', async () => {
    expect(await passkeyPage(null)).toEqual({ replaced: [], noprf: false, working: true });
    expect(await passkeyPage(unb64(vectors.prf_output))).toEqual({
      replaced: ['https://id.sytue.eu/account?pk=ok#claves'],
      noprf: true,
      working: false,
    });
  });
});

// El PUT de un sobre, uno solo para el relevo y el alta de una passkey: lo copiaban
// los dos, y el del alta no decía por qué lo rechazaba el servidor.
// VISTO EN ROJO (2026-12-07): E.putEnvelope no existía; y sin el `code` en su error,
// también la prueba del relevo que no deja empezar de cero.
describe('putEnvelope', () => {
  test('one PUT from this origin; a refusal carries the code and the status of the API', async () => {
    const e2e = load(fakeWindow(), 'comun.js');
    const { f, calls } = recorder();
    await e2e.putEnvelope(f, vectors.user_id, vectors.passkey_envelope, false);
    expect(calls.map((c) => c.url)).toEqual(['/e2e/envelopes']);
    expect(JSON.parse(calls[0]!.body)).toEqual({
      envelope: vectors.passkey_envelope,
      reset: false,
      sub: vectors.user_id,
    });
    const refused = (async () =>
      new Response(JSON.stringify({ error: { code: 'unlock_reset_verify', message: 'x' } }), {
        status: 403,
      })) as unknown as typeof fetch;
    const err = (await e2e
      .putEnvelope(refused, vectors.user_id, vectors.passkey_envelope, true)
      .then(
        () => null,
        (e: unknown) => e,
      )) as { code?: string; status?: number } | null;
    expect(err).toMatchObject({ code: 'unlock_reset_verify', status: 403 });
    const broken = (async () => new Response('<html>', { status: 502 })) as unknown as typeof fetch;
    const rota = (await e2e
      .putEnvelope(broken, vectors.user_id, vectors.passkey_envelope, false)
      .then(
        () => null,
        (e: unknown) => e,
      )) as { code?: string; status?: number } | null;
    expect(rota).toMatchObject({ code: '', status: 502 });
  });
});

describe('a password change re-seals the envelope at once (ADR 0085)', () => {
  const now = 1_000_000_000;
  const relayCfg = {
    sub: vectors.user_id,
    next: 'https://mail.sytue.eu/auth/callback?code=c&state=s',
    app_key: '',
    salt: passwordKDF.salt,
    creds: [] as string[],
    auth_age: 5_000,
    hint: vectors.hint,
    envelopes: [vectors.password_envelope],
  };
  /** A browser where the person signed in with their password: the relay kept a copy of the envelope. */
  async function signedIn(...scripts: string[]) {
    // The page checks that this browser has IndexedDB; the store itself is the test's.
    const win = fakeWindow({ indexedDB: {} });
    const e2e = load(win, 'comun.js', 'relay.js', ...scripts);
    await e2e.store.put('pending', {
      v: 2,
      kind: 'password',
      kek: await kekKey(passwordKEK),
      kdf: passwordKDF,
      legacy: [],
      at: now - 10_000,
    });
    const { f } = recorder();
    await e2e.relay(relayCfg, { fetch: f, now: () => now });
    return { e2e, win };
  }

  test('the relay keeps the current password envelope (public) next to the key', async () => {
    const { e2e } = await signedIn();
    const rec = (await e2e.load('auk:' + vectors.user_id)) as { pw: Envelope };
    expect(rec.pw).toMatchObject({
      kind: 'password',
      ciphertext: vectors.password_envelope.ciphertext,
      hint: vectors.hint,
    });
    await expectSealedStore(e2e.store, [key, passwordKEK]);
  });

  test('only the current password gets an envelope for the new one, with the same salt', async () => {
    const { e2e } = await signedIn();
    const fresh = 'otra contraseña larga ñ€';
    const wrong = await e2e.passwordEnvelope({
      sub: vectors.user_id,
      current: 'no es la actual',
      next: fresh,
    });
    expect(wrong).toEqual({ error: 'wrong' });
    const r = await e2e.passwordEnvelope({
      sub: vectors.user_id,
      current: vectors.password,
      next: fresh,
    });
    expect(r.envelope!.kdf).toEqual(passwordKDF);
    expect(r.envelope!.hint).toBe(vectors.hint);
    const kek = await e2e.passwordKEK(fresh, passwordKDF);
    expect(b64(await e2e.openEnvelope(kek, vectors.user_id, r.envelope!))).toBe(vectors.unlock_key);
    // Without the copy (another person, a browser that never saw the password): nothing.
    expect(
      await e2e.passwordEnvelope({ sub: 'otra', current: vectors.password, next: fresh }),
    ).toEqual({ error: 'signin' });
  }, 30_000);

  test('the bridge does it only for «Mi cuenta»', async () => {
    const { e2e } = await signedIn('bridge.js');
    const sent: { msg: Record<string, unknown> }[] = [];
    const parent = { postMessage: (msg: Record<string, unknown>) => sent.push({ msg }) };
    const ask = (password: boolean) => {
      const frame = fakeWindow({ parent });
      const b = load(frame, 'comun.js', 'bridge.js');
      b.store = e2e.store;
      b.bridge(
        { origin: 'https://account.sytue.eu', ...(password ? { password: true } : {}) },
        frame,
      );
      for (const fn of frame.listeners.message ?? [])
        fn({
          data: {
            type: 'sytue-e2e-password',
            id: password ? 'yes' : 'no',
            sub: vectors.user_id,
            current: vectors.password,
            next: 'otra contraseña larga ñ€',
          },
          origin: 'https://account.sytue.eu',
          source: parent,
        });
    };
    ask(false);
    ask(true);
    for (let i = 0; i < 400 && !sent.some((s) => s.msg.id === 'yes'); i++)
      await new Promise((r) => setTimeout(r, 25));
    expect(sent.some((s) => s.msg.id === 'no')).toBe(false);
    const out = sent.find((s) => s.msg.id === 'yes')!.msg as { ok: boolean; envelope: Envelope };
    expect(out.ok).toBe(true);
    expect(out.envelope.kind).toBe('password');
  }, 30_000);

  test('the Sytue ID account page sends the envelope with the change, and the change even without it', async () => {
    const { e2e } = await signedIn('cuenta.js');
    const handlers: Record<string, (e: unknown) => void> = {};
    const fields: Record<string, { value: string; disabled?: boolean }> = {
      'input[name=current_password]': { value: vectors.password },
      'input[name=new_password]': { value: 'otra contraseña larga ñ€' },
      'input[name=unlock_envelope]': { value: '' },
      'button[type=submit]': { value: '' },
    };
    let submitted = 0;
    const form = {
      getAttribute: (n: string) => (n === 'data-sub' ? vectors.user_id : null),
      addEventListener: (type: string, fn: (e: unknown) => void) => (handlers[type] = fn),
      querySelector: (q: string) => fields[q] ?? null,
    };
    e2e.passwordChangeForm(form, { submit: () => submitted++ });
    let prevented = false;
    handlers.submit!({ defaultPrevented: false, preventDefault: () => (prevented = true) });
    expect(prevented).toBe(true);
    for (let i = 0; i < 400 && !submitted; i++) await new Promise((r) => setTimeout(r, 25));
    expect(submitted).toBe(1);
    const env = JSON.parse(fields['input[name=unlock_envelope]']!.value) as Envelope;
    const kek = await e2e.passwordKEK('otra contraseña larga ñ€', passwordKDF);
    expect(b64(await e2e.openEnvelope(kek, vectors.user_id, env))).toBe(vectors.unlock_key);
  }, 30_000);
});

describe('the way back to a mobile app (ADR 0085)', () => {
  const android =
    'Mozilla/5.0 (Linux; Android 15; Pixel 9) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/139.0.0.0 Mobile Safari/537.36';
  const iphone =
    'Mozilla/5.0 (iPhone; CPU iPhone OS 18_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.5 Mobile/15E148 Safari/604.1';
  const next = 'sytue-mail://auth/callback?code=c0de&state=st4te';

  test('on Android it leaves by itself as an intent to the app scheme, and the button keeps the scheme', () => {
    const e2e = load(fakeWindow(), 'comun.js', 'relay.js');
    const to = e2e.returnTo(next, 'B10B', android);
    expect(to.auto).toBe(
      'intent://auth/callback?code=c0de&state=st4te&sytue_unlock=B10B#Intent;scheme=sytue-mail;end',
    );
    expect(to.manual).toBe(next + '&sytue_unlock=B10B');
  });

  test('everywhere else, and for the web or the desktop loopback, the URL is left as it is', () => {
    const e2e = load(fakeWindow(), 'comun.js', 'relay.js');
    for (const [url, ua] of [
      [next, iphone],
      ['https://mail.sytue.eu/auth/callback?code=c', android],
      ['http://127.0.0.1:8921/auth/callback?code=c', android],
    ] as const) {
      const to = e2e.returnTo(url, '', ua);
      expect(to).toEqual({ auto: url, manual: url });
    }
    // A delivery is added with the right separator.
    expect(e2e.returnTo('sytue://auth/callback', 'X', iphone).auto).toBe(
      'sytue://auth/callback?sytue_unlock=X',
    );
  });

  test('the relay page uses it for both ways back', () => {
    const relay = source('relay.js');
    expect(relay).toContain('E.returnTo(');
    expect(relay).toContain('link.href = to.manual');
    expect(relay).toContain('global.location.replace(to.auto)');
  });
});

describe('direct post-quantum vault (ADR 0086)', () => {
  interface PqVaultVector {
    unlock_key: string;
    hint: string;
    tenant: string;
    product: string;
    subject: string;
    secret: { v: 1; profile: string; identity: string; owner_key: string };
    wrapper: {
      v: 1;
      kind: 'sytue-id';
      profile: string;
      key_id: string;
      recipient: string;
      kdf: { alg: string; hint: string };
      nonce: string;
      ciphertext: string;
    };
  }
  const pqVector = JSON.parse(
    readFileSync(
      join(import.meta.dir, '../../../../../nucleo/recoverywrap/testdata/boveda_pq.json'),
      'utf8',
    ),
  ) as PqVaultVector;

  test('bridge unwraps the shared Go vector, keeps keys sealed, and upgrades pre-ADR-0086 records lazily', async () => {
    const e2e = load(fakeWindow(), 'comun.js', 'bridge.js');
    const auk = unb64(pqVector.unlock_key);
    await e2e.saveUnlock(pqVector.subject, auk.slice());
    const opened = await e2e.bridgeVaultUnwrap({
      sub: pqVector.subject,
      tenant: pqVector.tenant,
      product: pqVector.product,
      wrappers: [pqVector.wrapper],
    });
    expect(opened).toEqual({
      secret: pqVector.secret,
      key_id: pqVector.wrapper.key_id,
      recipient: pqVector.wrapper.recipient,
      profile: pqVector.wrapper.profile,
    });
    await expectSealedStore(e2e.store, [auk], [pqVector.secret.identity]);

    // Existing browser logged in before ADR 0086: record lacks `vaultWrap`.
    const rec = (await e2e.store.get('auk:' + pqVector.subject)) as Record<string, unknown>;
    delete rec.vaultWrap;
    await e2e.store.put('auk:' + pqVector.subject, rec);

    const lazy = await e2e.bridgeVaultUnwrap({
      sub: pqVector.subject,
      tenant: pqVector.tenant,
      product: pqVector.product,
      wrappers: [pqVector.wrapper],
    });
    expect(lazy.secret).toEqual(pqVector.secret);
    const upgraded = (await e2e.store.get('auk:' + pqVector.subject)) as Record<string, unknown>;
    expect(upgraded.vaultWrap).toBeInstanceOf(CryptoKey);
    expect((upgraded.vaultWrap as CryptoKey).extractable).toBe(false);
    await expectSealedStore(e2e.store, [auk], [pqVector.secret.identity]);
  });

  test('the vault secret carries the hybrid signing key of ADR 0087 through the bridge, both ways', async () => {
    // El vector de la firma va dentro de boveda_pq.json (clave «firma»).
    const firma = (
      JSON.parse(
        readFileSync(
          join(import.meta.dir, '../../../../../nucleo/recoverywrap/testdata/boveda_pq.json'),
          'utf8',
        ),
      ) as {
        firma: {
          signing_key: string;
          unlock_key: string;
          tenant: string;
          product: string;
          subject: string;
          secret: PqVaultVector['secret'] & { signing_key: string };
          wrapper: PqVaultVector['wrapper'];
        };
      }
    ).firma;
    const e2e = load(fakeWindow(), 'comun.js', 'bridge.js');
    await e2e.saveUnlock(firma.subject, unb64(firma.unlock_key));
    const scope = { sub: firma.subject, tenant: firma.tenant, product: firma.product };
    // A vault sealed by the Go core opens here with its signing key untouched.
    const opened = await e2e.bridgeVaultUnwrap({ ...scope, wrappers: [firma.wrapper] });
    expect(opened.secret).toEqual(firma.secret);
    expect((opened.secret as { signing_key: string }).signing_key).toBe(firma.signing_key);
    // And one sealed here keeps it: sealing used to drop every field but three.
    const wrap = {
      ...scope,
      profile: firma.wrapper.profile,
      key_id: firma.wrapper.key_id,
      recipient: firma.wrapper.recipient,
    };
    const wrapped = await e2e.bridgeVaultWrap({ ...wrap, secret: firma.secret });
    const again = await e2e.bridgeVaultUnwrap({ ...scope, wrappers: [wrapped.wrapper] });
    expect(again.secret).toEqual(firma.secret);
    // A vault from before ADR 0087 still seals without one, and nothing is invented.
    const { signing_key: _dropped, ...older } = firma.secret;
    const plain = await e2e.bridgeVaultWrap({ ...wrap, secret: older });
    const reopened = await e2e.bridgeVaultUnwrap({ ...scope, wrappers: [plain.wrapper] });
    expect(reopened.secret).toEqual(older);
    // A malformed signing key is refused instead of being sealed.
    for (const signing_key of ['', 'AAAA', firma.signing_key.slice(0, -2), 42]) {
      expect(await e2e.bridgeVaultWrap({ ...wrap, secret: { ...older, signing_key } })).toEqual({
        error: 'invalid',
      });
    }
  });

  test('bridge wraps/unwraps per product, rejects cross-product AAD tampering, and checks origin allowlist', async () => {
    const sent: { msg: Record<string, unknown> }[] = [];
    const parent = { postMessage: (msg: Record<string, unknown>) => sent.push({ msg }) };
    const win = fakeWindow({ parent });
    const e2e = load(win, 'comun.js', 'bridge.js');
    const auk = unb64(pqVector.unlock_key);
    await e2e.saveUnlock(pqVector.subject, auk.slice());

    expect(e2e.productAllowed('https://drive.sytue.eu', 'drive')).toBe(true);
    expect(e2e.productAllowed('https://one.sytue.eu', 'hub')).toBe(true);
    expect(e2e.productAllowed('https://mi-org.sytue.eu', 'notes')).toBe(true);
    expect(e2e.productAllowed('https://notes.sytue.eu', 'drive')).toBe(false);
    expect(e2e.productAllowed('https://drive.sytue.eu', 'invalid')).toBe(false);

    const wrapped = await e2e.bridgeVaultWrap({
      sub: pqVector.subject,
      tenant: pqVector.tenant,
      product: 'notes',
      profile: pqVector.wrapper.profile,
      key_id: pqVector.wrapper.key_id,
      recipient: pqVector.wrapper.recipient,
      secret: pqVector.secret,
    });
    expect(wrapped.wrapper).toBeDefined();
    const wrongProduct = await e2e.bridgeVaultUnwrap({
      sub: pqVector.subject,
      tenant: pqVector.tenant,
      product: 'drive',
      wrappers: [wrapped.wrapper],
    });
    expect(wrongProduct).toEqual({ error: 'wrong' });
    const missingSub = await e2e.bridgeVaultUnwrap({
      sub: 'other-user',
      tenant: pqVector.tenant,
      product: 'notes',
      wrappers: [wrapped.wrapper],
    });
    expect(missingSub).toEqual({ error: 'signin' });

    // Origin isolation through postMessage: drive origin cannot touch notes vault.
    e2e.bridge({ origin: 'https://drive.sytue.eu' }, win);
    for (const fn of win.listeners.message ?? []) {
      fn({
        data: {
          type: 'sytue-e2e-vault-unwrap',
          id: 'cross',
          sub: pqVector.subject,
          tenant: pqVector.tenant,
          product: 'notes',
          wrappers: [wrapped.wrapper],
        },
        origin: 'https://drive.sytue.eu',
        source: parent,
      });
      fn({
        data: {
          type: 'sytue-e2e-vault-unwrap',
          id: 'own',
          sub: pqVector.subject,
          tenant: pqVector.tenant,
          product: 'drive',
          wrappers: [pqVector.wrapper],
        },
        origin: 'https://drive.sytue.eu',
        source: parent,
      });
    }
    for (let i = 0; i < 100 && !sent.some((s) => s.msg.id === 'own'); i++)
      await new Promise((r) => setTimeout(r, 10));
    expect(sent.find((s) => s.msg.id === 'cross')?.msg).toMatchObject({
      ok: false,
      error: 'account',
    });
    expect(sent.find((s) => s.msg.id === 'own')?.msg).toMatchObject({
      ok: true,
      key_id: pqVector.wrapper.key_id,
      secret: pqVector.secret,
    });
  });

  test('Photos, en su host, abre la bóveda de Drive para subir originales, pero no la crea ni abre otras', async () => {
    const sent: { msg: Record<string, unknown> }[] = [];
    const parent = { postMessage: (msg: Record<string, unknown>) => sent.push({ msg }) };
    const win = fakeWindow({ parent });
    const e2e = load(win, 'comun.js', 'bridge.js');
    await e2e.saveUnlock(pqVector.subject, unb64(pqVector.unlock_key).slice());

    expect(e2e.productOpenAllowed('https://photos.sytue.eu', 'drive')).toBe(true);
    expect(e2e.productAllowed('https://photos.sytue.eu', 'drive')).toBe(false);
    expect(e2e.productOpenAllowed('https://photos.sytue.eu', 'notes')).toBe(false);
    expect(e2e.productOpenAllowed('https://notes.sytue.eu', 'drive')).toBe(false);
    expect(e2e.productOpenAllowed('https://drive.sytue.eu', 'drive')).toBe(true);
    expect(e2e.productOpenAllowed('https://mi-org.sytue.eu', 'drive')).toBe(true);
    expect(e2e.productOpenAllowed('https://photos.sytue.eu', 'invalid')).toBe(false);

    e2e.bridge({ origin: 'https://photos.sytue.eu' }, win);
    for (const fn of win.listeners.message ?? []) {
      fn({
        data: {
          type: 'sytue-e2e-vault-unwrap',
          id: 'abre',
          sub: pqVector.subject,
          tenant: pqVector.tenant,
          product: 'drive',
          wrappers: [pqVector.wrapper],
        },
        origin: 'https://photos.sytue.eu',
        source: parent,
      });
      fn({
        data: {
          type: 'sytue-e2e-vault-wrap',
          id: 'crea',
          sub: pqVector.subject,
          tenant: pqVector.tenant,
          product: 'drive',
          profile: pqVector.wrapper.profile,
          key_id: pqVector.wrapper.key_id,
          recipient: pqVector.wrapper.recipient,
          secret: pqVector.secret,
        },
        origin: 'https://photos.sytue.eu',
        source: parent,
      });
    }
    for (let i = 0; i < 100 && !sent.some((s) => s.msg.id === 'abre'); i++)
      await new Promise((r) => setTimeout(r, 10));
    expect(sent.find((s) => s.msg.id === 'crea')?.msg).toMatchObject({
      ok: false,
      error: 'account',
    });
    expect(sent.find((s) => s.msg.id === 'abre')?.msg).toMatchObject({
      ok: true,
      key_id: pqVector.wrapper.key_id,
    });
  });

  // VISTO EN ROJO con la lista de antes: `rooms` y `one` se quedaban en `false`, y en su
  // host «Guardar en mi Drive» y los recientes de la portada no podían abrir el Drive.
  test('todas las apps que usan el Drive cifrado lo abren en su host, y ninguna lo crea', () => {
    const reglas = load(fakeWindow(), 'comun.js', 'bridge.js');
    for (const host of [
      'photos',
      'mail',
      'docus',
      'calcus',
      'diapos',
      'certipdf',
      'rooms',
      'one',
    ]) {
      const origen = `https://${host}.sytue.eu`;
      expect([host, reglas.productOpenAllowed(origen, 'drive')]).toEqual([host, true]);
      expect([host, reglas.productAllowed(origen, 'drive')]).toEqual([host, false]);
    }
    for (const host of ['calendar', 'contacts', 'cast', 'web', 'www', 'account'])
      expect(reglas.productOpenAllowed(`https://${host}.sytue.eu`, 'drive')).toBe(false);
  });

  test('Docus, Calcus y Diapos, en su host, abren la bóveda de Drive para guardar documentos, pero no la crean', async () => {
    const reglas = load(fakeWindow(), 'comun.js', 'bridge.js');
    const e2eOpen = reglas.productOpenAllowed;
    const e2eAllowed = reglas.productAllowed;
    for (const host of ['docus', 'calcus', 'diapos']) {
      const origin = `https://${host}.sytue.eu`;
      expect(e2eOpen(origin, 'drive')).toBe(true);
      expect(e2eAllowed(origin, 'drive')).toBe(false);
      // Solo la de Drive: ni la de otro producto ni, desde otro host, la suya.
      expect(e2eOpen(origin, 'notes')).toBe(false);
      expect(e2eOpen(origin, 'photos')).toBe(false);
    }

    const sent: { msg: Record<string, unknown> }[] = [];
    const parent = { postMessage: (msg: Record<string, unknown>) => sent.push({ msg }) };
    const win = fakeWindow({ parent });
    const e2e = load(win, 'comun.js', 'bridge.js');
    await e2e.saveUnlock(pqVector.subject, unb64(pqVector.unlock_key).slice());
    e2e.bridge({ origin: 'https://docus.sytue.eu' }, win);
    for (const fn of win.listeners.message ?? []) {
      fn({
        data: {
          type: 'sytue-e2e-vault-unwrap',
          id: 'abre',
          sub: pqVector.subject,
          tenant: pqVector.tenant,
          product: 'drive',
          wrappers: [pqVector.wrapper],
        },
        origin: 'https://docus.sytue.eu',
        source: parent,
      });
      fn({
        data: {
          type: 'sytue-e2e-vault-wrap',
          id: 'crea',
          sub: pqVector.subject,
          tenant: pqVector.tenant,
          product: 'drive',
          profile: pqVector.wrapper.profile,
          key_id: pqVector.wrapper.key_id,
          recipient: pqVector.wrapper.recipient,
          secret: pqVector.secret,
        },
        origin: 'https://docus.sytue.eu',
        source: parent,
      });
    }
    for (let i = 0; i < 100 && !sent.some((s) => s.msg.id === 'abre'); i++)
      await new Promise((r) => setTimeout(r, 10));
    expect(sent.find((s) => s.msg.id === 'crea')?.msg).toMatchObject({
      ok: false,
      error: 'account',
    });
    expect(sent.find((s) => s.msg.id === 'abre')?.msg).toMatchObject({
      ok: true,
      key_id: pqVector.wrapper.key_id,
    });
  });

  test('CertiPDF, en su host, abre la bóveda de Drive para firmar en el dispositivo, pero no la crea ni abre otras', async () => {
    const reglas = load(fakeWindow(), 'comun.js', 'bridge.js');
    const origen = 'https://certipdf.sytue.eu';
    // Abre (solo abre) la de Drive: lee el PDF cifrado y deja el firmado (ADR 0086).
    expect(reglas.productOpenAllowed(origen, 'drive')).toBe(true);
    // Crearla, vaciarla o volver a sellarla sigue siendo solo de Drive.
    expect(reglas.productAllowed(origen, 'drive')).toBe(false);
    // Su propia bóveda (`pdf`) sí, como siempre; ninguna otra.
    expect(reglas.productAllowed(origen, 'pdf')).toBe(true);
    expect(reglas.productOpenAllowed(origen, 'photos')).toBe(false);
    expect(reglas.productOpenAllowed(origen, 'mail')).toBe(false);

    const sent: { msg: Record<string, unknown> }[] = [];
    const parent = { postMessage: (msg: Record<string, unknown>) => sent.push({ msg }) };
    const win = fakeWindow({ parent });
    const e2e = load(win, 'comun.js', 'bridge.js');
    await e2e.saveUnlock(pqVector.subject, unb64(pqVector.unlock_key).slice());
    e2e.bridge({ origin: origen }, win);
    for (const fn of win.listeners.message ?? []) {
      fn({
        data: {
          type: 'sytue-e2e-vault-unwrap',
          id: 'abre',
          sub: pqVector.subject,
          tenant: pqVector.tenant,
          product: 'drive',
          wrappers: [pqVector.wrapper],
        },
        origin: origen,
        source: parent,
      });
      fn({
        data: {
          type: 'sytue-e2e-vault-wrap',
          id: 'crea',
          sub: pqVector.subject,
          tenant: pqVector.tenant,
          product: 'drive',
          profile: pqVector.wrapper.profile,
          key_id: pqVector.wrapper.key_id,
          recipient: pqVector.wrapper.recipient,
          secret: pqVector.secret,
        },
        origin: origen,
        source: parent,
      });
    }
    for (let i = 0; i < 100 && !sent.some((s) => s.msg.id === 'abre'); i++)
      await new Promise((r) => setTimeout(r, 10));
    expect(sent.find((s) => s.msg.id === 'crea')?.msg).toMatchObject({
      ok: false,
      error: 'account',
    });
    expect(sent.find((s) => s.msg.id === 'abre')?.msg).toMatchObject({
      ok: true,
      key_id: pqVector.wrapper.key_id,
    });
  });

  test('Mail, en su host, abre la bóveda de Drive para guardar y adjuntar ficheros, pero no la crea ni abre otras', async () => {
    const reglas = load(fakeWindow(), 'comun.js', 'bridge.js');
    const origen = 'https://mail.sytue.eu';
    // Abre (solo abre) la de Drive: «Guardar en Drive» y «Adjuntar de Drive» (ADR 0095).
    expect(reglas.productOpenAllowed(origen, 'drive')).toBe(true);
    // Crearla, vaciarla o volver a sellarla sigue siendo solo de Drive.
    expect(reglas.productAllowed(origen, 'drive')).toBe(false);
    // Su propia bóveda (`mail`) sí, como siempre; ninguna otra.
    expect(reglas.productAllowed(origen, 'mail')).toBe(true);
    expect(reglas.productOpenAllowed(origen, 'photos')).toBe(false);
    expect(reglas.productOpenAllowed(origen, 'notes')).toBe(false);

    const sent: { msg: Record<string, unknown> }[] = [];
    const parent = { postMessage: (msg: Record<string, unknown>) => sent.push({ msg }) };
    const win = fakeWindow({ parent });
    const e2e = load(win, 'comun.js', 'bridge.js');
    await e2e.saveUnlock(pqVector.subject, unb64(pqVector.unlock_key).slice());
    e2e.bridge({ origin: origen }, win);
    for (const fn of win.listeners.message ?? []) {
      fn({
        data: {
          type: 'sytue-e2e-vault-unwrap',
          id: 'abre',
          sub: pqVector.subject,
          tenant: pqVector.tenant,
          product: 'drive',
          wrappers: [pqVector.wrapper],
        },
        origin: origen,
        source: parent,
      });
      fn({
        data: {
          type: 'sytue-e2e-vault-wrap',
          id: 'crea',
          sub: pqVector.subject,
          tenant: pqVector.tenant,
          product: 'drive',
          profile: pqVector.wrapper.profile,
          key_id: pqVector.wrapper.key_id,
          recipient: pqVector.wrapper.recipient,
          secret: pqVector.secret,
        },
        origin: origen,
        source: parent,
      });
    }
    for (let i = 0; i < 100 && !sent.some((s) => s.msg.id === 'abre'); i++)
      await new Promise((r) => setTimeout(r, 10));
    expect(sent.find((s) => s.msg.id === 'crea')?.msg).toMatchObject({
      ok: false,
      error: 'account',
    });
    expect(sent.find((s) => s.msg.id === 'abre')?.msg).toMatchObject({
      ok: true,
      key_id: pqVector.wrapper.key_id,
    });
  });

  test('a pre-ADR-0086 record that cannot be upgraded asks to sign in, never «unavailable» forever', async () => {
    const e2e = load(fakeWindow(), 'comun.js', 'bridge.js');
    const auk = unb64(pqVector.unlock_key);
    await e2e.saveUnlock(pqVector.subject, auk.slice());
    const rec = (await e2e.store.get('auk:' + pqVector.subject)) as Record<string, unknown>;
    delete rec.vaultWrap;
    // Its box was sealed with a store key this browser no longer has.
    rec.box = { iv: b64(new Uint8Array(12)), ct: b64(new Uint8Array(48)) };
    await e2e.store.put('auk:' + pqVector.subject, rec);
    const args = {
      sub: pqVector.subject,
      tenant: pqVector.tenant,
      product: pqVector.product,
    };
    expect(await e2e.bridgeVaultUnwrap({ ...args, wrappers: [pqVector.wrapper] })).toEqual({
      error: 'signin',
    });
    expect(
      await e2e.bridgeVaultWrap({
        ...args,
        profile: pqVector.wrapper.profile,
        key_id: pqVector.wrapper.key_id,
        recipient: pqVector.wrapper.recipient,
        secret: pqVector.secret,
      }),
    ).toEqual({ error: 'signin' });
  });

  test('a stale unlock key answers «wrong» with a one-time key; the return replaces it and opens', async () => {
    const sent: { msg: Record<string, unknown> }[] = [];
    const parent = {
      postMessage: (msg: Record<string, unknown>) => sent.push({ msg: structuredClone(msg) }),
    };
    const win = fakeWindow({ parent });
    const e2e = load(win, 'comun.js', 'bridge.js');
    // Safari's bridge in this app kept an EARLIER unlock key of the same person.
    await e2e.saveUnlock(pqVector.subject, crypto.getRandomValues(new Uint8Array(32)));
    e2e.bridge({ origin: 'https://drive.sytue.eu' }, win);
    const ask = (id: string, handoff?: string) => {
      for (const fn of win.listeners.message ?? [])
        fn({
          data: {
            type: 'sytue-e2e-vault-unwrap',
            id,
            sub: pqVector.subject,
            tenant: pqVector.tenant,
            product: pqVector.product,
            wrappers: [pqVector.wrapper],
            ...(handoff ? { handoff } : {}),
          },
          origin: 'https://drive.sytue.eu',
          source: parent,
        });
    };
    const wait = async (id: string) => {
      for (let i = 0; i < 200 && !sent.some((s) => s.msg.id === id); i++)
        await new Promise((r) => setTimeout(r, 5));
      return sent.find((s) => s.msg.id === id)!.msg;
    };
    ask('stale');
    const stale = (await wait('stale')) as { error: string; handoff_key: string };
    expect(stale.error).toBe('wrong');
    expect(stale.handoff_key).toMatch(/^[A-Za-z0-9_-]{87}$/);
    const blob = await e2e.sealDelivery(stale.handoff_key, {
      v: 1,
      sub: pqVector.subject,
      key: pqVector.unlock_key,
      legacy: [],
    });
    ask('fresh', blob);
    expect(await wait('fresh')).toMatchObject({ ok: true, secret: pqVector.secret });
  });
});

/**
 * The way back comes from a JSON block of the page and ends in `location` or in the
 * href of a link, on Sytue ID's origin: a `javascript:` or `data:` there would run as
 * Sytue ID. Only a path of this origin, or an http(s) or suite-app URL, is followed.
 */
describe('the way back is never script', () => {
  const hostile = [
    'javascript:alert(1)',
    'JaVaScRiPt:alert(1)',
    'javascript://mail.sytue.eu/%0aalert(1)',
    ' javascript:alert(1)',
    'java\tscript:alert(1)',
    'data:text/html,<script>alert(1)</script>',
    'vbscript:msgbox(1)',
    '//evil.example/',
    '/\\evil.example',
    '/\t/evil.example',
    'https://a@evil.example/',
    'sytue-mail:/no-authority',
  ];
  const fine = [
    '/account?pk=ok#claves',
    '/',
    'https://mail.sytue.eu/auth/callback?code=c&state=s',
    'http://127.0.0.1:8921/auth/callback?code=c',
    'sytue-mail://auth/callback?code=c0de&state=st4te',
    'sytue://auth/callback',
  ];

  test('safeReturn keeps the suite ways back and drops anything else', () => {
    const e2e = load(fakeWindow(), 'comun.js');
    for (const url of fine) expect(e2e.safeReturn(url)).toBe(url);
    for (const url of hostile)
      expect({ url, safe: e2e.safeReturn(url) }).toEqual({ url, safe: '' });
  });

  test("navigableReturn rebuilds the way back with a scheme of its own, never the document's", () => {
    const e2e = load(fakeWindow(), 'comun.js');
    const want: Record<string, string> = {
      '/account?pk=ok#claves': 'https://id.sytue.eu/account?pk=ok#claves',
      '/': 'https://id.sytue.eu/',
      'https://mail.sytue.eu/auth/callback?code=c&state=s':
        'https://mail.sytue.eu/auth/callback?code=c&state=s',
      'HTTPS://mail.sytue.eu/x': 'https://mail.sytue.eu/x',
      'http://127.0.0.1:8921/auth/callback?code=c': 'http://127.0.0.1:8921/auth/callback?code=c',
      'sytue-mail://auth/callback?code=c0de&state=st4te':
        'sytue-mail://auth/callback?code=c0de&state=st4te',
      'sytue://auth/callback': 'sytue://auth/callback',
    };
    for (const [url, href] of Object.entries(want)) expect(e2e.navigableReturn(url)).toBe(href);
    for (const url of hostile)
      expect({ url, href: e2e.navigableReturn(url) }).toEqual({ url, href: '' });
  });

  test('the relay builds no way back from a hostile destination', () => {
    const e2e = load(fakeWindow(), 'comun.js', 'relay.js');
    const returnTo = e2e.returnTo as (
      next: string,
      blob: string,
      ua: string,
      web: boolean,
    ) => unknown;
    for (const url of hostile)
      for (const blob of ['', 'B10B'])
        for (const web of [false, true])
          expect({ url, to: returnTo(url, blob, 'Android', web) }).toEqual({
            url,
            to: { auto: '', manual: '' },
          });
  });

  /** Runs a page script over a document that only has its JSON block and the link. */
  async function runPage(script: string, block: string, cfg: Record<string, unknown>) {
    const replaced: string[] = [];
    const link = { href: '' };
    const els: Record<string, unknown> = {
      [block]: { textContent: JSON.stringify(cfg) },
      'e2e-next': link,
    };
    const win = fakeWindow({
      document: { getElementById: (id: string) => els[id] ?? null },
      location: { origin: 'https://id.sytue.eu', replace: (u: string) => void replaced.push(u) },
      navigator: { userAgent: 'Safari' },
      fetch: async () => new Response(null, { status: 500 }),
      // The relay's 20 s fallback leaves at once: the way back is what is tested.
      setTimeout: (fn: () => void, ms: number) => {
        if (ms === 20000) fn();
        return 0;
      },
      clearTimeout: () => {},
    });
    new Function('window', source('comun.js'))(win);
    (win.SytueE2E as E2E).store = memoryStore();
    new Function('window', source(script))(win);
    await new Promise((resolve) => globalThis.setTimeout(resolve, 20));
    return { replaced, link };
  }

  test('the relay page neither follows nor links a hostile destination', async () => {
    for (const next of hostile) {
      const { replaced, link } = await runPage('relay.js', 'e2e-relay', {
        sub: 'u',
        next,
        envelopes: [],
        creds: [],
      });
      expect({ next, replaced, href: link.href }).toEqual({ next, replaced: [], href: '' });
    }
    const ok = 'https://mail.sytue.eu/auth/callback?code=c&state=s';
    const { replaced, link } = await runPage('relay.js', 'e2e-relay', {
      sub: 'u',
      next: ok,
      envelopes: [],
      creds: [],
    });
    expect({ replaced, href: link.href }).toEqual({ replaced: [ok], href: ok });
  });

  test('the relay follows the typed sign-in only when it is a path of this origin', async () => {
    const next = 'https://mail.sytue.eu/auth/callback?code=c&state=s';
    const cfg = {
      sub: vectors.user_id,
      next,
      app_key: vectors.native.app_public,
      web: true,
      hint: vectors.hint,
      salt: passwordKDF.salt,
      creds: [],
      envelopes: [],
      auth_age: 3_600_000,
    };
    for (const login of [...hostile, 'https://evil.example/oauth2/authorize']) {
      const { replaced } = await runPage('relay.js', 'e2e-relay', { ...cfg, login });
      expect({ login, replaced }).toEqual({ login, replaced: [next] });
    }
    const login = '/oauth2/authorize?prompt=login&sytue_unlock_typed=1';
    const { replaced } = await runPage('relay.js', 'e2e-relay', { ...cfg, login });
    expect(replaced).toEqual([next, `https://id.sytue.eu${login}`]);
  });

  test('the new passkey page goes back to «Mi cuenta» instead of a hostile way back', async () => {
    for (const next of hostile) {
      const { replaced } = await runPage('passkey.js', 'e2e-passkey', {
        sub: 'u',
        cred: 'AAAA',
        next,
      });
      expect({ next, replaced }).toEqual({ next, replaced: ['https://id.sytue.eu/account'] });
    }
    const { replaced } = await runPage('passkey.js', 'e2e-passkey', {
      sub: 'u',
      cred: 'AAAA',
      next: '/account?pk=ok#claves',
    });
    expect(replaced).toEqual(['https://id.sytue.eu/account?pk=ok#claves']);
    const app = 'https://mail.sytue.eu/auth/callback?code=c&state=s';
    const back = await runPage('passkey.js', 'e2e-passkey', { sub: 'u', cred: 'AAAA', next: app });
    expect(back.replaced).toEqual([app]);
  });
});

/*
 * El alta de una passkey en la tarjeta de «Mi cuenta» y en /e2e/passkey/nueva
 * (alta.js, D4). Sin PRF la passkey sirve para entrar pero no abre los datos: el alta
 * no pasa por /e2e/passkey, va al aviso. Con PRF, sea porque el autenticador dice
 * `enabled` al crearla o porque ya da los resultados, va a /e2e/passkey a cerrar la
 * clave para ella. Antes solo se buscaban trozos de su texto desde Go.
 *
 * VISTO EN ROJO (2026-12-07): data-back con `javascript:alert(1)` llegaba a
 * «/e2e/passkey?cred=BwcH&return_to=javascript%3Aalert(1)». Y cambiando el guion a
 * mano: con `sinPRF=!pe`, `{prf:{}}` iba a /e2e/passkey; mirando solo `results`,
 * `{enabled:true}` iba al aviso; mirando solo `enabled`, los resultados sin él iban
 * al aviso; sin navigableReturn en ir(), se navegaba a «javascript:alert(1)»; sin la
 * recarga, `reloads` era 0; y sin `pk.extensions`, la PRF no se pedía.
 */
describe('the passkey enrolment of «Mi cuenta» and /e2e/passkey/nueva', () => {
  const credId = new Uint8Array([7, 7, 7]);
  const cred = b64u(credId);
  const okBack = encodeURIComponent('/account?pk=ok#claves');

  /**
   * Runs alta.js over a document with the block and its button, an authenticator whose
   * creation reports `ext` and a server that accepts the passkey, and presses «Añadir».
   */
  async function enrol(
    o: {
      ext?: Record<string, unknown>;
      back?: string;
      noprf?: string;
      at?: string;
      codes?: string[];
    } = {},
  ) {
    const navigated: string[] = [];
    let reloads = 0;
    const here = {
      origin: 'https://id.sytue.eu',
      href: o.at ?? 'https://id.sytue.eu/account',
      reload: () => {
        reloads++;
      },
    };
    let press: (() => void) | undefined;
    const dataset: Record<string, string> = {};
    if (o.back !== undefined) dataset.back = o.back;
    if (o.noprf !== undefined) dataset.noprf = o.noprf;
    const els: Record<string, Record<string, unknown>> = {
      'pk-add': { hidden: true, dataset },
      'pk-go': {
        dataset: { add: 'add', wait: 'wait', cancel: 'cancel', dup: 'dup', err: 'err' },
        addEventListener: (_: string, fn: () => void) => {
          press = fn;
        },
      },
      'pk-name': { value: 'YubiKey' },
      'pk-err': { hidden: true },
      'pk-reauth': { hidden: true },
      // El sitio de los códigos de la primera passkey de una cuenta SSO
      // (bloqueCodigosDelAlta en account_passkeys.go).
      'pk-form': { hidden: false },
      'pk-skip': { hidden: false },
      'pk-codes': { hidden: true },
      'pk-codes-list': { items: [] as unknown[], appendChild: (li: unknown) => void list.push(li) },
      'pk-codes-dl': { href: '#' },
      'pk-codes-ok': {
        checked: false,
        addEventListener: (_: string, fn: () => void) => void (onSaved = fn),
      },
      'pk-codes-go': {
        disabled: true,
        addEventListener: (_: string, fn: () => void) => void (onGo = fn),
      },
    };
    const list: { textContent?: string }[] = [];
    let onSaved: (() => void) | undefined;
    let onGo: (() => void) | undefined;
    const document = {
      getElementById: (id: string) => els[id] ?? null,
      // Un <a> resuelve su href contra la página, como en el navegador; un <li>
      // solo guarda su texto.
      createElement: (tag: string) => {
        if (tag === 'li') return { textContent: '' };
        let href = '';
        return {
          get href() {
            return href;
          },
          set href(v: string) {
            href = new URL(v, here.href).href;
          },
        };
      },
    };
    const asked: { publicKey: { extensions: unknown } }[] = [];
    const credential = {
      id: cred,
      rawId: credId.buffer,
      type: 'public-key',
      response: {
        attestationObject: new Uint8Array([1]).buffer,
        clientDataJSON: new Uint8Array([2]).buffer,
      },
      getClientExtensionResults: () => o.ext ?? {},
    };
    const navigator = {
      credentials: {
        create: async (opts: { publicKey: { extensions: unknown } }) => {
          asked.push(opts);
          return credential;
        },
      },
    };
    const { f, calls } = recorder((url) =>
      url === '/account/passkeys/begin'
        ? {
            challenge: b64u(new Uint8Array([3])),
            rp: { id: 'id.sytue.eu', name: 'Sytue' },
            user: { id: b64u(new Uint8Array([4])), name: 'ana', displayName: 'Ana' },
            pubKeyCredParams: [],
            excludeCredentials: [],
          }
        : o.codes
          ? { id: 'p1', recovery_codes: o.codes }
          : {},
    );
    const win = fakeWindow({ PublicKeyCredential: function () {} });
    // Asignar `window.location` navega; leerla da la página en la que se está.
    Object.defineProperty(win, 'location', {
      get: () => here,
      set: (u: string) => {
        navigated.push(String(u));
      },
    });
    new Function('window', source('comun.js'))(win);
    const e2e = win.SytueE2E as E2E;
    e2e.store = memoryStore();
    // El guion usa document, navigator, location y fetch sin `window.`: los globales.
    new Function('window', 'document', 'navigator', 'location', 'fetch', source('alta.js'))(
      win,
      document,
      navigator,
      here,
      f,
    );
    press!();
    await new Promise((resolve) => globalThis.setTimeout(resolve, 50));
    return {
      navigated,
      reloads,
      calls: calls.map((c) => c.url),
      prfAsked: asked[0]?.publicKey.extensions,
      enroll: (await e2e.store.get('enroll')) as { cred?: string; kek?: unknown } | undefined,
      els,
      shown: () => list.map((li) => li.textContent),
      /** Marca o desmarca «Ya los he guardado», como el navegador: `checked` y `change`. */
      saved: (si: boolean) => {
        els['pk-codes-ok']!.checked = si;
        onSaved!();
      },
      /** Pulsa «Continuar»; el navegador no lo dispara si el botón está apagado. */
      go: () => {
        if (!els['pk-codes-go']!.disabled) onGo!();
      },
    };
  }

  test('a passkey without PRF does not go through /e2e/passkey: it goes to the notice', async () => {
    for (const ext of [{}, { prf: {} }, { prf: { enabled: false } }]) {
      const r = await enrol({ ext });
      expect({ ext, navigated: r.navigated, enroll: r.enroll }).toEqual({
        ext,
        navigated: ['https://id.sytue.eu/account?pk=sinprf#claves'],
        enroll: undefined,
      });
      expect(r.calls).toEqual(['/account/passkeys/begin', '/account/passkeys/finish']);
      // La PRF se pide siempre, también para saber que no la hay.
      expect(r.prfAsked).toHaveProperty('prf.eval.first');
    }
  });

  test('a passkey that says `enabled` but gives no results goes to /e2e/passkey', async () => {
    const r = await enrol({ ext: { prf: { enabled: true } } });
    expect(r.navigated).toEqual([
      `https://id.sytue.eu/e2e/passkey?cred=${cred}&return_to=${okBack}`,
    ]);
    // Sin resultados no hay KEK que dejar: /e2e/passkey pide la passkey una vez.
    expect(r.enroll).toBeUndefined();
  });

  test('a passkey that gives the results without `enabled` leaves its KEK and goes on', async () => {
    const r = await enrol({ ext: { prf: { results: { first: unb64(vectors.prf_output) } } } });
    expect(r.navigated).toEqual([
      `https://id.sytue.eu/e2e/passkey?cred=${cred}&return_to=${okBack}`,
    ]);
    expect(r.enroll?.cred).toBe(cred);
    expect(r.enroll?.kek).toBeInstanceOf(CryptoKey);
  });

  test('data-noprf and data-back are followed only when navigableReturn takes them', async () => {
    const app = 'https://mail.sytue.eu/auth/callback?code=c&state=s';
    const noprf = '/e2e/passkey/nueva?pk=sinprf&return_to=' + encodeURIComponent(app);
    expect((await enrol({ noprf })).navigated).toEqual(['https://id.sytue.eu' + noprf]);
    const conPRF = { prf: { enabled: true } };
    expect((await enrol({ ext: conPRF, back: app })).navigated).toEqual([
      `https://id.sytue.eu/e2e/passkey?cred=${cred}&return_to=${encodeURIComponent(app)}`,
    ]);
    for (const hostile of ['javascript:alert(1)', '//evil.example/', 'data:text/html,x']) {
      expect({ hostile, to: (await enrol({ noprf: hostile })).navigated }).toEqual({
        hostile,
        to: ['https://id.sytue.eu/account?pk=sinprf#claves'],
      });
      expect({ hostile, to: (await enrol({ ext: conPRF, back: hostile })).navigated }).toEqual({
        hostile,
        to: [`https://id.sytue.eu/e2e/passkey?cred=${cred}&return_to=${okBack}`],
      });
    }
  });

  // La vuelta real de /e2e/passkey/nueva no es una URL absoluta: es la autorización
  // del relevo, una ruta de este origen con la vuelta de la app y la clave del puente
  // dentro (altaDesdeElRelevo, TestLaPaginaDeLaPasskeyNuevaVuelveALaAutorizacion). Es
  // el camino bueno de D4: si navigableReturn la rechazara, la passkey con PRF acabaría
  // en «Mi cuenta» en vez de en la app, sin decir nada. Tiene que llegar ENTERA al
  // return_to de /e2e/passkey.
  //
  // VISTO EN ROJO (2026-12-13): con safeReturn rechazando las rutas («/…» → ""), la
  // passkey con PRF acababa en https://id.sytue.eu/account?pk=ok#claves.
  test('data-back with the real way back, a relative authorization, goes whole into the return_to', async () => {
    const autorizacion =
      '/oauth2/authorize?' +
      new URLSearchParams({
        client_id: 'sytue-mail',
        redirect_uri: 'https://mail.sytue.eu/auth/callback',
        response_type: 'code',
        state: 'st',
        sytue_unlock: '1',
        sytue_unlock_key: 'A'.repeat(87),
        sytue_reauth: '1',
      }).toString();
    const { navigated } = await enrol({ ext: { prf: { enabled: true } }, back: autorizacion });
    expect(navigated).toEqual([
      `https://id.sytue.eu/e2e/passkey?cred=${cred}&return_to=${encodeURIComponent(autorizacion)}`,
    ]);
    expect(new URL(navigated[0]!).searchParams.get('return_to')).toBe(autorizacion);
  });

  // D4: la primera passkey de una cuenta SSO da códigos de recuperación, que llegan en
  // la respuesta del alta y no se vuelven a ver. Se enseñan donde estaba el botón y la
  // página no sigue hasta que la persona marca que los ha guardado: antes, la vuelta
  // de siempre se los llevaba por delante.
  //
  // VISTO EN ROJO (2026-12-14): con alta.js sin tocar, la passkey con códigos navegaba
  // a /e2e/passkey nada más darse de alta, con `pk-codes` oculto y la lista vacía; y
  // con el bloque ya enseñado, `pk-skip` seguía visible.
  test('the codes of the first passkey of an SSO account are shown and saved before going on', async () => {
    const codes = ['AAAAA-BBBBB', 'CCCCC-DDDDD'];
    for (const c of [
      {
        ext: { prf: { enabled: true } },
        to: `https://id.sytue.eu/e2e/passkey?cred=${cred}&return_to=${okBack}`,
      },
      { ext: {}, to: 'https://id.sytue.eu/account?pk=sinprf#claves' },
    ]) {
      const r = await enrol({ ext: c.ext, codes });
      expect(r.navigated).toEqual([]);
      expect(r.els['pk-codes']!.hidden).toBe(false);
      expect(r.els['pk-form']!.hidden).toBe(true);
      // «Seguir sin desbloquear» de /e2e/passkey/nueva también se los llevaba.
      expect(r.els['pk-skip']!.hidden).toBe(true);
      expect(r.shown()).toEqual(codes);
      expect(r.els['pk-codes-dl']!.href).toBe(
        'data:text/plain;charset=utf-8,' + encodeURIComponent('AAAAA-BBBBB\r\nCCCCC-DDDDD\r\n'),
      );
      expect(r.els['pk-codes-go']!.disabled).toBe(true);
      r.saved(true);
      expect(r.els['pk-codes-go']!.disabled).toBe(false);
      r.saved(false);
      r.go();
      expect(r.navigated).toEqual([]);
      r.saved(true);
      r.go();
      expect(r.navigated).toEqual([c.to]);
    }
  });

  test('an enrolment without codes, or with an empty list, goes on as always', async () => {
    for (const codes of [undefined, []]) {
      const r = await enrol({ ext: { prf: { enabled: true } }, codes });
      expect(r.navigated).toEqual([
        `https://id.sytue.eu/e2e/passkey?cred=${cred}&return_to=${okBack}`,
      ]);
      expect(r.els['pk-codes']!.hidden).toBe(true);
    }
  });

  test('going back to this same page with another fragment reloads it', async () => {
    const same = await enrol({ at: 'https://id.sytue.eu/account?pk=sinprf' });
    expect(same).toMatchObject({
      navigated: ['https://id.sytue.eu/account?pk=sinprf#claves'],
      reloads: 1,
    });
    const nueva = 'https://id.sytue.eu/e2e/passkey/nueva?pk=sinprf&return_to=%2Faccount';
    expect(await enrol({ at: nueva + '#x', noprf: nueva })).toMatchObject({
      navigated: [nueva],
      reloads: 1,
    });
    expect(await enrol({ at: 'https://id.sytue.eu/account' })).toMatchObject({ reloads: 0 });
  });
});
