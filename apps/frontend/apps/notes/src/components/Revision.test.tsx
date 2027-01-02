// SPDX-License-Identifier: Apache-2.0
import { test, expect } from 'bun:test';
import '../client/html-estatico.js';
import { nota } from './nota-de-prueba.js';
import { revisar } from './Revision.js';

test('repetidas sin vacíos, búsqueda de tareas y objetivos', () => {
  const filas = revisar([
    nota('pendiente', 'Acta', {
      content: '<p>Jueves</p>',
      kind: 'todo',
      data: { objetivo_palabras: 3 },
    }),
    nota('cancelada', 'ÁCTA', {
      content: '<b>Jueves</b>',
      kind: 'todo',
      cancelled_at: '2026-10-11',
    }),
    nota('vacia-1', '', { content: '' }),
    nota('vacia-2', '', { content: '' }),
  ]);
  expect(filas.filter((x) => x.cumple[1])).toHaveLength(2);
  expect(filas.filter((x) => x.cumple[2])).toHaveLength(2);
  expect(filas.filter((x) => x.cumple[13])).toHaveLength(1);
  expect(filas[0]?.pendiente).toBe(2);
});
