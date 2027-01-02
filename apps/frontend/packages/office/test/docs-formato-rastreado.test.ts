/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los cambios de formato con el control de cambios encendido, con los vectores de la nativa
 * (`docus-formato-rastreado.json`), y qué les pasa al deshacer con el navegador.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { expect, test } from 'bun:test';

import { rastrearFormato, repasarFormatos } from '../src/editor/canvas/formatoRastreado';
import { listTrackedChanges, resolveTrackedChange } from '../src/editor/trackchanges';
import vectores from './vectores/docus-formato-rastreado.json';

if (!GlobalRegistrator.isRegistered) GlobalRegistrator.register();

const ANA = { name: 'Ana', id: 'ana' };
const TS = 1_700_000_000_000;

function arbol(html: string): HTMLElement {
  const el = document.createElement('div');
  el.innerHTML = html;
  return el;
}

/** El mismo HTML escrito como lo escribe el navegador. */
const comoFolio = (html: string): string => arbol(html).innerHTML;

test.each(vectores.casos.map((c) => [c.nombre, c] as const))('%s', (_, c) => {
  const folio = arbol(c.despues);
  rastrearFormato(arbol(c.antes), folio, ANA, TS);
  expect(folio.innerHTML).toBe(comoFolio(c.sale.replaceAll('/&gt;', '&gt;'))); // Go escribe <img/>
  if (c.luego) folio.firstElementChild!.innerHTML = c.luego;
  for (const x of listTrackedChanges(folio))
    if (x.type === 'format') resolveTrackedChange(x, false);
  expect(folio.innerHTML).toBe(comoFolio(c.rechazado));
});

test('al deshacer con el navegador se va la marca, y al rehacer vuelve', () => {
  const folio = arbol('<p>Uno</p><p>Dos</p>');
  const era = folio.cloneNode(true) as HTMLElement;
  const p = folio.firstElementChild as HTMLElement;
  p.style.textAlign = 'center';
  rastrearFormato(era, folio, ANA, TS);
  const marcado = folio.innerHTML;
  expect(marcado).toContain('data-track-antes');
  p.style.textAlign = ''; // lo que deja el navegador: el atributo, vacío
  repasarFormatos(folio);
  expect(p.hasAttribute('data-track-antes')).toBe(false);
  p.style.textAlign = 'center';
  repasarFormatos(folio);
  expect(folio.innerHTML).toBe(marcado);
});
