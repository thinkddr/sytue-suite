/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
 * calendar, drive y en mail»): lo que ya pasó, en tenue, y lo que he rechazado, tachado,
 * en todas las vistas. Antes el lunes a las seis de la tarde se pintaba igual la reunión
 * de las nueve de la mañana que la de las siete, y un evento rechazado (con «Mostrar los
 * eventos que he rechazado») igual que uno aceptado. Aquí se guarda que cada pieza de la
 * rejilla —la ficha y la barra del mes, el bloque y la franja «todo el día» de la semana,
 * la fila de la agenda— lee las dos marcas, y que el lector de pantalla oye «No asistirá».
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

function ev(
  summary: string,
  start: string,
  end: string,
  extra: Partial<GridEvent> = {},
): GridEvent {
  return { href: `/c/${summary}`, uid: summary, summary, start, end, ical: '', ...extra };
}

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

/** El control de un evento por su `title`. */
const control = (titulo: string): HTMLElement =>
  document.querySelector<HTMLElement>(`[title="${titulo}"]`)!;

/**
 * Las clases que tocan al texto visible del título: las del elemento que lo lleva y las
 * de sus antepasados dentro del control (en la ficha de dos líneas el tenue va en el
 * párrafo que junta hora y título).
 */
function clasesDelTitulo(titulo: string): string[] {
  const raiz = control(titulo);
  const paseo = document.createTreeWalker(raiz, NodeFilter.SHOW_TEXT);
  let el: HTMLElement | null = null;
  for (let n = paseo.nextNode(); n; n = paseo.nextNode()) {
    if (n.nodeValue === titulo) {
      el = n.parentElement;
      break;
    }
  }
  const clases: string[] = [];
  for (; el && el !== raiz; el = el.parentElement) clases.push(...el.classList);
  return clases;
}

const punto = (titulo: string): HTMLElement =>
  control(titulo).querySelector<HTMLElement>('[aria-hidden="true"]')!;

describe('lo que ya pasó va en tenue', () => {
  test('ficha del mes: título en `text-muted` y punto a media tinta', async () => {
    await montar('month', [
      ev('Hecho', '20261117T090000', '20261117T100000', { pasado: true }),
      ev('Pendiente', '20261119T090000', '20261119T100000'),
    ]);
    expect(clasesDelTitulo('Hecho')).toContain('text-text-muted');
    expect(punto('Hecho').className).toContain('opacity-50');
    expect(clasesDelTitulo('Pendiente')).not.toContain('text-text-muted');
    expect(punto('Pendiente').className).not.toContain('opacity-50');
  });

  test('barra del mes: su color mezclado con la superficie y el texto normal', async () => {
    await montar('month', [
      ev('Congreso', '20261109', '20261112', { pasado: true, color: '#2a72c7' }),
      ev('Feria', '20261123', '20261126', { color: '#2a72c7' }),
    ]);
    const congreso = control('Congreso');
    expect(congreso.className).toContain(
      'bg-[color:color-mix(in_srgb,var(--relleno-barra)_40%,var(--color-surface))]',
    );
    expect(congreso.className).toContain('text-text');
    expect(congreso.style.getPropertyValue('--relleno-barra')).toBe('#2a72c7');
    // El rótulo deja de calcular su tinta sobre el color pleno: va en `text-text`.
    expect(congreso.style.color).toBe('');
    const feria = control('Feria');
    expect(feria.className).not.toContain('color-mix');
    expect(feria.style.backgroundColor).not.toBe('');
  });

  test('bloque de la semana: título apagado y franja a media tinta', async () => {
    await montar('week', [
      ev('Hecho', '20261116T090000', '20261116T110000', { pasado: true }),
      ev('Pendiente', '20261118T090000', '20261118T110000'),
    ]);
    expect(clasesDelTitulo('Hecho')).toContain('text-text-muted');
    expect(punto('Hecho').className).toContain('opacity-50');
    expect(clasesDelTitulo('Pendiente')).not.toContain('text-text-muted');
  });

  test('franja «todo el día» de la semana: la barra se mezcla igual que en el mes', async () => {
    await montar('week', [
      ev('Puente', '20261116', '20261117', { pasado: true, color: '#c44744' }),
    ]);
    expect(control('Puente').className).toContain('color-mix(in_srgb,var(--relleno-barra)_40%');
    expect(control('Puente').style.getPropertyValue('--relleno-barra')).toBe('#c44744');
  });

  test('fila de la agenda: título apagado y punto a media tinta', async () => {
    await montar('agenda', [
      ev('Hecho', '20261118T090000', '20261118T100000', { pasado: true }),
      ev('Pendiente', '20261118T110000', '20261118T120000'),
    ]);
    expect(clasesDelTitulo('Hecho')).toContain('text-text-muted');
    expect(punto('Hecho').className).toContain('opacity-50');
    expect(clasesDelTitulo('Pendiente')).toContain('text-text');
    expect(clasesDelTitulo('Pendiente')).not.toContain('text-text-muted');
  });
});

describe('lo que he rechazado va tachado', () => {
  test('en la ficha del mes, con «No asistirá» para el lector de pantalla', async () => {
    await montar('month', [
      ev('Comité', '20261118T090000', '20261118T100000', { rechazado: true }),
    ]);
    expect(clasesDelTitulo('Comité')).toContain('line-through');
    expect(control('Comité').querySelector('.sr-only')?.textContent).toBe(' · No asistirá');
  });

  test('en la barra del mes, el nombre accesible lo dice', async () => {
    await montar('month', [ev('Viaje', '20261117', '20261120', { rechazado: true })]);
    expect(control('Viaje').getAttribute('aria-label')).toBe('Viaje · No asistirá');
    expect(clasesDelTitulo('Viaje')).toContain('line-through');
  });

  test('en el bloque de la semana y en la agenda', async () => {
    await montar('week', [ev('Comité', '20261118T090000', '20261118T110000', { rechazado: true })]);
    expect(clasesDelTitulo('Comité')).toContain('line-through');
    expect(control('Comité').getAttribute('aria-label')).toContain('· No asistirá');
    await montar('agenda', [
      ev('Comité', '20261118T090000', '20261118T110000', { rechazado: true }),
    ]);
    expect(clasesDelTitulo('Comité')).toContain('line-through');
  });

  test('lo que no he rechazado no se tacha', async () => {
    await montar('month', [ev('Comité', '20261118T090000', '20261118T100000')]);
    expect(clasesDelTitulo('Comité')).not.toContain('line-through');
    expect(control('Comité').querySelector('.sr-only')).toBeNull();
  });
});
