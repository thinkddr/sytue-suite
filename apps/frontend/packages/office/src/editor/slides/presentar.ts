/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que la tanda del 2026-11-25 añade al modo presentación de Diapos, puro y sin DOM:
 * el avance automático en bucle (la pantalla de una recepción o de un estand, que nadie
 * pasa a mano), la rueda del ratón para pasar de diapositiva, la pausa del cronómetro del
 * moderador y las notas del orador como texto para descargarlas.
 *
 * La app nativa tiene sus gemelos en `apps/fyne/diapos/herramientas.go`, y los dos recorren
 * los mismos vectores (`test/vectores/diapos-herramientas.json`): la misma presentación no
 * puede saltar a otra diapositiva según dónde se proyecte.
 */
import type { Slide } from '../types';
import { animStepCount, hiddenMask, nextShown, presentAdvance } from './anim';
import { avanceDe, con } from './estilo';
import { pasosGrabados } from './narracion';

/** Los segundos que se ofrecen para el avance automático; 0 es «a mano». */
export const SEGUNDOS_AVANCE = [0, 5, 10, 20, 30, 60] as const;

/**
 * La posición siguiente en una presentación que avanza sola: la de la flecha (paso a
 * paso, saltando las ocultas) y, al acabar, vuelta a la primera que se enseña, que es
 * lo que hace PowerPoint «examinada en un quiosco».
 */
export function avanceAutomatico(
  slides: Slide[],
  slide: number,
  step: number,
): { slide: number; step: number } {
  const sig = presentAdvance(slides, slide, step, 1);
  if (sig.slide !== slide || sig.step !== step) return sig;
  return { slide: nextShown(hiddenMask(slides), -1, 1) ?? 0, step: 0 };
}

/**
 * La rueda del ratón: se acumula lo girado HACIA ABAJO (negativo, hacia arriba) y, al
 * pasar del umbral, se pasa una diapositiva y se empieza de cero. Así una muesca de una
 * rueda pasa una, y el deslizamiento continuo de un panel táctil no se come diez.
 */
export function pasoDeRueda(
  acumulado: number,
  abajo: number,
  umbral: number,
): { dir: -1 | 0 | 1; resto: number } {
  const total = acumulado + abajo;
  if (total >= umbral) return { dir: 1, resto: 0 };
  if (total <= -umbral) return { dir: -1, resto: 0 };
  return { dir: 0, resto: total };
}

/** El cronómetro del moderador: cuándo empezó y, si está en pausa, desde cuándo. */
export interface Cronometro {
  inicio: number;
  pausa: number | null;
}

/** Lo transcurrido a `ahora`, sin contar lo que lleva en pausa. */
export function transcurrido(c: Cronometro, ahora: number): number {
  return Math.max(0, (c.pausa ?? ahora) - c.inicio);
}

/** Pausa o reanuda: al reanudar, el inicio se corre lo que duró la pausa. */
export function alternarPausa(c: Cronometro, ahora: number): Cronometro {
  return c.pausa === null
    ? { inicio: c.inicio, pausa: ahora }
    : { inicio: c.inicio + (ahora - c.pausa), pausa: null };
}

/** Duración transcurrida (ms) → «M:SS» o «H:MM:SS» para los relojes del visor. Negativa,
 *  0:00. Pura. */
export function fmtElapsed(ms: number): string {
  const total = Math.max(0, Math.floor(ms / 1000));
  const s = String(total % 60).padStart(2, '0');
  const m = Math.floor(total / 60) % 60;
  const h = Math.floor(total / 3600);
  return h > 0 ? `${h}:${String(m).padStart(2, '0')}:${s}` : `${m}:${s}`;
}

/**
 * «Descargar las notas del orador»: cada diapositiva con su título («Diapositiva 3») y
 * sus notas debajo, separadas por una línea en blanco; las líneas sin el blanco del final
 * y sin las vacías de los extremos. Las ocultas también: quien presenta las lleva.
 */
export function notasComoTexto(slides: readonly Slide[], titulo: (n: number) => string): string {
  if (slides.length === 0) return '';
  const bloques = slides.map((s, i) => {
    const lineas = (s.notes ?? '').split(/\r\n|\r|\n/).map((l) => l.replace(/\s+$/u, ''));
    while (lineas.length > 0 && lineas[0] === '') lineas.shift();
    while (lineas.length > 0 && lineas[lineas.length - 1] === '') lineas.pop();
    return [titulo(i + 1), ...lineas].join('\n');
  });
  return `${bloques.join('\n\n')}\n`;
}

const CLAVE_AVANCE = 'sytue.diapos.avance';

/* ---------- Tiempos ensayados ---------- */

/** La opción «Con los tiempos ensayados» del avance automático. */
export const TIEMPOS_ENSAYADOS = -1;

/** ¿Hay alguna diapositiva con su tiempo? Sin ninguna, la opción no se ofrece. */
export const hayEnsayo = (slides: readonly Slide[]): boolean =>
  slides.some((s) => avanceDe(s) !== undefined);

