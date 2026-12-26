/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Duplicar un cuaderno: la copia no hereda a quién está compartido, conserva el árbol de
 * notas y sus etiquetas, y de uno cifrado no sale nada en claro.
 */
import { expect, test } from 'bun:test';
import type { Note, NoteInput, Notebook, NotebookInput } from '@sytue/api-clients';
import { SinCifrar, duplicarCuaderno, type ServicioDeCopia } from './duplicar.js';

const cuaderno = (extra: Partial<Notebook> = {}) =>
  ({
    id: 'nb',
    title: 'Obra',
    color: '#0e7490',
    layout: 'tree',
    visibility: 'public',
    indexable: true,
    encrypted: false,
    public_token: 'secreto',
    ...extra,
  }) as Notebook;
const nota = (id: string, extra: Partial<Note> = {}) =>
  ({
    id,
    notebook_id: 'nb',
    kind: 'text',
    title: id,
    content: `<p>${id}</p>`,
    x: 0,
    y: 0,
    col: 0,
    position: 0,
    width: 320,
    ...extra,
  }) as Note;

function servicio(notas: Note[], falla?: string) {
  const creados: NotebookInput[] = [];
  const copias: NoteInput[] = [];
  const estados: string[] = [];
  const api: ServicioDeCopia = {
    listNotes: async () => notas,
    createNotebook: async (i) => {
      creados.push(i);
      return { ...i, id: 'copia' } as unknown as Notebook;
    },
    createNote: async (id, i) => {
      expect(id).toBe('copia');
      if (falla && i.title === falla) throw new Error('no');
      copias.push(i);
      return { id: `c-${i.title}` } as Note;
    },
    setNoteState: async (n, tag, st) => void estados.push(`${n}:${tag}:${st}`),
  };
  return { api, creados, copias, estados };
}

test('la copia es solo mía, con su árbol, sus etiquetas y sin lo que era del original', async () => {
  const s = servicio([
    nota('hija', {
      group_id: 'madre',
      states: [{ tag_id: 't', state_id: 'e' }] as NonNullable<Note['states']>,
    }),
    nota('madre', {
      data: { plantilla: true, client_id: 'viejo', repeated_into: 'z' },
      pinned: true,
    }),
  ]);
  const r = await duplicarCuaderno(cuaderno(), 'Copia de Obra', 'padre', s.api);
  expect([r.copiadas, r.fallidas]).toEqual([2, 0]);
  expect(s.creados[0]).toMatchObject({
    title: 'Copia de Obra',
    visibility: 'personal',
    parent_id: 'padre',
  });
  expect(JSON.stringify(s.creados[0])).not.toContain('secreto');
  // La madre primero: la hija se crea ya dentro de su copia.
  expect(s.copias.map((c) => [c.title, c.group_id])).toEqual([
    ['madre', null],
    ['hija', 'c-madre'],
  ]);
  expect(s.copias[0]!.data).toMatchObject({ plantilla: true });
  expect(s.copias[0]!.data).not.toHaveProperty('repeated_into');
  expect(s.copias[0]!.data?.['client_id']).not.toBe('viejo');
  expect(s.estados).toEqual(['c-hija:t:e']);
});

test('de un cuaderno cifrado se copia el criptograma, con sus parámetros y nada en claro', async () => {
  const crypto = { salt: 's', verifier: 'v' } as unknown as NonNullable<Notebook['crypto']>;
  const cifrada = nota('n', {
    title: '',
    content: '',
    content_cipher: 'XXXX',
    data: { client_id: 'a' },
  });
  const s = servicio([cifrada]);
  await duplicarCuaderno(cuaderno({ encrypted: true, crypto }), 'Copia', null, s.api);
  expect(s.creados[0]).toMatchObject({ encrypted: true, crypto });
  expect(s.copias[0]).toMatchObject({
    title: '',
    content: '',
    content_cipher: 'XXXX',
    cipher_version: 2,
    expected_crypto: crypto,
  });

  // Una nota de antes de cifrar aún tiene su texto: no se crea ni el cuaderno.
  const s2 = servicio([cifrada, nota('en claro')]);
  await expect(
    duplicarCuaderno(cuaderno({ encrypted: true, crypto }), 'Copia', null, s2.api),
  ).rejects.toBeInstanceOf(SinCifrar);
  expect(s2.creados).toEqual([]);
  // Ni con criptograma, si le quedan datos o enlaces de antes de cifrar.
  for (const resto of [{ data: { client_id: 'a', bloqueada: true } }, { links: [{}] }]) {
    const s3 = servicio([{ ...cifrada, ...resto } as Note]);
    await expect(
      duplicarCuaderno(cuaderno({ encrypted: true, crypto }), 'Copia', null, s3.api),
    ).rejects.toBeInstanceOf(SinCifrar);
    expect(s3.creados).toEqual([]);
  }
});

test('si una nota no se puede copiar, las suyas entran igual y se cuenta', async () => {
  const s = servicio([nota('madre'), nota('hija', { group_id: 'madre' })], 'madre');
  const r = await duplicarCuaderno(cuaderno({ visibility: 'private' }), 'Copia', null, s.api);
  expect([r.copiadas, r.fallidas]).toEqual([1, 1]);
  expect(s.copias.map((c) => [c.title, c.group_id])).toEqual([['hija', null]]);
  expect(s.creados[0]!.visibility).toBe('private');
});
