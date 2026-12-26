/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cómo mira cada persona su galería en ESTE navegador: el tamaño de las fotos, por qué se
 * agrupan y cómo va el pase. Son preferencias de pantalla, no datos: van a `localStorage`,
 * por persona. Fyne guarda la misma forma en su almacén por persona
 * (`apps/fyne/apps/photos/vista.go`), con los mismos casos en `testdata/galeria.json`.
 */
import { useCallback, useLayoutEffect, useState } from 'preact/hooks';

export const TAMANYOS = ['s', 'm', 'l'] as const;
export type Tamanyo = (typeof TAMANYOS)[number];
export const AGRUPACIONES = ['dia', 'mes', 'anyo'] as const;
export type Agrupacion = (typeof AGRUPACIONES)[number];
/** Los segundos por foto que ofrece el pase. */
export const SEGUNDOS_PASE = [2, 4, 7, 10, 20] as const;

export interface Pase {
  segundos: number;
  aleatorio: boolean;
  /** Al llegar al final, vuelve a empezar. */
  bucle: boolean;
  completa: boolean;
}

export interface Vista {
  tamanyo: Tamanyo;
  agrupar: Agrupacion;
  pase: Pase;
}

/** Lo de siempre: filas medianas, por mes y 4 segundos por foto hasta la última. */
export const VISTA: Vista = {
  tamanyo: 'm',
  agrupar: 'mes',
  pase: { segundos: 4, aleatorio: false, bucle: false, completa: false },
};

/** Cuánto crece o mengua la fila en cada tamaño (`--fila-escala` en styles/app.css). */
export const ESCALA: Record<Tamanyo, number> = { s: 0.65, m: 1, l: 1.6 };

/** Lo guardado, saneado: lo que falta o no vale es lo de siempre. */
export function leerVista(guardada: string | null): Vista {
  let v: Partial<Record<keyof Vista, unknown>> | null;
  try {
    v = JSON.parse(guardada ?? '{}') as typeof v;
  } catch {
    return VISTA;
  }
  const p = (v?.pase ?? {}) as Partial<Record<keyof Pase, unknown>>;
  return {
    tamanyo: TAMANYOS.find((x) => x === v?.tamanyo) ?? VISTA.tamanyo,
    agrupar: AGRUPACIONES.find((x) => x === v?.agrupar) ?? VISTA.agrupar,
    pase: {
      segundos: SEGUNDOS_PASE.find((x) => x === p.segundos) ?? VISTA.pase.segundos,
      aleatorio: p.aleatorio === true,
      bucle: p.bucle === true,
      completa: p.completa === true,
    },
  };
}

const clave = (persona: string) => `sytue.fotos.vista.${persona}`;

export function vistaGuardada(persona: string): Vista {
  try {
    return leerVista(localStorage.getItem(clave(persona)));
  } catch {
    return VISTA; // sin almacenamiento (o en el servidor)
  }
}

export function guardarVista(persona: string, v: Vista): void {
  try {
    localStorage.setItem(clave(persona), JSON.stringify(v));
  } catch {
    // Un navegador sin almacenamiento la aplica igual; solo no la recuerda.
  }
}

/**
 * La vista de la persona y cómo cambiarla. Al cambiar se relee lo guardado y se toca solo
 * lo suyo: la galería y el visor la guardan los dos, y uno no puede pisar lo del otro.
 */
export function useVista(persona: string): {
  vista: Vista;
  cambiar: (parte: Partial<Vista>) => void;
} {
  const [vista, setVista] = useState(VISTA);
  // Tras montar y no al crear el estado: en el servidor no hay `localStorage`, y lo que
  // se pinta la primera vez tiene que ser lo mismo en los dos sitios.
  useLayoutEffect(() => setVista(vistaGuardada(persona)), [persona]);
  const cambiar = useCallback(
    (parte: Partial<Vista>) => {
      const v = { ...vistaGuardada(persona), ...parte };
      guardarVista(persona, v);
      setVista((antes) => ({ ...antes, ...parte }));
    },
    [persona],
  );
  return { vista, cambiar };
}
