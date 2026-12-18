/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cuándo lo que contesta Sytue ID se arregla volviendo a entrar.
 *
 * Lo que cambia con qué se entra en la cuenta, o da una credencial nueva, pide
 * haberse identificado hace poco, y cada cosa lo dice con su código:
 * `passkey_reauth` al añadir o quitar una passkey, `mfa_reauth` al activar el
 * segundo factor o sacar códigos de recuperación, y `app_password_reauth` al crear
 * una contraseña de aplicación (también la del perfil de Apple), que entra en el
 * correo sin segundo factor. Para la interfaz son lo mismo: no es «no se ha
 * podido», es «vuelve a entrar» con un botón (`login(..., { reauth: true })`).
 * Repetir la acción sin entrar otra vez daría lo mismo.
 *
 * Vive aquí y no en Mi cuenta porque lo leen dos apps —Mi cuenta y el «Conectar tus
 * dispositivos» del portal, en el navegador y en su BFF—: una lista por app es la
 * que se queda sin el código nuevo cuando Sytue ID añade otro.
 */
import { cuerpoDeError } from '@sytue/api-clients';

/** Los códigos de error de Sytue ID que se arreglan volviendo a entrar. */
export const PIDEN_VOLVER_A_ENTRAR: ReadonlySet<string> = new Set([
  'passkey_reauth',
  'mfa_reauth',
  'app_password_reauth',
]);

/**
 * Si Sytue ID ha rechazado la petición porque la identificación es vieja (403 con
 * uno de los códigos de arriba). Lee una copia: quien llama puede seguir leyendo el
 * cuerpo para enseñar otro motivo.
 */
export async function pideVolverAEntrar(res: Response): Promise<boolean> {
  if (res.status !== 403) return false;
  try {
    const cuerpo = (await res.clone().json()) as { error?: { code?: unknown } };
    const codigo = cuerpo.error?.code;
    return typeof codigo === 'string' && PIDEN_VOLVER_A_ENTRAR.has(codigo);
  } catch {
    return false;
  }
}

/**
 * El código con el que un BFF de la suite contesta 401 cuando no hay sesión.
 *
 * En los paquetes compartidos viaja de una forma: `respuestaSinSesion`
 * (`@sytue/auth/server`) lo pone en el sobre de httpx, `{ error: { code } }`, y
 * `sin-sesion-unica.test.ts` para a quien vuelva a escribirlo a mano. Las rutas propias de
 * varias apps (Rooms, Mail, Drive, la consola…) todavía contestan
 * `{ error: 'unauthenticated' }`, con el código como texto en la raíz, que `cuerpoDeError`
 * no lee como código. `sesionCaida` reconoce las dos: la segunda, como un 401 sin código,
 * que también es una sesión caída. Para leer el código de cualquiera de las dos en un
 * cuerpo ya leído está `codigoDeError` (`@sytue/api-clients`).
 */
export const SIN_SESION = 'unauthenticated';

/**
 * Los códigos de un 401 que dicen que la sesión ya no vale: el del BFF sin sesión,
 * el de Sytue ID a un token caducado o revocado (`unauthorized`, su genérico) y el
 * vacío de un 401 sin cuerpo. Lo tecleado que no vale lleva su propio código
 * (`wrong_password`, `mfa_not_verified`) y no entra aquí: un 401 con otro código no
 * es una sesión caída, y tampoco se adivina qué es.
 */
const CODIGOS_SIN_SESION: ReadonlySet<string> = new Set([SIN_SESION, 'unauthorized', '']);

/**
 * Si un `status` y un `code` ya leídos son una sesión caída, que se arregla volviendo
 * a entrar (`login(...)`) y no reescribiendo nada. Para quien ya ha leído el cuerpo.
 */
export function esSesionCaida(status: number, code: string | undefined): boolean {
  return status === 401 && CODIGOS_SIN_SESION.has(code ?? '');
}

/**
 * `esSesionCaida` leyendo el código de la respuesta con `cuerpoDeError` (el del sobre
 * de httpx o el `code` de la raíz), la misma lectura que usa la web para traducirlo.
 * Lee una copia, como `pideVolverAEntrar`.
 */
export async function sesionCaida(res: Response): Promise<boolean> {
  if (res.status !== 401) return false;
  const cuerpo = await res
    .clone()
    .text()
    .catch(() => '');
  return esSesionCaida(res.status, cuerpoDeError(cuerpo).code);
}
