/* SPDX-License-Identifier: Apache-2.0 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { expect, spyOn, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { CryptoEvent } from 'matrix-js-sdk/lib/crypto-api';
import {
  MatrixCustodyError,
  MatrixSecurityError,
  type MatrixBootstrap,
  type MatrixKeyCustody,
  type MatrixRecoveryUI,
  type MatrixUnlockMethod,
  type SuiteMatrix,
} from '@sytue/offline/matrix';
import { ToastProvider, useToast } from '@sytue/ui';
import type { StorageRootService } from '@sytue/config/matrix';
import { MatrixDeviceGate, type MatrixGateHost } from './MatrixDeviceGate.js';
import { MatrixSourceGate, type MatrixSourceGateHost } from './MatrixSourceGate.js';

if (typeof document === 'undefined') GlobalRegistrator.register();
const actor = '11111111-1111-4111-8111-111111111111';
const otherActor = '22222222-2222-4222-8222-222222222222';
function bootstrap(subject = actor, tenant = 'synthetic-org'): MatrixBootstrap {
  return {
    actor: subject,
    tenant,
    homeserver_url: 'https://matrix.example',
    matrix_user_id: '@sytue_' + subject + ':matrix.example',
    controller_user_id: '@controller:matrix.example',
    sso_provider_id: 'sytue',
    encryption: 'm.megolm.v1.aes-sha2',
    channels: [],
    storage_product: 'drive',
    storage_room_id: '!private:matrix.example',
    storage_room_ids: ['!private:matrix.example'],
  };
}
function deferred() {
  let resolve!: () => void;
  const promise = new Promise<void>((done) => {
    resolve = done;
  });
  return { promise, resolve };
}
async function until(check: () => boolean) {
  const end = Date.now() + 4000;
  while (!check()) {
    if (Date.now() > end) throw new Error('UI did not reach expected state');
    await act(async () => {
      await new Promise((resolve) => setTimeout(resolve, 10));
    });
  }
}
function findButton(text: string): HTMLButtonElement | undefined {
  return Array.from(document.querySelectorAll('button')).find(
    (node) => node.textContent?.trim() === text,
  );
}
function button(text: string): HTMLButtonElement {
  const element = findButton(text);
  if (!element) throw new Error('missing button ' + text);
  return element;
}
/** Adónde mandó «Entrar» (el último `location.assign`), como URL. */
function signInDestination(assign: { mock: { calls: unknown[][] } }): URL {
  const destino = assign.mock.calls.at(-1)?.[0];
  if (typeof destino !== 'string') throw new Error('no fue a entrar');
  return new URL(destino, 'https://drive.sytue.test');
}
function PrivateNotice() {
  const { notify } = useToast();
  return (
    <button
      data-private-notice
      onClick={() => notify({ title: 'synthetic private notice', duration: 0 })}
    >
      Show private notice
    </button>
  );
}
function GlobalNotice() {
  const { notify } = useToast();
  return (
    <button
      data-global-notice
      onClick={() => notify({ title: 'synthetic global notice', duration: 0 })}
    >
      Show global notice
    </button>
  );
}
/** The person's Matrix account as the homeserver sees it. */
interface Account {
  hasKey: boolean;
  keyID: string | null;
  key: string | null;
}
/**
 * Synthetic service custody (ADR 0084): wrappers by kind, and whether this browser has
 * the unlock key of the person's Sytue ID sign-in (`material`) and what Sytue ID
 * computed for the ADR 0082 wrappers (`older`).
 */
