/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La vista «Tareas»: filtrar por lo escrito, los días atrasados marcados con «Hoy» para
 * traerlos, y el punto del color de cada cuaderno (también en Fijadas y la búsqueda).
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import type { NoteHit } from '@sytue/api-clients';
import type { Task, TaskState } from '../client/notesApi.js';
import { desplazarDia, diaLocal } from '../client/diario.js';
import { ListaDeHits } from './Archivo.js';
import { PanelTareas } from './Tareas.js';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = ((k: string) => k) as never;
const nada = (): void => undefined;
const HOY = diaLocal();
const AYER = desplazarDia(HOY, -1);

// Cada prueba desmonta lo que pintó: el documento es el mismo para todos los ficheros del
// proceso, y unas filas olvidadas aquí las contaba VersionesNota.test.tsx (ci-frontend de
// v4.0.24: 14 botones con aria-pressed donde esperaba 2).
const raices: HTMLElement[] = [];
afterEach(() => {
  for (const r of raices.splice(0)) {
    render(null, r);
    r.remove();
  }
});

const tarea = (id: string, extra: Partial<Task>): Task =>
  ({
    id,
    notebook_id: 'c1',
    kind: 'todo',
    title: id,
    checked: false,
    notebook: 'Mudanza',
    ...extra,
  }) as Task;

const TAREAS = [
  tarea('Llamar a la gestoría', { daily_date: AYER, notebook_id: 'dia-ayer' }),
  tarea('Reservar la furgoneta', { daily_date: HOY, notebook_id: 'dia-hoy' }),
  tarea('Comprar cinta', { notebook: 'Reunión de equipo', notebook_id: 'c2' }),
];

function pintar(
  estado: TaskState,
  tareas: Task[],
  extra: { onHoy?: (x: Task) => void; onManana?: (x: Task) => void } = {},
) {
  const raiz = document.createElement('div');
  raices.push(raiz);
  document.body.append(raiz);
  render(
    <PanelTareas
      t={t}
      locale="es"
      estado={estado}
      tareas={tareas}
      onEstado={nada}
      onAbrir={nada}
      onCambio={nada}
      onPosponer={nada}
      onManana={extra.onManana ?? nada}
      onHoy={extra.onHoy ?? nada}
      colorDe={(id) => ({ c1: '#86198f', c2: '#0e7490' })[id]}
    />,
    raiz,
  );
  return raiz;
}

const titulos = (raiz: HTMLElement) =>
  [...raiz.querySelectorAll('li button.flex-1')].map((b) => b.textContent);

// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): mejora de funciones. «Tareas» junta las de todos los
// cuadernos y no había forma de buscar una; ahora se filtran por título o por sitio, sin
// acentos ni mayúsculas, y sin coincidencias se dice y se ofrece quitar el filtro.
test('el filtro deja las tareas cuyo título o sitio coincide', async () => {
  const raiz = pintar('open', TAREAS);
  const campo = raiz.querySelector<HTMLInputElement>('input[aria-label="tasks.filter"]');
  expect(campo).not.toBeNull();
  const escribir = async (s: string) => {
    await act(() => {
      campo!.value = s;
      campo!.dispatchEvent(new Event('input', { bubbles: true }));
    });
  };
  await escribir('FURGONETA');
  expect(titulos(raiz)).toEqual(['Reservar la furgoneta']);
  // El sitio también cuenta, y sin tildes: «reunion» encuentra «Reunión de equipo».
  await escribir('reunion');
  expect(titulos(raiz)).toEqual(['Comprar cinta']);
  await escribir('nada de esto');
  expect(titulos(raiz)).toEqual([]);
  expect(raiz.querySelector('h3')?.textContent).toBe('tasks.noMatches');
  const quitar = [...raiz.querySelectorAll('button')].find((b) => b.textContent === 'filter.clear');
  await act(() => quitar!.click());
  expect(titulos(raiz)).toHaveLength(3);
});

// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): mejora visual. Una tarea pendiente de un día que ya pasó
// salía igual que la de hoy; ahora su día lleva «Atrasadas» en tinta de aviso. Solo en
// las pendientes: una hecha ayer no está atrasada.
test('los días que ya pasaron se marcan atrasados, solo en las pendientes', () => {
  const marcadas = (raiz: HTMLElement) =>
    [...raiz.querySelectorAll('section')]
      .filter((s) => s.querySelector('.notes-overdue')?.textContent === 'tasks.overdue')
      .map((s) => s.querySelector('li button.flex-1')?.textContent);
  expect(marcadas(pintar('open', TAREAS))).toEqual(['Llamar a la gestoría']);
  expect(
    marcadas(
      pintar(
        'done',
        TAREAS.map((x) => ({ ...x, checked: true })),
      ),
    ),
  ).toEqual([]);
});

// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): mejora de funciones. Una tarea atrasada solo ofrecía
// «Mañana», que la deja otro día más atrás de lo que toca; ahora ofrece «Hoy» y la trae
// al diario de hoy. Las de hoy y las de un cuaderno siguen con «Mañana».
test('una tarea atrasada ofrece «Hoy» en vez de «Mañana»', () => {
  const hoy: string[] = [];
  const manana: string[] = [];
  const raiz = pintar('open', TAREAS, {
    onHoy: (x) => hoy.push(x.id),
    onManana: (x) => manana.push(x.id),
  });
  for (const li of raiz.querySelectorAll('li')) {
    const boton = li.querySelector<HTMLButtonElement>(
      'button[aria-label="task.toToday"], .notes-row-actions > button',
    );
    boton?.click();
  }
  expect(hoy).toEqual(['Llamar a la gestoría']);
  expect(manana).toEqual(['Reservar la furgoneta', 'Comprar cinta']);
  const traer = raiz.querySelector('button[aria-label="task.toToday"]');
  expect([traer?.textContent, traer?.getAttribute('title')]).toEqual([
    'daily.today',
    'task.toToday',
  ]);
});

// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): mejora visual. En Tareas, Fijadas y la búsqueda el
// cuaderno era solo un nombre gris; ahora lleva el punto de su color, el mismo del
// lateral, y de un vistazo se ve de dónde es cada cosa. Sin color conocido, sin punto.
test('cada sitio lleva el punto del color de su cuaderno', () => {
  const raiz = pintar('open', TAREAS);
  const puntos = [...raiz.querySelectorAll('section')].map(
    (s) => (s.querySelector('h3 .notes-group-dot') as HTMLElement | null)?.style.background ?? null,
  );
  // Los diarios de ayer y de hoy no están en la lista de colores: sin punto.
  expect(puntos.map((p) => p && p.replace(/\s/g, ''))).toEqual([null, null, '#0e7490']);

  const hits = [
    { id: 'n1', notebook_id: 'c1', notebook: 'Mudanza', title: 'Presupuesto', snippet: '' },
    { id: 'n2', notebook_id: 'x', notebook: 'Otro', title: 'Suelta', snippet: '' },
  ] as NoteHit[];
  const lista = document.createElement('div');
  raices.push(lista);
  render(
    <ListaDeHits hits={hits} colorDe={(id) => (id === 'c1' ? '#86198f' : undefined)} />,
    lista,
  );
  const enFila = [...lista.querySelectorAll('li')].map(
    (li) => (li.querySelector('.notes-group-dot') as HTMLElement | null)?.style.background ?? null,
  );
  expect(enFila.map((p) => p && p.replace(/\s/g, ''))).toEqual(['#86198f', null]);
});
