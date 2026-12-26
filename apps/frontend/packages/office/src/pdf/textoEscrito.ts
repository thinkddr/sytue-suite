/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que hay dentro del campo en que se escribe un texto de la página, que es editable y no lo
 * pinta Preact: cómo se pone, cómo se lee y qué está seleccionado. Las posiciones que salen de
 * aquí se cuentan en caracteres Unicode, como las del motor.
 */
import { familiaDe, type Medidas } from './letraDePagina';
import { cuantos, letrasEn, limpio, type Escrito, type Letra, type Tramo } from './textosDePagina';

/** Un nodo con texto, y desde dónde va en el de todos. */
interface Trozo {
  nodo: Node;
  desde: number;
  texto: string;
  letra: Letra;
}

/** La letra de cada tramo puesto en un campo. */
const letrasDelCampo = new WeakMap<Element, readonly Letra[]>();

export function ponerEscrito(
  el: HTMLElement,
  e: Escrito,
  medidas: Medidas,
  tinta: (color: string) => string,
  entreParrafos = 0,
): void {
  const letras = letrasEn(e.texto);
  let ini = 0;
  el.replaceChildren(
    ...e.tramos.flatMap((tr, i) => {
      const texto = letras.slice(ini, tr.hasta).join('');
      ini = tr.hasta;
      if (texto === '') return [];
      // El salto del final no se ve si no hay nada detrás.
      const visto = ini >= letras.length && texto.endsWith('\n') ? `${texto}\n` : texto;
      const trozos = entreParrafos > 0 ? visto.split(/(\n)/).filter(Boolean) : [visto];
      return trozos.map((trozo) => {
        const s = document.createElement('span');
        s.dataset.letra = String(i);
        s.textContent = trozo;
        Object.assign(s.style, {
          fontFamily: familiaDe(tr),
          fontSize: `calc(var(--punto) * ${tr.tamano})`,
          fontWeight: tr.negrita ? '700' : '400',
          fontStyle: tr.cursiva ? 'italic' : 'normal',
          letterSpacing: `calc(${medidas.separacion(tr).toFixed(4)}em + var(--junto, 0em))`,
          // El alto del renglón es el del campo, sea cual sea la letra.
          lineHeight: '0',
          color: tinta(tr.color ?? '#000000'),
          // Donde las pone el motor, y de su grosor.
          textDecorationLine: rayasDe(tr),
          textDecorationThickness: '0.06em',
          textUnderlineOffset: '0.1em',
          textDecorationSkipInk: 'none',
          ...(tr.subida
            ? { position: 'relative', bottom: `calc(var(--punto) * ${tr.subida})` }
            : {}),
          // Lo que separa los párrafos es el salto, que estira su renglón solo hacia abajo.
          ...(trozo === '\n'
            ? {
                fontFamily: 'inherit',
                fontSize: 'inherit',
                lineHeight: `calc(var(--renglon) + var(--punto) * ${entreParrafos})`,
                verticalAlign: `calc(var(--punto) * ${-entreParrafos / 2})`,
              }
            : {}),
        });
        return s;
      });
    }),
  );
  letrasDelCampo.set(el, e.tramos);
}

const rayasDe = (l: Letra): string =>
  [l.subrayado && 'underline', l.tachado && 'line-through'].filter(Boolean).join(' ') || 'none';

function trozosDe(el: HTMLElement, base: Letra): Trozo[] {
  const letras = letrasDelCampo.get(el) ?? [];
  const out: Trozo[] = [];
  let fin = 0;
  const poner = (nodo: Node, texto: string, letra: Letra) => {
    out.push({ nodo, desde: fin, texto, letra });
    fin += texto.length;
  };
  const mirar = (padre: Node, letra: Letra) => {
    for (const n of padre.childNodes) {
      if (n.nodeType === Node.TEXT_NODE) poner(n, n.nodeValue ?? '', letra);
      else if (n.nodeName === 'BR') poner(n, '\n', letra);
      else if (n instanceof HTMLElement) {
        // Sin «solo texto», el navegador hace un bloque de cada párrafo.
        if (/^(DIV|P)$/.test(n.nodeName) && fin > 0 && !out.at(-1)!.texto.endsWith('\n'))
          poner(n, '\n', letra);
        mirar(n, letras[Number(n.dataset.letra ?? -1)] ?? letra);
      }
    }
  };
  mirar(el, base);
  return out;
}

