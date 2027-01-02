/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los comandos de documento que tocan el DOM del folio a mano: enlaces, marcadores,
 * versalitas, bordes de párrafo, numeración de listas, tablas, índices de leyendas y mover
 * secciones. `exec` los llama envueltos en `conDeshacer` (historia.ts), así que cada uno es
 * un paso de Ctrl+Z, y todos acaban emitiendo `input`: es el mismo camino que lo tecleado,
 * luego llegan a quien edita a la vez.
 *
 * Todos MUEVEN o envuelven los nodos que ya hay; ninguno los vuelve a crear desde su texto,
 * que es como se pierde contenido.
 */
import { editorT } from '../../i18n';
import { leerColor } from '../accesibilidad';
import {
  declaracionesDeEfecto,
  leerContorno,
  leerSombra,
  MUESTRAS_DE_EFECTO,
  PROP_CONTORNO,
  PROP_SOMBRA,
  type EfectoSuelto,
} from '../efectos';
import {
  conOrdenDeRaya,
  cssDeRaya,
  leerRaya,
  RAYA_SIMPLE,
  type ClaseDeRaya,
  type Raya,
} from '../rayas';
import type { EstiloDeTabla } from '../estilosTabla';
import type { EditorCommand } from '../types';
import { cambiarEtiqueta, deSiempre } from '../estilosPropios';
import { ordenDeFilas, type TipoDeOrden } from '../ordenTabla';
import {
  TITULOS,
  blocksInSelection,
  closestInRoot,
  dispatchInput,
  escapeHtml,
  getEditorRoot,
  normalizarEnlace,
  placeCaretIn,
  rangoVivo,
  tableGrid,
  topChild,
} from './exec';
import { quitarCasillas } from './casillas';
import { ordenDeCapital } from './capital';
import { ordenDePortada } from './portada';
import { ordenDeCuadro } from './cuadros';
import { ponerEstiloElegido } from './estilos';
import { alternarNumeros } from './lineas';
import { estiloDeTabla, ponerEstiloDeTabla, repartirEstiloDeTabla } from './estiloDeTabla';
import { cssDeEstilo, numeroDeElemento } from './listas';
import { esMarcador, idDeTitulo, nombreDeMarcador } from './marcadores';
import { ordenDeSeccion } from './ordenesDeSeccion';

const FIJO = '[contenteditable="false"]';
/** Lo que escribe el editor y no se formatea por dentro. */
const GENERADO = `${FIJO},[data-page-field]`;

/** Ejecuta un comando de los de este módulo. Lo que no conoce, no hace nada. */
export function ordenDeDocumento(command: EditorCommand, value = ''): void {
  const root = getEditorRoot();
  if (!root) return;
  let cambio = false;
  switch (command) {
    case 'editLink':
      cambio = editarEnlace(value);
      break;
    case 'removeLink':
      cambio = quitarEnlaces(root);
      break;
    case 'insertBookmark':
      cambio = ponerMarcador(root, value);
      break;
    case 'removeBookmark':
      cambio = quitarMarcador(root, value);
      break;
    case 'smallCaps':
      cambio = marcar('font-variant', 'small-caps', 'normal', true);
      break;
    case 'allCaps':
      cambio = marcar('text-transform', 'uppercase', 'none', true);
      break;
    case 'letterSpacing': {
      const px = Number(value);
      if (!Number.isFinite(px) || px < -2 || px > 10) return;
      cambio = marcar('letter-spacing', px === 0 ? '' : `${px}px`, 'normal', false);
      break;
    }
    case 'textEffect':
      cambio = ponerEfecto(root, value);
      break;
    case 'underlineStyle':
      if (!conOrdenDeRaya(RAYA_SIMPLE, value)) return;
      cambio = ponerRaya('u', (r) => conOrdenDeRaya(r ?? RAYA_SIMPLE, value));
      break;
    case 'doubleStrike':
      cambio = alternarTachadoDoble();
      break;
    case 'paragraphBorder':
      cambio = bordeDeParrafo(value);
      break;
    case 'paragraphShading':
      cambio = sombreado(value);
      break;
    case 'heading':
    case 'paragraphStyle':
      cambio = ponerEstiloElegido(root, value);
      break;
    case 'listStyle':
      cambio = estiloLista(root, value);
      break;
    case 'listStart':
      cambio = comienzoLista(value);
      break;
    case 'insertToc':
      cambio = ponerIndice(root, '');
      break;
    case 'insertCaptionIndex':
      cambio = ponerIndice(root, value === 'tabla' ? 'tabla' : 'figura');
      break;
    case 'moveSection':
      cambio = moverSeccion(root, value);
      break;
    case 'tableSort':
      cambio = ordenarTabla(value);
      break;
    case 'tableHeader':
      cambio = cabeceraDeTabla();
      break;
    case 'tableStyle': {
      const a = tablaDelCursor();
      cambio = !!a && ponerEstiloDeTabla(a.tabla, value);
      break;
    }
    case 'tableToText':
      cambio = tablaATexto(value);
      break;
    case 'textToTable':
      cambio = textoATabla(value);
      break;
    case 'suppressLineNumbers':
      cambio = alternarNumeros(parrafos());
      break;
    case 'dropCap':
      cambio = ordenDeCapital(root, value);
      break;
    case 'coverPage':
      cambio = ordenDePortada(root, value);
      break;
    case 'insertTextBox':
    case 'textBoxAlign':
    case 'textBoxMove':
    case 'textBoxWidth':
    case 'textBoxFill':
    case 'textBoxBorder':
    case 'textBoxRemove':
      cambio = ordenDeCuadro(root, command, value);
      break;
    default:
      cambio = ordenDeSeccion(root, command, value);
  }
  if (cambio) dispatchInput();
}

