/* SPDX-License-Identifier: Apache-2.0 */
/**
 * EL LLAVERO DE LOS CUADERNOS CIFRADOS (ADR 0100): escribir la contraseña de un cuaderno
 * una vez vale para todas las veces y para todos los equipos de la persona.
 *
 * Dos sitios, en este orden:
 *
 * - este EQUIPO, cerrado con su clave y con la sesión (`session-sealed.ts`): es lo que
 *   abre el cuaderno sin esperar a nada. Al cerrar sesión deja de servir;
 * - la CUENTA: la bóveda post-cuántica de la persona, que abre la clave de desbloqueo de
 *   su inicio de sesión. Es lo que abre el cuaderno en un equipo nuevo. La bóveda entera
 *   (núcleo wasm, puente) solo se carga si hace falta.
 *
 * Se guarda la clave ya derivada, nunca la contraseña, y el servidor no la puede leer. Es
 * el mismo registro que escribe el nativo (Go `pqvault/cuadernos.go`): lo fija el vector
 * de `notebook-keys.test.ts`.
 *
 * Nada de esto es imprescindible: cualquier fallo es «no la tengo» y se pide la contraseña.
 */
import { EncryptedOfflineValues, type EncryptedOfflinePort } from '../encrypted-storage.js';
import { fetchPqVaultBootstrap, normalizeBase, type PqVaultBootstrap } from './bootstrap.js';
import type { PqVault, PqVaultOpenOptions, VaultSecretRef } from './pq-vault.js';
import { SessionSealed } from './session-sealed.js';

const product = 'notes';
const domain = 'sytue-notebook-key-v1';
const namespace = 'notebook-keys-v1';
const keyBytes = 32;
const maximum = 256;
const encoder = new TextEncoder();
const decoder = new TextDecoder('utf-8', { fatal: true });

/** Un cuaderno con la contraseña que tiene AHORA: cambiarla cambia la sal. */
export interface NotebookKeyRef {
  id: string;
  salt: string;
  iterations: number;
}

/** El nombre de la clave: no dice de qué cuaderno es. */
export async function notebookKeyName(ref: NotebookKeyRef): Promise<string> {
  if (
    !ref.id ||
    !ref.salt ||
    !Number.isSafeInteger(ref.iterations) ||
    ref.iterations <= 0 ||
    (ref.id + ref.salt).includes('\0')
  )
    throw new Error('notebook_key_ref');
  const digest = await crypto.subtle.digest(
    'SHA-256',
    encoder.encode([domain, ref.id, ref.salt, String(ref.iterations)].join('\0')),
  );
  return Array.from(new Uint8Array(digest), (byte) => byte.toString(16).padStart(2, '0')).join('');
}

function encodeKey(key: Uint8Array): Uint8Array<ArrayBuffer> {
  if (key.byteLength !== keyBytes) throw new Error('notebook_key_size');
  return encoder.encode(JSON.stringify({ v: 1, key: btoa(String.fromCharCode(...key)) }));
}

/** Lee `{"v":1,"key":…}` o la marca `{"v":1,"locked":true}`, y borra `raw`. */
function decodeKey(raw: Uint8Array | null): LocalNotebookKey {
  const nothing = { key: null, locked: false };
  if (!raw) return nothing;
  try {
    const value = JSON.parse(decoder.decode(raw)) as {
      v?: unknown;
      key?: unknown;
      locked?: unknown;
    };
    if (value.v !== 1) return nothing;
    if (value.locked === true) return { key: null, locked: true };
    if (typeof value.key !== 'string') return nothing;
    const key = Uint8Array.from(atob(value.key), (c) => c.charCodeAt(0));
    return key.byteLength === keyBytes ? { key, locked: false } : nothing;
  } catch {
    return nothing;
  } finally {
    raw.fill(0);
  }
}

export interface LocalNotebookKey {
  key: Uint8Array<ArrayBuffer> | null;
  /** Aquí se bloqueó a propósito: se pide la contraseña y no se busca en la cuenta. */
  locked: boolean;
}

export interface NotebookKeysOptions {
  actor: string;
  tenant?: string | undefined;
  /** Prefijo HTTP de Notepads. */
  basePath?: string | undefined;
  fetchImpl?: typeof fetch | undefined;
  offlinePort?: EncryptedOfflinePort | undefined;
  /** Sustituible en pruebas; por defecto, `PqVault.open`, cargado al usarlo. */
  openVault?: ((options: PqVaultOpenOptions) => Promise<PqVault>) | undefined;
}

export class NotebookKeys {
  private readonly base: string;
  private bootstrapJob: Promise<PqVaultBootstrap> | undefined;
  private sealedJob: Promise<{ sealed: SessionSealed; owner: readonly string[] }> | undefined;
  /** Lo del equipo se escribe en orden: bloquear justo después de abrir tiene que ganar. */
  private localQueue: Promise<unknown> = Promise.resolve();
  /** La bóveda se abre una vez cada vez: dos a la vez cargarían dos núcleos. */
  private vaultQueue: Promise<unknown> = Promise.resolve();
  /** Bóveda `notes` reutilizada entre cuadernos; se cierra tras inactividad o con `close()`. */
  private cachedVault: { vault: PqVault; existingOnly: boolean } | null = null;
  private vaultIdleTimer: ReturnType<typeof setTimeout> | undefined;

  constructor(private readonly options: NotebookKeysOptions) {
    this.base = normalizeBase(options.basePath);
  }

  private clearIdleTimer(): void {
    if (this.vaultIdleTimer !== undefined) {
      clearTimeout(this.vaultIdleTimer);
      this.vaultIdleTimer = undefined;
    }
  }

  private dropCachedVault(): void {
    this.clearIdleTimer();
    const current = this.cachedVault;
    this.cachedVault = null;
    current?.vault.close();
  }

