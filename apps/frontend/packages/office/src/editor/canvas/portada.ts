/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las portadas prediseñadas de Docus («Insertar → Portada»). Una es texto corriente en la primera página
 * del documento y un salto que dice que lo es (`data-portada`): se escribe encima como en cualquier otra, y
 * se cambia por otra o se quita entera. Como en Word, no lleva el encabezado ni el pie de las demás ni
 * cuenta en su numeración, y en un `.docx` va en su control de contenido «Cover Pages».
 *
 * Los diseños son de `portadas.json` (la publica scripts/sync-office-catalog.sh); el gemelo de la app
 * nativa es `apps/fyne/editor/docus/rico/portada.go`, con los mismos vectores (docus-portadas.json).
 */
import { contraste, leerColor } from '../accesibilidad';
import type { DocsKey } from '../../i18n';
import { margenesPagina, medidasPagina } from '../pagedecor';
import datos from '../portadas.json';
import { placeCaretIn } from './exec';
import { empezarPrimera, leer, numerarPrimera } from './ordenesDeSeccion';
import { claseDe } from './secciones';

export interface Portada {
  id: string;
  labelKey: DocsKey;
  /** Su miniatura: [x, y, ancho, alto, tono] en una hoja de 52×68. */
  dibujo: readonly (readonly [number, number, number, number, 'a' | 't' | 'b'])[];
  html: string;
}

export const PORTADAS = datos as unknown as readonly Portada[];

/** Lo que se escribe en ella. */
export const TEXTOS_DE_PORTADA = ['titulo', 'subtitulo', 'autor', 'fecha', 'organizacion'] as const;
export type TextosDePortada = Record<(typeof TEXTOS_DE_PORTADA)[number], string>;

export const SALTO_DE_PORTADA = '[data-portada]';
/** Lo que ocupa el texto de una portada con el título en dos renglones, en px; los huecos (`{y:30}`) son
 *  partes de lo que queda, y así cabe también en una hoja apaisada. */
const TEXTO = 300;
/** El color sin un título de color del que tomarlo. */
const ACENTO = '#1e40af';
const CAPA =
  '[data-sytue-page],[data-sytue-watermark],[data-sytue-page-border],[data-sytue-styles],' +
  '[data-sytue-mailmerge],section[data-footnotes]';
const TITULOS = 'h1,h2,h3,h4,h5,h6';

/** Los bloques del texto: ni las capas, ni las notas, ni los encabezados y los pies. */
const contenido = (root: Element): Element[] =>
  Array.from(root.children).filter((el) => !claseDe(el) && !el.matches(CAPA));

const saltoDePortada = (root: Element): Element | null =>
  root.querySelector(`:scope>${SALTO_DE_PORTADA}`);
export const tienePortada = (root: Element | null): boolean =>
  root !== null && saltoDePortada(root) !== null;

/** El color de los títulos del documento, que es el de su tema. */
function acentoDe(root: HTMLElement): string {
  for (const el of root.querySelectorAll<HTMLElement>(TITULOS)) {
    const c = leerColor(el.style.color);
    if (c) return `#${c.map((n) => n.toString(16).padStart(2, '0')).join('')}`;
  }
  return ACENTO;
}

const ESCAPES: Record<string, string> = { '&': '&amp;', '<': '&lt;', '>': '&gt;' };

/** El HTML de una portada en una hoja con ese alto para el texto, en px. */
export function htmlDePortada(
  p: Portada,
  textos: Partial<TextosDePortada>,
  alto: number,
  acento: string,
): string {
  const claro = contraste(leerColor(acento)!, [255, 255, 255]) < 4.5;
  const huecos: Record<string, string> = { acento, tinta: claro ? '#0a0a0a' : '#ffffff' };
  for (const k of TEXTOS_DE_PORTADA)
    huecos[k] = (textos[k] ?? '').replace(/[&<>]/g, (c) => ESCAPES[c]!) || '<br>';
  return p.html.replace(/\{(?:y:(\d+)|([a-z]+))\}/g, (_, y: string | undefined, k: string) =>
    y ? String(Math.round((Number(y) * Math.max(alto - TEXTO, 0)) / 100)) : (huecos[k] ?? ''),
  );
}

/** Lo que hay en la portada: lo de delante de su salto que no es una capa, un encabezado ni un pie. */
function quitar(root: HTMLElement, salto: Element): void {
  for (const el of Array.from(root.childNodes)) {
    const suyo = !(el instanceof Element) || !(claseDe(el) || el.matches(CAPA));
    if (suyo) el.remove();
    if (el === salto) break;
  }
}

/** «Portada»: pone la que dice el valor (`{"id":"banda","titulo":"…"}`), en lugar de la que hubiera; sin
 *  valor, la quita. */
export function ordenDePortada(root: HTMLElement, value: string): boolean {
  const antes = saltoDePortada(root);
  if (!value) {
    if (!antes) return false;
    quitar(root, antes);
    empezarPrimera(root, false);
    numerarPrimera(root, 0, 1);
    if (contenido(root).length === 0) root.insertAdjacentHTML('beforeend', '<p><br></p>');
    placeCaretIn(contenido(root)[0]);
    return true;
  }
  let v: Partial<TextosDePortada> & { id?: string };
  try {
    v = JSON.parse(value) as typeof v;
  } catch {
    return false;
  }
  const p = PORTADAS.find((x) => x.id === v.id);
  if (!p) return false;
  if (antes) quitar(root, antes);
  const { pagina } = leer(root)[0]!;
  const [arriba, , abajo] = margenesPagina(pagina);
  const hoja = document.createElement('template');
  hoja.innerHTML =
    htmlDePortada(p, v, medidasPagina(pagina).h - arriba - abajo, acentoDe(root)) +
    '<div data-page-break="" data-portada="" contenteditable="false" ' +
    'style="page-break-after:always;break-after:page;border-top:2px dashed #cbd5e1;margin:1.5em 0"></div>';
  const primero = hoja.content.querySelector('p');
  root.insertBefore(hoja.content, contenido(root)[0] ?? null);
  empezarPrimera(root, true);
  numerarPrimera(root, 1, 0);
  placeCaretIn(primero);
  return true;
}
