/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los datos de los objetos de una página. Se pregunta de una vez por todo lo que ha
 * cambiado y solo por eso: mover un objeto o cambiarle el título no vuelve a preguntar
 * nada, y volver a un filtro de antes enseña lo que ya se tenía.
 */
import { useEffect, useMemo, useRef, useState } from 'preact/hooks';
import type { BasesQuery, BasesQueryResult } from '@sytue/api-clients/bases';
import type { T } from '../i18n/index.js';
import { cliente, mensajeDeError } from '../lib/api.js';
import { hoyLocal } from '../lib/lectura.js';
import { claveDePregunta } from './preguntas.js';

/** Lo que se espera antes de preguntar: quien marca tres casillas seguidas quiere una respuesta. */
const ESPERA_MS = 120;
/** Cuántas respuestas de antes se guardan. */
const MAX_GUARDADAS = 200;

export interface DatosDePagina {
  /** La última respuesta de cada objeto, por su id. */
  respuestas: Readonly<Record<string, BasesQueryResult>>;
  /** Los objetos que esperan datos nuevos. */
  cargando: ReadonlySet<string>;
  /** Por qué no se han podido pedir los últimos. */
  fallo: string;
}

/**
 * @param version Sube cuando los datos han cambiado en el servicio: se pregunta todo otra vez.
 */
export function useDatos(
  baseId: string,
  preguntas: readonly BasesQuery[],
  version: number,
  t: T,
): DatosDePagina {
  const [respuestas, setRespuestas] = useState<Record<string, BasesQueryResult>>({});
  const [hechas, setHechas] = useState<Record<string, string>>({});
  const [fallo, setFallo] = useState('');
  const guardadas = useRef(new Map<string, BasesQueryResult>());
  const claves = useMemo(
    () => Object.fromEntries(preguntas.map((q) => [q.id, `${version}|${claveDePregunta(q)}`])),
    [preguntas, version],
  );
  const firma = JSON.stringify(claves);

  useEffect(() => {
    let vivo = true;
    const faltan: BasesQuery[] = [];
    const yaEstan: Record<string, BasesQueryResult> = {};
    for (const q of preguntas) {
      const r = guardadas.current.get(claves[q.id]!);
      if (r) yaEstan[q.id] = r;
      else faltan.push(q);
    }
    const poner = (rs: Record<string, BasesQueryResult>): void => {
      setRespuestas((antes) => ({ ...antes, ...rs }));
      setHechas((antes) => ({
        ...antes,
        ...Object.fromEntries(Object.keys(rs).map((id) => [id, claves[id]!])),
      }));
    };
    if (Object.keys(yaEstan).length > 0) poner(yaEstan);
    if (faltan.length === 0) {
      setFallo('');
      return;
    }
    const preguntar = async (): Promise<void> => {
      try {
        const rs = await cliente().query(baseId, faltan, hoyLocal());
        for (const r of rs) {
          const clave = claves[r.id];
          if (!clave) continue;
          if (guardadas.current.size >= MAX_GUARDADAS) {
            const primera = guardadas.current.keys().next().value;
            if (primera !== undefined) guardadas.current.delete(primera);
          }
          guardadas.current.set(clave, r);
        }
        if (!vivo) return;
        setFallo('');
        poner(Object.fromEntries(rs.map((r) => [r.id, r])));
      } catch (e) {
        if (vivo) setFallo(mensajeDeError(e, t));
      }
    };
    const reloj = setTimeout(() => void preguntar(), ESPERA_MS);
    return () => {
      vivo = false;
      clearTimeout(reloj);
    };
    // oxlint-disable-next-line react/exhaustive-deps -- `firma` resume `claves` y `preguntas`: con ellas, cada pintada volvería a preguntar
  }, [baseId, firma, t]);

  const cargando = useMemo(
    () =>
      new Set(
        fallo ? [] : Object.entries(claves).flatMap(([id, k]) => (hechas[id] === k ? [] : [id])),
      ),
    [claves, hechas, fallo],
  );
  return { respuestas, cargando, fallo };
}