/* ---------- Selección ---------- */

export function seleccionar(desde: Node, ini: number, hasta: Node, fin: number): void {
  const r = document.createRange();
  r.setStart(desde, ini);
  r.setEnd(hasta, fin);
  const sel = document.getSelection();
  sel?.removeAllRanges();
  sel?.addRange(r);
}

/** Hace `cambio`, que mueve nodos, y repone la selección sobre ellos: moverlos la descoloca. */
export function conservandoSeleccion<T>(cambio: () => T): T {
  const r = rangoVivo();
  const [a, ao, b, bo] = r
    ? [r.startContainer, r.startOffset, r.endContainer, r.endOffset]
    : [null, 0, null, 0];
  const out = cambio();
  if (a?.isConnected && b?.isConnected) seleccionar(a, ao, b, bo);
  return out;
}

/** Los párrafos de la selección: los bloques de más adentro, sin las celdas. */
export function parrafos(): HTMLElement[] {
  const todos = blocksInSelection();
  return todos.filter(
    (b) =>
      !/^T[DH]$/.test(b.tagName) &&
      !b.closest(FIJO) &&
      !todos.some((o) => o !== b && b.contains(o) && !/^LI$/.test(o.tagName)),
  );
}

/** El texto del autor que toca un rango, con lo que coge de cada nodo. */
export function textosDelRango(r: Range): { n: Text; ini: number; fin: number }[] {
  const comun = r.commonAncestorContainer;
  const nodos: Text[] = [];
  if (comun instanceof Text) nodos.push(comun);
  else {
    const w = document.createTreeWalker(comun, NodeFilter.SHOW_TEXT);
    for (let n = w.nextNode(); n; n = w.nextNode()) if (r.intersectsNode(n)) nodos.push(n as Text);
  }
  return nodos
    .map((n) => ({
      n,
      ini: n === r.startContainer ? r.startOffset : 0,
      fin: n === r.endContainer ? r.endOffset : n.length,
    }))
    .filter(
      ({ n, ini, fin }) =>
        ini < fin &&
        !n.parentElement?.closest(GENERADO) &&
        // El blanco del marcado entre bloques no es texto de nadie.
        (n.data.trim() !== '' || closestInRoot(n, 'p,h1,h2,h3,h4,h5,h6,li,td,th') !== null),
    );
}

/** Los trozos de texto elegidos, partidos en sus bordes; sin selección, la palabra del cursor. */
export function textosElegidos(): Text[] {
  const range = rangoVivo();
  if (!range) return [];
  let r = range;
  if (r.collapsed) {
    const n = r.startContainer;
    if (!(n instanceof Text)) return [];
    const antes = /[\p{L}\p{N}_]*$/u.exec(n.data.slice(0, r.startOffset))![0].length;
    const tras = /^[\p{L}\p{N}_]*/u.exec(n.data.slice(r.startOffset))![0].length;
    if (antes + tras === 0) return [];
    r = document.createRange();
    r.setStart(n, range.startOffset - antes);
    r.setEnd(n, range.startOffset + tras);
  }
  return textosDelRango(r).map(({ n, ini, fin }) => {
    if (fin < n.length) n.splitText(fin);
    return ini > 0 ? n.splitText(ini) : n;
  });
}

/* ---------- Marcas de texto por CSS (versalitas, mayúsculas, espaciado) ---------- */

/** El valor escrito de `prop` en el texto: el del ancestro más cercano que lo diga. */
function valorEscrito(t: Node, prop: string): string {
  for (let e = t.parentElement; e && e !== getEditorRoot(); e = e.parentElement) {
    const v = e.style.getPropertyValue(prop);
    if (v) return v;
  }
  return '';
}

/**
 * Pone `prop: valor` en lo elegido. Con `alterna`, si ya lo lleva entero, lo quita. Quitar es
 * retirar la declaración de su `<span>` si es solo suyo y, si abarca más texto, neutralizarla
 * en el trozo.
 */
function marcar(prop: string, valor: string, neutro: string, alterna: boolean): boolean {
  const textos = textosElegidos();
  const primero = textos[0];
  const ultimo = textos.at(-1);
  if (!primero || !ultimo) return false;
  const quitar = valor === '' || (alterna && textos.every((t) => valorEscrito(t, prop) === valor));
  for (const t of textos) {
    const padre = t.parentElement!;
    const suyo =
      padre.tagName === 'SPAN' &&
      padre.childNodes.length === 1 &&
      Array.from(padre.attributes).every((x) => x.name === 'style');
    if (quitar && valorEscrito(t, prop) === '') continue;
    if (suyo) {
      if (quitar) padre.style.removeProperty(prop);
      else padre.style.setProperty(prop, valor);
      if (!quitar || valorEscrito(t, prop) === '') {
        if (padre.getAttribute('style') === '') padre.removeAttribute('style');
        if (padre.attributes.length === 0) padre.replaceWith(t);
        continue;
      }
      padre.style.setProperty(prop, neutro); // lo hereda de más arriba
      continue;
    }
    const span = document.createElement('span');
    span.style.setProperty(prop, quitar ? neutro : valor);
    t.replaceWith(span);
    span.append(t);
  }
  seleccionar(primero, 0, ultimo, ultimo.length);
  return true;
}

