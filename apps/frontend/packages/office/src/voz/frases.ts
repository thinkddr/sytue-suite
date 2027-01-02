/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cómo se parte un texto para leerlo en voz alta. Fyne: `apps/fyne/lectura`, con los mismos
 * vectores (`frases`, en los del visor de PDF).
 */

export const VELOCIDADES_DE_VOZ = [0.75, 1, 1.25, 1.5, 2] as const;

/** Un trozo que se dice de una vez y dónde está en su texto. */
export interface Trozo {
  texto: string;
  desde: number;
  hasta: number;
}

/**
 * El texto, en trozos que se dicen de una vez. Pausar es callar y seguir es repetir el
 * trozo: la voz de un sistema no sabe pararse a medias, y la de Chromium se corta sola
 * en los textos largos.
 */
export function trozosDe(texto: string): Trozo[] {
  const out: Trozo[] = [];
  let va: Trozo | null = null;
  for (const m of texto.matchAll(/\S+/g)) {
    const hasta = m.index + m[0].length;
    va = va
      ? { texto: `${va.texto} ${m[0]}`, desde: va.desde, hasta }
      : { texto: m[0], desde: m.index, hasta };
    const largo = Array.from(va.texto).length;
    if (largo >= 240 || (largo >= 80 && /[.!?…:;]$/.test(m[0]))) {
      out.push(va);
      va = null;
    }
  }
  if (va) out.push(va);
  return out;
}
