/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Qué hacer cuando un fichero de una subida falla. Un fichero que no se deja leer no puede
 * dejar sin subir los otros quinientos; sin red o sin sitio, en cambio, seguir es repetir el
 * mismo fallo quinientas veces.
 */
import { HttpError } from '@sytue/api-clients';
import { PqVaultError } from '@sytue/offline/vault';

/** Por qué espera lo que no se subió: la franja lo dice, y «Reintentar» lo repite. */
export type MotivoEspera = 'fusion' | 'red' | 'sitio' | 'fallo';

/** El estado HTTP con que contestó el servicio, venga del trozo cifrado o del registro. */
function estadoDe(error: unknown): number | undefined {
  if (error instanceof HttpError) return error.status;
  const check = error instanceof Error && 'check' in error ? error.check : undefined;
  const estado = /_([1-5]\d\d)(?:_|$)/.exec(typeof check === 'string' ? check : '')?.[1];
  return estado === undefined ? undefined : Number(estado);
}

/** `sitio`: no cabe. `red`: el servicio no contesta. Lo demás es cosa de ese fichero. */
export function motivoDeFallo(error: unknown): Exclude<MotivoEspera, 'fusion'> {
  const estado = estadoDe(error);
  if (estado === 507) return 'sitio';
  if (estado === undefined)
    // `fetch` sin red lanza un TypeError; la bóveda, `unavailable` sin estado.
    return error instanceof TypeError ||
      (error instanceof PqVaultError && error.reason === 'unavailable') ||
      (error instanceof DOMException && ['NetworkError', 'TimeoutError'].includes(error.name))
      ? 'red'
      : 'fallo';
  return estado === 408 || estado === 429 || estado >= 500 ? 'red' : 'fallo';
}

/** Con miles de ficheros, los primeros nombres y cuántos más; nunca la lista entera. */
export function primerosNombres(
  nombres: readonly string[],
  yMas: (cuantos: number) => string,
  tope = 5,
): string {
  const queda = nombres.length - tope;
  return (queda > 0 ? [...nombres.slice(0, tope), yMas(queda)] : nombres).join(', ');
}
