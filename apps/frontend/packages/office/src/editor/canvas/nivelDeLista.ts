/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cambiar de nivel un elemento de una lista. Lo hacía el navegador, que al sacarlo dejaba un `<li>` dentro
 * de otro, quitaba las casillas de la lista nueva y sacaba de la lista al de fuera del todo. Gemelo de
 * `nivel_lista.go`, con los vectores de `docus-sangria.json`.
 */

/** Los de Word. */
const NIVELES = 9;

const esLista = (n: Node | null | undefined): n is HTMLElement =>
  n instanceof HTMLElement && (n.tagName === 'UL' || n.tagName === 'OL');

const clase = (l: Element): string =>
  l.tagName + (l.tagName === 'UL' && l.hasAttribute('data-checklist') ? '*' : '');

/** `n` o el primero desde él que no son los blancos de entre dos etiquetas. */
function vecino(n: Node | null, sigue: 'previousSibling' | 'nextSibling'): Node | null {
  while (n instanceof Text && n.data.trim() === '') n = n[sigue];
  return n;
}

/** La numeración del nivel de debajo: 1. → a. → i. → 1. */
const DEBAJO: Readonly<Record<string, string>> = {
  'lower-alpha': 'lower-roman',
  'lower-roman': '',
};

/** Una lista vacía de la clase de otra, para el nivel de debajo. */
function listaComo(lista: HTMLElement): HTMLElement {
  const nueva = document.createElement(lista.tagName);
  if (clase(lista) === 'UL*') nueva.setAttribute('data-checklist', '');
  const numeracion = DEBAJO[lista.style.listStyleType] ?? 'lower-alpha';
  if (lista.tagName === 'OL' && numeracion) nueva.style.listStyleType = numeracion;
  return nueva;
}

/** Deja el elemento como los de la lista en la que ha entrado. */
function alNivel(li: HTMLElement): void {
  li.removeAttribute('value');
  if (clase(li.parentElement!) !== 'UL*') li.removeAttribute('data-checked');
  else if (!li.hasAttribute('data-checked')) li.setAttribute('data-checked', '0');
}

const sublistas = (li: Element): HTMLElement[] => Array.from(li.children).filter(esLista);

/** Pone la lista `s` detrás de `tras`: en ella, si es de la misma clase. Devuelve la última. */
function seguir(tras: HTMLElement, s: HTMLElement): HTMLElement {
  if (clase(tras) !== clase(s)) {
    tras.after(s);
    return s;
  }
  tras.append(...s.childNodes);
  s.remove();
  return tras;
}

function meter(li: HTMLElement, lista: HTMLElement, root: HTMLElement): boolean {
  let niveles = 0;
  for (let n: Element | null = lista; n && n !== root && n.matches('ul,ol,li'); n = n.parentElement)
    if (n.tagName !== 'LI') niveles += 1;
  if (niveles >= NIVELES) return false;
  const previo = vecino(li.previousSibling, 'previousSibling');
  const siguiente = vecino(li.nextSibling, 'nextSibling');
  let destino: HTMLElement;
  if (esLista(previo)) destino = previo;
  else {
    const ultimo = previo && vecino(previo.lastChild, 'previousSibling');
    if (esLista(ultimo)) destino = ultimo;
    else {
      destino = listaComo(lista);
      if (previo) previo.appendChild(destino);
      else li.before(destino);
    }
  }
  destino.append(li);
  alNivel(li);
  let tras = destino;
  for (const s of sublistas(li)) tras = seguir(tras, s); // lo que llevaba debajo sigue detrás de él
  if (esLista(siguiente)) seguir(tras, siguiente);
  return true;
}

function sacar(li: HTMLElement, lista: HTMLElement): boolean {
  const enElemento = lista.parentElement?.tagName === 'LI';
  const tras = enElemento ? lista.parentElement : lista; // detrás de qué va
  if (!esLista(tras.parentElement)) return false;
  const debajo = lista.cloneNode(false) as HTMLElement;
  debajo.removeAttribute('start'); // el comienzo es de la primera parte
  debajo.append(...sublistas(li));
  while (li.nextSibling) debajo.append(li.nextSibling);
  if (vecino(debajo.firstChild, 'nextSibling')) li.append(debajo);
  if (enElemento)
    for (
      let h = vecino(lista.nextSibling, 'nextSibling');
      esLista(h);
      h = vecino(lista.nextSibling, 'nextSibling')
    )
      li.append(h);
  tras.after(li);
  alNivel(li);
  if (!vecino(lista.firstChild, 'nextSibling')) lista.remove();
  return true;
}

/**
 * Mete el elemento un nivel más adentro, o lo saca uno; dice si ha podido. Como en Word, solo se mueve él:
 * lo que lleva debajo se queda en su nivel, y el de fuera del todo no sale de la lista.
 */
export function cambiarNivel(li: HTMLElement, mas: boolean, root: HTMLElement): boolean {
  const lista = li.parentElement;
  if (!esLista(lista)) return false;
  return mas ? meter(li, lista, root) : sacar(li, lista);
}
