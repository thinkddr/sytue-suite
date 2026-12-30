/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las marcas de lo que no se ve: el fin de cada párrafo (¶) y de cada celda (¤), los espacios (·; ° si no
 * dejan partir), los tabuladores (→), los saltos de renglón (↵) y los guiones opcionales (¬). Son de la
 * vista: aquí se dice cuáles hay y dónde, y MarcasOcultas.tsx las pinta en un lienzo aparte. Lo mismo hace
 * la app nativa en apps/fyne/editor/docus/marcas.go; test/vectores/docus-marcas.json fija las dos.
 */

export interface Marca {
  signo: string;
  /** La hoja del árbol a la que sigue o que sustituye. */
  nodo: Node;
  /** El carácter que marca; en el fin de un párrafo, null. */
  en: number | null;
}

const BLOQUE = 'p,h1,h2,h3,h4,h5,h6,li,td,th,blockquote,pre,dt,dd,figcaption,caption,div';
/** Lo que va de una pieza: una capa, un campo, una ecuación, un salto de página. */
const PIEZA = '[contenteditable="false"],img';
const SIGNOS: Record<string, string> = {
  ' ': '·',
  '\n': '·',
  '\u00a0': '°',
  '\t': '→',
  '\u00ad': '¬',
};

/** Las del árbol, en su orden. `seVe` deja fuera lo que no se pinta. */
export function marcasDe(raiz: Element, seVe: (n: Node) => boolean): Marca[] {
  const out: Marca[] = [];
  let bloque: Element | null = null;
  let ultima: Node | null = null;
  /** Un `<br>` se marca al saber que le sigue algo: el último de un párrafo solo le da su alto. */
  const cerrar = (): void => {
    if (!bloque || !ultima) return;
    const celda = bloque.closest('td,th');
    const fin = celda && (bloque === celda || bloque === celda.lastElementChild);
    out.push({ signo: fin ? '¤' : '¶', nodo: ultima, en: null });
  };
  const w = document.createTreeWalker(raiz, NodeFilter.SHOW_ELEMENT | NodeFilter.SHOW_TEXT, (n) => {
    if (!seVe(n)) return NodeFilter.FILTER_REJECT;
    if (n instanceof Text || n.nodeName === 'BR') return NodeFilter.FILTER_ACCEPT;
    const el = n as Element;
    if (el.matches(PIEZA))
      return el.matches('div,nav,figure,hr') ? NodeFilter.FILTER_REJECT : NodeFilter.FILTER_ACCEPT;
    return el.matches(BLOQUE) && !el.firstChild ? NodeFilter.FILTER_ACCEPT : NodeFilter.FILTER_SKIP;
  });
  for (let n = w.nextNode(); n; n = w.nextNode()) {
    const suyo = (n instanceof Element ? n : n.parentElement)?.closest(BLOQUE) ?? null;
    if (suyo !== bloque) cerrar();
    else if (ultima?.nodeName === 'BR') out.push({ signo: '↵', nodo: ultima, en: 0 });
    bloque = suyo;
    ultima = n;
    // De una pieza no se mira dentro.
    let dentro: Node = n;
    while (dentro.lastChild) dentro = dentro.lastChild;
    w.currentNode = dentro;
    if (n instanceof Text)
      for (let i = 0; i < n.data.length; i++) {
        const signo = SIGNOS[n.data[i]!];
        if (signo) out.push({ signo, nodo: n, en: i });
      }
  }
  cerrar();
  return out;
}
