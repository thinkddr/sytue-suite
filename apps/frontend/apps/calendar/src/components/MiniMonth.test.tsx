/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
 * calendar, drive y en mail»): con la vista de semana, el mini-mes del lateral une con una
 * banda los días que enseña la rejilla —de lunes a viernes si los fines de semana están
 * ocultos—, como Fyne (`calendario/minimes_semana_test.go`). Antes solo se marcaba el día
 * del cursor, y no se veía qué semana del mes estaba uno mirando.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, describe, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { MiniMonth } from './CalendarApp.js';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register();
afterEach(() => {
  render(null, document.body);
});
afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

// Miércoles 11 de marzo de 2026: su semana va del 9 al 15, y es la TERCERA fila de la
// rejilla (que empieza el lunes 23 de febrero). Lejos de hoy, que lleva su propio fondo.
const CURSOR = new Date(2026, 2, 11, 12);

async function montar(semana?: boolean, finesDeSemana?: boolean): Promise<HTMLElement> {
  await act(() => {
    render(
      <MiniMonth
        locale="es"
        cursor={CURSOR}
        onPick={() => {}}
        onShift={() => {}}
        {...(semana === undefined ? {} : { semana })}
        {...(finesDeSemana === undefined ? {} : { finesDeSemana })}
      />,
      document.body,
    );
  });
  return document.body;
}

const dia = (raiz: HTMLElement, n: number): HTMLButtonElement =>
  [...raiz.querySelectorAll<HTMLButtonElement>('button[aria-label]')].find((b) =>
    (b.getAttribute('aria-label') ?? '').startsWith(`${n} de marzo`),
  )!;

describe('el mini-mes une la semana visible', () => {
  test('con la vista de semana, una banda de lunes a domingo en la fila de la semana', async () => {
    const raiz = await montar(true);
    const franja = raiz.querySelector<HTMLElement>('[data-franja-semana]');
    expect(franja).not.toBeNull();
    expect(franja!.getAttribute('aria-hidden')).toBe('true');
    expect(franja!.className).toContain('bg-sidebar-hover');
    expect(franja!.style.top).toBe('3.5rem');
    expect(franja!.style.width).toBe('100%');
    // Ningún día de la banda dobla el fondo, ni siquiera el elegido.
    for (const n of [9, 11, 15]) expect(dia(raiz, n).className).not.toContain('bg-sidebar-hover');
    expect(dia(raiz, 11).className).toContain('font-medium');
    // Los días van por encima de la banda.
    expect(dia(raiz, 9).className).toContain('relative');
  });

  test('sin fines de semana la banda acaba el viernes', async () => {
    const raiz = await montar(true, false);
    const ancho = raiz.querySelector<HTMLElement>('[data-franja-semana]')!.style.width;
    expect(parseFloat(ancho)).toBeCloseTo((5 / 7) * 100, 3);
    // El sábado vuelve a ser un día corriente, con su `hover`.
    expect(dia(raiz, 14).className).toContain('hover:bg-sidebar-hover');
  });

  test('en la vista de mes no hay banda y el elegido lleva su fondo', async () => {
    const raiz = await montar();
    expect(raiz.querySelector('[data-franja-semana]')).toBeNull();
    expect(dia(raiz, 11).className).toContain('bg-sidebar-hover');
  });
});
