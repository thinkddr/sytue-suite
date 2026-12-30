/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las correcciones de una imagen: brillo, contraste y recolorear. Se guardan en una cadena, `20 -10`
 * o `0 0 gray`, y la imagen se queda como está: quitarlas la devuelve.
 *
 * Primero va el color y luego la luz, que es una recta por canal —`(v − 0,5)·k + 0,5 + brillo`, la de
 * `a:lum` en Office—. El navegador la pinta solo con funciones de `filter`: `brightness` multiplica y
 * `contrast` gira alrededor del medio, así que las dos juntas dan cualquier recta; para aclarar se
 * hace del revés, entre dos `invert`, y así ningún paso recorta antes de tiempo.
 *
 * Es el mismo código que `apps/nucleo/office/escena/correccion.go`, con los vectores de
 * `testdata/correcciones.json`.
 */

export const RECOLOREAR = ['gray', 'sepia', 'mono'] as const;
export type Recolorear = (typeof RECOLOREAR)[number];

export interface Correccion {
  /** De −100 a 100. */
  brillo: number;
  contraste: number;
  color?: Recolorear;
}

const FORMATO = /^(-?\d{1,3}) (-?\d{1,3})(?: (gray|sepia|mono))?$/;

/** Las de una imagen; `null` si no lleva o no se entienden. */
export function leerCorreccion(v: unknown): Correccion | null {
  const m = typeof v === 'string' ? FORMATO.exec(v) : null;
  if (!m) return null;
  const [brillo, contraste] = [Number(m[1]) || 0, Number(m[2]) || 0]; // sin el −0
  if (Math.abs(brillo) > 100 || Math.abs(contraste) > 100) return null;
  if (brillo === 0 && contraste === 0 && !m[3]) return null;
  return { brillo, contraste, ...(m[3] ? { color: m[3] as Recolorear } : {}) };
}

/** Como se guarda; `undefined` si no corrige nada. */
export function textoCorreccion(c: Correccion): string | undefined {
  const lado = (n: number): number => Math.min(100, Math.max(-100, Math.round(n) || 0));
  const s = `${lado(c.brillo)} ${lado(c.contraste)}${c.color ? ` ${c.color}` : ''}`;
  return leerCorreccion(s) ? s : undefined;
}

export const sanearCorreccion = (v: unknown): string | undefined => {
  const c = leerCorreccion(v);
  return c ? textoCorreccion(c) : undefined;
};

/** La pendiente de un contraste: a 100 no llega a ser un escalón. */
const pendiente = (contraste: number): number =>
  contraste >= 0 ? 100 / Math.max(1, 100 - contraste) : (100 + contraste) / 100;

const n4 = (n: number): number => Math.round(n * 10000) / 10000;
const COLOR = {
  gray: 'grayscale(1)',
  sepia: 'sepia(1)',
  mono: 'grayscale(1) contrast(1000)',
} as const;

/** Su `filter` de CSS; '' si no corrige nada. */
export function filtroDe(v: unknown): string {
  const c = leerCorreccion(v);
  if (!c) return '';
  const pasos: string[] = c.color ? [COLOR[c.color]] : [];
  const k = pendiente(c.contraste);
  const n = k + Math.abs(c.brillo) / 50;
  if (c.brillo === 0) {
    if (c.contraste !== 0) pasos.push(`contrast(${n4(k)})`);
  } else {
    const recta = `brightness(${n4(k / n)}) contrast(${n4(n)})`;
    pasos.push(c.brillo > 0 ? `invert(1) ${recta} invert(1)` : recta);
  }
  return pasos.join(' ');
}

const byte = (n: number): number => Math.min(255, Math.max(0, Math.round(n)));

/** El mismo color corregido: cada canal, de 0 a 255. */
export function corregirPixel(
  c: Correccion,
  r: number,
  g: number,
  b: number,
): [number, number, number] {
  if (c.color === 'sepia')
    [r, g, b] = [
      byte(0.393 * r + 0.769 * g + 0.189 * b),
      byte(0.349 * r + 0.686 * g + 0.168 * b),
      byte(0.272 * r + 0.534 * g + 0.131 * b),
    ];
  else if (c.color) {
    const gris = byte(0.2126 * r + 0.7152 * g + 0.0722 * b);
    r = g = b = c.color === 'gray' ? gris : gris >= 128 ? 255 : 0;
  }
  const k = pendiente(c.contraste);
  const luz = (v: number): number => byte((v - 127.5) * k + 127.5 + c.brillo * 2.55);
  return [luz(r), luz(g), luz(b)];
}