function custodyFixture(account: Account) {
  const wrappers = new Map<MatrixUnlockMethod, { keyID: string; key: string }>();
  const log: string[] = [];
  const control = {
    failWraps: 0,
    legacy: null as string | null,
    material: true,
    older: false,
    /** This device holds the key in its own owner-key cache (verified before ADR 0084). */
    held: false,
    /**
     * SuiteMatrix.orphanedRecovery: what this device can still protect when nothing opens
     * the current key (`new`: never really set up; `cached`: it keeps the identity and
     * backup keys), or nothing.
     */
    orphaned: null as 'new' | 'cached' | null,
    /** The account was left half set up: its key opens, but there is nothing to recover. */
    halfSetUp: false,
    subjects: [] as string[],
  };
  const custody: MatrixKeyCustody = {
    state: async (keyIDs) => {
      const methods = [...wrappers.entries()]
        .filter(([, w]) => !keyIDs || keyIDs.includes(w.keyID))
        .map(([kind]) => kind);
      return {
        methods,
        legacy: control.legacy !== null,
        older: !methods.includes('sytue-id') && methods.includes('password') ? 'p.SALT' : '',
      };
    },
    unwrap: async (target) => {
      control.subjects.push(target.subject);
      if (!control.material) throw new MatrixCustodyError('signin');
      const kind: MatrixUnlockMethod | undefined = wrappers.has('sytue-id')
        ? 'sytue-id'
        : control.older && wrappers.has('password')
          ? 'password'
          : undefined;
      const wrapper = kind ? wrappers.get(kind) : undefined;
      if (!wrapper || (target.keyIDs && !target.keyIDs.includes(wrapper.keyID)))
        throw new MatrixCustodyError('signin');
      log.push(`unwrap ${kind}`);
      return wrapper.key;
    },
    wrap: async (key, target) => {
      control.subjects.push(target.subject);
      if (!control.material) throw new MatrixCustodyError('signin');
      if (control.failWraps > 0) {
        control.failWraps--;
        log.push('wrap failed');
        throw new MatrixCustodyError('unavailable');
      }
      // The service drops wrappers of any other key ID, and the retired copy.
      for (const [kind, w] of wrappers) if (w.keyID !== target.keyID) wrappers.delete(kind);
      wrappers.set('sytue-id', { keyID: target.keyID, key });
      control.legacy = null;
      log.push(`wrap ${target.keyID} hasKey=${account.hasKey}`);
    },
    // Mirrors BrowserKeyCustody: retires the ADR 0082 wrappers once the sytue-id one opens.
    retireOlder: async (target) => {
      const mine = wrappers.get('sytue-id');
      if (!control.material || !mine || mine.keyID !== target.keyID) return false;
      for (const kind of ['password', 'passkey'] as const) wrappers.delete(kind);
      log.push('retire older');
      return true;
    },
    legacyRecoveryKey: async () => control.legacy,
    // La app desde la que se vuelve a entrar: la URL la arma la puerta (rutaDeLogin).
    base: '/drive',
  };
  return { custody, wrappers, log, control };
}
function fixture() {
  const root = document.body.appendChild(document.createElement('div'));
  const devices: ReturnType<typeof device>[] = [];
  let data = bootstrap();
  let initialTrust = true;
  // By default an account whose key is wrapped with the unlock key (ADR 0084).
  const account: Account = { hasKey: true, keyID: 'KEY1', key: 'synthetic-recovery-key' };
  const vault = custodyFixture(account);
  vault.wrappers.set('sytue-id', { keyID: 'KEY1', key: 'synthetic-recovery-key' });
  // Synthetic lifecycle port only: these tests do not claim to verify cryptography.
  function device(value: MatrixBootstrap, ui: MatrixRecoveryUI) {
    const listeners = new Map<string, (...args: unknown[]) => void>();
    const state = {
      verified: initialTrust,
      closed: false,
      peers: 0,
      recovered: false,
      resets: 0,
      closeCalls: 0,
      rootApprovals: 0,
      sdkDrain: undefined as Promise<void> | undefined,
    };
    const instance = {
      bootstrap: value,
      get isClosed() {
        return state.closed;
      },
      client: {
        on: (name: string, fn: (...args: unknown[]) => void) => listeners.set(name, fn),
        secretStorage: {
          hasKey: async () => account.hasKey,
          getDefaultKeyId: async () => account.keyID,
        },
      },
      trusted: async () => state.verified,
      ensureStorageAuthority: async () => {
        if (!ui.confirmStorageRoot) throw new MatrixSecurityError('unsupported');
        await ui.confirmStorageRoot({
          v: 1,
          scope: { tenant: value.tenant, subject: value.actor, product: 'drive' },
          user_id: value.matrix_user_id,
          target: { room_id: value.storage_room_id!, device_id: 'DEVICE' },
          root_key: 'A'.repeat(43),
          generation: 1,
        });
        if (state.closed) throw new MatrixSecurityError('device');
        state.rootApprovals++;
      },
      devices: async () => [
        { id: 'DEVICE', name: 'Synthetic device', current: true, verified: state.verified },
      ],
      unverifiedRecipients: async () => {
        state.peers++;
        return [{ user: '@foreign:matrix.example', device: 'OTHER', name: 'Foreign peer' }];
      },
      canVerifyUser: () => true,
      // Mirrors SuiteMatrix: the new key goes to the host BEFORE it is published.
      setupRecovery: async () => {
        await ui.saveRecoveryKey('synthetic-created-key', 'KEY-NEW');
        Object.assign(account, { hasKey: true, keyID: 'KEY-NEW', key: 'synthetic-created-key' });
        vault.log.push('publish KEY-NEW');
        state.verified = true;
      },
      // Mirrors SuiteMatrix: the owner-key cache of a device verified before answers
      // the SDK itself; only without it does the SDK ask the host.
      heldRecoveryKey: async (keyID: string) =>
        vault.control.held && keyID === account.keyID ? account.key : null,
      recover: async () => {
        const key = vault.control.held
          ? account.key
          : await ui.readRecoveryKey(account.keyID ? [account.keyID] : undefined);
        if (key !== account.key || vault.control.halfSetUp)
          throw new MatrixSecurityError('recovery');
        state.recovered = true;
        state.verified = true;
      },
      orphanedRecovery: async () => vault.control.orphaned,
      // Mirrors SuiteMatrix.restartRecovery: checked again, then a new key wrapped BEFORE
      // it is published, like a new account.
      restartRecovery: async () => {
        if (!vault.control.orphaned) throw new MatrixSecurityError('recovery');
        await ui.saveRecoveryKey('synthetic-created-key', 'KEY-RESTART');
        Object.assign(account, {
          hasKey: true,
          keyID: 'KEY-RESTART',
          key: 'synthetic-created-key',
        });
        vault.log.push(`publish KEY-RESTART ${vault.control.orphaned}`);
        vault.control.orphaned = null;
        vault.control.halfSetUp = false;
        state.verified = true;
      },
      // Mirrors SuiteMatrix.resetRecovery: the new key is handed over first, then the
      // homeserver's re-authentication replaces the cross-signing keys.
      resetRecovery: async () => {
        if (value.storage_product) throw new MatrixSecurityError('unsupported');
        await ui.saveRecoveryKey('synthetic-reset-key', 'KEY-RESET');
        await ui.authenticate(value.homeserver_url + '/_matrix/client/v3/auth/m.login.sso');
        state.resets++;
        Object.assign(account, { hasKey: true, keyID: 'KEY-RESET', key: 'synthetic-reset-key' });
        vault.log.push('publish KEY-RESET');
        state.verified = true;
      },
      close: () => {
        state.closeCalls++;
        state.closed = true;
        ui.cancelPending?.();
      },
      closeAndDrain: async () => {
        instance.close();
        await state.sdkDrain;
      },
      forget: async () => {
        instance.close();
      },
    };
    return { instance: instance as unknown as SuiteMatrix, state, listeners, ui };
  }
  const host: MatrixGateHost = {
    translate: (key) => key,
    bootstrap: async () => data,
    begin: async () => {},
    custody: vault.custody,
    session: {
      readSession: async () => null,
      forgetSession: async () => {},
      refreshBootstrap: async () => data,
    },
    open: async (value, ui) => {
      const entry = device(value, ui);
      devices.push(entry);
      return entry.instance;
    },
  };
  const mount = async (subject = data.actor, tenant = data.tenant) => {
    // `unmount` la quita: sin volver a colgarla, `findButton` no ve lo que se pinta.
    if (!root.isConnected) document.body.append(root);
    await act(() => {
      render(
        <ToastProvider>
          <GlobalNotice />
          <MatrixDeviceGate actor={subject} tenant={tenant} locale="en" host={host}>
            {(client) => (
              <>
                <p data-private="true">{client.bootstrap.actor}</p>
                <PrivateNotice />
              </>
            )}
          </MatrixDeviceGate>
        </ToastProvider>,
        root,
      );
    });
  };
  const unmount = async () => {
    await act(() => {
      render(null, root);
    });
    root.remove();
  };
  return {
    root,
    devices,
    host,
    mount,
    unmount,
    setData: (value: MatrixBootstrap) => {
      data = value;
    },
    untrusted: () => {
      initialTrust = false;
    },
    account,
    vault,
  };
}
/** The recovery key itself never reaches the page, whatever the flow. */
function expectNoKeyRendered() {
  expect(document.body.innerHTML).not.toMatch(/synthetic-(recovery|created|reset)-key/);
  expect(document.querySelector('code')).toBeNull();
}
/** ADR 0084: nothing to type, ever — no password, passkey or recovery key field. */
function expectNothingAsked() {
  expect(document.querySelector('input[type=password]')).toBeNull();
  expect(document.querySelector('input:not([type=checkbox])')).toBeNull();
  expect(findButton('matrix.verify')).toBeUndefined();
}

