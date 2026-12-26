/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Dónde caen en la ventana las letras de la capa de texto de una página: la que el motor pone,
 * transparente, encima de lo que se ve, con un `<text>` por renglón y un `<tspan>` por palabra
 * estirado hasta lo que ocupa (pdfsvgseleccion.go).
 *
 * Se pregunta a SVG y no a `Range.getClientRects`, que en Chromium no cuenta con ese estirado:
 * da el sitio que tendrían las letras sin él, y resaltar media palabra pintaba otra cosa.
 */

/** Un rectángulo de la ventana: izquierda, arriba, derecha y abajo. */
export type Cuadro = [number, number, number, number];

const unir = (a: Cuadro, b: Cuadro): Cuadro => [
  Math.min(a[0], b[0]),
  Math.min(a[1], b[1]),
  Math.max(a[2], b[2]),
  Math.max(a[3], b[3]),
];

/** Lo que ocupan las letras [desde, hasta) de un nodo de la capa, o null si no es de ella. */
export function cuadroDeLetras(nodo: Text, desde: number, hasta: number): Cuadro | null {
  const renglon = nodo.parentElement?.closest<SVGTextElement>('text');
  const m = renglon?.getScreenCTM?.();
  if (!renglon || !m || hasta <= desde) return null;
  // SVG cuenta las letras desde el principio del renglón.
  let antes = 0;
  const nodos = document.createTreeWalker(renglon, NodeFilter.SHOW_TEXT);
  while (nodos.nextNode() && nodos.currentNode !== nodo)
    antes += (nodos.currentNode as Text).length;
  let c: Cuadro | null = null;
  for (const i of [desde, hasta - 1]) {
    const r = renglon.getExtentOfChar(antes + i);
    for (const x of [r.x, r.x + r.width]) {
      for (const y of [r.y, r.y + r.height]) {
        const px = m.a * x + m.c * y + m.e;
        const py = m.b * x + m.d * y + m.f;
        c = c ? unir(c, [px, py, px, py]) : [px, py, px, py];
      }
    }
  }
  return c;
}

/**
 * Lo seleccionado en una hoja, para marcarlo: un cuadro por renglón si va derecho y seguido, y
 * si no, uno por palabra, que uno solo taparía media página. Go: `Seleccion`
 * (apps/fyne/apps/certipdf/seleccion.go).
 */
export function cuadrosDeSeleccion(sel: Selection, hoja: Element): Cuadro[] {
  const cuadros: Cuadro[] = [];
  for (let i = 0; i < sel.rangeCount; i++) {
    const rango = sel.getRangeAt(i);
    for (const renglon of Array.from(
      hoja.querySelectorAll<SVGTextElement>('g[class$="-t"] text'),
    )) {
      if (!rango.intersectsNode(renglon)) continue;
      const m = renglon.getScreenCTM();
      const derecho =
        !!m && (Math.abs(m.b) + Math.abs(m.c) < 1e-3 || Math.abs(m.a) + Math.abs(m.d) < 1e-3);
      let ultimo: Cuadro | null = null;
      const nodos = document.createTreeWalker(renglon, NodeFilter.SHOW_TEXT);
      while (nodos.nextNode()) {
        const nodo = nodos.currentNode as Text;
        if (!rango.intersectsNode(nodo)) continue;
        const c = cuadroDeLetras(
          nodo,
          nodo === rango.startContainer ? rango.startOffset : 0,
          nodo === rango.endContainer ? rango.endOffset : nodo.length,
        );
        if (!c || c[2] - c[0] < 1 || c[3] - c[1] < 1) continue;
        const alto = Math.min(c[2] - c[0], c[3] - c[1]);
        if (ultimo && derecho && cerca(ultimo, c, alto)) {
          ultimo = unir(ultimo, c);
          cuadros[cuadros.length - 1] = ultimo;
        } else {
          ultimo = c;
          cuadros.push(c);
        }
      }
    }
  }
  return cuadros;
}

/**
 * Lo seleccionado en el documento, con un salto donde acaba cada renglón de la página; vacío si
 * no hay nada. En «Leer en una columna» no hay renglones de la página, y va como se copia. Go:
 * `TextoSeleccionado` (apps/fyne/apps/certipdf/seleccion.go).
 */
export function textoSeleccionado(): string {
  const sel = document.getSelection();
  if (!sel || sel.rangeCount === 0 || sel.isCollapsed) return '';
  const rango = sel.getRangeAt(0);
  const renglones: string[] = [];
  for (const renglon of Array.from(document.querySelectorAll('g[class$="-t"] text'))) {
    if (!rango.intersectsNode(renglon)) continue;
    const suyo = rango.cloneRange();
    if (!renglon.contains(rango.startContainer)) suyo.setStartBefore(renglon);
    if (!renglon.contains(rango.endContainer)) suyo.setEndAfter(renglon);
    renglones.push(suyo.toString());
  }
  if (renglones.length > 0) return renglones.join('\n');
  const columna = document.querySelector('[data-columna]');
  return columna && rango.intersectsNode(columna) ? sel.toString() : '';
}

/**
 * El hueco entre dos letras más cercano a un punto de la ventana, y el pie de su renglón: dónde
 * apunta una inserción. Sin texto debajo, el propio punto.
 */
export function huecoDeTexto(x: number, y: number): [number, number] {
  // `caretRangeFromPoint` es lo mismo en los Safari que aún no tienen el de la norma.
  const cursor = document.caretPositionFromPoint?.(x, y);
  const rango = cursor
    ? null
    : (
        document as { caretRangeFromPoint?: (x: number, y: number) => Range | null }
      ).caretRangeFromPoint?.(x, y);
  const nodo = cursor?.offsetNode ?? rango?.startContainer;
  const en = cursor?.offset ?? rango?.startOffset ?? 0;
  if (!(nodo instanceof Text) || nodo.length === 0) return [x, y];
  // La letra de antes del hueco o, al principio, la de después.
  const antes = en > 0;
  const c = cuadroDeLetras(nodo, antes ? en - 1 : 0, antes ? en : 1);
  // El navegador da el texto más cercano aunque esté en la otra punta de la página.
  if (!c || c[3] <= c[1] || y < 2 * c[1] - c[3] || y > 2 * c[3] - c[1]) return [x, y];
  // Donde se lee de derecha a izquierda, detrás de una letra es a su izquierda.
  return [antes === DE_DERECHA_A_IZQUIERDA.test(nodo.data) ? c[0] : c[2], c[3]];
}

const DE_DERECHA_A_IZQUIERDA = /[\u0590-\u08ff\ufb1d-\ufdff\ufe70-\ufeff]/;

/** Entre los dos no caben `hueco` píxeles. */
function cerca(a: Cuadro, b: Cuadro, hueco: number): boolean {
  return b[0] - a[2] < hueco && a[0] - b[2] < hueco && b[1] - a[3] < hueco && a[1] - b[3] < hueco;
}
