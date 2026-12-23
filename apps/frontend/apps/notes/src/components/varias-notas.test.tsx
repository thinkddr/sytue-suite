/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La pantalla entera con un servidor falso: la nota protegida no cambia por ninguna vía,
 * elegir varias y moverlas o eliminarlas de una vez, el tablero por etiqueta, los
 * recordatorios de todas las notas, la tarea nueva desde «Tareas», las menciones sin
 * enlazar, las plantillas propias, y atrás/adelante.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
if (typeof document === 'undefined') GlobalRegistrator.register();
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import type { SytueUser } from '@sytue/auth';
import type { Note, Notebook, Reminder, Tag } from '@sytue/api-clients';
import { NotesApp } from './NotesApp.js';

const savedFetch = globalThis.fetch;
const browser = window as unknown as { happyDOM: { setURL: (url: string) => void } };
const originalURL = window.location.href;
let host: HTMLElement | undefined;
beforeEach(() => localStorage.clear());
afterEach(() => {
  if (host) {
    render(null, host);
    host.remove();
    host = undefined;
  }
  globalThis.fetch = savedFetch;
  browser.happyDOM.setURL(originalURL);
  localStorage.clear();
});

async function until(check: () => boolean, que = '') {
  for (let i = 0; i < 300; i++) {
    if (check()) return;
    await new Promise((r) => setTimeout(r, 10));
  }
  throw new Error(`UI did not reach expected state: ${que}`);
}

const nb = (id: string, title: string, extra: Partial<Notebook> = {}): Notebook =>
  ({
    id,
    owner_sub: 'owner',
    title,
    color: '',
    layout: 'list',
    visibility: 'personal',
    indexable: false,
    encrypted: false,
    position: 0,
    note_count: 1,
    created_at: '2026-10-20T12:00:00Z',
    updated_at: '2026-10-20T12:00:00Z',
    ...extra,
  }) as Notebook;
const nota = (id: string, title: string, extra: Partial<Note> = {}): Note =>
  ({
    id,
    notebook_id: 'nb',
    owner_sub: 'owner',
    kind: 'text',
    title,
    content: `<p>about ${title}</p>`,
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
    ...extra,
  }) as Note;

interface Mundo {
  cuadernos: Notebook[];
  notas: Note[];
  tags?: Tag[];
  recordatorios?: Reminder[];
}
type Llamada = { method: string; path: string; body?: Record<string, unknown> };