test('verified device waits for private application import before mounting children', async () => {
  const f = fixture(),
    gate = deferred();
  let imports = 0;
  f.host.prepare = async () => {
    imports++;
    await gate.promise;
  };
  try {
    await f.mount();
    await until(() => imports === 1);
    expect(f.root.querySelector('[data-private]')).toBeNull();
    gate.resolve();
    await until(() => f.root.querySelector('[data-private]') !== null);
    expect(f.root.querySelector('[data-private]')?.textContent).toBe(actor);
  } finally {
    gate.resolve();
    await f.unmount();
  }
});

test('changing account hides old data and waits for its jobs before opening the next device', async () => {
  const f = fixture(),
    firstImport = deferred(),
    drained = deferred();
  let detached = 0,
    closed = 0,
    firstSignal: AbortSignal | undefined;
  f.host.prepare = async (client, signal) => {
    if (client.bootstrap.actor === actor) {
      firstSignal = signal;
      await firstImport.promise;
    }
  };
  f.host.detach = () => {
    detached++;
  };
  f.host.close = async (client) => {
    if (client.bootstrap.actor === actor) {
      closed++;
      await drained.promise;
    }
  };
  try {
    await f.mount();
    await until(() => firstSignal !== undefined);
    f.setData(bootstrap(otherActor));
    await f.mount();
    expect(firstSignal?.aborted).toBe(true);
    expect(detached).toBe(1);
    expect(closed).toBe(1);
    expect(f.root.querySelector('[data-private]')).toBeNull();
    expect(f.devices).toHaveLength(1);
    firstImport.resolve();
    await act(async () => {
      await new Promise((done) => setTimeout(done, 50));
    });
    expect(f.devices).toHaveLength(1);
    drained.resolve();
    await until(() => f.root.querySelector('[data-private]') !== null);
    expect(f.root.querySelector('[data-private]')?.textContent).toBe(otherActor);
    expect(f.devices[0]!.state.closed).toBe(true);
  } finally {
    firstImport.resolve();
    drained.resolve();
    await f.unmount();
  }
});

test('a verified device missing its private owner key reopens it with the unlock key, asking nothing', async () => {
  const f = fixture();
  let attempts = 0;
  // Like the owner key cache: the first time it is unavailable, then it asks for the key.
  f.host.prepare = async () => {
    if (++attempts === 1) throw new MatrixSecurityError('recovery');
    if ((await f.devices[0]!.ui.readRecoveryKey(['KEY1'])) !== 'synthetic-recovery-key')
      throw new MatrixSecurityError('recovery');
  };
  try {
    await f.mount();
    await until(() => findButton('action.retry')?.disabled === false);
    expect(f.root.querySelector('[data-private]')).toBeNull();
    await act(() => button('action.retry').click());
    await until(() => f.root.querySelector('[data-private]') !== null);
    expect(attempts).toBe(2);
    expect(f.vault.log).toEqual(['unwrap sytue-id']);
    expect(f.vault.control.subjects).toEqual([actor]);
    expectNothingAsked();
    expectNoKeyRendered();
  } finally {
    await f.unmount();
  }
});

test('an account without encryption gets a key wrapped BEFORE it is published, asking nothing', async () => {
  const f = fixture();
  f.untrusted();
  Object.assign(f.account, { hasKey: false, keyID: null, key: null });
  f.vault.wrappers.clear();
  try {
    await f.mount();
    // No button to press and nothing to type: the Sytue ID sign-in is enough.
    await until(() => f.root.querySelector('[data-private]') !== null);
    expect(f.vault.log).toEqual(['wrap KEY-NEW hasKey=false', 'publish KEY-NEW']);
    expect(document.querySelector('[role=dialog]')).toBeNull();
    expectNothingAsked();
    expectNoKeyRendered();
  } finally {
    await f.unmount();
  }
});

test('a new browser connects by itself once, and only then offers the button', async () => {
  sessionStorage.clear();
  const f = fixture();
  let begun = 0;
  f.host.open = () => Promise.reject(new MatrixSecurityError('login'));
  f.host.begin = async () => {
    begun++;
    await Promise.resolve();
  };
  try {
    // Without `autoBegin` (private storage) nothing leaves the page on its own.
    await f.mount();
    await until(() => findButton('matrix.connect')?.disabled === false);
    expect(begun).toBe(0);
    await f.unmount();

    f.host.autoBegin = true;
    await f.mount();
    await until(() => begun === 1 && findButton('matrix.connect') !== undefined);
    // Leaving: it waits, and does not offer the button it no longer needs.
    await act(() => new Promise((done) => setTimeout(done, 20)));
    expect(button('matrix.connect').disabled).toBe(true);
    await f.unmount();

    // Back without a device: going again would be a loop.
    await f.mount();
    await until(() => findButton('matrix.connect')?.disabled === false);
    expect(begun).toBe(1);
  } finally {
    await f.unmount();
    sessionStorage.clear();
  }
});

test('a failed upload of the wrapped key publishes nothing and can be retried in place', async () => {
  const f = fixture();
  f.untrusted();
  Object.assign(f.account, { hasKey: false, keyID: null, key: null });
  f.vault.wrappers.clear();
  f.vault.control.failWraps = 1;
  try {
    await f.mount();
    await until(() => document.body.textContent?.includes('matrix.failed') === true);
    // Still locked, the account untouched, and no key to fall back on.
    expect(f.account.hasKey).toBe(false);
    expect(f.root.querySelector('[data-private]')).toBeNull();
    expectNoKeyRendered();
    await until(() => findButton('action.retry')?.disabled === false);
    await act(() => button('action.retry').click());
    await until(() => f.root.querySelector('[data-private]') !== null);
    expect(f.vault.log).toEqual(['wrap failed', 'wrap KEY-NEW hasKey=false', 'publish KEY-NEW']);
  } finally {
    await f.unmount();
  }
});

test('a new device opens the wrapped key with the unlock key and verifies itself, with no dialog', async () => {
  const f = fixture();
  f.untrusted();
  try {
    await f.mount();
    await until(() => f.root.querySelector('[data-private]') !== null);
    expect(f.devices[0]!.state.recovered).toBe(true);
    expect(f.vault.log).toEqual(['unwrap sytue-id']);
    expect(document.querySelector('[role=dialog]')).toBeNull();
    expectNothingAsked();
    expectNoKeyRendered();
  } finally {
    await f.unmount();
  }
});

