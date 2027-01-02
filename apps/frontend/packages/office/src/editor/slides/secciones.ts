/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Secciones de una presentación. Una sección es una MARCA (`Slide.section`, su nombre) en la
 * diapositiva que la empieza, y llega hasta la siguiente marca: así no hay una lista aparte
 * que se pueda descuadrar al insertar, borrar o fusionar lo de otra persona. Una sección que
 * se queda sin diapositivas desaparece.
 *
 * Lo que hay que cuidar es mover y borrar la que lleva la marca. Módulo puro; los casos
 * (`test/vectores/diapos-secciones.json`) los recorre también la app nativa
 * (`apps/fyne/diapos/secciones.go`).
 */
import type { Slide } from '../types';

export const MAX_NOMBRE_SECCION = 200;

export interface Seccion {
  /** '' = las diapositivas de antes de la primera marca, en un documento que no la trae. */
  nombre: string;
  desde: number;
  n: number;
}

/** El nombre de una sección tal como se guarda; undefined si no hay ninguno. */
export const nombreDeSeccion = (v: unknown): string | undefined =>
  typeof v === 'string'
    ? Array.from(v.trim()).slice(0, MAX_NOMBRE_SECCION).join('') || undefined
    : undefined;

/** La misma diapositiva con esa marca, o sin ninguna. */
export function conSeccion(s: Slide, nombre: string | undefined): Slide {
  if (s.section === nombre) return s;
  const { section: _s, ...resto } = s;
  return nombre ? { ...resto, section: nombre } : resto;
}

/** Las secciones, en orden; ninguna si no hay marcas. */
export function seccionesDe(slides: readonly Slide[]): Seccion[] {
  const out: Seccion[] = [];
  slides.forEach((s, i) => {
    if (s.section || i === 0) out.push({ nombre: s.section ?? '', desde: i, n: 0 });
    out.at(-1)!.n++;
  });
  return out.length === 1 && !out[0]!.nombre ? [] : out;
}

/** El nombre de la sección en la que está la diapositiva `i`; '' si en ninguna con nombre. */
export const seccionDe = (slides: readonly Slide[], i: number): string =>
  slides.slice(0, i + 1).findLast((s) => s.section)?.section ?? '';

/**
 * Mete `nuevas` —diapositivas que ya traen la marca de su sección— en la posición `pos`: las de
 * detrás siguen en la sección en la que estaban, y con secciones todas están en alguna. Unirse
 * a la de delante si se llama igual no abre otra.
 */
export function insertarConSecciones(
  slides: readonly Slide[],
  pos: number,
  nuevas: readonly Slide[],
  predeterminada: string,
): Slide[] {
  if (!nuevas.some((s) => s.section))
    return [...slides.slice(0, pos), ...nuevas, ...slides.slice(pos)];
  const pre = nombreDeSeccion(predeterminada);
  const todas = [
    ...slides.slice(0, pos).map((s, i) => (i === 0 && !s.section ? conSeccion(s, pre) : s)),
    ...nuevas,
    ...slides
      .slice(pos)
      .map((s, i) =>
        i === 0 && !s.section ? conSeccion(s, seccionDe(slides, pos - 1) || pre) : s,
      ),
  ];
  const en = [pos, pos + nuevas.length];
  return todas.map((s, i) =>
    en.includes(i) && i > 0 && s.section === seccionDe(todas, i - 1) ? conSeccion(s, undefined) : s,
  );
}

/** Quita la diapositiva `i`: si llevaba la marca, la hereda la siguiente de su sección. */
export function borrarDiapo(slides: Slide[], i: number): Slide[] {
  const s = slides[i];
  if (!s) return slides;
  const out = slides.filter((_, j) => j !== i);
  const sig = out[i];
  if (s.section && sig && !sig.section) out[i] = conSeccion(sig, s.section);
  return out;
}

/**
 * Lleva la diapositiva `from` a la posición `to` sin mutar. Entra en la sección de la que
 * queda delante; delante de todas, o al principio de la SUYA, pasa a empezarla. Con `from`
 * fuera de rango devuelve el array original.
 */
export function reorderSlides(slides: Slide[], from: number, to: number): Slide[] {
  const s = slides[from];
  if (!s) return slides;
  if (from === to) return [...slides];
  const suya = slides.findLast((x, i) => i < from && x.section);
  const out = borrarDiapo(slides, from);
  const sig = out[to];
  const empieza = sig?.section !== undefined && (to === 0 || (!s.section && sig === suya));
  if (empieza) out[to] = conSeccion(sig, undefined);
  out.splice(to, 0, conSeccion(s, empieza ? sig.section : undefined));
  return out;
}

/**
 * Empieza (o renombra) una sección en la diapositiva `i`. La primera que se añade deja las
 * de delante en otra, llamada `predeterminada`: con secciones, todas están en alguna.
 */
export function ponerSeccion(
  slides: Slide[],
  i: number,
  nombre: string,
  predeterminada: string,
): Slide[] {
  const n = nombreDeSeccion(nombre);
  if (!n || !slides[i]) return slides;
  return slides.map((s, j) => {
    if (j === i) return conSeccion(s, n);
    return j === 0 && !s.section ? conSeccion(s, nombreDeSeccion(predeterminada)) : s;
  });
}

/** Une la sección que empieza en `i` a la anterior; la primera solo se quita si es la única. */
export function quitarSeccion(slides: Slide[], i: number): Slide[] {
  if (i === 0 && seccionesDe(slides).length > 1) return slides;
  return slides.map((s, j) => (j === i ? conSeccion(s, undefined) : s));
}

export const quitarSecciones = (slides: Slide[]): Slide[] =>
  slides.map((s) => conSeccion(s, undefined));

/** Sube (-1) o baja (1) entera la sección que empieza en `i`. */
export function moverSeccion(slides: Slide[], i: number, paso: -1 | 1): Slide[] {
  const todas = seccionesDe(slides);
  const k = todas.findIndex((s) => s.desde === i);
  const [a, b] = paso < 0 ? [todas[k - 1], todas[k]] : [todas[k], todas[k + 1]];
  // Sin nombre no puede ir detrás de otra: se uniría a ella.
  if (k < 0 || !a?.nombre || !b) return slides;
  return [
    ...slides.slice(0, a.desde),
    ...slides.slice(b.desde, b.desde + b.n),
    ...slides.slice(a.desde, b.desde),
    ...slides.slice(b.desde + b.n),
  ];
}
