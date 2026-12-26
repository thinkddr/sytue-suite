/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los estilos de numeración de una lista y el número de cada elemento. El estilo es el
 * `list-style-type` de la lista, estándar donde CSS lo tiene; los del paréntesis («a)») son
 * `@counter-style` del editor (editor.css) y, donde no se conozcan, el navegador cuenta con
 * cifras. El comienzo es el `value` del elemento, que entiende cualquier versión del editor.
 */

/** `[id del comando, list-style-type]`, en el orden del menú. */
export const ESTILOS_DE_LISTA = [
  ['decimal', ''],
  ['decimal-par', 'sytue-decimal-par'],
  ['lower-alpha', 'lower-alpha'],
  ['lower-alpha-par', 'sytue-lower-alpha-par'],
  ['upper-alpha', 'upper-alpha'],
  ['upper-alpha-par', 'sytue-upper-alpha-par'],
  ['lower-roman', 'lower-roman'],
  ['lower-roman-par', 'sytue-lower-roman-par'],
  ['upper-roman', 'upper-roman'],
] as const;
export type EstiloDeLista = (typeof ESTILOS_DE_LISTA)[number][0];

export const cssDeEstilo = (id: string): string | null =>
  ESTILOS_DE_LISTA.find(([e]) => e === id)?.[1] ?? null;

/** El estilo de una lista numerada; uno que no es del menú cuenta como cifras. */
export const estiloDeLista = (ol: Element | null | undefined): EstiloDeLista => {
  const css = (ol as HTMLElement | null | undefined)?.style?.listStyleType ?? '';
  return ESTILOS_DE_LISTA.find(([, c]) => c !== '' && c === css)?.[0] ?? 'decimal';
};

const ROMANOS: readonly (readonly [number, string])[] = [
  [1000, 'm'],
  [900, 'cm'],
  [500, 'd'],
  [400, 'cd'],
  [100, 'c'],
  [90, 'xc'],
  [50, 'l'],
  [40, 'xl'],
  [10, 'x'],
  [9, 'ix'],
  [5, 'v'],
  [4, 'iv'],
  [1, 'i'],
];

/** «i», «ii»…: hasta 3999, como el `lower-roman` de CSS; fuera, la cifra. */
export function romano(n: number): string {
  if (n < 1 || n > 3999) return String(n);
  let out = '';
  for (const [v, s] of ROMANOS) for (; n >= v; n -= v) out += s;
  return out;
}

/** «a»…«z», «aa»…; por debajo de uno, la cifra. */
export function letras(n: number): string {
  if (n < 1) return String(n);
  let out = '';
  for (let x = n; x > 0; x = Math.floor((x - 1) / 26))
    out = String.fromCharCode(97 + ((x - 1) % 26)) + out;
  return out;
}

/** El rótulo de un número en un estilo: «3.», «c)», «III.». */
export function rotuloDeLista(n: number, estilo: EstiloDeLista): string {
  const base = estilo.replace(/-par$/, '');
  const s = base.endsWith('alpha') ? letras(n) : base.endsWith('roman') ? romano(n) : String(n);
  return (base.startsWith('upper') ? s.toUpperCase() : s) + (estilo.endsWith('-par') ? ')' : '.');
}

/** El número de un elemento: el de su `value`, o el que toca desde el último que lo lleva. */
export function numeroDeElemento(li: HTMLElement): number {
  const lista = li.parentElement;
  let n = Number.parseInt(lista?.getAttribute('start') ?? '1', 10);
  if (Number.isNaN(n)) n = 1;
  n -= 1;
  for (const h of Array.from(lista?.children ?? [])) {
    if (h.tagName !== 'LI') continue;
    const v = Number.parseInt(h.getAttribute('value') ?? '', 10);
    n = Number.isNaN(v) ? n + 1 : v;
    if (h === li) break;
  }
  return n;
}
