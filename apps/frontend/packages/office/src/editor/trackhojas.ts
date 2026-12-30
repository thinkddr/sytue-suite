/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Un bloque visto como sus HOJAS —trozos de texto y piezas de una runa, cada una con los elementos en
 * que va—, que es como se le devuelve el formato que tenía sin perder lo que se ha insertado y borrado
 * desde entonces. Gemelo de la segunda mitad de `formato_rastreado.go`.
 */

/** Los atributos que una marca de elemento añade al suyo, y se van con ella. */
const DE_MARCA = [
  'data-track-nodo',
  'data-track-antes',
  'data-author',
  'data-author-id',
  'data-ts',
  'data-track-color',
  'data-track-movido',
];

export const sinMarca = (el: Element): void => DE_MARCA.forEach((k) => el.removeAttribute(k));

/** Lo que entra y lo que sale, con marca de texto o de elemento. */
export const INSERTADO = 'ins[data-track],[data-track-nodo="ins"]';
export const BORRADO = 'del[data-track],[data-track-nodo="del"]';

/** Un trozo de texto o una pieza de una runa —una imagen, un salto, una ecuación— con los elementos en
 *  que va, de fuera adentro. */
interface Hoja {
  n: ChildNode;
  cadena: Element[];
  entra: boolean;
  borrados: Element[];
}

const OBJETO = '\uFFFC';
const textoDe = (h: Hoja): string => (h.n instanceof Text ? h.n.data : OBJETO);

function hojasDe(bloque: Element): Hoja[] {
  const out: Hoja[] = [];
  const ir = (n: Element, h: Omit<Hoja, 'n'>): void => {
    n.childNodes.forEach((c) => {
      if (c instanceof Text) out.push({ ...h, n: c });
      if (!(c instanceof Element)) return;
      const sale = c.matches(BORRADO);
      const k = {
        entra: h.entra || c.matches(INSERTADO),
        borrados: sale ? [...h.borrados, c] : h.borrados,
        cadena: h.cadena,
      };
      if (!c.firstChild || c.getAttribute('contenteditable') === 'false') out.push({ ...k, n: c });
      else ir(c, sale ? k : { ...k, cadena: [...h.cadena, c] });
    });
  };
  ir(bloque, { cadena: [], entra: false, borrados: [] });
  return out;
}

const textoDeSiempre = (hojas: Hoja[]): string =>
  hojas.map((h) => (h.entra ? '' : textoDe(h))).join('');

/**
 * Deja en `viejo` lo que hay en `el` con el formato que tenía: lo insertado y lo borrado desde entonces
 * siguen marcados, y lo insertado conserva el suyo. `false` si el texto ya es otro.
 */
export function conFormatoDe(viejo: Element, el: Element): boolean {
  const todas = hojasDe(viejo);
  const son = hojasDe(el);
  if (textoDeSiempre(todas) !== textoDeSiempre(son)) return false;
  const eran = todas.filter((h) => !h.entra);
  const out: Hoja[] = [];
  let i = 0; // la hoja vieja por la que se va, y cuánto de ella
  let usado = 0;
  for (const h of son) {
    if (h.entra) {
      out.push({ ...h, cadena: [...h.cadena, ...h.borrados] });
      continue;
    }
    for (let resto = textoDe(h); resto;) {
      const vieja = eran[i]!;
      const trozo = textoDe(vieja).slice(usado, usado + resto.length);
      resto = resto.slice(trozo.length);
      usado += trozo.length;
      if (usado === textoDe(vieja).length) {
        i++;
        usado = 0;
      }
      out.push(deAntes(vieja, h, trozo));
    }
  }
  viejo.replaceChildren();
  tejer(viejo, out);
  return true;
}

/** Un trozo de la hoja vieja con el borrado que tenga ahora. */
function deAntes(vieja: Hoja, ahora: Hoja, trozo: string): Hoja {
  if (vieja.n instanceof Text)
    return {
      ...vieja,
      n: document.createTextNode(trozo),
      cadena: [...vieja.cadena, ...ahora.borrados],
    };
  const n = vieja.n.cloneNode(true) as Element;
  sinMarca(n);
  if (ahora.n instanceof Element)
    for (const k of DE_MARCA) {
      const v = ahora.n.getAttribute(k);
      if (v !== null) n.setAttribute(k, v);
    }
  return { ...vieja, n };
}

/** Mete las hojas en `dst` con sus elementos, que se comparten entre las seguidas. */
function tejer(dst: Element, hojas: Hoja[]): void {
  let abiertos: Element[] = [];
  let copias = [dst]; // la de abiertos[i] es copias[i + 1]
  for (const { n, cadena } of hojas) {
    let comun = 0;
    while (comun < abiertos.length && abiertos[comun] === cadena[comun]) comun++;
    abiertos = abiertos.slice(0, comun);
    copias = copias.slice(0, comun + 1);
    for (const e of cadena.slice(comun)) {
      const c = e.cloneNode(false) as Element;
      copias.at(-1)!.append(c);
      abiertos.push(e);
      copias.push(c);
    }
    const sitio = copias.at(-1)!;
    if (n instanceof Text && sitio.lastChild instanceof Text) sitio.lastChild.data += n.data;
    else sitio.append(n.cloneNode(true));
  }
}
