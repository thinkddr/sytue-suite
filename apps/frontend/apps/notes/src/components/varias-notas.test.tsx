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
import type { Reminder, Tag } from '@sytue/api-clients';
import {
  boton,
  delMenu,
  limpiar,
  menuitem,
  montar,
  nb,
  nota,
  texto,
  until,
} from './pantalla-de-prueba.js';

beforeEach(() => localStorage.clear());
afterEach(limpiar);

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
