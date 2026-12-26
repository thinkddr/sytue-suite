/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * UN RECURSO DE LA CUENTA (sesiones, dispositivos, contraseñas de aplicación…), leído una
 * vez y al día en todas las tarjetas que lo enseñan.
 *
 * La primera lectura es la compartida (`primeraLectura`). Releer va a la red, y lo que
 * llega se reparte a quien mire la misma ruta: sin eso, cerrar sesiones desde el asistente
 * «No he sido yo» dejaba la tarjeta de sesiones y la revisión de seguridad diciendo lo de
 * antes hasta recargar la página.
 */
import { useCallback, useEffect, useState } from 'preact/hooks';
import { sesionCaida } from '@sytue/auth';
import { primeraLectura } from './primeraLectura.js';

type Cuerpo = Record<string, unknown>;

const oyentes = new Map<string, Set<(cuerpo: Cuerpo) => void>>();

/** Reparte un cuerpo recién leído de `url` a las tarjetas que lo enseñan. */
export function publicar(url: string, cuerpo: unknown): void {
  for (const oye of oyentes.get(url) ?? []) oye(cuerpo as Cuerpo);
}

export interface Recurso<V> {
  /** Lo último que llegó; `null`, todavía nada. */
  valor: V | null;
  /** La última lectura falló. Lo que hubiera en `valor` sigue ahí. */
  error: boolean;
  /** …y fue porque la sesión se ha caído (D25). */
  sinSesion: boolean;
  /**
   * Relee de la red. Devuelve lo que ha llegado, o `null` si no ha llegado: es lo que mira
   * quien acaba de borrar algo para saber si de verdad se ha borrado.
   */
  releer: () => Promise<V | null>;
}

/** `campo`: la lista que interesa del cuerpo; si falta, es que no hay ninguno. */
export function useRecurso<V>(url: string, campo?: string): Recurso<V> {
  const [valor, setValor] = useState<V | null>(null);
  const [error, setError] = useState(false);
  const [sinSesion, setSinSesion] = useState(false);

  const extraer = useCallback(
    (cuerpo: Cuerpo): V => (campo ? (cuerpo[campo] ?? []) : cuerpo) as V,
    [campo],
  );

  const leer = useCallback(
    async (pedir: (u: string) => Promise<Response>): Promise<Cuerpo | null> => {
      setError(false);
      setSinSesion(false);
      try {
        const res = await pedir(url);
        if (!res.ok) {
          if (await sesionCaida(res)) setSinSesion(true);
          throw new Error(String(res.status));
        }
        return (await res.json()) as Cuerpo;
      } catch {
        setError(true);
        return null;
      }
    },
    [url],
  );

  const releer = useCallback(async (): Promise<V | null> => {
    const cuerpo = await leer((u) => fetch(u));
    if (!cuerpo) return null;
    publicar(url, cuerpo);
    return extraer(cuerpo);
  }, [url, leer, extraer]);

  useEffect(() => {
    let vivo = true;
    const oye = (cuerpo: Cuerpo): void => {
      setValor(() => extraer(cuerpo));
      setError(false);
    };
    const mios = oyentes.get(url) ?? new Set();
    oyentes.set(url, mios.add(oye));
    void leer(primeraLectura).then((cuerpo) => {
      if (vivo && cuerpo) setValor(() => extraer(cuerpo));
    });
    return () => {
      vivo = false;
      mios.delete(oye);
    };
  }, [url, leer, extraer]);

  return { valor, error, sinSesion, releer };
}