test('without an unlock key in this browser the only way out is signing in to Sytue ID', async () => {
  const f = fixture();
  f.untrusted();
  f.vault.control.material = false;
  const assign = spyOn(window.location, 'assign').mockImplementation(() => undefined);
  try {
    await f.mount();
    await until(() => findButton('matrix.signIn') !== undefined);
    expect(document.body.textContent).toContain('matrix.signInBody');
    expect(f.root.querySelector('[data-private]')).toBeNull();
    expect(findButton('action.retry')).toBeUndefined();
    expectNothingAsked();
    await act(() => button('matrix.signIn').click());
    expect(assign).toHaveBeenCalledTimes(1);
    const destino = signInDestination(assign);
    expect(destino.pathname).toBe('/drive/auth/login');
    expect(destino.searchParams.get('unlock')).toBe('1');
    expect(destino.searchParams.get('returnTo')).toBe(
      window.location.pathname + window.location.search,
    );
    expect(destino.searchParams.has('legacy')).toBe(false);
  } finally {
    assign.mockRestore();
    await f.unmount();
  }
});

test('an ADR 0082 wrapper opens once with what Sytue ID computed, and moves to the unlock key', async () => {
  const f = fixture();
  f.untrusted();
  f.vault.wrappers.clear();
  f.vault.wrappers.set('password', { keyID: 'KEY1', key: 'synthetic-recovery-key' });
  f.vault.control.material = false;
  const assign = spyOn(window.location, 'assign').mockImplementation(() => undefined);
  try {
    // First, without it: the sign-in carries the public parameters of the old wrapper.
    await f.mount();
    await until(() => findButton('matrix.signIn') !== undefined);
    await act(() => button('matrix.signIn').click());
    // VISTO EN ROJO (2026-12-14): armando la URL sin `legado`, «Expected: "p.SALT",
    // Received: null»: Sytue ID no habría vuelto a cerrar el envoltorio viejo.
    expect(signInDestination(assign).searchParams.get('legacy')).toBe('p.SALT');
    await f.unmount();
    // Back from the Sytue ID sign-in: opened and wrapped the new way, nothing asked.
    const g = fixture();
    g.untrusted();
    g.vault.wrappers.clear();
    g.vault.wrappers.set('password', { keyID: 'KEY1', key: 'synthetic-recovery-key' });
    g.vault.control.older = true;
    await g.mount();
    await until(() => g.root.querySelector('[data-private]') !== null);
    expect(g.vault.log).toEqual(['unwrap password', 'wrap KEY1 hasKey=true', 'retire older']);
    // ADR 0085: once moved and checked, the old wrapper goes.
    expect([...g.vault.wrappers.keys()]).toEqual(['sytue-id']);
    expectNothingAsked();
    await g.unmount();
  } finally {
    assign.mockRestore();
  }
});

test('a device verified under ADR 0082 moves to the unlock key with the key it already holds, asking nothing', async () => {
  const f = fixture();
  f.vault.wrappers.clear();
  f.vault.wrappers.set('password', { keyID: 'KEY1', key: 'synthetic-recovery-key' });
  f.vault.control.held = true;
  await f.mount();
  await until(() => f.vault.wrappers.has('sytue-id'));
  expect(f.vault.wrappers.get('sytue-id')).toEqual({
    keyID: 'KEY1',
    key: 'synthetic-recovery-key',
  });
  // Nothing was opened through Sytue ID and nobody was sent to sign in.
  expect(f.vault.log).not.toContain('unwrap password');
  expect(findButton('matrix.signIn')).toBeUndefined();
  await until(() => document.querySelector('[data-private="true"]') !== null);
  expectNothingAsked();
  expectNoKeyRendered();
  await f.unmount();
});

test('the same device without an unlock key here keeps working and does not ask to sign in', async () => {
  const f = fixture();
  f.vault.wrappers.clear();
  f.vault.wrappers.set('password', { keyID: 'KEY1', key: 'synthetic-recovery-key' });
  f.vault.control.held = true;
  f.vault.control.material = false;
  await f.mount();
  await until(() => document.querySelector('[data-private="true"]') !== null);
  await act(async () => {
    await new Promise((resolve) => setTimeout(resolve, 30));
  });
  expect(f.vault.wrappers.has('sytue-id')).toBe(false);
  expect(findButton('matrix.signIn')).toBeUndefined();
  expect(document.querySelector('[data-private="true"]')).not.toBeNull();
  await f.unmount();
});

test('an unverified device that opens an ADR 0082 wrapper from its own cache moves it quietly', async () => {
  const f = fixture();
  f.untrusted();
  f.vault.wrappers.clear();
  f.vault.wrappers.set('password', { keyID: 'KEY1', key: 'synthetic-recovery-key' });
  f.vault.control.held = true;
  await f.mount();
  await until(() => f.vault.wrappers.has('sytue-id'));
  expect(f.devices[0]!.state.recovered).toBe(true);
  expect(findButton('matrix.signIn')).toBeUndefined();
  expectNothingAsked();
  await f.unmount();
});

test('once the unlock key opens the account, its ADR 0082 wrappers are retired, quietly', async () => {
  const f = fixture();
  f.vault.wrappers.set('password', { keyID: 'KEY1', key: 'synthetic-recovery-key' });
  f.vault.wrappers.set('passkey', { keyID: 'KEY1', key: 'synthetic-recovery-key' });
  await f.mount();
  await until(() => f.vault.log.includes('retire older'));
  expect([...f.vault.wrappers.keys()]).toEqual(['sytue-id']);
  expectNothingAsked();
  await f.unmount();
});

test('a device that just moved an ADR 0082 wrapper to the unlock key retires the old ones too', async () => {
  const f = fixture();
  f.untrusted();
  f.vault.wrappers.clear();
  f.vault.wrappers.set('password', { keyID: 'KEY1', key: 'synthetic-recovery-key' });
  f.vault.control.held = true;
  await f.mount();
  await until(() => f.vault.log.includes('retire older'));
  expect([...f.vault.wrappers.keys()]).toEqual(['sytue-id']);
  await f.unmount();
});

test('without the unlock key here nothing is retired: the old wrapper is all that opens', async () => {
  const f = fixture();
  f.vault.wrappers.clear();
  f.vault.wrappers.set('password', { keyID: 'KEY1', key: 'synthetic-recovery-key' });
  f.vault.control.held = true;
  f.vault.control.material = false;
  await f.mount();
  await until(() => document.querySelector('[data-private="true"]') !== null);
  await act(async () => {
    await new Promise((resolve) => setTimeout(resolve, 30));
  });
  expect([...f.vault.wrappers.keys()]).toEqual(['password']);
  expect(f.vault.log).not.toContain('retire older');
  await f.unmount();
});

