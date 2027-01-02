/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El resplandor, los bordes suaves y el reflejo: cómo se eligen, se guardan y se pintan en Diapos y en Calcus.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { docsT } from '../../i18n';
import { EditorI18nCtx } from '../context';
import { sanitizeFigure } from '../sheets/figuras';
import type { SlideBox } from '../types';
import { FormaSvg, ImagenCaja } from './caja';
import { copiarFormato, estiloContenido, pegarFormato } from './estilo';
import { ObjetoPanel } from './ObjetoPanel';
import { renderBox } from './SlidesCanvas';

if (typeof document === 'undefined') GlobalRegistrator.register();

let host: HTMLElement;
let caja: SlideBox;

beforeEach(() => {
  caja = { id: 'a', x: 0, y: 0, w: 50, h: 50, html: '', kind: 'shape', shape: 'star' };
  host = document.createElement('div');
  document.body.appendChild(host);
});
afterEach(() => {
  render(null, host);
  host.remove();
});

const nada = (): void => {};
function pintar(): void {
  act(() => {
    render(
      <EditorI18nCtx.Provider value={docsT('es')}>
        <ObjetoPanel
          box={caja}
          conn={null}
          conEnlace={false}
          onChange={(c) => {
            caja = { ...caja, ...c } as SlideBox;
          }}
          onFlip={nada}
          onCrop={nada}
          onReplace={nada}
        />
      </EditorI18nCtx.Provider>,
      host,
    );
  });
}
function elegir(rotulo: string, valor: string): void {
  act(() => {
    const s = [...host.querySelectorAll('label')]
      .find((l) => l.textContent?.startsWith(rotulo))!
      .querySelector('select')!;
    s.value = valor;
    s.dispatchEvent(new Event('change', { bubbles: true }));
  });
  pintar();
}
const deColor = (): Element | null => host.querySelector('button[aria-label="Resplandor: Color"]');

const base = { id: 'f', kind: 'shape', shape: 'rect', x: 0, y: 0, w: 90, h: 60 };

test('se elige cuánto, y el color sale entonces', () => {
  pintar();
  expect(deColor()).toBeNull();
  elegir('Resplandor', '8');
  expect(caja.glow).toBe('8 #2563EB');
  expect(deColor()).not.toBeNull();
  elegir('Bordes suaves', '6');
  expect(caja.soft).toBe(6);
  elegir('Reflejo', '55 4');
  expect(caja.reflect).toBe('55 4');
  elegir('Sombra interior', '5 4 45');
  elegir('Bisel', 'angle 6');
  expect([caja.inner, caja.bevel]).toEqual(['5 4 45', 'angle 6']);
  caja = { ...caja, inner: '7 2 30' }; // la de un fichero, que no está en la lista
  pintar();
  expect(host.textContent).toContain('2 px · 30°');
  elegir('Sombra interior', '');
  elegir('Bisel', '');
  expect('inner' in caja && caja.inner).toBeFalsy();
  elegir('Resplandor', '');
  expect(caja.glow).toBeUndefined();
  caja = { ...caja, kind: 'text' };
  pintar();
  expect(host.textContent).not.toContain('Bordes suaves'); // solo las formas y las imágenes
});

test('se pintan juntos y en su orden, con el filtro al lado', () => {
  const b: SlideBox = { ...caja, glow: '8 #2563EB', soft: 6, shadow: true };
  expect(estiloContenido(b).filter).toBe(
    'url(#suave-6) drop-shadow(0 0 4px #2563EB) drop-shadow(0 0 4px #2563EB) drop-shadow(0 4px 4px #0A0A0A59)',
  );
  expect(estiloContenido({ ...b, kind: 'text' }).filter).toBe('drop-shadow(0 4px 4px #0A0A0A59)');
  for (const dibujo of [
    <FormaSvg key="f" b={b} w={90} h={60} style={{}} />,
    <ImagenCaja
      key="i"
      box={{ ...b, kind: 'image', src: 'x' } as SlideBox}
      w={9}
      h={6}
      style={{}}
    />,
  ]) {
    act(() => render(dibujo, host));
    expect(host.innerHTML).toContain('id="suave-6"');
  }
  act(() => render(<FormaSvg b={caja} w={90} h={60} style={{}} />, host));
  expect(host.innerHTML).not.toContain('suave-');
});

test('Calcus los sanea y «Copiar formato» los lleva entre formas e imágenes', () => {
  const f = sanitizeFigure({ ...base, glow: '8 #2563eb', soft: 90, reflect: '055 04' } as never)!;
  expect([f.glow, f.soft, f.reflect]).toEqual(['8 #2563EB', 50, '55 4']);
  const mala = sanitizeFigure({ ...base, glow: '8 url(x)', soft: '6', reflect: 55 } as never)!;
  expect([mala.glow, mala.soft, mala.reflect]).toEqual([undefined, undefined, undefined]);
  const de = copiarFormato({ ...caja, glow: '8 #2563EB', soft: 6, reflect: '55 4' });
  expect(pegarFormato({ ...caja, kind: 'image' }, de)).toMatchObject({
    glow: '8 #2563EB',
    soft: 6,
    reflect: '55 4',
  });
  expect(pegarFormato({ ...caja, kind: 'text' }, de).glow).toBeUndefined();
});

test('la sombra interior y el bisel van en un filtro, antes que los bordes suaves', () => {
  const b: SlideBox = { ...caja, inner: '5 4 45', bevel: 'circle 6', soft: 3 };
  expect(estiloContenido(b).filter).toBe('url(#dentro-5-4-45-circle-6) url(#suave-3)');
  act(() => render(<FormaSvg b={b} w={90} h={60} style={estiloContenido(b)} />, host));
  expect([...host.querySelectorAll('filter')].map((f) => f.id)).toEqual([
    'dentro-5-4-45-circle-6',
    'suave-3',
  ]);
  const f = sanitizeFigure({ ...base, inner: '05 4 45', bevel: 'round 6' } as never)!;
  expect([f.inner, f.bevel]).toEqual(['5 4 45', undefined]);
  expect(pegarFormato({ ...caja }, copiarFormato(b))).toMatchObject({ inner: '5 4 45' });
});

test('el reflejo es otra copia, con su texto y sin los halos ni la escritura', () => {
  const b: SlideBox = { ...caja, html: '<p>Hola</p>', reflect: '55 4', shadow: true, soft: 6 };
  act(() => render(renderBox(docsT('es'), b, 540), host));
  const copia = host.querySelector<HTMLElement>('[data-reflejo]')!;
  expect(copia.style.top).toBe('calc(100% + 4px)');
  expect(copia.textContent).toBe('Hola');
  expect(copia.innerHTML).toContain('url(#suave-6)');
  expect(copia.innerHTML).not.toContain('drop-shadow');
  expect(host.innerHTML).toContain('drop-shadow');
  expect(copia.querySelector('[contenteditable="true"]')).toBeNull();
  act(() => render(renderBox(docsT('es'), { ...b, kind: 'text' }, 540), host)); // un texto no lo lleva
  expect(host.querySelector('[data-reflejo]')).toBeNull();
});
