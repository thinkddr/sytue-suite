/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Copiar y pegar bloques. El bloque copiado vive en `sessionStorage`: se puede pegar en otra página
 * y en otro sitio abierto en la misma pestaña, y no queda en el ordenador al cerrarla. No va al
 * portapapeles del sistema porque leerlo pide permiso y lo pegado podría venir de cualquier parte;
 * aun así, lo leído se trata como ajeno y pasa por el validador.
 */

import type { Id, Nodo, Seccion, Sitio } from '@sytue/pages-render';
import { encontrarNodo, insertarNodo } from './operaciones';
import { adaptarNodo, empeora, insertarSeccion } from './insertar';

const CLAVE = 'sytue:pages:bloque';

interface Copiado {
  sitio: string;
  nodo: Nodo | Seccion;
}

export function copiarBloque(sitio: string, nodo: Nodo | Seccion): boolean {
  try {
    sessionStorage.setItem(CLAVE, JSON.stringify({ sitio, nodo } satisfies Copiado));
    return true;
  } catch {
    return false; // Almacenamiento lleno o desactivado.
  }
}

function leer(): Copiado | null {
  try {
    const v = JSON.parse(sessionStorage.getItem(CLAVE) ?? 'null') as Partial<Copiado> | null;
    return typeof v?.sitio === 'string' && typeof v.nodo?.type === 'string' ? (v as Copiado) : null;
  } catch {
    return null;
  }
}

export type Pegado =
  | { ok: true; ir: Sitio; id: Id; sinImagenes: boolean }
  | { ok: false; motivo: 'vacio' | 'no_cabe' };

/**
 * Pega el bloque copiado junto a la selección: dentro si es un contenedor, detrás si no, y al final
 * de la página si no hay nada elegido.
 */
export function pegarBloque(ir: Sitio, sitio: string, paginaId: Id, seleccion: Id | null): Pegado {
  const copiado = leer();
  if (!copiado) return { ok: false, motivo: 'vacio' };
  const ajeno = copiado.sitio !== sitio;
  try {
    const destino = pegarEn(ir, copiado.nodo, ajeno, paginaId, seleccion);
    if (!destino || empeora(ir, destino.ir)) return { ok: false, motivo: 'no_cabe' };
    const sinImagenes = ajeno && JSON.stringify(copiado.nodo).includes('{"asset":');
    return { ok: true, ...destino, sinImagenes };
  } catch {
    // Lo guardado no tiene forma de bloque: no se pega nada.
    return { ok: false, motivo: 'no_cabe' };
  }
}

function pegarEn(
  ir: Sitio,
  nodo: Nodo | Seccion,
  ajeno: boolean,
  paginaId: Id,
  seleccion: Id | null,
): { ir: Sitio; id: Id } | null {
  const ref = seleccion ? encontrarNodo(ir, seleccion) : null;
  if (nodo.type === 'section') {
    // La cabecera y el pie copiados se pegan como una sección más: sustituir los del sitio al
    // pegar sería una sorpresa.
    const suelta: Seccion =
      nodo.kind === 'header' || nodo.kind === 'footer' ? { ...nodo, kind: 'custom' } : nodo;
    const pagina = ir.pages.find((p) => p.id === paginaId);
    const detrasDe = pagina?.sections.find(
      (s) => s.id === seleccion || (seleccion && contieneNodo(s, seleccion)),
    )?.id;
    return insertarSeccion(ir, paginaId, suelta, { ajeno, detrasDe: detrasDe ?? null });
  }
  const nuevo = adaptarNodo(ir, nodo, ajeno) as Nodo;
  if (ref && (ref.nodo.type === 'section' || ref.nodo.type === 'frame')) {
    return { ir: insertarNodo(ir, ref.nodo.id, ref.nodo.children.length, nuevo), id: nuevo.id };
  }
  if (ref?.padre) {
    return { ir: insertarNodo(ir, ref.padre.id, ref.index + 1, nuevo), id: nuevo.id };
  }
  const ultima = ir.pages.find((p) => p.id === paginaId)?.sections.at(-1);
  return ultima
    ? { ir: insertarNodo(ir, ultima.id, ultima.children.length, nuevo), id: nuevo.id }
    : null;
}

function contieneNodo(nodo: Nodo | Seccion, id: Id): boolean {
  return (
    (nodo.type === 'section' || nodo.type === 'frame') &&
    nodo.children.some((h) => h.id === id || contieneNodo(h, id))
  );
}
