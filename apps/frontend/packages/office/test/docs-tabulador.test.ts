/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La tecla Tab de Docus, con los vectores que comparte con la app nativa
 * (`vectores/docus-tabulador.json`), y su marca con el control de cambios.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, test } from 'bun:test';
import vectores from './vectores/docus-tabulador.json';

if (!GlobalRegistrator.isRegistered) GlobalRegistrator.register();

const { setEditorRoot } = await import('../src/editor/canvas/exec');
const { moverHistoria } = await import('../src/editor/canvas/historia');
const { teclaTab } = await import('../src/editor/canvas/teclaTab');

const BLOQUE = 'p,h1,h2,h3,h4,h5,h6,blockquote,li,td,th';

function montar(html: string): HTMLElement {
  const root = document.createElement('div');
  root.contentEditable = 'true';
  root.innerHTML = html;
  document.body.replaceChildren(root);
  setEditorRoot(root);
  return root;
}

/** El sitio [bloque de texto, posición] del folio, contando los blancos como se ven. */
function sitio(root: HTMLElement, [bloque, pos]: readonly number[]): [Node, number] {
  const w = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
  const bloques = new Map<Element | null, Text[]>();
  for (let n = w.nextNode(); n; n = w.nextNode()) {
    const b = n.parentElement!.closest(BLOQUE);
    bloques.set(b, [...(bloques.get(b) ?? []), n as Text]);
  }
  let quedan = pos!;
  const textos = [...bloques.values()][bloque!]!;
  for (const t of textos) {
    if (quedan <= t.length) return [t, quedan];
    quedan -= t.length;
  }
  return [textos.at(-1)!, textos.at(-1)!.length];
}

function elegir(root: HTMLElement, desde: readonly number[], hasta: readonly number[]): void {
  document.getSelection()!.setBaseAndExtent(...sitio(root, desde), ...sitio(root, hasta));
}

afterEach(() => {
  setEditorRoot(null);
  document.body.replaceChildren();
});

test.each(vectores.casos.map((c) => [c.nombre, c] as const))('%s', (_, c) => {
  const root = montar(c.antes);
  elegir(root, c.desde, c.hasta);
  expect(teclaTab(root, 'atras' in c && c.atras === true, false)).toBe(true);
  expect(root.innerHTML).toBe(c.sale);
  expect(document.getSelection()!.toString()).toBe(c.elegido);
  if (c.sale === c.antes || c.antes.includes('<table')) return; // las filas las deshace el folio
  moverHistoria(root);
  expect(root.innerHTML).toBe(c.antes);
});

test('en el encabezado no hace nada, pero no se va del texto', () => {
  const html = '<div data-doc-header="">Cabecera</div><p>Uno</p>';
  const root = montar(html);
  document.getSelection()!.collapse(root.firstChild!.firstChild, 2);
  expect(teclaTab(root, false, false)).toBe(true);
  expect(root.innerHTML).toBe(html);
});

test('con el control de cambios, el tabulador queda insertado', () => {
  const root = montar('<p>hola</p>');
  elegir(root, [0, 2], [0, 2]);
  teclaTab(root, false, true);
  expect(root.querySelector('ins[data-track]')?.textContent).toBe('\t');
  expect(root.textContent).toBe('ho\tla');
});
