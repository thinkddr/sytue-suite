/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se pide al desplegarlo y no al abrir la pantalla: cerrado, cargando, error (con
 * su status, que un 403 no se arregla reintentando) o los datos.
 */
import { useRef, useState } from 'preact/hooks';

/** El status de una respuesta que no vale; 0 = no ha habido respuesta. */
export class ErrorHttp extends Error {
  constructor(readonly status: number) {
    super(String(status));
  }
}

export const statusDe = (e: unknown): number => (e instanceof ErrorHttp ? e.status : 0);

/**
 * GET de JSON que falla también con `live: false`: sin Sytue ID, algunas rutas del BFF
 * contestan 200 con datos de ejemplo o vacíos, y «no hay» no es lo mismo que «no se sabe».
 */
export async function pedirJson<D>(url: string): Promise<D> {
  const res = await fetch(url, { headers: { accept: 'application/json' } });
  if (!res.ok) throw new ErrorHttp(res.status);
  const datos = (await res.json()) as D & { live?: boolean };
  if (datos.live === false) throw new ErrorHttp(502);
  return datos;
}

export type Carga<D> =
  | { estado: 'cerrado' }
  | { estado: 'cargando' }
  | { estado: 'error'; status: number }
  | { estado: 'ok'; datos: D };

export function useCarga<D, A extends unknown[]>(
  pedir: (...args: A) => Promise<D>,
): [Carga<D>, (...args: A) => Promise<void>] {
  const [carga, setCarga] = useState<Carga<D>>({ estado: 'cerrado' });
  // Con dos peticiones en vuelo manda la última, no la que vuelva más tarde.
  const turnoRef = useRef(0);
  const cargar = async (...args: A) => {
    const mio = ++turnoRef.current;
    setCarga({ estado: 'cargando' });
    const nueva = await pedir(...args).then(
      (datos): Carga<D> => ({ estado: 'ok', datos }),
      (e: unknown): Carga<D> => ({ estado: 'error', status: statusDe(e) }),
    );
    if (mio === turnoRef.current) setCarga(nueva);
  };
  return [carga, cargar];
}
