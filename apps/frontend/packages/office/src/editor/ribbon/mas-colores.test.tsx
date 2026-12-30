/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Debajo de la paleta: un color escrito, el cuentagotas y los últimos de fuera de ella.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { docsT } from '../../i18n';
import { EditorI18nCtx } from '../context';
import { leerColores } from '../recuerdos';
import { CONTENT_PALETTE, RibbonColorSwatch } from './primitives';

if (typeof document === 'undefined') GlobalRegistrator.register();

const global = globalThis as { EyeDropper?: unknown };
let host: HTMLElement;
let elegidos: string[];

beforeEach(() => {
  localStorage.clear();
  elegidos = [];
  host = document.createElement('div');
  document.body.appendChild(host);
});

afterEach(() => {
  render(null, host);
  host.remove();
  delete global.EyeDropper;
  localStorage.clear();
});

/** Pinta la muestra (si no lo está) y abre su paleta. */
function abrir(): void {
  act(() => {
    render(
      <EditorI18nCtx.Provider value={docsT('es')}>
        <RibbonColorSwatch
          icon="textColor"
          label="Tinta"
          color="#0A0A0A"
          onPick={(c) => elegidos.push(c)}
        />
      </EditorI18nCtx.Provider>,
      host,
    );
  });
  act(() => host.querySelector<HTMLElement>('[aria-haspopup]')!.click());
}
const boton = (nombre: string): HTMLButtonElement | null =>
  host.querySelector(`button[aria-label="${nombre}"]`);

test('un color escrito se pone, cierra la paleta y se recuerda; lo que no es un color, no', () => {
  abrir();
  const campo = host.querySelector<HTMLInputElement>('input[type="text"], input:not([type])')!;
  const escribir = (v: string): void => {
    campo.value = v;
    act(() => void campo.dispatchEvent(new Event('change', { bubbles: true })));
  };
  escribir('azul');
  expect(elegidos).toEqual([]);
  expect(campo.value).toBe('#0A0A0A');
  escribir('0ea5e9');
  expect(elegidos).toEqual(['#0EA5E9']);
  expect(host.querySelector('[role="group"]')).toBeNull();
  expect(leerColores()).toEqual(['#0EA5E9']);

  abrir();
  act(() => boton('Color #0EA5E9')!.click());
  expect(elegidos).toEqual(['#0EA5E9', '#0EA5E9']);
});

test('los de la paleta no llenan los recientes, que son seis y el último va delante', () => {
  abrir();
  act(() => boton(`Color ${CONTENT_PALETTE[5]}`)!.click());
  expect(leerColores()).toEqual([]);
  for (const n of [1, 2, 3, 4, 5, 6, 7, 3]) {
    abrir();
    const color = host.querySelector<HTMLInputElement>('input[type="color"]')!;
    color.value = `#00000${n}`;
    act(() => void color.dispatchEvent(new Event('change', { bubbles: true })));
  }
  expect(leerColores()).toEqual([3, 7, 6, 5, 4, 2].map((n) => `#00000${n}`));
});

test('el cuentagotas solo sale donde lo hay, y con Escape no pone nada', async () => {
  abrir();
  expect(boton('Cuentagotas')).toBeNull();
  act(() => host.querySelector<HTMLElement>('[aria-haspopup]')!.click());

  let mirar: () => Promise<{ sRGBHex: string }> = () => Promise.reject(new Error('AbortError'));
  global.EyeDropper = class {
    open = (): Promise<{ sRGBHex: string }> => mirar();
  };
  abrir();
  await act(async () => boton('Cuentagotas')!.click());
  expect(elegidos).toEqual([]);
  mirar = () => Promise.resolve({ sRGBHex: '#a1b2c3' });
  await act(async () => boton('Cuentagotas')!.click());
  expect(elegidos).toEqual(['#A1B2C3']);
});
