/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Editar una tabla ya insertada en el cuerpo de un correo.
 *
 * `execCommand` sabe INSERTAR una tabla y nada más: no tiene comandos para
 * añadir una fila o quitar una columna. Por eso, hasta ahora, la tabla del
 * compositor era de usar y tirar — si te quedabas corto de filas, a borrarla y
 * empezar otra vez. Esto la hace editable, que es lo que hace cualquier cliente
 * de correo desde hace veinte años.
 *
 * Se trabaja sobre el DOM y no sobre el HTML como cadena a propósito: reescribir
 * la tabla entera perdería el cursor y cualquier formato que llevaran las celdas
 * dentro, y el usuario vería su texto saltar de sitio en cada clic.
 *
 * Los estilos van EN LÍNEA, como los de la tabla que se inserta: en un correo no
 * hay hoja de estilos que valga —ni Gmail ni Outlook la aplican—, así que una
 * celda nueva con clases llegaría al destinatario sin un solo borde.
 *
 * LAS ÓRDENES MIRAN LA REJILLA, no el índice de cada celda en su fila. Con celdas
 * combinadas (`colspan`, `rowspan`: las de Notes, o una tabla pegada) son cosas
 * distintas: por índice, una fila nueva salía con menos columnas que las demás, borrar
 * la fila donde empieza un `rowspan` se llevaba lo que había dentro y corría a la
 * izquierda la fila de debajo, y una columna nueva caía en un sitio distinto en cada
 * fila. Las mismas reglas, con los mismos casos, que el editor de Notes en Fyne
 * (apps/fyne/apps/notes/edicion_tabla.go): el HTML de las dos tiene que salir igual.
 */
import { BLOQUES_DE_NOTAS } from './bloques-de-notas.js';

/** Borde y relleno de una celda, iguales a los de la tabla recién insertada. */
export const ESTILO_CELDA = 'border: 1px solid #d4d0c8; padding: 6px 8px';

/** Dónde va lo que se inserta respecto a la celda donde está el cursor. */
export type Lado = 'antes' | 'despues';

/**
 * La celda que contiene a `nodo`, o null si no está dentro de una tabla.
 *
 * Sube por los padres porque la selección casi nunca cae en la celda: cae en el
 * nodo de texto de dentro, o en un `<b>`, o en un `<p>` que alguien pegó.
 */
export function celdaDe(nodo: Node | null): HTMLTableCellElement | null {
  let n: Node | null = nodo;
  while (n) {
    if (n instanceof HTMLTableCellElement) return n;
    n = n.parentNode;
  }
  return null;
}

/** La tabla a la que pertenece la celda. */
function tablaDe(celda: HTMLTableCellElement): HTMLTableElement | null {
  return celda.closest('table');
}

/** Las filas de la tabla, estén o no dentro de un `<thead>` o un `<tbody>`, sin las de
 *  una tabla metida dentro de una celda. */
export function filasDe(tabla: HTMLTableElement): HTMLTableRowElement[] {
  return [...tabla.querySelectorAll<HTMLTableRowElement>('tr')].filter(
    (f) => f.closest('table') === tabla,
  );
}

/** Las celdas de una fila (`td` y `th`). */
export function celdasDe(fila: Element): HTMLTableCellElement[] {
  return [...fila.children].filter(
    (c): c is HTMLTableCellElement => c instanceof HTMLTableCellElement,
  );
}

/** Un `colspan` o un `rowspan` de la celda: 1 si no lo trae o no es un número. */
export function tramo(celda: Element, k: 'colspan' | 'rowspan'): number {
  const n = Number(celda.getAttribute(k));
  return Number.isInteger(n) && n >= 1 ? n : 1;
}

/** Pone un `colspan` o un `rowspan`; con 1, sin el atributo, como lo deja el saneador. */
export function ponerTramo(celda: Element, k: 'colspan' | 'rowspan', n: number): void {
  if (n > 1) celda.setAttribute(k, String(n));
  else celda.removeAttribute(k);
}

/** Los topes del saneador de Notes. Pasarlos sería guardar una tabla que el servicio
 *  recorta, y recortada queda dentada: la orden no hace nada antes que eso. */
export const TOPE_COLSPAN = BLOQUES_DE_NOTAS.numericos['td']?.['colspan'] ?? 1;
export const TOPE_ROWSPAN = BLOQUES_DE_NOTAS.numericos['td']?.['rowspan'] ?? 1;

/** Una celda en la rejilla: su fila, la ranura donde empieza y cuántas filas y columnas
 *  ocupa (el `rowspan`, recortado al final de la tabla, como lo recorta el navegador). */
