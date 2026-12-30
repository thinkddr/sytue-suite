/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se hace con las secciones (secciones.ts): partir el documento en dos, el papel de la del
 * cursor y sus encabezados: los de su primera página, los de las pares y vincularlos a la anterior.
 */
import { leerPagina, medidasPagina, paginaHtml } from '../pagedecor';
import type { EditorCommand, PageSetup } from '../types';
import {
  dispatchInput,
  getEditorRoot,
  placeCaretIn,
  ponerCapaDelFolio,
  rangoVivo,
  topChild,
} from './exec';
import { conDeshacer } from './historia';
import {
  leerNumeroDePagina,
  numeroEscrito,
  valorDeNumero,
  type FormatoDePagina,
} from '../numeroPagina';
import {
  CLASES,
  MARCA,
  claseDe,
  crearMarca,
  cualDe,
  indiceDeSeccion,
  seccionesDe,
  vestirMarca,
  type Clase,
  type Cual,
  type Salto,
  type Seccion,
} from './secciones';

/* En línea porque el HTML del folio ES el modelo y viaja a los exports. Con `margen − 30px` la franja
 * cae siempre dentro del margen, también en el estrecho; 96 px de reserva para lo que se exporta sin
 * el editor. */
const BANDA =
  'position:absolute;left:var(--doc-page-margin,96px);right:var(--doc-page-margin,96px);';
const ESTILO: Record<Clase, string> = {
  header:
    `${BANDA}top:calc(var(--doc-page-margin,96px) - 30px);` +
    'display:flex;align-items:flex-end;gap:8px;min-height:20px;padding-bottom:6px;' +
    'border-bottom:1px solid rgba(15,23,42,0.16);font-size:12px',
  footer:
    `${BANDA}bottom:calc(var(--doc-page-margin,96px) - 30px);` +
    'display:flex;align-items:flex-start;gap:8px;min-height:20px;padding-top:6px;' +
    'border-top:1px solid rgba(15,23,42,0.16);font-size:12px',
};

const nuevaRegion = (clase: Clase, cual: Cual): HTMLElement => {
  const el = document.createElement('div');
  el.setAttribute(`data-doc-${clase}`, cual === 'normal' ? '' : cual);
  el.setAttribute('style', ESTILO[clase]);
  return el;
};

export const leer = (root: HTMLElement): Seccion[] =>
  seccionesDe(root, leerPagina(root.querySelector('[data-sytue-page]')));

/** Las secciones del documento y cuál es la del cursor. */
function aqui(root: HTMLElement): { secciones: Seccion[]; i: number; s: Seccion } {
  const secciones = leer(root);
  const i = indiceDeSeccion(root, rangoVivo()?.startContainer ?? null);
  return { secciones, i, s: secciones[i]! };
}

/** Pone una región en su sección: detrás de su marca, los encabezados antes que los pies. */
function colocar(root: HTMLElement, s: Seccion, el: HTMLElement): void {
  const clase = claseDe(el)!;
  // El pie de un documento sin secciones va donde siempre: al final, antes de las notas.
  if (clase === 'footer' && !s.marca && leer(root).length === 1) {
    root.insertBefore(el, root.querySelector(':scope>section[data-footnotes]'));
    return;
  }
  const orden: Cual[] = ['normal', 'first', 'even'];
  const delante = [...CLASES.slice(0, CLASES.indexOf(clase)), clase].flatMap((c) =>
    orden
      .filter((q) => c !== clase || orden.indexOf(q) < orden.indexOf(cualDe(el, clase)))
      .flatMap((q) => s.propias[c][q] ?? []),
  );
  const ultima = delante.filter((x) => x !== el && x.isConnected).at(-1) ?? s.marca;
  if (ultima) ultima.after(el);
  else root.prepend(el);
  s.propias[clase][cualDe(el, clase)] = el;
}