test('a key the service does not hold offers only verification from another device', async () => {
  const f = fixture();
  f.untrusted();
  f.vault.wrappers.clear();
  try {
    await f.mount();
    await until(() => document.body.textContent?.includes('matrix.unknownKey') === true);
    expect(findButton('matrix.verify')).toBeDefined();
    // Private storage: no reset (it would orphan the vault), no key prompt.
    expect(findButton('matrix.reset')).toBeUndefined();
    expect(document.querySelector('input[type=password]')).toBeNull();
    expect(document.querySelector('[role=dialog]')).toBeNull();
    expect(f.vault.log).toEqual([]);
  } finally {
    await f.unmount();
  }
});

test('an account set up the v3.20.3 way, whose key only this device keeps, opens with no step', async () => {
  // Producción (Mail, v3.21.0): la clave por defecto no tiene envoltorio que la abra,
  // pero este dispositivo la guarda en su caché de clave de propietario.
  const f = fixture();
  f.untrusted();
  f.vault.wrappers.clear();
  f.vault.control.held = true;
  try {
    await f.mount();
    await until(() => f.root.querySelector('[data-private]') !== null);
    await until(() => f.vault.wrappers.has('sytue-id'));
    expect(f.devices[0]!.state.recovered).toBe(true);
    // Envuelta la clave de siempre: nada se rehace ni se publica.
    expect(f.vault.wrappers.get('sytue-id')?.keyID).toBe('KEY1');
    expect(f.vault.log).toEqual(['wrap KEY1 hasKey=true']);
    expect(document.body.textContent).not.toContain('matrix.unknownKey');
    expect(findButton('matrix.signIn')).toBeUndefined();
    expectNothingAsked();
    expectNoKeyRendered();
  } finally {
    await f.unmount();
  }
});

test('a device that keeps the account keys protects them again under a new wrapped key, silently', async () => {
  const f = fixture();
  f.untrusted();
  f.vault.wrappers.clear();
  f.vault.control.orphaned = 'cached';
  try {
    await f.mount();
    await until(() => f.root.querySelector('[data-private]') !== null);
    // Wrapped with the unlock key BEFORE it is published, like a new account.
    expect(f.vault.log).toEqual(['wrap KEY-RESTART hasKey=true', 'publish KEY-RESTART cached']);
    expect(document.body.textContent).not.toContain('matrix.unknownKey');
    expect(findButton('matrix.resetAction')).toBeUndefined();
    expect(f.devices[0]!.state.resets).toBe(0);
    expectNothingAsked();
    expectNoKeyRendered();
  } finally {
    await f.unmount();
  }
});

test('an account left half set up under v3.20 is set up again, silently, whatever wrapper it kept', async () => {
  // Producción (Calcus, v3.21.0): sin identidad de firmas cruzadas ni copia de seguridad,
  // con o sin un envoltorio de una clave que nada protegió.
  for (const wrapped of [false, true]) {
    const f = fixture();
    f.untrusted();
    if (!wrapped) f.vault.wrappers.clear();
    f.vault.control.halfSetUp = true;
    f.vault.control.orphaned = 'new';
    try {
      await f.mount();
      await until(() => f.root.querySelector('[data-private]') !== null);
      expect(f.vault.log).toEqual([
        ...(wrapped ? ['unwrap sytue-id'] : []),
        'wrap KEY-RESTART hasKey=true',
        'publish KEY-RESTART new',
      ]);
      expect([...f.vault.wrappers.values()].map((w) => w.keyID)).toEqual(['KEY-RESTART']);
      expect(document.body.textContent).not.toContain('matrix.unknownKey');
      expect(findButton('matrix.resetAction')).toBeUndefined();
      expectNothingAsked();
    } finally {
      await f.unmount();
    }
  }
});

test('a half set up account without the unlock key here goes to Sytue ID and publishes nothing', async () => {
  const f = fixture();
  f.untrusted();
  f.vault.wrappers.clear();
  f.vault.control.orphaned = 'new';
  f.vault.control.material = false;
  try {
    await f.mount();
    await until(() => findButton('matrix.signIn') !== undefined);
    expect(f.vault.log).toEqual([]);
    expect(f.account.keyID).toBe('KEY1');
    expect(document.body.textContent).not.toContain('matrix.unknownKey');
  } finally {
    await f.unmount();
  }
});

test('when nobody holds the key of Rooms, starting again is the first way out', async () => {
  const f = fixture();
  f.untrusted();
  f.setData(roomsBootstrap());
  f.vault.wrappers.clear();
  try {
    await f.mount();
    await until(() => findButton('matrix.reset')?.disabled === false);
    const labels = Array.from(document.querySelectorAll('button')).map((b) =>
      b.textContent?.trim(),
    );
    expect(labels.indexOf('matrix.reset')).toBeLessThan(labels.indexOf('matrix.verify'));
    expect(button('matrix.reset').className).not.toContain('bg-transparent');
    // Nothing happens until the confirmation.
    expect(f.vault.log).toEqual([]);
  } finally {
    await f.unmount();
  }
});

test('the key the service used to hold opens Rooms silently and is wrapped once', async () => {
  const f = fixture();
  f.untrusted();
  f.setData(roomsBootstrap());
  f.vault.wrappers.clear();
  f.vault.control.legacy = 'synthetic-recovery-key';
  try {
    await f.mount();
    // Recovered and wrapped with the unlock key without asking anything; that also
    // retires the copy the service held.
    await until(() => f.root.querySelector('[data-private]') !== null);
    expect(f.devices[0]!.state.recovered).toBe(true);
    expect(f.vault.log).toEqual(['wrap KEY1 hasKey=true']);
    expect(f.vault.control.legacy).toBeNull();
    expectNothingAsked();
    expectNoKeyRendered();
  } finally {
    await f.unmount();
  }
});

test('private products neither enumerate peers nor accept verification from another person', async () => {
  const f = fixture();
  try {
    await f.mount();
    await until(() => f.root.querySelector('[data-private]') !== null);
    expect(f.devices[0]!.state.peers).toBe(0);
    let cancelled = 0;
    f.devices[0]!.listeners.get(CryptoEvent.VerificationRequestReceived)?.({
      otherUserId: '@foreign:matrix.example',
      cancel: async () => {
        cancelled++;
      },
    });
    await until(() => cancelled === 1);
    expect(document.querySelector('[role=dialog]')).toBeNull();
  } finally {
    await f.unmount();
  }
});

test('changing tenant masks an old sign-in request while application cleanup is still pending', async () => {
  const f = fixture(),
    drain = deferred();
  f.untrusted();
  f.vault.control.material = false;
  f.host.close = async () => {
    await drain.promise;
  };
  try {
    await f.mount();
    await until(() => f.devices.length === 1 && findButton('matrix.signIn') !== undefined);
    f.setData(bootstrap(actor, 'next-org'));
    await f.mount();
    expect(findButton('matrix.signIn')).toBeUndefined();
    expect(document.querySelector('[role=dialog]')).toBeNull();
    drain.resolve();
    await until(() => f.devices.length === 2);
  } finally {
    drain.resolve();
    await f.unmount();
  }
});