/** Un servicio que se acuerda de lo que le mandan: lo justo para que volver a leer cuadre. */
function montar(m: Mundo, notaInicial?: string, query = ''): Llamada[] {
  const llamadas: Llamada[] = [];
  browser.happyDOM.setURL(`https://notes.invalid/notes${query}`);
  globalThis.fetch = (async (input, init) => {
    const path = String(input).replace(/^.*?\/api\//, '/api/');
    const method = init?.method ?? 'GET';
    const body = (typeof init?.body === 'string' ? JSON.parse(init.body) : undefined) as
      Record<string, unknown> | undefined;
    llamadas.push({ method, path, ...(body ? { body } : {}) });
    let r: RegExpMatchArray | null;
    if ((r = path.match(/\/api\/notebooks\/([^/?]+)\/notes/))) {
      if (method === 'GET')
        return Response.json({ notes: m.notas.filter((n) => n.notebook_id === r![1]) });
      const nueva = nota(`nueva${m.notas.length}`, '', { ...(body as object), notebook_id: r[1]! });
      m.notas.push(nueva);
      return Response.json(nueva);
    }
    if ((r = path.match(/\/api\/notes\/([^/?]+)\/state$/)) && body) {
      const tag = m.tags!.find((x) => x.id === body['tag_id'])!;
      const st = tag.states.find((x) => x.id === body['state_id']);
      m.notas = m.notas.map((n) =>
        n.id === r![1]
          ? {
              ...n,
              states: st
                ? [
                    {
                      tag_id: tag.id,
                      tag_name: tag.name,
                      state_id: st.id!,
                      name: st.name,
                      color: '',
                    },
                  ]
                : [],
            }
          : n,
      );
      return new Response(null, { status: 204 });
    }
    if ((r = path.match(/\/api\/notes\/([^/?]+)\/move/)) && body) {
      m.notas = m.notas.map((n) =>
        n.id === r![1] && body['notebook_id']
          ? { ...n, notebook_id: String(body['notebook_id']) }
          : n,
      );
      return new Response(null, { status: 204 });
    }
    if ((r = path.match(/\/api\/notes\/([^/?]+)$/))) {
      const antes = m.notas.find((n) => n.id === r![1]);
      if (method === 'DELETE') {
        m.notas = m.notas.filter((n) => n.id !== r![1]);
        return new Response(null, { status: 204 });
      }
      if (antes && body) {
        const despues = { ...antes, ...body } as Note;
        m.notas = m.notas.map((n) => (n.id === antes.id ? despues : n));
        return Response.json(despues);
      }
    }
    if (path.includes('/api/notebooks')) return Response.json({ notebooks: m.cuadernos });
    if (path.includes('/api/tags')) return Response.json({ tags: m.tags ?? [] });
    if (path.includes('/api/reminders')) return Response.json({ reminders: m.recordatorios ?? [] });
    if (path.includes('/api/tasks')) return Response.json({ tasks: [] });
    if (method !== 'GET') return new Response(null, { status: 204 });
    return Response.json({ notifications: [], unread: 0, accessToken: '', access_token: '' });
  }) as typeof fetch;
  host = document.createElement('div');
  document.body.append(host);
  render(
    <NotesApp
      user={
        {
          id: 'owner',
          tenant: 'test',
          email: 'o@example.invalid',
          name: 'O',
          roles: [],
        } as unknown as SytueUser
      }
      hubBaseUrl="https://hub.invalid"
      publicBase="https://notes.invalid/notes"
      locale="en"
      notebookInicial="nb"
      notaInicial={notaInicial}
    />,
    host,
  );
  return llamadas;
}

const texto = () => host?.textContent ?? '';
const menuitem = (t: string) =>
  [...document.querySelectorAll<HTMLButtonElement>('[role="menuitem"]')].find(
    (e) => e.textContent?.trim() === t,
  );
const boton = (t: string, raiz: ParentNode = document) =>
  [...raiz.querySelectorAll<HTMLButtonElement>('button')].find((b) => b.textContent?.trim() === t);
/** Abre cada «More actions» hasta dar con el que tiene `item`, y lo pulsa. */
async function delMenu(item: string, raiz: ParentNode = document) {
  for (const b of raiz.querySelectorAll<HTMLButtonElement>(
    'button[aria-label^="More actions"], button[aria-label^="Notebook actions"]',
  )) {
    b.click();
    await new Promise((r) => setTimeout(r, 15));
    const e = menuitem(item);
    if (e) return e;
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
    await new Promise((r) => setTimeout(r, 15));
  }
  throw new Error(`no hay «${item}» en ningún menú`);
}
const UNO = () => ({
  cuadernos: [nb('nb', 'Home'), nb('nb2', 'Work')],
  notas: [nota('a', 'Alpha'), nota('b', 'Beta', { data: { bloqueada: true } }), nota('c', 'Gamma')],
});

test('proteger escribe la marca en `data`, y la protegida no se elimina ni se renombra', async () => {
  const m = UNO();
  m.notas = [nota('a', 'Alpha', { data: { ancho: 'completo' } })];
  const llamadas = montar(m);
  await until(() => texto().includes('Alpha'));
  (await delMenu('Protect from changes')).click();
  await until(() => llamadas.some((l) => l.method === 'PUT' && l.path === '/api/notes/a'));
  // Con lo que ya hubiera en `data`, que es de otras funciones.
  expect(m.notas[0]!.data).toMatchObject({ ancho: 'completo', bloqueada: true });
  await until(() => Boolean(document.querySelector('[aria-label="Protected"]')), 'candado');
  const borrar = await delMenu('Delete note');
  expect(borrar.disabled || borrar.getAttribute('aria-disabled') === 'true').toBe(true);
  expect(menuitem('Remove protection')).toBeDefined();
});

test('una protegida tampoco se renombra desde el árbol, y se dice por qué', async () => {
  const m = UNO();
  m.cuadernos = [nb('nb', 'Home', { layout: 'tree' })];
  const llamadas = montar(m);
  const renombrar = async (de: string, a: string) => {
    const rotulo = () =>
      [...document.querySelectorAll('[data-hueco-glifo]')]
        .map((x) => x.closest('button')!)
        .find((b) => b.textContent?.trim().startsWith(de));
    await until(() => Boolean(rotulo()), de);
    rotulo()!.dispatchEvent(new MouseEvent('dblclick', { bubbles: true }));
    const campo = () => document.querySelector<HTMLInputElement>('input[aria-label="Rename"]');
    await until(() => Boolean(campo()), 'campo');
    campo()!.value = a;
    campo()!.dispatchEvent(new Event('input', { bubbles: true }));
    campo()!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }));
  };
  await renombrar('Beta', 'Otra');
  await until(() => document.body.textContent!.includes('This note is protected'));
  await renombrar('Gamma', 'Delta');
  await until(() => m.notas[2]!.title === 'Delta');
  expect(m.notas[1]!.title).toBe('Beta');
  expect(llamadas.some((l) => l.method === 'PUT' && l.path === '/api/notes/b')).toBe(false);
});

