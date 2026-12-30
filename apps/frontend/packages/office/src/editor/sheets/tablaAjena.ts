/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se pega de otro programa. El texto trae lo que se VE: de 1234,5678 con dos decimales,
 * «1.234,57». Si viene de otra hoja de cálculo (Excel, Google Sheets, LibreOffice), su tabla HTML
 * dice además el número entero, qué es texto —un «007»—, y cómo estaba puesto. De una página web
 * solo se toma el texto: sus colores son los de la página.
 *
 * Todo es de fuera: el HTML se analiza sin ejecutarse, y de él solo salen números, textos y
 * estilos por su saneado.
 */
import type { DefaultTreeAdapterMap } from 'parse5';
import { numToCol, textoForzado, valorLiteral } from '@sytue/formula/motor';
import type { CellStyle, NumFmt } from '../types';
import { escribirTexto } from './edicion';
import {
  escapeHtml,
  rawText,
  renderCellHtml,
  sanitizeCellStyle,
  sanitizeNumFmt,
  verCelda,
  type CellParts,
} from './format';
import type { CeldaCopiada } from './operaciones';

type NodoHtml = DefaultTreeAdapterMap['childNode'];
export type ElementoHtml = DefaultTreeAdapterMap['element'];
type PadreHtml = { childNodes: NodoHtml[] };

/** Analiza HTML sin tocar el DOM (ni ejecutar scripts ni pedir imágenes). */
export async function parsearHtml(html: string): Promise<DefaultTreeAdapterMap['document']> {
  const { parse } = await import('parse5');
  return parse(html);
}

export const attrHtml = (el: ElementoHtml, nombre: string): string | null =>
  el.attrs.find((a) => a.name === nombre)?.value ?? null;

export function textoHtml(el: ElementoHtml): string {
  const pendientes: NodoHtml[] = [...el.childNodes].reverse();
  let out = '';
  while (pendientes.length > 0) {
    const n = pendientes.pop()!;
    if ('value' in n) out += n.value;
    else if ('tagName' in n) {
      for (let i = n.childNodes.length - 1; i >= 0; i--) pendientes.push(n.childNodes[i]!);
    }
  }
  return out;
}

export function elementosHtml(raiz: PadreHtml, nombres: ReadonlySet<string>): ElementoHtml[] {
  const out: ElementoHtml[] = [];
  const pendientes: NodoHtml[] = [...raiz.childNodes].reverse();
  while (pendientes.length > 0) {
    const n = pendientes.pop()!;
    if (!('tagName' in n)) continue;
    if (nombres.has(n.tagName)) out.push(n);
    for (let i = n.childNodes.length - 1; i >= 0; i--) pendientes.push(n.childNodes[i]!);
  }
  return out;
}

const primerHijoHtml = (el: ElementoHtml): ElementoHtml | undefined =>
  el.childNodes.find((n): n is ElementoHtml => 'tagName' in n);

export interface Pegado {
  celdas: CeldaCopiada[][];
  /** Las combinadas, contadas desde su esquina. */
  merges: string[];
  /** ¿Trae el formato de las celdas? */
  conFormato: boolean;
}

type Estilo = Map<string, string>;

interface Ajena {
  td: ElementoHtml;
  /** Lo que dice de la celda su clase y su `style`, y lo que envuelve a todo su texto. */
  propio: Estilo;
  marcas: Set<string>;
}

const DE_HOJA =
  /data-sheets-|\bsdval=|google-sheets-html-origin|schemas-microsoft-com:office:excel|(?:Libre|Open)Office/i;

const COLORES: Record<string, string> = {
  black: '#000000',
  windowtext: '#000000',
  white: '#ffffff',
  silver: '#c0c0c0',
  gray: '#808080',
  red: '#ff0000',
  maroon: '#800000',
  yellow: '#ffff00',
  olive: '#808000',
  lime: '#00ff00',
  green: '#008000',
  aqua: '#00ffff',
  teal: '#008080',
  blue: '#0000ff',
  navy: '#000080',
  fuchsia: '#ff00ff',
  purple: '#800080',
};

const dosHex = (n: string): string => Number(n).toString(16).padStart(2, '0');

/** El primer color de un valor de CSS, como #rrggbb. */
function color(valor: string | undefined): string | undefined {
  const v = (valor ?? '').toLowerCase();
  const rgb = /rgb\((\d{1,3}),\s*(\d{1,3}),\s*(\d{1,3})\)/.exec(v);
  if (rgb) return `#${dosHex(rgb[1]!)}${dosHex(rgb[2]!)}${dosHex(rgb[3]!)}`;
  const hex = /#([\da-f]{6}|[\da-f]{3})\b/.exec(v)?.[1];
  if (hex) return `#${hex.length === 3 ? hex.replace(/./g, '$&$&') : hex}`;
  return v
    .split(/\s+/)
    .map((x) => COLORES[x])
    .find((x) => x !== undefined);
}

