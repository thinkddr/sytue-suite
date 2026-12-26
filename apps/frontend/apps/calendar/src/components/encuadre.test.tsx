/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * PEDIDO (2026-12-22, «Sigue refinando la UI y UX de todas las apps»): al abrir la semana
 * o el día sin hoy a la vista, el encuadre caía justo en la raya de las 7:00, y su
 * etiqueta, centrada en la raya (`-translate-y-1/2`), salía cortada por la mitad bajo la
 * cabecera. Abre un poco más arriba: la misma primera hora, entera. Fyne, igual
 * (`calendario/encuadre_test.go`).
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, describe, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { CalendarGrid } from './CalendarGrid.js';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register();
afterEach(() => {
  render(null, document.body);
});
afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

const HORA = 48;
/** La etiqueta de la hora es `text-2xs leading-none` (11 px) en `max-w-11`, centrada en su
 *  raya: si no cabe en una línea va en dos, y la mitad son 11. */
const MEDIA_ETIQUETA = 11;

describe('el encuadre al abrir', () => {
  test('la primera hora, una antes de la jornada, se lee entera', async () => {
    await act(() => {
      render(
        <CalendarGrid
          locale="es"
          mode="week"
          cursor={new Date(2026, 10, 18)}
          events={[]}
          onSelectEvent={() => {}}
          onCreateAt={() => {}}
          onOpenDay={() => {}}
          onCreateRange={() => {}}
          onMoveResize={() => Promise.resolve()}
        />,
        document.body,
      );
    });
    const arriba = document.querySelector<HTMLElement>('.sytue-reserva-flotante')!.scrollTop;
    const primera = Math.ceil(arriba / HORA);
    expect(primera * HORA - arriba).toBeGreaterThanOrEqual(MEDIA_ETIQUETA);
    // La jornada por defecto empieza a las 9: una hora antes, y otra de aire.
    expect(primera).toBe(7);
  });
});
