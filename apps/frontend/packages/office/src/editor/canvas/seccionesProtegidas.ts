/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Secciones protegidas de Docus: un `<section data-sytue-seccion>` alrededor de unos párrafos
 * que solo pueden cambiar su propietario y las personas (`data-sytue-puede`, por su `sub`) o
 * los grupos (`data-sytue-grupos`) que ponga.
 *
 * Quien manda es el servidor: compara cada guardado con lo último que tiene y rechaza lo que
 * toque una sección ajena (`apps/nucleo/office/model/proteccion_secciones.go`). Lo de aquí es
 * para no llegar a eso: lo que se escribe, se borra o se pega sobre una sección ajena no entra,
 * y lo que la cambie por otro camino (un formato, un teclado que no deja cancelar) se repone en
 * el acto. Los grupos de quien escribe solo los conoce el servidor, así que una sección que
 * nombra grupos no se da por ajena: decide él.
 */
import type { RefObject } from 'preact';
import { useEffect } from 'preact/hooks';
import { useToast } from '@sytue/ui';
import { esPropietario, yo } from '../state/proteccion';
import type { EditorContext } from '../types';
import { dispatchInput, getEditorRoot, placeCaretIn, rangoVivo, topChild } from './exec';
import { conDeshacer, huella } from './historia';
import { quitarTabulaciones } from './tabulaciones';

const SECCION = 'data-sytue-seccion';
const PUEDE = 'data-sytue-puede';
const GRUPOS = 'data-sytue-grupos';
const SELECTOR = `[${SECCION}]`;

/** Quiénes pueden editar una sección además de su propietario. */
export interface Permitidos {
  personas: string[];
  grupos: string[];
}

const lista = (el: Element, atributo: string): string[] =>
  (el.getAttribute(atributo) ?? '').split(/\s+/).filter(Boolean);

export const permitidosDe = (el: Element): Permitidos => ({
  personas: lista(el, PUEDE),
  grupos: lista(el, GRUPOS),
});

function anotar(el: Element, { personas, grupos }: Permitidos): void {
  for (const [atributo, ids] of [
    [PUEDE, personas],
    [GRUPOS, grupos],
  ] as const)
    if (ids.length > 0) el.setAttribute(atributo, ids.join(' '));
    else el.removeAttribute(atributo);
}

/** La sección protegida en la que está el cursor. */
export function seccionDelCursor(): HTMLElement | null {
  const n = rangoVivo()?.commonAncestorContainer;
  const el = n instanceof Element ? n : (n?.parentElement ?? null);
  return el?.closest<HTMLElement>(SELECTOR) ?? null;
}

/** Lo que no va dentro de una sección: otra, las notas y los índices, y las capas de la página. */
const FUERA =
  'section,nav,script,[data-doc-header],[data-doc-footer],[data-sytue-page],[data-sytue-watermark],[data-sytue-styles],[data-sytue-mailmerge]';

/** Los bloques del folio que toca la selección; null si alguno no puede ir en una sección. */
function bloquesElegidos(root: HTMLElement): HTMLElement[] | null {
  const range = rangoVivo();
  const a = topChild(root, range?.startContainer ?? null);
  const z = topChild(root, range?.endContainer ?? null);
  if (!a || !z) return null;
  const hijos = Array.from(root.children) as HTMLElement[];
  const tramo = hijos.slice(hijos.indexOf(a), hijos.indexOf(z) + 1);
  return tramo.some((el) => el.matches(FUERA) || el.querySelector(SELECTOR)) ? null : tramo;
}

/** Protege los párrafos elegidos. false si no se puede: ya incluyen una sección, o las notas. */
export function protegerSeccion(permitidos: Permitidos): boolean {
  const root = getEditorRoot();
  const tramo = root && bloquesElegidos(root);
  const primero = tramo?.[0];
  if (!root || !tramo || !primero) return false;
  conDeshacer(root, () => {
    const s = document.createElement('section');
    s.setAttribute(SECCION, crypto.randomUUID().slice(0, 8));
    anotar(s, permitidos);
    primero.before(s);
    s.append(...tramo);
    placeCaretIn(primero);
    dispatchInput();
  });
  return true;
}

export function cambiarPermitidos(seccion: HTMLElement, permitidos: Permitidos): void {
  const root = getEditorRoot();
  if (!root?.contains(seccion)) return;
  conDeshacer(root, () => {
    anotar(seccion, permitidos);
    dispatchInput();
  });
}

/** Quita la protección; los párrafos se quedan donde están. */
export function desprotegerSeccion(seccion: HTMLElement): void {
  const root = getEditorRoot();
  if (!root?.contains(seccion)) return;
  conDeshacer(root, () => {
    const primero = seccion.firstElementChild;
    seccion.replaceWith(...Array.from(seccion.childNodes));
    if (primero) placeCaretIn(primero);
    dispatchInput();
  });
}

/* ---------- lo que no se puede tocar ---------- */

function esAjena(el: Element): boolean {
  if (esPropietario()) return false;
  const p = permitidosDe(el);
  return p.grupos.length === 0 && !p.personas.includes(yo().sub);
}