function declaraciones(css: string, en: Estilo): void {
  for (const m of css.matchAll(/([\w-]+)\s*:\s*((?:"[^"]*"|[^;"])*)/g)) {
    en.set(m[1]!.toLowerCase(), m[2]!.trim());
  }
}

/** Las reglas de su `<style>`, por clase, y las de todas las celdas (`td`). */
function reglasDe(doc: PadreHtml): (selector: string, en: Estilo) => void {
  const reglas = new Map<string, string>();
  for (const st of elementosHtml(doc, new Set(['style']))) {
    let css = textoHtml(st).trim();
    if (css.startsWith('<!--')) css = css.slice(4);
    if (css.endsWith('-->')) css = css.slice(0, -3);
    for (const m of css.matchAll(/([^{}]+)\{([^{}]*)\}/g)) {
      for (const s of m[1]!.split(',')) {
        reglas.set(s.trim(), `${reglas.get(s.trim()) ?? ''};${m[2]!}`);
      }
    }
  }
  return (selector, en) => declaraciones(reglas.get(selector) ?? '', en);
}

const ETIQUETAS: Record<string, string> = {
  b: 'b',
  strong: 'b',
  i: 'i',
  em: 'i',
  u: 'u',
  s: 's',
  strike: 's',
  del: 's',
};

/** La tabla, con cada celda en su columna, y lo que hay que buscar en su `<style>`. */
async function leerTabla(
  html: string,
): Promise<{ filas: (Ajena | undefined)[][]; merges: string[] } | null> {
  if (!DE_HOJA.test(html)) return null;
  const doc = await parsearHtml(html);
  const tablas = elementosHtml(doc, new Set(['table']));
  if (tablas.length !== 1) return null;
  const regla = reglasDe(doc);
  const filas: (Ajena | undefined)[][] = [];
  const merges: string[] = [];
  const ocupada = new Set<string>();
  const cuantas = (td: ElementoHtml, attr: string): number =>
    Math.min(1000, Math.max(1, Math.trunc(Number(attrHtml(td, attr))) || 1));
  elementosHtml(tablas[0]!, new Set(['tr'])).forEach((tr, r) => {
    const fila: (Ajena | undefined)[] = [];
    let c = 0;
    for (const td of elementosHtml(tr, new Set(['td', 'th']))) {
      while (ocupada.has(`${r},${c}`)) c += 1;
      const propio: Estilo = new Map();
      const clases = (attrHtml(td, 'class') ?? '').trim();
      if (clases) for (const clase of clases.split(/\s+/)) regla(`.${clase}`, propio);
      declaraciones(attrHtml(td, 'style') ?? '', propio);
      const marcas = new Set<string>();
      const textoTd = textoHtml(td);
      for (let el = primerHijoHtml(td); el; el = primerHijoHtml(el)) {
        if (textoHtml(el) !== textoTd) break; // solo un trozo del texto
        const marca = ETIQUETAS[el.tagName];
        if (marca) marcas.add(marca);
        const tinta = attrHtml(el, 'color');
        if (tinta) propio.set('color', tinta);
        declaraciones(attrHtml(el, 'style') ?? '', propio);
      }
      fila[c] = { td, propio, marcas };
      const [ancho, alto] = [cuantas(td, 'colspan'), cuantas(td, 'rowspan')];
      if (ancho * alto > 1) {
        merges.push(`${numToCol(c)}${r + 1}:${numToCol(c + ancho - 1)}${r + alto}`);
        for (let i = 1; i < alto; i++)
          for (let j = 0; j < ancho; j++) ocupada.add(`${r + i},${c + j}`);
      }
      c += ancho;
    }
    filas.push(fila);
  });
  return { filas, merges };
}

/** Lo que Google Sheets dice de una celda: 2 es un texto, 3 un número y 4 un booleano. */
function deSheets(td: ElementoHtml, attr: string): Record<string, unknown> {
  try {
    const v: unknown = JSON.parse(attrHtml(td, attr) ?? 'null');
    return v && typeof v === 'object' ? (v as Record<string, unknown>) : {};
  } catch {
    return {};
  }
}

/** El número de la celda entero, y no como se ve. */
function numeroDe(td: ElementoHtml): number | undefined {
  const escrito = attrHtml(td, 'sdval') ?? attrHtml(td, 'x:num') ?? '';
  const n = escrito === '' ? deSheets(td, 'data-sheets-value')['3'] : Number(escrito);
  return typeof n === 'number' && Number.isFinite(n) ? n : undefined;
}

/** `\#\,\#\#0\.00` de Excel es `#,##0.00`. */
const mascaraDeExcel = (v: string): string =>
  v
    .replace(/^"|"$/g, '')
    .replace(/\\([\da-f]{4})\s?/gi, (_, h: string) => String.fromCodePoint(parseInt(h, 16)))
    .replace(/\\(.)/g, '$1');

