/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * LA REJILLA HORARIA SEGÚN AJUSTES: el eje en 12 o 24 horas, el segundo eje de otra zona,
 * la vista de varios días y el hueco que la creación rápida deja pintado. Y la hoja que se
 * imprime, que es el mismo periodo en una lista.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { useT } from '../i18n/index.js';
import { AJUSTES_POR_DEFECTO, type AjustesCalendario } from '../lib/preferencias.js';
import { diasDelPeriodo, listaImpresa } from '../lib/listaImpresa.js';
import { CalendarGrid, diasDeSemana, type GridEvent } from './CalendarGrid.js';
import { GridSkeleton } from './CalendarApp.js';
import { ajustarFechas, titleFor, type ViewMode } from './dates.js';
import { ListaImpresa } from './ListaImpresa.js';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register();
afterEach(() => {
  ajustarFechas(AJUSTES_POR_DEFECTO);
  render(null, document.body);
});
afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

const CURSOR = new Date(2026, 10, 11);
async function rejilla(
  mode: ViewMode,
  cambios: Partial<AjustesCalendario> = {},
  borrador?: { start: Date; end: Date },
  events: GridEvent[] = [],
): Promise<void> {
  const ajustes = { ...AJUSTES_POR_DEFECTO, ...cambios };
  ajustarFechas(ajustes);
  await act(() =>
    render(
      <CalendarGrid
        locale="es"
        mode={mode}
        cursor={CURSOR}
        events={events}
        onSelectEvent={() => {}}
        onCreateAt={() => {}}
        onCreateRange={() => {}}
        onMoveResize={async () => {}}
        vista={ajustes}
        borrador={borrador}
      />,
      document.body,
    ),
  );
}
const texto = (): string => (document.body.textContent ?? '').replace(/[\u00A0\u202F]/g, ' ');

test('el eje sigue el formato de la hora', async () => {
  await rejilla('day');
  expect(texto()).toContain('15:00');
  await rejilla('day', { formatoHora: '12' });
  expect(texto()).toContain('3 p. m.');
  expect(texto()).not.toContain('15:00');
});

test('la segunda zona pone su eje, con minutos donde no cae en punto', async () => {
  await rejilla('day');
  expect(document.querySelector('[data-zona-extra]')).toBeNull();
  await rejilla('day', { zonaExtra: 'Asia/Kolkata' });
  expect(document.querySelector('[data-zona-extra]')!.textContent).toBe('Kolkata');
  // India va a la media, sea cual sea la zona de quien mira; Nueva York, en punto.
  expect(texto()).toMatch(/\d\d:30/);
  await rejilla('day', { zonaExtra: 'America/New_York' });
  expect(texto()).not.toMatch(/\d\d:30/);
  // Y el mismo instante que las 15:00 de aquí.
  const alli = new Intl.DateTimeFormat('es', {
    timeZone: 'America/New_York',
    hour: '2-digit',
    minute: '2-digit',
  }).format(new Date(2026, 10, 11, 15));
  expect(document.querySelector('[data-eje-extra]')!.textContent).toContain(alli);
});

test('la vista de varios días empieza en el cursor y enseña los de Ajustes', async () => {
  await rejilla('days', { diasVista: 4 });
  const cabeceras = [...document.querySelectorAll('.\\@container')];
  expect(cabeceras).toHaveLength(4);
  expect(cabeceras[0]!.textContent).toContain('11');
  // Con o sin espacios alrededor de la raya, según el ICU de la máquina.
  expect(titleFor('days', CURSOR, 'es')).toMatch(/^11\s?–\s?14 de noviembre de 2026$/);
  await act(() => render(<GridSkeleton locale="es" mode="days" />, document.body));
  expect(document.querySelectorAll('[data-columna-carga]')).toHaveLength(4);
});

test('el hueco de la creación rápida se queda pintado', async () => {
  await rejilla(
    'day',
    {},
    { start: new Date(2026, 10, 11, 9), end: new Date(2026, 10, 11, 10, 30) },
  );
  expect(texto()).toContain('09:00 – 10:30');
});

const suelto = (href: string, start: string, end: string, summary: string): GridEvent =>
  ({ href, start, end, summary, ical: '' }) as unknown as GridEvent;

test('se imprime el periodo de la vista, por días y sin los del mes vecino', async () => {
  const eventos = [
    suelto('/1', '20261111T090000', '20261111T100000', 'Dentista'),
    suelto('/2', '20261112', '20261114', 'Feria'),
    suelto('/3', '20261201T090000', '20261201T100000', 'Diciembre'),
  ];
  const mes = diasDelPeriodo('month', CURSOR, []);
  expect(mes).toHaveLength(30);
  const dias = listaImpresa(mes, eventos);
  expect(dias.map((d) => [d.dia.getDate(), d.filas.length])).toEqual([
    [11, 1],
    [12, 1],
    [13, 1],
  ]);
  expect(diasDelPeriodo('week', CURSOR, diasDeSemana(CURSOR, false))).toHaveLength(5);
  const t = useT('es');
  await act(() =>
    render(<ListaImpresa t={t} locale="es" titulo="Noviembre" dias={dias} />, document.body),
  );
  expect(texto()).toContain('09:00 – 10:00Dentista');
  expect(texto()).toContain('Todo el díaFeria');
  expect(texto()).not.toContain('Diciembre');
  await act(() =>
    render(<ListaImpresa t={t} locale="es" titulo="Noviembre" dias={[]} />, document.body),
  );
  expect(texto()).toContain('No hay eventos en este periodo');
});
