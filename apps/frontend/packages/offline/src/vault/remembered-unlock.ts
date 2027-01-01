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
 * Se guarda cerrado con la mitad del equipo y la de la sesión (`session-sealed.ts`): el
 * servidor sigue sin poder leer la bóveda, y al cerrar sesión lo guardado no lo abre ni
 * quien tenga el equipo delante.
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
import { SessionSealed, type SealedContext } from './session-sealed.js';

const namespace = 'pq-vault-unlock-v1';
const domain = 'sytue-pq-vault-unlock-v1';
const encoder = new TextEncoder();
const decoder = new TextDecoder('utf-8', { fatal: true });

/** Lo que dice el servidor de la bóveda ahora mismo (`GET keys`). */
export interface RememberedVaultState {
  vault_id: string;
  active_key_id: string;
  keys: readonly PqVaultWrapper[];
}

export interface RememberedSigning {
  keyID: string;
  rootKey: string;
}

export interface RememberedSecret {
  secret: PqVaultSecret;
  keyID: string;
  recipient: string;
  signing?: RememberedSigning | undefined;
}

/** El envoltorio de la clave activa: de cualquier otro no se recuerda nada. */
function activeWrapper(state: RememberedVaultState): PqVaultWrapper | null {
  if (!state.vault_id || !state.active_key_id || !Array.isArray(state.keys)) return null;
  const keys: readonly (PqVaultWrapper | null)[] = state.keys;
  const found = keys.filter((wrapper) => wrapper?.key_id === state.active_key_id);
  return found.length === 1 ? found[0]! : null;
}

export class RememberedUnlock {
  private readonly sealed: SessionSealed;
  /** Dos apps en el host de una organización comparten almacén, pero no sesión. */
  private readonly id: string;

  constructor(
    private readonly scope: MatrixStorageScope,
    basePath: string,
    /** `session_seal` del bootstrap; sin él (un BFF anterior) no se recuerda nada. */
    seal: string | undefined,
    port?: EncryptedOfflinePort,
  ) {
    this.id = basePath || '/';
    this.sealed = new SessionSealed(
      new EncryptedOfflineValues(
        JSON.stringify([scope.tenant, scope.subject, scope.product]),
        namespace,
        () => true,
        port,
      ),
      domain,
      seal,
    );
  }

  private context(vaultId: string, wrapper: PqVaultWrapper): SealedContext {
    return [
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
    ];
  }

  /** El secreto recordado para la bóveda tal como está ahora, o `null`. */
  async read(state: RememberedVaultState): Promise<RememberedSecret | null> {
    const wrapper = activeWrapper(state);
    if (!wrapper) return null;
    const clear = await this.sealed.read(this.id, this.context(state.vault_id, wrapper));
    if (!clear) return null;
    try {
      const parsed: unknown = JSON.parse(decoder.decode(clear));
      if (isPqVaultSecret(parsed)) {
        return { secret: parsed, keyID: wrapper.key_id, recipient: wrapper.recipient };
      }
      if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
        const record = parsed as Record<string, unknown>;
        if (isPqVaultSecret(record.secret)) {
          const sig = record.signing as Record<string, unknown> | undefined;
          const signing =
            sig &&
            typeof sig === 'object' &&
            typeof sig.keyID === 'string' &&
            sig.keyID !== '' &&
            typeof sig.rootKey === 'string' &&
            sig.rootKey !== ''
              ? { keyID: sig.keyID, rootKey: sig.rootKey }
              : undefined;
          return {
            secret: record.secret,
            keyID: wrapper.key_id,
            recipient: wrapper.recipient,
            ...(signing ? { signing } : {}),
          };
        }
      }
      return null;
    } catch {
      return null;
    } finally {
      clear.fill(0);
    }
  }

  /** Recuerda `secret`, que abrió `keyID`. Solo si es la clave activa de la bóveda. */
  async write(
    state: RememberedVaultState,
    keyID: string,
    secret: PqVaultSecret,
    signing?: RememberedSigning,
  ): Promise<void> {
    const wrapper = activeWrapper(state);
    if (wrapper?.key_id !== keyID) return;
    const payload = signing ? { secret, signing } : secret;
    await this.sealed.write(
      this.id,
      this.context(state.vault_id, wrapper),
      encoder.encode(JSON.stringify(payload)),
    );
  }

  /** Olvida lo recordado de esta app: al cerrar sesión, o si no abrió la bóveda. */
  forget(): Promise<void> {
    return this.sealed.forget(this.id);
  }
}
