/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Un informe abierto: su contenido, deshacer y rehacer, y su guardado. Se guarda solo, un
 * momento después del último cambio y de uno en uno, siempre sobre la versión que se leyó:
 * si otra persona ha guardado entretanto no se pisa nada, se pregunta.
 */
import { useCallback, useEffect, useRef, useState } from 'preact/hooks';
import { HttpError } from '@sytue/api-clients';
import type { BasesReport, BasesReportContent, BasesReportInfo } from '@sytue/api-clients/bases';
import {
  anotar,
  deshacer,
  nuevoHistorial,
  rehacer,
  sePuedeDeshacer,
  sePuedeRehacer,
  useAvisoAlSalir,
  useUltimo,
  type Historial,
} from '@sytue/ui';
import type { T } from '../i18n/index.js';
import { cliente, mensajeDeError } from '../lib/api.js';

/** Lo que se espera desde el último cambio para guardar. */
const REPOSO_MS = 1000;
/** Dos cambios del mismo sitio en menos de esto son uno solo al deshacer. */
const JUNTA_MS = 1500;

export type EstadoGuardado = 'guardado' | 'pendiente' | 'guardando' | 'error' | 'conflicto';

interface Abierto {
  nombre: string;
  contenido: BasesReportContent;
}

export interface InformeAbierto {
  abierto: Abierto | null;
  /** Por qué no se ha podido abrir. */
  error: string;
  estado: EstadoGuardado;
  /** Por qué no se ha podido guardar. */
  fallo: string;
  cambiar: (c: BasesReportContent, junta?: string) => void;
  renombrar: (nombre: string) => void;
  deshacer: () => void;
  rehacer: () => void;
  puedeDeshacer: boolean;
  puedeRehacer: boolean;
  /** Vuelve a leer lo guardado, si aquí no hay nada pendiente. */
  releer: () => void;
  reintentar: () => void;
  /** Tras un conflicto: quedarse con lo guardado o con lo de aquí. */
  resolver: (conLoMio: boolean) => void;
}

export function useInforme(baseId: string, informeId: string, t: T): InformeAbierto {
  const [abierto, setAbierto] = useState<Abierto | null>(null);
  const [historial, setHistorial] = useState<Historial<BasesReportContent>>(nuevoHistorial);
  const [error, setError] = useState('');
  const [estado, setEstado] = useState<EstadoGuardado>('guardado');
  const [fallo, setFallo] = useState('');
  const rev = useRef(0);
  const guardado = useRef<Abierto | null>(null);
  const enCurso = useRef(false);
  const ultimaJunta = useRef<{ junta: string; en: number } | null>(null);
  const actual = useUltimo(abierto);

  const poner = useCallback((r: BasesReport) => {
    const a = { nombre: r.name, contenido: r.content };
    rev.current = r.rev;
    guardado.current = a;
    setAbierto(a);
    setHistorial(nuevoHistorial());
    setEstado('guardado');
    setFallo('');
    setError('');
  }, []);

  const leer = useCallback(async () => {
    try {
      poner(await cliente().getReport(baseId, informeId));
    } catch (e) {
      setError(mensajeDeError(e, t));
    }
  }, [baseId, informeId, poner, t]);
  useEffect(() => {
    void leer();
  }, [leer]);

  const guardar = useCallback(async () => {
    if (enCurso.current || !guardado.current) return;
    enCurso.current = true;
    setEstado('guardando');
    try {
      // En bucle: lo que se cambie mientras viaja una versión sale en la siguiente.
      for (;;) {
        const a = actual.current;
        const antes: Abierto | null = guardado.current;
        if (!a || !antes || a === antes) break;
        const info: BasesReportInfo = await cliente().updateReport(baseId, informeId, {
          rev: rev.current,
          ...(a.nombre !== antes.nombre ? { name: a.nombre } : {}),
          ...(a.contenido !== antes.contenido ? { content: a.contenido } : {}),
        });
        rev.current = info.rev;
        guardado.current = a;
      }
      setFallo('');
      setEstado('guardado');
    } catch (e) {
      const conflicto = e instanceof HttpError && e.code === 'rev_conflict';
      setFallo(conflicto ? '' : mensajeDeError(e, t));
      setEstado(conflicto ? 'conflicto' : 'error');
    } finally {
      enCurso.current = false;
    }
  }, [actual, baseId, informeId, t]);

  useEffect(() => {
    if (estado !== 'pendiente') return;
    const reloj = setTimeout(() => void guardar(), REPOSO_MS);
    return () => clearTimeout(reloj);
  }, [estado, abierto, guardar]);
  useAvisoAlSalir(estado !== 'guardado');

  /** Pone algo nuevo y lo deja por guardar; tras un conflicto, primero hay que decidir. */
  const anotado = (a: Abierto): void => {
    setAbierto(a);
    setEstado((e) => (e === 'conflicto' ? e : 'pendiente'));
  };

  return {
    abierto,
    error,
    estado,
    fallo,
    cambiar: (contenido, junta) => {
      if (!abierto || contenido === abierto.contenido) return;
      const ahora = Date.now();
      const u = ultimaJunta.current;
      const seguido = junta !== undefined && u?.junta === junta && ahora - u.en < JUNTA_MS;
      ultimaJunta.current = junta === undefined ? null : { junta, en: ahora };
      if (!seguido) setHistorial((h) => anotar(h, abierto.contenido));
      anotado({ ...abierto, contenido });
    },
    renombrar: (nombre) => {
      if (abierto && nombre !== abierto.nombre) anotado({ ...abierto, nombre });
    },
    deshacer: () => {
      const r = abierto && deshacer(historial, abierto.contenido);
      if (!r) return;
      ultimaJunta.current = null;
      setHistorial(r.historial);
      anotado({ ...abierto, contenido: r.modelo });
    },
    rehacer: () => {
      const r = abierto && rehacer(historial, abierto.contenido);
      if (!r) return;
      ultimaJunta.current = null;
      setHistorial(r.historial);
      anotado({ ...abierto, contenido: r.modelo });
    },
    puedeDeshacer: sePuedeDeshacer(historial),
    puedeRehacer: sePuedeRehacer(historial),
    releer: () => {
      if (!enCurso.current && actual.current === guardado.current) void leer();
    },
    reintentar: () => setEstado('pendiente'),
    resolver: (conLoMio) => {
      if (!conLoMio) {
        void leer();
        return;
      }
      cliente()
        .getReport(baseId, informeId)
        .then((r) => {
          rev.current = r.rev;
          setEstado('pendiente');
        })
        .catch((e: unknown) => setFallo(mensajeDeError(e, t)));
    },
  };
}
