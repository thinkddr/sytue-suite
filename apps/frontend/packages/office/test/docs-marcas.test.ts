/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las marcas de lo que no se ve (src/editor/canvas/signosOcultos.ts), con los mismos casos que la app nativa
 * (apps/fyne/editor/docus/marcas_test.go).
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, beforeAll, expect, test } from 'bun:test';
import { marcasDe } from '../src/editor/canvas/signosOcultos';
import casos from './vectores/docus-marcas.json';

beforeAll(() => void GlobalRegistrator.register());
afterAll(() => GlobalRegistrator.unregister());

test.each(casos.map((c) => [c.nombre, c] as const))('%s', (_, c) => {
  document.body.innerHTML = `<div>${c.html}</div>`;
  const signos = marcasDe(document.body.firstElementChild!, () => true).map((m) => m.signo);
  expect(signos.join('')).toBe(c.marcas);
});

test('ni las capas ni las piezas de una vez se marcan por dentro', () => {
  document.body.innerHTML =
    '<div><div data-sytue-page contenteditable="false">a b</div><p>c <span contenteditable="false">d e</span></p></div>';
  const signos = marcasDe(document.body.firstElementChild!, () => true).map((m) => m.signo);
  expect(signos.join('')).toBe('·¶');
});
