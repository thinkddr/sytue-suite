/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Deshacer de lo que el navegador no sabe deshacer. Su historial solo conoce lo que pasa por
 * execCommand; ordenar una tabla, mover una sección o cambiar un enlace tocan el DOM a mano y
 * Ctrl+Z se los saltaba y deshacía lo de antes. Aquí se guarda cómo estaba y cómo queda cada
 * nodo que uno de esos comandos cambia, y se revierte ENTERO, en un paso, sobre los mismos
 * nodos: así lo que el navegador guardó antes y después sigue valiendo.
 *
 * Se comparan dos fotos y no se graba con un MutationObserver: el observador no ve lo que se
 * mueve dentro de un nodo aún suelto (las celdas de «Convertir texto en tabla»), y al rehacer
 * faltaría.
 *
 * Los dos historiales se turnan por el estado del folio: si el HTML es justo el que dejó el
 * último comando de aquí, Ctrl+Z es suyo; si se ha escrito después, es del navegador, y cuando
 * lo escrito se deshace el folio vuelve a coincidir y le toca a este.
 */
import { quitarSobrantes } from './formatoRastreado';
import { quitarTabulaciones } from './tabulaciones';

export interface Extremos {
  a: Node;
  ao: number;
  b: Node;
  bo: number;
}

interface Estado {
  hijos: ChildNode[];
  atributos: [string, string][];
  texto: string | null;
}

interface Paso {
  /** Los nodos que cambian; sin `antes`, el comando lo creó; sin `despues`, lo quitó. */
  cambios: { n: Node; antes?: Estado; despues?: Estado }[];
  antes: string;
  despues: string;
  selAntes: Extremos | null;
  selDespues: Extremos | null;
}

/** Los pasos que se recuerdan: cada uno retiene los nodos que quitó. */
const TOPE = 100;

let raiz: HTMLElement | null = null;
let hechos: Paso[] = [];
let deshechos: Paso[] = [];
let grabando = false;

/** Con un folio nuevo (o su contenido recargado) los nodos guardados ya no son de nadie. */
export function olvidarHistoria(root: HTMLElement | null = null): void {
  raiz = root;
  hechos = [];
  deshechos = [];
}

/**
 * El HTML con que se comparan los estados: sin lo que el editor repinta por su cuenta —el
 * número de página cambia al desplazarse, los tabuladores se envuelven al medir—, que no es
 * un cambio de quien escribe.
 */
export function huella(root: HTMLElement): string {
  let html = quitarTabulaciones(root.innerHTML);
  if (html.includes('data-page-field') || html.includes('data-embed')) {
    const t = document.createElement('template');
    t.innerHTML = html;
    t.content
      .querySelectorAll('[data-page-field],[data-embed]')
      .forEach((n) => (n.textContent = ''));
    html = t.innerHTML;
  }
  return html;
}

/** La selección, por si lo que se hace la mueve ([reponer]). */
export function extremos(root: HTMLElement): Extremos | null {
  const sel = document.getSelection();
  if (!sel || sel.rangeCount === 0) return null;
  const r = sel.getRangeAt(0);
  if (!root.contains(r.commonAncestorContainer)) return null;
  return { a: r.startContainer, ao: r.startOffset, b: r.endContainer, bo: r.endOffset };
}

const largo = (n: Node): number => (n instanceof CharacterData ? n.length : n.childNodes.length);

export function reponer(root: HTMLElement, e: Extremos | null): void {
  if (!e || !root.contains(e.a) || !root.contains(e.b)) return;
  const r = document.createRange();
  r.setStart(e.a, Math.min(e.ao, largo(e.a)));
  r.setEnd(e.b, Math.min(e.bo, largo(e.b)));
  const sel = document.getSelection();
  sel?.removeAllRanges();
  sel?.addRange(r);
}

const mismos = (a: readonly Node[], b: readonly Node[]): boolean =>
  a.length === b.length && a.every((x, i) => x === b[i]);

/** Cómo está cada nodo del folio. Los atributos del propio folio son del editor, no del documento. */
function foto(root: HTMLElement): Map<Node, Estado> {
  const out = new Map<Node, Estado>();
  const pasea = document.createTreeWalker(root, NodeFilter.SHOW_ALL);
  for (let n: Node | null = root; n; n = pasea.nextNode())
    out.set(n, {
      hijos: Array.from(n.childNodes),
      atributos:
        n instanceof Element && n !== root
          ? Array.from(n.attributes, (x): [string, string] => [x.name, x.value])
          : [],
      texto: n instanceof CharacterData ? n.data : null,
    });
  return out;
}