test('a transient application failure retries import without requesting a new recovery key', async () => {
  const f = fixture();
  let attempts = 0;
  f.host.prepare = async () => {
    if (++attempts === 1) throw new Error('synthetic transient source');
  };
  try {
    await f.mount();
    await until(() => findButton('action.retry')?.disabled === false);
    expect(f.root.querySelector('[data-private]')).toBeNull();
    await act(() => button('action.retry').click());
    await until(() => f.root.querySelector('[data-private]') !== null);
    expect(attempts).toBe(2);
    expect(document.querySelector('input[type=password]')).toBeNull();
  } finally {
    await f.unmount();
  }
});

// Mail, cuando fue por Matrix porque no pudo leer dónde está el correo, necesita saber
// que Matrix se quedó en su fallo para ofrecer volver a preguntarlo (`host.failed`).
// La otra pestaña no es ese fallo: su aviso ya dice qué hacer.
//
// VISTO EN ROJO (2026-12-06), sin llamar a mano a `host.failed`: «Expected: 1
// Received: 0»; y contando a mano la otra pestaña como fallo: «Expected: 0 Received: 1».
test('the host hears when the gate is left on its failure, and not for another tab', async () => {
  const f = fixture();
  let failures = 0;
  let attempts = 0;
  f.host.failed = () => failures++;
  f.host.prepare = async () => {
    if (++attempts === 1) throw new Error('synthetic transient source');
  };
  try {
    await f.mount();
    await until(() => findButton('action.retry')?.disabled === false);
    expect(failures).toBe(1);
    await act(() => button('action.retry').click());
    await until(() => f.root.querySelector('[data-private]') !== null);
    expect(failures).toBe(1);
  } finally {
    await f.unmount();
  }
  const tab = fixture();
  let tabFailures = 0;
  tab.host.failed = () => tabFailures++;
  tab.host.prepare = async () => {
    throw new MatrixSecurityError('locked');
  };
  try {
    await tab.mount();
    await until(() => tab.root.textContent?.includes('matrix.tab') ?? false);
    expect(tabFailures).toBe(0);
  } finally {
    await tab.unmount();
  }
});

// Con Matrix ya abierto, un fallo de la verificación (una petición que el otro lado
// cancela, «No coinciden», volver a comprobar la confianza) se queda en el candado: no
// es el fallo de apertura. Si avisara a quien monta la puerta, Mail en la duda
// desmontaría el correo abierto —y lo que se estuviera escribiendo— para preguntar a
// Rooms otra vez.
//
// VISTO EN ROJO (2026-12-06), avisando sin mirar si la puerta llegó a abrir:
// «Expected: 0 Received: 1».
test('a failure after the gate opened stays in the lock and does not tell the host', async () => {
  const f = fixture();
  let failures = 0;
  f.host.failed = () => failures++;
  try {
    await f.mount();
    await until(() => f.root.querySelector('[data-private]') !== null);
    const opened = f.devices[0]!.instance as unknown as { trusted: () => Promise<boolean> };
    opened.trusted = async () => {
      throw new Error('synthetic verification refresh');
    };
    await act(() => {
      window.dispatchEvent(new Event('sytue-matrix-verification-required'));
    });
    await until(() => document.body.textContent?.includes('matrix.failed') === true);
    expect(failures).toBe(0);
    expect(f.root.querySelector('[data-private]')?.textContent).toBe(actor);
  } finally {
    await f.unmount();
  }
});

test('an SDK initiated close hides private content and preserves the application drain barrier', async () => {
  const f = fixture(),
    drained = deferred();
  let detached = 0;
  f.host.detach = () => {
    detached++;
  };
  f.host.close = async (client) => {
    if (client.bootstrap.actor === actor) await drained.promise;
  };
  try {
    await f.mount();
    await until(() => f.root.querySelector('[data-private]') !== null);
    await act(() => f.devices[0]!.instance.close());
    await until(() => f.root.querySelector('[data-private]') === null);
    expect(detached).toBe(1);
    f.setData(bootstrap(otherActor));
    await f.mount();
    await act(async () => {
      await new Promise((done) => setTimeout(done, 50));
    });
    expect(f.devices).toHaveLength(1);
    drained.resolve();
    await until(() => f.root.querySelector('[data-private]') !== null);
    expect(f.root.querySelector('[data-private]')?.textContent).toBe(otherActor);
  } finally {
    drained.resolve();
    await f.unmount();
  }
});

test('private notices disappear with the SDK owned presenter', async () => {
  const f = fixture();
  try {
    await f.mount();
    await until(() => f.root.querySelector('[data-private-notice]') !== null);
    await act(() => f.root.querySelector<HTMLButtonElement>('[data-global-notice]')!.click());
    await act(() => f.root.querySelector<HTMLButtonElement>('[data-private-notice]')!.click());
    await until(() => document.body.textContent?.includes('synthetic private notice') === true);
    await act(() => f.devices[0]!.instance.close());
    await until(() => f.root.querySelector('[data-private]') === null);
    expect(document.body.textContent?.includes('synthetic private notice')).toBe(false);
    expect(document.body.textContent?.includes('synthetic global notice')).toBe(true);
  } finally {
    await f.unmount();
  }
});

test('root consent keeps application data hidden until the person allows the verified device', async () => {
  const f = fixture();
  f.host.authority = {} as StorageRootService;
  try {
    await f.mount();
    await until(() => findButton('matrix.allowStorageAction') !== undefined);
    expect(f.root.querySelector('[data-private]')).toBeNull();
    expect(f.devices[0]!.state.rootApprovals).toBe(0);
    await act(() => button('matrix.allowStorageAction').click());
    await until(() => f.root.querySelector('[data-private]') !== null);
    expect(f.devices[0]!.state.rootApprovals).toBe(1);
  } finally {
    await f.unmount();
  }
});

test('changing account cancels the old root consent before opening the next prompt', async () => {
  const f = fixture();
  f.host.authority = {} as StorageRootService;
  try {
    await f.mount();
    await until(() => findButton('matrix.allowStorageAction') !== undefined);
    const first = f.devices[0]!;
    f.setData(bootstrap(otherActor));
    await f.mount(otherActor);
    await until(
      () => f.devices.length === 2 && findButton('matrix.allowStorageAction') !== undefined,
    );
    expect(first.state.rootApprovals).toBe(0);
    expect(first.state.closed).toBe(true);
    expect(f.root.querySelector('[data-private]')).toBeNull();
    await act(() => button('matrix.allowStorageAction').click());
    await until(() => f.root.querySelector('[data-private]')?.textContent === otherActor);
    expect(f.devices[1]!.state.rootApprovals).toBe(1);
  } finally {
    await f.unmount();
  }
});

