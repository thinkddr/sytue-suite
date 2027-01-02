/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Qué lee «Leer en voz alta» de un documento, y desde dónde.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, test } from 'bun:test';

if (typeof document === 'undefined') GlobalRegistrator.register();
const { loQueSeLee } = await import('../src/editor/LecturaDeDocus');
const { rangoDe } = await import('../src/editor/canvas/parrafos');

const folio = (html: string): HTMLElement => {
  const root = document.createElement('div');
  root.innerHTML = html;
  document.body.append(root);
  return root;
};
const cursorEn = (n: Node, letra: number): void => {
  const r = document.createRange();
  r.setStart(n, letra);
  r.collapse(true);
  document.getSelection()!.removeAllRanges();
  document.getSelection()!.addRange(r);
};
afterEach(() => {
  document.getSelection()!.removeAllRanges();
  document.body.innerHTML = '';
});

test('se lee el texto, sin encabezados, notas ni lo tachado', () => {
  const root = folio(
    '<div data-doc-header="">Encabezado</div><h1>Título</h1>' +
      '<p>Con <b>negrita</b> y <del data-track="1">lo de antes</del>lo nuevo.</p><p><br></p><p>  </p>' +
      '<ul><li>Uno<ul><li>Dentro</li></ul></li></ul><table><tbody><tr><td>A</td><td>B</td></tr></tbody></table>' +
      '<section data-footnotes=""><ol><li>Una nota</li></ol></section>',
  );
  const { parrafos, desde } = loQueSeLee(root);
  expect(parrafos.map((p) => p.texto)).toEqual([
    'Título',
    'Con negrita y lo nuevo.',
    'Uno',
    'Dentro',
    'A',
    'B',
  ]);
  expect(desde).toBe(0);
  // Lo que se marca es lo que se dice, aunque pase por varias letras.
  expect(rangoDe(parrafos[1]!, 0, 11).cloneContents().textContent).toBe('Con negrita');
});

test('se empieza por el cursor, y detrás del último párrafo por el principio', () => {
  const root = folio('<p>Uno dos</p><p><b>Tres</b> cuatro</p><p></p>');
  const donde = (n: Node, letra: number) => {
    cursorEn(n, letra);
    const { desde, letra: l } = loQueSeLee(root);
    return [desde, l];
  };
  const [uno, dos, nada] = [...root.children] as [Element, Element, Element];
  expect(donde(uno.firstChild!, 4)).toEqual([0, 4]);
  expect(donde(dos.lastChild!, 3)).toEqual([1, 7]);
  expect(donde(uno.firstChild!, 7)).toEqual([1, 0]); // al final de uno, el siguiente
  expect(donde(nada, 0)).toEqual([0, 0]);
  cursorEn(document.body, 0);
  expect(loQueSeLee(root).desde).toBe(0);
});