/** El encabezado o el pie normal de esa sección, suyo: si es el de la anterior, una copia. */
function propia(root: HTMLElement, s: Seccion, clase: Clase): HTMLElement {
  const hay = s.propias[clase].normal;
  if (hay) return hay;
  const el = (s.regiones[clase].normal?.cloneNode(true) ??
    nuevaRegion(clase, 'normal')) as HTMLElement;
  el.removeAttribute('data-first-page-different');
  colocar(root, s, el);
  return el;
}

/** Los que tiene la sección; sin ninguno, el encabezado, que es lo que se va a escribir. */
const clasesDe = (s: Seccion): readonly Clase[] => {
  const hay = CLASES.filter((c) => s.regiones[c].normal);
  return hay.length > 0 ? hay : ['header'];
};

const vacia = (el: HTMLElement): boolean =>
  !el.textContent?.trim() && !el.querySelector('img,svg,table');

/** Parte el documento por el cursor: lo de detrás empieza sección, con el mismo papel. */
function partir(root: HTMLElement, salto: Salto): void {
  const { s } = aqui(root);
  const r = rangoVivo();
  const nodo = r?.endContainer;
  let bloque = nodo ? topChild(root, nodo) : null;
  // Desde un encabezado, al final de la sección no se llega: detrás del último texto.
  if (!bloque || claseDe(bloque)) bloque = ultimoTexto(root);
  const marca = crearMarca(salto, s.pagina);
  if (!bloque) root.append(marca);
  else if (r && nodo && bloque.contains(nodo) && /^(?:P|H[1-6])$/.test(bloque.tagName)) {
    const resto = document.createRange();
    resto.setStart(r.endContainer, r.endOffset);
    resto.setEnd(bloque, bloque.childNodes.length);
    const antes = document.createRange();
    antes.selectNodeContents(bloque);
    antes.setEnd(r.endContainer, r.endOffset);
    const algo = (x: Range): boolean =>
      x.toString().trim() !== '' || x.cloneContents().querySelector('img,[data-eq]') !== null;
    if (!algo(resto)) bloque.after(marca);
    else if (!algo(antes)) bloque.before(marca);
    else {
      const otro = bloque.cloneNode(false) as HTMLElement;
      otro.removeAttribute('id');
      otro.append(resto.extractContents());
      bloque.after(marca, otro);
    }
  } else bloque.after(marca);
  // Los encabezados que quedaban detrás son de lo de delante, y lo de detrás los hereda.
  for (const clase of CLASES)
    for (const el of Object.values(s.propias[clase]))
      if (marca.compareDocumentPosition(el) & Node.DOCUMENT_POSITION_FOLLOWING)
        colocar(root, s, el);
  let sigue = marca.nextElementSibling;
  if (!sigue || sigue.matches('[data-sytue-hoja],section[data-footnotes],[data-doc-footer]')) {
    sigue = document.createElement('p');
    sigue.append(document.createElement('br'));
    marca.after(sigue);
  }
  placeCaretIn(sigue);
}

function ultimoTexto(root: HTMLElement): HTMLElement | null {
  const hijos = Array.from(root.children) as HTMLElement[];
  return hijos.findLast((el) => !claseDe(el) && !el.matches('section[data-footnotes]')) ?? null;
}

/**
 * Retroceso al principio de una sección, o Suprimir al final de la de delante: se unen, y manda la de
 * delante; los encabezados y los pies que tuviera la otra se van con su marca. Devuelve si la tecla ya
 * está atendida: también junto a un encabezado o un pie, donde el navegador metería el texto dentro.
 */
