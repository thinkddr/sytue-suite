/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que la tabla de una nota hace además de lo común (`@sytue/ui/browser/tabla`, que
 * comparte con el redactor de Mail): cabecera de fila y de columna, filas numeradas,
 * fondo de celda, alineación de columna y moverse de celda en celda con Tab.
 *
 * EL HTML ES EL COMPARTIDO CON FYNE: la fila de cabecera es un `<thead>` de `<th>`, la
 * columna de cabecera son `<th scope="row">`, las filas numeradas
 * `data-numerada` en la tabla y el fondo `data-fondo` con el nombre de un token
 * (`gris|azul|…`), nunca un color crudo. Todo pasa el saneador del servicio.
 */
import {
  celdasDe,
  filasDe,
  ponerTramo,
  rejillaDe,
  TOPE_COLSPAN,
  TOPE_ROWSPAN,
  tramo,
} from '@sytue/ui/browser/tabla';
import { filaDeTotales, ordenDeFilas, type OperacionDeTabla } from '../client/tabla-datos.js';
import type { ColorDeBloque } from './bloques.js';

// Sin las colecciones de tabla (`rows`, `tBodies`, `cells`): consultas del DOM, que
// valen igual en el navegador y en el DOM de las pruebas.
const hijos = <E extends Element>(el: Element, etiquetas: string): E[] =>
  [...el.children].filter((h): h is E => etiquetas.split(',').includes(h.tagName.toLowerCase()));
const filasDeSeccion = (s: Element) => hijos<HTMLTableRowElement>(s, 'tr');
const cabezaDe = (tabla: HTMLTableElement) => hijos<HTMLElement>(tabla, 'thead')[0] ?? null;

/** La posición de la celda en su fila. */
function columnaDe(celda: HTMLTableCellElement): number {
  return celda.parentElement ? celdasDe(celda.parentElement).indexOf(celda) : -1;
}

/** Cambia una celda de etiqueta (`td` ⇄ `th`) conservando hijos y atributos. */
function cambiarCelda(celda: HTMLTableCellElement, etiqueta: 'td' | 'th'): HTMLTableCellElement {
  if (celda.tagName.toLowerCase() === etiqueta) return celda;
  const nueva = celda.ownerDocument.createElement(etiqueta);
  for (const a of celda.attributes) nueva.setAttribute(a.name, a.value);
  while (celda.firstChild) nueva.append(celda.firstChild);
  celda.replaceWith(nueva);
  return nueva;
}

/** El cuerpo de la tabla, creándolo si las filas cuelgan directamente de ella. */
function cuerpoDe(tabla: HTMLTableElement): HTMLElement {
  let cuerpo = hijos<HTMLElement>(tabla, 'tbody')[0] ?? null;
  if (!cuerpo) {
    cuerpo = tabla.ownerDocument.createElement('tbody');
    for (const f of filasDeSeccion(tabla)) cuerpo.append(f);
    tabla.append(cuerpo);
  }
  return cuerpo;
}

export function tieneCabeceraDeFila(tabla: HTMLTableElement): boolean {
  const cabeza = cabezaDe(tabla);
  return !!cabeza && filasDeSeccion(cabeza).length > 0;
}

/** Pone o quita la fila de cabecera: la primera fila pasa a un `<thead>` de `<th>`. */
export function alternarCabeceraDeFila(tabla: HTMLTableElement): void {
  const cuerpo = cuerpoDe(tabla);
  const cabeza = cabezaDe(tabla);
  if (cabeza) {
    for (const fila of filasDeSeccion(cabeza).reverse()) {
      for (const c of celdasDe(fila)) cambiarCelda(c, 'td').removeAttribute('scope');
      cuerpo.prepend(fila);
    }
    cabeza.remove();
    return;
  }
  const primera = filasDeSeccion(cuerpo)[0];
  if (!primera) return;
  const nueva = tabla.ownerDocument.createElement('thead');
  tabla.insertBefore(nueva, cuerpo);
  nueva.append(primera);
  for (const c of celdasDe(primera)) cambiarCelda(c, 'th').removeAttribute('scope');
}

