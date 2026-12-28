/* SPDX-License-Identifier: Apache-2.0 */
/**
 * LO QUE ESTE EQUIPO RECUERDA MIENTRAS DURE LA SESIÓN (ADR 0098, ADR 0100).
 *
 * Se guarda cerrado con DOS mitades, y hacen falta las dos:
 *
 * - la del EQUIPO: la clave AES-GCM no extraíble de `EncryptedOfflineValues`, que nace
 *   en este navegador y no sale de él. Sin ella —el servidor, una copia de la red— no
 *   hay nada que abrir;
 * - la de la SESIÓN: `session_seal`, que el BFF deriva de la sesión abierta y no guarda
 *   nadie. Al cerrar sesión, aquí o en cualquier otra app de la suite, deja de existir
 *   y lo guardado no lo abre ni quien tenga el equipo delante.
 *
 * Todo fallo es «no lo recuerdo»: nunca impide seguir por el camino de siempre.
 */
import type { EncryptedOfflineValues } from '../encrypted-storage.js';

const sealShape = /^[A-Za-z0-9+/]{43}=$/u;
const nonceBytes = 12;
const encoder = new TextEncoder();

/** De quién y de qué es un valor: va autenticado, así que no abre en otro sitio. */
export type SealedContext = readonly (string | undefined)[];

export class SessionSealed {
  private keyJob: Promise<CryptoKey> | undefined;

  constructor(
    private readonly values: EncryptedOfflineValues,
    /** Separa un uso de otro: con otro dominio la clave es otra. */
    private readonly domain: string,
    /** `session_seal` del bootstrap; sin él (un BFF anterior) no se recuerda nada. */
    private readonly seal: string | undefined,
  ) {}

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
            info: encoder.encode(this.domain),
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

  private context(context: SealedContext): Uint8Array<ArrayBuffer> {
    return encoder.encode(JSON.stringify([this.domain, ...context]));
  }

  /** Lo guardado con ese contexto y en esta sesión, o `null`. Quien lo pide lo borra. */
  async read(id: string, context: SealedContext): Promise<Uint8Array<ArrayBuffer> | null> {
    if (!this.seal) return null;
    let stored: Uint8Array<ArrayBuffer> | null = null;
    try {
      stored = await this.values.read(id);
      if (!stored || stored.byteLength <= nonceBytes) return null;
      return new Uint8Array(
        await crypto.subtle.decrypt(
          {
            name: 'AES-GCM',
            iv: stored.subarray(0, nonceBytes),
            additionalData: this.context(context),
          },
          await this.sessionKey(),
          stored.subarray(nonceBytes),
        ),
      );
    } catch {
      return null;
    } finally {
      stored?.fill(0);
    }
  }

  /** Guarda `clear` y lo borra de la memoria. */
  async write(id: string, context: SealedContext, clear: Uint8Array<ArrayBuffer>): Promise<void> {
    try {
      if (!this.seal) return;
      const iv = crypto.getRandomValues(new Uint8Array(nonceBytes));
      const sealed = new Uint8Array(
        await crypto.subtle.encrypt(
          { name: 'AES-GCM', iv, additionalData: this.context(context) },
          await this.sessionKey(),
          clear,
        ),
      );
      const stored = new Uint8Array(nonceBytes + sealed.byteLength);
      stored.set(iv);
      stored.set(sealed, nonceBytes);
      await this.values.write(id, stored);
    } catch {
      // Sin almacén (navegación privada, cuota) se sigue por el camino de siempre.
    } finally {
      clear.fill(0);
    }
  }

  async forget(id: string): Promise<void> {
    await this.values.delete(id).catch(() => {});
  }
}
