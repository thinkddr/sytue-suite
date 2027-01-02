/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Tab en el folio, como en Word: en una tabla va de celda en celda; en una lista cambia de nivel, y en un
 * párrafo pone un tabulador. Gemelo de `tecla_tab.go`, con los vectores de `docus-tabulador.json`.
 *
 * Quien lo llama deja pasar el Tab que sigue a Escape: sin esa salida, quien va con el teclado se quedaría
 * encerrado en el texto.
 */
import { closestInRoot, dispatchInput, exec, placeCaretIn, rangoVivo, trackInsert } from './exec';
import { conDeshacer } from './historia';

const BLOQUE = 'p,h1,h2,h3,h4,h5,h6,blockquote,li,div,pre';
const OBJETO = 'img,svg,br,hr,input';
/** Media pulgada, el de las tablas que pasan a texto. */
const PASO = '48px';

/** Dice si la tecla era suya. */
export function teclaTab(root: HTMLElement, atras: boolean, rastrear: boolean): boolean {
  const rango = rangoVivo();
  if (!rango || !root.contains(rango.commonAncestorContainer)) return false;
  // El encabezado y el pie son una línea sin tabuladores.
  if (closestInRoot(rango.startContainer, '[data-doc-header],[data-doc-footer]')) return true;
  const celda = closestInRoot(rango.startContainer, 'td,th') as HTMLTableCellElement | null;
  if (celda) {
    otraCelda(celda, atras);
    return true;
  }
  const bloque = closestInRoot(rango.startContainer, BLOQUE);
  const varios = bloque !== null && !bloque.contains(rango.endContainer);
  if (atras || varios || enCabezaDeLista(rango)) exec(atras ? 'outdent' : 'indent');
  else ponerTabulador(root, bloque, rango, rastrear);
  return true;
}

function enCabezaDeLista(rango: Range): boolean {
  const li = closestInRoot(rango.startContainer, 'li');
  if (!li) return false;
  const antes = document.createRange();
  antes.setStart(li, 0);
  antes.setEnd(rango.startContainer, rango.startOffset);
  return antes.toString() === '' && !antes.cloneContents().querySelector(OBJETO);
}

/** Elige la celda siguiente, o la anterior. Detrás de la última nace otra fila. */
function otraCelda(celda: HTMLTableCellElement, atras: boolean): void {
  const celdas = Array.from(celda.closest('table')?.rows ?? []).flatMap((f) => Array.from(f.cells));
  const destino = celdas[celdas.indexOf(celda) + (atras ? -1 : 1)];
  if (!destino) {
    if (!atras) exec('tableRowBelow');
    return;
  }
  placeCaretIn(destino);
  if (destino.textContent) document.getSelection()?.selectAllChildren(destino);
}

/**
 * Escribe un tabulador. El párrafo pasa a conservar los blancos, que si no se vería un espacio; sus
 * paradas, las que ya tenga el documento: en Word son del documento entero.
 */
function ponerTabulador(
  root: HTMLElement,
  bloque: HTMLElement | null,
  rango: Range,
  rastrear: boolean,
): void {
  conDeshacer(root, () => {
    let b = bloque;
    if (!b) {
      // Una línea suelta no tiene dónde decirlo.
      exec('heading', 'p');
      b = closestInRoot(rangoVivo()?.startContainer, BLOQUE);
      if (!b) return;
    }
    if (!b.style.whiteSpace.startsWith('pre')) {
      const de = root.querySelector<HTMLElement>('[style*="tab-size"]');
      juntarBlancos(b);
      b.style.whiteSpace = 'pre-wrap';
      b.style.setProperty('tab-size', de?.style.getPropertyValue('tab-size') || PASO);
    }
    if (rastrear) {
      trackInsert('\t');
      return;
    }
    const r = rangoVivo() ?? rango;
    const tocados = Array.from(b.querySelectorAll('*')).filter((e) => r.intersectsNode(e));
    r.deleteContents();
    if (b.childNodes.length === 1 && b.firstElementChild?.tagName === 'BR') b.replaceChildren();
    const { startContainer: n, startOffset: en } = r;
    if (n instanceof Text) {
      n.insertData(en, '\t');
      document.getSelection()?.collapse(n, en + 1);
    } else {
      const t = document.createTextNode('\t');
      r.insertNode(t);
      document.getSelection()?.collapse(t, 1);
    }
    // Lo que se ha quedado sin nada dentro.
    for (const e of tocados)
      if (!e.textContent && !e.matches(OBJETO) && !e.querySelector(OBJETO)) e.remove();
    dispatchInput();
  });
}

/** Deja en uno los blancos seguidos, que al conservarlos empezarían a verse. */
function juntarBlancos(b: HTMLElement): void {
  const w = document.createTreeWalker(b, NodeFilter.SHOW_TEXT);
  for (let n = w.nextNode() as Text | null; n; n = w.nextNode() as Text | null)
    for (const m of [...n.data.matchAll(/[\t\n\r\f ]{2,}|[\t\n\r\f]/g)].reverse())
      n.replaceData(m.index, m[0].length, ' ');
}
