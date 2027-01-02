/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los efectos del texto decorativo: el contorno, la sombra y el resplandor de una letra. En el
 * documento son CSS (`-webkit-text-stroke` y `text-shadow`), y un resplandor es una sombra que no se
 * aparta de su letra. Su espejo es `apps/nucleo/office/efectos`; los vectores comparan los dos.
 */

export const PROP_CONTORNO = '-webkit-text-stroke';
export const PROP_SOMBRA = 'text-shadow';

/** Una muestra de la galería: el color de la letra, su contorno y su sombra. */
export interface MuestraDeEfecto {
  id: string;
  color: string;
  contorno: string;
  sombra: string;
}

/** Las de la galería, en su orden. */
export const MUESTRAS_DE_EFECTO: readonly MuestraDeEfecto[] = [
  { id: 'ink-shadow', color: '#0A0A0A', contorno: '', sombra: '2px 2px 3px #94A3B8' },
  { id: 'ink-outline', color: '#FFFFFF', contorno: '2px #0A0A0A', sombra: '' },
  { id: 'ink-glow', color: '#0A0A0A', contorno: '', sombra: '0 0 6px #F97316' },
  { id: 'blue-shadow', color: '#2563EB', contorno: '', sombra: '2px 2px 0 #94A3B8' },
  { id: 'blue-outline', color: '#FFFFFF', contorno: '2px #2563EB', sombra: '' },
  { id: 'red-outline', color: '#FFFFFF', contorno: '2px #DC2626', sombra: '2px 2px 3px #94A3B8' },
  { id: 'amber-relief', color: '#D97706', contorno: '2px #0A0A0A', sombra: '2px 2px 0 #94A3B8' },
  { id: 'violet-glow', color: '#FFFFFF', contorno: '2px #7C3AED', sombra: '0 0 6px #7C3AED' },
];

/** Lo que pone cada efecto suelto, sin su color. */
const SUELTOS = {
  outline: [PROP_CONTORNO, '2px '],
  shadow: [PROP_SOMBRA, '2px 2px 3px '],
  glow: [PROP_SOMBRA, '0 0 6px '],
} as const;

export type EfectoSuelto = keyof typeof SUELTOS;

/**
 * Las declaraciones de la orden `textEffect`: `none`, una de la galería, o un efecto con su color
 * (`outline:#2563EB`; sin color, lo quita). Un valor vacío quita la propiedad; null, no es una orden.
 */
export function declaracionesDeEfecto(orden: string): [prop: string, valor: string][] | null {
  if (orden === 'none')
    return [
      ['color', ''],
      [PROP_CONTORNO, ''],
      [PROP_SOMBRA, ''],
    ];
  const m = MUESTRAS_DE_EFECTO.find((x) => x.id === orden);
  if (m)
    return [
      ['color', m.color],
      [PROP_CONTORNO, m.contorno],
      [PROP_SOMBRA, m.sombra],
    ];
  const [, cual, color] = /^(outline|shadow|glow):(#[0-9a-f]{6})?$/i.exec(orden) ?? [];
  if (!cual || !Object.hasOwn(SUELTOS, cual)) return null;
  const [prop, medidas] = SUELTOS[cual as EfectoSuelto];
  return [[prop, color ? medidas + color.toUpperCase() : '']];
}

export interface Contorno {
  px: number;
  /** RRGGBB; vacío, el de la letra. */
  color: string;
}

export interface Sombra {
  x: number;
  y: number;
  desenfoque: number;
  /** RRGGBB. */
  color: string;
}

export const COLOR = String.raw`(#[0-9a-f]{3}|#[0-9a-f]{6}|rgb\(\d{1,3}, ?\d{1,3}, ?\d{1,3}\))`;
const MEDIDA = String.raw`(0|-?\d{1,3}(?:\.\d+)?(?:px|pt))`;
const RE_CONTORNO = new RegExp(`^${MEDIDA}(?: (?:currentcolor|${COLOR}))?$`);
const RE_SOMBRA = new RegExp(`^(?:${COLOR} )?${MEDIDA} ${MEDIDA}(?: ${MEDIDA})?(?: ${COLOR})?$`);

const junto = (v: string): string => v.trim().replace(/\s+/g, ' ').toLowerCase();

function enPx(v = '0'): number {
  const n = Number.parseFloat(v) * (v.endsWith('pt') ? 96 / 72 : 1);
  return Math.round(n * 100) / 100;
}

/** Un color ya reconocido, como RRGGBB. */
export function hex(c = ''): string {
  if (c.startsWith('#')) {
    const h = c.slice(1);
    return (h.length === 3 ? h.replace(/./g, '$&$&') : h).toUpperCase();
  }
  return (c.match(/\d+/g) ?? [])
    .map((n) => Math.min(Number(n), 255).toString(16).padStart(2, '0'))
    .join('')
    .toUpperCase();
}

/** Lee un `-webkit-text-stroke`: null si no lo hay o no es de los que escribe un editor. */
export function leerContorno(v: string): Contorno | null {
  const m = RE_CONTORNO.exec(junto(v));
  const px = m ? enPx(m[1]) : 0;
  return px > 0 ? { px, color: hex(m?.[2]) } : null;
}

/** El `-webkit-text-stroke` que escribe el propio elemento, o ''. */
export function contornoEscrito(el: Element): string {
  return (
    /(?:^|;)\s*-webkit-text-stroke\s*:\s*([^;]+)/i.exec(el.getAttribute('style') ?? '')?.[1] ?? ''
  );
}

/** Lee un `text-shadow` de una sola sombra con su color, delante (como lo dice Chrome) o detrás. */
export function leerSombra(v: string): Sombra | null {
  const m = RE_SOMBRA.exec(junto(v));
  if (!m || !m[1] === !m[5]) return null;
  const desenfoque = enPx(m[4]);
  if (desenfoque < 0) return null;
  return { x: enPx(m[2]), y: enPx(m[3]), desenfoque, color: hex(m[1] ?? m[5]) };
}
