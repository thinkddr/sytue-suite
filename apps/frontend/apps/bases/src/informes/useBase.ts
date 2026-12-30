/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La base sobre la que se hacen los informes: su nombre, el rol de quien mira y sus tablas,
 * al día con lo que cambien los demás.
 */
import { useCallback, useEffect, useRef, useState } from 'preact/hooks';
import type { BasesBase, BasesTable } from '@sytue/api-clients/bases';
import { useUltimo } from '@sytue/ui';
import type { T } from '../i18n/index.js';
import { cliente, mensajeDeError } from '../lib/api.js';
import { ruta } from '../lib/rutas.js';
import { idAleatorio, seguir } from '../lib/tiemporeal.js';

/** Con alguien escribiendo sin parar, los gráficos se rehacen como mucho cada tanto. */
const CADENCIA_MS = 3000;

export interface BaseDeInformes {
  base: BasesBase | null;
  tablas: BasesTable[];
  error: string;
  /** Sube cuando cambian los datos: hay que volver a preguntar. */
  version: number;
}

export function useBase(
  baseId: string,
  t: T,
  /** Otra persona ha creado, cambiado o borrado un informe. */
  alCambiarInformes: () => void,
): BaseDeInformes {
  const [base, setBase] = useState<BasesBase | null>(null);
  const [tablas, setTablas] = useState<BasesTable[]>([]);
  const [error, setError] = useState('');
  const [version, setVersion] = useState(0);
  const avisar = useUltimo(alCambiarInformes);
  const reloj = useRef<ReturnType<typeof setTimeout> | null>(null);

  const cargar = useCallback(async () => {
    try {
      const [b, ts] = await Promise.all([cliente().getBase(baseId), cliente().listTables(baseId)]);
      setBase(b);
      setTablas(ts);
      setError('');
    } catch (e) {
      setError(mensajeDeError(e, t));
    }
  }, [baseId, t]);
  useEffect(() => {
    void cargar();
  }, [cargar]);

  useEffect(() => {
    let estructura = false;
    const luego = (tambienTablas: boolean): void => {
      estructura ||= tambienTablas;
      if (reloj.current !== null) return;
      reloj.current = setTimeout(() => {
        reloj.current = null;
        if (estructura) void cargar();
        estructura = false;
        setVersion((n) => n + 1);
      }, CADENCIA_MS);
    };
    const cerrar = seguir(ruta(`/api/bases/${baseId}/events`), idAleatorio(), {
      alAbrir: () => undefined,
      alCaer: () => undefined,
      alPresencia: () => undefined,
      alResincronizar: () => {
        luego(true);
        avisar.current();
      },
      alPerderAcceso: () => setError(t('rt.lostAccess')),
      alCambiar: (c) => {
        if (c.action.startsWith('report.')) avisar.current();
        else if (c.action.startsWith('record.')) luego(false);
        else if (/^(table|field)\.|^access$|^base\.update$/.test(c.action)) luego(true);
      },
    });
    return () => {
      cerrar();
      if (reloj.current !== null) clearTimeout(reloj.current);
      reloj.current = null;
    };
  }, [avisar, baseId, cargar, t]);

  return { base, tablas, error, version };
}
