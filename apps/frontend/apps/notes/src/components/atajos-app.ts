/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los atajos de Notepads FUERA del editor, para la hoja de «?» de la suite
 * (`useAtajosDeApp` de @sytue/shell, que añade al final los de toda la suite). Son los
 * que escuchan NotesApp (`n`, Ctrl/⌘+P u O, el modo concentración, deshacer y rehacer, los
 * del diario) y NoteCanvas (Alt+flechas, Esc), más la tecla que cada cual le haya dado a un estado de
 * etiqueta: esos son SUYOS y la hoja los enseña con su nombre. Antes Notepads no
 * declaraba ninguno y «?» solo enseñaba los de la suite. Los del editor tienen su hoja
 * (Ctrl/⌘+/, atajos-editor.ts). Su espejo nativo es `atajos_app.go`.
 */
import type { Tag } from '@sytue/api-clients';
import type { GrupoDeAtajos } from '@sytue/ui';
import { atajoDelSistema } from '@sytue/ui';
import type { T } from '../i18n/index.js';

export function atajosDeNotepads(t: T, tags: readonly Tag[], mac?: boolean): GrupoDeAtajos[] {
  const k = (...teclas: string[]) => teclas.map((x) => atajoDelSistema(x, mac));
  const grupos: GrupoDeAtajos[] = [
    {
      titulo: t('shortcuts.group.notes'),
      atajos: [
        { teclas: ['n'], descripcion: t('note.new') },
        { teclas: k('Ctrl+P', 'Ctrl+O'), descripcion: t('quickOpen.title') },
        { teclas: ['Alt+Shift+←'], descripcion: t('nav.back') },
        { teclas: ['Alt+Shift+→'], descripcion: t('nav.forward') },
        { teclas: ['Alt+↑', 'Alt+↓', 'Alt+←', 'Alt+→'], descripcion: t('shortcuts.moveNote') },
        { teclas: ['Esc'], descripcion: t('shortcuts.deselect') },
        { teclas: k('Ctrl+Shift+F'), descripcion: t('note.focusMode') },
        { teclas: k('Ctrl+Z'), descripcion: t('history.undo') },
        { teclas: k('Ctrl+Y'), descripcion: t('history.redo') },
      ],
    },
    {
      titulo: t('shortcuts.group.daily'),
      atajos: [
        { teclas: k('Ctrl+D'), descripcion: t('daily.today') },
        { teclas: k('Ctrl+Shift+←'), descripcion: t('daily.previous') },
        { teclas: k('Ctrl+Shift+→'), descripcion: t('daily.next') },
        { teclas: k('Ctrl+K'), descripcion: t('capture.label') },
      ],
    },
  ];
  // Las teclas de los estados, en el orden de las etiquetas: «1 — Prioridad: Alta».
  const deEstados = tags.flatMap((tag) =>
    tag.states
      // Sin id el oyente de NotesApp no lo aplica: no se promete una tecla muerta.
      .filter((s) => s.shortcut && s.id)
      .map((s) => ({ teclas: [s.shortcut!], descripcion: `${tag.name}: ${s.name}` })),
  );
  if (deEstados.length > 0) grupos.push({ titulo: t('tags.title'), atajos: deEstados });
  return grupos;
}
