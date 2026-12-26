/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cómo se llama cada página cuando el documento lo dice (/PageLabels): la tercera de un libro
 * puede ser la «iii», que es lo que lleva impreso y lo que se cita. Los rótulos los calcula el
 * motor (`pdfrotulos.go`); aquí se enseñan y se buscan. Fyne: `rotulos.go`.
 */
import { createContext } from 'preact';
import { useContext } from 'preact/hooks';

export type EstiloDeRotulo = 'D' | 'r' | 'R' | 'a' | 'A' | '';

export interface TramoDeRotulos {
  /** La página donde empieza, contada desde 1. */
  desde: number;
  /** 1, 2, 3; i, ii, iii; A, B, C…; o vacío, solo el prefijo. */
  estilo: EstiloDeRotulo;
  prefijo: string;
  /** El número de su primera página. */
  primero: number;
}

export interface Rotulos {
  tramos: TramoDeRotulos[];
  /** El de cada página, por su orden. */
  paginas: string[];
}

/** Los de cada página, o `null` si no dicen más que su número. */
export const rotulosQueDicen = (r: Rotulos | null | undefined): readonly string[] | null =>
  r?.paginas.some((x, i) => x !== String(i + 1)) ? r.paginas : null;

/** «iii (3)», o «3» si no se llama de otra forma. */
export function rotuloConNumero(rotulos: readonly string[] | null, n: number): string {
  const suyo = rotulos?.[n - 1]?.trim();
  return suyo && suyo !== String(n) ? `${suyo} (${n})` : String(n);
}

/** La primera que se llama así; si ninguna, sin mirar las mayúsculas. */
export function paginaQueSeLlama(nombre: string, rotulos: readonly string[] | null): number | null {
  const v = nombre.trim();
  if (v === '' || rotulos === null) return null;
  const llana = (x: string) => x.trim().toLowerCase();
  const igual = rotulos.findIndex((x) => x.trim() === v);
  const n = igual >= 0 ? igual : rotulos.findIndex((x) => llana(x) === llana(v));
  return n >= 0 ? n + 1 : null;
}

/**
 * La página que alguien ha escrito: primero la que se llama así, que es lo que va a teclear
 * quien viene de un índice impreso; si ninguna, la que hace ese número («3», «(3)» o «iii (3)»).
 * `null` si no es ninguna de las dos cosas.
 */
export function paginaEscrita(escrito: string, rotulos: readonly string[] | null): number | null {
  const v = escrito.trim();
  if (v === '') return null;
  const suya = paginaQueSeLlama(v, rotulos);
  if (suya !== null) return suya;
  const n = Number(/\((\d+)\)$/.exec(v)?.[1] ?? v);
  return Number.isFinite(n) ? Math.trunc(n) : null;
}

export const RotulosContext = createContext<readonly string[] | null>(null);

/** Cómo se llama una página del documento abierto, por su orden. */
export function useNombreDePagina(): (n: number) => string {
  const rotulos = useContext(RotulosContext);
  return (n) => rotuloConNumero(rotulos, n);
}