test('elegir varias y eliminarlas salta las protegidas, y «Undo» las devuelve', async () => {
  const llamadas = montar(UNO());
  await until(() => texto().includes('Gamma'));
  (await delMenu('Select notes')).click();
  await until(() => Boolean(document.querySelector('[aria-label="Select notes"]')));
  const casilla = document.querySelectorAll<HTMLInputElement>('.notes-page input[type=checkbox]');
  casilla[0]!.click(); // Select all
  await until(() => document.body.textContent!.includes('3 selected'));
  boton('Delete')!.click();
  await until(() => document.body.textContent!.includes('2 notes moved to trash'));
  expect(document.body.textContent).toContain('1 protected note was not deleted');
  const borradas = llamadas.filter((l) => l.method === 'DELETE').map((l) => l.path);
  expect(borradas).toEqual(['/api/notes/a', '/api/notes/c']);
  boton('Undo')!.click();
  await until(() => llamadas.filter((l) => l.path.endsWith('/restore')).length === 2);
});

test('mover varias: lo agrupado va con su nota y no por su cuenta', async () => {
  const m = UNO();
  m.notas = [nota('a', 'Alpha'), nota('b', 'Beta', { group_id: 'a' }), nota('c', 'Gamma')];
  const llamadas = montar(m);
  await until(() => texto().includes('Gamma'));
  (await delMenu('Select notes')).click();
  await until(() => Boolean(document.querySelector('.notes-page input[type=checkbox]')));
  document.querySelector<HTMLInputElement>('.notes-page input[type=checkbox]')!.click();
  await until(() => Boolean(boton('Move to another notebook…')));
  boton('Move to another notebook…')!.click();
  await until(() => Boolean(document.querySelector('[role="dialog"]')));
  [...document.querySelectorAll<HTMLButtonElement>('[role="dialog"] button')]
    .find((b) => b.textContent?.includes('Work'))!
    .click();
  await until(() => document.body.textContent!.includes('2 notes moved to “Work”'));
  expect(llamadas.filter((l) => l.path.endsWith('/move')).map((l) => l.path)).toEqual([
    '/api/notes/a/move',
    '/api/notes/c/move',
  ]);
});

