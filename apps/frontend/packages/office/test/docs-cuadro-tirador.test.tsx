/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El tirador de un cuadro de texto (CuadroOverlay.tsx): cuándo sale y qué manda. Dónde cae está en
 * docs-cuadros.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
if (!GlobalRegistrator.isRegistered) GlobalRegistrator.register();

import { afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { CuadroOverlay } from '../src/editor/canvas/CuadroOverlay';
import { setEditorRoot } from '../src/editor/canvas/exec';
import { PAGINA_POR_DEFECTO } from '../src/editor/pagedecor';
import type { EditorContext } from '../src/editor/types';
import { docsT } from '../src/i18n';

const CUADRO = '<div data-marco="" style="float:left;width:240px;"><p>nota</p></div><p>texto</p>';
let host: HTMLElement;
let mandado: string[];

async function montar(en: string, soloLectura = false): Promise<HTMLButtonElement | null> {
  mandado = [];
  const root = document.createElement('div');
  root.contentEditable = 'true';
  root.innerHTML = CUADRO;
  host = document.createElement('div');
  document.body.replaceChildren(root, host);
  setEditorRoot(root);
  document.getSelection()!.collapse(root.querySelector(en)!.firstChild, 0);
  const ctx = {
    t: docsT('es'),
    ui: { zoom: 100 },
    pageSetup: PAGINA_POR_DEFECTO,
    soloLectura,
    exec: (orden: string, valor?: string) => mandado.push(`${orden} ${valor}`),
  } as unknown as EditorContext;
  await act(() => render(<CuadroOverlay ctx={ctx} paginas={undefined} />, host));
  return host.querySelector('button');
}

afterEach(() => {
  render(null, host);
  setEditorRoot(null);
  document.body.replaceChildren();
});

test('sale con el cursor en un cuadro, y no fuera ni en solo lectura', async () => {
  expect((await montar('[data-marco] p'))?.getAttribute('aria-label')).toBe(
    docsT('es')('slides.box.move'),
  );
  expect(await montar('[data-marco] + p')).toBeNull();
  expect(await montar('[data-marco] p', true)).toBeNull();
});

test('las flechas lo mueven y las demás teclas no', async () => {
  const boton = (await montar('[data-marco] p'))!;
  const pulsar = (key: string): Promise<void> =>
    act(() => {
      boton.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true }));
    });
  await pulsar('a');
  await pulsar('Enter');
  expect(mandado).toEqual([]);
  await pulsar('ArrowDown');
  expect(mandado).toEqual(['textBoxMove 1,left,0,10']);
});

test('una pulsación sin arrastrar, o un arrastre cancelado, no lo mueve', async () => {
  const boton = (await montar('[data-marco] p'))!;
  boton.setPointerCapture = () => undefined;
  const mandar = (tipo: string, x: number): Promise<void> =>
    act(() => {
      boton.dispatchEvent(
        new PointerEvent(tipo, { clientX: x, clientY: x, button: 0, bubbles: true }),
      );
    });
  await mandar('pointerdown', 10);
  await mandar('pointerup', 10);
  await mandar('pointerdown', 10);
  await mandar('pointermove', 60);
  await mandar('pointercancel', 60);
  expect(mandado).toEqual([]);
  await mandar('pointerdown', 10);
  await mandar('pointermove', 60);
  await mandar('pointerup', 60);
  expect(mandado).toHaveLength(1);
});
