/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
 * calendar, drive y en mail»): la carga tiene la forma de la vista que va a llegar. La
 * agenda cargaba con UNA columna de la semana (una cabecera y dos bloques) y la semana sin
 * fines de semana con siete columnas: al llegar los eventos, todo saltaba de sitio. Aquí
 * se guarda que la agenda carga como una lista por días, con su buscador, y que la semana
 * carga con las columnas que va a tener y el eje de horas.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, describe, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { GridSkeleton } from './CalendarApp.js';
import type { ViewMode } from './dates.js';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register();
afterEach(() => {
  render(null, document.body);
});
afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

async function montar(mode: ViewMode, finesDeSemana?: boolean): Promise<HTMLElement> {
  await act(() => {
    render(
      <GridSkeleton
        locale="es"
        mode={mode}
        {...(finesDeSemana === undefined ? {} : { finesDeSemana })}
      />,
      document.body,
    );
  });
  return document.querySelector<HTMLElement>('[role="status"]')!;
}

describe('la carga tiene la forma de la vista', () => {
  test('la agenda carga como una lista por días, con su buscador', async () => {
    const carga = await montar('agenda');
    expect(carga.getAttribute('aria-busy')).toBe('true');
    expect(carga.getAttribute('aria-label')).toBe('Cargando el calendario');
    expect(carga.dataset['esqueleto']).toBe('agenda');
    expect(carga.querySelectorAll('[data-dia-carga]')).toHaveLength(4);
    expect(carga.querySelectorAll('[data-fila-carga]')).toHaveLength(8);
    // Nada de la cabecera de días de la rejilla horaria.
    expect(carga.querySelector('[data-columna-carga]')).toBeNull();
  });

  test('la semana carga con siete columnas, y cinco sin fines de semana', async () => {
    expect((await montar('week')).querySelectorAll('[data-columna-carga]')).toHaveLength(7);
    expect((await montar('week', false)).querySelectorAll('[data-columna-carga]')).toHaveLength(5);
  });

  test('el día, con una columna y el eje de horas', async () => {
    const carga = await montar('day', false);
    expect(carga.dataset['esqueleto']).toBe('horario');
    expect(carga.querySelectorAll('[data-columna-carga]')).toHaveLength(1);
  });

  test('el mes sigue con sus seis semanas', async () => {
    const carga = await montar('month');
    expect(carga.querySelectorAll('.grid-rows-6 > div')).toHaveLength(42);
  });
});
