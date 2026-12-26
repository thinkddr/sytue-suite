/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La barra de años: un botón por año con fotos, el elegido marcado, y nada
 * cuando no hay adónde saltar.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, beforeAll, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
// Alias: `useT` no es un hook de verdad (no guarda estado), y aquí se llama fuera de un componente.
import { useT as traductor } from '../i18n/index.js';
import { BarraDeAnyos } from './BarraDeAnyos.js';

let registrado = false;
beforeAll(() => {
  if (typeof document !== 'undefined') return;
  GlobalRegistrator.register();
  registrado = true;
});
afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

let host: HTMLElement;
afterEach(() => {
  render(null, host);
  host.remove();
});

const ANYOS = [
  { year: 2024, count: 120 },
  { year: 2021, count: 3 },
  { year: 2019, count: 40 },
];

function montar(activo: string, onElegir: (desde: string) => void = () => {}) {
  host = document.createElement('div');
  document.body.appendChild(host);
  act(() =>
    render(
      <BarraDeAnyos
        t={traductor('es')}
        locale="es"
        anyos={ANYOS}
        activo={activo}
        onElegir={onElegir}
      />,
      host,
    ),
  );
  return [...host.querySelectorAll('button')];
}

test('un botón por año, con «Recientes» delante, dentro de una navegación con nombre', () => {
  const botones = montar('');
  expect(botones.map((b) => b.textContent)).toEqual(['Recientes', '2024', '2021', '2019']);
  expect(host.querySelector('nav')?.getAttribute('aria-label')).toBe('Saltar a un año');
  expect(botones[3]?.getAttribute('title')).toBe('40 fotos');
});

test('marca el año elegido y avisa del que se pulsa', () => {
  const elegidos: string[] = [];
  const botones = montar('2021', (a) => elegidos.push(a));
  expect(botones.slice(0, 4).map((b) => b.getAttribute('aria-pressed'))).toEqual([
    'false',
    'false',
    'true',
    'false',
  ]);
  act(() => botones[3]?.click());
  act(() => botones[0]?.click());
  expect(elegidos).toEqual(['2019', '']);
});

test('con un año elegido salen sus meses, y el campo lleva a un día', () => {
  const elegidos: string[] = [];
  const botones = montar('2021-07', (a) => elegidos.push(a));
  const meses = botones.slice(4);
  expect(meses).toHaveLength(12);
  expect(meses.findIndex((b) => b.getAttribute('aria-pressed') === 'true')).toBe(6);
  expect(botones[2]?.getAttribute('aria-pressed')).toBe('true');
  act(() => meses[1]?.click());
  const campo = host.querySelector<HTMLInputElement>('input[type="date"]')!;
  act(() => {
    campo.value = '2019-03-14';
    campo.dispatchEvent(new Event('change', { bubbles: true }));
  });
  expect(elegidos).toEqual(['2021-02', '2019-03-14']);
});

test('con un solo año y pocas fotos no hay barra', () => {
  host = document.createElement('div');
  document.body.appendChild(host);
  act(() =>
    render(
      <BarraDeAnyos
        t={traductor('es')}
        locale="es"
        anyos={[{ year: 2024, count: 5 }]}
        activo=""
        onElegir={() => {}}
      />,
      host,
    ),
  );
  expect(host.innerHTML).toBe('');
});