function sourceFixture(requireLegacy: boolean) {
  const current = fixture(),
    old = fixture();
  let prepared = 0,
    attempts = 0,
    failFirst = false;
  const data = {
    ...bootstrap(),
    storage_identity_version: 2 as const,
    matrix_user_id: '@sytue_storage_drive_synthetic-org_' + actor + ':matrix.example',
  };
  current.setData(data);
  const host: MatrixSourceGateHost = {
    ...current.host,
    prepare: async (_client, signal, resolveLegacy) => {
      attempts++;
      if (failFirst && attempts === 1) throw new MatrixSecurityError('recovery');
      if (requireLegacy) await resolveLegacy(signal);
      signal.throwIfAborted();
      prepared++;
    },
  };
  const mount = async () => {
    await act(() => {
      render(
        <ToastProvider>
          <MatrixSourceGate
            actor={actor}
            tenant="synthetic-org"
            locale="en"
            host={host}
            legacyHost={old.host}
          >
            {() => <p data-private-source>ready</p>}
          </MatrixSourceGate>
        </ToastProvider>,
        current.root,
      );
    });
  };
  const unmount = async () => {
    await current.unmount();
    await old.unmount();
  };
  return {
    current,
    old,
    host,
    mount,
    unmount,
    prepared: () => prepared,
    failFirst: () => {
      failFirst = true;
    },
  };
}

test('source gate never opens a historical SDK when the domain plan needs only the canonical identity', async () => {
  const f = sourceFixture(false);
  try {
    await f.mount();
    await until(() => f.prepared() === 1);
    expect(f.current.root.querySelector('[data-private-source]')).not.toBeNull();
    expect(f.current.devices).toHaveLength(1);
    expect(f.old.devices).toHaveLength(0);
  } finally {
    await f.unmount();
  }
});

test('source gate reuses the same recovery UI and retires both actual lifecycle slots together', async () => {
  const f = sourceFixture(true);
  try {
    await f.mount();
    await until(() => f.prepared() === 1);
    expect(f.current.devices).toHaveLength(1);
    expect(f.old.devices).toHaveLength(1);
    expect(f.current.root.querySelector('[data-private-source]')).not.toBeNull();
    await act(() => f.old.devices[0]!.instance.close());
    await until(() => f.current.devices[0]!.state.closed);
    expect(f.current.root.querySelector('[data-private-source]')).toBeNull();
  } finally {
    await f.unmount();
  }
});

test('source gate refuses a foreign historical owner before opening that SDK or mounting application data', async () => {
  const f = sourceFixture(true);
  f.old.setData(bootstrap(otherActor));
  try {
    await f.mount();
    await until(() => f.current.root.textContent?.includes('matrix.failed') === true);
    expect(f.prepared()).toBe(0);
    expect(f.old.devices).toHaveLength(0);
    expect(f.current.root.querySelector('[data-private-source]')).toBeNull();
  } finally {
    await f.unmount();
  }
});

test('source gate retries preparation on its existing verified SDK before opening the retained source', async () => {
  const f = sourceFixture(true);
  f.failFirst();
  try {
    await f.mount();
    await until(() => findButton('action.retry') !== undefined);
    await act(() => button('action.retry').click());
    await until(() => f.prepared() === 1);
    expect(f.current.devices).toHaveLength(1);
    expect(f.current.devices[0]!.state.closed).toBe(false);
    expect(f.old.devices).toHaveLength(1);
    expect(f.current.root.querySelector('[data-private-source]')).not.toBeNull();
  } finally {
    await f.unmount();
  }
});

test('source gate retries a rejected SDK open only after its prior generation has settled', async () => {
  const f = sourceFixture(true);
  const original = f.host.open!;
  let opens = 0;
  f.host.open = async (...args) => {
    if (++opens === 1) throw new MatrixSecurityError('device');
    return original(...args);
  };
  try {
    await f.mount();
    await until(() => findButton('action.retry') !== undefined);
    expect(f.current.devices).toHaveLength(0);
    await act(() => button('action.retry').click());
    await until(() => f.prepared() === 1);
    expect(opens).toBe(2);
    expect(f.current.devices).toHaveLength(1);
    expect(f.old.devices).toHaveLength(1);
  } finally {
    await f.unmount();
  }
});

test('source gate cancels an unverified source SDK when the canonical device retires during recovery', async () => {
  const f = sourceFixture(true);
  f.old.untrusted();
  // The source device waits for the Sytue ID sign-in: still in recovery when it retires.
  f.old.vault.control.material = false;
  try {
    await f.mount();
    await until(() => f.old.devices.length === 1);
    expect(f.prepared()).toBe(0);
    await act(() => f.current.devices[0]!.instance.close());
    await until(() => f.old.devices[0]!.state.closed);
    expect(f.current.root.querySelector('[data-private-source]')).toBeNull();
  } finally {
    await f.unmount();
  }
});

test('switching the visible account waits for the previous SDK drain after application cleanup', async () => {
  const f = fixture(),
    sdk = deferred();
  try {
    await f.mount();
    await until(() => f.root.querySelector('[data-private]') !== null);
    f.devices[0]!.state.sdkDrain = sdk.promise;
    f.setData(bootstrap(otherActor));
    await f.mount();
    await act(async () => {
      await new Promise((done) => setTimeout(done, 30));
    });
    expect(f.devices).toHaveLength(1);
    expect(f.devices[0]!.state.closed).toBe(true);
    expect(f.root.querySelector('[data-private]')).toBeNull();
    sdk.resolve();
    await until(() => f.devices.length === 2);
    await until(() => f.root.querySelector('[data-private]')?.textContent === otherActor);
  } finally {
    sdk.resolve();
    await f.unmount();
  }
});

/** Rooms: the canonical identity, without a private storage product. */
function roomsBootstrap(): MatrixBootstrap {
  const { storage_product: _p, storage_room_id: _r, storage_room_ids: _s, ...rest } = bootstrap();
  return rest;
}
function checkbox(): HTMLInputElement {
  const element = document.querySelector<HTMLInputElement>('[role=dialog] input[type=checkbox]');
  if (!element) throw new Error('missing checkbox');
  return element;
}