export interface EnRejilla {
  celda: HTMLTableCellElement;
  fila: number;
  col: number;
  filas: number;
  cols: number;
}

/** La tabla como la pinta el navegador: sus filas, sus celdas fila a fila y de
 *  izquierda a derecha, y su ancho en ranuras. */
export interface Rejilla {
  filas: HTMLTableRowElement[];
  celdas: EnRejilla[];
  ancho: number;
}

export function rejillaDe(tabla: HTMLTableElement): Rejilla {
  const filas = filasDe(tabla);
  const ocupada = new Set<string>();
  const celdas: EnRejilla[] = [];
  let ancho = 0;
  filas.forEach((fila, f) => {
    let col = 0;
    for (const celda of celdasDe(fila)) {
      while (ocupada.has(`${f},${col}`)) col++;
      const e = {
        celda,
        fila: f,
        col,
        filas: Math.min(tramo(celda, 'rowspan'), filas.length - f),
        cols: tramo(celda, 'colspan'),
      };
      for (let df = 0; df < e.filas; df++)
        for (let dc = 0; dc < e.cols; dc++) ocupada.add(`${f + df},${col + dc}`);
      celdas.push(e);
      ancho = Math.max(ancho, col + e.cols);
      col += e.cols;
    }
  });
  return { filas, celdas, ancho };
}

/** Crea una celda vacía con el mismo aspecto que las demás. */
function nuevaCelda(doc: Document): HTMLTableCellElement {
  const td = doc.createElement('td');
  td.setAttribute('style', ESTILO_CELDA);
  // Sin esto la celda vacía se colapsa a nada y la fila nueva parece no existir.
  td.innerHTML = '&nbsp;';
  return td;
}

/** Mueve una celda delante de `antes` (al final si es null) sin perder el cursor que
 *  tuviera dentro: el navegador lo saca de un nodo que se mueve. */
function mover(celda: HTMLTableCellElement, fila: Element, antes: Element | null): void {
  const sel = celda.ownerDocument.getSelection();
  const r = sel && sel.rangeCount > 0 ? sel.getRangeAt(0) : null;
  const dentro = r && celda.contains(r.startContainer) && celda.contains(r.endContainer);
  const [a, da, b, db] = r ? [r.startContainer, r.startOffset, r.endContainer, r.endOffset] : [];
  fila.insertBefore(celda, antes);
  if (dentro && sel && a && b) {
    const nuevo = celda.ownerDocument.createRange();
    nuevo.setStart(a, da ?? 0);
    nuevo.setEnd(b, db ?? 0);
    sel.removeAllRanges();
    sel.addRange(nuevo);
  }
}

/**
 * Añade una fila encima o debajo de la celda del cursor: debajo de su ÚLTIMA fila, que
 * debajo de la primera partiría una combinada. Las de arriba que cruzan el hueco crecen
 * una fila y lo tapan; la fila nueva lleva una celda en cada ranura que queda libre.
 */
export function insertarFila(celda: HTMLTableCellElement, lado: Lado): void {
  const tabla = tablaDe(celda);
  if (!tabla) return;
  const r = rejillaDe(tabla);
  const yo = r.celdas.find((e) => e.celda === celda);
  if (!yo) return;
  const donde = lado === 'antes' ? yo.fila : yo.fila + yo.filas;
  const cruzan = r.celdas.filter((e) => e.fila < donde && e.fila + e.filas > donde);
  if (cruzan.some((e) => e.filas + 1 > TOPE_ROWSPAN)) return;
  const tapada = new Set<number>();
  for (const e of cruzan) {
    ponerTramo(e.celda, 'rowspan', e.filas + 1);
    for (let k = e.col; k < e.col + e.cols; k++) tapada.add(k);
  }
  const doc = tabla.ownerDocument;
  const nueva = doc.createElement('tr');
  for (let k = 0; k < r.ancho; k++) if (!tapada.has(k)) nueva.append(nuevaCelda(doc));
  const ancla = lado === 'antes' ? r.filas[donde] : r.filas[donde - 1];
  ancla?.parentNode?.insertBefore(nueva, lado === 'antes' ? ancla : ancla.nextSibling);
}

/**
 * Añade una columna a un lado de la celda del cursor (detrás de su última columna, si
 * ocupa varias), en TODAS las filas: las celdas que cruzan el hueco crecen una columna y
 * las demás filas reciben una celda nueva en su ranura.
 */
