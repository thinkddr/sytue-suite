/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Buscar y reemplazar en toda la presentación: el texto de las cajas (tablas incluidas),
 * los elementos de los diagramas y las notas del ponente, diapositiva a diapositiva y en el
 * orden en que se leen. Ni el patrón ni los datos de los gráficos.
 *
 * El HTML de una caja se recorre como texto —etiquetas por un lado, letras por otro— y no
 * por el DOM: así una palabra a medias en negrita se encuentra, reemplazar no toca más que
 * esas letras, y la app nativa hace exactamente lo mismo (`apps/fyne/diapos/buscar.go`, con
 * los casos de test/vectores/diapos-funciones.json).
 */
import { matchIndices, type MatchOptions } from '../canvas/exec';
import { ATRIBUTO_ECUACION } from '../ecuaciones';
import type { Slide, SlideBox } from '../types';

/** Etiquetas que cortan el texto: lo de antes y lo de después no son la misma línea. */
const CORTE =
  /^<\/?(?:p|div|h[1-6]|li|ul|ol|table|thead|tbody|tfoot|tr|td|th|blockquote|pre|br|hr)\b/i;
export const TROZO = /<(?:"[^"]*"|'[^']*'|[^>"'])*>|[^<]+|</g;
const ENTIDADES: Readonly<Record<string, string>> = {
  amp: '&',
  lt: '<',
  gt: '>',
  quot: '"',
  apos: "'",
  nbsp: '\u00a0',
};

export function letras(crudo: string): string {
  return crudo.replace(/&(#x[0-9a-f]{1,6}|#[0-9]{1,7}|[a-z]+);/gi, (todo, e: string) => {
    if (e[0] !== '#') return ENTIDADES[e.toLowerCase()] ?? todo;
    const n = /^#x/i.test(e) ? parseInt(e.slice(2), 16) : Number(e.slice(1));
    return n > 0 && n <= 0x10ffff && (n < 0xd800 || n > 0xdfff) ? String.fromCodePoint(n) : todo;
  });
}

/** Las letras, escapadas para volver al HTML. */
export const escapar = (texto: string): string =>
  texto
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('\u00a0', '&nbsp;');

interface Trozo {
  crudo: string;
  /** Sus letras; null si es una etiqueta. */
  texto: string | null;
  /** Dónde empieza en el texto de la caja. */
  en: number;
}

function trocear(html: string): { trozos: Trozo[]; texto: string } {
  const trozos: Trozo[] = [];
  let texto = '';
  for (const crudo of html.match(TROZO) ?? []) {
    const etiqueta = crudo.length > 1 && crudo.startsWith('<');
    if (etiqueta && CORTE.test(crudo) && texto !== '' && !texto.endsWith('\n')) texto += '\n';
    const suyo = etiqueta ? null : letras(crudo);
    trozos.push({ crudo, texto: suyo, en: texto.length });
    texto += suyo ?? '';
  }
  return { trozos, texto };
}

/** El texto de un HTML, con un salto entre párrafos, celdas y líneas. */
export const textoDeHtml = (html: string): string => trocear(html).texto;

/** Cambia `[desde, hasta)` del texto de un HTML por `por`, con el formato de su primera letra. Una
 *  ecuación se queda como está: lo que se lee de ella sale de su LaTeX. */
export function sustituirEnHtml(html: string, desde: number, hasta: number, por: string): string {
  let pendiente: string | null = por;
  return trocear(html)
    .trozos.map(({ crudo, texto, en }, i, todos) => {
      if (texto === null || en >= hasta || en + texto.length <= desde) return crudo;
      if (todos[i - 1]?.crudo.includes(ATRIBUTO_ECUACION)) return crudo;
      const nuevo =
        texto.slice(0, Math.max(0, desde - en)) + (pendiente ?? '') + texto.slice(hasta - en);
      pendiente = null;
      return escapar(nuevo);
    })
    .join('');
}

/** Dónde está un texto: en una caja, en el elemento `item` de su diagrama o en las notas. */
export interface Lugar {
  slide: number;
  box?: string;
  item?: number;
}
export interface Hallazgo extends Lugar {
  desde: number;
  hasta: number;
}

/** Tope de coincidencias, el mismo que en el folio y en la hoja. */
const TOPE = 500;

function lugaresDe(s: Slide, i: number): { lugar: Lugar; texto: string }[] {
  const out: { lugar: Lugar; texto: string }[] = [];
  for (const b of s.boxes) {
    if (b.html) out.push({ lugar: { slide: i, box: b.id }, texto: textoDeHtml(b.html) });
    b.smartart?.items.forEach((it, item) =>
      out.push({ lugar: { slide: i, box: b.id, item }, texto: it.text }),
    );
  }
  if (s.notes) out.push({ lugar: { slide: i }, texto: s.notes });
  return out;
}

