/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La letra capital de Docus, contra los vectores que comparte con la app nativa
 * (`vectores/docus-capital.json`).
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, test } from 'bun:test';
import vectores from './vectores/docus-capital.json';

if (typeof document === 'undefined') GlobalRegistrator.register();

const { exec, setEditorRoot } = await import('../src/editor/canvas/exec');
const { medidasDeCapital } = await import('../src/editor/canvas/capital');
const { borrarJuntoACuadro } = await import('../src/editor/canvas/cuadros');
const { moverHistoria } = await import('../src/editor/canvas/historia');
const { saneaHtmlDeDocumento } = await import('@sytue/ui');

function montar(html: string, en: number): HTMLElement {
  const root = document.createElement('div');
  root.contentEditable = 'true';
  root.innerHTML = html;
  document.body.replaceChildren(root);
  setEditorRoot(root);
  let n: Node = root.querySelectorAll('p,h2')[en]!;
  while (n.firstChild) n = n.firstChild;
  document.getSelection()!.collapse(n, 0);
  return root;
}

afterEach(() => {
  setEditorRoot(null);
  document.body.replaceChildren();
});

test.each(vectores.medidas)('$renglones renglones de $renglon px', (m) => {
  expect(medidasDeCapital(m.cuerpo, m.renglon, m.renglones)).toEqual({
    letra: m.letra,
    caja: m.caja,
  });
});

for (const v of vectores.ordenes) {
  test(v.que, () => {
    const root = montar(v.html, v.en);
    exec('dropCap', v.valor);
    expect(root.innerHTML).toBe(v.queda);
    expect(saneaHtmlDeDocumento(v.queda)).toBe(v.queda);
    if (v.html === v.queda) return;
    moverHistoria(root, false);
    expect(root.innerHTML).toBe(v.html);
  });
}

for (const v of vectores.teclas) {
  test(v.que, () => {
    const root = montar(v.html, v.en);
    expect(borrarJuntoACuadro(root, v.tecla === 'Backspace')).toBe(true);
    expect(root.innerHTML).toBe(v.queda);
  });
}
