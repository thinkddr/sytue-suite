/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los estilos propios de un documento: los que crea quien escribe, con su nombre. Es el gemelo de
 * `estilos_propios.go` (la app nativa y los ficheros de Word y ODF), con los mismos vectores
 * (`test/vectores/docus-estilos.json`); allí está contado el porqué de la forma.
 *
 *   - la definición va en una capa vacía al principio, `div[data-sytue-styles="[…]"]`;
 *   - cada párrafo o tramo lleva `data-sytue-style="id"` y, en su `style`, lo que el estilo dice.
 *
 * Aquí solo hay funciones sobre nodos sueltos; la selección, deshacer y el folio son de
 * canvas/estilos.ts.
 */

export type TipoDeEstilo = 'p' | 'c';

/** Una definición. `based` es otro propio del mismo tipo o, en los de párrafo, uno de siempre;
 *  `next`, el del párrafo que nace detrás con Intro ('' es el mismo); `css`, lo que cambia. Con el
 *  `id` de uno de siempre es ese, cambiado en este documento: no se basa en ninguno (`based` '') y
 *  su `css` es lo que cambia frente al que trae el editor. */
export interface EstiloPropio {
  id: string;
  name: string;
  type: TipoDeEstilo;
  based: string;
  next: string;
  css: string;
}

export const CAPA_ESTILOS = 'data-sytue-styles';
export const ATRIBUTO_ESTILO = 'data-sytue-style';

/** Los de párrafo que trae el editor, con su valor en la cinta. */
export const ESTILOS_BASE = [
  'p',
  'title',
  'subtitle',
  'h1',
  'h2',
  'h3',
  'h4',
  'h5',
  'h6',
  'blockquote',
] as const;
export type EstiloBase = (typeof ESTILOS_BASE)[number];
export const esEstiloBase = (id: string): id is EstiloBase =>
  (ESTILOS_BASE as readonly string[]).includes(id);

const MAX_ESTILOS = 200;
const MAX_NOMBRE = 80;
const LARGO = 256 << 10;

/* ---------- CSS ---------- */

type Declaracion = [string, string];

const NUM = String.raw`-?\d{1,4}(?:\.\d{1,4})?`;
const COLOR = String.raw`(?:#[0-9a-f]{3}|#[0-9a-f]{6}|rgb\(\d{1,3}, ?\d{1,3}, ?\d{1,3}\))`;
const MEDIDA = `(?:0|${NUM}(?:px|pt|em|cm))`;
const BORDE = `(?:none|${NUM}(?:px|pt) (?:solid|dashed|dotted|double) ${COLOR})`;

const de = (letra: boolean, valor: string) => ({ letra, re: new RegExp(`^(?:${valor})$`, 'iu') });
const MARGEN = de(false, MEDIDA);
const DE_BORDE = de(false, BORDE);

/** Qué valores admite cada propiedad y si es de la letra (vale en los dos tipos) o del párrafo. */
const PROPIEDADES: ReadonlyMap<string, { letra: boolean; re: RegExp }> = new Map(
  Object.entries({
    'font-family': de(true, String.raw`[\p{L}\p{N} ,'"._+\-]{1,200}`),
    'font-size': de(true, `${NUM}(?:px|pt|em|%)|(?:xx?-)?small|medium|large|(?:xx?x?-)large`),
    'font-weight': de(true, 'normal|bold|[1-9]00'),
    'font-style': de(true, 'normal|italic'),
    'text-decoration': de(
      true,
      'none|underline|line-through|underline line-through|line-through underline',
    ),
    'font-variant': de(true, 'normal|small-caps'),
    'text-transform': de(true, 'none|uppercase'),
    'letter-spacing': de(true, `normal|${MEDIDA}`),
    color: de(true, COLOR),
    'background-color': de(true, `transparent|${COLOR}`),
    'text-align': de(false, 'left|center|right|justify|start|end'),
    'line-height': de(false, `normal|${NUM}(?:px|pt|em|%)?`),
    'margin-top': MARGEN,
    'margin-right': MARGEN,
    'margin-bottom': MARGEN,
    'margin-left': MARGEN,
    'text-indent': MARGEN,
    'break-after': de(false, 'auto|avoid'),
    'break-inside': de(false, 'auto|avoid'),
    'break-before': de(false, 'auto|page'),
    orphans: de(false, '[12]'),
    widows: de(false, '[12]'),
    padding: de(false, `${MEDIDA}(?: ${MEDIDA}){0,3}`),
    border: DE_BORDE,
    'border-top': DE_BORDE,
    'border-right': DE_BORDE,
    'border-bottom': DE_BORDE,
    'border-left': DE_BORDE,
  }),
);

