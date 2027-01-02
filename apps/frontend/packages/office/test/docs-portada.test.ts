/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las portadas de Docus, contra los vectores que comparte con la app nativa
 * (`vectores/docus-portadas.json`).
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, test } from 'bun:test';
import vectores from './vectores/docus-portadas.json';

if (typeof document === 'undefined') GlobalRegistrator.register();

const { exec, setEditorRoot } = await import('../src/editor/canvas/exec');
const { PORTADAS, tienePortada } = await import('../src/editor/canvas/portada');
const { moverHistoria } = await import('../src/editor/canvas/historia');
const { saneaHtmlDeDocumento } = await import('@sytue/ui');

function montar(html: string): HTMLElement {
  const root = document.createElement('div');
  root.contentEditable = 'true';
  root.innerHTML = html;
  document.body.replaceChildren(root);
  setEditorRoot(root);
  document.getSelection()!.collapse(root.querySelector('p,h1')!, 0);
  return root;
}

afterEach(() => {
  setEditorRoot(null);
  document.body.replaceChildren();
});

for (const v of vectores) {
  test(v.que, () => {
    const root = montar(v.html);
    exec('coverPage', typeof v.valor === 'string' ? v.valor : JSON.stringify(v.valor));
    expect(root.innerHTML).toBe(v.queda);
    expect(tienePortada(root)).toBe(typeof v.valor !== 'string');
    expect(saneaHtmlDeDocumento(v.queda)).toBe(v.queda);
    moverHistoria(root, false);
    expect(root.innerHTML).toBe(v.html);
  });
}

test('un diseño que no existe o un valor roto no cambian nada', () => {
  const root = montar('<p>Uno</p>');
  for (const valor of ['{"id":"otra"}', '{', '']) exec('coverPage', valor);
  expect(root.innerHTML).toBe('<p>Uno</p>');
});

test('cada diseño tiene su miniatura dentro de la hoja y todos sus huecos', () => {
  expect(new Set(PORTADAS.map((p) => p.id)).size).toBe(PORTADAS.length);
  for (const p of PORTADAS) {
    for (const [x, y, w, h] of p.dibujo) expect(x + w <= 52 && y + h <= 68).toBe(true);
    for (const k of ['titulo', 'subtitulo', 'autor', 'fecha', 'organizacion'])
      expect(p.html.split(`{${k}}`)).toHaveLength(2);
  }
});