/** El formato con el que el número se ve como se veía. */
function formatoDe(num: number, texto: string, posibles: (NumFmt | null | undefined)[]) {
  const visto = texto.trim();
  if (verCelda(num) === visto) return null;
  return posibles.find((f) => f && verCelda(num, f) === visto) ?? posibles.find((f) => !!f) ?? null;
}

function bordeDe(e: Estilo): Record<string, unknown> {
  const out: Record<string, unknown> = {};
  for (const lado of ['top', 'right', 'bottom', 'left'] as const) {
    const v = e.get(`border-${lado}`) ?? e.get('border') ?? '';
    const tinta = color(v);
    // #cccccc es la cuadrícula de Google Sheets, no un borde de la celda.
    if (!/solid|dashed|dotted|double/.test(v) || tinta === '#cccccc') continue;
    out[lado[0]!] = true;
    if (tinta && tinta !== '#000000') out[`${lado[0]!}c`] = tinta;
  }
  return out;
}

function estiloDe({ td, propio, marcas }: Ajena): CellStyle | null {
  const tinta = color(propio.get('color'));
  const fondo = color(
    propio.get('background-color') ?? propio.get('background') ?? attrHtml(td, 'bgcolor') ?? '',
  );
  const raya = propio.get('text-decoration') ?? '';
  // Excel lo escribe `double`, `single-accounting` y `double-accounting`.
  const clase = (propio.get('text-underline-style') ?? '').replace(/-accounting$/, 'Accounting');
  const alto = propio.get('vertical-align') ?? attrHtml(td, 'valign') ?? '';
  return sanitizeCellStyle({
    ...(tinta && tinta !== '#000000' ? { color: tinta } : {}),
    ...(fondo && fondo !== '#ffffff' ? { fill: fondo } : {}),
    u: marcas.has('u') || raya.includes('underline'),
    ul: clase,
    s: marcas.has('s') || raya.includes('line-through'),
    ...(alto === 'top' || alto === 'middle' ? { valign: alto } : {}),
    wrap: propio.get('white-space') === 'normal',
    border: bordeDe(propio),
  });
}

/** Con qué va envuelto el texto de la celda. */
function envoltorio(a: Ajena, esNumero: boolean): Omit<CellParts, 'inner'> {
  const peso = a.propio.get('font-weight') ?? '';
  const lado = a.propio.get('text-align') ?? attrHtml(a.td, 'align') ?? '';
  return {
    b: a.marcas.has('b') || peso === 'bold' || Number(peso) >= 600,
    i: a.marcas.has('i') || a.propio.get('font-style') === 'italic',
    // Los números ya van a la derecha.
    align: lado === 'center' || (lado === 'right' && !esNumero) ? lado : '',
  };
}

function celdaDe(texto: string, a: Ajena | undefined, deLibre: boolean): CeldaCopiada {
  const { html, formato } = escribirTexto(texto, '', undefined);
  let raw = rawText(html);
  let fmt = formato ?? null;
  if (a && raw !== '') {
    const tipo = deSheets(a.td, 'data-sheets-value')['1'];
    const mascara = mascaraDeExcel(a.propio.get('mso-number-format') ?? '');
    const num = numeroDe(a.td);
    if (tipo === 4) {
      raw = deSheets(a.td, 'data-sheets-value')['4'] ? 'TRUE' : 'FALSE';
      fmt = null;
    } else if (tipo === 2 || mascara === '@' || (deLibre && num === undefined)) {
      raw = textoForzado(texto);
      fmt = null;
    } else if (num !== undefined) {
      raw = String(num);
      const suya = deSheets(a.td, 'data-sheets-numberformat')['2'];
      fmt = formatoDe(num, texto, [
        formato,
        sanitizeNumFmt({ id: 'custom', mask: suya ?? mascara }),
      ]);
    }
  }
  const v = valorLiteral(raw);
  const num = typeof v === 'number' ? v : null;
  const inner = escapeHtml(raw);
  return {
    raw: a ? renderCellHtml({ ...envoltorio(a, num !== null), inner }) : inner,
    valor: raw,
    num,
    fmt,
    style: a ? estiloDe(a) : null,
  };
}

/** Las celdas que hay que pegar: `grid` es el texto copiado y `html`, su tabla si la trae. */
export async function leerPegado(
  grid: readonly (readonly string[])[],
  html: string,
): Promise<Pegado> {
  const tabla = await leerTabla(html);
  const ancho = Math.max(0, ...grid.map((f) => f.length));
  // Si no casan —filas escondidas, dos zonas a la vez—, el texto es el que manda.
  const casan = tabla?.filas.length === grid.length && tabla.filas.every((f) => f.length <= ancho);
  const deLibre = /(?:Libre|Open)Office/.test(html);
  return {
    celdas: grid.map((fila, r) =>
      fila.map((x, c) => celdaDe(x, casan ? tabla.filas[r]![c] : undefined, deLibre)),
    ),
    merges: casan ? tabla.merges : [],
    conFormato: casan,
  };
}