const COLORES = /rgb\(\s*\d{1,3}\s*,\s*\d{1,3}\s*,\s*\d{1,3}\s*\)|#[0-9a-f]{3,6}\b/gi;

/** #RRGGBB, o '' si no es un color. */
function hex(c: string): string {
  const corto = /^#([0-9a-f])([0-9a-f])([0-9a-f])$/i.exec(c);
  if (corto)
    return `#${corto[1]!.repeat(2)}${corto[2]!.repeat(2)}${corto[3]!.repeat(2)}`.toUpperCase();
  if (/^#[0-9a-f]{6}$/i.test(c)) return c.toUpperCase();
  const n = (/^rgb\(([^)]*)\)$/i.exec(c)?.[1] ?? '').split(',').map(Number);
  if (n.length !== 3 || n.some((x) => !(x >= 0 && x <= 255))) return '';
  return `#${n.map((x) => x.toString(16).padStart(2, '0')).join('')}`.toUpperCase();
}

/** Un valor escrito siempre igual: en minúsculas (menos una fuente) y con los colores en #RRGGBB. */
function canonico(prop: string, v: string): string {
  const junto = v.trim().replace(/\s+/g, ' ');
  if (prop === 'font-family') return junto;
  return junto.toLowerCase().replace(COLORES, (c) => hex(c) || c);
}

const PX: Readonly<Record<string, number>> = { px: 1, pt: 96 / 72, cm: 96 / 2.54 };

/** Una medida en px, pt o cm, en px; null si no lo es. */
export function pxDeLargo(v: string): number | null {
  const m = /^(-?\d+(?:\.\d+)?)(px|pt|cm)$/.exec(v.trim());
  return m ? Number(m[1]) * PX[m[2]!]! : null;
}