export function borrarSalto(root: HTMLElement, atras: boolean): boolean {
  const r = rangoVivo();
  const bloque = r?.collapsed ? topChild(root, r.startContainer) : null;
  if (!r || !bloque || claseDe(bloque) || !/^(?:P|H[1-6]|BLOCKQUOTE|DIV)$/.test(bloque.tagName))
    return false;
  const resto = document.createRange();
  resto.selectNodeContents(bloque);
  if (atras) resto.setEnd(r.startContainer, r.startOffset);
  else resto.setStart(r.startContainer, r.startOffset);
  if (resto.toString() !== '' || resto.cloneContents().querySelector('img,svg,[data-eq]'))
    return false;
  const vecino = (el: Element): Element | null =>
    atras ? el.previousElementSibling : el.nextElementSibling;
  let v = vecino(bloque);
  const pegado = v;
  while (v && claseDe(v)) v = vecino(v);
  if (!v?.matches(MARCA)) return pegado !== v;
  const marca = v;
  conDeshacer(root, () => {
    for (let el = marca.nextElementSibling; el && !el.matches(MARCA);) {
      const sig = el.nextElementSibling;
      if (claseDe(el)) el.remove();
      el = sig;
    }
    marca.remove();
    dispatchInput();
  });
  return true;
}

/** «Primera página distinta»: la primera de la sección lleva los suyos, vacíos hasta escribirlos. */
function alternarPrimera(root: HTMLElement): void {
  const { s } = aqui(root);
  const quitar = s.distinta.header || s.distinta.footer;
  for (const clase of clasesDe(s)) {
    const { first } = s.propias[clase];
    if (quitar) {
      s.propias[clase].normal?.removeAttribute('data-first-page-different');
      // Lo escrito se guarda por si se vuelve a encender.
      if (first && vacia(first)) first.remove();
      continue;
    }
    propia(root, s, clase).setAttribute('data-first-page-different', '');
    if (!s.regiones[clase].first) colocar(root, s, nuevaRegion(clase, 'first'));
  }
}

/** La primera página del documento, sin el encabezado ni el pie de las demás o con ellos otra vez; si tiene
 *  escritos los suyos, se quedan. */
export function empezarPrimera(root: HTMLElement, distinta: boolean): void {
  const { propias } = leer(root)[0]!;
  if (CLASES.some((c) => propias[c].first && !vacia(propias[c].first))) return;
  for (const c of CLASES) {
    propias[c].normal?.toggleAttribute('data-first-page-different', distinta);
    if (!distinta) propias[c].first?.remove();
  }
}

/** «Pares e impares distintas», que es de todo el documento. */
function alternarPares(root: HTMLElement): void {
  const secciones = leer(root);
  const pares = secciones.flatMap((s) => CLASES.flatMap((c) => s.propias[c].even ?? []));
  if (pares.length > 0) {
    for (const el of pares) el.remove();
    return;
  }
  secciones.forEach((s, i) => {
    for (const clase of i === 0 ? clasesDe(s) : CLASES.filter((c) => s.propias[c].normal)) {
      propia(root, s, clase);
      colocar(root, s, nuevaRegion(clase, 'even'));
    }
  });
}

/** «Vincular al anterior»: quita los suyos o, si ya usa los de la anterior, los hace suyos. */
function alternarVinculo(root: HTMLElement): boolean {
  const { i, s } = aqui(root);
  if (i === 0) return false;
  const suyos = CLASES.flatMap((c) => Object.values(s.propias[c]));
  if (suyos.length > 0) {
    for (const el of suyos) el.remove();
    return true;
  }
  hacerSuyos(root, s);
  return true;
}

/** Copia en la sección los encabezados y los pies que usa de la anterior. */
function hacerSuyos(root: HTMLElement, s: Seccion): void {
  for (const clase of clasesDe(s)) {
    propia(root, s, clase);
    const { even } = s.regiones[clase];
    if (even && !s.propias[clase].even) colocar(root, s, even.cloneNode(true) as HTMLElement);
  }
}

const CAMPO = '[data-page-field]';
/** Los números de página de lo que le vale a la sección: su formato es el del primero. */
const camposDe = (s: Seccion): Element[] =>
  CLASES.flatMap((c) => {
    const { normal, first, even } = s.regiones[c];
    return [normal, s.distinta[c] ? first : undefined, even].flatMap((r) =>
      Array.from(r?.querySelectorAll(CAMPO) ?? []),
    );
  });

