/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El relleno degradado: su sección en la paleta de una forma y cómo lo pintan y lo guardan los tres
 * editores.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { pinturaDe } from '@sytue/escena';
import { docsT } from '../../i18n';
import { EditorI18nCtx } from '../context';
import { sanitizeShapeConfig, shapeSvg } from '../docblocks';
import { sanitizeFigure, tintaDe } from '../sheets/figuras';
import { FormaSvg } from '../slides/caja';
import { rellenoDe } from '../slides/fondos';
import { tintaDeForma } from '../slides/textoForma';
import type { SlideBox } from '../types';
import { RibbonColorSwatch } from './primitives';

if (typeof document === 'undefined') GlobalRegistrator.register();

let host: HTMLElement;
let relleno: string;

beforeEach(() => {
  relleno = '#2563EB';
  host = document.createElement('div');
  document.body.appendChild(host);
});
afterEach(() => {
  render(null, host);
  host.remove();
});

function pintar(): void {
  act(() => {
    render(
      <EditorI18nCtx.Provider value={docsT('es')}>
        <RibbonColorSwatch
          icon="rect"
          label="Relleno"
          color={relleno}
          onPick={(c) => {
            relleno = c;
          }}
          degradados
        />
      </EditorI18nCtx.Provider>,
      host,
    );
  });
}
const boton = (rotulo: string): HTMLButtonElement =>
  host.querySelector<HTMLButtonElement>(`button[aria-label="${rotulo}"]`)!;
/** El campo con ese rótulo; el de escribir, si es un color. */
const campo = (rotulo: string): HTMLInputElement =>
  [...host.querySelectorAll('label')]
    .find((l) => l.textContent?.includes(rotulo))!
    .querySelector<HTMLInputElement>('input:not([type="color"])')!;
function escribir(rotulo: string, valor: string): void {
  act(() => {
    const c = campo(rotulo);
    c.value = valor;
    c.dispatchEvent(new Event('change', { bubbles: true }));
  });
  pintar();
}

test('se pone hacia un lado, se le cambian los colores y el ángulo, y un color lo quita', () => {
  pintar();
  act(() => boton('Relleno').click());
  expect(host.textContent).not.toContain('Color inicial');
  act(() => boton('Hacia abajo').click());
  expect(relleno).toBe('linear:90:#2563EB@0,#A8C1F7@100');
  pintar(); // y la paleta sigue abierta
  expect(boton('Hacia abajo').getAttribute('aria-pressed')).toBe('true');
  escribir('Color final', '#7c3aed');
  escribir('Ángulo', '30');
  expect(relleno).toBe('linear:30:#2563EB@0,#7C3AED@100');
  act(() => boton('Desde el centro').click());
  expect(relleno).toBe('radial:#2563EB@0,#7C3AED@100');
  pintar();
  expect(host.textContent).not.toContain('Ángulo');
  act(() => boton('Color #0A0A0A').click());
  expect(relleno).toBe('#0A0A0A');
});

test('los tres editores lo guardan y lo pintan, y su texto se lee', () => {
  const d = 'linear:45:#0A0A0A@0,#1E3A8A@100';
  act(() => {
    render(<FormaSvg b={{ shape: 'star', fill: d }} w={100} h={80} style={{}} />, host);
  });
  expect(host.innerHTML).toContain(`fill="${pinturaDe(d)}"`);
  expect(host.innerHTML).toContain('stop-color="#1E3A8A"');
  expect(tintaDeForma(d, '#0A0A0A')).toBe('#FFFFFF');
  expect(rellenoDe({ kind: 'shape', shape: 'rect', fill: d } as SlideBox)).toBe('#14224A');

  const base = { id: 'a', kind: 'shape', shape: 'rect', x: 0, y: 0, w: 90, h: 60 };
  const fig = sanitizeFigure({ ...base, fill: d.toLowerCase() } as never)!;
  expect(fig.fill).toBe(d);
  expect(tintaDe(fig)).toBe('#FFFFFF');
  expect(sanitizeFigure({ ...base, fill: 'linear:45:url(x)' } as never)!.fill).toBeUndefined();

  const svg = shapeSvg(sanitizeShapeConfig({ shape: 'ellipse', fill: d, text: 'Hola' }));
  expect(svg).toContain(`<defs><linearGradient id="${pinturaDe(d).slice(5, -1)}"`);
  expect(svg).toContain(`fill="${pinturaDe(d)}"`);
  expect(svg).toContain('color:#FFFFFF');
  expect(shapeSvg(sanitizeShapeConfig({ shape: 'line', fill: d }))).not.toContain('<defs>');
});
