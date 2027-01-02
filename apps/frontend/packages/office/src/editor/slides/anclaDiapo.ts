/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El ANCLA DE DIAPOSITIVA de un comentario de una presentación: `{ slide, text }`, con el id de
 * su diapositiva —que la sigue aunque cambie de sitio— y el rótulo con que se citó
 * («Diapositiva 3»), que es lo que queda si la diapositiva se borra. Es la forma que valida el
 * servicio (`apps/nucleo/office/ancla`) y la que usa la app nativa (`api.AnclaDiapo`).
 *
 * Y lo que hace falta para llevar los hilos con sus diapositivas a otra presentación
 * (reutilizar.ts). Módulo puro.
 */
import type { ComentarioImportado } from '../../lib/comentarios-importados';
import type { CommentItem } from '../types';

export interface AnclaDiapo {
  slide: string;
  text: string;
}

/** Tope del id y del rótulo citado (`maxTexto` del servicio). */
const MAX_TEXTO = 300;

/** El ancla de diapositiva de un comentario, o null si no lo es o está mal formada. */
export function leerAnclaDiapo(raw: unknown): AnclaDiapo | null {
  if (raw === null || typeof raw !== 'object') return null;
  const { slide, text } = raw as Record<string, unknown>;
  if (typeof slide !== 'string' || slide === '' || slide.length > MAX_TEXTO) return null;
  return { slide, text: typeof text === 'string' ? text.slice(0, MAX_TEXTO) : '' };
}

/** «Ana, 2026-12-29: texto»: los guarda quien los trae, con la autoría original delante, como
 *  los de un fichero (`commentText` de `apps/nucleo/office/model`). */
const conAutoria = (c: CommentItem): string => {
  const de = [c.author_name ?? '', c.created_at.slice(0, 10)].filter(Boolean).join(', ');
  return de ? `${de}: ${c.body}` : c.body;
};

/** Los comentarios de un fichero, como los de una presentación de la suite: su autoría ya va
 *  delante del texto. */
export const comentariosDeFichero = (cs: readonly ComentarioImportado[]): CommentItem[] =>
  cs.map((c) => ({
    id: c.id,
    document_id: '',
    parent_id: c.parent_id ?? null,
    author_sub: '',
    anchor: c.slide ? { slide: c.slide, text: c.quote ?? '' } : null,
    body: c.text,
    resolved: c.resolved === true,
    created_at: '',
    updated_at: '',
  }));

/**
 * Los hilos abiertos de las diapositivas que se llevan, con sus respuestas, para guardarlos en la
 * presentación a la que van. `nuevas` dice en cuál se ha convertido cada una, y `rotulo`, cómo
 * se cita. Los ids solo enlazan cada respuesta con su hilo.
 */
export function comentariosParaLlevar(
  comentarios: readonly CommentItem[],
  nuevas: ReadonlyMap<string, string>,
  rotulo: (id: string) => string,
): ComentarioImportado[] {
  const hilos = new Map<string, string>();
  const out: ComentarioImportado[] = [];
  for (const c of comentarios) {
    const slide = nuevas.get(leerAnclaDiapo(c.anchor)?.slide ?? '');
    if (c.parent_id || c.resolved || slide === undefined) continue;
    const id = String(out.length + 1);
    hilos.set(c.id, id);
    out.push({ id, text: conAutoria(c), quote: rotulo(slide), anchored: false, slide });
  }
  for (const c of comentarios) {
    const parent_id = hilos.get(c.parent_id ?? '');
    if (parent_id === undefined) continue;
    out.push({ id: String(out.length + 1), parent_id, text: conAutoria(c), anchored: false });
  }
  return out;
}
