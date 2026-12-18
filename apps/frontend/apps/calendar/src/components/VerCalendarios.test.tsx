/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
 * calendar, drive y en mail»): el menú «⋮» de cada calendario ofrece «Mostrar solo este
 * calendario» y, si falta alguno, «Mostrar todos los calendarios», como Fyne
 * (`calendario/mostrarsolo_test.go`). Con seis calendarios, aislar uno eran cinco casillas
 * que desmarcar y luego otras cinco que volver a marcar.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, describe, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { useT as traductor } from '../i18n/index.js';
import { VerCalendarios } from './CalendarApp.js';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register();
afterEach(() => {
  render(null, document.body);
});
afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

const t = traductor('es');
const TODOS = ['/personal/', '/trabajo/', '/familia/'];

async function montar(url: string, visibles: string[]): Promise<(string | undefined)[]> {
  const pedidos: (string | undefined)[] = [];
  await act(() => {
    render(
      <div role="menu">
        <VerCalendarios
          t={t}
          url={url}
          visibles={new Set(visibles)}
          conocidos={TODOS}
          onMostrar={(u) => pedidos.push(u)}
        />
      </div>,
      document.body,
    );
  });
  return pedidos;
}

const opciones = (): string[] =>
  [...document.querySelectorAll('[role="menu"] button, [role="menu"] a')].map(
    (b) => b.textContent ?? '',
  );

const pulsar = async (texto: string): Promise<void> => {
  const b = [...document.querySelectorAll<HTMLElement>('[role="menu"] button')].find(
    (x) => x.textContent === texto,
  )!;
  await act(() => b.click());
};

describe('mostrar solo un calendario, o todos', () => {
  test('con todos a la vista, solo «Mostrar solo este», que pide ESE calendario', async () => {
    const pedidos = await montar('/trabajo/', TODOS);
    expect(opciones()).toEqual(['Mostrar solo este calendario']);
    await pulsar('Mostrar solo este calendario');
    expect(pedidos).toEqual(['/trabajo/']);
  });

  test('con alguno oculto, también «Mostrar todos», que no pide ninguno en concreto', async () => {
    const pedidos = await montar('/personal/', ['/personal/', '/familia/']);
    expect(opciones()).toEqual(['Mostrar solo este calendario', 'Mostrar todos los calendarios']);
    await pulsar('Mostrar todos los calendarios');
    expect(pedidos).toEqual([undefined]);
  });

  test('si ya es el único a la vista, solo «Mostrar todos»', async () => {
    await montar('/personal/', ['/personal/']);
    expect(opciones()).toEqual(['Mostrar todos los calendarios']);
  });

  test('con un único calendario no hay nada que ofrecer, ni el separador', async () => {
    await act(() => {
      render(
        <div role="menu">
          <VerCalendarios
            t={t}
            url="/personal/"
            visibles={new Set(['/personal/'])}
            conocidos={['/personal/']}
            onMostrar={() => {}}
          />
        </div>,
        document.body,
      );
    });
    expect(document.querySelector('[role="menu"]')!.children).toHaveLength(0);
  });
});
