/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Una celda con letra distinta en partes de su texto («uno <b>dos</b>»). Gemelo de
 * `celda_tramos.go` (apps/nucleo/formula): los mismos casos, en `test/vectores/calcus-tramos.json`.
 */
import { valorLiteral } from '@sytue/formula/ligero';
import type { CellStyle } from '../types';
import { escapeHtml, parseCell, renderCellHtml, stripHtml } from './format';

/** La letra de un tramo, con los nombres de `CellStyle`. La negrita y la cursiva son las que se ven,
 *  con las del envoltorio de la celda; lo demás, solo lo que el tramo dice. */
export interface LetraTramo {
  b: boolean;
  i: boolean;
  u: boolean;
  s: boolean;
  sup: boolean;
  sub: boolean;
  /** «#RRGGBB»; '' es el de la celda. */
  color: string;
  font: string;
  /** En puntos; 0 es el de la celda. */
  size: number;
}

export interface Tramo extends LetraTramo {
  texto: string;
}

const LISA: LetraTramo = {
  b: false,
  i: false,
  u: false,
  s: false,
  sup: false,
  sub: false,
  color: '',
  font: '',
  size: 0,
};
const CLAVES = Object.keys(LISA) as (keyof LetraTramo)[];
const misma = (a: LetraTramo, b: LetraTramo): boolean => CLAVES.every((k) => a[k] === b[k]);

const ABREN: Record<string, Partial<LetraTramo>> = {
  b: { b: true },
  strong: { b: true },
  i: { i: true },
  em: { i: true },
  u: { u: true },
  ins: { u: true },
  s: { s: true },
  strike: { s: true },
  del: { s: true },
  sup: { sup: true, sub: false },
  sub: { sup: false, sub: true },
  span: {},
  font: {},
};