export function tieneCabeceraDeColumna(tabla: HTMLTableElement): boolean {
  const filas = filasDeSeccion(cuerpoDe(tabla));
  return (
    filas.length > 0 &&
    filas.every((f) => {
      const c = celdasDe(f)[0];
      return c?.tagName === 'TH' && c.getAttribute('scope') === 'row';
    })
  );
}

/** Pone o quita la columna de cabecera: la primera celda de cada fila del cuerpo, `<th scope="row">`. */
export function alternarCabeceraDeColumna(tabla: HTMLTableElement): void {
  const quitar = tieneCabeceraDeColumna(tabla);
  for (const fila of filasDeSeccion(cuerpoDe(tabla))) {
    const c = celdasDe(fila)[0];
    if (!c) continue;
    if (quitar) cambiarCelda(c, 'td').removeAttribute('scope');
    else cambiarCelda(c, 'th').setAttribute('scope', 'row');
  }
}

export function alternarFilasNumeradas(tabla: HTMLTableElement): void {
  tabla.toggleAttribute('data-numerada');
  // El atributo va sin valor, como lo escribe el saneador.
  if (tabla.hasAttribute('data-numerada')) tabla.setAttribute('data-numerada', '');
}

/** El fondo de una celda con el nombre de un token, o ninguno. */
export function fondoDeCelda(celda: HTMLTableCellElement, color: ColorDeBloque | null): void {
  if (color) celda.setAttribute('data-fondo', color);
  else celda.removeAttribute('data-fondo');
}

/** Alinea la columna de la celda: `text-align` en cada celda, que el saneador conserva. */
export function alinearColumna(
  celda: HTMLTableCellElement,
  lado: 'left' | 'center' | 'right',
): void {
  const tabla = celda.closest('table');
  if (!tabla) return;
  const col = columnaDe(celda);
  for (const fila of filasDe(tabla)) {
    const c = celdasDe(fila)[col];
    if (!c) continue;
    if (lado === 'left') c.style.removeProperty('text-align');
    else c.style.setProperty('text-align', lado);
    if (!c.getAttribute('style')) c.removeAttribute('style');
  }
}

/** La alineación de la columna de la celda (la de la propia celda). */
export function alineacionDe(celda: HTMLTableCellElement): 'left' | 'center' | 'right' {
  const a = celda.style.textAlign;
  return a === 'center' || a === 'right' ? a : 'left';
}

/**
 * La celda de al lado al pulsar Tab (`paso` 1) o Mayús+Tab (−1), en orden de lectura.
 * `null` en los extremos: después de la última celda, Tab añade una fila (quien llama).
 */
export function celdaVecina(
  celda: HTMLTableCellElement,
  paso: 1 | -1,
): HTMLTableCellElement | null {
  const tabla = celda.closest('table');
  if (!tabla) return null;
  const todas = filasDe(tabla).flatMap(celdasDe);
  return todas[todas.indexOf(celda) + paso] ?? null;
}

/** Pone el cursor en `celda`, con su contenido seleccionado (para escribir encima). */
export function entrarEnCelda(celda: HTMLTableCellElement): void {
  const r = celda.ownerDocument.createRange();
  r.selectNodeContents(celda);
  const vacia = (celda.textContent ?? '').replace(/ /g, '').trim() === '';
  if (vacia) r.collapse(true);
  const sel = celda.ownerDocument.getSelection();
  sel?.removeAllRanges();
  sel?.addRange(r);
}

/** Dónde está la celda en la rejilla: fila y columna (cabecera incluida). */
export function posicionDe(celda: HTMLTableCellElement): [number, number] {
  const tabla = celda.closest('table');
  const fila = celda.parentElement;
  if (!tabla || !fila) return [-1, -1];
  return [filasDe(tabla).indexOf(fila as HTMLTableRowElement), celdasDe(fila).indexOf(celda)];
}

