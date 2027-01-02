/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las secciones de un documento: tramos con su papel, sus márgenes y sus encabezados. Cada una
 * empieza en una marca, `<div data-sytue-hoja>`, hija directa del folio y que no envuelve nada; lo de
 * antes de la primera es la sección 0, cuyo papel está en la capa de la página (pagedecor.ts).
 *
 * Un encabezado o un pie es de la sección en la que está. Los hay de tres: el normal, el de su primera
 * página (`data-doc-header="first"`, si el normal lleva `data-first-page-different`) y el de las pares
 * (`="even"`). El que una sección no tiene es el de la anterior. Vectores: docus-secciones.json.
 */
import { leerPagina, margenesPagina, medidasPagina } from '../pagedecor';
import type { PageSetup } from '../types';
import { lineasEscritas } from './lineas';

export const MARCA = '[data-sytue-hoja]';
/** Los encabezados y los pies. */
export const REGION = ':scope>[data-doc-header],:scope>[data-doc-footer]';

export const CLASES = ['header', 'footer'] as const;
export type Clase = (typeof CLASES)[number];
export type Cual = 'normal' | 'first' | 'even';
export type Salto = 'pagina' | 'impar' | 'par';

type Regiones = Partial<Record<Cual, HTMLElement>>;

export interface Seccion {
  /** La marca con la que empieza; la primera no tiene. */
  marca: HTMLElement | null;
  salto: Salto;
  pagina: PageSetup;
  /** El número con el que vuelve a empezar la cuenta. */
  desde?: number;
  /** Los que están escritos en ella. */
  propias: Record<Clase, Regiones>;
  /** Los que le valen: los suyos o los de la anterior que los tenga. */
  regiones: Record<Clase, Regiones>;
  /** Si su primera página lleva el suyo (o ninguno). */
  distinta: Record<Clase, boolean>;
}

export const claseDe = (el: Element): Clase | null =>
  CLASES.find((c) => el.hasAttribute(`data-doc-${c}`)) ?? null;

export function cualDe(el: Element, clase: Clase): Cual {
  const v = el.getAttribute(`data-doc-${clase}`);
  return v === 'first' || v === 'even' ? v : 'normal';
}

function saltoDe(marca: Element): Salto {
  const v = marca.getAttribute('data-sytue-hoja');
  return v === 'impar' || v === 'par' ? v : 'pagina';
}

/** El número con el que vuelve a empezar una sección, si lo dice. */
export function desdeDe(marca: Element | null): number | undefined {
  const v = marca?.getAttribute('data-desde') ?? '';
  return /^\d{1,4}$/.test(v) ? Number(v) : undefined;
}

/** Las secciones del documento, en orden; siempre hay una. `pagina` es la de la capa. */
export function seccionesDe(folio: Element, pagina: PageSetup): Seccion[] {
  const nueva = (marca: HTMLElement | null, p: PageSetup): Seccion => {
    const desde = desdeDe(marca);
    return {
      marca,
      salto: marca ? saltoDe(marca) : 'pagina',
      pagina: p,
      ...(desde !== undefined && { desde }),
      propias: { header: {}, footer: {} },
      regiones: { header: {}, footer: {} },
      distinta: { header: false, footer: false },
    };
  };
  const out = [nueva(null, pagina)];
  for (const el of folio.children) {
    if (!(el instanceof HTMLElement)) continue;
    if (el.matches(MARCA)) {
      // El color del papel y el idioma son del documento.
      out.push(
        nueva(el, {
          ...leerPagina(el),
          color: pagina.color,
          lang: pagina.lang,
          guiones: pagina.guiones,
        }),
      );
      continue;
    }
    const clase = claseDe(el);
    // Dos iguales en una sección (se ha borrado la marca que las separaba): vale la primera.
    if (clase) out.at(-1)!.propias[clase][cualDe(el, clase)] ??= el;
  }
  out.forEach((s, i) => {
    for (const clase of CLASES) {
      s.regiones[clase] = { ...out[i - 1]?.regiones[clase], ...s.propias[clase] };
      s.distinta[clase] =
        s.propias[clase].normal?.hasAttribute('data-first-page-different') ?? false;
    }
  });
  return out;
}

/** El encabezado o el pie de una página de la sección, si lleva. */
export function regionEn(
  s: Seccion,
  clase: Clase,
  primera: boolean,
  par: boolean,
): HTMLElement | undefined {
  const { normal, first, even } = s.regiones[clase];
  if (primera && s.distinta[clase]) return first;
  return (par ? even : undefined) ?? normal;
}

const redondo = (n: number): string => String(Math.round(n * 100) / 100);
const ESTILO_MARCA =
  'page-break-before:always;break-before:page;border-top:2px dashed #cbd5e1;margin:1.5em 0';

/** Escribe en una marca su papel. */
export function vestirMarca(marca: Element, p: PageSetup): void {
  const { w, h } = medidasPagina(p);
  marca.setAttribute('data-width', redondo(w));
  marca.setAttribute('data-height', redondo(h));
  marca.setAttribute('data-margins', margenesPagina(p).map(redondo).join(' '));
  if (p.lineas) marca.setAttribute('data-lineas', lineasEscritas(p.lineas));
  else marca.removeAttribute('data-lineas');
}

/** Una marca nueva. El mismo HTML que escriben rico y el importador. */
export function crearMarca(salto: Salto, p: PageSetup): HTMLElement {
  const el = document.createElement('div');
  el.setAttribute('data-sytue-hoja', salto);
  vestirMarca(el, p);
  el.setAttribute('contenteditable', 'false');
  el.setAttribute('style', ESTILO_MARCA);
  return el;
}

/** En qué sección cae un nodo del folio. */
export function indiceDeSeccion(folio: Element, nodo: Node | null): number {
  if (!nodo || !folio.contains(nodo)) return 0;
  let n = 0;
  for (const marca of folio.querySelectorAll(`:scope>${MARCA}`)) {
    if (marca.compareDocumentPosition(nodo) & Node.DOCUMENT_POSITION_PRECEDING) break;
    n++;
  }
  return n;
}
