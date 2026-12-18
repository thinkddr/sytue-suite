/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Qué decir cuando Sytue ID no deja cambiar el @usuario, el móvil (me_cuenta.go) o el
 * correo de recuperación (me_recovery.go): cada negativa viaja con su código, y aquí se
 * convierte en la clave del aviso de la tarjeta «Acceso y recuperación». Lo que no se
 * reconoce es «no se ha podido».
 *
 * Un 401 no es siempre la contraseña (D25). Sytue ID contesta 401 a la que no vale,
 * con `wrong_password`, pero también a un token que ya no vale (`unauthorized`), y el
 * BFF a quien no tiene sesión (`unauthenticated`). Antes cualquier 401 era «la
 * contraseña no es correcta», y quien solo tenía la sesión caducada la reescribía hasta
 * el 429. Ahora la contraseña es solo `wrong_password`; la sesión caída es `sesion`, y
 * la decide `esSesionCaida` de @sytue/auth, la misma que leen las demás tarjetas.
 *
 * Los mapas se exportan para `codigosDeSytueId.test.ts`, que los compara con los
 * códigos que de verdad manda Sytue ID: uno que el servicio deje de mandar, o uno nuevo
 * sin aviso aquí, lo para.
 */
import { esSesionCaida } from '@sytue/auth';

/** Lo que vale para las tres: la contraseña, la sesión caída y el «no se ha podido». */
type FalloComun = 'wrong_password' | 'sesion' | 'invalid' | 'failed';

export type FalloUsuario = FalloComun | 'taken' | 'recent' | 'is_address';

export type FalloMovil =
  | FalloComun
  | 'same'
  | 'wait'
  | 'limit'
  | 'code_wrong'
  | 'code_expired'
  | 'has_account'
  | 'unavailable';

export type FalloCorreo = FalloComun;

/** El código de cada negativa al cambiar el @usuario. */
export const FALLOS_USUARIO: Readonly<Record<string, FalloUsuario>> = {
  wrong_password: 'wrong_password',
  username_invalid: 'invalid',
  username_taken: 'taken',
  username_recent: 'recent',
  username_is_address: 'is_address',
};

/** El código de cada negativa al pedir o confirmar el móvil. */
export const FALLOS_MOVIL: Readonly<Record<string, FalloMovil>> = {
  wrong_password: 'wrong_password',
  phone_invalid: 'invalid',
  phone_same: 'same',
  code_wait: 'wait',
  sms_limit: 'limit',
  code_wrong: 'code_wrong',
  code_expired: 'code_expired',
  phone_has_account: 'has_account',
  sms_unavailable: 'unavailable',
  // El SMS que no ha salido: lo que se puede hacer es lo mismo, probar más tarde.
  sms_failed: 'unavailable',
};

/** El código de cada negativa al poner o quitar el correo de recuperación. */
export const FALLOS_CORREO: Readonly<Record<string, FalloCorreo>> = {
  wrong_password: 'wrong_password',
};

/** El código del error de Sytue ID (`{ error: { code } }`), o "" si no lo hay. */
export async function leerCodigo(res: Response | null | undefined): Promise<string> {
  if (!res) return '';
  try {
    const b = (await res.json()) as { error?: { code?: unknown } };
    return typeof b.error?.code === 'string' ? b.error.code : '';
  } catch {
    return '';
  }
}

/**
 * La negativa de `code` en `fallos`, sin mirar el prototipo (un código `toString` no
 * es un aviso). Sin código conocido, un 400 es lo escrito que no vale y lo demás, «no
 * se ha podido».
 */
function fallo<F extends string>(
  fallos: Readonly<Record<string, F>>,
  status: number,
  code: string,
): F | FalloComun {
  if (esSesionCaida(status, code)) return 'sesion';
  if (Object.hasOwn(fallos, code)) return fallos[code] as F;
  return status === 400 ? 'invalid' : 'failed';
}

export function falloDeUsuario(status: number, code: string): FalloUsuario {
  return fallo(FALLOS_USUARIO, status, code);
}

export function falloDeMovil(status: number, code: string): FalloMovil {
  return fallo(FALLOS_MOVIL, status, code);
}

export function falloDeCorreo(status: number, code: string): FalloCorreo {
  return fallo(FALLOS_CORREO, status, code);
}
