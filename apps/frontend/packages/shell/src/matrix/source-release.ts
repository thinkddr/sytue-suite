/* SPDX-License-Identifier: Apache-2.0 */
/**
 * «Soltar la fuente» (ADR 0086) desde la web: leer el modo de la fuente del
 * servidor de una app de registros y, si se congeló al pasar a Matrix desde una
 * app nativa, devolverla a los datos del servidor.
 *
 * El servicio exige la confirmación en el cuerpo y una identificación de hace
 * menos de cinco minutos (con segundo factor si la cuenta lo tiene). Sin ella
 * contesta `insufficient_user_authentication`: la puerta manda a identificarse
 * (`reauth=1` → `max_age=0`) y, a la vuelta, repite la operación ya confirmada.
 */
import { withBase } from '@sytue/config/base-path';
import { encodeStorageScopeHeader, storageScopeHeader } from '@sytue/config/matrix';
import { isSessionOwnerDescriptor, sessionOwnerHeader } from '@sytue/config/session-owner';
import { parsePqVaultExpect, type PqVaultExpect, type PqVaultRelease } from '@sytue/offline/vault';

export const sourceReleaseProducts = [
  'calendar',
  'contacts',
  'notes',
  'erp',
  'bases',
  'cast',
  'hub',
  'docs',
  'sheets',
  'slides',
  // Drive la suelta al vaciar su bóveda (PqVaultGate): sin fuente congelada, la
  // bóveda nueva no tendría de dónde importar el Drive del servidor.
  'drive',
  // Photos, desde que su servicio sabe soltar (services/syphotos, migración 0019):
  // las apps dejan Matrix salvo Rooms, y una cuenta congelada no tenía salida.
  'photos',
] as const;
export type SourceReleaseProduct = (typeof sourceReleaseProducts)[number];
export function isSourceReleaseProduct(value: string): value is SourceReleaseProduct {
  return (sourceReleaseProducts as readonly string[]).includes(value);
}

export interface FrozenSource {
  readonly mode: 'frozen' | 'private';
  readonly epoch: string;
  /**
   * La generación de la sesión comprobada con la que se leyó. Vaciar el Drive la
   * manda con la época (`PqVaultRelease`, D17): soltar queda atado a esa sesión.
   */
  readonly session: string;
}
/**
 * `merging`: una fusión tiene cerrada la organización y el servicio no admite
 * cambios de almacenamiento privado hasta que termine (503
 * `private_storage_admission_closed`). No se soltó nada y no es culpa de nadie: se
 * repite cuando acabe. Antes salía como `failed` y la persona leía «no se ha
 * podido», sin saber que bastaba con esperar.
 */
export type ReleaseOutcome = 'released' | 'reauth' | 'stale' | 'merging' | 'failed';

export interface SourceReleaseOptions {
  readonly basePath: string;
  readonly actor: string;
  readonly tenant: string;
  readonly product: SourceReleaseProduct;
  readonly fetchImpl?: SourceReleaseFetch;
}
/** Solo lo que este cliente usa de fetch. */
export type SourceReleaseFetch = (input: string, init?: RequestInit) => Promise<Response>;

const epochPattern = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/u;

/** Cliente acotado a una cuenta y un producto: cada petición lleva la generación
 * de la sesión que se comprobó y el ámbito exacto; si la sesión cambió, falla. */
