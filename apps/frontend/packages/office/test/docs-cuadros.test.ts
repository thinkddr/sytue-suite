/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los cuadros de texto de Docus, contra los vectores que comparten con la app nativa
 * (`vectores/docus-cuadro-texto.json`).
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, test } from 'bun:test';
import type { Flecha } from '../src/editor/canvas/sitioDeCuadro';
import vectores from './vectores/docus-cuadro-texto.json';

if (typeof document === 'undefined') GlobalRegistrator.register();

const { exec, setEditorRoot } = await import('../src/editor/canvas/exec');
const { borrarJuntoACuadro, huellaDeCuadro, leerCuadro } =
  await import('../src/editor/canvas/cuadros');
const { moverHistoria } = await import('../src/editor/canvas/historia');
const { elegirSitio } = await import('../src/editor/canvas/sitioDeCuadro');
const { saneaHtmlDeDocumento } = await import('@sytue/ui');

function montar(html: string): HTMLElement {
  const root = document.createElement('div');
  root.contentEditable = 'true';
  root.innerHTML = html;
  document.body.replaceChildren(root);
  setEditorRoot(root);
  return root;
}
const parrafo = (root: HTMLElement, i: number): Element =>
  root.querySelectorAll('p,h2,[data-doc-header]')[i]!;

afterEach(() => {
  setEditorRoot(null);
  document.body.replaceChildren();
});

for (const v of vectores.ordenes) {
  test(`${v.orden}: ${v.que}`, () => {
    const root = montar(v.html);
    const a = parrafo(root, v.en);
    const sel = document.getSelection()!;
    sel.collapse(a.firstChild, 0);
    if (v.hasta !== undefined) {
      const r = document.createRange();
      r.setStart(a.firstChild!, 0);
      r.setEnd(parrafo(root, v.hasta).firstChild!, 1);
      sel.removeAllRanges();
      sel.addRange(r);
    }
    exec(v.orden as Parameters<typeof exec>[0], v.valor);
    expect(root.innerHTML).toBe(v.queda);
    // Lo que se guarda pasa por el saneado, y ahí no se puede perder el marco.
    expect(saneaHtmlDeDocumento(v.queda)).toBe(v.queda);
    if (v.html === v.queda) return;
    moverHistoria(root, false);
    expect(root.innerHTML).toBe(v.html);
  });
}

for (const v of vectores.teclas) {
  test(`${v.tecla}: ${v.que}`, () => {
    const root = montar(v.html);
    const p = parrafo(root, v.en);
    const atras = v.tecla === 'Backspace';
    document.getSelection()!.collapse(p.firstChild, atras ? 0 : (p.textContent?.length ?? 0));
    expect(borrarJuntoACuadro(root, atras)).toBe(true);
    expect(root.innerHTML).toBe(v.queda);
  });
}

test('lejos de un cuadro, la tecla es del navegador', () => {
  const root = montar('<p>10</p><p>2</p><div data-marco=""><p>30</p></div><p>4</p>');
  const sel = document.getSelection()!;
  sel.collapse(parrafo(root, 1).firstChild, 0);
  expect(borrarJuntoACuadro(root, true)).toBe(false);
  sel.collapse(parrafo(root, 2).firstChild, 1);
  expect(borrarJuntoACuadro(root, true)).toBe(false);
  expect(borrarJuntoACuadro(root, false)).toBe(false);
});

test('la cinta sabe cómo es el cuadro del cursor', () => {
  const root = montar(vectores.ordenes[4]!.html);
  document.getSelection()!.collapse(parrafo(root, 0).firstChild, 0);
  expect(huellaDeCuadro()).not.toBe('');
  expect(leerCuadro(root.firstElementChild!)).toEqual({
    lado: 'right',
    ancho: 240,
    fondo: '',
    borde: '#64748b',
  });
  document.getSelection()!.collapse(parrafo(root, 1).firstChild, 0);
  expect(huellaDeCuadro()).toBe('');
});

for (const v of vectores.sitios) {
  test(`dónde cae: ${v.que}`, () => {
    const vecinos = v.vecinos.map(([i, arriba, abajo, aire, conTexto]) => ({
      i: Number(i),
      arriba: Number(arriba),
      abajo: Number(abajo),
      aire: Number(aire),
      conTexto: conTexto === true,
      x: 96,
      ancho: 602,
    }));
    const paginas = v.paginas.map(([y, arriba, abajo]) => ({
      y: y!,
      arriba: arriba!,
      abajo: abajo!,
    }));
    const flecha = v.flecha as Flecha | undefined;
    expect(elegirSitio({ ...v, vecinos, paginas, desde: v.desde ?? v.y, flecha })).toBe(v.queda);
  });
}
