// Checks de la edición de tablas del compositor. Ejecutar: `bun test`.
import { GlobalRegistrator } from '@happy-dom/global-registrator';
if (!globalThis.document) GlobalRegistrator.register();

import { expect, test } from 'bun:test';
import {
  celdaDe,
  ESTILO_CELDA,
  eliminarColumna,
  eliminarFila,
  eliminarTabla,
  insertarColumna,
  insertarFila,
  TOPE_COLSPAN,
  TOPE_ROWSPAN,
} from './tabla.js';

/** Monta una tabla de filas×columnas y devuelve la tabla y una celda concreta. */
function tabla(filas: number, cols: number, f = 0, c = 0) {
  const raiz = document.createElement('div');
  const tds = '<td>x</td>'.repeat(cols);
  raiz.innerHTML = `<table><tbody>${`<tr>${tds}</tr>`.repeat(filas)}</tbody></table>`;
  const t = raiz.querySelector('table') as HTMLTableElement;
  const celda = t.querySelectorAll('tr')[f]?.children[c] as HTMLTableCellElement;
  return { raiz, t, celda };
}

const dimensiones = (t: HTMLElement) => {
  const filas = [...t.querySelectorAll('tr')];
  return [filas.length, filas[0]?.children.length ?? 0];
};

test('la celda se encuentra desde donde de verdad cae el cursor', () => {
  // La selección casi nunca está en el <td>: está en el nodo de texto de dentro,
  // o en un <b>. Sin subir por los padres, la barra de tabla no aparecería nunca.
  const { celda } = tabla(2, 2);
  celda.innerHTML = '<b>hola</b>';
  const texto = celda.querySelector('b')?.firstChild ?? null;
  expect(celdaDe(texto)).toBe(celda);
  expect(celdaDe(celda)).toBe(celda);
  // Fuera de una tabla no hay celda que valga.
  expect(celdaDe(document.createElement('p'))).toBeNull();
});

test('insertar fila y columna respeta el lado', () => {
  const a = tabla(2, 3, 0, 0);
  insertarFila(a.celda, 'despues');
  expect(dimensiones(a.t)).toEqual([3, 3]);
  insertarColumna(a.celda, 'antes');
  expect(dimensiones(a.t)).toEqual([3, 4]);
  // La columna nueva entra en TODAS las filas, también en la recién creada: si
  // no, la tabla queda dentada y el destinatario ve celdas desalineadas.
  for (const fila of a.t.querySelectorAll('tr')) expect(fila.children.length).toBe(4);
});

test('una columna se añade también a las filas más cortas', () => {
  // Pasa con tablas venidas de un pegado: si a esas filas se las saltara, la
  // columna quedaría desplazada para siempre.
  const { t, celda } = tabla(2, 3, 0, 2);
  t.querySelectorAll('tr')[1]?.children[2]?.remove();
  insertarColumna(celda, 'despues');
  for (const fila of t.querySelectorAll('tr')) expect(fila.children.length).toBe(4);
});

test('quitar la última fila se lleva la tabla, no deja un fantasma', () => {
  // Una <table> sin filas es invisible y el cursor no la alcanza: parecería
  // borrada y seguiría viajando dentro del correo.
  const { raiz, celda } = tabla(1, 3);
  eliminarFila(celda);
  expect(raiz.querySelector('table')).toBeNull();
});

test('quitar la última columna se lleva la tabla', () => {
  const { raiz, celda } = tabla(3, 1);
  eliminarColumna(celda);
  expect(raiz.querySelector('table')).toBeNull();
});

test('lo normal: se quita solo lo señalado', () => {
  const a = tabla(3, 3, 1, 1);
  eliminarFila(a.celda);
  expect(dimensiones(a.t)).toEqual([2, 3]);
  const b = tabla(3, 3, 1, 1);
  eliminarColumna(b.celda);
  expect(dimensiones(b.t)).toEqual([3, 2]);
  const c = tabla(3, 3, 1, 1);
  eliminarTabla(c.celda);
  expect(c.raiz.querySelector('table')).toBeNull();
});

/*
 * Con celdas combinadas, las órdenes miran la rejilla —como la pinta el navegador—, no el
 * índice de la celda en su fila, y la tabla sigue cuadrada sin perder lo que había dentro.
 * Los mismos casos que `TestLaBarraDeTablaConCeldasCombinadas` en Fyne
 * (apps/fyne/apps/notes/edicion_tabla_test.go): el HTML de las dos es el mismo.
 */
const DOS_FILAS =
  '<table><tbody><tr><td rowspan="2">a</td><td>b</td></tr><tr><td>c</td></tr></tbody></table>';
const DOS_COLUMNAS =
  '<table><tbody><tr><td colspan="2">a</td></tr><tr><td>b</td><td>c</td></tr></tbody></table>';
const N = `<td style="${ESTILO_CELDA}">&nbsp;</td>`;

/** Monta `html` y devuelve la raíz y la celda cuyo texto es `texto`. */
function montar(html: string, texto: string) {
  const raiz = document.createElement('div');
  raiz.innerHTML = html;
  const celda = [...raiz.querySelectorAll('td')].find((c) => c.textContent === texto);
  if (!celda) throw new Error(`no hay celda «${texto}»`);
  return { raiz, celda };
}

