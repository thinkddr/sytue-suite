/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El panel de comentarios: cada hilo con todo lo que se ha dicho en él.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { useState } from 'preact/hooks';
import { act } from 'preact/test-utils';
import { docsT } from '../i18n';
import type { AnotacionLeida, Contenido } from './api';
import { FuenteContext, fuenteDelServidor } from './fuente';
import { COMO_VIENEN } from './OrdenDeComentarios';
import { Comentarios } from './Paneles';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
const nota = (texto: string, mas: Partial<AnotacionLeida> = {}): AnotacionLeida => ({
  pagina: 0,
  tipo: 'Text',
  rect: [0, 0, 9, 9],
  autor: 'Ana',
  texto,
  ...mas,
});
let host: HTMLElement;
let autor: string;
let elegidos: [number, boolean | undefined][];
let pedidos: Record<string, unknown>[];

type Suyo = Omit<Parameters<typeof Comentarios>[0], 'vista'>;
const ConSuVista = (suyo: Suyo) => <Comentarios {...suyo} vista={useState(COMO_VIENEN)} />;

const pintar = (...anotaciones: AnotacionLeida[]) =>
  act(() =>
    render(
      <FuenteContext.Provider value={fuenteDelServidor('/a.pdf')}>
        <ConSuVista
          contenido={{ anotaciones } as unknown as Contenido}
          path="/a.pdf"
          clave=""
          autor={autor}
          onIrA={() => undefined}
          onElegir={(...x) => elegidos.push(x as [number, boolean | undefined])}
          onAplicar={(que) => {
            pedidos.push(que as Record<string, unknown>);
            return guardado;
          }}
          t={t}
          trabajando={trabajando}
        />
      </FuenteContext.Provider>,
      host,
    ),
  );
/** Lo que se lee en cada ficha: quién y qué. */
const fichas = (): string[][] =>
  [...host.querySelectorAll('li')].map((li) =>
    [...li.querySelectorAll('p')].map((p) => p.textContent!),
  );

let guardado: Promise<boolean>;
let trabajando = false;
beforeEach(() => {
  guardado = Promise.resolve(true);
  trabajando = false;
  autor = 'Ana';
  document.documentElement.lang = 'es';
  host = document.createElement('div');
  document.body.appendChild(host);
  elegidos = [];
  pedidos = [];
});
afterEach(() => {
  act(() => render(null, host));
  host.remove();
  document.documentElement.lang = '';
});

test('en un hilo sale todo lo que se ha dicho: también contestando a una respuesta, y los agrupados', async () => {
  await pintar(
    nota('precio'),
    nota('de acuerdo', { autor: 'Luis', respuesta_a: 0 }),
    nota('gracias', { respuesta_a: 1 }),
    nota('y este', { tipo: 'Square', respuesta_a: 0, grupo: true }),
    nota('vale', { autor: 'Eva', respuesta_a: 3 }),
    nota('', { tipo: 'Circle', respuesta_a: 0, grupo: true }),
    nota('precio', { tipo: 'Circle', respuesta_a: 0, grupo: true }), // lo mismo que el suyo
    nota('otro'),
  );
  expect(fichas()).toEqual([
    [
      'Ana · Página 1',
      'precio',
      'Luis',
      'de acuerdo',
      'Ana',
      'gracias',
      'Ana · Rectángulo',
      'y este',
      'Eva',
      'vale',
    ],
    ['Ana · Página 1', 'otro'],
  ]);
});

test('se busca en todo el hilo, y uno resuelto lo está con sus respuestas', async () => {
  await pintar(
    nota('precio', { estado: 'Completed' }),
    nota('de acuerdo', { respuesta_a: 0 }),
    nota('con el IVA', { respuesta_a: 1 }),
    nota('otro', { estado: 'Rejected' }),
  );
  const filtro = host.querySelector<HTMLInputElement>('input[type=search]')!;
  const buscar = (que: string) =>
    act(() => {
      filtro.value = que;
      filtro.dispatchEvent(new Event('input', { bubbles: true }));
    });
  await buscar('iva');
  expect(fichas().map((f) => f[1])).toEqual(['precio']);
  await buscar('ana');
  expect(fichas()).toHaveLength(2);
  await buscar('');
  await act(() => host.querySelector<HTMLInputElement>('input[type=checkbox]')!.click());
  expect(fichas().map((f) => f[1])).toEqual(['otro']);
});

test('con Mayús, «Ir» lo suma a los elegidos', async () => {
  await pintar(nota('uno'), nota('dos'));
  const ir = [...host.querySelectorAll('button')].filter(
    (b) => b.textContent!.trim() === t('pdf.comments.goto'),
  );
  await act(() => ir[0]!.click());
  await act(
    () => void ir[1]!.dispatchEvent(new MouseEvent('click', { bubbles: true, shiftKey: true })),
  );
  expect(elegidos).toEqual([
    [0, false],
    [1, true],
  ]);
});

const cambiar = (rotulo: string, valor: string) =>
  act(() => {
    const suyo = [...host.querySelectorAll('label')].find((l) =>
      l.textContent!.startsWith(rotulo),
    )!;
    const lista = suyo.querySelector('select')!;
    lista.value = valor;
    lista.dispatchEvent(new Event('change', { bubbles: true }));
  });
const grupos = () =>
  [...host.querySelectorAll('section')].map((s) => [
    ...[...s.querySelectorAll('h3 > span')].map((x) => x.textContent!),
    ...[...s.querySelectorAll('li p:nth-of-type(2)')].map((x) => x.textContent!),
  ]);

