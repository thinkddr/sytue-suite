/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se decide en la pantalla entera: el orden y los favoritos de cada cuaderno, la
 * cuenta del filtro, el modo concentración, juntar y dividir en un solo paso del historial,
 * lo que se crea desde «Ir a», las búsquedas recientes y deshacer lo que se quita.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
if (typeof document === 'undefined') GlobalRegistrator.register();
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { boton, delMenu, limpiar, montar, nb, nota, texto, until } from './pantalla-de-prueba.js';

beforeEach(() => localStorage.clear());
afterEach(limpiar);

const pausa = (ms = 40) => new Promise((r) => setTimeout(r, ms));
const DOS = () => ({
  cuadernos: [nb('nb', 'Home'), nb('nb2', 'Work')],
  notas: [
    nota('a', 'Alpha', { position: 0 }),
    nota('b', 'Beta', { position: 1 }),
    nota('w', 'Budget', { notebook_id: 'nb2' }),
  ],
});
/** Lo recordado en este aparato, de cada persona: `sytue.notes.<persona>.<qué>`. */
const recordado = (que: string): string | null => {
  const clave = Object.keys(localStorage).find(
    (k) => k.startsWith('sytue.notes.') && k.endsWith(`.${que}`),
  );
  return clave ? localStorage.getItem(clave) : null;
};
const orden = () =>
  [...document.querySelectorAll<HTMLElement>('[data-note-id]')].map((e) => e.dataset['noteId']);
const irACuaderno = (id: string) =>
  document.querySelector<HTMLElement>(`[data-notebook-id="${id}"]`)!.click();
const tecla = (key: string, o: KeyboardEventInit = {}, donde: Element = document.body) =>
  donde.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true, ...o }));
function escribir(campo: HTMLInputElement, valor: string): void {
  campo.value = valor;
  campo.dispatchEvent(new Event('input', { bubbles: true }));
}

test('el orden es de cada cuaderno y se recuerda; el de uno no toca al otro', async () => {
  const m = DOS();
  m.notas[0] = nota('a', 'Zulu', { position: 0 });
  montar(m);
  await until(() => orden().length === 2);
  expect(orden()).toEqual(['a', 'b']);
  (await delMenu('By title')).click();
  await until(() => orden()[0] === 'b', 'por título');
  expect(JSON.parse(recordado('ordenes')!)).toEqual({ nb: 'title' });
  irACuaderno('nb2');
  await until(() => orden()[0] === 'w');
  expect((await delMenu('Own order')).querySelector('svg')).not.toBeNull();
});

test('un favorito se guarda con su id, sin título, y sale en su sección', async () => {
  montar(DOS());
  await until(() => orden().length === 2);
  (await delMenu('Add to favourites')).click();
  await until(() => texto().includes('Favourites'));
  const guardado = recordado('favoritos')!;
  expect(JSON.parse(guardado)).toEqual(['nb']);
  expect(guardado).not.toContain('Home');
  (await delMenu('Remove from favourites')).click();
  await until(() => !texto().includes('Favourites'));
});

test('el filtro dice cuántas se ven de cuántas, y Escape lo quita y devuelve el foco', async () => {
  montar(DOS());
  await until(() => orden().length === 2);
  const lupa = document.querySelector<HTMLButtonElement>(
    'button[aria-label="Filter notes in this notebook"]',
  )!;
  lupa.click();
  const campo = () =>
    document.querySelector<HTMLInputElement>('input[aria-label="Filter notes in this notebook"]');
  await until(() => Boolean(campo()));
  escribir(campo()!, 'alp');
  await until(() => texto().includes('Showing 1 of 2'));
  tecla('Escape', {}, campo()!);
  await until(() => !campo() && orden().length === 2);
  expect(document.activeElement).toBe(lupa);
});

test('concentración: Ctrl+Mayús+F entra, Escape sale, y el foco no se pierde', async () => {
  montar(DOS());
  await until(() => orden().length === 2);
  await pausa();
  const dentro = () => Boolean(document.querySelector('.notes-concentrado'));
  tecla('F', { ctrlKey: true, shiftKey: true });
  await until(dentro);
  await until(() => document.activeElement?.hasAttribute('data-notes-salir') ?? false, 'foco');
  tecla('Escape');
  await until(() => !dentro());
  await until(() => document.activeElement?.hasAttribute('data-notes-mas') ?? false, 'foco');
  // En la búsqueda no hay nota en la que concentrarse.
  [...document.querySelectorAll<HTMLElement>('button, a')]
    .find((e) => e.textContent?.trim() === 'Tasks')!
    .click();
  await until(() => !orden().length);
  tecla('F', { ctrlKey: true, shiftKey: true });
  await pausa();
  expect(dentro()).toBe(false);
});

test('juntar deja una nota con todo, y «Undo» lo devuelve en un solo paso', async () => {
  const m = DOS();
  const llamadas = montar(m);
  await until(() => orden().length === 2);
  (await delMenu('Select notes')).click();
  await until(() => Boolean(document.querySelector('.notes-page input[type=checkbox]')));
  document.querySelector<HTMLInputElement>('.notes-page input[type=checkbox]')!.click();
  await until(() => boton('Merge into one note')?.getAttribute('aria-disabled') === 'false');
  boton('Merge into one note')!.click();
  await until(() => document.body.textContent!.includes('Notes merged into “Alpha”'));
  const enCasa = () => m.notas.filter((n) => n.notebook_id === 'nb');
  expect(enCasa()).toHaveLength(1);
  expect(enCasa()[0]!.content).toContain('about Alpha');
  expect(enCasa()[0]!.content).toContain('about Beta');
  boton('Undo')!.click();
  await until(() => enCasa().length === 2, 'las dos otra vez');
  expect(enCasa().find((n) => n.id === 'a')!.content).toBe('<p>about Alpha</p>');
  expect(llamadas.filter((l) => l.path.endsWith('/restore')).map((l) => l.path)).toContain(
    '/api/notes/b/restore',
  );
});