/** Lo que el menú enseña encendido en el cursor. */
export function marcasDeTexto(): { smallCaps: boolean; allCaps: boolean; letterSpacing: number } {
  const n = rangoVivo()?.startContainer;
  const v = (p: string): string => (n ? valorEscrito(n, p) : '');
  return {
    smallCaps: v('font-variant') === 'small-caps',
    allCaps: v('text-transform') === 'uppercase',
    letterSpacing: Number.parseFloat(v('letter-spacing')) || 0,
  };
}

/** La orden `textEffect` (efectos.ts). Donde el color lo pone algo que abarca más texto, el neutro es
 *  el de la hoja: quitar un contorno no puede dejar la letra en blanco sobre blanco. */
function ponerEfecto(root: HTMLElement, value: string): boolean {
  const neutros: Record<string, string> = {
    color: getComputedStyle(root).color || MUESTRAS_DE_EFECTO[0]!.color,
    [PROP_CONTORNO]: '0',
    [PROP_SOMBRA]: 'none',
  };
  let cambio = false;
  for (const [prop, valor] of declaracionesDeEfecto(value) ?? [])
    cambio = marcar(prop, valor, neutros[prop]!, false) || cambio;
  return cambio;
}

/* ---------- La raya de un subrayado o de un tachado (rayas.ts) ---------- */

/** Los elementos que ponen cada una, y el que escribe el editor. */
const CON_RAYA = { u: 'u', s: 's,strike' } as const;
type Etiqueta = keyof typeof CON_RAYA;

/** La del texto; null, sin ella. */
function rayaDe(t: Node | undefined, cual: Etiqueta): Raya | null {
  const el = closestInRoot(t, CON_RAYA[cual]);
  return el && leerRaya(el.getAttribute('style') ?? '');
}

/** Quita el elemento, y a cada uno de sus demás textos le deja uno igual. */
function apartar(el: HTMLElement, salvo: Text): void {
  const otros: Text[] = [];
  const w = document.createTreeWalker(el, NodeFilter.SHOW_TEXT);
  for (let n = w.nextNode(); n; n = w.nextNode())
    if (n !== salvo && (n as Text).data !== '') otros.push(n as Text);
  for (const o of otros) {
    const suyo = el.cloneNode(false) as HTMLElement;
    o.replaceWith(suyo);
    suyo.append(o);
  }
  el.replaceWith(...Array.from(el.childNodes));
}

/**
 * Deja cada texto elegido con la raya que da `nueva` de la que tenía (null, sin ninguna), en un
 * elemento solo suyo: CSS no la cambia desde dentro de otro, que pintaría las dos.
 */
function ponerRaya(cual: Etiqueta, nueva: (r: Raya | null) => Raya | null): boolean {
  const textos = textosElegidos();
  const primero = textos[0];
  const ultimo = textos.at(-1);
  if (!primero || !ultimo) return false;
  for (const t of textos) {
    const raya = nueva(rayaDe(t, cual));
    for (let el; (el = closestInRoot(t, CON_RAYA[cual]));) apartar(el, t);
    if (!raya) continue;
    const el = document.createElement(cual);
    const css = cssDeRaya(raya);
    if (css) el.setAttribute('style', css);
    t.replaceWith(el);
    el.append(t);
  }
  seleccionar(primero, 0, ultimo, ultimo.length);
  return true;
}

function alternarTachadoDoble(): boolean {
  const textos = textosElegidos();
  const quitar = textos.every((t) => rayaDe(t, 's')?.clase === 'double');
  return ponerRaya('s', () => (quitar ? null : { clase: 'double', color: '' }));
}

/** Las del texto del cursor, para la galería. */
export function rayasDelCursor(): {
  clase: ClaseDeRaya | '';
  color: string;
  tachadoDoble: boolean;
} {
  const n = rangoVivo()?.startContainer;
  const u = rayaDe(n, 'u');
  return {
    clase: u?.clase ?? '',
    color: u?.color ? `#${u.color}` : 'transparent',
    tachadoDoble: rayaDe(n, 's')?.clase === 'double',
  };
}

/** Lo que da formato a una letra y el navegador no copia ni borra del todo, con el valor que lo quita. */
const LETRA_APARTE: readonly [prop: string, neutro: string][] = [
  ['font-variant', 'normal'],
  ['text-transform', 'none'],
  ['letter-spacing', 'normal'],
  [PROP_CONTORNO, '0'],
  [PROP_SOMBRA, 'none'],
];

export type LetraAparte = Record<string, string>;

/** El del texto del cursor, para la brocha: solo lo que lleva. */
export function letraAparte(): LetraAparte {
  const n = rangoVivo()?.startContainer;
  const letra: LetraAparte = {};
  for (const [p, neutro] of LETRA_APARTE) {
    const v = n ? valorEscrito(n, p) : '';
    if (v !== '' && v !== neutro) letra[p] = v;
  }
  for (const cual of ['u', 's'] as const) {
    const css = cssDeRaya(rayaDe(n, cual) ?? RAYA_SIMPLE);
    if (css) letra[cual] = css;
  }
  return letra;
}

/** Deja lo elegido con `letra` y sin lo demás de aparte. De una raya solo pone cómo es: el que haya
 *  subrayado o tachado es del navegador. */