test('se ordenan por grupos con su nombre y cuántos son, y por páginas van seguidos', async () => {
  await pintar(
    nota('uno', { autor: 'Luis', color: [1, 0, 0], cuando: '2026-09-20T12:00:00Z' }),
    nota('dos'),
    nota('tres', { autor: 'Luis' }),
  );
  expect(grupos()).toEqual([['uno', 'dos', 'tres']]);
  expect(fichas()[0]![0]).toBe('Luis · Página 1 · 20 sept 2026, 12:00');
  await cambiar(t('list.sort.label'), 'autor');
  expect(grupos()).toEqual([
    ['Ana', '1', 'dos'],
    ['Luis', '2', 'uno', 'tres'],
  ]);
  expect(host.querySelector('h3 [style]')).toBeNull();
  await cambiar(t('list.sort.label'), 'color');
  expect(grupos().map((g) => g[0]!)).toEqual(['Ámbar', '#ff0000']);
  expect(host.querySelectorAll('h3 [style]')).toHaveLength(2);
});

test('se filtra por persona, tipo, estado y color, y se quita de una vez', async () => {
  const anots = [
    nota('uno', { autor: 'Luis', tipo: 'Square', estado: 'Rejected' }),
    nota('dos'),
    nota('tres', { autor: 'Luis', visto_por: ['Ana'] }),
    nota('cuatro', { autor: undefined! }),
  ];
  const quedan = () => fichas().map((f) => f[1]);
  const resumen = () => host.querySelector('summary')!.textContent;
  await pintar(...anots);
  expect(resumen()).toBe('Filtros');
  expect(host.querySelector('[role=status]')).toBeNull();
  await cambiar('Autor', '=Luis');
  expect(resumen()).toBe('Filtros (1)');
  expect(quedan()).toEqual(['uno', 'tres']);
  expect(host.querySelector('[role=status]')!.textContent).toContain('Se ven 2 de 4');
  await cambiar('Tipo', '=pdf.kind.Text');
  expect(quedan()).toEqual(['tres']);
  expect(resumen()).toBe('Filtros (2)');
  await cambiar('Estado de revisión', '=sinver');
  expect(quedan()).toEqual([]);
  await cambiar('Estado de revisión', '=visto');
  expect(quedan()).toEqual(['tres']);
  // Lo que se quita vuelve a «Todos», y el que no tiene nombre también se elige.
  await cambiar('Tipo', '');
  await cambiar('Estado de revisión', '');
  await cambiar('Autor', '=');
  expect(quedan()).toEqual(['cuatro']);
  await cambiar('Autor', '');
  expect(quedan()).toHaveLength(4);
  await cambiar('Autor', '=Luis');
  // Buscar o dejar solo lo que está sin resolver no quita lo elegido.
  const buscador = host.querySelector<HTMLInputElement>('input[type=search]')!;
  await act(() => {
    buscador.value = 'o';
    buscador.dispatchEvent(new Event('input', { bubbles: true }));
  });
  expect(quedan()).toEqual(['uno']);
  await act(() => host.querySelector<HTMLInputElement>('input[type=checkbox]')!.click());
  expect(quedan()).toEqual(['uno']);
  await act(() => host.querySelector<HTMLButtonElement>('[role=status] button')!.click());
  await cambiar('Autor', '=');
  // Sin el suyo, el filtro no esconde los demás.
  await pintar(...anots.slice(0, 3));
  expect(quedan()).toHaveLength(3);
  await cambiar('Autor', '=Luis');
  await act(() => host.querySelector<HTMLButtonElement>('[role=status] button')!.click());
  expect(quedan()).toHaveLength(3);
  expect(resumen()).toBe('Filtros');
});

test('cada uno marca lo que ya ha visto, y se dice quién más', async () => {
  await pintar(
    nota('uno', { visto_por: ['Ana', 'Eva', 'Luis'] }),
    nota('dos', { visto_por: ['Luis'] }),
  );
  const vistos = () => [...host.querySelectorAll<HTMLInputElement>('li input[type=checkbox]')];
  expect(vistos().map((x) => x.checked)).toEqual([true, false]);
  expect(host.textContent).toContain('Visto por Eva, Luis');
  await act(() => vistos()[0]!.click());
  await act(() => vistos()[1]!.click());
  expect(pedidos).toEqual([
    { op: 'marcar', campos: { indice: 1, estado: 'Unmarked' } },
    { op: 'marcar', campos: { indice: 2, estado: 'Marked' } },
  ]);
});

test('lo marcado se ve ya, sin apagarse mientras se guarda, y si falla vuelve a como estaba', async () => {
  const anots = [nota('uno'), nota('dos')];
  await pintar(...anots);
  const visto = () => host.querySelector<HTMLInputElement>('li input[type=checkbox]')!;
  let acabar!: (bien: boolean) => void;
  guardado = new Promise((r) => (acabar = r));
  await act(() => visto().click());
  trabajando = true;
  await pintar(...anots);
  expect([visto().checked, visto().disabled]).toEqual([true, false]);
  await act(async () => {
    acabar(false);
    await guardado;
  });
  await pintar(...anots);
  expect(visto().checked).toBe(false);
});

test('con un hilo no hay qué ordenar, y sin saber quién mira no se marca', async () => {
  autor = '';
  await pintar(nota('uno'), nota('dos', { respuesta_a: 0 }));
  expect(host.querySelector('details')).toBeNull();
  expect(host.querySelectorAll('input[type=checkbox]')).toHaveLength(1);
  await pintar(nota('uno'), nota('dos'));
  expect(host.querySelector('details')).not.toBeNull();
});
