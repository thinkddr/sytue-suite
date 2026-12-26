/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * DUPLICAR UN CUADERNO con sus notas: su forma, sus grupos, sus etiquetas y sus datos. No va
 * por exportar e importar porque la importación deja las notas sueltas, sin su árbol, y
 * porque de un cuaderno cifrado no admite el fichero.
 *
 * La copia es SIEMPRE solo mía, aunque el original esté publicado o sea de la organización:
 * duplicar no es volver a compartir. De un cuaderno cifrado se copia el criptograma tal
 * cual, con los mismos parámetros, así que la copia se abre con la misma clave y nada pasa
 * en claro por aquí ni por el servicio; si alguna nota está aún sin cifrar, no se copia.
 *
 * Espejo de `apps/fyne/apps/notes/duplicar.go`.
 */
import type { Note, NoteInput, Notebook, NotebookInput } from '@sytue/api-clients';
import { enTandas } from '@sytue/ui';
import { conClientId } from './cola.js';
import { datosPrivados } from './notesEncrypted.js';

/** Lo del servicio que hace falta; aparte, para poder probarlo. */
export interface ServicioDeCopia {
  listNotes: (id: string) => Promise<Note[]>;
  createNotebook: (input: NotebookInput) => Promise<Notebook>;
  createNote: (id: string, input: NoteInput) => Promise<Note>;
  setNoteState: (note: string, tag: string, state: string) => Promise<void>;
}

/** Un cuaderno cifrado con notas que aún no lo están: hay que abrirlo antes con su clave. */
export class SinCifrar extends Error {}

/** Los datos que son del servicio y del original: de quién salió una repetición, traslados… */
const DEL_ORIGINAL = new Set(['client_id', 'repeated_into', 'carried_from', 'carry_count']);

/** Sin criptograma, o con él y restos de antes de cifrar: título, texto, datos o enlaces. */
const tieneAlgoEnClaro = (n: Note): boolean =>
  !n.content_cipher ||
  Boolean(n.title || n.content || n.links?.length) ||
  Object.keys(datosPrivados(n.data)).length > 0;

export async function duplicarCuaderno(
  nb: Notebook,
  titulo: string,
  padre: string | null,
  api: ServicioDeCopia,
): Promise<{ cuaderno: Notebook; copiadas: number; fallidas: number }> {
  const notas = await api.listNotes(nb.id);
  if (nb.encrypted && notas.some(tieneAlgoEnClaro)) throw new SinCifrar();
  const cuaderno = await api.createNotebook({
    title: titulo,
    parent_id: padre,
    ...(nb.emoji ? { emoji: nb.emoji } : {}),
    color: nb.color,
    layout: nb.layout,
    // «Privado» además no entra en la búsqueda: si el original no entraba, su copia tampoco.
    visibility: nb.visibility === 'private' ? 'private' : 'personal',
    indexable: nb.indexable,
    encrypted: nb.encrypted,
    crypto: nb.encrypted && nb.crypto ? nb.crypto : null,
  });
  // Por niveles: una nota se crea cuando ya existe la copia de la que la agrupa.
  const nueva = new Map<string, string>();
  const ids = new Set(notas.map((n) => n.id));
  let quedan = notas;
  let copiadas = 0;
  while (quedan.length > 0) {
    const listas = quedan.filter(
      (n) => !n.group_id || !ids.has(n.group_id) || nueva.has(n.group_id),
    );
    // Si la nota que agrupa a otra no se pudo copiar, las suyas entran sueltas.
    const tanda = listas.length > 0 ? listas : quedan;
    const { hechos } = await enTandas(tanda, async (n) => {
      const creada = await api.createNote(
        cuaderno.id,
        copiaDe(n, nb, n.group_id ? (nueva.get(n.group_id) ?? null) : null),
      );
      nueva.set(n.id, creada.id);
      for (const s of n.states ?? []) await api.setNoteState(creada.id, s.tag_id, s.state_id);
    });
    copiadas += hechos.length;
    const vistas = new Set(tanda.map((n) => n.id));
    quedan = quedan.filter((n) => !vistas.has(n.id));
  }
  return { cuaderno, copiadas, fallidas: notas.length - copiadas };
}

function copiaDe(n: Note, nb: Notebook, grupo: string | null): NoteInput {
  const data = Object.fromEntries(
    Object.entries(n.data ?? {}).filter(([k]) => !DEL_ORIGINAL.has(k)),
  );
  return conClientId(
    {
      kind: n.kind,
      title: n.title ?? '',
      content: n.content ?? '',
      ...(nb.encrypted && n.content_cipher
        ? {
            content_cipher: n.content_cipher,
            cipher_version: 2 as const,
            ...(nb.crypto ? { expected_crypto: nb.crypto } : {}),
          }
        : {}),
      data,
      x: n.x,
      y: n.y,
      col: n.col,
      position: n.position,
      ...(n.width > 0 ? { width: n.width } : {}),
      group_id: grupo,
      collapsed: n.collapsed,
      checked: n.checked,
      ...(n.cancelled_at ? { cancelled: true } : {}),
      pinned: n.pinned,
      links: n.links ?? [],
    },
    crypto.randomUUID(),
  );
}