const formatoDe = (campo: Element | undefined): FormatoDePagina =>
  leerNumeroDePagina(campo?.getAttribute('data-page-field')).formato;

/** El formato del número de página de una sección. */
export const formatoDeSeccion = (s: Seccion): FormatoDePagina => formatoDe(camposDe(s)[0]);

/**
 * «Formato del número de página»: `lower-roman 3`. El comienzo de una sección que no es la primera es
 * de su marca (`sigue`: la cuenta de la anterior) y su formato, el del campo de sus encabezados: si son
 * los de la anterior y se elige otro, pasa a tener los suyos.
 */
function numerar(root: HTMLElement, value: string, i: number): boolean {
  const secciones = leer(root);
  const s = secciones[i]!;
  const n = leerNumeroDePagina(value.replace(/ sigue$/, ' 1'));
  if (s.marca) {
    if (value.endsWith(' sigue')) s.marca.removeAttribute('data-desde');
    else s.marca.setAttribute('data-desde', String(n.desde));
    if (camposDe(s).some((c) => formatoDe(c) !== n.formato)) hacerSuyos(root, s);
  }
  const campos = [...root.querySelectorAll(CAMPO)].filter(
    (c) => secciones.length === 1 || indiceDeSeccion(root, c) === i,
  );
  const valor = valorDeNumero(s.marca ? { ...n, desde: 1 } : n);
  for (const c of campos) {
    c.setAttribute('data-page-field', valor);
    if (valor) c.textContent = numeroEscrito(1, n);
  }
  return campos.length > 0 || s.marca !== null;
}

/** Si el documento empieza a contar en `de`, que empiece en `a`. */
export function numerarPrimera(root: HTMLElement, de: number, a: number): void {
  const campo = camposDe(leer(root)[0]!)[0] ?? root.querySelector(CAMPO);
  const n = leerNumeroDePagina(campo?.getAttribute('data-page-field'));
  if (campo && n.desde === de) numerar(root, valorDeNumero({ ...n, desde: a }), 0);
}

/** Cómo se numera la sección del cursor; sin `desde`, sigue la cuenta de la anterior. */
export function numeracionDeSeccion(): {
  hayCampo: boolean;
  primera: boolean;
  formato: FormatoDePagina;
  desde?: number;
} {
  const root = getEditorRoot();
  if (!root) return { hayCampo: false, primera: true, formato: 'decimal', desde: 1 };
  const { s } = aqui(root);
  const campo = camposDe(s)[0] ?? root.querySelector(CAMPO) ?? undefined;
  const desde = s.marca
    ? s.desde
    : leerNumeroDePagina(campo?.getAttribute('data-page-field')).desde;
  return {
    hayCampo: campo !== undefined,
    primera: s.marca === null,
    formato: formatoDe(campo),
    ...(desde !== undefined && { desde }),
  };
}

/** Las órdenes de sección. Falso si no es de aquí o no hay nada que cambiar. */
export function ordenDeSeccion(root: HTMLElement, command: EditorCommand, value: string): boolean {
  switch (command) {
    case 'sectionBreak':
      partir(root, value === 'impar' || value === 'par' ? value : 'pagina');
      return true;
    case 'differentFirstPage':
      alternarPrimera(root);
      return true;
    case 'oddEvenHeaders':
      alternarPares(root);
      return true;
    case 'linkHeaders':
      return alternarVinculo(root);
    case 'pageNumberFormat':
      return numerar(root, value, aqui(root).i);
    default:
      return false;
  }
}

export interface EstadoDeSeccion {
  /** La del cursor; la primera es la 0. */
  i: number;
  primera: boolean;
  pares: boolean;
  /** Usa los encabezados de la anterior. */
  vinculada: boolean;
}