export function ponerLetraAparte(letra: LetraAparte): void {
  const r = rangoVivo();
  if (!r) return;
  const cambia = LETRA_APARTE.filter(([p]) =>
    textosDelRango(r).some(({ n }) => valorEscrito(n, p) !== (letra[p] ?? '')),
  );
  const rayas = (['u', 's'] as const).filter((cual) =>
    textosDelRango(r).some(({ n }) => {
      const suya = rayaDe(n, cual);
      return suya !== null && cssDeRaya(suya) !== (letra[cual] ?? '');
    }),
  );
  for (const [p, neutro] of cambia) marcar(p, letra[p] ?? '', neutro, false);
  for (const cual of rayas) ponerRaya(cual, (suya) => suya && leerRaya(letra[cual] ?? ''));
  if (cambia.length + rayas.length > 0) dispatchInput();
}

/** Los efectos del texto del cursor: la muestra de la galería que es, si es una, y el color de cada
 *  uno («transparent» si no lo lleva). */
export function efectosDelCursor(): Record<EfectoSuelto, string> & { muestra: string } {
  const n = rangoVivo()?.startContainer;
  const v = (p: string): string => (n ? valorEscrito(n, p) : '');
  const contorno = leerContorno(v(PROP_CONTORNO));
  const sombra = leerSombra(v(PROP_SOMBRA));
  const tinta = leerColor(v('color'));
  const resplandor = sombra !== null && sombra.x === 0 && sombra.y === 0;
  const igual = (a: object | null, b: object | null): boolean =>
    JSON.stringify(a) === JSON.stringify(b);
  const muestra = MUESTRAS_DE_EFECTO.find(
    (m) =>
      igual(contorno, leerContorno(m.contorno)) &&
      igual(sombra, leerSombra(m.sombra)) &&
      igual(tinta, leerColor(m.color)),
  );
  return {
    muestra: muestra?.id ?? '',
    outline: contorno ? `#${contorno.color || '0A0A0A'}` : 'transparent',
    shadow: sombra && !resplandor ? `#${sombra.color}` : 'transparent',
    glow: sombra && resplandor ? `#${sombra.color}` : 'transparent',
  };
}

/* ---------- Enlaces y marcadores ---------- */

export interface EnlaceDelCursor {
  el: HTMLElement;
  href: string;
  texto: string;
}

export function enlaceDelCursor(): EnlaceDelCursor | null {
  const el = closestInRoot(rangoVivo()?.startContainer, 'a[href]');
  if (!el || el.hasAttribute('data-xref')) return null; // una referencia cruzada se rehace sola
  return { el, href: el.getAttribute('href') ?? '', texto: el.textContent ?? '' };
}

function editarEnlace(value: string): boolean {
  const a = enlaceDelCursor();
  if (!a || !value.trim()) return false;
  const href = normalizarEnlace(value);
  if (href === a.href) return false;
  a.el.setAttribute('href', href);
  // Un enlace que enseña su propia dirección tiene que enseñar la nueva.
  const solo = a.el.childNodes.length === 1 ? a.el.firstChild : null;
  if (solo instanceof Text && solo.data === a.href) solo.data = href;
  return true;
}

const desenvolver = (el: Element): void => el.replaceWith(...Array.from(el.childNodes));

function quitarEnlaces(root: HTMLElement): boolean {
  const range = rangoVivo();
  if (!range) return false;
  const uno = enlaceDelCursor();
  const as = uno
    ? [uno.el]
    : Array.from(root.querySelectorAll<HTMLElement>('a[href]:not([data-xref])')).filter(
        (a) => range.intersectsNode(a) && !a.closest('nav'),
      );
  const [a, b] = [as[0]?.firstChild, as.at(-1)?.lastChild];
  as.forEach(desenvolver);
  if (a && b) {
    seleccionar(a, 0, b, b instanceof Text ? b.length : b.childNodes.length);
    if (range.collapsed) document.getSelection()?.collapseToEnd();
  }
  return as.length > 0;
}

function ponerMarcador(root: HTMLElement, value: string): boolean {
  const nombre = nombreDeMarcador(value);
  const el = closestInRoot(rangoVivo()?.startContainer, 'p,h1,h2,h3,h4,h5,h6,li,blockquote');
  if (!nombre || !el || !esMarcador(nombre) || root.querySelector(`[id="${nombre}"]`)) return false;
  // El párrafo ya tenía un id (el del índice, otro marcador): quien apuntaba a él sigue llegando.
  if (el.id) apuntar(root, el.id, nombre);
  el.id = nombre;
  return true;
}

function apuntar(root: HTMLElement, de: string, a: string): void {
  root.querySelectorAll('a[href^="#"]').forEach((x) => {
    if (x.getAttribute('href') === `#${de}`) x.setAttribute('href', `#${a}`);
  });
}

/** Quita el marcador y desenlaza lo que apuntaba a él: un enlace a ninguna parte no ayuda. */
function quitarMarcador(root: HTMLElement, nombre: string): boolean {
  const el = Array.from(root.querySelectorAll('[id]')).find((x) => x.id === nombre);
  if (!el || !esMarcador(nombre)) return false;
  const quien = Array.from(root.querySelectorAll('a[href^="#"]')).filter(
    (x) => x.getAttribute('href') === `#${nombre}`,
  );
  if (/^H[1-6]$/.test(el.tagName) && quien.some((x) => x.closest('nav'))) {
    // El índice también lo usa: vuelve a tener un id del editor en vez de quedarse sin entrada.
    el.removeAttribute('id');
    const id = idDeTitulo(root, el as HTMLElement);
    quien.filter((x) => x.closest('nav')).forEach((x) => x.setAttribute('href', `#${id}`));
  } else el.removeAttribute('id');
  quien.filter((x) => !x.closest('nav')).forEach(desenvolver);
  return true;
}

