/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Repasar lo que reconoció el OCR: las palabras de las que no se fía, lo que se dice de cada una
 * y lo que hay que guardar. Lo de pantalla está en `PanelDeRepaso.tsx`.
 */
import { rectEnSVG, type Pagina } from './api';
import type { Zona } from './censurarBusqueda';

/** Las palabras que hay que mirar, como las da el motor. */
export interface RepasoDeOCR {
  paginas: { pagina: number; palabras: { n: number; texto: string; rect: Zona }[] }[];
  /** La primera página que no ha cabido, o -1. */
  siguiente: number;
}

export interface Palabra {
  /** La misma mientras no se vuelva a leer: `n` cambia al quitar otra de su página. */
  id: string;
  pagina: number;
  n: number;
  /** Lo que dice el documento. */
  texto: string;
  rect: Zona;
  /** Lo que se ha dicho de ella: lo que pone de verdad, o nada si no es texto. Sin mirar, falta. */
  dicho?: string | undefined;
  guardada?: boolean | undefined;
}

export interface Correccion {
  pagina: number;
  n: number;
  era: string;
  texto: string;
}

export const palabrasDe = (r: RepasoDeOCR): Palabra[] =>
  r.paginas.flatMap(({ pagina, palabras }) =>
    palabras.map(({ n, texto, rect }) => ({ id: `${pagina}.${n}`, pagina, n, texto, rect })),
  );

export const sinMirar = (p: Palabra): boolean => p.dicho === undefined;
export const sinGuardar = (p: Palabra): boolean => p.dicho !== undefined && !p.guardada;

/** Se dice lo que pone. Repetirlo no la vuelve a guardar. */
export const decir = (p: Palabra, dicho: string): Palabra =>
  p.guardada && dicho === p.texto ? p : { ...p, dicho, guardada: false };

export const correcciones = (lista: readonly Palabra[]): Correccion[] =>
  lista
    .filter(sinGuardar)
    .map(({ pagina, n, texto, dicho = '' }) => ({ pagina, n, era: texto, texto: dicho }));

/**
 * La lista con `hechas` ya en el documento. Lo que se haya dicho mientras se guardaba sigue por
 * guardar; las quitadas ya no están, y las de detrás en su página corren un puesto.
 */
export function yaGuardadas(lista: readonly Palabra[], hechas: readonly Correccion[]): Palabra[] {
  const de = new Map(hechas.map((x) => [`${x.pagina}.${x.n}`, x.texto]));
  const quitadas = hechas.filter((x) => x.texto === '');
  return lista.flatMap((p) => {
    const texto = de.get(`${p.pagina}.${p.n}`);
    if (texto === '') return [];
    const n = p.n - quitadas.filter((x) => x.pagina === p.pagina && x.n < p.n).length;
    return texto === undefined ? [{ ...p, n }] : [{ ...p, n, texto, guardada: p.dicho === texto }];
  });
}

/** Otra lectura del documento, con lo que se había dicho y no se ha guardado. */
export function alReleer(antes: readonly Palabra[], ahora: readonly Palabra[]): Palabra[] {
  const cual = (p: Palabra) => `${p.pagina} ${p.texto} ${p.rect.join(' ')}`;
  const dichas = new Map(antes.filter(sinGuardar).map((p) => [cual(p), p.dicho]));
  return ahora.map((p) => (dichas.has(cual(p)) ? { ...p, dicho: dichas.get(cual(p)) } : p));
}

/** La siguiente sin mirar desde esa, dando la vuelta al llegar al final. */
export function siguienteSinMirar(lista: readonly Palabra[], desde: number): Palabra | undefined {
  return [...lista.slice(Math.max(0, desde)), ...lista.slice(0, Math.max(0, desde))].find(sinMirar);
}

/** Lo que se enseña de la página: la palabra en medio y lo que tiene al lado y encima. */
export function alrededorDe(p: Pagina, rect: Zona, forma: number) {
  const c = rectEnSVG(p, rect);
  const ancho = Math.max(c.ancho * 1.3, c.alto * 10, c.alto * 3 * forma);
  const alto = ancho / forma;
  const dentro = (centro: number, mide: number, total: number) =>
    mide >= total ? (total - mide) / 2 : Math.min(Math.max(centro - mide / 2, 0), total - mide);
  return {
    palabra: c,
    zona: {
      x: dentro(c.x + c.ancho / 2, ancho, p.ancho),
      y: dentro(c.y + c.alto / 2, alto, p.alto),
      ancho,
      alto,
    },
  };
}
