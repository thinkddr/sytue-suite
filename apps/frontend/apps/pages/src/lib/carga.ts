/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { useCallback, useEffect, useRef, useState } from 'preact/hooks';
import { leerFallo, type FalloApi } from './ficha.js';
import { ruta } from './rutas.js';

/** Carga un GET con sus tres estados y el motivo del fallo; `cargar(true)` refresca sin parpadear. */
export function useCarga<D>(url: string, leer: (json: unknown) => D | null) {
  const [estado, setEstado] = useState<'cargando' | 'ok' | 'error'>('cargando');
  const [datos, setDatos] = useState<D | null>(null);
  const [fallo, setFallo] = useState<FalloApi | null>(null);
  // Al cambiar deprisa de periodo, una respuesta lenta no puede pisar a la última pedida.
  const ultimaRef = useRef(0);

  const cargar = useCallback(
    async (silencioso = false) => {
      const esta = ++ultimaRef.current;
      if (!silencioso) setEstado('cargando');
      const fallar = (f: FalloApi) => {
        if (esta !== ultimaRef.current) return;
        setFallo(f);
        setEstado('error');
      };
      try {
        const res = await fetch(ruta(url));
        if (!res.ok) return fallar(await leerFallo(res));
        const leido = leer((await res.json()) as unknown);
        if (leido === null) return fallar({ status: res.status, code: '' });
        if (esta !== ultimaRef.current) return;
        setDatos(leido);
        setEstado('ok');
      } catch {
        fallar({ status: 0, code: '' });
      }
    },
    // Las lectoras del módulo conservan su referencia entre renders.
    [url, leer],
  );

  useEffect(() => {
    void cargar();
  }, [cargar]);

  return { estado, datos, fallo, cargar };
}
