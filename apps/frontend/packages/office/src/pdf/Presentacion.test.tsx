/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Presentar el PDF: las dos páginas mientras dura el efecto, una sola después, y las que se
 * pasan solas. Los efectos, en `efectosDePagina.test.ts`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, spyOn, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { docsT } from '../i18n';
import type { Pagina, Transicion } from './api';
import { Presentacion } from './Presentacion';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
let host: HTMLDivElement;
let ahora: number;
let fotogramas: Map<number, FrameRequestCallback>;
let espias: { mockRestore: () => void }[];

beforeEach(() => {
  ahora = 1000;
  fotogramas = new Map();
  let id = 0;
  espias = [
    spyOn(performance, 'now').mockImplementation(() => ahora),
    spyOn(globalThis, 'requestAnimationFrame').mockImplementation((f) => {
      fotogramas.set(++id, f);
      return id;
    }),
    spyOn(globalThis, 'cancelAnimationFrame').mockImplementation(
      (n) => void fotogramas.delete(n as unknown as number),
    ),
  ];
  host = document.createElement('div');
  document.body.appendChild(host);
});
afterEach(() => {
  act(() => render(null, host));
  document.body.innerHTML = '';
  for (const e of espias) e.mockRestore();
});

const presentar = (transiciones: (Transicion | undefined)[], svgs = [1, 2, 3]): void =>
  void act(() =>
    render(
      <Presentacion
        t={t}
        paginas={transiciones.map(
          (transicion, i) =>
            ({ numero: i + 1, ancho: 600, alto: 800, rotacion: 0, transicion }) as Pagina,
        )}
        svgs={Object.fromEntries(svgs.map((n) => [n, `<svg data-n="${n}"></svg>`]))}
        inicial={1}
        onPedir={() => undefined}
        onSalir={() => undefined}
      />,
      host,
    ),
  );
const capas = (): string[] =>
  [...document.querySelectorAll<HTMLElement>('[data-capa]')].map((e) => e.dataset['capa']!);
const capa = (n: number): HTMLElement => document.querySelector(`[data-capa="${n}"]`)!;
const tecla = (key: string): void =>
  void act(
    () =>
      void document
        .querySelector('[role="dialog"]')!
        .dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true })),
  );
const pasan = (ms: number): void =>
  void act(() => {
    ahora += ms;
    const pendientes = [...fotogramas.values()];
    fotogramas.clear();
    for (const f of pendientes) f(ahora);
  });

test('la página entra con su efecto, y al acabar queda ella sola y sin restos', () => {
  presentar([undefined, { estilo: 'Push', segundos: 2 }, undefined]);
  expect(capas()).toEqual(['1']);
  tecla('ArrowRight');
  expect(capas()).toEqual(['1', '2']);
  expect(capa(1).getAttribute('aria-hidden')).toBe('true');
  expect(capa(2).style.transform).toBe('translate(-100%, 0%) scale(1)');
  pasan(500);
  expect(capa(2).style.transform).toBe('translate(-75%, 0%) scale(1)');
  expect(capa(1).style.transform).toBe('translate(25%, 0%) scale(1)');
  pasan(1600);
  expect(capas()).toEqual(['2']);
  expect(capa(2).getAttribute('style')).toBeFalsy();
  tecla('ArrowRight'); // la tercera no dice nada
  expect(capas()).toEqual(['3']);
});

test('pasar a mitad de un efecto no espera a que acabe', () => {
  presentar([undefined, { estilo: 'Fade', segundos: 2 }, undefined]);
  tecla('ArrowRight');
  pasan(500);
  expect(capa(2).style.opacity).toBe('0.25');
  tecla('ArrowRight');
  expect(capas()).toEqual(['3']);
  expect(fotogramas.size).toBe(0);
});

test('sin dibujar todavía no hay efecto: no se anima un hueco', () => {
  presentar([undefined, { estilo: 'Fade', segundos: 2 }], [1]);
  tecla('ArrowRight');
  expect(capas()).toEqual(['2']);
});

test('con tiempo en pantalla pasa sola, y se puede parar', async () => {
  const espera = { espera: 0.02 };
  presentar([espera, espera, undefined]);
  for (let i = 0; i < 100 && capas()[0] !== '3'; i++) await act(() => Bun.sleep(10));
  expect(capas()).toEqual(['3']);
  tecla('Home');
  act(() =>
    document.querySelector<HTMLElement>(`[aria-label="${t('slides.presenter.pause')}"]`)!.click(),
  );
  await act(() => Bun.sleep(100));
  expect(capas()).toEqual(['1']);
  expect(document.querySelector(`[aria-label="${t('slides.presenter.resume')}"]`)).not.toBeNull();
});

test('el tiempo en pantalla cuenta desde que la página se ve entera', async () => {
  presentar([undefined, { estilo: 'Fade', segundos: 2, espera: 0.02 }, { espera: 0.02 }], [1, 2]);
  tecla('ArrowRight');
  await act(() => Bun.sleep(80));
  expect(capas()).toEqual(['1', '2']);
  pasan(2100);
  for (let i = 0; i < 100 && capas()[0] !== '3'; i++) await act(() => Bun.sleep(10));
  expect(capas()).toEqual(['3']); // que está sin dibujar
  tecla('Home');
  presentar([{ espera: 0.02 }, undefined], [2]);
  await act(() => Bun.sleep(80));
  expect(capas()).toEqual(['1']);
});

test('quien pide menos movimiento no ve efectos ni páginas que pasan solas', async () => {
  espias.push(
    spyOn(window, 'matchMedia').mockImplementation(
      (q) => ({ matches: q.includes('reduce') }) as MediaQueryList,
    ),
  );
  presentar([{ espera: 0.02 }, { estilo: 'Fade', segundos: 2, espera: 0.02 }]);
  await act(() => Bun.sleep(100));
  expect(capas()).toEqual(['1']);
  expect(document.querySelector(`[aria-label="${t('slides.presenter.pause')}"]`)).toBeNull();
  tecla('ArrowRight');
  expect(capas()).toEqual(['2']);
});