  private scheduleVaultIdle(): void {
    this.clearIdleTimer();
    if (!this.cachedVault) return;
    this.vaultIdleTimer = setTimeout(() => this.dropCachedVault(), 60_000);
    (this.vaultIdleTimer as { unref?: () => void }).unref?.();
  }

  /** Cierra la bóveda en caché (p. ej. al cerrar sesión o desmontar). */
  close(): void {
    this.dropCachedVault();
  }

  private bootstrap(): Promise<PqVaultBootstrap> {
    this.bootstrapJob ??= fetchPqVaultBootstrap({
      basePath: this.base,
      product,
      actor: this.options.actor,
      tenant: this.options.tenant,
      fetchImpl: this.options.fetchImpl,
    }).catch((error: unknown) => {
      this.bootstrapJob = undefined; // un corte de red no lo apaga hasta recargar
      throw error;
    });
    return this.bootstrapJob;
  }

  private local(): Promise<{ sealed: SessionSealed; owner: readonly string[] }> {
    this.sealedJob ??= this.bootstrap()
      .then((boot) => {
        const owner = [boot.tenant, boot.actor, product];
        const values = new EncryptedOfflineValues(
          JSON.stringify(owner),
          namespace,
          () => true,
          this.options.offlinePort,
        );
        return { owner, sealed: new SessionSealed(values, domain, boot.session_seal) };
      })
      .catch((error: unknown) => {
        this.sealedJob = undefined;
        throw error;
      });
    return this.sealedJob;
  }

  private writeLocal(ref: NotebookKeyRef, value: Uint8Array<ArrayBuffer>): Promise<void> {
    const job = this.localQueue.then(async () => {
      try {
        const [{ sealed, owner }, name] = await Promise.all([this.local(), notebookKeyName(ref)]);
        await sealed.write(name, [...owner, name], value);
      } catch {
        value.fill(0);
      }
    });
    this.localQueue = job;
    return job;
  }

  /** Lo que sabe este equipo. Quien recibe la clave la comprueba y la borra. */
  async read(ref: NotebookKeyRef): Promise<LocalNotebookKey> {
    try {
      const [{ sealed, owner }, name] = await Promise.all([
        this.local(),
        notebookKeyName(ref),
        this.localQueue,
      ]);
      return decodeKey(await sealed.read(name, [...owner, name]));
    } catch {
      return { key: null, locked: false };
    }
  }

  /** Recuerda la clave en este equipo, y quita su «bloqueado». */
  keep(ref: NotebookKeyRef, key: Uint8Array): Promise<void> {
    return this.writeLocal(ref, encodeKey(key));
  }

  /** «Bloquear ahora»: este equipo olvida la clave. Los demás siguen como estaban. */
  lock(ref: NotebookKeyRef): Promise<void> {
    return this.writeLocal(ref, encoder.encode(JSON.stringify({ v: 1, locked: true })));
  }

  private withVault<T>(
    more: Partial<PqVaultOpenOptions>,
    use: (vault: PqVault) => Promise<T>,
  ): Promise<T> {
    const job = this.vaultQueue.then(async () => {
      more.signal?.throwIfAborted();
      this.clearIdleTimer();
      // Con `openVault` de prueba mantenemos apertura aislada por operación para no
      // interferir con expectativas de cierre inmediato de los tests.
      const reuse = this.options.openVault === undefined;
      const wantExistingOnly = more.existing === true;
      let vault: PqVault | undefined;
      if (reuse && this.cachedVault && !this.cachedVault.vault.isClosed) {
        if (wantExistingOnly || !this.cachedVault.existingOnly) {
          vault = this.cachedVault.vault;
        } else {
          this.dropCachedVault();
        }
      }
      if (!vault) {
        const options: PqVaultOpenOptions = {
          actor: this.options.actor,
          tenant: this.options.tenant,
          product,
          basePath: this.base,
          fetchImpl: this.options.fetchImpl,
          offlinePort: this.options.offlinePort,
          registerSigningKey: false,
          ...more,
        };
        vault = this.options.openVault
          ? await this.options.openVault(options)
          : await (await import('./pq-vault.js')).PqVault.open(options);
        if (reuse) {
          this.cachedVault = { vault, existingOnly: wantExistingOnly };
        }
      }
      try {
        const result = await use(vault);
        if (reuse) this.scheduleVaultIdle();
        return result;
      } catch (error) {
        if (reuse) this.dropCachedVault();
        throw error;
      } finally {
        if (!reuse) vault.close();
      }
    });
    this.vaultQueue = job.catch(() => {});
    return job;
  }

  /** La clave que guarda la cuenta, o `null`. No crea la bóveda ni pide nada a nadie. */
  async find(ref: NotebookKeyRef, signal?: AbortSignal): Promise<Uint8Array<ArrayBuffer> | null> {
    try {
      const where = await secretRef(ref);
      return await this.withVault(
        { existing: true, signal },
        async (vault) => decodeKey(await vault.readSecret(where, signal)).key,
      );
    } catch {
      return null;
    }
  }

  /** Recuerda la clave aquí y en la cuenta. Dice si la cuenta la ha guardado. */
  async remember(ref: NotebookKeyRef, key: Uint8Array): Promise<boolean> {
    const value = encodeKey(key);
    try {
      await this.keep(ref, key);
      const where = await secretRef(ref);
      await this.withVault({}, (vault) => vault.writeSecret(where, value));
      return true;
    } catch {
      return false;
    } finally {
      value.fill(0);
    }
  }
}

async function secretRef(ref: NotebookKeyRef): Promise<VaultSecretRef> {
  const name = await notebookKeyName(ref);
  return { transaction: `notebook_key_${name}`, object: `notebook_${name}`, maximum };
}
