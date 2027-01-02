/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Pruebas del resumen «A continuación» y de los filtros rápidos + enlace directo
 * a videollamada en la vista Agenda.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { CalendarGrid, type GridEvent } from './CalendarGrid.js';
import { siguienteEventoHoy } from './CalendarApp.js';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register();

const hosts: HTMLElement[] = [];
afterEach(() => {
  for (const h of hosts.splice(0)) {
    render(null, h);
    h.remove();
  }
});
afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

test('siguienteEventoHoy prioriza el evento en curso o más próximo de hoy', () => {
  const ahora = new Date(2026, 11, 18, 10, 15, 0);
  const eventos: GridEvent[] = [
    {
      href: '/1',
      uid: '1',
      summary: 'Pasado',
      start: '20261218T080000',
      end: '20261218T090000',
      ical: '',
    },
    { href: '/2', uid: '2', summary: 'Todo el día', start: '20261218', ical: '' },
    {
      href: '/3',
      uid: '3',
      summary: 'Rechazado',
      start: '20261218T102000',
      end: '20261218T110000',
      ical: '',
      rechazado: true,
    },
    {
      href: '/4',
      uid: '4',
      summary: 'Revisión semanal',
      start: '20261218T103000',
      end: '20261218T111500',
      ical: '',
    },
    {
      href: '/5',
      uid: '5',
      summary: 'Tarde',
      start: '20261218T160000',
      end: '20261218T170000',
      ical: '',
    },
  ];
  const res = siguienteEventoHoy(eventos, ahora);
  expect(res?.event.uid).toBe('4');
  expect(res?.enCurso).toBe(false);
  expect(res?.enMin).toBe(15);

  const enCurso = siguienteEventoHoy(eventos, new Date(2026, 11, 18, 10, 45, 0));
  expect(enCurso?.event.uid).toBe('4');
  expect(enCurso?.enCurso).toBe(true);
});

test('la agenda filtra por videollamada y ofrece acceso directo «Unirse»', () => {
  const host = document.createElement('div');
  document.body.appendChild(host);
  hosts.push(host);
  const eventos: GridEvent[] = [
    {
      href: '/v',
      uid: 'v',
      summary: 'Sincronización de producto',
      start: '20261218T110000',
      end: '20261218T120000',
      conferenceUrl: 'https://rooms.sytue.eu/r/demo',
      ical: '',
    },
    {
      href: '/p',
      uid: 'p',
      summary: 'Comida presencial',
      start: '20261218T140000',
      end: '20261218T150000',
      ical: '',
    },
  ];
  act(() => {
    render(
      <CalendarGrid
        locale="es"
        mode="agenda"
        cursor={new Date(2026, 11, 18, 8, 0, 0)}
        events={eventos}
        onSelectEvent={() => {}}
        onCreateAt={() => {}}
        onCreateRange={() => {}}
        onMoveResize={() => Promise.resolve()}
      />,
      host,
    );
  });
  expect(host.textContent).toContain('Sincronización de producto');
  expect(host.textContent).toContain('Comida presencial');
  const unirse = host.querySelector<HTMLAnchorElement>('a[href="https://rooms.sytue.eu/r/demo"]');
  expect(unirse).not.toBeNull();

  const btnVideo = [...host.querySelectorAll('button')].find((b) =>
    b.textContent?.includes('Con videollamada'),
  );
  expect(btnVideo).toBeDefined();
  act(() => btnVideo!.click());
  expect(host.textContent).toContain('Sincronización de producto');
  expect(host.textContent).not.toContain('Comida presencial');
});
