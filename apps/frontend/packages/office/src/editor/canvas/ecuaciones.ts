/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las ecuaciones en el folio: pintarlas, encontrar la del cursor y ponerlas. El documento guarda un
 * `<span>` de una pieza con su LaTeX y cómo se lee; el MathML vive en su raíz de sombra, así que ni
 * entra en el HTML que se guarda ni hay que quitarlo de él. Gemelo de Fyne: `docus/ecuaciones.go`.
 */
import {
  ATRIBUTO_APARTE,
  ATRIBUTO_ECUACION,
  ECUACION,
  HUECO,
  ecuacionHtml,
  limpiar,
  lineal,
  mathml,
} from '../ecuaciones';
import type { EditorCommand } from '../types';
import { esInsercionDe, marcarNodo } from '../trackchanges';
import {
  borrarPieza,
  closestInRoot,
  currentAuthor,
  dispatchInput,
  getEditorRoot,
  rangoVivo,
  rastreando,
  sitioRastreado,
} from './exec';
import { conDeshacer } from './historia';
import { seleccionar } from './ordenes';
import { ajenasDe } from './seccionesProtegidas';

export const latexDe = (el: Element): string => el.getAttribute(ATRIBUTO_ECUACION) ?? '';
export const vaAparte = (el: Element): boolean => el.getAttribute(ATRIBUTO_APARTE) === 'block';

/** El marco de la elegida va dentro de la sombra: en el `<span>` quedaría en el documento. */
const ESTILO =
  '<style>:host{display:inline-block;cursor:pointer}math{font-size:1.1em}' +
  'math[data-elegida]{outline:2px solid var(--editor-select);outline-offset:2px}</style>';
const pintadas = new WeakMap<Element, string>();

/** Pinta las que falten o hayan cambiado. Un nodo nuevo —pegado, deshecho— llega sin su sombra. */
export function pintarEcuaciones(root: ParentNode): void {
  root.querySelectorAll<HTMLElement>(ECUACION).forEach((el) => {
    const latex = latexDe(el);
    const firma = `${vaAparte(el)} ${latex}`;
    if (el.shadowRoot && pintadas.get(el) === firma) return;
    pintadas.set(el, firma);
    // Lo que se pinta sale entero de `mathml`, que escapa todo el texto del documento.
    (el.shadowRoot ?? el.attachShadow({ mode: 'open' })).innerHTML =
      ESTILO + mathml(latex || HUECO, vaAparte(el));
    const leida = lineal(latex);
    if (el.textContent !== leida) el.textContent = leida;
  });
}

/** Pinta las ecuaciones del folio y las que vayan llegando, y enmarca la elegida. Devuelve cómo
 *  dejar de hacerlo. */
export function atenderEcuaciones(root: HTMLElement): () => void {
  pintarEcuaciones(root);
  const vigia = new MutationObserver(() => pintarEcuaciones(root));
  vigia.observe(root, {
    childList: true,
    subtree: true,
    attributes: true,
    attributeFilter: [ATRIBUTO_ECUACION, ATRIBUTO_APARTE],
  });
  let marcada: Element | null = null;
  const enmarcar = (): void => {
    const elegida = root.contains(document.getSelection()?.anchorNode ?? null)
      ? ecuacionElegida()
      : null;
    const math = elegida?.shadowRoot?.querySelector('math') ?? null;
    if (math === marcada) return;
    marcada?.removeAttribute('data-elegida');
    math?.setAttribute('data-elegida', '');
    marcada = math;
  };
  document.addEventListener('selectionchange', enmarcar);
  return () => {
    vigia.disconnect();
    document.removeEventListener('selectionchange', enmarcar);
  };
}

const comoEcuacion = (n: Node | null | undefined): HTMLElement | null =>
  n instanceof HTMLElement && n.matches(ECUACION) ? n : null;

/** La ecuación que es todo lo elegido, o null. */
export function ecuacionElegida(): HTMLElement | null {
  const r = rangoVivo();
  const root = getEditorRoot();
  if (!r || !root || r.collapsed) return null;
  const tocadas = [...root.querySelectorAll<HTMLElement>(ECUACION)].filter((el) =>
    r.intersectsNode(el),
  );
  return tocadas.length === 1 && r.toString() === tocadas[0]!.textContent ? tocadas[0]! : null;
}

/** La ecuación elegida o la que el cursor tiene al lado. */
export function ecuacionDelCursor(): HTMLElement | null {
  const r = rangoVivo();
  if (!r) return null;
  const { startContainer: n, startOffset: o } = r;
  const dentro = closestInRoot(n, ECUACION) ?? ecuacionElegida();
  if (dentro || !r.collapsed) return dentro;
  if (n instanceof Text) {
    return (
      (o === n.length ? comoEcuacion(n.nextSibling) : null) ??
      (o === 0 ? comoEcuacion(n.previousSibling) : null)
    );
  }
  return comoEcuacion(n.childNodes[o - 1]) ?? comoEcuacion(n.childNodes[o]);
}

export function elegirEcuacion(el: HTMLElement): void {
  const padre = el.parentNode;
  if (!padre) return;
  const i = Array.prototype.indexOf.call(padre.childNodes, el);
  seleccionar(padre, i, padre, i + 1);
}

/** El color, el resaltado y el cuerpo de la ecuación elegida van en su `<span>`: el navegador no
 *  formatea lo que no se edita. Dice si la orden era para ella. */
export function formatearEcuacion(command: EditorCommand, value = ''): boolean {
  const prop = {
    color: 'color',
    highlight: 'background-color',
    size: 'font-size',
    clearFormat: '',
  }[command as string];
  const root = getEditorRoot();
  const eq = prop === undefined ? null : ecuacionElegida();
  if (prop === undefined || !eq || !root || (command === 'size' && !value.endsWith('pt'))) {
    return false;
  }
  conDeshacer(root, () => {
    if (prop) eq.style.setProperty(prop, value);
    if (!prop || !eq.getAttribute('style')) eq.removeAttribute('style');
    dispatchInput();
  });
  return true;
}

