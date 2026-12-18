/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
 * calendar, drive y en mail»): en la semana y en el día, el bloque de un evento de una hora
 * o más enseña su lugar en una tercera línea, bajo la franja horaria, como Fyne
 * (`calendario/lugar_bloque_test.go`). Antes, para saber ADÓNDE había que ir, había que
 * abrir el evento.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, describe, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { CalendarGrid, type GridEvent } from './CalendarGrid.js';
import type { ViewMode } from './dates.js';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register();
afterEach(() => {
  render(null, document.body);
});
afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

const ev = (summary: string, start: string, end: string, location?: string): GridEvent => ({
  href: `/c/${summary}`,
  uid: summary,
  summary,
  start,
  end,
  ical: '',
  ...(location === undefined ? {} : { location }),
});

async function montar(mode: ViewMode, events: GridEvent[]): Promise<void> {
  await act(() => {
    render(
      <CalendarGrid
        locale="es"
        mode={mode}
        cursor={new Date(2026, 10, 18)}
        events={events}
        onSelectEvent={() => {}}
        onCreateAt={() => {}}
        onOpenDay={() => {}}
        onCreateRange={() => {}}
        onMoveResize={() => Promise.resolve()}
      />,
      document.body,
    );
  });
}

const lugarDe = (titulo: string): HTMLElement | null =>
  document.querySelector(`[title="${titulo}"]`)!.querySelector<HTMLElement>('[data-lugar]');

describe('el bloque enseña su lugar', () => {
  test('con una hora o más, el lugar va en una tercera línea, tenue y truncado', async () => {
    await montar('week', [
      ev('Revisión', '20261118T090000', '20261118T100000', 'Sala Azul, planta 2'),
    ]);
    const lugar = lugarDe('Revisión');
    expect(lugar?.textContent).toBe('Sala Azul, planta 2');
    expect(lugar!.className).toContain('text-text-muted');
    expect(lugar!.className).toContain('truncate');
    // Va detrás de la franja horaria, en la misma columna de texto.
    expect(lugar!.previousElementSibling?.textContent).toContain('9:00');
  });

  test('por debajo de una hora no cabe, y sin lugar no hay línea', async () => {
    await montar('day', [
      ev('Café', '20261118T120000', '20261118T124500', 'Cafetería'),
      ev('Llamada', '20261118T150000', '20261118T163000'),
      ev('Hueco', '20261118T170000', '20261118T180000', '   '),
    ]);
    expect(lugarDe('Café')).toBeNull();
    expect(lugarDe('Llamada')).toBeNull();
    expect(lugarDe('Hueco')).toBeNull();
  });
});