/** Lo que se compara de un valor: «14pt» y «18.67px» son lo mismo, y también «bold» y 700. */
function clave(prop: string, v: string): string {
  if (prop === 'font-family')
    return v
      .split(',')[0]!
      .trim()
      .replace(/^["']+|["']+$/g, '')
      .toLowerCase();
  const c = canonico(prop, v);
  if (prop === 'font-weight') return c === 'bold' ? '700' : c === 'normal' ? '400' : c;
  if (c === 'line-through underline') return 'underline line-through';
  return c
    .split(' ')
    .map((p) => {
      if (p === '0' && prop !== 'line-height') return '0px';
      const px = pxDeLargo(p);
      return px === null ? p : `${Math.floor(px * 10 + 0.5) / 10}px`;
    })
    .join(' ');
}

const mismo = (prop: string, a: string, b: string): boolean => clave(prop, a) === clave(prop, b);

const valorDe = (ds: readonly Declaracion[], prop: string): string | undefined =>
  ds.find(([k]) => k === prop)?.[1];

function poner(ds: Declaracion[], prop: string, v: string): Declaracion[] {
  const d = ds.find(([k]) => k === prop);
  if (d) d[1] = v;
  else ds.push([prop, v]);
  return ds;
}

const LADOS = ['margin-top', 'margin-right', 'margin-bottom', 'margin-left'] as const;
const REPARTO = [
  [0, 0, 0, 0],
  [0, 1, 0, 1],
  [0, 1, 2, 1],
  [0, 1, 2, 3],
] as const;

/** Las declaraciones de un `style`: la última de cada propiedad, con `margin` en sus cuatro lados y
 *  `text-decoration-line` como `text-decoration`. */
export function leerCss(css: string): Declaracion[] {
  const out: Declaracion[] = [];
  for (const d of css.split(';')) {
    const i = d.indexOf(':');
    const prop = d.slice(0, Math.max(i, 0)).trim().toLowerCase();
    const v = d.slice(i + 1).trim();
    if (!prop || !v) continue;
    if (prop === 'text-decoration-line') poner(out, 'text-decoration', v);
    else if (prop === 'margin') {
      const f = v.split(/\s+/);
      if (f.length <= 4)
        LADOS.forEach((lado, k) => poner(out, lado, f[REPARTO[f.length - 1]![k]!]!));
    } else poner(out, prop, v);
  }
  return out;
}

export const escribirCss = (ds: readonly Declaracion[]): string =>
  ds.map(([k, v]) => `${k}: ${v};`).join(' ');

/** Lo que un estilo de ese tipo admite de unas declaraciones, en su forma canónica. */
export function cssDeEstilo(css: string, tipo: TipoDeEstilo): string {
  const out: Declaracion[] = [];
  for (const [k, crudo] of leerCss(css)) {
    const p = PROPIEDADES.get(k);
    const v = canonico(k, crudo);
    if (p && (p.letra || tipo === 'p') && p.re.test(v)) poner(out, k, v);
  }
  return escribirCss(out);
}

/* ---------- La lista de estilos ---------- */

export const nombreDeEstilo = (s: string): string =>
  Array.from(
    s
      .replace(/\p{Cc}/gu, ' ')
      .trim()
      .replace(/\s+/g, ' '),
  )
    .slice(0, MAX_NOMBRE)
    .join('')
    .trim();

export const estiloPorId = (es: readonly EstiloPropio[], id: string): EstiloPropio | undefined =>
  es.find((e) => e.id === id);

const deParrafo = (es: readonly EstiloPropio[], id: string): boolean =>
  estiloPorId(es, id)?.type === 'p';

const texto = (v: unknown): string | null =>
  v === undefined || v === null ? '' : typeof v === 'string' ? v : null;

/** Lee la capa con cuidado: viene de un documento compartido. Lo que no vale se quita, y una base
 *  que no existe, que es de otro tipo o que cierra un ciclo pasa a ser la de siempre. */
export function leerEstilos(capa: string): EstiloPropio[] {
  let crudos: unknown = null;
  try {
    crudos = capa.length > LARGO ? null : JSON.parse(capa);
  } catch {
    /* rota: sin estilos */
  }
  const out: EstiloPropio[] = [];
  for (const c of Array.isArray(crudos) ? (crudos as unknown[]) : []) {
    if (typeof c !== 'object' || c === null || out.length === MAX_ESTILOS) continue;
    const r = c as Record<string, unknown>;
    const [id, name, type, based, next, css] = [r.id, r.name, r.type, r.based, r.next, r.css].map(
      texto,
    );
    if (id == null || name == null || based == null || next == null || css == null) continue;
    const nombre = nombreDeEstilo(name);
    if (!/^[A-Za-z0-9_-]{1,64}$/.test(id) || estiloPorId(out, id) || !nombre) continue;
    if (type !== 'p' && (type !== 'c' || esEstiloBase(id))) continue;
    out.push({ id, name: nombre, type, based, next, css: cssDeEstilo(css, type) });
  }
  return enOrden(out);
}

/** Repara las referencias entre estilos. */
export function enOrden(es: EstiloPropio[]): EstiloPropio[] {
  for (const e of es) {
    if (!valeDeBase(es, e)) e.based = e.type === 'c' || esEstiloBase(e.id) ? '' : 'p';
    if (e.type === 'c' || (!esEstiloBase(e.next) && !deParrafo(es, e.next)) || e.next === e.id)
      e.next = '';
  }
  return es;
}

export function valeDeBase(es: readonly EstiloPropio[], e: EstiloPropio): boolean {
  const fin = (b: string): boolean => b === '' || esEstiloBase(b);
  if (esEstiloBase(e.id)) return e.based === '';
  if (fin(e.based)) return (e.based === '') === (e.type === 'c');
  let b = estiloPorId(es, e.based);
  for (let pasos = 0; b && pasos <= es.length; pasos += 1) {
    if (b.type !== e.type || b.id === e.id) return false;
    if (fin(b.based)) return true;
    b = estiloPorId(es, b.based);
  }
  return false;
}

/** El estilo de siempre en el que acaba basándose ('' en uno de carácter). */
export function raizDe(es: readonly EstiloPropio[], id: string): string {
  let cur = id;
  for (let i = 0; i <= es.length && !esEstiloBase(cur); i += 1) {
    const e = estiloPorId(es, cur);
    if (!e) break;
    cur = e.based;
  }
  return cur;
}

/** Título y Subtítulo del documento son párrafos con su letra; los demás de siempre, su etiqueta. */
const FIRMAS: Readonly<Record<string, string>> = {
  title: 'font-size: 28pt; font-weight: 700;',
  subtitle: 'font-size: 14pt; color: #475569;',
};

/** Todas las declaraciones de un estilo, con las que hereda. */
export function declaracionesDe(es: readonly EstiloPropio[], id: string): Declaracion[] {
  const e = estiloPorId(es, id);
  if (!e) return leerCss(FIRMAS[id] ?? '');
  const out = declaracionesDe(...deDondeHereda(es, e));
  for (const [k, v] of leerCss(e.css)) poner(out, k, v);
  return out;
}

/** Los demás estilos y, entre ellos, el que da a `e` lo que él no dice: el suyo o, en uno de siempre
 *  cambiado, el mismo como lo trae el editor. */
const deDondeHereda = (es: readonly EstiloPropio[], e: EstiloPropio): [EstiloPropio[], string] => [
  es.filter((x) => x.id !== e.id),
  esEstiloBase(e.id) ? e.id : e.based,
];

const TALLAS_TITULO = ['24pt', '18pt', '14.04pt', '12pt', '11.04pt', '10.2pt'] as const;

/** Lo que un estilo de siempre da sin decirlo en el `style`: es de su etiqueta en el folio. */
function implicito(raiz: string, prop: string): string {
  if (raiz === '') return ''; // uno de carácter no dice nada de lo que no pone
  const nivel = /^h[1-6]$/.test(raiz) ? Number(raiz[1]) : 0;
  switch (prop) {
    case 'font-size':
      return TALLAS_TITULO[nivel - 1] ?? '12pt';
    case 'font-weight':
      return nivel === 1 ? '700' : nivel ? '600' : '400';
    case 'font-style':
      return raiz === 'blockquote' ? 'italic' : 'normal';
    case 'text-decoration':
      return 'none';
    case 'text-align':
      return 'left';
    case 'line-height':
      return '1.5';
    default:
      return '';
  }
}

/** Lo que vale una propiedad en un estilo, con lo que hereda y lo que le da su etiqueta; '' es que
 *  ninguno la dice. */
export const valorDeEstilo = (es: readonly EstiloPropio[], id: string, prop: string): string =>
  valorDe(declaracionesDe(es, id), prop) ?? implicito(raizDe(es, id), prop);

/** El CSS de un estilo con una propiedad cambiada; '' es dejarla como en su base. Lo que queda igual
 *  que en la base no se escribe: si cambia la base, cambia con ella. */
export function conValor(
  es: readonly EstiloPropio[],
  e: EstiloPropio,
  prop: string,
  v: string,
): string {
  const ds = leerCss(e.css).filter(([k]) => k !== prop);
  const nuevo = valorDe(leerCss(cssDeEstilo(`${prop}:${v}`, e.type)), prop);
  const base = valorDeEstilo(...deDondeHereda(es, e), prop);
  const neutro = base === '' && /^(?:400|normal|none)$/.test(nuevo ?? '');
  if (nuevo !== undefined && !neutro && (base === '' || !mismo(prop, base, nuevo)))
    ds.push([prop, nuevo]);
  return escribirCss(ds);
}

/** Los identificadores que el .docx exportado ya usa. */
const DE_WORD = /^(?:normal|bodytext|quote|listparagraph|heading[1-6])$/i;

/** Un identificador libre para un estilo con ese nombre: el que tendrá también en Word. */
export function nuevoId(es: readonly EstiloPropio[], nombre: string): string {
  let id = nombre
    .normalize('NFD')
    .replace(/[^A-Za-z0-9]/g, '')
    .slice(0, 40);
  if (!id || esEstiloBase(id.toLowerCase()) || DE_WORD.test(id)) id = `Estilo${id}`;
  let libre = id;
  for (let n = 2; estiloPorId(es, libre); n += 1) libre = `${id}${n}`;
  return libre;
}

/** El de siempre que se va a cambiar: el que ya hay en el documento o uno que aún no cambia nada. */
export const deFabrica = (es: readonly EstiloPropio[], id: EstiloBase): EstiloPropio =>
  estiloPorId(es, id) ?? { id, name: id, type: 'p', based: '', next: '', css: '' };

/** El estilo del párrafo que nace detrás de uno de `s`: el que dice o, sin decirlo, el mismo; detrás
 *  de un título, uno normal. */
export const siguienteDe = (s: EstiloPropio): string =>
  s.next || (esEstiloBase(s.id) && s.id !== 'blockquote' ? 'p' : s.id);

/** Borra un estilo: los que se basaban en él pasan a su base y se quedan con lo que les daba. */
export function sinEstilo(es: readonly EstiloPropio[], id: string): EstiloPropio[] {
  const fuera = estiloPorId(es, id);
  if (!fuera) return [...es];
  if (esEstiloBase(id)) return es.filter((e) => e !== fuera); // vuelve a ser el que trae el editor
  return es
    .filter((e) => e !== fuera)
    .map((e) => {
      const next = e.next === id ? '' : e.next;
      if (e.based !== id) return { ...e, next };
      const ds = leerCss(fuera.css);
      for (const [k, v] of leerCss(e.css)) poner(ds, k, v);
      return { ...e, next, based: fuera.based, css: escribirCss(ds) };
    });
}

/* ---------- En el documento ---------- */

/** Lo que guarda la capa de un documento, sin leer; '' si no tiene estilos. */
export const estilosCrudos = (raiz: ParentNode): string =>
  Array.from(raiz.children)
    .find((el) => el.hasAttribute(CAPA_ESTILOS))
    ?.getAttribute(CAPA_ESTILOS) ?? '';

export const estilosDe = (raiz: ParentNode): EstiloPropio[] => leerEstilos(estilosCrudos(raiz));

/** La capa que guarda los estilos, como primer hijo; sin estilos, se quita. */
export function ponerCapaDeEstilos(raiz: HTMLElement, es: readonly EstiloPropio[]): void {
  raiz.querySelectorAll(`:scope > [${CAPA_ESTILOS}]`).forEach((n) => n.remove());
  if (es.length === 0) return;
  const capa = document.createElement('div');
  capa.setAttribute(CAPA_ESTILOS, JSON.stringify(es));
  capa.setAttribute('contenteditable', 'false');
  capa.setAttribute('aria-hidden', 'true');
  raiz.prepend(capa);
}

/** Lo que `ds` dice y el estilo no, o dice de otra manera. */
const sinLoDe = (ds: readonly Declaracion[], estilo: readonly Declaracion[]): Declaracion[] =>
  ds
    .filter(([k, v]) => {
      const suyo = valorDe(estilo, k);
      return suyo === undefined || !mismo(k, suyo, v);
    })
    .map(([k, v]) => [k, v]);

const cssDe = (el: Element): Declaracion[] => leerCss(el.getAttribute('style') ?? '');

function ponerCss(el: Element, ds: readonly Declaracion[]): void {
  if (ds.length > 0) el.setAttribute('style', escribirCss(ds));
  else el.removeAttribute('style');
}

/** Qué estilo de siempre es un bloque, por su etiqueta y, Título y Subtítulo, por su letra. */
export function deSiempre(el: Element): EstiloBase {
  const tag = el.localName;
  if (/^(?:h[1-6]|blockquote)$/.test(tag)) return tag as EstiloBase;
  if (tag === 'p') {
    const ds = cssDe(el);
    for (const id of ['title', 'subtitle'] as const)
      if (sinLoDe(leerCss(FIRMAS[id]!), ds).length === 0) return id;
  }
  return 'p';
}

/** El estilo de un bloque: su identificador, si lleva uno propio y está definido, o el de siempre. */
export function estiloDeBloque(es: readonly EstiloPropio[], el: Element): string {
  const id = el.getAttribute(ATRIBUTO_ESTILO) ?? '';
  return deParrafo(es, id) ? id : deSiempre(el);
}

function etiquetaCambiada(tag: string): keyof HTMLElementTagNameMap | null {
  switch (tag) {
    case 'p':
      return 'p';
    case 'h1':
      return 'h1';
    case 'h2':
      return 'h2';
    case 'h3':
      return 'h3';
    case 'h4':
      return 'h4';
    case 'h5':
      return 'h5';
    case 'h6':
      return 'h6';
    case 'blockquote':
      return 'blockquote';
    case 'ol':
      return 'ol';
    case 'ul':
      return 'ul';
    case 'th':
      return 'th';
    case 'td':
      return 'td';
    default:
      return null;
  }
}

/** Cambia la etiqueta de un bloque conservando sus atributos y sus nodos. */
export function cambiarEtiqueta(el: HTMLElement, tag: string): HTMLElement {
  const segura = etiquetaCambiada(tag);
  if (!segura || el.localName === segura) return el;
  const n = document.createElement(segura);
  for (const a of Array.from(el.attributes)) n.setAttribute(a.name, a.value);
  n.append(...Array.from(el.childNodes));
  el.replaceWith(n);
  return n;
}

function ponerEtiqueta(el: HTMLElement, raiz: string): HTMLElement {
  if (!/^(?:p|h[1-6]|blockquote)$/.test(el.localName)) return el; // un elemento de lista, una celda
  return cambiarEtiqueta(el, raiz === 'title' || raiz === 'subtitle' ? 'p' : raiz);
}

/**
 * Da a un bloque un estilo de párrafo, propio o de siempre, y devuelve el elemento que queda. Se va
 * lo que decía el que llevaba y llega lo del nuevo, que manda sobre el formato directo de lo mismo.
 */
export function ponerEstilo(
  el: HTMLElement,
  es: readonly EstiloPropio[],
  id: string,
  nuevos: readonly EstiloPropio[] = es,
): HTMLElement {
  if (!deParrafo(nuevos, id) && !esEstiloBase(id)) return el;
  const ds = sinLoDe(cssDe(el), declaracionesDe(es, estiloDeBloque(es, el)));
  el.removeAttribute(ATRIBUTO_ESTILO);
  if (estiloPorId(nuevos, id)) el.setAttribute(ATRIBUTO_ESTILO, id);
  const out = ponerEtiqueta(el, raizDe(nuevos, id));
  for (const [k, v] of declaracionesDe(nuevos, id)) poner(ds, k, v);
  ponerCss(out, ds);
  return out;
}

const desenvolver = (el: Element): void => el.replaceWith(...Array.from(el.childNodes));

/** Quita un estilo de carácter de su tramo, y el tramo si no decía otra cosa. */
export function quitarDeTramo(el: Element, es: readonly EstiloPropio[]): void {
  ponerCss(el, sinLoDe(cssDe(el), declaracionesDe(es, el.getAttribute(ATRIBUTO_ESTILO) ?? '')));
  el.removeAttribute(ATRIBUTO_ESTILO);
  if (el.localName === 'span' && el.attributes.length === 0) desenvolver(el);
}

/**
 * Lleva a todo lo que usa un estilo el cambio de `antes` a `ahora`: lo que el estilo decía pasa a
 * ser lo que dice, y el formato directo se queda. Lo que usaba uno que ya no está pasa al estilo en
 * el que se basaba. `saltar` deja como está lo que no se puede tocar.
 */
export function reaplicarEstilos(
  raiz: ParentNode,
  antes: readonly EstiloPropio[],
  ahora: readonly EstiloPropio[],
  saltar: (el: HTMLElement) => boolean = () => false,
): void {
  raiz.querySelectorAll<HTMLElement>(`[${ATRIBUTO_ESTILO}]`).forEach((el) => {
    const id = el.getAttribute(ATRIBUTO_ESTILO) ?? '';
    const viejo = estiloPorId(antes, id);
    if (!viejo || saltar(el)) return;
    if (!estiloPorId(ahora, id)) {
      if (viejo.type === 'c') quitarDeTramo(el, antes);
      else ponerEstilo(el, antes, viejo.based || id, ahora);
      return;
    }
    reescribir(el, declaracionesDe(antes, id), declaracionesDe(ahora, id));
    const raizNueva = raizDe(ahora, id);
    if (viejo.type === 'p' && raizDe(antes, id) !== raizNueva) ponerEtiqueta(el, raizNueva);
  });
  vestirDeSiempre(raiz, ahora, saltar, antes);
}

const DE_TEXTO = 'p,h1,h2,h3,h4,h5,h6,blockquote,li';

/** Los bloques que son de un estilo de siempre cambiado en el documento y no llevan ninguno de los que
 *  había (`antes`): uno pegado puede traer el de otro documento. */
export function porVestir(
  raiz: ParentNode,
  es: readonly EstiloPropio[],
  antes: readonly EstiloPropio[] = es,
): HTMLElement[] {
  if (!es.some((e) => esEstiloBase(e.id))) return [];
  return Array.from(raiz.querySelectorAll<HTMLElement>(DE_TEXTO)).filter(
    (el) =>
      !estiloPorId(antes, el.getAttribute(ATRIBUTO_ESTILO) ?? '') &&
      estiloPorId(es, deSiempre(el)) !== undefined,
  );
}

/** Les da lo que ese estilo dice ahora; su formato directo se queda. */
export function vestirDeSiempre(
  raiz: ParentNode,
  es: readonly EstiloPropio[],
  saltar: (el: HTMLElement) => boolean = () => false,
  antes: readonly EstiloPropio[] = es,
): void {
  for (const el of porVestir(raiz, es, antes)) {
    if (saltar(el)) continue;
    const id = deSiempre(el);
    el.setAttribute(ATRIBUTO_ESTILO, id);
    reescribir(el, declaracionesDe([], id), declaracionesDe(es, id));
  }
}

function reescribir(
  el: HTMLElement,
  viejas: readonly Declaracion[],
  nuevas: readonly Declaracion[],
): void {
  if (escribirCss(viejas) === escribirCss(nuevas)) return;
  const ds = cssDe(el);
  const out = sinLoDe(ds, viejas);
  for (const [k, v] of nuevas) {
    const decia = valorDe(viejas, k);
    // Formato directo, o quitado a mano de lo que no ha cambiado.
    if (valorDe(out, k) !== undefined) continue;
    if (valorDe(ds, k) === undefined && decia !== undefined && mismo(k, decia, v)) continue;
    out.push([k, v]);
  }
  ponerCss(el, out);
}

/* ---------- Crear un estilo con el formato de lo que hay ---------- */

const DECORA: Readonly<Record<string, Declaracion>> = {
  b: ['font-weight', '700'],
  strong: ['font-weight', '700'],
  i: ['font-style', 'italic'],
  em: ['font-style', 'italic'],
  u: ['text-decoration', 'underline'],
  s: ['text-decoration', 'line-through'],
  strike: ['text-decoration', 'line-through'],
};

const DE_BLOQUE =
  /^(?:p|h[1-6]|blockquote|ul|ol|li|div|section|nav|figure|table|thead|tbody|tfoot|tr|td|th|hr)$/;
const deDentro = (n: Node): n is HTMLElement =>
  n instanceof HTMLElement &&
  !DE_BLOQUE.test(n.localName) &&
  n.getAttribute('contenteditable') !== 'false';

/** `ds` con la letra que pone el elemento en línea `el`. */
function letraDe(ds: readonly Declaracion[], el: Element): Declaracion[] {
  const out: Declaracion[] = ds.map(([k, v]) => [k, v]);
  const color = el.localName === 'font' ? (el.getAttribute('color') ?? '') : '';
  const propias = [
    ...(DECORA[el.localName] ? [DECORA[el.localName]!] : []),
    ...(hex(color) ? [['color', color] as Declaracion] : []),
    ...cssDe(el),
  ];
  for (const [k, suyo] of propias) {
    if (!PROPIEDADES.get(k)?.letra) continue;
    const v = valorDe(out, k);
    const suma =
      k === 'text-decoration' && v !== undefined && v !== 'none' && suyo !== 'none' && v !== suyo;
    poner(out, k, suma ? 'underline line-through' : suyo);
  }
  return out;
}

function letrasDe(
  el: Element,
  ds: readonly Declaracion[],
  ve: (ds: readonly Declaracion[]) => void,
): void {
  el.childNodes.forEach((h) => {
    if (h instanceof Text) {
      if (h.data.trim()) ve(ds);
    } else if (deDentro(h)) letrasDe(h, letraDe(ds, h), ve);
  });
}

/** La letra que comparte todo un texto: la de cada trozo, sin lo que cambia de uno a otro. */
export function comun(letras: readonly (readonly Declaracion[])[]): Declaracion[] {
  const [primera = [], ...resto] = letras;
  return primera
    .filter(([k, v]) =>
      resto.every((ds) => {
        const otro = valorDe(ds, k);
        return otro !== undefined && mismo(k, v, otro);
      }),
    )
    .map(([k, v]) => [k, v]);
}

/** La letra que comparte todo el texto de un bloque, además de la del propio bloque. */
export function letraComun(el: Element): Declaracion[] {
  const letras: (readonly Declaracion[])[] = [];
  letrasDe(el, [], (ds) => letras.push(ds));
  return comun(letras);
}

/** ¿Todo lo que hace el elemento es dar letra de las propiedades `props`? */
export function repiteLetra(el: Element, props: readonly string[]): boolean {
  if (!DECORA[el.localName] && el.localName !== 'span' && el.localName !== 'font') return false;
  if (el.getAttributeNames().some((n) => n !== 'style' && n !== 'color')) return false;
  const letra = letraDe([], el);
  return (
    letra.length > 0 &&
    letra.every(([k]) => props.includes(k)) &&
    cssDe(el).every(([k]) => valorDe(letra, k) !== undefined)
  );
}

/** Parte `el` para que de su texto solo tenga `n`, que está dentro: lo de antes y lo de después
 *  quedan en copias suyas. */
export function aislar(el: Element, n: Node): void {
  for (let hijo = n; hijo !== el;) {
    const padre: Element = hijo.parentElement!;
    const copia = (nodos: Node[]): Element => {
      const c = padre.cloneNode(false) as Element;
      c.removeAttribute('id');
      c.append(...nodos);
      return c;
    };
    const hijos = Array.from(padre.childNodes) as Node[];
    const i = hijos.indexOf(hijo);
    if (i > 0) padre.before(copia(hijos.slice(0, i)));
    if (i < hijos.length - 1) padre.after(copia(hijos.slice(i + 1)));
    hijo = padre;
  }
}

/** La letra de un trozo de texto por los elementos que lo envuelven dentro de su bloque. */
export function letraDeTexto(t: Text): Declaracion[] {
  const envuelven: Element[] = [];
  for (let e = t.parentElement; e && deDentro(e); e = e.parentElement) envuelven.unshift(e);
  return envuelven.reduce<Declaracion[]>(letraDe, []);
}

/** El CSS con el que se ve un bloque: el suyo y la letra que comparte su texto. */
export function formatoDeBloque(el: Element): string {
  const ds = cssDe(el);
  for (const [k, v] of letraComun(el)) poner(ds, k, v);
  return cssDeEstilo(escribirCss(ds), 'p');
}

/** Lo que `css` dice distinto de un estilo: lo propio de otro que se base en él. */
export const frenteA = (es: readonly EstiloPropio[], css: string, base: string): string =>
  escribirCss(sinLoDe(leerCss(css), declaracionesDe(es, base)));

/** Lo que `css` dice distinto de lo que `e` hereda. */
export function loSuyo(es: readonly EstiloPropio[], css: string, e: EstiloPropio): string {
  const [otros, base] = deDondeHereda(es, e);
  return frenteA(otros, css, base);
}

/** Quita del texto de un bloque la letra que comparte entero: pasa a ser la del estilo. */
export function absorberLetra(el: Element): void {
  const letra = letraComun(el);
  if (letra.length > 0) absorber(el, letra);
}

function absorber(el: Element, letra: readonly Declaracion[]): void {
  Array.from(el.childNodes)
    .filter(deDentro)
    .forEach((h) => {
      absorber(h, letra);
      const esta = (k: string): boolean => valorDe(letra, k) !== undefined;
      const marca = DECORA[h.localName];
      if (marca && h.attributes.length === 0 && esta(marca[0])) {
        desenvolver(h);
        return;
      }
      if (h.localName !== 'span' && h.localName !== 'font') return;
      if (h.localName === 'font' && esta('color')) h.removeAttribute('color');
      if (h.hasAttribute('style'))
        ponerCss(
          h,
          cssDe(h).filter(([k]) => !esta(k)),
        );
      if (h.attributes.length === 0) desenvolver(h);
    });
}
