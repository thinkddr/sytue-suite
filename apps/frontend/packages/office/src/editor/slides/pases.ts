/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Presentaciones personalizadas («pases»): listas con nombre de diapositivas de la misma
 * presentación, en el orden que se quiera y repetidas si hace falta, que se presentan en vez
 * de la presentación entera.
 *
 * Un pase guarda ids: una diapositiva borrada deja de salir en él —y vuelve si se deshace el
 * borrado—, y al presentarlo es una presentación más, con esas diapositivas. Módulo puro; los
 * casos (`test/vectores/diapos-pases.json`) los recorre también la app nativa
 * (`apps/fyne/diapos/pases.go`).
 */
import type { SlideBox, SlidesModel, SlideShow } from '../types';

export const MAX_PASES = 100;
export const MAX_NOMBRE_PASE = 200;
export const MAX_DIAPOS_PASE = 2000;

const nombreDePase = (v: unknown): string =>
  typeof v === 'string' ? Array.from(v.trim()).slice(0, MAX_NOMBRE_PASE).join('') : '';

/** Los pases bien formados de un documento, sin ids repetidos ni vacíos. */
export function sanitizePases(raw: unknown): SlideShow[] {
  if (!Array.isArray(raw)) return [];
  const vistos = new Set<string>();
  const out: SlideShow[] = [];
  for (const p of raw.slice(0, MAX_PASES) as Partial<SlideShow>[]) {
    const name = nombreDePase(p?.name);
    const slides = (Array.isArray(p?.slides) ? p.slides : [])
      .filter((x): x is string => typeof x === 'string' && x !== '')
      .slice(0, MAX_DIAPOS_PASE);
    if (typeof p?.id !== 'string' || p.id === '' || vistos.has(p.id)) continue;
    if (name === '' || slides.length === 0) continue;
    vistos.add(p.id);
    out.push({ id: p.id, name, slides });
  }
  return out;
}

/** Los índices de las diapositivas de un pase, en su orden y sin las que ya no están. */
export function indicesDePase(model: SlidesModel, pase: SlideShow): number[] {
  const de = new Map(model.slides.map((s, i) => [s.id, i]));
  return pase.slides.flatMap((id) => de.get(id) ?? []);
}

/** La presentación de un pase. `numeros` es el número de cada diapositiva en la entera, que es
 *  el que enseñan los campos {n} y {total} del patrón, como en PowerPoint. */
export interface ModeloDePase extends SlidesModel {
  numeros: number[];
  total: number;
}

/**
 * El pase como presentación: sus diapositivas, en su orden. Un enlace a «la diapositiva 7» va a
 * donde esté la 7 en el pase, y si no está, a ninguna parte.
 */
export function modeloDePase(model: SlidesModel, pase: SlideShow): ModeloDePase {
  const is = indicesDePase(model, pase);
  const enlace = (b: SlideBox): SlideBox => {
    if (typeof b.action !== 'number') return b;
    const { action, ...resto } = b;
    const en = is.indexOf(action - 1);
    return en < 0 ? resto : { ...resto, action: en + 1 };
  };
  return {
    ...model,
    slides: is.map((i) => {
      const s = model.slides[i]!;
      return s.boxes.some((b) => typeof b.action === 'number')
        ? { ...s, boxes: s.boxes.map(enlace) }
        : s;
    }),
    numeros: is.map((i) => i + 1),
    total: model.slides.length,
  };
}

/** «Presentación personalizada 1», o el primer número que no esté puesto. */
export function nombreLibre(
  pases: readonly Pick<SlideShow, 'name'>[],
  nombre: (n: number) => string,
): string {
  const puestos = new Set(pases.map((p) => p.name));
  let n = 1;
  while (puestos.has(nombre(n))) n++;
  return nombre(n);
}

/** Lleva el elemento `i` a la posición de al lado; sin sitio, la misma lista. */
export function moverEn<T>(lista: readonly T[], i: number, paso: -1 | 1): T[] {
  const out = [...lista];
  const j = i + paso;
  if (i < 0 || i >= out.length || j < 0 || j >= out.length) return out;
  [out[i], out[j]] = [out[j]!, out[i]!];
  return out;
}
