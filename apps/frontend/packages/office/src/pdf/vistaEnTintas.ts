/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que comparten el panel «Imprenta» y las hojas mientras se ven como saldrán impresas. Va aparte
 * del estado de `PdfApp`: el punto bajo el puntero cambia a cada paso, y no se repinta por él.
 */
import { useLayoutEffect, useReducer, useRef } from 'preact/hooks';
import { useUltimo } from '@sytue/ui';
import type { PaginaEnTintas } from './tintas';

/** Un sitio de una página, en partes de su ancho y de su alto desde arriba a la izquierda. */
export interface PuntoDePagina {
  pagina: number;
  x: number;
  y: number;
}

export interface EstadoDeTintas {
  puesta: boolean;
  /** Separa una página a tantos píxeles por punto. Es otra cada vez que hay que volver a pedirlas. */
  pedir: ((pagina: number, escala: number) => Promise<PaginaEnTintas>) | null;
  /** El nombre del papel, para decir que se está viendo así. */
  papel: string;
  /** Las que no se ven, por su nombre: valen en todas las páginas. */
  quitadas: ReadonlySet<string>;
  marcar: boolean;
  /** Desde cuánta tinta se marca; sin él, la que aguanta el papel. */
  tope: number | undefined;
  /** Las hojas que se están viendo. Con la vista dividida, dos pueden ser de la misma página. */
  hojas: ReadonlyMap<object, HojaSeparada>;
  bajo: PuntoDePagina | null;
  /** El que se deja puesto al pulsar, y se mueve con las flechas. */
  fijo: PuntoDePagina | null;
}

export interface HojaSeparada {
  pagina: number;
  tintas?: PaginaEnTintas | undefined;
  fallo?: unknown;
}

export const SIN_TINTAS: EstadoDeTintas = {
  puesta: false,
  pedir: null,
  papel: '',
  quitadas: new Set(),
  marcar: false,
  tope: undefined,
  hojas: new Map(),
  bajo: null,
  fijo: null,
};

export type TintasALaVista = ReturnType<typeof crearTintas>;

export function crearTintas() {
  let estado = SIN_TINTAS;
  const oyentes = new Set<() => void>();
  const poner = (cambio: Partial<EstadoDeTintas>) => {
    estado = { ...estado, ...cambio };
    for (const avisar of oyentes) avisar();
  };
  return {
    leer: () => estado,
    poner,
    oir: (avisar: () => void) => {
      oyentes.add(avisar);
      return () => void oyentes.delete(avisar);
    },
    /** Lo que hay de la hoja de `quien`; sin nada, ya no se ve. */
    ponerHoja: (quien: object, hoja: HojaSeparada | null) => {
      const hojas = new Map(estado.hojas);
      if (hoja) hojas.set(quien, hoja);
      else hojas.delete(quien);
      poner({ hojas });
    },
  };
}

/** Una parte del estado, y a repintar solo cuando cambie esa. */
export function useTintas<T>(tintas: TintasALaVista, mira: (e: EstadoDeTintas) => T): T {
  const [, repintar] = useReducer((n: number) => n + 1, 0);
  const visto = mira(tintas.leer());
  const ultimo = useRef(visto);
  ultimo.current = visto;
  const conMira = useUltimo(mira);
  useLayoutEffect(() => {
    const comprobar = () => {
      if (!Object.is(conMira.current(tintas.leer()), ultimo.current)) repintar(0);
    };
    comprobar();
    return tintas.oir(comprobar);
  }, [tintas, conMira]);
  return visto;
}

/** Lo separado de una página, o su fallo; nada, mientras llega. */
export function hojaDe(e: EstadoDeTintas, pagina: number): HojaSeparada | undefined {
  const suyas = [...e.hojas.values()].filter((h) => h.pagina === pagina);
  return suyas.find((h) => h.tintas) ?? suyas[0];
}
