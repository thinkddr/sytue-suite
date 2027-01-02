/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El paso de página de un párrafo (src/editor/canvas/reparto.ts): qué se escribe al encender y apagar cada
 * opción, que es lo que releen Word, ODF, el PDF y la app nativa.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, beforeAll, expect, test } from 'bun:test';
import { ponerReparto, repartoDe, type Reparto } from '../src/editor/canvas/reparto';

beforeAll(() => void GlobalRegistrator.register());
afterAll(() => GlobalRegistrator.unregister());

const de = (html: string): HTMLElement => {
  document.body.innerHTML = html;
  return document.body.firstElementChild as HTMLElement;
};
/** El `style`, sin blancos. */
const css = (el: HTMLElement): string => (el.getAttribute('style') ?? '').replaceAll(/\s|;$/g, '');

test.each([
  ['siguiente', 'break-after:avoid'],
  ['juntas', 'break-inside:avoid'],
  ['antes', 'break-before:page'],
  ['sueltas', 'orphans:1;widows:1'],
  ['enteras', 'hyphens:manual'],
] as [keyof Reparto, string][])('un párrafo: %s', (cual, escrito) => {
  const p = de('<p style="color:red">a</p>');
  expect(repartoDe(p)[cual]).toBe(false);
  ponerReparto(p, cual, true);
  expect(css(p)).toBe(`color:red;${escrito}`);
  expect(repartoDe(p)[cual]).toBe(true);
  ponerReparto(p, cual, false);
  expect(css(p)).toBe('color:red');
});

test('un título ya va con lo que le sigue y no se parte: solo se escribe que no', () => {
  const h = de('<h2>a</h2>');
  expect(repartoDe(h)).toEqual({
    siguiente: true,
    juntas: true,
    antes: false,
    sueltas: false,
    enteras: false,
  });
  ponerReparto(h, 'siguiente', false);
  expect(css(h)).toBe('break-after:auto');
  expect(repartoDe(h).siguiente).toBe(false);
  ponerReparto(h, 'siguiente', true);
  expect(css(h)).toBe('');
});