/** La celda en esa fila y columna, o la más cercana que quede (tras quitar una fila). */
export function celdaEn(
  tabla: HTMLTableElement,
  [fila, col]: [number, number],
): HTMLTableCellElement | null {
  const filas = filasDe(tabla);
  const f = filas[Math.min(Math.max(fila, 0), filas.length - 1)];
  if (!f) return null;
  const celdas = celdasDe(f);
  return celdas[Math.min(Math.max(col, 0), celdas.length - 1)] ?? null;
}

/*
 * COMBINAR Y SEPARAR CELDAS: `colspan` y `rowspan`, con los topes del saneador del
 * servicio (`BLOQUES_DE_NOTAS.numericos`). Lo mismo, con las mismas reglas, que el
 * editor de Fyne (`combinar.go`):
 *
 *   - con la de la derecha: la celda se queda con la siguiente de su fila si ocupan las
 *     mismas filas; el texto de la otra va detrás del suyo;
 *   - con la de abajo: igual con la que empieza justo debajo, en la misma sección, y
 *     ocupa las mismas columnas;
 *   - separar: la celda vuelve a una ranura y las que tapaba vuelven, vacías.
 */

/** Dónde empieza cada celda en la rejilla: su fila y su columna, contando lo que tapan
 *  las combinadas de arriba (la rejilla del módulo común, la de filas y columnas). */
function ranuras(tabla: HTMLTableElement): Map<HTMLTableCellElement, [number, number]> {
  return new Map(rejillaDe(tabla).celdas.map((e) => [e.celda, [e.fila, e.col]]));
}

const vacia = (c: Element): boolean =>
  (c.textContent ?? '').replace(/ /g, '').trim() === '' && !c.querySelector('img');

/** Pasa lo de `de` detrás de lo de `a` (si `a` está vacía, en su lugar). */
function juntar(a: HTMLTableCellElement, de: HTMLTableCellElement): void {
  if (vacia(de)) return;
  if (vacia(a)) a.replaceChildren();
  a.append(...de.childNodes);
}

/** La celda con la que se combinaría `celda` a la derecha, o null. */
export function vecinaDerecha(celda: HTMLTableCellElement): HTMLTableCellElement | null {
  const tabla = celda.closest('table');
  const fila = celda.parentElement;
  if (!tabla || !fila) return null;
  const otra = celdasDe(fila)[celdasDe(fila).indexOf(celda) + 1];
  if (!otra || tramo(otra, 'rowspan') !== tramo(celda, 'rowspan')) return null;
  if (tramo(celda, 'colspan') + tramo(otra, 'colspan') > TOPE_COLSPAN) return null;
  const r = ranuras(tabla);
  return r.get(otra)?.[1] === (r.get(celda)?.[1] ?? -1) + tramo(celda, 'colspan') ? otra : null;
}

/** La celda con la que se combinaría `celda` por abajo, o null. */
export function vecinaAbajo(celda: HTMLTableCellElement): HTMLTableCellElement | null {
  const tabla = celda.closest('table');
  if (!tabla) return null;
  const r = ranuras(tabla);
  const [f, col] = r.get(celda) ?? [-1, -1];
  const fila = filasDe(tabla)[f + tramo(celda, 'rowspan')];
  if (!fila || fila.parentElement !== celda.parentElement?.parentElement) return null;
  const otra = celdasDe(fila).find((c) => r.get(c)?.[1] === col);
  if (!otra || tramo(otra, 'colspan') !== tramo(celda, 'colspan')) return null;
  return tramo(celda, 'rowspan') + tramo(otra, 'rowspan') > TOPE_ROWSPAN ? null : otra;
}

