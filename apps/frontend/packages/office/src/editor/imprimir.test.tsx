/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Imprimir la presentación»: Ctrl+P lo abre solo donde hay diálogo propio, y lo elegido viaja en
 * la descarga y en la impresión.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { useState } from 'preact/hooks';
import { act } from 'preact/test-utils';
import { docsT } from '../i18n';
import { useAtajosDelEditor } from './atajos';
import { EditorI18nCtx } from './context';
import { ImprimirDialog } from './layout/ImprimirDialog';
import { getSlidesMeta, publicarMetaDiapos } from './slides/mando';
import type { EditorContext, EditorUi } from './types';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
let host: HTMLElement;
function montar(vista: preact.ComponentChild): void {
  document.body.innerHTML = '';
  host = document.createElement('div');
  document.body.appendChild(host);
  act(() => render(vista, host));
}
afterEach(() => act(() => render(null, host)));

test('Ctrl+P abre el diálogo en Diapos y se le deja al navegador en los demás', () => {
  let ui: EditorUi;
  const Editor = ({ imprime }: { imprime: boolean }) => {
    const [estado, setEstado] = useState({ zoom: 100, panel: null } as EditorUi);
    ui = estado;
    useAtajosDelEditor(() => undefined, setEstado, imprime);
    return null;
  };
  for (const imprime of [false, true]) {
    montar(<Editor imprime={imprime} />);
    const e = new KeyboardEvent('keydown', { key: 'p', ctrlKey: true, cancelable: true });
    act(() => void window.dispatchEvent(e));
    expect(e.defaultPrevented).toBe(imprime);
    expect(ui!.imprimir === true).toBe(imprime);
  }
});

test('lo elegido viaja al descargar y al imprimir, y el diálogo se cierra', async () => {
  const hecho: unknown[] = [];
  const ctx = (connection: string) =>
    ({
      t,
      connection,
      setUi: (p: Partial<EditorUi>) => hecho.push(p),
      exportAs: async (...a: unknown[]) => void hecho.push(['pdf', ...a]),
      print: async (r: unknown) => void hecho.push(['print', r]),
    }) as unknown as EditorContext;
  const poner = (connection: string) =>
    montar(
      <EditorI18nCtx.Provider value={t}>
        <ImprimirDialog ctx={ctx(connection)} />
      </EditorI18nCtx.Provider>,
    );
  const boton = (rotulo: string) =>
    [...document.querySelectorAll('button')].find((b) => b.textContent === rotulo)!;

  poner('online');
  const select = document.querySelector('select')!;
  expect([...select.options].map((o) => o.textContent)).toEqual([
    'Una diapositiva por página',
    'La diapositiva con las notas del orador',
    'Diapositivas por página: 2',
    'Diapositivas por página: 3, con líneas para escribir',
    'Diapositivas por página: 4',
    'Diapositivas por página: 6',
    'Diapositivas por página: 9',
  ]);
  act(() => {
    select.value = '6';
    select.dispatchEvent(new Event('change', { bubbles: true }));
  });
  await act(async () => boton('Imprimir').click());
  expect(hecho).toEqual([['print', { layout: '6' }], { imprimir: false }]);

  hecho.length = 0;
  poner('online');
  await act(async () => boton('Descargar como PDF').click());
  expect(hecho).toEqual([['pdf', 'pdf', false, {}], { imprimir: false }]);

  // La casilla de las ocultas, solo si hay alguna que se salte al presentar.
  expect(document.querySelector('input[type=checkbox]')).toBeNull();
  const meta = getSlidesMeta();
  publicarMetaDiapos({ ...meta, skipsHidden: true });
  hecho.length = 0;
  poner('online');
  const casilla = document.querySelector<HTMLInputElement>('input[type=checkbox]')!;
  expect(casilla.closest('label')!.textContent).toBe('Incluir las diapositivas ocultas');
  act(() => casilla.click());
  await act(async () => boton('Descargar como PDF').click());
  expect(hecho).toEqual([['pdf', 'pdf', false, { hidden: true }], { imprimir: false }]);
  publicarMetaDiapos(meta);

  poner('offline');
  expect(boton('Imprimir').disabled).toBe(true);
  expect(boton('Descargar como PDF').disabled).toBe(true);
});
