/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La lista de atajos de Notepads para la hoja de «?» (atajos-app.ts).
 */
import { expect, test } from 'bun:test';
import type { Tag } from '@sytue/api-clients';
import { atajosDeNotepads } from './atajos-app.js';

const t = ((k: string) => k) as never;

const PRIORIDAD: Tag = {
  id: 'tg',
  name: 'Prioridad',
  position: 0,
  states: [
    { id: 'alta', name: 'Alta', shortcut: '1' },
    { id: 'baja', name: 'Baja' },
    // Sin id el oyente no lo aplica: no se enseña.
    { name: 'Borrador', shortcut: '9' },
  ],
};

// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): mejora de funciones. Guarda lo que la hoja de «?» cuenta
// de Notepads: los atajos que escuchan NotesApp y NoteCanvas, en las teclas del sistema
// de quien lee (⌘ en un Mac), y un grupo con las teclas de los estados de etiqueta solo
// cuando alguno tiene una. Es la misma lista que `GruposDeAtajos` de Fyne.
// VISTO EN ROJO (2026-12-05): quitando la fila de «Ir a», que NotesApp sí atiende, la
// lista deja de ser la que quiero.
test('la hoja cuenta los atajos de Notepads con las teclas del sistema', () => {
  const pc = atajosDeNotepads(t, [], false);
  expect(pc.map((g) => g.titulo)).toEqual(['shortcuts.group.notes', 'shortcuts.group.daily']);
  const filas = pc.flatMap((g) => g.atajos.map((a) => `${a.teclas.join(' ')} = ${a.descripcion}`));
  expect(filas).toEqual([
    'n = note.new',
    'Ctrl+P Ctrl+O = quickOpen.title',
    'Alt+Shift+← = nav.back',
    'Alt+Shift+→ = nav.forward',
    'Alt+↑ Alt+↓ Alt+← Alt+→ = shortcuts.moveNote',
    'Esc = shortcuts.deselect',
    'Ctrl+Shift+F = note.focusMode',
    'Ctrl+Z = history.undo',
    'Ctrl+Y = history.redo',
    'Ctrl+D = daily.today',
    'Ctrl+Shift+← = daily.previous',
    'Ctrl+Shift+→ = daily.next',
    'Ctrl+K = capture.label',
  ]);
  const mac = atajosDeNotepads(t, [], true).flatMap((g) => g.atajos.map((a) => a.teclas));
  expect(mac).toContainEqual(['⌘P', '⌘O']);
  expect(mac).toContainEqual(['⌘⇧Z']);
  expect(mac).toContainEqual(['⌘D']);
});

// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): la tecla de un estado la elige cada cual en sus etiquetas
// y no se veía en ningún sitio fuera de su diálogo. Guarda que sale con su nombre, que
// sin ninguna no hay grupo, y que no se promete la de un estado sin id (el oyente de
// NotesApp no la aplica).
// VISTO EN ROJO (2026-12-05): sin mirar el id, «9 — Prioridad: Borrador» sale en la hoja.
test('las teclas de los estados de etiqueta salen con su nombre, solo las que tienen', () => {
  const grupos = atajosDeNotepads(t, [PRIORIDAD, { ...PRIORIDAD, id: 'x', states: [] }], false);
  expect(grupos.at(-1)).toEqual({
    titulo: 'tags.title',
    atajos: [{ teclas: ['1'], descripcion: 'Prioridad: Alta' }],
  });
  expect(atajosDeNotepads(t, [{ ...PRIORIDAD, states: [] }], false)).toHaveLength(2);
});
