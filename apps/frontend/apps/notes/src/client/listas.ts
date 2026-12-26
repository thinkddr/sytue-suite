/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * ORDENAR UNA LISTA: de la A a la Z, las tareas hechas al final, o desmarcarlas todas (la
 * lista de la compra de cada semana). Cada elemento se mueve con lo que cuelga de él.
 *
 * Trabaja sobre el DOM del editor, como las órdenes de tabla. El cálculo es el de
 * `apps/fyne/apps/notes/listas.go`, con los mismos casos (`testdata/listas.json`).
 */
export type AccionDeLista = 'az' | 'hechas' | 'desmarcar';

export interface ListaDeNota {
  /** De tareas (filas con casilla seguidas) o una lista corriente. */
  tareas: boolean;
  /** Los elementos, cada uno con las sublistas sueltas que lo siguen. */
  elementos: Element[][];
}

const esTarea = (e: Element | null | undefined): boolean =>
  e?.classList.contains('task-row') === true;
const esSublista = (e: Element): boolean => /^(UL|OL)$/.test(e.tagName);
const casillaDe = (e: Element) => e.querySelector<HTMLInputElement>('input[type=checkbox]');

/** La lista de un bloque de la nota (un `<ul>`, un `<ol>` o una tarea), o null. */
export function listaDe(bloque: Element | null): ListaDeNota | null {
  if (!bloque) return null;
  if (esTarea(bloque)) {
    let primera: Element = bloque;
    while (esTarea(primera.previousElementSibling)) primera = primera.previousElementSibling!;
    const elementos: Element[][] = [];
    for (let e: Element | null = primera; e && esTarea(e); e = e.nextElementSibling)
      elementos.push([e]);
    return { tareas: true, elementos };
  }
  if (!esSublista(bloque)) return null;
  const elementos: Element[][] = [];
  for (const h of bloque.children) {
    const ultimo = elementos[elementos.length - 1];
    if (esSublista(h) && ultimo) ultimo.push(h);
    else elementos.push([h]);
  }
  return { tareas: false, elementos };
}

/** El texto propio de un elemento, sin el de sus sublistas. */
function textoPropio(e: Element): string {
  const copia = e.cloneNode(true) as Element;
  for (const s of copia.querySelectorAll('ul, ol')) s.remove();
  return (copia.textContent ?? '').replace(/[\u00a0\s]+/g, ' ').trim();
}

/** Aplica la acción a la lista. Dice si ha cambiado algo. */
export function ordenarLista(
  lista: ListaDeNota,
  accion: AccionDeLista,
  comparar: (a: string, b: string) => number,
): boolean {
  if (accion === 'desmarcar') {
    let cambio = false;
    for (const [e] of lista.elementos) {
      const c = casillaDe(e!);
      if (!c?.hasAttribute('checked')) continue;
      c.removeAttribute('checked');
      c.checked = false;
      cambio = true;
    }
    return cambio;
  }
  const claves = lista.elementos.map(([e]) =>
    accion === 'az' ? textoPropio(e!) : casillaDe(e!)?.hasAttribute('checked') ? 1 : 0,
  );
  const orden = lista.elementos
    .map((_, i) => i)
    .sort((a, b) => {
      const [x, y] = [claves[a]!, claves[b]!];
      if (typeof x === 'number' || typeof y === 'number') return Number(x) - Number(y) || a - b;
      // Lo vacío, al final: arriba solo estorba.
      if (!x || !y) return x === y ? a - b : x ? -1 : 1;
      return comparar(x, y) || a - b;
    });
  if (orden.every((i, k) => i === k)) return false;
  const ultimo = lista.elementos[lista.elementos.length - 1]!;
  const fin = ultimo[ultimo.length - 1]!.nextSibling;
  const padre = ultimo[0]!.parentNode!;
  for (const i of orden) for (const e of lista.elementos[i]!) padre.insertBefore(e, fin);
  return true;
}
