/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las posiciones del campo en que se escribe, tal como lo dejan los navegadores: cada párrafo
 * puede ir detrás de un salto, de un BR o en su propio bloque.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { describe, expect, test } from 'bun:test';
import { SIN_MEDIR } from './letraDePagina';
import { leerEscrito, ponerEscrito, seleccionar, seleccionDe } from './textoEscrito';

if (typeof document === 'undefined') GlobalRegistrator.register();

const campo = (html: string): HTMLElement => {
  const el = document.createElement('div');
  el.contentEditable = 'plaintext-only';
  el.innerHTML = html;
  document.body.replaceChildren(el);
  return el;
};

describe('el cursor en el campo', () => {
  const formas: [string, string, string][] = [
    ['con saltos', '<span>1.\tuno\n2.\tdos</span>', '1.\tuno\n2.\tdos'],
    ['en bloques', '<span>1.\tuno</span><div><span>2.\tdos</span></div>', '1.\tuno\n2.\tdos'],
    ['todos en bloques', '<div>uno</div><div>dos</div><div>tres</div>', 'uno\ndos\ntres'],
    ['con BR', 'uno<br>dos<br>', 'uno\ndos'],
    ['un renglón vacío entre dos', '<div>uno</div><div><br></div><div>dos</div>', 'uno\n\ndos'],
    ['dos BR seguidos', 'uno<br><br>dos', 'uno\n\ndos'],
    ['acaba en uno vacío', 'uno<div><br></div>', 'uno\n'],
    ['con letras de dos', '<span>𝒜b</span><div>ñ𝒞</div>', '𝒜b\nñ𝒞'],
    ['vacío', '', ''],
  ];
  test.each(formas)('%s: donde se pone es donde está', (_, html, texto) => {
    const el = campo(html);
    expect(leerEscrito(el, { tamano: 10 }).texto).toBe(texto);
    const n = [...texto].length;
    for (let desde = 0; desde <= n; desde++)
      for (let hasta = desde; hasta <= n; hasta++) {
        seleccionar(el, desde, hasta);
        expect(seleccionDe(el)).toEqual([desde, hasta]);
      }
    seleccionar(el, Infinity, Infinity);
    expect(seleccionDe(el)?.[0]).toBeGreaterThanOrEqual(n);
  });

  test('detrás del tabulador de un punto que se acaba de abrir', () => {
    const el = campo('<span>1.\tuno</span><div><span>2.\t</span></div>');
    seleccionar(el, 10, 10);
    const s = document.getSelection()!;
    expect([s.anchorNode?.nodeValue, s.anchorOffset]).toEqual(['2.\t', 3]);
  });
});

test('lo subrayado y lo tachado no se juntan con lo que no lo está', () => {
  const el = campo('');
  const tramos = [
    { tamano: 10, subrayado: true, hasta: 2 },
    { tamano: 10, hasta: 3 },
    { tamano: 10, tachado: true, hasta: 5 },
  ];
  ponerEscrito(el, { texto: 'abcde', tramos }, SIN_MEDIR, (c) => c);
  expect(leerEscrito(el, { tamano: 10 }).tramos).toEqual(tramos);
});
