/* SPDX-License-Identifier: Apache-2.0 */
/**
 * Lo primero que se le pregunta al BFF antes de abrir una bóveda, y sus errores. Aparte
 * de `pq-vault.ts` para que quien solo necesita la mitad de la sesión (`session_seal`)
 * no arrastre la bóveda entera.
 */
import type { MatrixStorageProduct } from '@sytue/config/matrix';
import { codigoDeError } from '@sytue/api-clients/codigo-de-error';
import { pqVaultProfile } from '../matrix/unlock-bridge.js';

/**
 * `copy`: otro dispositivo está pasando el Drive de Matrix a la bóveda (tiene su
 * marca de copia en curso) y el servidor no deja publicar ni vaciar.
 * `changed`: se pidió vaciar la bóveda tal como se vio y ya no es esa; no se vació.
 */
export type PqVaultReason =
  | 'signin'
  /**
   * Sytue ID pide una identificación reciente (`vault_key_reauth`, ADR 0087): la
   * clave de firma de esta bóveda sustituye a otra y eso solo vale tras volver a
   * teclear la clave. Un inicio de sesión normal no basta: el relevo entrega el
   * código con la sesión de antes y Sytue ID vuelve a contestar 403.
   */
  | 'reauth'
  | 'wrong'
  | 'identity'
  | 'closed'
  | 'account'
  | 'busy'
  | 'unavailable'
  | 'copy'
  | 'changed'
  /**
   * Vaciar que suelta la fuente (`release`, ADR 0091 D17) pide una identificación
   * reciente (`insufficient_user_authentication`): no se soltó ni se vació nada. Se
   * vuelve a entrar con `reauth=1` y se repite con la MISMA época.
   */
  | 'source_reauth'
  /**
   * La fuente ya no está en la época que se vio (`private_storage_release_stale`):
   * otro dispositivo la soltó o empezó otra. No se soltó ni se vació nada.
   */
  | 'source_changed'
  /**
   * Una fusión tiene cerrada la organización (503 `private_storage_admission_closed`):
   * el servicio no deja escribir en la bóveda. Al vaciar soltando la fuente (`release`,
   * D17), no se soltó ni se vació nada; al publicar un registro, crear la bóveda,
   * darle la clave de firma o retirar una marca de copia, no se escribió nada. La
   * misma petición sirve cuando acabe. No es un fallo de nadie: antes salía como
   * `unavailable` o `record.invalid` y la puerta enseñaba «no se pudieron abrir», en rojo.
   */
  | 'merging'
  /**
   * Eliminar definitivamente con la persona o su organización en retención legal
   * (`legal_hold`): no se borró nada. El mensaje es el del servicio, para enseñarlo.
   */
  | 'held'
  /** Con `existing`: la bóveda no existe todavía, y quien abre no puede crearla. */
  | 'missing';

/** Lo que se vio de la bóveda: vaciarla solo vale si sigue así. */
export interface PqVaultExpect {
  vault_id: string;
  version: number;
}

export class PqVaultError extends Error {
  /**
   * Qué petición falló y cómo (`signing_put_403_vault_key_proof`), para «Más
   * información» y la consola: sin él, todo fallo de red de la bóveda era el mismo
   * `vault.unavailable`. Solo lleva lo fijo del código: la petición, el estado HTTP
   * y el código de error del servicio; nunca datos de la persona.
   */
  check?: string;
  constructor(
    readonly reason: PqVaultReason,
    message?: string,
    /**
     * Con `wrong`, y en un vaciado confirmado que no llegó a vaciar porque hay que
     * volver a entrar (`signin`, `reauth`, `source_reauth`): la bóveda tal como se
     * vio, para que el vaciado que se repita a la vuelta vacíe solo esa.
     */
    readonly expect?: PqVaultExpect,
  ) {
    super(message ?? `pq_vault_${reason}`);
    this.name = 'PqVaultError';
  }
}

const checkToken = /[^a-z0-9_]+/gu;

/** `unavailable` con el detalle de la petición que falló (ver `PqVaultError.check`). */
export function pqVaultUnavailable(...parts: Array<string | number | undefined>): PqVaultError {
  const error = new PqVaultError('unavailable');
  const check = parts
    .filter((p) => p !== undefined && p !== '')
    .map((p) => String(p).toLowerCase().replace(checkToken, '_'))
    .join('_')
    .slice(0, 64);
  if (check) error.check = check;
  return error;
}

/** Señal de despliegue con `SYTUE_CIFRADO_E2E=desactivado` (sin cifrado E2E). */
export class PqVaultDisabledError extends Error {
  constructor() {
    super('pq_vault_disabled');
    this.name = 'PqVaultDisabledError';
  }
}

export interface PqVaultBootstrap {
  actor: string;
  tenant: string;
  product: MatrixStorageProduct;
  id_origin: string;
  encryption: typeof pqVaultProfile;
  /**
   * La mitad de la SESIÓN con la que este equipo recuerda la bóveda abierta
   * (`remembered-unlock.ts`, ADR 0098). Ausente en un BFF anterior: no se recuerda.
   */
  session_seal?: string;
}

/** El prefijo HTTP de la app sin barras al final. */
export function normalizeBase(basePath: string | undefined): string {
  if (!basePath || basePath === '/') return '';
  // Sin regex: `/\/+$/` es cuadrático con muchas barras seguidas.
  let end = basePath.length;
  while (end > 0 && basePath.charCodeAt(end - 1) === 47) end--;
  return basePath.slice(0, end);
}

/**
 * El código de error de una respuesta (el sobre de `platform/pkg/httpx` de
 * `services/drive` y Sytue ID, el `{"error":"…"}` del BFF o un `code` en la raíz), o "".
 * La regla es la de `codigoDeError`: aquí había una copia que tomaba el `error` de texto
 * antes que el `code` de la raíz, al revés que ella.
 */
export async function errorCode(res: Response): Promise<string> {
  try {
    return codigoDeError(await res.json()) ?? '';
  } catch {
    return '';
  }
}

/** Pide los metadatos de sesión + origen de Sytue ID al BFF de la app. */
export async function fetchPqVaultBootstrap(options: {
  basePath?: string | undefined;
  product: MatrixStorageProduct;
  actor: string;
  tenant?: string | undefined;
  signal?: AbortSignal | undefined;
  fetchImpl?: typeof fetch | undefined;
}): Promise<PqVaultBootstrap> {
  const f = options.fetchImpl ?? fetch;
  const base = normalizeBase(options.basePath);
  const response = await f(`${base}/api/pq-vault/bootstrap`, {
    method: 'GET',
    credentials: 'same-origin',
    ...(options.signal ? { signal: options.signal } : {}),
  });
  if (!response.ok)
    throw pqVaultUnavailable('bootstrap', response.status, await errorCode(response));
  const data = (await response.json()) as Record<string, unknown>;
  if (data.cifrado === 'desactivado') throw new PqVaultDisabledError();
  if (
    typeof data.actor !== 'string' ||
    typeof data.tenant !== 'string' ||
    data.actor !== options.actor ||
    (options.tenant !== undefined && data.tenant !== options.tenant) ||
    data.product !== options.product ||
    typeof data.id_origin !== 'string' ||
    data.encryption !== pqVaultProfile
  ) {
    throw new PqVaultError('identity');
  }
  return {
    actor: data.actor,
    tenant: data.tenant,
    product: options.product,
    id_origin: data.id_origin,
    encryption: pqVaultProfile,
    ...(typeof data.session_seal === 'string' ? { session_seal: data.session_seal } : {}),
  };
}
