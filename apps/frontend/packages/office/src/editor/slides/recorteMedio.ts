/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Recortar un vídeo o un audio sin tocar el fichero: la caja guarda los segundos que no se
 * reproducen de cada punta (`trimStart` y `trimEnd`), que es lo que dice el `p14:trim` de un
 * .pptx y lo que no pide saber cuánto dura. La pareja es `SegundosDeRecorte` del núcleo.
 */
import { useEffect } from 'preact/hooks';
import type { SlideBox } from '../types';

/** Un día: lo que como mucho se quita de una punta. */
const RECORTE_MAX = 24 * 60 * 60;
/** Lo menos que puede quedar: por debajo, el recorte no vale y suena entero. */
const QUEDA_MIN = 0.1;

export interface RecorteDeMedio {
  ini: number;
  fin: number;
}

/** Los segundos que se quitan de una punta, al milisegundo; 0 si lo guardado no vale. */
export function segundosDeRecorte(v: unknown): number {
  if (typeof v !== 'number' || !(v > 0) || !Number.isFinite(v)) return 0;
  return Math.round(Math.min(v, RECORTE_MAX) * 1000) / 1000;
}

/** El recorte de la caja, o `undefined` si suena entera. */
export function recorteDeMedio(
  b: Pick<SlideBox, 'trimStart' | 'trimEnd'>,
): RecorteDeMedio | undefined {
  const ini = segundosDeRecorte(b.trimStart);
  const fin = segundosDeRecorte(b.trimEnd);
  return ini > 0 || fin > 0 ? { ini, fin } : undefined;
}

/** De dónde a dónde suena un medio que dura `dura` segundos. Con un recorte que no deja nada
 *  (se cambió el fichero por otro más corto) suena entero. */
export function tramoDe(r: RecorteDeMedio | undefined, dura: number): [de: number, a: number] {
  const de = r?.ini ?? 0;
  const a = dura - (r?.fin ?? 0);
  return a - de >= QUEDA_MIN ? [de, a] : [0, dura];
}

/** El recorte con una punta cambiada. Sabiendo cuánto dura, siempre deja algo que oír. */
export function conPunta(
  r: RecorteDeMedio | undefined,
  punta: 'ini' | 'fin',
  segundos: number,
  dura = Infinity,
): RecorteDeMedio {
  const otra = punta === 'ini' ? (r?.fin ?? 0) : (r?.ini ?? 0);
  const n = segundosDeRecorte(Math.min(segundos, Math.max(0, dura - otra - QUEDA_MIN)));
  return punta === 'ini' ? { ini: n, fin: otra } : { ini: otra, fin: n };
}

/** Hace que el reproductor respete el recorte: empieza donde toca, para (o vuelve a empezar, en
 *  bucle) donde toca y no deja irse a lo quitado. */
export function useRecorteDeMedio(
  ref: { readonly current: HTMLMediaElement | null },
  recorte: RecorteDeMedio | undefined,
  bucle: boolean,
): void {
  const { ini = 0, fin = 0 } = recorte ?? {};
  useEffect(() => {
    const m = ref.current;
    if (!m || (ini === 0 && fin === 0)) return;
    let aviso: ReturnType<typeof setTimeout> | undefined;
    const tramo = (): [number, number] => tramoDe({ ini, fin }, m.duration);
    const alPrincipio = (): void => {
      if (m.duration > 0) m.currentTime = tramo()[0];
    };
    const vigilar = (): void => {
      clearTimeout(aviso);
      if (!(m.duration > 0)) return; // aún no se sabe cuánto dura
      const [de, a] = tramo();
      if (m.currentTime < de - 0.05) m.currentTime = de;
      else if (m.currentTime < a) {
        // `timeupdate` llega unas cuatro veces por segundo: el final se espera con un reloj.
        const falta = ((a - m.currentTime) / (m.playbackRate || 1)) * 1000;
        if (!m.paused && falta < 400) aviso = setTimeout(vigilar, falta + 5);
      } else if (m.paused) return;
      else if (bucle) alPrincipio();
      else m.pause();
    };
    // Parado al final, reproducir es volver a empezar; como sin recortar.
    const alReproducir = (): void => {
      if (m.duration > 0 && m.currentTime >= tramo()[1] - 0.05) alPrincipio();
    };
    const alAcabar = (): void => {
      if (!bucle) return;
      alPrincipio();
      void m.play();
    };
    if (m.readyState > 0) alPrincipio();
    const oyentes: [string, () => void][] = [
      ['loadedmetadata', alPrincipio],
      ['timeupdate', vigilar],
      ['play', alReproducir],
      ['ended', alAcabar],
    ];
    for (const [ev, f] of oyentes) m.addEventListener(ev, f);
    return () => {
      clearTimeout(aviso);
      for (const [ev, f] of oyentes) m.removeEventListener(ev, f);
    };
  }, [ref, ini, fin, bucle]);
}