function diferencia(antes: Map<Node, Estado>, despues: Map<Node, Estado>): Paso['cambios'] {
  const out: Paso['cambios'] = [];
  for (const [n, d] of despues) {
    const a = antes.get(n);
    if (!a) out.push({ n, despues: d });
    else if (
      a.texto !== d.texto ||
      !mismos(a.hijos, d.hijos) ||
      String(a.atributos) !== String(d.atributos)
    )
      out.push({ n, antes: a, despues: d });
  }
  for (const [n, a] of antes) if (!despues.has(n)) out.push({ n, antes: a });
  return out;
}

/**
 * Ejecuta `cambio`, que toca el DOM del folio a mano (y emite su `input`), como UN paso de
 * deshacer. Anidado, cuenta el de fuera.
 */
export function conDeshacer<T>(root: HTMLElement, cambio: () => T): T {
  if (grabando) return cambio();
  if (raiz !== root) olvidarHistoria(root);
  const antes = huella(root);
  const selAntes = extremos(root);
  const eran = foto(root);
  grabando = true;
  let r: T;
  try {
    r = cambio();
  } finally {
    grabando = false;
  }
  const despues = huella(root);
  if (despues === antes) return r;
  hechos.push({
    cambios: diferencia(eran, foto(root)),
    antes,
    despues,
    selAntes,
    selDespues: extremos(root),
  });
  if (hechos.length > TOPE) hechos.shift();
  deshechos = [];
  return r;
}

/** Lo que se retoca a mano justo detrás de un comando de aquí (la marca de su formato) va en su mismo
 *  paso. Detrás de uno del navegador no hay paso que ampliar. */
export function enElMismoPaso(root: HTMLElement, cambio: () => void): void {
  const p = raiz === root ? hechos.at(-1) : undefined;
  const eran = p && !grabando && huella(root) === p.despues ? foto(root) : null;
  cambio();
  if (!p || !eran) return;
  for (const c of diferencia(eran, foto(root))) {
    const ya = p.cambios.find((x) => x.n === c.n);
    if (ya && c.despues) ya.despues = c.despues;
    else p.cambios.push(c);
  }
  p.despues = huella(root);
}

/** El HTML sin las marcas de formato: el navegador deshace el cambio, pero no sabe de la suya. */
const sinFormatos = (html: string): string =>
  html.replace(
    / data-track-antes="[^"]*"(?: data-(?:author|author-id|ts|track-color)="[^"]*")*/g,
    '',
  );

function aplicar(p: Paso, haciaAtras: boolean): void {
  const tocan = p.cambios.flatMap(({ n, antes, despues }) => {
    const e = haciaAtras ? antes : despues;
    return e ? [{ n, e }] : [];
  });
  // Primero se sueltan todos los hijos: colocarlos de uno en uno puede meter un nodo en sí mismo.
  const mueven = tocan.filter(({ n, e }) => !mismos(Array.from(n.childNodes), e.hijos));
  for (const { n } of mueven) (n as Element).replaceChildren();
  for (const { n, e } of mueven) (n as Element).append(...e.hijos);
  for (const { n, e } of tocan) {
    if (n instanceof CharacterData && e.texto !== null && n.data !== e.texto) n.data = e.texto;
    if (!(n instanceof Element) || n === raiz) continue;
    // En el mismo orden, que el HTML con que se comparan los estados también lo dice.
    const nombres = n.getAttributeNames();
    if (String(nombres) !== String(e.atributos.map(([k]) => k)))
      nombres.forEach((k) => n.removeAttribute(k));
    for (const [k, v] of e.atributos) if (n.getAttribute(k) !== v) n.setAttribute(k, v);
  }
}

const toca = (root: HTMLElement, rehacer: boolean): Paso | null => {
  const p = root === raiz ? (rehacer ? deshechos : hechos).at(-1) : undefined;
  return p && sinFormatos(huella(root)) === sinFormatos(rehacer ? p.antes : p.despues) ? p : null;
};

/** ¿Es el siguiente paso de deshacer (o rehacer) uno de estos? */
export const hayHistoria = (root: HTMLElement | null, rehacer = false): boolean =>
  root !== null && toca(root, rehacer) !== null;

/**
 * Deshace (o rehace) el último comando hecho a mano, si es lo último que ha pasado. Devuelve
 * false si le toca al navegador.
 */
export function moverHistoria(root: HTMLElement, rehacer = false): boolean {
  const p = toca(root, rehacer);
  if (!p) return false;
  (rehacer ? deshechos : hechos).pop();
  (rehacer ? hechos : deshechos).push(p);
  aplicar(p, !rehacer);
  quitarSobrantes(root);
  // Si el navegador rehízo por su cuenta alguno de esos nodos, vale el HTML guardado: antes
  // perder su historial que dejar el folio a medias.
  const debe = rehacer ? p.despues : p.antes;
  if (huella(root) !== debe) {
    root.innerHTML = debe;
    olvidarHistoria(root);
  }
  reponer(root, rehacer ? p.selDespues : p.selAntes);
  root.dispatchEvent(new Event('input', { bubbles: true }));
  return true;
}