const FASE: Tag = {
  id: 't',
  name: 'Phase',
  position: 0,
  states: [
    { id: 'todo', name: 'To do', position: 0 },
    { id: 'done', name: 'Finished', position: 1 },
  ],
} as unknown as Tag;

test('el tablero: una columna por estado, y mover una nota le pone el suyo', async () => {
  const m = { ...UNO(), tags: [FASE] };
  const llamadas = montar(m);
  await until(() => texto().includes('Gamma'));
  (await delMenu('View as board')).click();
  await until(() => document.querySelectorAll('[data-notes-column]').length === 3);
  const columna = (id: string) =>
    document.querySelector<HTMLElement>(`[data-notes-column="${id}"]`)!;
  expect(columna('').querySelectorAll('li').length).toBe(3);
  document.querySelector<HTMLButtonElement>('button[aria-label="More actions: Alpha"]')!.click();
  await until(() => Boolean(menuitem('Move to “Finished”')));
  menuitem('Move to “Finished”')!.click();
  await until(() => columna('done').textContent!.includes('Alpha'));
  await until(() => llamadas.some((l) => l.path.endsWith('/state')));
  // Se recuerda en este aparato: al volver, el cuaderno sigue siendo un tablero.
  expect(JSON.stringify({ ...localStorage })).toContain('tableros');
  boton('Close board')!.click();
  await until(() => !document.querySelector('[data-notes-column]'));
});

test('«Reminders» agrupa por cuándo y dice de qué nota es cada uno', async () => {
  const r = (note_id: string, due_at: string, notebook_id = 'nb'): Reminder =>
    ({ note_id, notebook_id, due_at, all_day: false, tzid: 'UTC' }) as unknown as Reminder;
  montar({
    ...UNO(),
    recordatorios: [
      r('a', new Date(Date.now() + 40 * 86400e3).toISOString()),
      r('c', '2020-01-01T10:00:00Z'),
    ],
  });
  await until(() => texto().includes('Gamma'));
  [...document.querySelectorAll<HTMLElement>('button, a')]
    .find((e) => e.textContent?.trim() === 'Reminders')!
    .click();
  await until(() => Boolean(document.querySelector('section[aria-label="Overdue"]')));
  expect(document.querySelector('section[aria-label="Overdue"]')!.textContent).toContain('Gamma');
  expect(document.querySelector('section[aria-label="Upcoming"]')!.textContent).toContain('Alpha');
  const fila = document.querySelector<HTMLAnchorElement>('section[aria-label="Overdue"] a')!;
  const clic = new MouseEvent('click', { bubbles: true, cancelable: true, button: 0 });
  fila.dispatchEvent(clic);
  expect(clic.defaultPrevented).toBe(true);
  await until(() => !document.querySelector('section[aria-label="Overdue"]'));
});

test('«New task» desde «Tasks» la crea en el cuaderno elegido', async () => {
  const llamadas = montar(UNO());
  await until(() => texto().includes('Gamma'));
  [...document.querySelectorAll<HTMLElement>('button, a')]
    .find((e) => e.textContent?.trim() === 'Tasks')!
    .click();
  await until(() => Boolean(boton('New task')));
  boton('New task')!.click();
  await until(() => Boolean(document.querySelector('#notes-nueva-tarea-titulo')));
  const crear = boton('Add', document.querySelector('[role="dialog"]')!)!;
  expect(crear.disabled).toBe(true);
  const campo = document.querySelector<HTMLInputElement>('#notes-nueva-tarea-titulo')!;
  campo.value = 'Call the bank';
  campo.dispatchEvent(new InputEvent('input', { bubbles: true }));
  const donde = document.querySelector<HTMLSelectElement>('#notes-nueva-tarea-donde')!;
  donde.value = 'nb2';
  donde.dispatchEvent(new Event('change', { bubbles: true }));
  await until(() => !document.querySelector('#notes-nueva-tarea-dia') && !crear.disabled);
  crear.click();
  await until(() => document.body.textContent!.includes('Task added to “Work”'));
  const post = llamadas.find((l) => l.method === 'POST' && l.path.includes('/nb2/notes'));
  expect(post?.body).toMatchObject({ kind: 'todo', title: 'Call the bank' });
});