export function sourceReleaseClient(options: SourceReleaseOptions) {
  const send: SourceReleaseFetch =
    options.fetchImpl ?? ((input, init) => globalThis.fetch(input, init));
  // Drive sirve la fuente en la ruta de su BFF de siempre; el resto, en la común.
  const root =
    options.product === 'drive'
      ? '/api/matrix/storage/migration'
      : '/api/private-storage/migration';
  const api = (path: string) => withBase(options.basePath, root + path);
  const checked = async (
    signal?: AbortSignal,
  ): Promise<{ generation: string; headers: Record<string, string> }> => {
    const response = await send(withBase(options.basePath, '/auth/session'), {
      credentials: 'same-origin',
      cache: 'no-store',
      redirect: 'error',
      headers: { Accept: 'application/json' },
      ...(signal ? { signal } : {}),
    });
    const body = (await response.json().catch(() => null)) as { owner?: unknown } | null;
    const owner = body?.owner;
    if (
      !response.ok ||
      !isSessionOwnerDescriptor(owner) ||
      owner.actor !== options.actor ||
      owner.tenant !== options.tenant
    )
      throw new Error('session_changed');
    return {
      generation: owner.generation,
      headers: {
        Accept: 'application/json',
        [sessionOwnerHeader]: owner.generation,
        [storageScopeHeader]: encodeStorageScopeHeader({
          tenant: options.tenant,
          subject: options.actor,
          product: options.product,
        }),
      },
    };
  };
  return {
    /** La fuente si está congelada o ya es privada; null si sigue en legacy. */
    async frozen(signal?: AbortSignal): Promise<FrozenSource | null> {
      const session = await checked(signal);
      const response = await send(api(''), {
        credentials: 'same-origin',
        cache: 'no-store',
        redirect: 'error',
        headers: session.headers,
        ...(signal ? { signal } : {}),
      });
      if (!response.ok) throw new Error('source_state_unavailable');
      const state = (await response.json()) as { mode?: unknown; epoch?: unknown };
      if (state.mode === 'legacy') return null;
      if (
        (state.mode === 'frozen' || state.mode === 'private') &&
        typeof state.epoch === 'string' &&
        epochPattern.test(state.epoch)
      )
        return { mode: state.mode, epoch: state.epoch, session: session.generation };
      throw new Error('source_state_invalid');
    },
    /** Suelta la fuente de esa época. La confirmación va en el cuerpo. */
    async release(epoch: string, signal?: AbortSignal): Promise<ReleaseOutcome> {
      if (!epochPattern.test(epoch)) return 'failed';
      const body = JSON.stringify({ epoch, discard_private_writes: true });
      let response: Response;
      try {
        response = await send(api('/release'), {
          method: 'POST',
          credentials: 'same-origin',
          cache: 'no-store',
          redirect: 'error',
          headers: {
            ...(await checked(signal)).headers,
            'Content-Type': 'application/json',
          },
          body,
          ...(signal ? { signal } : {}),
        });
      } catch {
        return 'failed';
      }
      if (response.ok) return 'released';
      const failure = (await response.json().catch(() => null)) as {
        error?: { code?: unknown };
      } | null;
      const code = failure?.error?.code;
      if (response.status === 401 && code === 'insufficient_user_authentication') return 'reauth';
      if (response.status === 409 && code === 'private_storage_release_stale') return 'stale';
      if (response.status === 503 && code === 'private_storage_admission_closed') return 'merging';
      return 'failed';
    },
  };
}

/** Lo que sobrevive a la vuelta de Sytue ID: la operación ya confirmada. */
interface PendingRelease {
  readonly actor: string;
  readonly tenant: string;
  readonly product: string;
  readonly epoch: string;
  readonly at: number;
}
const pendingKey = (product: string) => 'sytue.source-release.' + product;
const pendingLifetime = 10 * 60 * 1000;

export function rememberPendingRelease(
  options: Pick<SourceReleaseOptions, 'actor' | 'tenant' | 'product'>,
  epoch: string,
  now = Date.now(),
): void {
  try {
    const value: PendingRelease = { ...options, epoch, at: now };
    sessionStorage.setItem(pendingKey(options.product), JSON.stringify(value));
  } catch {
    // Sin almacenamiento de sesión, a la vuelta se pide confirmar otra vez.
  }
}

/** La época confirmada antes de identificarse, si es de esta misma cuenta y
 * reciente. Se borra al leerla: una vuelta repite la operación una sola vez. */
export function takePendingRelease(
  options: Pick<SourceReleaseOptions, 'actor' | 'tenant' | 'product'>,
  now = Date.now(),
): string | null {
  try {
    const raw = sessionStorage.getItem(pendingKey(options.product));
    sessionStorage.removeItem(pendingKey(options.product));
    if (!raw) return null;
    const value = JSON.parse(raw) as Partial<PendingRelease>;
    if (
      value.actor !== options.actor ||
      value.tenant !== options.tenant ||
      value.product !== options.product ||
      typeof value.epoch !== 'string' ||
      !epochPattern.test(value.epoch) ||
      typeof value.at !== 'number' ||
      now - value.at < 0 ||
      now - value.at > pendingLifetime
    )
      return null;
    return value.epoch;
  } catch {
    return null;
  }
}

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
      !epochPattern.test(value.epoch) ||
      typeof value.at !== 'number' ||
      now - value.at < 0 ||
      now - value.at > pendingLifetime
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