/**
 * Lo que toca hacer sola a una presentación en la posición {slide, step}: esperar `ms` e ir
 * a la posición siguiente, o null si se queda ahí. Con segundos fijos es un bucle; con los
 * tiempos ensayados cada diapositiva dura lo suyo, una sin tiempo espera a la persona, y al
 * acabar no se vuelve a empezar. Sus animaciones salen cuando salieron al grabar la voz —`en` es
 * ese momento de la voz— o, si no se sabe, repartidas por igual.
 */
export function pasoAutomatico(
  slides: Slide[],
  slide: number,
  step: number,
  avance: number,
): { ms: number; slide: number; step: number; en?: number } | null {
  if (avance > 0) return { ms: avance * 1000, ...avanceAutomatico(slides, slide, step) };
  const s = slides[slide];
  const propio = avance === TIEMPOS_ENSAYADOS && s ? avanceDe(s) : undefined;
  if (propio === undefined || !s) return null;
  const sig = presentAdvance(slides, slide, step, 1);
  if (sig.slide === slide && sig.step === step) return null;
  const pasos = pasosGrabados(s);
  if (!pasos) return { ms: Math.round((propio * 1000) / (animStepCount(s) + 1)), ...sig };
  const desde = pasos[step - 1] ?? 0;
  const en = pasos[step];
  if (en === undefined) return { ms: Math.max(0, Math.round(propio * 1000) - desde), ...sig };
  return { ms: en - desde, ...sig, ...(en > 0 ? { en } : {}) };
}

/** Un ensayo en marcha: en qué diapositiva se está, desde cuándo y lo que lleva cada una. */
export interface Ensayo {
  id: string;
  desde: number;
  ms: Readonly<Record<string, number>>;
}

/** Pasa el ensayo a la diapositiva `id` a la hora `ahora`: lo que llevaba la que se deja se
 *  suma a lo suyo (volver a una es seguir contándola). Pura. */
export function pasarEnsayo(e: Ensayo, id: string, ahora: number): Ensayo {
  const lleva = (e.ms[e.id] ?? 0) + Math.max(0, ahora - e.desde);
  return { id, desde: ahora, ms: { ...e.ms, [e.id]: lleva } };
}

/** Con qué se cuenta lo que se está en la diapositiva `i`: su id y, si la presentación la repite
 *  (slides/pases.ts), qué vez es. */
export function claveDeEnsayo(slides: readonly Slide[], i: number): string {
  const id = slides[i]?.id ?? '';
  const vez = slides.slice(0, i).filter((s) => s.id === id).length;
  return vez === 0 ? id : `${id}\n${vez + 1}`;
}

/** Lo que ha estado cada diapositiva. De una que sale varias veces, la vez más larga: es lo que
 *  hace falta para que ninguna se quede corta. */
export function tiemposPorDiapo(ms: Readonly<Record<string, number>>): Record<string, number> {
  const out: Record<string, number> = {};
  for (const [clave, v] of Object.entries(ms)) {
    const id = clave.split('\n', 1)[0]!;
    out[id] = Math.max(out[id] ?? 0, v);
  }
  return out;
}

/** Los tiempos del ensayo escritos en sus diapositivas, en segundos con una décima. Las que
 *  no se han enseñado se quedan como estaban. Pura. */
export function aplicarEnsayo(slides: Slide[], ms: Readonly<Record<string, number>>): Slide[] {
  return slides.map((s) => {
    const v = ms[s.id];
    return v === undefined ? s : con(s, 'advance', avanceDe({ advance: Math.max(0.1, v / 1000) }));
  });
}

/* ---------- Lápiz ---------- */

/** Un trazo del lápiz, en px del escenario. No se guarda: dura lo que la presentación. */
export type TrazoLapiz = readonly { x: number; y: number }[];
/** Grosor del lápiz en px del escenario. */
export const GROSOR_LAPIZ = 4;

/** El camino SVG de un trazo; un toque sin mover es un punto. */
export function caminoDeTrazo(pts: TrazoLapiz): string {
  const c = (n: number): number => Math.round(n * 10) / 10;
  const uno = pts[0];
  if (!uno) return '';
  const resto = pts.length > 1 ? pts.slice(1) : [uno];
  return `M${c(uno.x)} ${c(uno.y)}${resto.map((p) => `L${c(p.x)} ${c(p.y)}`).join('')}`;
}

/** Los segundos del avance automático elegidos en este dispositivo (0, a mano;
 *  TIEMPOS_ENSAYADOS, los de la presentación). Es de quien presenta, no de la presentación:
 *  no viaja con el documento. */
export function leerAvance(): number {
  try {
    const n = Number(localStorage.getItem(CLAVE_AVANCE) ?? '0');
    return n === TIEMPOS_ENSAYADOS || (SEGUNDOS_AVANCE as readonly number[]).includes(n) ? n : 0;
  } catch {
    return 0; // ventana privada o almacenamiento bloqueado: a mano
  }
}

export function fijarAvance(segundos: number): void {
  try {
    if (segundos !== 0) localStorage.setItem(CLAVE_AVANCE, String(segundos));
    else localStorage.removeItem(CLAVE_AVANCE);
  } catch {
    // sin almacenamiento, la elección dura lo que la página
  }
}