test('«Ir a» crea la nota con lo escrito en el cuaderno abierto', async () => {
  const m = DOS();
  const llamadas = montar(m);
  await until(() => orden().length === 2);
  await pausa();
  tecla('p', { ctrlKey: true });
  await until(() => Boolean(document.querySelector('#notes-ir-a')));
  await pausa(80);
  const campo = document.querySelector<HTMLInputElement>('#notes-ir-a')!;
  escribir(campo, 'Groceries');
  await until(() => Boolean(document.querySelector('#notes-ir-a-crear')));
  await until(() => campo.getAttribute('aria-activedescendant') === 'notes-ir-a-crear');
  tecla('Enter', {}, campo);
  await until(() => m.notas.length === 4);
  expect(
    llamadas.find((l) => l.method === 'POST' && l.path.includes('/nb/notes'))!.body,
  ).toMatchObject({ kind: 'text', title: 'Groceries' });
  await until(() => !document.querySelector('#notes-ir-a'));
});

test('dejar de fijar desde «Pinned» guarda la nota entera, y se deshace', async () => {
  const m = DOS();
  m.notas[2] = nota('w', 'Budget', { notebook_id: 'nb2', pinned: true, content: '<p>rent</p>' });
  const llamadas = montar(m);
  await until(() => orden().length === 2);
  [...document.querySelectorAll<HTMLElement>('button, a')]
    .find((e) => e.textContent?.trim() === 'Pinned')!
    .click();
  await until(() => Boolean(document.querySelector('[data-desfijar]')));
  document.querySelector<HTMLButtonElement>('[data-desfijar]')!.click();
  await until(() => document.body.textContent!.includes('The note is no longer pinned'));
  // El resultado de «Pinned» es un resumen: mandarlo borraría el texto.
  expect(llamadas.find((l) => l.path === '/api/notes/w')!.body).toMatchObject({
    title: 'Budget',
    content: '<p>rent</p>',
    pinned: false,
  });
  expect(document.querySelector('[data-desfijar]')).toBeNull();
  boton('Undo')!.click();
  await until(() => m.notas.find((n) => n.id === 'w')!.pinned);
  await until(() => Boolean(document.querySelector('[data-desfijar]')), 'la fila vuelve');
});

test('una búsqueda se recuerda si encontró algo, y solo entonces', async () => {
  montar(DOS());
  await until(() => orden().length === 2);
  [...document.querySelectorAll<HTMLElement>('button, a')]
    .find((e) => e.textContent?.trim() === 'Search notes')!
    .click();
  const campo = () => document.querySelector<HTMLInputElement>('#notes-buscar');
  await until(() => Boolean(campo()));
  const buscar = async (q: string) => {
    escribir(campo()!, q);
    await pausa();
    campo()!
      .closest('form')!
      .dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    await pausa(120);
  };
  await buscar('nothing here');
  await buscar('budget');
  await until(() => recordado('busquedas') !== null);
  expect(JSON.parse(recordado('busquedas')!)).toEqual(['budget']);
});

test('quitar un archivo de la nota se puede deshacer', async () => {
  const m = DOS();
  const adjunto = {
    id: 'f1',
    name: 'plan.pdf',
    mime: 'application/pdf',
    size: 3,
    url: 'data:application/pdf;base64,AAAA',
  };
  m.notas[0] = nota('a', 'Alpha', { data: { attachments: [adjunto], ancho: 'completo' } });
  montar(m);
  await until(() => texto().includes('plan.pdf'));
  document.querySelector<HTMLButtonElement>('button[aria-label="Delete file"]')!.click();
  await until(() => document.body.textContent!.includes('File deleted: plan.pdf'));
  expect(m.notas[0]!.data).toMatchObject({ ancho: 'completo', attachments: [] });
  boton('Undo')!.click();
  await until(
    () => ((m.notas[0]!.data as { attachments: unknown[] }).attachments ?? []).length === 1,
  );
});

test('desde «What links here» se llega a la nota sin recargar, y el panel se cierra', async () => {
  const m = DOS();
  m.notas[2] = nota('w', 'Budget', { notebook_id: 'nb2', content: '<p>see alpha</p>' });
  m.notas[1] = nota('b', 'Beta', { content: '<p>see alpha</p>' });
  montar(m);
  await until(() => orden().length === 2);
  const fila = document.querySelector<HTMLElement>('[data-note-id="a"]')!;
  (await delMenu('What links here', fila)).click();
  const enlace = () =>
    document.querySelector<HTMLAnchorElement>('[role="dialog"] a[href*="note=b"]');
  await until(() => Boolean(enlace()));
  const clic = new MouseEvent('click', { bubbles: true, cancelable: true, button: 0 });
  enlace()!.dispatchEvent(clic);
  expect(clic.defaultPrevented).toBe(true);
  await until(() => !document.querySelector('[role="dialog"]'));
});