test('una mención sin enlazar se vuelve enlace desde «What links here»', async () => {
  const m = UNO();
  m.notas = [nota('a', 'Alpha'), nota('c', 'Gamma', { content: '<p>see alpha soon</p>' })];
  montar(m);
  await until(() => texto().includes('Gamma'));
  const fila = document.querySelector<HTMLElement>('[data-note-id="a"]')!;
  (await delMenu('What links here', fila)).click();
  await until(() => Boolean(boton('Link')), 'menciones');
  boton('Link')!.click();
  await until(() => m.notas[1]!.content!.includes('<a '));
  expect(m.notas[1]!.content).toContain('note=a');
  await until(() => !boton('Link'), 'enlazada');
});

test('atrás vuelve al cuaderno de antes, y «Go to» ofrece lo último abierto', async () => {
  const m = UNO();
  m.notas.push(nota('w', 'Budget', { notebook_id: 'nb2' }));
  montar(m);
  await until(() => texto().includes('Gamma'));
  document.querySelector<HTMLElement>('[data-notebook-id="nb2"]')!.click();
  await until(() => texto().includes('Budget'));
  await new Promise((r) => setTimeout(r, 30));
  document.body.dispatchEvent(
    new KeyboardEvent('keydown', {
      key: 'ArrowLeft',
      altKey: true,
      shiftKey: true,
      bubbles: true,
      cancelable: true,
    }),
  );
  await until(() => texto().includes('Gamma'), 'atrás');
  document.body.dispatchEvent(
    new KeyboardEvent('keydown', { key: 'p', ctrlKey: true, bubbles: true, cancelable: true }),
  );
  await until(() => document.body.textContent!.includes('Recent'));
  // El de ahora no se ofrece; el que se acaba de dejar, el primero.
  const primera = document.querySelector('[role="dialog"] [role="option"]');
  expect(primera?.textContent).toContain('Work');
});

test('una nota guardada como plantilla se ofrece en otro cuaderno y crea una copia limpia', async () => {
  const m = UNO();
  m.notas = [
    nota('a', 'Weekly', { data: { plantilla: true, bloqueada: true } }),
    nota('w', 'Budget', { notebook_id: 'nb2' }),
  ];
  montar(m);
  await until(() => texto().includes('Weekly'));
  document.querySelector<HTMLElement>('[data-notebook-id="nb2"]')!.click();
  await until(() => texto().includes('Budget') && !boton('Weekly'));
  document.querySelector<HTMLElement>('button[aria-label="Templates"]')?.click();
  await until(() => Boolean(menuitem('Weekly')), 'plantilla en el menú');
  menuitem('Weekly')!.click();
  await until(() => m.notas.length === 3);
  expect(m.notas[2]).toMatchObject({
    notebook_id: 'nb2',
    title: 'Weekly',
    content: '<p>about Weekly</p>',
  });
  expect(m.notas[2]!.data).not.toHaveProperty('plantilla');
  expect(m.notas[2]!.data).not.toHaveProperty('bloqueada');
});

// Aquí una nota nace escrita: si el enlace la creara, bastaría con pulsarlo.
test('«Nueva nota» desde Sytue One pregunta antes, y sin el sí no crea nada', async () => {
  const m = UNO();
  const llamadas = montar(m, undefined, '?action=create');
  const creadas = () => llamadas.filter((l) => l.method === 'POST' && l.path.includes('/notes'));
  await until(() => Boolean(document.querySelector('[role="alertdialog"], [role="dialog"]')));
  expect(window.location.search).toBe('');
  expect(creadas()).toEqual([]);
  boton('Add')!.click();
  await until(() => creadas().length === 1);
});
