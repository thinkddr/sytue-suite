// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos
import '../client/html-estatico.js';
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import type { Note } from '@sytue/api-clients';
import type { ClaroPorNota } from './NoteCanvas.js';
import { NoteTree } from './NoteTree.js';

if (typeof document === 'undefined') GlobalRegistrator.register();

const hosts: HTMLElement[] = [];
const nothing = () => {};
afterEach(() => {
  for (const host of hosts.splice(0)) {
    render(null, host);
    host.remove();
  }
});

function note(overrides: Partial<Note>): Note {
  return {
    id: 'note',
    notebook_id: 'notebook',
    owner_sub: 'owner',
    kind: 'text',
    title: 'A note',
    x: 0,
    y: 0,
    col: 0,
    position: 0,
    width: 320,
    collapsed: false,
    checked: false,
    pinned: false,
    visibility: 'personal',
    indexable: false,
    created_at: '2026-10-20T12:00:00Z',
    updated_at: '2026-10-20T12:00:00Z',
    ...overrides,
  };
}

function host(): HTMLElement {
  const element = document.createElement('div');
  hosts.push(element);
  document.body.appendChild(element);
  return element;
}

function tree(element: HTMLElement, entry: Note, claro: ClaroPorNota = {}, bloqueado = false) {
  render(
    <NoteTree
      t={((key: string) => key) as never}
      locale="en"
      notes={[entry]}
      claro={claro}
      bloqueado={bloqueado}
      soloLectura
      seleccionada={null}
      onSelect={nothing}
      onNueva={nothing}
      onNuevaDentro={nothing}
      onSacar={nothing}
      onToggle={nothing}
      onRenombrar={nothing}
    />,
    element,
  );
}

test('decoded markup in a preview stays text rather than injected elements', () => {
  const element = host();
  tree(
    element,
    note({
      content: '&lt;img src=x onerror=alert(1)&gt; &lt;script&gt;alert(2)&lt;/script&gt;',
    }),
  );

  expect(element.textContent).toContain('<img src=x onerror=alert(1)> <script>alert(2)</script>');
  expect(element.querySelector('img, script, [onerror], [onload]')).toBeNull();
  expect(element.innerHTML).toContain('&lt;img');
});

test('locking removes decrypted previews even while their previous values remain in props', () => {
  const element = host();
  const entry = note({
    title: 'legacy plaintext title',
    content: '<p>legacy plaintext body</p>',
    content_cipher: 'encv1:opaque',
  });
  const clear = {
    [entry.id]: { title: 'private title', content: '<p>private preview</p>' },
  };
  tree(element, entry, clear);
  expect(element.textContent).toContain('private title');
  expect(element.textContent).toContain('private preview');
  expect(element.textContent).not.toContain('legacy plaintext');

  tree(element, entry, clear, true);
  expect(element.textContent).toContain('crypto.locked');
  expect(element.textContent).not.toContain('private title');
  expect(element.textContent).not.toContain('private preview');
  expect(element.textContent).not.toContain('legacy plaintext');
});

test('un filtro que oculta todas las notas lo dice y ofrece quitarlo', () => {
  const element = host();
  let quitado = 0;
  render(
    <NoteTree
      t={((key: string) => key) as never}
      locale="en"
      notes={[]}
      claro={{}}
      bloqueado={false}
      soloLectura
      seleccionada={null}
      onSelect={nothing}
      onNueva={nothing}
      onNuevaDentro={nothing}
      onSacar={nothing}
      onToggle={nothing}
      onRenombrar={nothing}
      onQuitarFiltro={() => quitado++}
    />,
    element,
  );
  expect(element.textContent).toContain('filter.noMatches');
  expect(element.textContent).not.toContain('empty.noNotes.title');
  const boton = [...element.querySelectorAll('button')].find(
    (b) => b.textContent === 'filter.clear',
  );
  boton!.click();
  expect(quitado).toBe(1);
});

test('mientras llegan las notas el árbol enseña ramas grises, sin recuento ni «sin notas»', () => {
  const element = host();
  render(
    <NoteTree
      t={((key: string) => key) as never}
      locale="en"
      notes={[]}
      cargando
      claro={{}}
      bloqueado={false}
      soloLectura
      seleccionada={null}
      onSelect={nothing}
      onNueva={nothing}
      onNuevaDentro={nothing}
      onSacar={nothing}
      onToggle={nothing}
      onRenombrar={nothing}
      onQuitarFiltro={nothing}
    />,
    element,
  );
  const zona = element.querySelector('[data-esqueleto="ramas"]');
  expect(zona?.getAttribute('aria-busy')).toBe('true');
  expect(zona!.querySelectorAll('.sytue-skeleton').length).toBeGreaterThan(2);
  expect(element.textContent).not.toContain('empty.noNotes.title');
  expect(element.textContent).not.toContain('filter.noMatches');
  expect(element.textContent).not.toContain('notebook.notes');
});

