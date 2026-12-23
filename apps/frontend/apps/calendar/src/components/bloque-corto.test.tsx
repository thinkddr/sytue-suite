/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * PEDIDO (2026-12-22, «Sigue refinando la UI y UX de todas las apps»): un evento de 20
 * minutos ocupa 16 px, y el título —borde, `py-0.5` y una línea de 15— pedía 21. Iba
 * arriba como en los demás y el borde de abajo le pisaba la letra: 6 px de aire encima y
 * ninguno debajo. Cuando no cabe holgado, va centrado, como en Fyne
 * (`calendario/bloque_corto_test.go`).
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, describe, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { CalendarGrid, type GridEvent } from './CalendarGrid.js';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register();
afterEach(() => {
  render(null, document.body);
});
afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

const ev = (summary: string, start: string, end: string): GridEvent => ({
  href: `/c/${summary}`,
  uid: summary,
  summary,
  start,
  end,
  ical: '',
});

/** El contenido del bloque: lo que va dentro, tras la franja de color. */
const contenidoDe = (titulo: string): HTMLElement =>
  document.querySelector(`[title="${titulo}"]`)!.querySelector<HTMLElement>(':scope > div')!;

describe('el título de un bloque corto', () => {
  test('en 20 minutos va centrado; con sitio, arriba dentro de py-0.5', async () => {
    await act(() => {
      render(
        <CalendarGrid
          locale="es"
          mode="week"
          cursor={new Date(2026, 10, 18)}
          events={[
            ev('Comité', '20261118T090000', '20261118T092000'),
            ev('Llamada', '20261118T110000', '20261118T113000'),
          ]}
          onSelectEvent={() => {}}
          onCreateAt={() => {}}
          onOpenDay={() => {}}
          onCreateRange={() => {}}
          onMoveResize={() => Promise.resolve()}
        />,
        document.body,
      );
    });
    const corto = contenidoDe('Comité').className.split(' ');
    expect(corto).toContain('justify-center');
    expect(corto).toContain('h-full');
    expect(corto).not.toContain('py-0.5');
    const holgado = contenidoDe('Llamada').className.split(' ');
    expect(holgado).toContain('py-0.5');
    expect(holgado).not.toContain('justify-center');
  });
});
