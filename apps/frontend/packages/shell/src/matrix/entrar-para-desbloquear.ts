/* SPDX-License-Identifier: Apache-2.0 */
/**
 * «Entrar para desbloquear»: a Sytue ID a por la clave de desbloqueo y de vuelta.
 *
 * La usan las dos puertas del cifrado: la de la bóveda (PqVaultGate) y la de Matrix
 * de Rooms (MatrixDeviceGate). La segunda llevaba su propia copia en la custodia de
 * Matrix (`signInURL`, en @sytue/offline), escrita a mano con `URLSearchParams`
 * porque @sytue/offline no puede importar @sytue/auth (es su dependencia). Ahora la
 * custodia solo dice su `base`, y la URL la arma aquí `rutaDeLogin`, como todas.
 */
import { rutaDeLogin } from '@sytue/auth/client';
import { bridgeHandoffKey } from '@sytue/offline/matrix/unlock-bridge';

/** La ruta base de la app sin barras al final (`''` si se sirve en la raíz). */
export function normalizeBase(value: string | undefined): string {
  if (!value || value === '/') return '';
  // Sin regex: `/\/+$/` es cuadrático con muchas barras seguidas.
  let end = value.length;
  while (end > 0 && value.charCodeAt(end - 1) === 47) end--;
  return value.slice(0, end);
}

/**
 * A Sytue ID a por la clave de desbloqueo, con la clave del puente de esta app, y de
 * vuelta a `returnTo`. Con `reauth`, identificándose otra vez aunque haya sesión
 * (`max_age=0`): lo pide Sytue ID cuando la que hay no basta, y sin ello el relevo
 * entrega el código con la sesión de antes y vuelve el 403. Con `legado`, los
 * envoltorios viejos de la custodia de Matrix (ADR 0082) que Sytue ID vuelve a
 * cerrar. La URL es la de `login` (rutaDeLogin): nadie la escribe a mano.
 */
export function buildSignInUrl(
  basePath: string | undefined,
  returnTo: string,
  opciones: { reauth?: boolean; legado?: string } = {},
): string {
  return (
    normalizeBase(basePath) +
    rutaDeLogin(returnTo, {
      desbloquear: true,
      clavePuente: bridgeHandoffKey(),
      reauth: opciones.reauth ?? false,
      legado: opciones.legado,
    })
  );
}