/** Si de un nodo se ve algo. */
const seVe = (n: Node): boolean =>
  (n.textContent ?? '').trim() !== '' ||
  (n instanceof Element && (n.matches('img,svg') || n.querySelector('img,svg') !== null));

const parrafoVacio = (): HTMLElement => {
  const p = document.createElement('p');
  p.append(document.createElement('br'));
  return p;
};

/** Deja una ecuación sola en su párrafo, centrado: lo de delante y lo de detrás, en los suyos. En un
 *  elemento de lista o en una celda sin párrafos se queda donde está. */
function aislar(eq: HTMLElement): void {
  const bloque = closestInRoot(eq, 'p,h1,h2,h3,h4,h5,h6');
  if (!bloque) return;
  const p = document.createElement('p');
  p.style.textAlign = 'center';
  const r = document.createRange();
  r.selectNodeContents(bloque);
  r.setStartAfter(eq);
  const detras = r.extractContents();
  bloque.after(p);
  p.append(eq);
  if (seVe(detras)) {
    const resto = bloque.cloneNode(false) as HTMLElement;
    resto.removeAttribute('id');
    resto.append(detras);
    p.after(resto);
  } else if (!p.nextElementSibling) p.after(parrafoVacio());
  if (!seVe(bloque)) bloque.remove();
}

/** Donde va una ecuación nueva: el cursor o, si no se sabe, el final del documento. */
function sitio(root: HTMLElement): Range {
  const vivo = rangoVivo();
  if (vivo) return vivo.cloneRange();
  const r = document.createRange();
  const ultimo = root.lastElementChild ?? root.appendChild(parrafoVacio());
  r.selectNodeContents(ultimo);
  r.collapse(false);
  return r;
}

const nuevaEcuacion = (latex: string, aparte: boolean): HTMLElement => {
  const t = document.createElement('template');
  t.innerHTML = ecuacionHtml(latex, aparte);
  return t.content.firstElementChild as HTMLElement;
};

/** Cambia o quita, con el control de cambios, una que ya estaba: sale la vieja y entra la nueva. */
function cambiarRastreada(vieja: HTMLElement, latex: string, aparte: boolean): HTMLElement | null {
  const era = vaAparte(vieja);
  if (latex === latexDe(vieja) && aparte === era) return vieja;
  borrarPieza(vieja, false);
  if (!latex) return null;
  const eq = nuevaEcuacion(latex, aparte);
  const css = vieja.getAttribute('style');
  if (css) eq.setAttribute('style', css);
  marcarNodo(eq, 'ins', currentAuthor(), Date.now());
  vieja.after(eq);
  if (aparte && !era) aislar(eq);
  return eq;
}

/**
 * Pone una ecuación en lugar de otra o, sin ella, en el cursor; sin LaTeX, la quita. Con el control
 * de cambios queda marcada. Todo en un paso de deshacer.
 */
export function ponerEcuacion(vieja: HTMLElement | null, latex: string, aparte: boolean): void {
  const root = getEditorRoot();
  if (!root) return;
  latex = limpiar(latex);
  let r = sitio(root);
  const donde = vieja ?? r.startContainer;
  if (ajenasDe(root).some((el) => el.contains(donde)) || (!vieja && !latex)) return;
  root.focus({ preventScroll: true });
  conDeshacer(root, () => {
    let eq = vieja;
    if (eq && rastreando() && !esInsercionDe(eq, currentAuthor())) {
      eq = cambiarRastreada(eq, latex, aparte);
    } else if (eq && latex) {
      const era = vaAparte(eq);
      eq.setAttribute(ATRIBUTO_ECUACION, latex);
      if (aparte) eq.setAttribute(ATRIBUTO_APARTE, 'block');
      else eq.removeAttribute(ATRIBUTO_APARTE);
      eq.textContent = lineal(latex);
      if (aparte && !era) aislar(eq);
    } else if (eq) {
      const padre = eq.parentElement!;
      const i = Array.prototype.indexOf.call(padre.childNodes, eq);
      eq.remove();
      if (!padre.hasChildNodes()) padre.append(document.createElement('br'));
      seleccionar(padre, i, padre, i);
      eq = null;
    } else {
      eq = nuevaEcuacion(latex, aparte);
      if (rastreando()) {
        r = sitioRastreado(r);
        marcarNodo(eq, 'ins', currentAuthor(), Date.now());
      }
      r.deleteContents();
      r.insertNode(eq);
      const bloque = closestInRoot(eq, 'p,h1,h2,h3,h4,h5,h6,li,td,th');
      if (!bloque) {
        const p = document.createElement('p');
        eq.replaceWith(p);
        p.append(eq);
      } else if (bloque.lastChild instanceof HTMLBRElement) bloque.lastChild.remove();
      if (aparte) aislar(eq);
    }
    if (eq) detrasDe(eq);
    pintarEcuaciones(root);
    dispatchInput();
  });
}

/** El cursor, detrás: si va aparte, en el párrafo siguiente. */
function detrasDe(eq: HTMLElement): void {
  const padre = eq.parentElement!;
  const sigue = vaAparte(eq) ? padre.nextElementSibling : null;
  if (sigue?.matches('p,h1,h2,h3,h4,h5,h6')) {
    seleccionar(sigue, 0, sigue, 0);
    return;
  }
  const i = Array.prototype.indexOf.call(padre.childNodes, eq) + 1;
  seleccionar(padre, i, padre, i);
}
