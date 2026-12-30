/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Pinta las marcas de lo que no se ve (signosOcultos.ts) encima del folio.
 */
import type { JSX } from 'preact';
import { marcasDe, type Marca } from './signosOcultos';
import { TelaEncima, type Lienzo, type TelaProps } from './TelaEncima';

export const MarcasOcultas = (props: TelaProps): JSX.Element => (
  <TelaEncima {...props} class="sytue-marcas" pintar={pintarMarcas} />
);

function pintarMarcas({ g, arriba, alto, z }: Lienzo, folio: HTMLElement): void {
  const rango = document.createRange();
  const deTexto = (t: Node, desde: number, hasta: number): DOMRect[] => {
    rango.setStart(t, desde);
    rango.setEnd(t, hasta);
    return Array.from(rango.getClientRects());
  };
  const seVe = (n: Node): boolean => {
    if (n instanceof Text) return n.data !== '' && deTexto(n, 0, n.data.length).length > 0;
    if (n.nodeName === 'BR') return true;
    const r = (n as Element).getBoundingClientRect();
    // Sin alto, lo que tenga dentro puede ir a otro sitio (un cuadro de texto).
    return r.height === 0 || (r.bottom >= arriba && r.top <= arriba + alto);
  };
  /** Dónde va cada una: la caja de su carácter o, al final de un párrafo, el canto de lo último. */
  const sitioDe = ({ nodo, en }: Marca): DOMRect | undefined => {
    if (!(nodo instanceof Text)) {
      const r = (nodo as Element).getBoundingClientRect();
      const vacio = nodo.nodeName === 'BR' || nodo.firstChild === null;
      return new DOMRect(vacio && nodo.nodeName !== 'IMG' ? r.left : r.right, r.top, 0, r.height);
    }
    if (en !== null) {
      const tab = nodo.data[en] === '\t' && nodo.parentElement?.closest('[data-tab-vivo]');
      return tab ? tab.getBoundingClientRect() : deTexto(nodo, en, en + 1).at(-1);
    }
    const r = deTexto(nodo, nodo.data.length - 1, nodo.data.length).at(-1);
    return r && new DOMRect(r.right, r.top, 0, r.height);
  };
  const cuerpos = new Map<Element, number>();
  const cuerpoDe = (n: Node): number => {
    const el = n instanceof Text || n.nodeName === 'BR' ? n.parentElement! : (n as Element);
    let c = cuerpos.get(el);
    if (c === undefined) cuerpos.set(el, (c = parseFloat(getComputedStyle(el).fontSize) * z));
    return c;
  };
  for (const m of marcasDe(folio, seVe)) {
    const r = sitioDe(m);
    if (!r || (m.signo === '·' && r.width === 0)) continue;
    const cuerpo = cuerpoDe(m.nodo);
    const base = r.top + r.height / 2 + cuerpo * 0.35;
    if (m.signo === '·') {
      g.beginPath();
      g.arc(
        r.left + r.width / 2,
        base - cuerpo * 0.28,
        Math.max(0.8, cuerpo * 0.05),
        0,
        2 * Math.PI,
      );
      g.fill();
      continue;
    }
    g.font = `${cuerpo}px Figtree, sans-serif`;
    g.textAlign = m.en !== null && r.width > 0 ? 'center' : 'left';
    g.fillText(m.signo, r.left + r.width / 2, base);
  }
}