export const ajenasDe = (root: ParentNode): HTMLElement[] =>
  Array.from(root.querySelectorAll<HTMLElement>(SELECTOR)).filter(esAjena);

/** Los tramos que va a cambiar una entrada: los que dice el navegador o, si no, la selección. */
function tramosDe(event: InputEvent): Range[] {
  const suyos = event.getTargetRanges?.() ?? [];
  if (suyos.length === 0) return [rangoVivo()].filter((r) => r !== null);
  return suyos.map((s) => {
    const r = document.createRange();
    r.setStart(s.startContainer, s.startOffset);
    r.setEnd(s.endContainer, s.endOffset);
    return r;
  });
}

interface Foto {
  huella: string;
  html: string;
  atributos: [string, string][];
}

const fotoDe = (el: HTMLElement): Foto => ({
  huella: huella(el),
  html: quitarTabulaciones(el.innerHTML),
  atributos: Array.from(el.attributes, (a): [string, string] => [a.name, a.value]),
});

/** Deja una sección como estaba. Devuelve si había cambiado. */
function reponer(el: HTMLElement, f: Foto): boolean {
  const igual =
    huella(el) === f.huella &&
    el.attributes.length === f.atributos.length &&
    f.atributos.every(([k, v]) => el.getAttribute(k) === v);
  if (igual) return false;
  for (const k of el.getAttributeNames()) el.removeAttribute(k);
  for (const [k, v] of f.atributos) el.setAttribute(k, v);
  el.innerHTML = f.html;
  return true;
}

/** Una sección pegada no trae su protección: repetiría la suya, o abriría una que no es de quien pega. */
function soltarPegadas(root: HTMLElement, antes: ReadonlySet<Element>): void {
  const ids = new Set(Array.from(antes, (el) => el.getAttribute(SECCION)));
  for (const el of Array.from(root.querySelectorAll(SELECTOR))) {
    if (antes.has(el)) continue;
    if (esPropietario() && !ids.has(el.getAttribute(SECCION))) continue; // la cortó y la pega
    el.replaceWith(...Array.from(el.childNodes));
  }
}

const ESTILO = 'sytue-editor-secciones';

/** El tinte de las secciones ajenas: depende de quién mira, y en el documento no puede quedar nada. */
function pintarAjenas(): void {
  let el = document.getElementById(ESTILO);
  if (!el) {
    el = document.createElement('style');
    el.id = ESTILO;
    document.head.appendChild(el);
  }
  el.textContent = esPropietario()
    ? ''
    : `.sytue-editor .sytue-page ${SELECTOR}:not([${PUEDE}~=${JSON.stringify(yo().sub)}]):not([${GRUPOS}])` +
      '{background:color-mix(in srgb,var(--sytue-neutral-500) 9%,transparent);cursor:not-allowed}';
}

/** Lo que tarda en repetirse el aviso mientras se sigue tecleando dentro. */
const ENTRE_AVISOS_MS = 4000;

/** Impide cambiar en el folio las secciones ajenas. */
export function useSeccionesProtegidas(
  pageRef: RefObject<HTMLElement | null>,
  ctx: Pick<EditorContext, 't' | 'contentEpoch' | 'esPropietario'>,
): void {
  const { t, contentEpoch } = ctx;
  const { notify } = useToast();
  useEffect(() => {
    const page = pageRef.current;
    if (!page) return;
    pintarAjenas();
    let avisado = -Infinity;
    const avisar = (): void => {
      if (performance.now() - avisado < ENTRE_AVISOS_MS) return;
      avisado = performance.now();
      notify({
        tone: 'warning',
        title: t('doc.msg.sectionProtected'),
        description: t('section.protect.blocked'),
        duration: ENTRE_AVISOS_MS,
      });
    };
    const fotos = new Map(ajenasDe(page).map((el) => [el, fotoDe(el)] as const));
    let antesDePegar: ReadonlySet<Element> | null = null;

    const alIr = (event: InputEvent): void => {
      antesDePegar = event.inputType.startsWith('insertFrom')
        ? new Set(page.querySelectorAll(SELECTOR))
        : null;
      if (fotos.size === 0 || event.inputType.startsWith('history')) return;
      const ajenas = ajenasDe(page);
      if (!tramosDe(event).some((r) => ajenas.some((el) => r.intersectsNode(el)))) return;
      event.preventDefault();
      event.stopImmediatePropagation();
      avisar();
    };
    const alEntrar = (): void => {
      if (antesDePegar) soltarPegadas(page, antesDePegar);
      antesDePegar = null;
      let tocada = false;
      for (const [el, f] of fotos) if (page.contains(el) && reponer(el, f)) tocada = true;
      if (tocada) avisar();
    };
    // En captura: antes que el control de cambios, el autoformato y el guardado.
    page.addEventListener('beforeinput', alIr as EventListener, true);
    page.addEventListener('input', alEntrar, true);
    return () => {
      page.removeEventListener('beforeinput', alIr as EventListener, true);
      page.removeEventListener('input', alEntrar, true);
    };
  }, [pageRef, contentEpoch, ctx.esPropietario, t, notify]);
}