/* ---------- Párrafo: borde, sombreado, Título y Subtítulo ---------- */

const LADOS = ['top', 'right', 'bottom', 'left'] as const;
const BORDE = '1px solid #475569';

export function ladosConBorde(el: HTMLElement): (typeof LADOS)[number][] {
  return LADOS.filter((l) => {
    const v = el.style.getPropertyValue(`border-${l}-style`);
    return v !== '' && v !== 'none' && v !== 'initial';
  });
}

/** El aire entre el texto y el borde o el fondo; sin ninguno, ninguno. */
function aire(el: HTMLElement): void {
  const con = ladosConBorde(el);
  if (con.length === 0 && !el.style.backgroundColor) el.style.removeProperty('padding');
  else
    el.style.padding =
      con.includes('left') || con.includes('right') || el.style.backgroundColor
        ? '4px 8px'
        : '4px 0px';
  if (el.getAttribute('style') === '') el.removeAttribute('style');
}

function bordeDeParrafo(value: string): boolean {
  const ps = parrafos();
  if (ps.length === 0) return false;
  const lado = LADOS.find((l) => l === value);
  if (!lado && value !== 'box' && value !== 'none') return false;
  // Un lado se alterna; si no lo llevan todos, se pone a todos.
  const poner = lado ? !ps.every((p) => ladosConBorde(p).includes(lado)) : value === 'box';
  for (const p of ps) {
    const css = LADOS.map((l) => {
      if (!lado || l === lado) return poner ? BORDE : '';
      return ladosConBorde(p).includes(l) ? p.style.getPropertyValue(`border-${l}`) : '';
    });
    // De una vez y con la forma corta: puestos de uno en uno, el navegador los escribe como
    // `border-width`, `border-style`… y una app sin actualizar no conoce esos nombres.
    p.style.removeProperty('border');
    if (css.every((v) => v && v === css[0])) p.style.border = css[0]!;
    else css.forEach((v, i) => v && p.style.setProperty(`border-${LADOS[i]}`, v));
    aire(p);
  }
  return true;
}

function sombreado(value: string): boolean {
  const ps = parrafos();
  for (const p of ps) {
    if (!value || value === 'transparent') p.style.removeProperty('background-color');
    else p.style.backgroundColor = value;
    aire(p);
  }
  return ps.length > 0;
}

export const parrafoDelCursor = (): HTMLElement | null => parrafos()[0] ?? null;

/** Título y Subtítulo del documento son párrafos con su letra, no títulos: el índice y el
 *  esquema empiezan en «Título 1», como en Word. */
export function estiloDeParrafo(p: HTMLElement): 'title' | 'subtitle' | null {
  const id = deSiempre(p);
  return id === 'title' || id === 'subtitle' ? id : null;
}

/* ---------- Listas ---------- */

/** La lista de los bloques elegidos, hecha si no la había. */
function listaElegida(root: HTMLElement): HTMLElement | null {
  const li = closestInRoot(rangoVivo()?.startContainer, 'li');
  if (li?.parentElement && /^[OU]L$/.test(li.parentElement.tagName)) {
    const l = li.parentElement;
    if (l.hasAttribute('data-checklist')) quitarCasillas(l);
    return conservandoSeleccion(() => cambiarEtiqueta(l, 'ol'));
  }
  const ps = parrafos().filter((p) => p.parentElement?.closest('nav,section') === null);
  const padre = ps[0]?.parentElement;
  if (!padre || !root.contains(padre)) return null;
  const juntos = ps.filter((p) => p.parentElement === padre);
  const ol = document.createElement('ol');
  juntos[0]!.before(ol);
  conservandoSeleccion(() => {
    for (const p of juntos) {
      const nuevo = document.createElement('li');
      nuevo.append(...Array.from(p.childNodes));
      if (p.id) nuevo.id = p.id;
      ol.append(nuevo);
      p.remove();
    }
  });
  if (!rangoVivo()) placeCaretIn(ol.lastElementChild);
  return ol;
}

function estiloLista(root: HTMLElement, value: string): boolean {
  const css = cssDeEstilo(value);
  if (css === null) return false;
  const ol = listaElegida(root);
  if (!ol) return false;
  if (css) ol.style.listStyleType = css;
  else ol.style.removeProperty('list-style-type');
  if (ol.getAttribute('style') === '') ol.removeAttribute('style');
  return true;
}

function comienzoLista(value: string): boolean {
  const li = closestInRoot(rangoVivo()?.startContainer, 'ol > li');
  const lista = li?.parentElement;
  if (!li || !lista) return false;
  if (value !== 'continue') {
    const n = Number(value);
    if (!Number.isInteger(n) || n < 1 || n > 9999 || numeroDeElemento(li) === n) return false;
    li.setAttribute('value', String(n));
    return true;
  }
  if (li !== lista.firstElementChild) {
    if (!li.hasAttribute('value')) return false;
    li.removeAttribute('value');
    return true;
  }
  // El primero sigue la cuenta de la lista numerada anterior del mismo sitio.
  let previa = lista.previousElementSibling;
  while (previa && previa.tagName !== 'OL') previa = previa.previousElementSibling;
  const ultimo = previa?.querySelector<HTMLElement>(':scope > li:last-of-type');
  if (!ultimo) return false;
  lista.removeAttribute('start');
  li.setAttribute('value', String(numeroDeElemento(ultimo) + 1));
  return true;
}

