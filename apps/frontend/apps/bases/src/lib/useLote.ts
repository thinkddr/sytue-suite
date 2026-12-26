/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El trabajo de muchas filas en marcha (`lib/lote.ts`), para la isla: por dónde va, el
 * «Parar» y cómo se cuenta el resultado cuando algo no salió.
 */
import { useCallback, useRef, useState } from 'preact/hooks';
import type { T } from '../i18n/index.js';
import { mensajeDeError } from './api.js';
import { ejecutarLote, type AvanceLote, type ResultadoLote } from './lote.js';

export interface LoteEnMarcha {
  rotulo: string;
  avance: AvanceLote;
}

export function useLote(t: T): {
  lote: LoteEnMarcha | null;
  conLote: <C>(
    rotulo: string,
    cosas: readonly C[],
    hacer: (cosa: C) => Promise<void>,
  ) => Promise<ResultadoLote>;
  parar: () => void;
  /** Lo que hay que decir de un resultado, o null si todo salió. */
  balance: (r: ResultadoLote) => string | null;
} {
  const [lote, setLote] = useState<LoteEnMarcha | null>(null);
  const paradoRef = useRef(false);
  const conLote = useCallback(
    async <C>(
      rotulo: string,
      cosas: readonly C[],
      hacer: (cosa: C) => Promise<void>,
    ): Promise<ResultadoLote> => {
      paradoRef.current = false;
      // Con una sola no hay nada que contar ni que parar.
      if (cosas.length > 1)
        setLote({ rotulo, avance: { hechas: 0, fallidas: 0, total: cosas.length } });
      try {
        return await ejecutarLote(cosas, hacer, {
          alAvanzar: (avance) => setLote((l) => l && { ...l, avance }),
          parado: () => paradoRef.current,
        });
      } finally {
        setLote(null);
      }
    },
    [],
  );
  const parar = useCallback(() => {
    paradoRef.current = true;
  }, []);
  const balance = useCallback(
    (r: ResultadoLote): string | null => {
      const faltan = r.total - r.hechas - r.fallidas;
      if (r.fallidas === 0 && faltan === 0) return null;
      const porque = r.error ? mensajeDeError(r.error, t) : '';
      // De una sola cosa basta el porqué.
      if (r.total === 1) return porque;
      const cuenta = t('batch.result', { done: r.hechas, failed: r.fallidas, left: faltan });
      return porque ? `${cuenta} ${porque}` : cuenta;
    },
    [t],
  );
  return { lote, conLote, parar, balance };
}