const combinadas: [string, string, string, (c: HTMLTableCellElement) => void, string][] = [
  [
    'fila debajo de una de dos filas va debajo de la última',
    DOS_FILAS,
    'a',
    (c) => insertarFila(c, 'despues'),
    `<table><tbody><tr><td rowspan="2">a</td><td>b</td></tr><tr><td>c</td></tr><tr>${N}${N}</tr></tbody></table>`,
  ],
  [
    'fila que cruza una de dos filas la alarga',
    DOS_FILAS,
    'b',
    (c) => insertarFila(c, 'despues'),
    `<table><tbody><tr><td rowspan="3">a</td><td>b</td></tr><tr>${N}</tr><tr><td>c</td></tr></tbody></table>`,
  ],
  [
    'fila encima de la de abajo también la alarga',
    DOS_FILAS,
    'c',
    (c) => insertarFila(c, 'antes'),
    `<table><tbody><tr><td rowspan="3">a</td><td>b</td></tr><tr>${N}</tr><tr><td>c</td></tr></tbody></table>`,
  ],
  [
    'fila bajo una de dos columnas tiene las dos',
    DOS_COLUMNAS,
    'a',
    (c) => insertarFila(c, 'despues'),
    `<table><tbody><tr><td colspan="2">a</td></tr><tr>${N}${N}</tr><tr><td>b</td><td>c</td></tr></tbody></table>`,
  ],
  [
    'borrar la fila donde empieza una de dos filas la baja',
    DOS_FILAS,
    'b',
    eliminarFila,
    '<table><tbody><tr><td>a</td><td>c</td></tr></tbody></table>',
  ],
  [
    'borrar la fila de abajo de una de dos filas la encoge',
    DOS_FILAS,
    'c',
    eliminarFila,
    '<table><tbody><tr><td>a</td><td>b</td></tr></tbody></table>',
  ],
  [
    'columna dentro de una de dos columnas la ensancha',
    DOS_COLUMNAS,
    'b',
    (c) => insertarColumna(c, 'despues'),
    `<table><tbody><tr><td colspan="3">a</td></tr><tr><td>b</td>${N}<td>c</td></tr></tbody></table>`,
  ],
  [
    'columna detrás de una de dos columnas va detrás de las dos',
    DOS_COLUMNAS,
    'a',
    (c) => insertarColumna(c, 'despues'),
    `<table><tbody><tr><td colspan="2">a</td>${N}</tr><tr><td>b</td><td>c</td>${N}</tr></tbody></table>`,
  ],
  [
    'columna antes de una de dos filas, en las dos',
    DOS_FILAS,
    'a',
    (c) => insertarColumna(c, 'antes'),
    `<table><tbody><tr>${N}<td rowspan="2">a</td><td>b</td></tr><tr>${N}<td>c</td></tr></tbody></table>`,
  ],
  [
    'borrar una columna de una de dos columnas la estrecha',
    DOS_COLUMNAS,
    'b',
    eliminarColumna,
    '<table><tbody><tr><td>a</td></tr><tr><td>c</td></tr></tbody></table>',
  ],
  [
    'borrar la columna de al lado de una de dos filas no deja filas vacías',
    DOS_FILAS,
    'b',
    eliminarColumna,
    '<table><tbody><tr><td>a</td></tr></tbody></table>',
  ],
];

for (const [nombre, html, en, orden, quiero] of combinadas) {
  test(`con celdas combinadas: ${nombre}`, () => {
    const { raiz, celda } = montar(html, en);
    orden(celda);
    expect(raiz.innerHTML).toBe(quiero);
  });
}

test('la celda que baja al borrar su fila se lleva el cursor', () => {
  // El navegador saca el cursor de un nodo que se mueve: sin devolverlo, quien borra la
  // fila donde empieza «a» sigue viendo «a», pero lo que escribe ya no cae en ella.
  // En happy-dom pasa también sin `mover`, porque no lo saca. Chromium sí: medido el
  // 2026-12-05 con un `insertBefore` sin más, el cursor acabó en el `<tr>`, fuera de «a».
  const { raiz, celda } = montar(DOS_FILAS, 'a');
  document.body.append(raiz);
  const texto = celda.firstChild as Text;
  const sel = document.getSelection();
  const r = document.createRange();
  r.setStart(texto, 1);
  r.collapse(true);
  sel?.removeAllRanges();
  sel?.addRange(r);
  eliminarFila(celda);
  expect(raiz.innerHTML).toBe('<table><tbody><tr><td>a</td><td>c</td></tr></tbody></table>');
  expect(sel?.anchorNode).toBe(texto);
  expect(sel?.anchorOffset).toBe(1);
  raiz.remove();
});

test('con el tope del saneador pasado, la orden no hace nada', () => {
  // Más que el tope se recorta al guardar, y recortada la tabla queda dentada.
  // El `rowspan` cuenta hasta el final de la tabla (como lo recorta el navegador): el
  // tope se alcanza con tantas filas de verdad.
  const alta = montar(
    `<table><tbody><tr><td rowspan="${TOPE_ROWSPAN}">a</td><td>b</td></tr>${'<tr><td>c</td></tr>'.repeat(TOPE_ROWSPAN - 1)}</tbody></table>`,
    'b',
  );
  const antes = alta.raiz.innerHTML;
  insertarFila(alta.celda, 'despues');
  expect(alta.raiz.innerHTML).toBe(antes);
  const ancha = montar(
    `<table><tbody><tr><td colspan="${TOPE_COLSPAN}">a</td></tr><tr>${'<td>b</td>'.repeat(TOPE_COLSPAN)}</tr></tbody></table>`,
    'a',
  );
  const b = ancha.raiz.querySelectorAll('td')[1] as HTMLTableCellElement;
  const antesAncha = ancha.raiz.innerHTML;
  insertarColumna(b, 'despues');
  expect(ancha.raiz.innerHTML).toBe(antesAncha);
});