/** Si la celda ocupa más de una ranura. */
export function esCombinada(celda: HTMLTableCellElement): boolean {
  return tramo(celda, 'colspan') > 1 || tramo(celda, 'rowspan') > 1;
}

export function combinarDerecha(celda: HTMLTableCellElement): void {
  const otra = vecinaDerecha(celda);
  if (!otra) return;
  juntar(celda, otra);
  ponerTramo(celda, 'colspan', tramo(celda, 'colspan') + tramo(otra, 'colspan'));
  otra.remove();
}

export function combinarAbajo(celda: HTMLTableCellElement): void {
  const otra = vecinaAbajo(celda);
  if (!otra) return;
  juntar(celda, otra);
  ponerTramo(celda, 'rowspan', tramo(celda, 'rowspan') + tramo(otra, 'rowspan'));
  otra.remove();
}

/** Separa una celda combinada: vuelve a una ranura y las que tapaba vuelven vacías, del
 *  mismo tipo que ella (`th` con su `scope`, si lo era). */
export function separarCelda(celda: HTMLTableCellElement): void {
  const tabla = celda.closest('table');
  if (!tabla || !esCombinada(celda)) return;
  const r = ranuras(tabla);
  const filas = filasDe(tabla);
  const [f, col] = r.get(celda) ?? [0, 0];
  const ancho = tramo(celda, 'colspan');
  const alto = Math.min(tramo(celda, 'rowspan'), filas.length - f);
  ponerTramo(celda, 'colspan', 1);
  ponerTramo(celda, 'rowspan', 1);
  const nueva = () => {
    const c = celda.ownerDocument.createElement(celda.tagName.toLowerCase() === 'th' ? 'th' : 'td');
    const scope = celda.getAttribute('scope');
    if (scope) c.setAttribute('scope', scope);
    c.innerHTML = '<br>';
    return c;
  };
  for (let g = f; g < f + alto; g++) {
    const fila = filas[g];
    if (!fila) continue;
    const n = g === f ? ancho - 1 : ancho;
    // En su fila, detrás de ella; en las de debajo, delante de la primera que empiece
    // más a la derecha.
    const antes =
      g === f
        ? celda.nextElementSibling
        : (celdasDe(fila).find((c) => (r.get(c)?.[1] ?? -1) > col) ?? null);
    for (let k = 0; k < n; k++) fila.insertBefore(nueva(), antes);
  }
}

/*
 * LOS DATOS DE LA TABLA: ordenarla por la columna del cursor, una fila de totales y sus
 * celdas como texto (para copiarla como CSV). El cálculo está en `client/tabla-datos.ts`,
 * el mismo que en Fyne; aquí solo se lee y se mueve el DOM.
 *
 * La fila de totales no tiene marca propia en el HTML (el saneador no admite ninguna): se
 * la reconoce por cómo se escribe, la última, con todas sus celdas en gris y números. Así
 * al ordenar se queda abajo, y al volver a pedir un total se sustituye en vez de sumarse.
 */
const FONDO_DE_TOTAL = 'gris';

/** El texto de una celda. El de una fecha es su día (AAAA-MM-DD), que es como se ordena. */
function textoDeCelda(celda: HTMLTableCellElement): string {
  const texto = (celda.textContent ?? '').replace(/[\u00a0\s]+/g, ' ').trim();
  const fecha = celda.querySelector('time');
  return fecha && fecha.textContent?.trim() === texto
    ? (fecha.getAttribute('datetime') ?? texto)
    : texto;
}

/** Si alguna celda está combinada: entonces no hay columnas que ordenar ni sumar. */
export function tieneCombinadas(tabla: HTMLTableElement): boolean {
  return filasDe(tabla).flatMap(celdasDe).some(esCombinada);
}

function esFilaDeTotales(fila: Element | undefined): boolean {
  const celdas = fila ? celdasDe(fila) : [];
  return (
    celdas.length > 0 &&
    celdas.every((c) => c.getAttribute('data-fondo') === FONDO_DE_TOTAL) &&
    celdas.slice(1).every((c) => /^$|\d/.test(textoDeCelda(c)))
  );
}