test('la fila sin hijas deja el hueco del botón de plegar: los títulos de un nivel se alinean', () => {
  const element = host();
  render(
    <NoteTree
      t={((key: string) => key) as never}
      locale="es"
      notes={[
        note({ id: 'madre', title: 'Con hijas' }),
        note({ id: 'hija', title: 'Hija', group_id: 'madre' }),
        note({ id: 'suelta', title: 'Sin hijas', position: 1 }),
      ]}
      claro={{}}
      bloqueado={false}
      soloLectura
      seleccionada={null}
      onSelect={nothing}
      onNueva={nothing}
      onNuevaDentro={nothing}
      onSacar={nothing}
      onToggle={nothing}
      onRenombrar={nothing}
    />,
    element,
  );
  const pliegue = element.querySelector<HTMLElement>('button[aria-expanded]')!;
  // Lo que mide el botón (`IconButton size="sm"`): 24 con ratón y 44 con el dedo.
  expect(pliegue.className).toContain('w-6');
  expect(pliegue.className).toContain('pointer-coarse:min-w-[max(44px,2.75rem)]');
  // La hija y la suelta: dos filas sin pliegue, cada una con su hueco de ese ancho. Con
  // el `w-7` de antes la madre iba 16 px más adentro que la suelta en el teléfono.
  const huecos = [...element.querySelectorAll<HTMLElement>('li > div > span[aria-hidden="true"]')];
  expect(huecos).toHaveLength(2);
  for (const hueco of huecos) {
    expect(hueco.className).toContain('w-6');
    expect(hueco.className).toContain('pointer-coarse:w-[max(44px,2.75rem)]');
  }
});

// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): mejora visual. El «…» de la fila del árbol eran quince
// entradas seguidas con una sola raya antes de borrar; ahora va por las secciones del de
// la tarjeta (NoteCard.tsx) —lo de cada día, organizar y lo que sale de la nota— con su
// raya entre ellas, y en el mismo orden. Fyne pinta el mismo (`menuNota`).
test('el «…» de la fila va por secciones, como el de la tarjeta', async () => {
  const element = host();
  render(
    <NoteTree
      t={((key: string) => key) as never}
      locale="en"
      notes={[note({ id: 'n1' })]}
      claro={{}}
      bloqueado={false}
      soloLectura={false}
      seleccionada={null}
      onSelect={nothing}
      onNueva={nothing}
      onNuevaDentro={nothing}
      onSacar={nothing}
      onToggle={nothing}
      onRenombrar={nothing}
      onIcon={nothing}
      onTags={nothing}
      onReminder={nothing}
      onTogglePin={nothing}
      onDuplicate={nothing}
      onMoveTo={nothing}
      onExport={nothing}
      onInfo={nothing}
      onBacklinks={nothing}
      onDelete={nothing}
    />,
    element,
  );
  element.querySelector<HTMLButtonElement>('button[aria-label="common.more"]')!.click();
  await new Promise((resolve) => setTimeout(resolve, 0));
  const menu = document.querySelector('[role="menu"]')!;
  const entradas = [...menu.querySelectorAll('[role="menuitem"], [role="separator"]')].map((e) =>
    e.getAttribute('role') === 'separator' ? '---' : e.textContent,
  );
  expect(entradas).toEqual([
    'note.pin',
    'reminder.set',
    'tags.apply',
    '---',
    'tree.rename',
    'note.duplicate',
    'tree.newInside',
    'note.moveTo',
    'note.setIcon',
    '---',
    'note.export',
    'note.info',
    'backlinks.title',
    '---',
    'note.delete',
  ]);
});

test('el título de cada fila sale tras un hueco de glifo, lo tenga o no', () => {
  // Una tarea de primer nivel llevaba su glifo y una nota de texto no: el título de la
  // tarea caía 20 px más adentro que el de su hermana, y más que el de una hija, así que
  // el árbol mentía sobre quién cuelga de quién.
  const element = host();
  render(
    <NoteTree
      t={((key: string) => key) as never}
      locale="en"
      notes={[
        note({ id: 'a', title: 'Texto' }),
        note({ id: 'b', title: 'Tarea', kind: 'todo', position: 1 }),
      ]}
      claro={{}}
      bloqueado={false}
      soloLectura
      seleccionada={null}
      onSelect={nothing}
      onNueva={nothing}
      onNuevaDentro={nothing}
      onSacar={nothing}
      onToggle={nothing}
      onRenombrar={nothing}
    />,
    element,
  );
  const botones = [
    ...element.querySelectorAll<HTMLButtonElement>('button[aria-current], li button'),
  ].filter((b) => b.textContent?.includes('Texto') || b.textContent?.includes('Tarea'));
  expect(botones.length).toBe(2);
  // Lo primero del botón es el hueco del glifo (14 px): vacío en la nota de texto, con
  // el glifo de tarea en la otra. Detrás, en las dos, el bloque del título.
  for (const b of botones) {
    const primero = b.firstElementChild!;
    expect(primero.getAttribute('data-hueco-glifo')).toBe('');
    expect(primero.classList.contains('w-3.5')).toBe(true);
  }
});