/** Lo escrito, con la letra de cada parte; lo que no es de ninguna va con la del bloque. */
export function leerEscrito(el: HTMLElement, base: Letra): Escrito {
  const trozos = trozosDe(el, base);
  // Un salto de línea al final no se ve: es el que el navegador necesita para poner el cursor.
  const ultimo = trozos.findLast((x) => x.texto !== '');
  if (ultimo?.texto.endsWith('\n')) ultimo.texto = ultimo.texto.slice(0, -1);
  let texto = '';
  const tramos: Tramo[] = [];
  for (const x of trozos) {
    const suyo = limpio(x.texto);
    if (suyo === '') continue;
    texto += suyo;
    if (tramos.at(-1) && mismaLetra(tramos.at(-1)!, x.letra)) tramos.pop();
    tramos.push({ ...x.letra, hasta: cuantos(texto) });
  }
  return { texto, tramos };
}

const LETRA: (keyof Letra)[] = [
  'tamano',
  'color',
  'fuente',
  'negrita',
  'cursiva',
  'remate',
  'ancho_fijo',
  'subida',
  'entre_letras',
  'ancho_letra',
  'subrayado',
  'tachado',
];
const mismaLetra = (a: Letra, b: Letra): boolean =>
  LETRA.every((k) => (a[k] || undefined) === (b[k] || undefined));

/** Lo seleccionado dentro del campo; nulo si la selección está en otro sitio. */
export function seleccionDe(el: HTMLElement): [number, number] | null {
  const s = document.getSelection();
  if (!s || s.rangeCount === 0) return null;
  const r = s.getRangeAt(0);
  if (!el.contains(r.startContainer) || !el.contains(r.endContainer)) return null;
  const trozos = trozosDe(el, { tamano: 1 });
  const todo = trozos.map((x) => x.texto).join('');
  const contar = (nodo: Node, k: number) => cuantos(limpio(todo.slice(0, hasta(trozos, nodo, k))));
  return [contar(r.startContainer, r.startOffset), contar(r.endContainer, r.endOffset)];
}

/** Cuánto texto hay antes de un punto del documento. */
function hasta(trozos: readonly Trozo[], nodo: Node, k: number): number {
  const suyo = trozos.find((x) => x.nodo === nodo && nodo.nodeType === Node.TEXT_NODE);
  if (suyo) return suyo.desde + k;
  const tope = nodo.childNodes[k];
  const antes = (n: Node) =>
    tope
      ? (tope.compareDocumentPosition(n) & Node.DOCUMENT_POSITION_PRECEDING) !== 0
      : nodo.contains(n) ||
        (nodo.compareDocumentPosition(n) & Node.DOCUMENT_POSITION_PRECEDING) !== 0;
  const ultimo = trozos.findLast((x) => antes(x.nodo));
  return ultimo ? ultimo.desde + ultimo.texto.length : 0;
}

/** Selecciona de un carácter a otro; más allá del final, el final. */
export function seleccionar(el: HTMLElement, desde: number, fin: number): void {
  const trozos = trozosDe(el, { tamano: 1 });
  const letras = letrasEn(trozos.map((x) => x.texto).join(''));
  const punto = (n: number): [Node, number] => {
    const en = letras.slice(0, n).join('').length;
    const esta = (x: Trozo) => x.desde <= en && en <= x.desde + x.texto.length;
    const suyo = trozos.find((x) => x.nodo.nodeType === Node.TEXT_NODE && esta(x));
    if (suyo) return [suyo.nodo, en - suyo.desde];
    // En un renglón vacío no hay más que su salto, o el bloque que hace de él.
    const salto = trozos.findLast(esta)?.nodo;
    if (salto?.nodeName === 'BR')
      return [salto.parentNode!, [...salto.parentNode!.childNodes].indexOf(salto as ChildNode)];
    return salto ? [salto, 0] : [el, 0];
  };
  document.getSelection()?.setBaseAndExtent(...punto(desde), ...punto(fin));
}
