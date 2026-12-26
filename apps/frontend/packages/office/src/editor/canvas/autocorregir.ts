/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La autocorrección aplicada al folio: las reglas están en `autocorreccion.ts`. Lo tecleado
 * se escribe tal cual, en su propio paso, y la sustitución va en otro: Ctrl+Z justo después
 * deja lo que se tecleó, como en el autoformato Markdown, del que usa el mismo «pendiente».
 *
 * Solo atiende TECLAS: lo pegado llega por otro camino y se queda como venía.
 */
import { corregir, type Autocorreccion } from '../autocorreccion';
import {
  bloqueDe,
  cursor,
  dejarPendiente,
  editarNativo,
  seleccionar,
  textoHasta,
  type Editar,
} from './autoformato';

/** Aquí se escribe literal: código, islas, campos y el texto de un enlace. */
const VEDADO = '[contenteditable="false"],[data-formfield],pre,code,kbd,samp,a[href]';

let aplicando = false;

export function autocorregir(
  root: HTMLElement,
  e: Pick<InputEvent, 'inputType' | 'data' | 'isComposing' | 'preventDefault'>,
  pref: Autocorreccion,
  editar: Editar = editarNativo,
): boolean {
  if (aplicando || !pref.activa || e.isComposing || e.inputType !== 'insertText') return false;
  const tecla = e.data;
  if (!tecla || Array.from(tecla).length !== 1) return false;
  const c = cursor(root);
  if (!c) return false;
  const donde = c.nodo instanceof Element ? c.nodo : c.nodo.parentElement;
  const vedado = donde?.closest(VEDADO);
  if (vedado && vedado !== root && root.contains(vedado)) return false;
  const idioma = root.closest<HTMLElement>('[lang]')?.lang ?? '';
  const r = corregir(textoHasta(bloqueDe(root, c.nodo), c.nodo, c.offset), tecla, idioma, pref);
  if (!r) return false;
  aplicando = true;
  try {
    // Si el navegador no deja editar aquí, la tecla sigue su camino: mejor sin corregir que perderla.
    if (!editar('insertText', tecla)) return false;
    e.preventDefault();
    const sel = document.getSelection();
    const t = sel?.anchorNode;
    const cuantos = r.quitar + tecla.length;
    // Lo que se quita tiene que estar en el mismo trozo: si no, cambiaría su formato.
    if (!sel || !(t instanceof Text) || sel.anchorOffset < cuantos) return true;
    const rango = document.createRange();
    rango.setStart(t, sel.anchorOffset - cuantos);
    rango.setEnd(t, sel.anchorOffset);
    seleccionar(rango);
    if (editar('insertText', r.poner + (r.tecla ? '' : tecla))) dejarPendiente(1, editar);
    else document.getSelection()?.collapseToEnd();
    return true;
  } finally {
    aplicando = false;
  }
}
