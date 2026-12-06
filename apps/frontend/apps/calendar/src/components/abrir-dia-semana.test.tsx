/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
 * calendar, drive y en mail»): en la semana, la cabecera de cada columna («MIÉ 18») abre
 * ese día en la vista de día, como ya hacía el número del día en el mes; Fyne igual
 * (`calendario/abrirdia_test.go`). Para mirar un día de cerca había que cambiar a «Día» y
 * luego andar con las flechas hasta él.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, describe, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { CalendarGrid } from './CalendarGrid.js';
import type { ViewMode } from './dates.js';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register();
afterEach(() => {
  render(null, document.body);
});
afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

async function montar(mode: ViewMode, onOpenDay?: (d: Date) => void): Promise<void> {
  await act(() => {
    render(
      <CalendarGrid
        locale="es"
        mode={mode}
        cursor={new Date(2026, 10, 18)}
        events={[]}
        onSelectEvent={() => {}}
        onCreateAt={() => {}}
        onOpenDay={onOpenDay}
        onCreateRange={() => {}}
        onMoveResize={() => Promise.resolve()}
      />,
      document.body,
    );
  });
}

describe('la cabecera de la semana abre el día', () => {
  test('cada columna es un botón con su fecha, y pulsarlo abre ESE día', async () => {
    const abiertos: Date[] = [];
    await montar('week', (d) => abiertos.push(d));
    const cabeceras = [...document.querySelectorAll<HTMLButtonElement>('button[data-abre-dia]')];
    expect(cabeceras).toHaveLength(7);
    const miercoles = cabeceras[2]!;
    expect(miercoles.getAttribute('aria-label')).toBe('Ver el día 18 de noviembre');
    expect(miercoles.textContent).toContain('18');
    await act(() => miercoles.click());
    expect(abiertos).toHaveLength(1);
    expect(abiertos[0]!.getFullYear()).toBe(2026);
    expect(abiertos[0]!.getMonth()).toBe(10);
    expect(abiertos[0]!.getDate()).toBe(18);
  });

  test('el día suelto no se abre a sí mismo, y sin quien lo abra no hay botón', async () => {
    await montar('day', () => {});
    expect(document.querySelector('button[data-abre-dia]')).toBeNull();
    await montar('week');
    expect(document.querySelector('button[data-abre-dia]')).toBeNull();
  });
});
