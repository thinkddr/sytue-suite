/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * De dónde se tira de una caja, y su barra: que se vea junto a algo más alto que la ventana y
 * que lo escrito en una casilla no se pierda.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render, type ComponentChild } from 'preact';
import { act } from 'preact/test-utils';
import { vistaConGuias } from '../../test/guias-de-prueba';
import type { Pagina } from './api';
import {
  ColorEnPagina,
  guardarCasilla,
  JuntoALaCaja,
  NumeroEnPagina,
  tiradoresDeCaja,
} from './cajaMovil';
import { VistaContext } from './vista';

if (typeof document === 'undefined') GlobalRegistrator.register();

const pagina = { numero: 1, ancho: 200, alto: 1000 } as Pagina;
let host: HTMLDivElement;
let hecho: unknown[] = [];
beforeEach(() => {
  host = document.createElement('div');
  document.body.appendChild(host);
  hecho = [];
});
afterEach(() => {
  act(() => render(null, host));
  host.remove();
});
const pintar = (x: ComponentChild): void => void act(() => render(x, host));
const caja = (x: number, y: number, ancho: number, alto: number) => ({ x, y, ancho, alto });

test('de una raya se tira de las puntas; de lo demás, de las esquinas y de los lados', () => {
  const cuales = (...c: [number, number, number, number]) =>
    tiradoresDeCaja(caja(...c), 1).flatMap((p, i) => (p ? [i] : []));
  expect(cuales(0, 0, 100, 100)).toEqual([0, 1, 2, 3, 4, 5, 6, 7]);
  expect(cuales(0, 0, 100, 20)).toEqual([0, 1, 2, 3]);
  expect(cuales(0, 0, 100, 1)).toEqual([5, 7]);
  expect(cuales(0, 0, 1, 100)).toEqual([4, 6]);
  expect(cuales(0, 0, 5, 5)).toEqual([0, 1, 2, 3]); // no es una raya: es pequeña
  expect(tiradoresDeCaja(caja(0, 10, 100, 1), 1)[5]).toEqual([100, 10.5]);
  expect(tiradoresDeCaja(caja(10, 0, 1, 100), 1)[6]).toEqual([10.5, 100]);
});

test('la barra va encima, o debajo si no cabe; y la de algo alto no se va de la vista', () => {
  const donde = (y: number, alto: number, mas: { debajo?: boolean } = {}) => {
    pintar(
      <JuntoALaCaja pagina={pagina} zoom={1} caja={caja(0, y, 100, alto)} barra="B" {...mas}>
        x
      </JuntoALaCaja>,
    );
    const barra = host.querySelector<HTMLElement>('[data-opciones-en-pagina]')!;
    const { top, height, transform } = barra.parentElement!.style;
    return {
      top: Math.round(Number.parseFloat(top) * 10) / 10,
      alto: Math.round(Number.parseFloat(height) * 10) / 10,
      encima: transform.includes('-100%'),
      pegada: barra.className.includes('sticky'),
      abajo: barra.parentElement!.className.includes('items-end'),
    };
  };
  expect(donde(300, 50)).toMatchObject({ top: 30, encima: true, pegada: false });
  expect(donde(10, 50)).toMatchObject({ top: 6, encima: false, pegada: false });
  // Mide 36, y se separa 8.
  expect(donde(300, 500)).toMatchObject({ top: 25.6, alto: 54.4, pegada: true, abajo: false });
  expect(donde(10, 500)).toMatchObject({ top: 1, alto: 54.4, pegada: true, abajo: true });
  // La que ocupa la página no la pone sobre la siguiente.
  expect(donde(0, 1000)).toMatchObject({ top: 0, alto: 100, pegada: true, abajo: true });
  expect(donde(300, 500, { debajo: true })).toMatchObject({ top: 80, pegada: false });
});