/* ---------- Índices ---------- */

export type TipoDeIndice = '' | 'figura' | 'tabla';
const SANGRIA_EM = 1.5;

/** Los títulos que cuentan: los del autor, no los de una sección generada. */
export const titulosDe = (root: HTMLElement): HTMLElement[] =>
  Array.from(root.querySelectorAll<HTMLElement>(TITULOS)).filter(
    (h) => !h.closest('nav,section[data-index],section[data-bibliography]'),
  );

/** Rehace el contenido de un índice donde está; devuelve cuántas entradas tiene. */
export function reconstruirIndice(root: HTMLElement, nav: Element): number {
  const tipo = (nav.getAttribute('data-toc') ?? '') as TipoDeIndice;
  const t = editorT();
  let items: string[];
  if (tipo === '') {
    items = titulosDe(root).map((h) => {
      const nivel = Number(h.tagName[1]);
      return (
        `<li data-level="${nivel}" style="margin-left:${(nivel - 1) * SANGRIA_EM}em">` +
        `<a href="#${escapeHtml(idDeTitulo(root, h))}">${escapeHtml(h.textContent ?? '')}</a></li>`
      );
    });
  } else {
    items = Array.from(root.querySelectorAll<HTMLElement>(`[data-caption="${tipo}"][id]`)).map(
      (c) =>
        `<li data-level="1"><a href="#${escapeHtml(c.id)}">${escapeHtml(
          (c.textContent ?? '').replace(/\s+/g, ' ').trim(),
        )}</a></li>`,
    );
  }
  const titulo = tipo === '' ? 'ref.toc' : tipo === 'figura' ? 'ref.figureIndex' : 'ref.tableIndex';
  const vacio =
    items.length === 0 && tipo !== ''
      ? `<p><i>${escapeHtml(t(tipo === 'figura' ? 'ref.figureIndex.empty' : 'ref.tableIndex.empty'))}</i></p>`
      : '';
  nav.innerHTML = `<p><b>${escapeHtml(t(titulo))}</b></p>${vacio || `<ol>${items.join('')}</ol>`}`;
  return items.length;
}

/** El índice de un tipo: se rehace donde esté o, nuevo, delante del bloque del cursor. */
function ponerIndice(root: HTMLElement, tipo: TipoDeIndice): boolean {
  let nav = root.querySelector(`nav[data-toc="${tipo}"]`);
  if (!nav) {
    nav = document.createElement('nav');
    nav.setAttribute('data-toc', tipo);
    const aqui = topChild(root, rangoVivo()?.startContainer ?? null);
    if (aqui && !aqui.matches(FIJO)) aqui.before(nav);
    else root.append(nav);
  }
  reconstruirIndice(root, nav);
  return true;
}

/* ---------- Secciones ---------- */

/** Lo que cierra el documento y no es de ninguna sección. */
const CIERRE =
  '[data-doc-footer],[data-doc-header],section[data-footnotes],section[data-endnotes],' +
  'section[data-index],section[data-bibliography],script,[data-sytue-page],[data-sytue-watermark],[data-sytue-page-border],[data-sytue-styles],[data-sytue-mailmerge]';

const nivelDe = (n: Node | null): number =>
  n instanceof HTMLElement && /^H[1-6]$/.test(n.tagName) ? Number(n.tagName[1]) : 0;

const cierra = (n: Node, nivel: number): boolean => {
  const v = nivelDe(n);
  return (v > 0 && v <= nivel) || (n instanceof Element && n.matches(CIERRE));
};

/** Lo primero que ya no es de la sección de `titulo`, entre sus hermanos; null, el final. */
export function finDeSeccion(titulo: HTMLElement): ChildNode | null {
  const nivel = nivelDe(titulo);
  let n = titulo.nextSibling;
  while (n && !cierra(n, nivel)) n = n.nextSibling;
  return n;
}

/** La sección de al lado con la que se puede cambiar: la hermana del mismo nivel. */
export function vecinaDe(titulo: HTMLElement, arriba: boolean): HTMLElement | null {
  const nivel = nivelDe(titulo);
  if (!arriba) {
    const fin = finDeSeccion(titulo);
    return nivelDe(fin) === nivel ? (fin as HTMLElement) : null;
  }
  for (let n = titulo.previousSibling; n; n = n.previousSibling)
    if (cierra(n, nivel)) return nivelDe(n) === nivel ? (n as HTMLElement) : null;
  return null;
}

/** '<n>:up' o '<n>:down', con n el orden del título en el esquema (desde 0). */
function moverSeccion(root: HTMLElement, value: string): boolean {
  const m = /^(\d+):(up|down)$/.exec(value);
  const titulo = m && titulosDe(root)[Number(m[1])];
  if (!m || !titulo) return false;
  const vecina = vecinaDe(titulo, m[2] === 'up');
  if (!vecina) return false;
  // Subir es bajar la de arriba: siempre se mueve la primera de las dos detrás de la segunda.
  const [primera, segunda] = m[2] === 'up' ? [vecina, titulo] : [titulo, vecina];
  const nodos: ChildNode[] = [];
  for (let n: ChildNode | null = primera; n && n !== segunda; n = n.nextSibling) nodos.push(n);
  const donde = finDeSeccion(segunda);
  const padre = primera.parentNode!;
  for (const n of nodos) padre.insertBefore(n, donde);
  placeCaretIn(titulo);
  return true;
}

