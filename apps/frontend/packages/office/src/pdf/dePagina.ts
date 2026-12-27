/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que hay pintado en las páginas y se cambia sobre ellas, sus imágenes o sus textos: se
 * pide al motor lo de las páginas a la vista, se elige uno o varios y se guarda lo que se
 * les hace.
 *
 * El motor los nombra por su sitio en el contenido, que cambia al guardar: quien guarda dice
 * cuáles son los suyos entre los nuevos.
 */
import { useCallback, useEffect, useRef, useState } from 'preact/hooks';
import type { Contenido } from './api';

export interface DePagina {
  id: string;
  /** Desde cero. */
  pagina: number;
}

export interface RefEnPagina {
  /** Desde cero. */
  pagina: number;
  id: string;
}

export interface Elegidos {
  /** Desde cero. */
  pagina: number;
  ids: readonly string[];
  /** Solo si hay bloques elegidos de más de una página, en el orden en que se eligieron. */
  enPaginas?: readonly RefEnPagina[] | undefined;
}

interface Leidos<T> {
  del: Contenido | null;
  paginas: ReadonlyMap<number, readonly T[]>;
}

/** Cuántas páginas se piden de una vez alrededor de la que se mira. */
const ALREDEDOR = 2;

export function useDePagina<T extends DePagina>(p: {
  /** Con la herramienta puesta; sin ella no se pide nada. */
  activa: boolean;
  contenido: Contenido | null;
  paginaActual: number;
  /** Los de esas páginas («3-6»), en el orden en que se pintan. */
  leer: (paginas: string) => Promise<readonly T[]>;
  onNoLeido: () => void;
  aplicar: (cuerpo: Record<string, unknown>, mensaje: string) => Promise<boolean>;
}) {
  const { activa, contenido, paginaActual, leer, onNoLeido, aplicar } = p;
  const [leidos, setLeidos] = useState<Leidos<T>>({ del: null, paginas: new Map() });
  const [elegidos, setElegidos] = useState<Elegidos | null>(null);
  // Se ha soltado después de empezar a guardar: al volver a leer la página, no se reelige.
  const soltado = useRef(false);
  const elegir = useCallback((e: Elegidos | null) => {
    soltado.current = e === null;
    setElegidos(e);
  }, []);
  const actual = useRef({ contenido, activa });
  actual.current = { contenido, activa };
  // Lo leído, sin esperar a que se vuelva a pintar.
  const ultimos = useRef(leidos);
  // Lo que hay que elegir en una página cuando se lea la nueva, y a quién se avisa.
  const alLeer = useRef<{
    pagina: number;
    cuales: (suyos: readonly T[]) => readonly T[];
    listo: (elegidos: readonly T[]) => void;
  } | null>(null);
  const terminar = (cuales: readonly T[]) => {
    alLeer.current?.listo(cuales);
    alLeer.current = null;
  };

  useEffect(() => {
    if (activa) return;
    elegir(null);
    terminar([]);
  }, [activa, elegir]);

  const viejos = leidos.del !== contenido;
  useEffect(() => {
    // Lo de un XFA dinámico sale de su plantilla: no está en el PDF.
    if (!activa || !contenido || contenido.xfa === 'dinamico') return;
    const faltan: number[] = [];
    const hasta = Math.min(contenido.total, paginaActual + ALREDEDOR);
    for (let n = Math.max(1, paginaActual - 1); n <= hasta; n++)
      if (viejos || !leidos.paginas.has(n - 1)) faltan.push(n);
    if (faltan.length === 0) return;
    const guardarLeidos = (todos: readonly T[]) => {
      if (actual.current.contenido !== contenido) return; // de un documento que ya no es este
      const nuevos = new Map(viejos ? [] : leidos.paginas);
      for (const n of faltan)
        nuevos.set(
          n - 1,
          todos.filter((x) => x.pagina === n - 1),
        );
      const antes = ultimos.current;
      ultimos.current = {
        del: contenido,
        paginas: antes.del === contenido ? new Map([...antes.paginas, ...nuevos]) : nuevos,
      };
      setLeidos(ultimos.current);
      if (!viejos) return;
      const espera = alLeer.current;
      const suyos = espera && nuevos.get(espera.pagina);
      const cuales = suyos ? espera.cuales(suyos) : [];
      setElegidos(
        espera && cuales.length > 0 && !soltado.current
          ? { pagina: espera.pagina, ids: cuales.map((x) => x.id) }
          : null,
      );
      terminar(cuales);
    };
    // Al pasar páginas deprisa no se piden las de todas.
    const pedir = () =>
      void leer(`${faltan[0]}-${faltan.at(-1)}`)
        .then(guardarLeidos)
        .catch(() => {
          onNoLeido();
          guardarLeidos([]);
        });
    const reloj = setTimeout(pedir, viejos ? 0 : 150);
    return () => clearTimeout(reloj);
  }, [activa, leer, contenido, paginaActual, leidos, viejos, onNoLeido]);

  /**
   * Guarda un cambio y espera a volver a leer la página, para seguir donde se estaba: los que
   * dice `cuales` quedan elegidos. Nulo si no se ha guardado.
   */
  const guardar = useCallback(
    async (
      cuerpo: Record<string, unknown>,
      mensaje: string,
      pagina: number,
      cuales: (suyos: readonly T[]) => readonly T[],
    ): Promise<readonly T[] | null> => {
      soltado.current = false;
      if (!(await aplicar(cuerpo, mensaje))) return null;
      if (!actual.current.activa) return []; // no se vuelve a leer
      return new Promise((listo) => {
        alLeer.current = { pagina, cuales, listo };
      });
    },
    [aplicar],
  );

  /** Los de una página; sin definir, aún no se saben. */
  const de = useCallback((pagina: number) => leidos.paginas.get(pagina), [leidos]);
  /** Todos los leídos de todas las páginas cargadas. */
  const todas = useCallback(() => [...leidos.paginas.values()].flat(), [leidos]);
  /** Los de una página en el documento de ahora mismo, o nada si aún no se han vuelto a leer. */
  const alDia = useCallback(
    (pagina: number) =>
      ultimos.current.del === actual.current.contenido
        ? ultimos.current.paginas.get(pagina)
        : undefined,
    [],
  );

  return {
    de,
    todas,
    alDia,
    /** Los que se ven son los del documento de antes de guardar: no se tocan todavía. */
    viejos,
    elegidos,
    elegir,
    guardar,
  };
}
