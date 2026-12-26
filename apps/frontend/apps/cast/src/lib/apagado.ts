/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El temporizador de apagado: parar el vídeo a una hora, o al acabar. Va en
 * `sessionStorage` porque pasar al siguiente de «Ver después» es otra página: sin él, los
 * 30 minutos se perderían en el primer cambio. Es de esta pestaña y acaba con ella.
 */
export const MINUTOS = [15, 30, 60] as const;

export type Apagado = 'final' | { minutos: number; hasta: number };

const CLAVE = 'sytue.cast.apagado';

export function guardarApagado(a: Apagado | null): void {
  try {
    // «Al acabar» es de este vídeo: no pasa al siguiente.
    if (a === null || a === 'final') sessionStorage.removeItem(CLAVE);
    else sessionStorage.setItem(CLAVE, JSON.stringify(a));
  } catch {
    // Sin almacén, el temporizador dura lo que la página.
  }
}

/** El que venía de la página anterior, si no ha vencido. */
export function leerApagado(ahora: number): Apagado | null {
  try {
    const a = JSON.parse(sessionStorage.getItem(CLAVE) ?? 'null') as Partial<
      Exclude<Apagado, 'final'>
    > | null;
    if (typeof a?.hasta !== 'number' || typeof a.minutos !== 'number' || a.hasta <= ahora) {
      return null;
    }
    return { minutos: a.minutos, hasta: a.hasta };
  } catch {
    return null;
  }
}