// «He olvidado la clave de recuperación» (D-ROOM-02, 2026-11-08): sin la clave no había salida.
test('Rooms without another device resets only after confirmation, and the new key is wrapped first', async () => {
  const f = fixture();
  f.untrusted();
  f.setData(roomsBootstrap());
  f.vault.wrappers.clear();
  const open = window.open;
  const opened: string[] = [];
  window.open = ((url: string) => {
    opened.push(url);
    return null;
  }) as typeof window.open;
  try {
    await f.mount();
    await until(() => f.devices.length === 1 && findButton('matrix.reset')?.disabled === false);
    await act(() => button('matrix.reset').click());
    await until(() => findButton('matrix.resetAction') !== undefined);
    expect(document.querySelector('[role=dialog]')?.textContent).toContain('matrix.resetBody');
    // Nothing is discarded without the acknowledgement.
    expect(button('matrix.resetAction').disabled).toBe(true);
    await act(() => button('matrix.resetAction').click());
    expect(f.devices[0]!.state.resets).toBe(0);
    await act(() => checkbox().click());
    expect(button('matrix.resetAction').disabled).toBe(false);
    await act(() => button('matrix.resetAction').click());
    // The new key is wrapped with the unlock key (and the old wrappers replaced) before
    // anything is reset; then the homeserver's re-authentication, before any key is
    // replaced. No key, password or passkey is asked for.
    await until(() => findButton('matrix.authContinue') !== undefined);
    expect(f.devices[0]!.state.resets).toBe(0);
    expect(button('matrix.authContinue').disabled).toBe(true);
    await act(() => button('matrix.auth').click());
    expect(opened).toEqual(['https://matrix.example/_matrix/client/v3/auth/m.login.sso']);
    await act(() => button('matrix.authContinue').click());
    await until(() => f.root.querySelector('[data-private]') !== null);
    expect(f.devices[0]!.state.resets).toBe(1);
    expect(f.vault.log).toEqual(['wrap KEY-RESET hasKey=true', 'publish KEY-RESET']);
    expect([...f.vault.wrappers.values()].map((w) => w.keyID)).toEqual(['KEY-RESET']);
    expectNoKeyRendered();
  } finally {
    window.open = open;
    await f.unmount();
  }
});

test('closing the reset confirmation discards nothing and forgets the acknowledgement', async () => {
  const f = fixture();
  f.untrusted();
  f.setData(roomsBootstrap());
  f.vault.wrappers.clear();
  try {
    await f.mount();
    await until(() => f.devices.length === 1 && findButton('matrix.reset')?.disabled === false);
    await act(() => button('matrix.reset').click());
    await until(() => findButton('matrix.resetAction') !== undefined);
    await act(() => checkbox().click());
    await act(() => {
      document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
    });
    await until(() => findButton('matrix.resetAction') === undefined);
    expect(f.devices[0]!.state.resets).toBe(0);
    await act(() => button('matrix.reset').click());
    await until(() => findButton('matrix.resetAction') !== undefined);
    expect(checkbox().checked).toBe(false);
    expect(button('matrix.resetAction').disabled).toBe(true);
  } finally {
    await f.unmount();
  }
});

test('private storage products do not offer a reset that would orphan their vault', async () => {
  const f = fixture();
  f.untrusted();
  f.vault.wrappers.clear();
  try {
    await f.mount();
    await until(() => f.devices.length === 1 && findButton('matrix.verify')?.disabled === false);
    expect(findButton('matrix.reset')).toBeUndefined();
  } finally {
    await f.unmount();
  }
});

test('bootstrap failure with MatrixSecurityError(login) surfaces a retryable error instead of an eternal spinner', async () => {
  const f = fixture();
  let calls = 0;
  f.host.bootstrap = async () => {
    calls++;
    if (calls === 1) throw new MatrixSecurityError('login');
    return bootstrap();
  };
  try {
    await f.mount();
    await until(() => findButton('action.retry') !== undefined);
    expect(f.root.querySelector('[role="alert"]')?.textContent).toContain('matrix.failed');
    await act(() => button('action.retry').click());
    await until(() => f.root.querySelector('[data-private]')?.textContent === actor);
    expect(calls).toBe(2);
  } finally {
    await f.unmount();
  }
});

for (const transient of [true, false]) {
  test(
    'un retorno OAuth reintenta una sola vez la apertura ocupada y conserva la exclusión si sigue en uso (' +
      transient +
      ')',
    async () => {
      const f = fixture();
      const open = f.host.open!;
      const bootstrap = f.host.bootstrap;
      let attempts = 0,
        checks = 0;
      f.host.retryInitialLock = true;
      f.host.bootstrap = async (signal) => {
        checks++;
        return bootstrap(signal);
      };
      f.host.open = async (...args) => {
        attempts++;
        if (attempts === 1 || !transient) throw new MatrixSecurityError('locked');
        return open(...args);
      };
      try {
        await f.mount();
        await until(() => attempts === 1);
        expect(f.root.querySelector('[data-private]')).toBeNull();
        await until(() =>
          transient
            ? f.root.querySelector('[data-private]') !== null
            : !!f.root.textContent?.includes('matrix.tab'),
        );
        expect(checks).toBe(2);
        expect(attempts).toBe(2);
        expect(f.devices).toHaveLength(transient ? 1 : 0);
        if (!transient) expect(f.root.querySelector('[data-private]')).toBeNull();
      } finally {
        await f.unmount();
      }
    },
  );
}
test('sin retorno de consentimiento se conserva el aviso inmediato de otra pestaña', async () => {
  const f = fixture();
  let attempts = 0;
  f.host.open = async () => {
    attempts++;
    throw new MatrixSecurityError('locked');
  };
  try {
    await f.mount();
    await until(() => !!f.root.textContent?.includes('matrix.tab'));
    expect(attempts).toBe(1);
    expect(f.root.querySelector('[data-private]')).toBeNull();
  } finally {
    await f.unmount();
  }
});

test('un retorno precargado reserva su único reintento para la página visible', async () => {
  const f = fixture();
  const open = f.host.open!;
  let attempts = 0;
  const previous = Object.getOwnPropertyDescriptor(document, 'visibilityState');
  let visible = false;
  Object.defineProperty(document, 'visibilityState', {
    configurable: true,
    get: () => (visible ? 'visible' : 'hidden'),
  });
  f.host.retryInitialLock = true;
  f.host.open = async (...args) => {
    if (++attempts === 1) throw new MatrixSecurityError('locked');
    return open(...args);
  };
  try {
    await f.mount();
    await until(() => attempts === 1);
    await act(() => new Promise<void>((resolve) => setTimeout(resolve, 1300)));
    expect(attempts).toBe(1);
    expect(f.root.querySelector('[data-private]')).toBeNull();
    visible = true;
    document.dispatchEvent(new Event('visibilitychange'));
    await until(() => f.root.querySelector('[data-private]') !== null);
    expect(attempts).toBe(2);
  } finally {
    if (previous) Object.defineProperty(document, 'visibilityState', previous);
    else Reflect.deleteProperty(document, 'visibilityState');
    await f.unmount();
  }
});