test('con «Elegir varios», la barra va al pie de lo que se ve; lo que se escribe, no', () => {
  const ver = (barra?: string) => {
    pintar(
      <VistaContext.Provider value={vistaConGuias(() => [], { varios: true })}>
        <JuntoALaCaja pagina={pagina} zoom={1} caja={caja(60, 300, 100, 50)} barra={barra}>
          x
        </JuntoALaCaja>
      </VistaContext.Provider>,
    );
    const suya = host.querySelector<HTMLElement>('[data-opciones-en-pagina]')!;
    const { top, height } = suya.parentElement!.style;
    const sangria = suya.parentElement!.querySelector('span')!.style.flexBasis;
    return [top, height, sangria, suya.className.includes('sticky inset-y-2 inset-x-2')];
  };
  // Pasa de la página lo que mide, para no tapar tampoco lo último.
  expect(ver('B')).toEqual(['0px', 'calc(100% + 44px)', '0px', true]);
  expect(ver()).toEqual(['30%', '', '30%', false]);
});

const Numero = (p: { valor: string }) => (
  <div data-opciones-en-pagina>
    <NumeroEnPagina
      valor={p.valor}
      rotulo="N"
      min={0.1}
      max={9}
      quieto={false}
      onNumero={(v) => hecho.push(v)}
      onEscape={() => hecho.push('Escape')}
    />
  </div>
);
const campo = () => host.querySelector('input')!;
const teclear = (v: string): void =>
  void act(() => {
    campo().focus();
    campo().value = v;
    campo().dispatchEvent(new Event('input', { bubbles: true }));
  });
const cambiar = (): void => void act(() => void campo().dispatchEvent(new Event('change')));

test('lo que se lleva escrito no lo borra que se vuelva a pintar, y se guarda al salir', () => {
  pintar(<Numero valor="2" />);
  teclear('5');
  pintar(<Numero valor="2" />);
  expect([campo().value, hecho.length]).toEqual(['5', 0]);
  cambiar();
  expect(hecho).toEqual([5]);
  pintar(<Numero valor="5" />);
  // Lo que no vale vuelve a lo que había.
  for (const v of ['0', '12', '']) {
    teclear(v);
    cambiar();
    expect(campo().value).toBe('5');
  }
  expect(hecho).toEqual([5]);
  act(() => void campo().dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' })));
  expect(hecho).toEqual([5, 'Escape']);
});

test('el clic que se llevaría lo escrito lo guarda y nada más', () => {
  pintar(<Numero valor="2" />);
  let salidas = 0;
  campo().addEventListener('blur', () => salidas++);
  const fuera = document.createElement('div');
  host.appendChild(fuera);
  const pulsar = (en: Element): boolean => {
    const e = new PointerEvent('pointerdown', { bubbles: true, cancelable: true });
    en.addEventListener('pointerdown', (x) => guardarCasilla(x as PointerEvent), { once: true });
    en.dispatchEvent(e);
    return e.defaultPrevented;
  };
  campo().focus();
  expect([pulsar(fuera), salidas]).toEqual([false, 0]); // sin nada escrito
  teclear('5');
  expect([pulsar(campo().parentElement!), salidas]).toEqual([false, 0]); // en su barra
  expect([pulsar(fuera), salidas]).toEqual([true, 1]);
  expect([pulsar(fuera), salidas]).toEqual([false, 1]);
});

test('un color que no es uno no se enseña, y se puede elegir cualquiera', () => {
  const ver = (color?: string) => {
    pintar(
      <ColorEnPagina
        color={color}
        rotulo="C"
        sinUno="ninguno"
        quieto={false}
        onColor={(x) => hecho.push(x)}
      />,
    );
    return [
      campo().getAttribute('aria-label'),
      host.querySelector('[data-sin-color]')?.getAttribute('data-sin-color') ?? null,
    ];
  };
  expect(ver('#112233')).toEqual(['C', null]);
  expect(campo().value).toBe('#112233');
  expect(ver('no')).toEqual(['C: ninguno', 'no']);
  expect(ver()).toEqual(['C: ninguno', 'varios']);
  expect(['#000000', '#ffffff']).not.toContain(campo().value); // elegir ese no avisaría
  campo().value = '#000000';
  cambiar();
  expect(hecho).toEqual(['#000000']);
});