/* ---------- Número de página ---------- */

/* ---------- Tablas ---------- */

function tablaDelCursor(): { tabla: HTMLTableElement; celda: HTMLTableCellElement } | null {
  const celda = closestInRoot(rangoVivo()?.startContainer, 'td,th') as HTMLTableCellElement | null;
  const tabla = celda?.closest('table');
  return celda && tabla ? { tabla, celda } : null;
}

const textoDeCelda = (c: Element): string => (c.textContent ?? '').replace(/\s+/g, ' ').trim();
const esCabecera = (tr: HTMLTableRowElement | undefined): boolean =>
  !!tr && tr.cells.length > 0 && Array.from(tr.cells).every((c) => c.tagName === 'TH');

/** Lo que «Ordenar tabla» necesita saber antes de abrirse. */
export function estadoDeTabla(): {
  combinadas: boolean;
  cabecera: boolean;
  filas: number;
  estilo: EstiloDeTabla | null;
} | null {
  const a = tablaDelCursor();
  if (!a) return null;
  const filas = Array.from(a.tabla.rows);
  return {
    combinadas: filas.some((f) => Array.from(f.cells).some((c) => c.colSpan > 1 || c.rowSpan > 1)),
    cabecera: esCabecera(filas[0]),
    filas: filas.length,
    estilo: estiloDeTabla(a.tabla),
  };
}

/** '<asc|desc>:<tipo>:<cabecera>': ordena las filas por la columna del cursor. */
function ordenarTabla(value: string): boolean {
  const m = /^(asc|desc):(auto|texto|numero|fecha):([01])$/.exec(value);
  const a = tablaDelCursor();
  // Con celdas combinadas una fila no se puede mover sin romper la rejilla.
  if (!m || !a || estadoDeTabla()?.combinadas) return false;
  const col = tableGrid(a.tabla).get(a.celda)?.c ?? 0;
  // Con un `<thead>` de otro editor, se ordena el cuerpo; con dos cuerpos, no se mezclan.
  const filas = Array.from(a.tabla.rows).filter(
    (f, i) => f.parentElement?.tagName !== 'THEAD' && (i > 0 || m[3] === '0'),
  );
  const padre = filas[0]?.parentElement;
  if (filas.length < 2 || !padre || filas.some((f) => f.parentElement !== padre)) return false;
  const idioma = a.tabla.closest<HTMLElement>('[lang]')?.lang ?? '';
  const orden = ordenDeFilas(
    filas.map((f) => (f.cells[col] ? textoDeCelda(f.cells[col]) : '')),
    m[2] as TipoDeOrden,
    m[1] === 'desc',
    idioma,
  );
  if (orden.every((x, i) => x === i)) return false;
  const ref = filas.at(-1)!.nextSibling;
  for (const i of orden) padre.insertBefore(filas[i]!, ref);
  repartirEstiloDeTabla(a.tabla);
  placeCaretIn(a.celda);
  return true;
}

function cabeceraDeTabla(): boolean {
  const a = tablaDelCursor();
  const fila = a?.tabla.rows[0];
  if (!fila || esCabecera(fila)) return false;
  for (const c of Array.from(fila.cells)) cambiarEtiqueta(c, 'th');
  placeCaretIn(fila.cells[0]);
  return true;
}

export const SEPARADORES = { tab: '\t', puntoYComa: ';', coma: ',', barra: '|' } as const;
const PLEGABLE = /^(P|DIV|H[1-6]|BLOCKQUOTE)$/;

/** Los nodos de una celda en una línea: los párrafos se unen con un espacio. */
function enLinea(celda: HTMLElement): Node[] {
  const out: Node[] = [];
  for (const n of Array.from(celda.childNodes)) {
    if (n instanceof HTMLElement && PLEGABLE.test(n.tagName)) {
      if (out.length) out.push(document.createTextNode(' '));
      out.push(...Array.from(n.childNodes));
    } else out.push(n);
  }
  return out.at(-1)?.nodeName === 'BR' ? out.slice(0, -1) : out;
}

