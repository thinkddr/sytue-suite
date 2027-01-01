/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se MIRA del folio y no lo cambia: ir a un punto, abrir un enlace y el modo
 * concentración.
 */

const suave = (): ScrollBehavior =>
  typeof matchMedia === 'function' && matchMedia('(prefers-reduced-motion: reduce)').matches
    ? 'auto'
    : 'smooth';

/** Lleva el folio a un elemento y deja el cursor al principio. */
export function irAlElemento(root: HTMLElement, el: Element): void {
  root.focus({ preventScroll: true });
  const r = document.createRange();
  r.selectNodeContents(el);
  r.collapse(true);
  const sel = document.getSelection();
  sel?.removeAllRanges();
  sel?.addRange(r);
  el.scrollIntoView({ block: 'center', behavior: suave() });
}

/** Abre el destino de un enlace: un ancla del documento, dentro; lo demás, en otra pestaña. */
export function abrirEnlace(root: HTMLElement, href: string): void {
  const destino = href.trim();
  if (destino.startsWith('#')) {
    let id = destino.slice(1);
    try {
      id = decodeURIComponent(id);
    } catch {
      // un «%» suelto: el id es tal cual
    }
    if (!id) return;
    const el = Array.from(root.querySelectorAll('[id]')).find((x) => x.id === id);
    if (el) irAlElemento(root, el);
    return;
  }
  // El saneador ya quita lo demás; aquí se vuelve a mirar porque es donde se navega.
  if (/^(https?|mailto):/i.test(destino)) window.open(destino, '_blank', 'noopener,noreferrer');
}

/** La regla que atenúa todo menos el bloque n-ésimo del folio (desde 1). */
export const REGLA_CONCENTRACION = (n: number): string =>
  `.sytue-editor .sytue-page>:not(:nth-child(${n})){opacity:.35;transition:opacity .2s}` +
  '@media (prefers-reduced-motion:reduce){.sytue-editor .sytue-page>*{transition:none!important}}';

/** Deja el cursor a media altura, como el papel en una máquina de escribir. */
export function centrarCursor(scroller: HTMLElement): void {
  const sel = document.getSelection();
  if (!sel || sel.rangeCount === 0 || !sel.isCollapsed) return; // seleccionar no mueve la vista
  const r = sel.getRangeAt(0);
  const caja =
    r.getClientRects()[0] ??
    (r.startContainer instanceof Element
      ? r.startContainer
      : r.startContainer.parentElement
    )?.getBoundingClientRect();
  if (!caja) return;
  const marco = scroller.getBoundingClientRect();
  const falta = caja.top + caja.height / 2 - (marco.top + marco.height / 2);
  if (Math.abs(falta) > caja.height) scroller.scrollBy({ top: falta, behavior: suave() });
}
