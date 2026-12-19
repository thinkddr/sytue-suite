/* SPDX-License-Identifier: Apache-2.0 */
/**
 * Ayudantes de «vaciar y soltar» para `PqVaultGate`: separados de `source-release.ts`
 * para que `SourceReleaseNotice` y `MatrixStorageGate` (usados por las 12 apps sin
 * bóveda propia) no arrastren `@sytue/offline/vault` ni el núcleo `pqc-wasm` al bundle.
 */
import { parsePqVaultExpect, type PqVaultExpect, type PqVaultRelease } from '@sytue/offline/vault';
import {
  isValidSourceReleaseEpoch,
  sourceReleasePendingLifetimeMs,
  type FrozenSource,
  type ReleaseOutcome,
  type SourceReleaseOptions,
} from './source-release.js';

/**
 * «Vaciar» la bóveda de una app con fuente en el servidor (PqVaultGate): el mismo
 * vaciado suelta la fuente congelada, para que la bóveda nueva vuelva a importar
 * los datos del servidor. Si para soltarla hay que identificarse otra vez, esta
 * marca (de esta pestaña, de esta cuenta y de esa época) dice a la vuelta que la
 * persona ya confirmó vaciar: se suelta y se vacía sin volver a preguntar.
 *
 * Lleva también lo que se vio de la bóveda (`expect`): D17 ata el vaciado a la época
 * Y a la bóveda vista. Sin él, la vuelta vaciaba la que hubiera entonces, también lo
 * que otro dispositivo publicó mientras la persona se identificaba y nadie vio al
 * confirmar.
 */
interface PendingEmpty {
  readonly actor: string;
  readonly tenant: string;
  readonly product: string;
  readonly epoch: string;
  readonly expect?: PqVaultExpect;
  readonly at: number;
}

/** Lo que se confirmó: la época que suelta y, si se vio, la bóveda que vacía. */
export interface PendingEmptyIntent {
  readonly epoch: string;
  readonly expect?: PqVaultExpect;
}

const pendingEmptyKey = (product: string) => 'sytue.vault-empty.' + product;

export function rememberPendingEmpty(
  options: Pick<SourceReleaseOptions, 'actor' | 'tenant' | 'product'>,
  epoch: string,
  expect?: PqVaultExpect,
  now = Date.now(),
): void {
  try {
    const value: PendingEmpty = { ...options, epoch, ...(expect ? { expect } : {}), at: now };
    sessionStorage.setItem(pendingEmptyKey(options.product), JSON.stringify(value));
  } catch {
    // Sin almacenamiento de sesión, a la vuelta se pide vaciar otra vez.
  }
}

/** La época con la que se confirmó vaciar (y la bóveda vista), si es de esta cuenta
 * y reciente. Se borra al leerla: la vuelta repite la operación una sola vez. Una
 * marca con lo visto deformado no vale: vaciar sin ello vaciaría otra bóveda. */
export function takePendingEmpty(
  options: Pick<SourceReleaseOptions, 'actor' | 'tenant' | 'product'>,
  now = Date.now(),
): PendingEmptyIntent | null {
  try {
    const raw = sessionStorage.getItem(pendingEmptyKey(options.product));
    sessionStorage.removeItem(pendingEmptyKey(options.product));
    if (!raw) return null;
    const value = JSON.parse(raw) as Partial<PendingEmpty>;
    if (
      value.actor !== options.actor ||
      value.tenant !== options.tenant ||
      value.product !== options.product ||
      typeof value.epoch !== 'string' ||
      !isValidSourceReleaseEpoch(value.epoch) ||
      typeof value.at !== 'number' ||
      now - value.at < 0 ||
      now - value.at > sourceReleasePendingLifetimeMs
    )
      return null;
    if (value.expect === undefined) return { epoch: value.epoch };
    const expect = parsePqVaultExpect(value.expect);
    return expect ? { epoch: value.epoch, expect } : null;
  } catch {
    return null;
  }
}

/**
 * Lo que la puerta necesita de la fuente para vaciar (sustituible en pruebas): solo
 * leerla. Soltarla ya no es un paso aparte: va en la misma petición que vacía la
 * bóveda (`PqVaultRelease`, ADR 0091 D17), y el servidor compara la época y lo
 * visto de la bóveda en una transacción. Antes se soltaba primero y se vaciaba
 * después, y si el vaciado se negaba la fuente quedaba suelta y la bóveda llena.
 */
export interface SourceReleaser {
  frozen: (signal?: AbortSignal) => Promise<FrozenSource | null>;
  /**
   * Soltar por la ruta de siempre: solo para un servicio de Drive anterior a D17, que
   * no conoce `release` en el vaciado (`PqVaultRelease.apart`).
   */
  release?: (epoch: string, signal?: AbortSignal) => Promise<ReleaseOutcome>;
}

/**
 * Lo que suelta el vaciado: la época y la sesión con que se leyó y, si `releaser`
 * sabe soltar por la ruta de siempre, cómo hacerlo con un servicio anterior a D17.
 */
export function releaseFor(
  releaser: SourceReleaser,
  epoch: string,
  session: string,
): PqVaultRelease {
  const apart = releaser.release;
  return {
    epoch,
    session,
    ...(apart ? { apart: (signal?: AbortSignal) => apart(epoch, signal) } : {}),
  };
}
