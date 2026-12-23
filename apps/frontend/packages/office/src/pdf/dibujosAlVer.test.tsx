/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los dibujos de las páginas que se ven: un lote cada vez, y al llegar, lo que se vea entonces.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { useLayoutEffect } from 'preact/hooks';
import { act } from 'preact/test-utils';
import { useDibujosAlVer, type PaginaQueSeVe } from './dibujosAlVer';

if (typeof document === 'undefined') GlobalRegistrator.register();

type Pintadas = Record<string, string>;
let pedidas: { que: string; llega: (p: Pintadas) => void; falla: () => void }[] = [];
const dibujar = (paginas: string, escala: number) =>
  new Promise<{ paginas: Pintadas }>((llega, falla) => {
    pedidas.push({
      que: `${paginas}@${escala}`,
      llega: (p) => llega({ paginas: p }),
      falla: () => falla(new Error('no')),
    });
  });
const que = () => pedidas.map((p) => p.que);
/** Uno pintado a esos píxeles por punto: el que se vuelve a pedir al ampliar. */
const pintado = (densidad: number) => `<svg><image data-mapa="${densidad}"/></svg>`;

let hay: ReturnType<typeof useDibujosAlVer>;
function Vista({ seVen }: { seVen: readonly PaginaQueSeVe[] }) {
  const dibujos = useDibujosAlVer(dibujar, seVen);
  useLayoutEffect(() => {
    hay = dibujos;
  });
  return null;
}
let host: HTMLElement;
const verA = (zoom: number, ...numeros: number[]) => {
  host ??= document.createElement('div');
  const seVen = numeros.map((numero) => ({ numero, zoom }));
  return act(() => render(<Vista seVen={seVen} />, host));
};
const ver = (...numeros: number[]) => verA(1, ...numeros);
const llega = (p: Pintadas, i = pedidas.length - 1) =>
  act(async () => {
    pedidas[i]!.llega(p);
    await new Promise((r) => setTimeout(r));
  });

afterEach(async () => {
  await act(() => render(null, host));
  pedidas = [];
});

test('de cuatro en cuatro, y pasar deprisa no pide lo que ya no se ve', async () => {
  await ver(1, 2, 3, 4, 5, 6);
  expect(que()).toEqual(['1,2,3,4@1']);
  await ver(40, 41);
  await ver(90, 91);
  expect(que()).toEqual(['1,2,3,4@1']);
  await llega({ 1: 'a', 2: 'b', 3: 'c', 4: 'd' });
  expect(que()).toEqual(['1,2,3,4@1', '90,91@1']);
  await llega({ 90: 'x', 91: 'y' });
  expect(pedidas).toHaveLength(2);
  // Las de lejos no se guardan: al volver se piden.
  expect(Object.keys(hay.svgs)).toEqual(['90', '91']);
  await ver(1);
  expect(que().at(-1)).toBe('1@1');
});

test('la que no se pudo dibujar no se pide sin fin, y se puede reintentar', async () => {
  await ver(1, 2);
  await llega({ 1: 'a' });
  expect(hay.svgs).toEqual({ 1: 'a', 2: '' });
  await ver(1, 2, 3);
  await act(async () => {
    pedidas[1]!.falla();
    await new Promise((r) => setTimeout(r));
  });
  expect(hay.svgs[3]).toBe('');
  expect(que()).toEqual(['1,2@1', '3@1']);
  await act(() => hay.reintentar(2));
  expect(que().at(-1)).toBe('2@1');
  await llega({ 2: 'b' });
  expect(hay.svgs).toEqual({ 1: 'a', 2: 'b', 3: '' });
});

test('una pintada se pide con más detalle al ampliar, una vez, y mientras se ve la que había', async () => {
  await ver(1);
  await llega({ 1: pintado(2) });
  expect(que()).toEqual(['1@1']);
  await verA(4, 1);
  expect(que()).toEqual(['1@1', '1@2']);
  expect(hay.svgs[1]).toBe(pintado(2));
  // Si no llega, se queda la que hay y no se insiste.
  await llega({});
  expect(hay.svgs[1]).toBe(pintado(2));
  await verA(4, 1);
  expect(pedidas).toHaveLength(2);
  // La que se olvidó por lejos y vuelve necesita otra vez el suyo.
  await verA(4, 80);
  await llega({ 80: '<svg/>' });
  await verA(4, 1);
  await llega({ 1: pintado(2) });
  expect(que()).toEqual(['1@1', '1@2', '80@1', '1@1', '1@2']);
});
