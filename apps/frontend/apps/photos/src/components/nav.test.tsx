/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La navegación de Fotos es el carril de la suite: sus seis secciones, con enlaces
 * relativos (los resuelve el prefijo de la app) y la página en la que se está marcada. Y
 * todas las vistas lo montan: Photos fue la única app sin carril, con una tira de pestañas.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, beforeAll, expect, test } from 'bun:test';
import { Glob } from 'bun';
import { readFileSync } from 'node:fs';
import { render } from 'preact';
import { act } from 'preact/test-utils';
// Alias: `useT` no es un hook de verdad (no guarda estado), y aquí se llama fuera de un componente.
import { useT as traductor } from '../i18n/index.js';
import { Nav, type Seccion } from './Nav.js';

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

function montar(activa: Seccion): HTMLAnchorElement[] {
  host = document.createElement('div');
  document.body.appendChild(host);
  act(() => render(<Nav t={traductor('es')} locale="es" activa={activa} />, host));
  return [...host.querySelectorAll<HTMLAnchorElement>('nav a')];
}

test('las seis secciones, con enlaces relativos', () => {
  const enlaces = montar('photos');
  expect(enlaces.map((a) => a.getAttribute('href'))).toEqual([
    './',
    'favorites',
    'albums',
    'shared',
    'duplicates',
    'trash',
  ]);
});

test('solo la sección en la que se está lleva `aria-current`', () => {
  const actuales = montar('trash').filter((a) => a.getAttribute('aria-current') === 'page');
  expect(actuales.map((a) => a.textContent)).toEqual(['Papelera']);
});

test('toda vista que monta el marco le pone su cabecera', () => {
  const vistas = [...new Glob('*.tsx').scanSync(import.meta.dir)].filter(
    (f) =>
      !f.includes('.test.') &&
      readFileSync(`${import.meta.dir}/${f}`, 'utf8').includes("from './Marco.js'"),
  );
  expect(vistas.length).toBeGreaterThan(6);
  expect(
    vistas.filter((f) => !readFileSync(`${import.meta.dir}/${f}`, 'utf8').includes('cabecera={')),
  ).toEqual([]);
});