/** Las filas con datos (sin la cabecera ni los totales) y la de totales, si la hay. */
function filasDeDatos(tabla: HTMLTableElement): {
  datos: HTMLTableRowElement[];
  total: HTMLTableRowElement | null;
} {
  const cabeza = cabezaDe(tabla);
  const filas = filasDe(tabla).filter((f) => !cabeza?.contains(f));
  const ultima = filas[filas.length - 1];
  const conTotal = filas.length > 1 && esFilaDeTotales(ultima);
  return {
    datos: conTotal ? filas.slice(0, -1) : filas,
    total: conTotal ? (ultima ?? null) : null,
  };
}

/** Las celdas de una tabla como texto; lo que tapa una combinada va vacío. */
export function textosDeTabla(tabla: HTMLTableElement): string[][] {
  const r = rejillaDe(tabla);
  const out = r.filas.map(() => Array.from({ length: r.ancho }, () => ''));
  for (const e of r.celdas)
    out[e.fila]![e.col] = (e.celda.textContent ?? '').replace(/[\u00a0\s]+/g, ' ').trim();
  return out;
}

/** Ordena las filas por la columna de la celda. La cabecera y los totales no se mueven. */
export function ordenarPorColumna(
  celda: HTMLTableCellElement,
  desc: boolean,
  decimal: string,
  comparar: (a: string, b: string) => number,
): void {
  const tabla = celda.closest('table');
  if (!tabla || tieneCombinadas(tabla)) return;
  const col = columnaDe(celda);
  const { datos, total } = filasDeDatos(tabla);
  const textos = datos.map((f) => {
    const c = celdasDe(f)[col];
    return c ? textoDeCelda(c) : '';
  });
  const cuerpo = cuerpoDe(tabla);
  for (const i of ordenDeFilas(textos, desc, decimal, comparar)) cuerpo.append(datos[i]!);
  if (total) cuerpo.append(total);
}

/** Pone (o sustituye) la fila de totales. Dice si había algo que sumar. */
export function ponerTotales(
  tabla: HTMLTableElement,
  op: OperacionDeTabla,
  rotulo: string,
  decimal: string,
): boolean {
  if (tieneCombinadas(tabla)) return false;
  const { datos, total } = filasDeDatos(tabla);
  const textos = datos.map((f) => celdasDe(f).map(textoDeCelda));
  const valores = filaDeTotales(textos, op, rotulo, decimal);
  if (!valores) return false;
  const conCabecera = tieneCabeceraDeColumna(tabla);
  const doc = tabla.ownerDocument;
  const modelo = datos[datos.length - 1];
  const nueva = doc.createElement('tr');
  valores.forEach((valor, k) => {
    const c = doc.createElement(k === 0 && conCabecera ? 'th' : 'td');
    if (k === 0 && conCabecera) c.setAttribute('scope', 'row');
    c.setAttribute('data-fondo', FONDO_DE_TOTAL);
    const lado = (modelo && celdasDe(modelo)[k]?.style.textAlign) || '';
    if (lado) c.style.setProperty('text-align', lado);
    if (valor) {
      const b = doc.createElement('b');
      b.textContent = valor;
      c.append(b);
    } else c.innerHTML = '<br>';
    nueva.append(c);
  });
  total?.remove();
  cuerpoDe(tabla).append(nueva);
  return true;
}

/** Si algún total cabe en la tabla (alguna columna es de números). */
export function tieneNumeros(tabla: HTMLTableElement, decimal: string): boolean {
  const textos = filasDeDatos(tabla).datos.map((f) => celdasDe(f).map(textoDeCelda));
  return !tieneCombinadas(tabla) && filaDeTotales(textos, 'suma', '', decimal) !== null;
}