/** Un color de los que escribe un navegador como «#RRGGBB»; '' si no lo es. */
function colorDeCSS(v: string): string {
  const m = /^rgb\(\s*(\d{1,3})\s*,\s*(\d{1,3})\s*,\s*(\d{1,3})\s*\)$/i.exec(v);
  if (m) {
    const hex = m.slice(1).map((c) => Math.min(Number(c), 255).toString(16).padStart(2, '0'));
    return `#${hex.join('')}`.toUpperCase();
  }
  if (!/^#(?:[0-9a-f]{3}|[0-9a-f]{6})$/i.test(v)) return '';
  return (v.length === 4 ? v.replace(/[0-9a-f]/gi, '$&$&') : v).toUpperCase();
}

/** Un tamaño en puntos; 0 si no va en puntos ni en píxeles. */
function puntosDeCSS(v: string): number {
  const m = /^(\d+(?:\.\d+)?)\s*(pt|px)$/.exec(v);
  const pt = m ? Number(m[1]) * (m[2] === 'px' ? 0.75 : 1) : 0;
  return pt > 0 && pt <= 1000 ? Math.round(pt * 4) / 4 : 0;
}

/** Lo que una declaración de `style` hace con la letra; null si no es de aquí. */
function declaracion(k: string, v: string, antes: LetraTramo): Partial<LetraTramo> | null {
  const bajo = v.toLowerCase();
  switch (k) {
    case 'color': {
      const color = colorDeCSS(v);
      return color === '' ? null : { color };
    }
    case 'font-weight':
      return { b: bajo === 'bold' || bajo === 'bolder' || Number(bajo) >= 600 };
    case 'font-style':
      return { i: bajo !== 'normal' };
    case 'text-decoration':
    case 'text-decoration-line':
      // Lo que subraya quien lo contiene no lo quita un «none» de dentro.
      return {
        u: antes.u || bajo.includes('underline'),
        s: antes.s || bajo.includes('line-through'),
      };
    case 'vertical-align':
      return { sup: bajo === 'super', sub: bajo === 'sub' };
    case 'font-family':
      return { font: (v.split(',')[0] ?? '').trim().replace(/^["']+|["']+$/g, '') };
    case 'font-size': {
      const size = puntosDeCSS(bajo);
      return size > 0 ? { size } : null;
    }
    default:
      return null;
  }
}

const EXTRA = /&(?!(?:amp|lt|gt|quot|nbsp);)/;

/** Los tramos del texto de una celda, que juntos dan `stripHtml`, y si se ha entendido todo su HTML:
 *  con una etiqueta, un atributo o una entidad que no son de aquí, reescribirla sería adivinar. */
export function leerTramos(html: string): { tramos: Tramo[]; entendida: boolean } {
  const p = parseCell(html);
  const tramos: Tramo[] = [];
  const abiertos: { etiqueta: string; antes: LetraTramo }[] = [];
  let letra: LetraTramo = { ...LISA, b: p.b, i: p.i };
  let entendida = true;
  const poner = (dice: Partial<LetraTramo> | null): void => {
    if (dice) letra = { ...letra, ...dice };
    else entendida = false;
  };
  const abrir = (etiqueta: string, atributos: string): void => {
    abiertos.push({ etiqueta, antes: letra });
    poner(ABREN[etiqueta] ?? null);
    for (const a of atributos.matchAll(/([a-z-]+)\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s"'>]+))/gi)) {
      const nombre = (a[1] ?? '').toLowerCase();
      const valor = stripHtml(a[2] ?? a[3] ?? a[4] ?? '');
      if (nombre === 'style') {
        for (const d of valor.split(';')) {
          const k = d.indexOf(':');
          if (k >= 0)
            poner(declaracion(d.slice(0, k).trim().toLowerCase(), d.slice(k + 1).trim(), letra));
        }
      } else if (etiqueta === 'font' && nombre === 'color')
        poner(declaracion('color', valor, letra));
      else if (etiqueta === 'font' && nombre === 'face')
        poner(declaracion('font-family', valor, letra));
      else entendida = false;
    }
  };
  for (const [k, trozo] of p.inner.split(/(<[^<>]*>)/).entries()) {
    if (trozo === '') continue;
    if (k % 2 === 0) {
      if (EXTRA.test(trozo) || trozo.includes('<')) entendida = false;
      juntar(tramos, { ...letra, texto: stripHtml(trozo) });
      continue;
    }
    const m = /^<(\/?)([a-z][a-z0-9]*)([^>]*)>$/i.exec(trozo);
    const etiqueta = (m?.[2] ?? '').toLowerCase();
    if (etiqueta === 'br') juntar(tramos, { ...letra, texto: '\n' });
    else if (!m) entendida = false;
    else if (m[1] !== '/') abrir(etiqueta, m[3] ?? '');
    else {
      const i = abiertos.findLastIndex((a) => a.etiqueta === etiqueta);
      if (i < 0) entendida = false;
      else letra = abiertos.splice(i)[0]!.antes;
    }
  }
  return { tramos, entendida };
}

function juntar(tramos: Tramo[], t: Tramo): void {
  const ultimo = tramos.at(-1);
  if (t.texto === '') return;
  if (ultimo && misma(ultimo, t)) ultimo.texto += t.texto;
  else tramos.push({ ...t });
}

/** El HTML de una celda con esos tramos: lo inverso de `leerTramos`. Lo que llevan todos en negrita
 *  o en cursiva es el envoltorio de la celda. */
export function htmlDeTramos(align: '' | 'center' | 'right', tramos: readonly Tramo[]): string {
  const juntos: Tramo[] = [];
  for (const t of tramos) juntar(juntos, t);
  const b = juntos.every((t) => t.b);
  const i = juntos.every((t) => t.i);
  const inner = juntos.map((t) => htmlDeTramo({ ...t, b: t.b && !b, i: t.i && !i })).join('');
  return renderCellHtml({ align, b, i, inner });
}

function htmlDeTramo(t: Tramo): string {
  const css: string[] = [];
  if (t.color) css.push(`color: ${t.color}`);
  if (t.font) css.push(`font-family: ${t.font.replace(/["';<>&]/g, '')}`);
  if (t.size > 0) css.push(`font-size: ${t.size}pt`);
  let out = escapeHtml(t.texto);
  if (css.length > 0) out = `<span style="${css.join('; ')};">${out}</span>`;
  for (const e of ['sub', 'sup', 's', 'u', 'i', 'b'] as const)
    if (t[e]) out = `<${e}>${out}</${e}>`;
  return out;
}

/** Los tramos de una celda cuyo texto lleva más de una letra, o una que no cabe en su envoltorio;
 *  null en las demás, que son casi todas, y en la que no se entiende entera. */
export function tramosDistintos(html: string): Tramo[] | null {
  if (!html.includes('<') || !parseCell(html).inner.includes('<')) return null;
  const { tramos, entendida } = leerTramos(html);
  const uno = tramos.length === 1 ? tramos[0] : undefined;
  if (!entendida || (uno && misma(uno, { ...LISA, b: uno.b, i: uno.i }))) return null;
  return tramos;
}

/** La letra de cada carácter. */
const letrasDe = (tramos: readonly Tramo[]): LetraTramo[] =>
  tramos.flatMap(({ texto, ...letra }) => Array.from(texto, () => letra));

/** La celda con otro texto y su formato: el de su envoltorio y, en lo que el texto no cambia, el de
 *  cada tramo. Lo escrito en medio lleva la letra de lo que tiene delante, como al teclear en la
 *  propia celda. */
export function conTexto(html: string, texto: string): string {
  const p = parseCell(html);
  const tramos = tramosDistintos(html);
  if (!tramos || texto.startsWith('=')) return renderCellHtml({ ...p, inner: escapeHtml(texto) });
  const antes = Array.from(stripHtml(html));
  const ahora = Array.from(texto);
  const letras = letrasDe(tramos);
  const corto = Math.min(antes.length, ahora.length);
  let pre = 0;
  while (pre < corto && antes[pre] === ahora[pre]) pre++;
  let suf = 0;
  while (suf < corto - pre && antes.at(-1 - suf) === ahora.at(-1 - suf)) suf++;
  return htmlDeTramos(
    p.align,
    ahora.map((c, i) => {
      const de =
        i < pre
          ? i
          : i >= ahora.length - suf
            ? i - ahora.length + antes.length
            : Math.max(pre - 1, 0);
      return { ...LISA, ...letras[de], texto: c };
    }),
  );
}

/** Cambia la letra de los caracteres [desde, hasta) del texto de una celda. */
export function letraEn(
  html: string,
  desde: number,
  hasta: number,
  cambiar: (l: LetraTramo) => LetraTramo,
): string {
  let i = 0;
  const tramos = leerTramos(html).tramos.flatMap(({ texto, ...letra }) =>
    Array.from(texto, (c) => {
      const dentro = i >= desde && i < hasta;
      i++;
      return { ...(dentro ? cambiar(letra) : letra), texto: c };
    }),
  );
  return htmlDeTramos(parseCell(html).align, tramos);
}

/* ---------- Las órdenes de la cinta ---------- */

type Parche = Partial<Record<keyof CellStyle, unknown>>;

/** Lo que un parche de estilo dice de la letra; null si no dice nada de ella. */
export function letraDelParche(parche: Parche): Partial<LetraTramo> | null {
  const l: Partial<LetraTramo> = {};
  for (const k of ['u', 's', 'sup', 'sub'] as const) if (k in parche) l[k] = parche[k] === true;
  for (const k of ['color', 'font'] as const)
    if (k in parche) l[k] = typeof parche[k] === 'string' ? parche[k] : '';
  if ('size' in parche) l.size = typeof parche.size === 'number' ? parche.size : 0;
  return Object.keys(l).length > 0 ? l : null;
}

/** Lo que lleva un estilo de celda: ponerle uno, o quitárselo, manda sobre todos sus trozos. */
export const LETRA_DE_ESTILO: Partial<LetraTramo> = {
  u: false,
  s: false,
  sup: false,
  sub: false,
  color: '',
  font: '',
  size: 0,
};

/** La letra que pide una orden de la cinta; null si no es de letra. */
export function letraDeLaOrden(cmd: string, valor?: string): Partial<LetraTramo> | null {
  if (cmd === 'bold') return { b: true };
  if (cmd === 'italic') return { i: true };
  if (cmd !== 'style') return null;
  try {
    const parche: unknown = JSON.parse(valor ?? '{}');
    return parche && typeof parche === 'object' ? letraDelParche(parche) : null;
  } catch {
    return null;
  }
}

/** Un trozo elegido del texto de una celda, en caracteres. */
export interface Trozo {
  desde: number;
  hasta: number;
}

/** La celda con otra letra en ese trozo. La negrita, la cursiva y las rayas conmutan: si todo el
 *  trozo la lleva, se quita. */
export function conLetraEnTrozo(html: string, t: Trozo, letra: Partial<LetraTramo>): string {
  const suyas = letrasDe(leerTramos(html).tramos).slice(t.desde, t.hasta);
  const pide = { ...letra };
  for (const k of ['b', 'i', 'u', 's', 'sup', 'sub'] as const)
    if (pide[k]) pide[k] = !suyas.every((l) => l[k]);
  return letraEn(html, t.desde, t.hasta, (l) => ({ ...l, ...pide }));
}

/** ¿Puede llevar ese texto letra por partes? Una fórmula o un número, no. */
export function admiteTrozos(texto: string): boolean {
  return !texto.startsWith('=') && typeof valorLiteral(texto) === 'string';
}

/** La celda sin lo que sus trozos dicen de la letra que se acaba de poner a la celda entera, como
 *  Excel: si no, la palabra en rojo seguiría en rojo. */
export function sinLetraPropia(html: string, letra: Partial<LetraTramo>): string {
  if (!tramosDistintos(html)) return html;
  const { b, i, ...resto } = letra;
  const pone: Partial<LetraTramo> = {};
  if (b !== undefined) pone.b = b;
  if (i !== undefined) pone.i = i;
  for (const k of ['u', 's', 'sup', 'sub'] as const) if (resto[k] === false) pone[k] = false;
  if (resto.color !== undefined) pone.color = '';
  if (resto.font !== undefined) pone.font = '';
  if (resto.size !== undefined) pone.size = 0;
  return letraEn(html, 0, Infinity, (l) => ({ ...l, ...pone }));
}

/** `sinLetraPropia` en las celdas que diga `dentro`; el mismo mapa si no cambia ninguna. */
export function sinLetraEnTrozos(
  cells: Record<string, string>,
  dentro: (ref: string) => boolean,
  letra: Partial<LetraTramo>,
): Record<string, string> {
  const cambian = Object.entries(cells).flatMap(([ref, html]) => {
    if (!html.includes('<') || !dentro(ref)) return [];
    const nuevo = sinLetraPropia(html, letra);
    return nuevo === html ? [] : [[ref, nuevo] as const];
  });
  return cambian.length > 0 ? { ...cells, ...Object.fromEntries(cambian) } : cells;
}