export function buscarEnDiapos(
  slides: readonly Slide[],
  consulta: string,
  opts: MatchOptions = {},
): Hallazgo[] {
  const out: Hallazgo[] = [];
  if (consulta === '') return out;
  slides.forEach((s, i) => {
    for (const { lugar, texto } of lugaresDe(s, i))
      for (const [desde, hasta] of matchIndices(texto, consulta, opts))
        if (out.length < TOPE) out.push({ ...lugar, desde, hasta });
  });
  return out;
}

const mismoLugar = (a: Lugar, b: Lugar): boolean =>
  a.slide === b.slide && a.box === b.box && a.item === b.item;

export const mismoHallazgo = (a: Hallazgo | undefined, b: Hallazgo | undefined): boolean =>
  !!a && !!b && mismoLugar(a, b) && a.desde === b.desde && a.hasta === b.hasta;

function enCaja(b: SlideBox, h: Hallazgo, por: string): SlideBox {
  if (h.item === undefined) return { ...b, html: sustituirEnHtml(b.html, h.desde, h.hasta, por) };
  if (!b.smartart) return b;
  return {
    ...b,
    smartart: {
      ...b.smartart,
      items: b.smartart.items.map((it, k) =>
        k === h.item
          ? { ...it, text: it.text.slice(0, h.desde) + por + it.text.slice(h.hasta) }
          : it,
      ),
    },
  };
}

/** Reemplaza esos hallazgos. De atrás adelante: las posiciones de delante siguen valiendo. */
export function reemplazarEnDiapos(
  slides: readonly Slide[],
  hallazgos: readonly Hallazgo[],
  por: string,
): Slide[] {
  const out = [...slides];
  for (const h of [...hallazgos].reverse()) {
    const s = out[h.slide];
    if (!s) continue;
    if (h.box !== undefined) {
      out[h.slide] = {
        ...s,
        boxes: s.boxes.map((b) => (b.id === h.box ? enCaja(b, h, por) : b)),
      };
      continue;
    }
    const { notes = '', ...resto } = s;
    const nuevas = notes.slice(0, h.desde) + por + notes.slice(h.hasta);
    out[h.slide] = nuevas === '' ? resto : { ...resto, notes: nuevas };
  }
  return out;
}

/** El hallazgo que sigue a `h` después de cambiarlo por algo de `largo` letras; 0 si no hay
 *  más (vuelta al principio). Lo recién escrito no se vuelve a encontrar. */
export function siguienteHallazgo(
  hallazgos: readonly Hallazgo[],
  h: Hallazgo,
  largo: number,
  orden: (l: Lugar) => number,
): number {
  const i = hallazgos.findIndex((x) =>
    mismoLugar(x, h) ? x.desde >= h.desde + largo : orden(x) > orden(h),
  );
  return i === -1 ? 0 : i;
}

/** La posición de cada lugar en el orden de lectura. */
export function ordenDeLugares(slides: readonly Slide[]): (l: Lugar) => number {
  const todos = slides.flatMap((s, i) => lugaresDe(s, i).map((x) => x.lugar));
  return (l) => {
    const i = todos.findIndex((x) => mismoLugar(x, l));
    return i === -1 ? Number.MAX_SAFE_INTEGER : i;
  };
}

/** El trozo `[desde, hasta)` del texto de una caja pintada, para resaltarlo. */
export function rangoEn(caja: HTMLElement, desde: number, hasta: number): Range | null {
  let largo = 0;
  let acabaEnSalto = true;
  const r = document.createRange();
  let abierto = false;
  const corte = (): void => {
    if (!acabaEnSalto) largo += 1;
    acabaEnSalto = true;
  };
  const pasea = (n: Node): boolean => {
    if (n instanceof Text) {
      if (n.data === '') return false;
      if (!abierto && desde < largo + n.data.length) {
        r.setStart(n, Math.max(0, desde - largo));
        abierto = true;
      }
      if (abierto && hasta <= largo + n.data.length) {
        r.setEnd(n, Math.max(0, hasta - largo));
        return true;
      }
      largo += n.data.length;
      acabaEnSalto = n.data.endsWith('\n');
      return false;
    }
    const corta = n instanceof Element && CORTE.test(`<${n.tagName}`);
    if (corta) corte();
    for (const h of Array.from(n.childNodes)) if (pasea(h)) return true;
    if (corta) corte();
    return false;
  };
  for (const h of Array.from(caja.childNodes)) if (pasea(h)) return r;
  return null;
}