/** La tabla del cursor en párrafos: uno por fila o, con 'parrafo', uno por celda. */
function tablaATexto(value: string): boolean {
  const a = tablaDelCursor();
  if (!a || a.celda.closest(FIJO)) return false;
  // Una lista, una imagen con su marco u otra tabla no caben en una línea: van por celdas.
  const porCeldas =
    value === 'parrafo' ||
    a.tabla.querySelector('td ul,td ol,td table,td figure,th ul,th ol') !== null;
  const sep = Object.values(SEPARADORES).find((s) => s === value) ?? '\t';
  const nuevos: HTMLElement[] = [];
  const parrafo = (nodos: Node[]): void => {
    const p = document.createElement('p');
    p.append(...nodos);
    if (!p.firstChild) p.append(document.createElement('br'));
    nuevos.push(p);
  };
  if (a.tabla.caption) parrafo(enLinea(a.tabla.caption));
  for (const fila of Array.from(a.tabla.rows)) {
    if (porCeldas) {
      for (const c of Array.from(fila.cells)) {
        let sueltos: Node[] = [];
        const volcar = (): void => {
          if (sueltos.length) parrafo(sueltos);
          sueltos = [];
        };
        for (const n of Array.from(c.childNodes)) {
          if (
            n instanceof HTMLElement &&
            /^(P|H[1-6]|BLOCKQUOTE|UL|OL|TABLE|FIGURE|DIV|HR|PRE)$/.test(n.tagName)
          ) {
            volcar();
            nuevos.push(n);
          } else if (n.nodeName !== 'BR' || c.childNodes.length > 1) sueltos.push(n);
        }
        volcar();
      }
      continue;
    }
    const nodos: Node[] = [];
    Array.from(fila.cells).forEach((c, i) => {
      if (i > 0) nodos.push(document.createTextNode(sep));
      nodos.push(...enLinea(c));
    });
    parrafo(nodos);
    // El tabulador solo se ve si el párrafo conserva los blancos.
    if (sep === '\t') nuevos.at(-1)!.setAttribute('style', 'white-space:pre-wrap;tab-size:48px');
  }
  if (nuevos.length === 0) parrafo([]);
  a.tabla.replaceWith(...nuevos);
  nuevos.forEach((p) => p.normalize());
  placeCaretIn(nuevos[0]);
  return true;
}

/** El separador que llevan más líneas; tabulador, punto y coma, barra y coma, por ese orden. */
export function separadorDe(lineas: readonly string[]): string {
  const cuantas = (s: string): number => lineas.filter((l) => l.includes(s)).length;
  return (
    ['\t', ';', '|', ','].reduce<[string, number]>(
      (mejor, s) => (cuantas(s) > mejor[1] ? [s, cuantas(s)] : mejor),
      ['\t', 0],
    )[0] || '\t'
  );
}

/** Parte los nodos de un bloque por `sep`, conservando el formato de cada trozo. */
function partir(bloque: HTMLElement, sep: string): DocumentFragment[] {
  const out: DocumentFragment[] = [];
  const w = document.createTreeWalker(bloque, NodeFilter.SHOW_TEXT);
  const cortes: [Text, number][] = [];
  for (let n = w.nextNode() as Text | null; n; n = w.nextNode() as Text | null) {
    if (n.parentElement?.closest(FIJO)) continue;
    for (let i = n.data.indexOf(sep); i >= 0; i = n.data.indexOf(sep, i + 1)) cortes.push([n, i]);
  }
  // De atrás adelante: extraer un trozo no mueve lo que queda delante.
  for (const [n, i] of cortes.reverse()) {
    const r = document.createRange();
    r.setStart(n, i + 1);
    r.setEnd(bloque, bloque.childNodes.length);
    out.unshift(r.extractContents());
    n.deleteData(i, 1);
  }
  const primero = document.createDocumentFragment();
  primero.append(...Array.from(bloque.childNodes));
  return [primero, ...out];
}

/** Quita los blancos de los bordes de una celda, que estaban junto al separador. */
function recortar(celda: HTMLElement): void {
  celda.normalize();
  const w = document.createTreeWalker(celda, NodeFilter.SHOW_TEXT);
  const ts: Text[] = [];
  for (let n = w.nextNode() as Text | null; n; n = w.nextNode() as Text | null) ts.push(n);
  if (ts[0]) ts[0].data = ts[0].data.replace(/^[ \t\n]+/, '');
  const fin = ts.at(-1);
  if (fin) fin.data = fin.data.replace(/[ \t\n]+$/, '');
}

/** Los párrafos elegidos en una tabla: una fila por párrafo, una celda por separador. */
function textoATabla(value: string): boolean {
  let ps = parrafos().filter((p) => p.parentElement?.closest('table,nav') === null);
  const padre = ps[0]?.parentElement;
  if (!padre) return false;
  ps = ps.filter((p) => p.parentElement === padre);
  // De una lista, entera: una tabla no puede ir entre dos elementos.
  const lista = /^[OU]L$/.test(padre.tagName) ? padre : null;
  if (lista && (ps.length !== lista.children.length || lista.querySelector('ul,ol'))) return false;
  const sep =
    Object.values(SEPARADORES).find((s) => s === value) ??
    separadorDe(ps.map((p) => p.textContent ?? ''));
  const tabla = document.createElement('table');
  const cuerpo = document.createElement('tbody');
  tabla.append(cuerpo);
  (lista ?? ps[0]!).before(tabla);
  const filas = ps.map((p) => partir(p, sep));
  const cols = Math.max(...filas.map((f) => f.length));
  for (const f of filas) {
    const tr = document.createElement('tr');
    for (let c = 0; c < cols; c += 1) {
      const td = document.createElement('td');
      if (f[c]) td.append(f[c]!);
      recortar(td);
      if (!td.textContent && !td.querySelector('img,[contenteditable="false"]'))
        td.replaceChildren(document.createElement('br'));
      tr.append(td);
    }
    cuerpo.append(tr);
  }
  ps.forEach((p) => p.remove());
  lista?.remove();
  if (!tabla.nextElementSibling) {
    const p = document.createElement('p');
    p.append(document.createElement('br'));
    tabla.after(p); // siempre un sitio donde seguir escribiendo
  }
  placeCaretIn(tabla.rows[0]?.cells[0]);
  return true;
}
