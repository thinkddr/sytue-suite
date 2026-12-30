/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La sangría de Docus —la cinta y la regla—, con los vectores que comparte con la app nativa
 * (`vectores/docus-sangria.json`), y su marca con el control de cambios.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import vectores from './vectores/docus-sangria.json';

if (!GlobalRegistrator.isRegistered) GlobalRegistrator.register();

const { exec, resolveTrackedChanges, setEditorRoot, setRastreo, setTrackAuthor } =
  await import('../src/editor/canvas/exec');
const { moverHistoria } = await import('../src/editor/canvas/historia');
const { margenIzquierdo } = await import('../src/editor/canvas/sangria');
const { Ruler } = await import('../src/editor/canvas/Ruler');
const { listTrackedChanges } = await import('../src/editor/trackchanges');
const { docsT } = await import('../src/i18n');

const BLOQUE = 'p,h1,h2,h3,h4,h5,h6,blockquote,li,td,th';

function montar(html: string): HTMLElement {
  const root = document.createElement('div');
  root.contentEditable = 'true';
  root.innerHTML = html;
  document.body.replaceChildren(root);
  setEditorRoot(root);
  return root;
}
/** Los textos con que empieza cada bloque. */
function textos(root: HTMLElement): Text[] {
  const w = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
  const de = new Map<Element | null, Text>();
  for (let n = w.nextNode(); n; n = w.nextNode()) {
    const b = n.parentElement!.closest(BLOQUE);
    if (!de.has(b)) de.set(b, n as Text);
  }
  return [...de.values()];
}

function elegir(root: HTMLElement, desde: number, hasta: number): void {
  const r = document.createRange();
  r.setStart(textos(root)[desde]!, 0);
  r.setEnd(textos(root)[hasta]!, 1);
  const sel = document.getSelection()!;
  sel.removeAllRanges();
  sel.addRange(r);
}
const cambios = (root: HTMLElement): string[] =>
  listTrackedChanges(root).map((c) => `${c.type} ${c.text}`);

afterEach(() => {
  setRastreo(false);
  setTrackAuthor(null);
  setEditorRoot(null);
  document.body.replaceChildren();
});

test.each(vectores.casos.map((c) => [c.nombre, c] as const))('%s', (_, c) => {
  const root = montar(c.antes);
  elegir(root, c.desde, c.hasta);
  const bloque = textos(root)[c.desde]!.parentElement!.closest<HTMLElement>(BLOQUE)!;
  expect(margenIzquierdo(bloque, root)).toBe(c.margen);
  exec('menos' in c && c.menos ? 'outdent' : 'indent');
  expect(root.innerHTML).toBe(c.sale);
  expect(document.getSelection()!.toString()).not.toBe(''); // lo elegido lo sigue estando
  if (c.sale === c.antes) return;
  moverHistoria(root);
  expect(root.innerHTML).toBe(c.antes);
});

test('con el control de cambios queda marcada, también la de varios párrafos', () => {
  const root = montar('<p>Uno</p><p>Dos</p>');
  setTrackAuthor({ name: 'Ana', id: 'ana' });
  setRastreo(true);
  elegir(root, 0, 1);
  exec('indent');
  expect(cambios(root)).toEqual(['format Uno', 'format Dos']);
  resolveTrackedChanges(false);
  expect(root.innerHTML).toBe('<p>Uno</p><p>Dos</p>');
});

test('la regla mueve el párrafo de una sola vez, con su deshacer y su marca', async () => {
  const antes =
    '<blockquote style="margin: 0 0 0 40px; border: none; padding: 0px;"><p>Uno</p></blockquote>';
  const root = montar(antes);
  setTrackAuthor({ name: 'Ana', id: 'ana' });
  setRastreo(true);
  elegir(root, 0, 0);
  const host = document.createElement('div');
  document.body.append(host);
  const ctx = {
    kind: 'document',
    locale: 'es',
    t: docsT('es'),
    contentEpoch: 1,
    pageSetup: { margin: 96, landscape: false },
    ui: { zoom: 100, ruler: true },
  } as unknown as Parameters<typeof Ruler>[0]['ctx'];
  await act(() => render(<Ruler ctx={ctx} />, host));
  let avisos = 0;
  root.addEventListener('input', () => (avisos += 1));
  const francesa = host.querySelectorAll<HTMLElement>('[role="slider"]')[1]!;
  await act(() => {
    francesa.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowRight', bubbles: true }));
  });
  const p = root.querySelector('p')!;
  expect(p.style.marginLeft).toBe('49px'); // 40 y un paso de 0,25 cm
  expect(root.querySelector('blockquote')).toBeNull();
  expect(cambios(root)).toEqual(['format Uno']);
  expect(avisos).toBeGreaterThan(0);
  moverHistoria(root);
  expect(root.innerHTML).toBe(antes);
  await act(() => render(null, host));
});
