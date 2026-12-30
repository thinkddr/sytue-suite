/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La narración de una presentación: la voz de cada diapositiva. La parte PURA —qué hay guardado,
 * cómo se pone y se quita, y en qué formato se graba—; grabarla está en `NarracionBarra.tsx` y
 * oírla en `useNarracion.ts`. El audio no va en el modelo (`lib/medios.ts`).
 *
 * La pareja es `slideNarracion` del núcleo (`office/model/slides_narracion.go`).
 */
import { esIdDeMedio } from '../../lib/medios';
import type { Slide, SlideNarration } from '../types';
import { animStepCount } from './anim';
import { avanceDe, con } from './estilo';

/** Los tipos de audio que se guardan: los que reconoce el servicio por su contenido. */
const TIPOS = ['audio/mp4', 'audio/webm', 'audio/ogg', 'audio/wav', 'audio/mpeg'];
/** Lo que dura como mucho una narración (ms): lo que el avance automático. */
const NARRACION_MAX = 3600 * 1000;
/** Los pasos de animación que se apuntan como mucho en una diapositiva. */
const PASOS_MAX = 500;
/** Por debajo de esto (ms) no es una toma: es una diapositiva por la que se ha pasado. */
export const TOMA_MIN = 500;

/** Los momentos guardados, si son de verdad: números que no van hacia atrás. */
function momentosDe(v: unknown): number[] | undefined {
  if (!Array.isArray(v) || v.length === 0 || v.length > PASOS_MAX) return undefined;
  const out = v.map((x) =>
    typeof x === 'number' ? Math.round(Math.min(x, NARRACION_MAX)) : Number.NaN,
  );
  return out.every((x, i) => x >= (out[i - 1] ?? 0)) ? out : undefined;
}

/** La narración guardada en una diapositiva, o `undefined` si no hay o no vale. */
export function narracionDe(s: Pick<Slide, 'narration'>): SlideNarration | undefined {
  const n = s.narration as unknown as Record<string, unknown> | null | undefined;
  if (typeof n !== 'object' || n === null) return undefined;
  const { media, type, ms } = n;
  const steps = momentosDe(n['steps']);
  if (!esIdDeMedio(media) || typeof type !== 'string' || !TIPOS.includes(type)) return undefined;
  const dura = typeof ms === 'number' && ms > 0 ? Math.round(Math.min(ms, NARRACION_MAX)) : 0;
  return { media, type, ...(dura > 0 ? { ms: dura } : {}), ...(steps ? { steps } : {}) };
}

/** Cuándo se enseñó cada paso de las animaciones al grabar la voz, si se sabe y la diapositiva
 *  sigue teniendo los mismos. */
export function pasosGrabados(s: Slide): number[] | undefined {
  const steps = narracionDe(s)?.steps;
  return steps?.length === animStepCount(s) ? steps : undefined;
}

/** Lo apuntado al grabar cuando se pasa al paso `paso` a los `ms`: volver atrás olvida lo de
 *  después, que se enseñará otra vez. */
export const anotarMomento = (pasos: readonly number[], paso: number, ms: number): number[] => [
  ...pasos.slice(0, paso),
  ...Array<number>(Math.max(0, paso - pasos.length)).fill(Math.round(ms)),
];

/** Las diapositivas con la voz de una puesta. Lo que dura es también lo que se queda en
 *  pantalla cuando la presentación avanza sola. Los pasos que no se llegaron a enseñar salen
 *  al final. */
export function conNarracion(slides: Slide[], id: string, n: SlideNarration): Slide[] {
  return slides.map((s) => {
    if (s.id !== id) return s;
    const steps = anotarMomento(n.steps ?? [], animStepCount(s), n.ms ?? 0);
    const limpia = narracionDe({ narration: { ...n, steps } });
    if (!limpia) return s;
    return con(
      con(s, 'narration', limpia),
      'advance',
      limpia.ms === undefined ? s.advance : avanceDe({ advance: limpia.ms / 1000 }),
    );
  });
}

/** Las diapositivas sin la voz de una, ni el tiempo que le daba esa voz. Uno que se haya
 *  cambiado a mano después se queda. */
export function sinNarracion(slides: Slide[], id: string): Slide[] {
  return slides.map((s) => {
    if (s.id !== id || s.narration === undefined) return s;
    const ms = narracionDe(s)?.ms;
    const suyo = ms !== undefined && avanceDe(s) === avanceDe({ advance: ms / 1000 });
    return con(con(s, 'narration', undefined), 'advance', suyo ? undefined : s.advance);
  });
}

/** Los medios que citan unas diapositivas. */
export const mediosDe = (slides: readonly Slide[]): string[] => [
  ...new Set(slides.flatMap((s) => narracionDe(s)?.media ?? [])),
];

/** Las diapositivas sin la narración de los medios `ids`, que no se han podido llevar. */
export const sinVoces = (slides: Slide[], ids: readonly string[]): Slide[] =>
  slides.reduce((ss, s) => {
    const suya = narracionDe(s)?.media;
    return suya !== undefined && ids.includes(suya) ? sinNarracion(ss, s.id) : ss;
  }, slides);

/** ¿Lo reproduce PowerPoint? AAC en MP4 sí; Opus, en ningún contenedor. */
export const loAbrePowerPoint = (mime: string): boolean =>
  mime.startsWith('audio/mp4') && !mime.includes('opus');

/**
 * Cómo grabar en este navegador, por orden de preferencia: AAC en MP4 si sabe, que es lo que
 * reproduce PowerPoint; si no, Opus; y si no dice, lo que él haga. El códec se pide por su
 * nombre: hay navegadores cuyo `audio/mp4` a secas es Opus. Mono y a 32 kbit/s, que para una
 * voz es de sobra: un cuarto de hora son menos de 4 MB.
 */
export function comoGrabar(admite: (mime: string) => boolean): MediaRecorderOptions[] {
  const audioBitsPerSecond = 32_000;
  return [
    ...['audio/mp4;codecs=mp4a.40.2', 'audio/webm;codecs=opus', 'audio/ogg;codecs=opus']
      .filter(admite)
      .map((mimeType) => ({ mimeType, audioBitsPerSecond })),
    { audioBitsPerSecond },
  ];
}

/** ¿Puede grabar este navegador? */
export const puedeGrabar = (): boolean =>
  typeof MediaRecorder === 'function' && typeof navigator.mediaDevices?.getUserMedia === 'function';
