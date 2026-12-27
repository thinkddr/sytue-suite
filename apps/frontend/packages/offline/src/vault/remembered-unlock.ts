/* SPDX-License-Identifier: Apache-2.0 */
/**
 * EL DESBLOQUEO DE UNA BÓVEDA, RECORDADO EN ESTE EQUIPO (ADR 0098).
 *
 * Cada carga de página repetía entero el camino hasta el secreto de la bóveda (un
 * iframe de Sytue ID, su almacén, su criptografía), y donde el navegador separa o
 * borra lo que guarda un iframe —Safari— el puente ya no tenía la clave y la app
 * volvía a pedir la contraseña. El secreto llega a esta página de todos modos: es lo
 * que devuelve el puente. Lo que faltaba era no volver a pedirlo.
 *
 * Se guarda cerrado con DOS mitades, y hacen falta las dos:
 *
 * - la del EQUIPO: la clave AES-GCM no extraíble de `EncryptedOfflineValues`, que nace
 *   en este navegador y no sale de él. Sin ella —el servidor, una copia de la red— no
 *   hay nada que abrir: el servidor sigue sin poder leer la bóveda;
 * - la de la SESIÓN: `session_seal`, que el BFF deriva de la sesión abierta y no guarda
 *   nadie. Al cerrar sesión, aquí o en cualquier otra app de la suite, deja de existir
 *   y lo guardado no lo abre ni quien tenga el equipo delante.
 *
 * La clave de desbloqueo de la persona (ADR 0084) no pasa por aquí: sigue sin salir de
 * Sytue ID. Y lo guardado va atado al envoltorio EXACTO del que salió: si la bóveda se
 * vacía, cambia de clave o se vuelve a sellar, no abre y se pregunta al puente.
 *
 * Todo fallo es «no lo recuerdo»: nunca impide abrir por el camino de siempre.
 */
import type { MatrixStorageScope } from '@sytue/config/matrix';
import { EncryptedOfflineValues, type EncryptedOfflinePort } from '../encrypted-storage.js';
import {
  isPqVaultSecret,
  type PqVaultSecret,
  type PqVaultWrapper,
} from '../matrix/unlock-bridge.js';

const namespace = 'pq-vault-unlock-v1';
const domain = 'sytue-pq-vault-unlock-v1';
const sealShape = /^[A-Za-z0-9+/]{43}=$/u;
const nonceBytes = 12;
const encoder = new TextEncoder();
const decoder = new TextDecoder('utf-8', { fatal: true });

/** Lo que dice el servidor de la bóveda ahora mismo (`GET keys`). */
export interface RememberedVaultState {
  vault_id: string;
  active_key_id: string;
  keys: readonly PqVaultWrapper[];
}

export interface RememberedSecret {
  secret: PqVaultSecret;
  keyID: string;
  recipient: string;
}

/** El envoltorio de la clave activa: de cualquier otro no se recuerda nada. */
function activeWrapper(state: RememberedVaultState): PqVaultWrapper | null {
  if (!state.vault_id || !state.active_key_id || !Array.isArray(state.keys)) return null;
  const keys: readonly (PqVaultWrapper | null)[] = state.keys;
  const found = keys.filter((wrapper) => wrapper?.key_id === state.active_key_id);
  return found.length === 1 ? found[0]! : null;
}

export class RememberedUnlock {
  private readonly values: EncryptedOfflineValues;
  /** Dos apps en el host de una organización comparten almacén, pero no sesión. */
  private readonly id: string;
  private keyJob: Promise<CryptoKey> | undefined;

  constructor(
    private readonly scope: MatrixStorageScope,
    basePath: string,
    /** `session_seal` del bootstrap; sin él (un BFF anterior) no se recuerda nada. */
    private readonly seal: string | undefined,
    port?: EncryptedOfflinePort,
  ) {
    this.id = basePath || '/';
    this.values = new EncryptedOfflineValues(
      JSON.stringify([scope.tenant, scope.subject, scope.product]),
      namespace,
      () => true,
      port,
    );
  }

  private sessionKey(): Promise<CryptoKey> {
    this.keyJob ??= (async () => {
      if (!this.seal || !sealShape.test(this.seal)) throw new Error('no_session_seal');
      const raw = Uint8Array.from(atob(this.seal), (c) => c.charCodeAt(0));
      try {
        const root = await crypto.subtle.importKey('raw', raw, 'HKDF', false, ['deriveKey']);
        return await crypto.subtle.deriveKey(
          {
            name: 'HKDF',
            hash: 'SHA-256',
            salt: new Uint8Array(0),
            info: encoder.encode(domain),
          },
          root,
          { name: 'AES-GCM', length: 256 },
          false,
          ['encrypt', 'decrypt'],
        );
      } finally {
        raw.fill(0);
      }
    })();
    return this.keyJob;
  }

  private context(vaultId: string, wrapper: PqVaultWrapper): Uint8Array<ArrayBuffer> {
    return encoder.encode(
      JSON.stringify([
        domain,
        this.scope.tenant,
        this.scope.subject,
        this.scope.product,
        vaultId,
        wrapper.profile,
        wrapper.key_id,
        wrapper.recipient,
        wrapper.kdf?.hint,
        wrapper.nonce,
        wrapper.ciphertext,
      ]),
    );
  }

  /** El secreto recordado para la bóveda tal como está ahora, o `null`. */
  async read(state: RememberedVaultState): Promise<RememberedSecret | null> {
    const wrapper = activeWrapper(state);
    if (!wrapper || !this.seal) return null;
    let stored: Uint8Array<ArrayBuffer> | null = null;
    let clear: Uint8Array<ArrayBuffer> | undefined;
    try {
      stored = await this.values.read(this.id);
      if (!stored || stored.byteLength <= nonceBytes) return null;
      clear = new Uint8Array(
        await crypto.subtle.decrypt(
          {
            name: 'AES-GCM',
            iv: stored.subarray(0, nonceBytes),
            additionalData: this.context(state.vault_id, wrapper),
          },
          await this.sessionKey(),
          stored.subarray(nonceBytes),
        ),
      );
      const secret: unknown = JSON.parse(decoder.decode(clear));
      if (!isPqVaultSecret(secret)) return null;
      return { secret, keyID: wrapper.key_id, recipient: wrapper.recipient };
    } catch {
      return null;
    } finally {
      clear?.fill(0);
      stored?.fill(0);
    }
  }

  /** Recuerda `secret`, que abrió `keyID`. Solo si es la clave activa de la bóveda. */
  async write(state: RememberedVaultState, keyID: string, secret: PqVaultSecret): Promise<void> {
    const wrapper = activeWrapper(state);
    if (!this.seal || wrapper?.key_id !== keyID) return;
    const clear = encoder.encode(JSON.stringify(secret));
    try {
      const iv = crypto.getRandomValues(new Uint8Array(nonceBytes));
      const sealed = new Uint8Array(
        await crypto.subtle.encrypt(
          { name: 'AES-GCM', iv, additionalData: this.context(state.vault_id, wrapper) },
          await this.sessionKey(),
          clear,
        ),
      );
      const stored = new Uint8Array(nonceBytes + sealed.byteLength);
      stored.set(iv);
      stored.set(sealed, nonceBytes);
      await this.values.write(this.id, stored);
    } catch {
      // Sin almacén (navegación privada, cuota) se abre como siempre, por el puente.
    } finally {
      clear.fill(0);
    }
  }

  /** Olvida lo recordado de esta app: al cerrar sesión, o si no abrió la bóveda. */
  async forget(): Promise<void> {
    await this.values.delete(this.id).catch(() => {});
  }
}
