/* SPDX-License-Identifier: Apache-2.0 */
/**
 * Ir solo a iniciar sesión, sin entrar en bucle. Lo usan la puerta de la bóveda
 * (PqVaultGate) y la de Matrix de Rooms (MatrixDeviceGate): `product` separa la cuenta
 * de cada una en esta pestaña.
 */

// La vuelta automática a Sytue ID (`autoSignIn`) se hace una vez por pestaña y
// producto en este rato: si a la vuelta la bóveda sigue sin abrir, ir otra vez sería
// un bucle, y la persona ve el botón y lo que pasa.
const AUTO_SIGN_IN_WINDOW = 3 * 60 * 1000;
// La persona eligió «Seguir sin desbloquear» en Sytue ID (`takeUnlockSkip`): en esta
// pestaña y este producto no se vuelve sola hasta que pulse el botón. La ventana de
// arriba no bastaba: el alta de una passkey o leer el aviso pasan de tres minutos, y
// la vuelta automática llevaba a otro inicio de sesión y al mismo aviso, en bucle.
const AUTO_SIGN_IN_HELD = 'held';
function autoSignInKey(product: string): string {
  return `sytue.vault-auto-signin.${product}`;
}
export function takeAutoSignIn(product: string, now: number): boolean {
  try {
    const raw = sessionStorage.getItem(autoSignInKey(product));
    if (raw === AUTO_SIGN_IN_HELD) return false;
    const at = raw ? Number(raw) : NaN;
    if (Number.isFinite(at) && now >= at && now - at < AUTO_SIGN_IN_WINDOW) return false;
    sessionStorage.setItem(autoSignInKey(product), String(now));
    return true;
  } catch {
    // Sin almacenamiento no hay cómo evitar el bucle: mejor el botón.
    return false;
  }
}
export function holdAutoSignIn(product: string): void {
  try {
    sessionStorage.setItem(autoSignInKey(product), AUTO_SIGN_IN_HELD);
  } catch {
    // Sin almacenamiento, takeAutoSignIn ya no va sola.
  }
}
/**
 * Un viaje a Sytue ID que pide la persona (el botón, «Vaciar»): levanta la espera de
 * «Seguir sin desbloquear» y cuenta como el viaje de esta ventana, para que la vuelta
 * no se vaya sola enseguida otra vez.
 */
export function rememberAutoSignIn(product: string, now: number): void {
  try {
    sessionStorage.setItem(autoSignInKey(product), String(now));
  } catch {
    // Nada que recordar.
  }
}
export function forgetAutoSignIn(product: string): void {
  try {
    sessionStorage.removeItem(autoSignInKey(product));
  } catch {
    // Nada que olvidar.
  }
}
