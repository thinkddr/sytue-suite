/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * ABRIR UN CUADERNO CIFRADO UNA SOLA VEZ (ADR 0100). La contraseña se pide la primera
 * vez; después lo abre el llavero de la suite: primero lo que este equipo ya sabe y, si
 * no, la bóveda de la persona, que es lo que lo abre en un equipo nuevo. Es el
 * `llaves.go` del cliente nativo.
 *
 * El llavero se carga al abrir el primer cuaderno cifrado: quien no tiene ninguno no
 * baja nada de esto. Y nada de lo que falle aquí se enseña: se pide la contraseña.
 */
import { prefijoDeApp } from '@sytue/config/tokens';
import type { NotebookKeyRef, NotebookKeys } from '@sytue/offline/vault/notebooks';
import {
  cifradoDisponible,
  claveSirve,
  importarClave,
  type ClaveConBytes,
  type NotesCrypto,
} from './crypto.js';

export interface CuadernoCifrado {
  id: string;
  crypto: NotesCrypto;
}

const ref = ({ id, crypto }: CuadernoCifrado): NotebookKeyRef => ({
  id,
  salt: crypto.salt,
  iterations: crypto.iterations,
});

export class Llaves {
  private trabajo: Promise<NotebookKeys> | undefined;

  constructor(
    private readonly actor: string,
    private readonly tenant: string | undefined,
  ) {}

  private llavero(): Promise<NotebookKeys> {
    this.trabajo ??= import('@sytue/offline/vault/notebooks')
      .then(
        ({ NotebookKeys: Llavero }) =>
          new Llavero({
            actor: this.actor,
            tenant: this.tenant,
            basePath: prefijoDeApp('notes') ?? '',
          }),
      )
      .catch((err: unknown) => {
        this.trabajo = undefined;
        throw err;
      });
    return this.trabajo;
  }

  /** Lo que este equipo sabe. `preguntar`: no está, y merece la pena mirar en la cuenta. */
  async delEquipo(c: CuadernoCifrado): Promise<{ key: CryptoKey | null; preguntar: boolean }> {
    if (!cifradoDisponible()) return { key: null, preguntar: false };
    try {
      const { key: bytes, locked } = await (await this.llavero()).read(ref(c));
      const key = bytes ? await comprobada(c, bytes) : null;
      bytes?.fill(0);
      return { key, preguntar: !key && !locked };
    } catch {
      return { key: null, preguntar: false };
    }
  }

  /** La de la cuenta, que queda guardada en este equipo. */
  async deLaCuenta(c: CuadernoCifrado, signal: AbortSignal): Promise<CryptoKey | null> {
    try {
      const llavero = await this.llavero();
      const bytes = await llavero.find(ref(c), signal);
      if (!bytes) return null;
      const key = await comprobada(c, bytes);
      if (key && !signal.aborted) await llavero.keep(ref(c), bytes);
      bytes.fill(0);
      return key;
    } catch {
      return null;
    }
  }

  /** Recuerda la clave recién escrita, aquí y en la cuenta, y borra sus bytes. */
  async recordar(c: CuadernoCifrado, bytes: ClaveConBytes['bytes']): Promise<void> {
    try {
      if (await comprobada(c, bytes)) await (await this.llavero()).remember(ref(c), bytes);
    } catch {
      // Se volverá a pedir la contraseña.
    } finally {
      bytes.fill(0);
    }
  }

  /** La copia de un cuaderno se abre con su misma contraseña. */
  async copiar(de: CuadernoCifrado, a: CuadernoCifrado): Promise<void> {
    try {
      const { key } = await (await this.llavero()).read(ref(de));
      if (key) await this.recordar(a, key);
    } catch {
      // Se volverá a pedir la contraseña.
    }
  }

  /** «Bloquear ahora»: este equipo vuelve a pedir la contraseña. */
  async bloquear(c: CuadernoCifrado): Promise<void> {
    try {
      await (await this.llavero()).lock(ref(c));
    } catch {
      // Sin llavero no hay nada que olvidar.
    }
  }
}

async function comprobada(
  c: CuadernoCifrado,
  bytes: ClaveConBytes['bytes'],
): Promise<CryptoKey | null> {
  const key = await importarClave(bytes);
  return (await claveSirve(c.crypto, key)) ? key : null;
}
