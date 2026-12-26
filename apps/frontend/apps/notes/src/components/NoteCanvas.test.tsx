/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */

import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import type { Note, Notebook } from '@sytue/api-clients';
import { NoteCanvas } from './NoteCanvas.js';

if (typeof document === 'undefined') GlobalRegistrator.register();
let host: HTMLDivElement | null = null;
afterEach(() => {
  if (host) {
    render(null, host);
    host.remove();
    host = null;
  }
});
const noop = () => {};
const notes: Note[] = [0, 1].map((i) => ({
  id: `n${i}`,
  notebook_id: 'nb',
  owner_sub: 'u',
  collapsed: false,
  checked: false,
  pinned: false,
  created_at: '2026-10-04T10:00:00Z',
  updated_at: '2026-10-04T10:00:00Z',
  group_id: 'grupo',
  kind: 'text',
  title: `Nota ${i}`,
  content: '',
  x: 24,
  y: 24,
  col: i,
  position: i,
  width: 300,
  states: [],
  links: [],
}));
function mount(layout: Notebook['layout'], moves: unknown[], readOnly = false) {
  host = document.createElement('div');
  document.body.append(host);
  render(
    <NoteCanvas
      t={((key: string) => key) as never}
      notebook={{ id: 'nb', layout } as Notebook}
      notes={notes}
      cargando={false}
      claro={{}}
      bloqueado={false}
      soloLectura={readOnly}
      seleccionada={null}
      onSelect={noop}
      onChange={noop}
      onMove={(id, pos) => moves.push({ id, ...pos })}
      onDelete={noop}
      onDuplicate={noop}
      onTogglePin={noop}
      onShare={noop}
      onTags={noop}
      onBacklinks={noop}
    />,
    host,
  );
  const grip = host.querySelector<HTMLButtonElement>('button[title="history.move"]');
  if (grip) {
    grip.setPointerCapture = noop;
    grip.hasPointerCapture = () => false;
  }
  return grip;
}
function pointer(grip: HTMLElement, type: string, x: number, y: number) {
  grip.dispatchEvent(
    new PointerEvent(type, {
      bubbles: true,
      cancelable: true,
      pointerId: 1,
      button: 0,
      clientX: x,
      clientY: y,
    }),
  );
}
test('libre guarda una sola posición al soltar, sin modificar la columna', () => {
  const moves: unknown[] = [];
  const grip = mount('free', moves)!;
  pointer(grip, 'pointerdown', 30, 30);
  pointer(grip, 'pointermove', 130, 160);
  expect(moves).toEqual([]);
  pointer(grip, 'pointerup', 130, 160);
  expect(moves).toEqual([{ id: 'n0', x: 124, y: 154, col: 0, position: 0, group_id: 'grupo' }]);
});
test('cancelar o pulsar el asa sin arrastrar no escribe ni mueve la nota', () => {
  const moves: unknown[] = [];
  const grip = mount('free', moves)!;
  pointer(grip, 'pointerdown', 30, 30);
  pointer(grip, 'pointermove', 130, 160);
  pointer(grip, 'pointercancel', 130, 160);
  pointer(grip, 'pointerdown', 30, 30);
  pointer(grip, 'pointerup', 30, 30);
  expect(moves).toEqual([]);
});
test('lista y columnas también ofrecen el asa; un cuaderno de lectura no', () => {
  for (const layout of ['list', 'columns'] as const) {
    expect(mount(layout, [])).not.toBeNull();
    render(null, host!);
    host!.remove();
    host = null;
  }
  expect(mount('free', [], true)).toBeNull();
});

function vacio(props: { onQuitarFiltro?: () => void; onCreateFirst?: () => void }) {
  host = document.createElement('div');
  document.body.append(host);
  render(
    <NoteCanvas
      t={((key: string) => key) as never}
      notebook={{ id: 'nb', layout: 'columns' } as Notebook}
      notes={[]}
      cargando={false}
      claro={{}}
      bloqueado={false}
      seleccionada={null}
      onSelect={noop}
      onChange={noop}
      onMove={noop}
      onDelete={noop}
      onDuplicate={noop}
      onTogglePin={noop}
      onShare={noop}
      onTags={noop}
      onBacklinks={noop}
      {...props}
    />,
    host,
  );
  return host;
}

test('un filtro sin coincidencias lo dice y ofrece quitarlo, no «cuaderno vacío»', () => {
  let quitado = 0;
  const el = vacio({ onQuitarFiltro: () => quitado++, onCreateFirst: noop });
  expect(el.textContent).toContain('filter.noMatches');
  expect(el.textContent).not.toContain('empty.noNotes.title');
  expect(el.textContent).not.toContain('note.new');
  const boton = [...el.querySelectorAll('button')].find((b) => b.textContent === 'filter.clear');
  expect(boton).toBeDefined();
  boton!.click();
  expect(quitado).toBe(1);
});

test('sin filtro, el cuaderno vacío sigue siendo el de siempre', () => {
  const el = vacio({ onCreateFirst: noop });
  expect(el.textContent).toContain('empty.noNotes.title');
  expect(el.textContent).not.toContain('filter.noMatches');
});

function cargando(layout: Notebook['layout'], llenar = false) {
  host = document.createElement('div');
  document.body.append(host);
  render(
    <NoteCanvas
      t={((key: string) => key) as never}
      notebook={{ id: 'nb', layout } as Notebook}
      notes={[]}
      cargando
      llenar={llenar}
      claro={{}}
      bloqueado={false}
      seleccionada={null}
      onSelect={noop}
      onChange={noop}
      onMove={noop}
      onDelete={noop}
      onDuplicate={noop}
      onTogglePin={noop}
      onShare={noop}
      onTags={noop}
      onBacklinks={noop}
    />,
    host,
  );
  return host;
}

test('mientras carga enseña la forma de la disposición, no una rueda', () => {
  const casos: Array<[Notebook['layout'], boolean, string]> = [
    ['list', false, 'filas'],
    ['columns', false, 'tarjetas'],
    ['free', false, 'tarjetas'],
    // En árbol el panel principal es la hoja de UNA nota, que llega como lista.
    ['list', true, 'hoja'],
  ];
  for (const [layout, llenar, forma] of casos) {
    const el = cargando(layout, llenar);
    const zona = el.querySelector('[aria-busy="true"]');
    expect(zona?.getAttribute('data-esqueleto')).toBe(forma);
    expect(zona!.querySelectorAll('.sytue-skeleton').length).toBeGreaterThan(2);
    // Ninguna rueda: el `Spinner` de @sytue/ui es un `role="status"` que gira.
    expect(el.querySelector('[role="status"], .animate-spin')).toBeNull();
    // Ni el vacío: «no hay notas» mientras llegan sería mentira.
    expect(el.textContent).not.toContain('empty.noNotes.title');
    render(null, host!);
    host!.remove();
    host = null;
  }
});

// Las dos notas de la prueba están guardadas en el mismo punto (24, 24): antes se
// pintaban una encima de otra y solo se veía la de arriba. Ahora la segunda baja en
// cascada, sin que se escriba nada hasta que alguien la mueva (client/libre.ts).
test('libre no amontona las notas que comparten posición', () => {
  const moves: unknown[] = [];
  mount('free', moves);
  const cajas = [...host!.querySelectorAll<HTMLElement>('div.absolute')].map((el) => [
    el.style.left,
    el.style.top,
  ]);
  expect(cajas).toEqual([
    ['24px', '24px'],
    ['52px', '52px'],
  ]);
  expect(moves).toEqual([]);
});