/** Cómo está la sección del cursor, para la cinta. */
export function estadoDeSeccion(): EstadoDeSeccion {
  const root = getEditorRoot();
  if (!root?.querySelector('[data-sytue-hoja],[data-doc-header],[data-doc-footer]'))
    return { i: 0, primera: false, pares: false, vinculada: false };
  const { i, s } = aqui(root);
  return {
    i,
    primera: s.distinta.header || s.distinta.footer,
    pares: CLASES.some((c) => s.regiones[c].even),
    vinculada: i > 0 && CLASES.every((c) => Object.keys(s.propias[c]).length === 0),
  };
}

/** Todo lo de la sección del cursor en una cadena: si cambia, la cinta se pinta de nuevo. */
export function huellaDeSeccion(): string {
  const root = getEditorRoot();
  if (!root) return '';
  const { i, primera, pares, vinculada } = estadoDeSeccion();
  const marca = i > 0 ? root.querySelectorAll(`:scope>${MARCA}`)[i - 1] : undefined;
  const papel = ['data-width', 'data-height', 'data-margins', 'data-desde', 'data-lineas'].map(
    (a) => marca?.getAttribute(a) ?? '',
  );
  return i || primera || pares ? [i, primera, pares, vinculada, ...papel].join('|') : '';
}

/** El encabezado o el pie de la sección del cursor; si no hay, lo crea. */
export function regionDelCursor(clase: Clase): HTMLElement | null {
  const root = getEditorRoot();
  if (!root) return null;
  const { secciones, s } = aqui(root);
  const hay = s.regiones[clase].normal;
  if (hay) return hay;
  const el = nuevaRegion(clase, 'normal');
  // En la primera: las demás lo heredan.
  colocar(root, secciones[0]!, el);
  return el;
}

/* ---------- El papel ---------- */

type ConPagina = {
  pageSetup: PageSetup;
  setPageSetup: (cambio: Partial<PageSetup>) => void;
};

/** La marca de la sección de un nodo o, sin él, de la del cursor; ninguna en la primera. */
function marcaDe(nodo = rangoVivo()?.startContainer ?? null): HTMLElement | null {
  const root = getEditorRoot();
  if (!root) return null;
  const marcas = root.querySelectorAll<HTMLElement>(`:scope>${MARCA}`);
  return marcas[indiceDeSeccion(root, nodo) - 1] ?? null;
}

/** El papel de la sección de un nodo o, sin él, de la del cursor. */
export function paginaActual({ pageSetup }: Pick<ConPagina, 'pageSetup'>, nodo?: Node): PageSetup {
  const marca = marcaDe(nodo);
  return marca
    ? {
        ...leerPagina(marca),
        color: pageSetup.color,
        lang: pageSetup.lang,
        guiones: pageSetup.guiones,
      }
    : pageSetup;
}

/** Cambia el papel de la sección del cursor y lo guarda; el color y los guiones son de todo el documento. */
export function ponerPagina(ctx: ConPagina, cambio: Partial<PageSetup>): void {
  const root = getEditorRoot();
  const marca = 'color' in cambio || 'guiones' in cambio ? null : marcaDe();
  if (root && marca) {
    const next = { ...paginaActual(ctx), ...cambio };
    conDeshacer(root, () => {
      vestirMarca(marca, next);
      dispatchInput();
    });
    return;
  }
  const antes = paginaHtml(ctx.pageSetup);
  const next = { ...ctx.pageSetup, ...cambio };
  ctx.setPageSetup(next);
  if (paginaHtml(next) !== antes) ponerCapaDelFolio('[data-sytue-page]', paginaHtml(next));
}

/** Vertical o apaisada; una hoja con su propio tamaño se gira. */
export function girada(p: PageSetup, landscape: boolean): Partial<PageSetup> {
  if (p.width === undefined || p.height === undefined) return { landscape };
  const { w, h } = medidasPagina(p);
  return w > h === landscape ? { landscape } : { landscape, width: h, height: w };
}