export function insertarColumna(celda: HTMLTableCellElement, lado: Lado): void {
  const tabla = tablaDe(celda);
  if (!tabla) return;
  let r = rejillaDe(tabla);
  const yo = r.celdas.find((e) => e.celda === celda);
  if (!yo) return;
  const g = lado === 'antes' ? yo.col : yo.col + yo.cols;
  const cruzan = r.celdas.filter((e) => e.col < g && e.col + e.cols > g);
  if (cruzan.some((e) => e.cols + 1 > TOPE_COLSPAN)) return;
  // Nivelar las filas cortas ANTES de insertar, no después. Una tabla venida de un
  // pegado puede traerlas desiguales, y entonces la columna nueva caería en una
  // posición distinta en cada fila: la tabla quedaría dentada para siempre. Las ranuras
  // que les faltan son las del final (el navegador las llena por orden).
  const cubre = r.filas.map(() => 0);
  for (const e of r.celdas)
    for (let df = 0; df < e.filas; df++) cubre[e.fila + df] = (cubre[e.fila + df] ?? 0) + e.cols;
  r.filas.forEach((fila, f) => {
    for (let k = cubre[f] ?? 0; k < r.ancho; k++) fila.append(nuevaCelda(fila.ownerDocument));
  });
  r = rejillaDe(tabla);
  const hecha = new Set<number>();
  for (const e of cruzan) {
    ponerTramo(e.celda, 'colspan', e.cols + 1);
    for (let df = 0; df < e.filas; df++) hecha.add(e.fila + df);
  }
  r.filas.forEach((fila, f) => {
    if (hecha.has(f)) return;
    const antes = r.celdas.find((e) => e.fila === f && e.col >= g)?.celda ?? null;
    fila.insertBefore(nuevaCelda(fila.ownerDocument), antes);
  });
}

/** Quita la fila `f` de la rejilla: las de arriba que la cruzan pierden una fila, y las
 *  que empiezan en ella y ocupan más bajan a la siguiente, en su ranura, con lo que
 *  llevan dentro y una fila menos. */
function quitarFila(r: Rejilla, f: number): void {
  const debajo = r.celdas.filter((e) => e.fila === f + 1);
  for (const e of r.celdas) {
    if (e.fila < f && e.fila + e.filas > f) ponerTramo(e.celda, 'rowspan', e.filas - 1);
    else if (e.fila === f && e.filas > 1) {
      const fila = r.filas[f + 1];
      if (!fila) continue;
      // Delante de la primera de debajo que empiece más a la derecha; las bajadas antes
      // que esta, más a la izquierda, ya están puestas.
      mover(e.celda, fila, debajo.find((d) => d.col > e.col)?.celda ?? null);
      ponerTramo(e.celda, 'rowspan', e.filas - 1);
    }
  }
  r.filas[f]?.remove();
}

/**
 * Quita la fila del cursor. Si era la última, quita la tabla entera.
 *
 * Dejar una `<table>` sin filas sería dejar un elemento invisible que el cursor
 * no puede alcanzar: la tabla parecería borrada y seguiría viajando en el correo.
 */
export function eliminarFila(celda: HTMLTableCellElement): void {
  const tabla = tablaDe(celda);
  const fila = celda.parentElement;
  if (!tabla || !fila) return;
  const r = rejillaDe(tabla);
  if (r.filas.length <= 1) {
    tabla.remove();
    return;
  }
  quitarFila(r, r.filas.indexOf(fila as HTMLTableRowElement));
}

/**
 * Quita la columna del cursor de todas las filas; la última se lleva la tabla. Las celdas
 * que la ocupan con más columnas pierden una; las que solo ocupan esa se van. Una fila
 * que se queda sin celdas propias (todo lo tapaba una de arriba) sobra y se quita como
 * una fila, encogiendo lo que la cruza.
 */
export function eliminarColumna(celda: HTMLTableCellElement): void {
  const tabla = tablaDe(celda);
  if (!tabla) return;
  const r = rejillaDe(tabla);
  const yo = r.celdas.find((e) => e.celda === celda);
  if (!yo) return;
  if (r.ancho <= 1) {
    tabla.remove();
    return;
  }
  for (const e of r.celdas) {
    if (e.col > yo.col || e.col + e.cols <= yo.col) continue;
    if (e.cols > 1) ponerTramo(e.celda, 'colspan', e.cols - 1);
    else e.celda.remove();
  }
  for (;;) {
    const ahora = rejillaDe(tabla);
    const vacia = ahora.filas.findIndex((f) => celdasDe(f).length === 0);
    if (vacia < 0 || ahora.filas.length <= 1) break;
    quitarFila(ahora, vacia);
  }
}

/** Quita la tabla entera. */
export function eliminarTabla(celda: HTMLTableCellElement): void {
  tablaDe(celda)?.remove();
}
