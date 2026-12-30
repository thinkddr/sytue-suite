/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las imágenes, las formas y los cuadros de texto de una hoja: se ponen en la celda activa, se
 * mueven y cambian de tamaño con el ratón y con el teclado, se escribe en ellas y se deshace.
 */
import { expect, test } from 'bun:test';
import { act } from 'preact/test-utils';
import { montarHoja } from './lienzo-hoja';
import { medidasImagen, nuevaForma, sanitizeFigure, tintaDe } from '../src/editor/sheets/figuras';
import { dispatchSheetCommand } from '../src/editor/sheets/mando';
import type { SheetFigure } from '../src/editor/types';

type Hoja = ReturnType<typeof montarHoja>;
const PIXEL = 'data:image/png;base64,AAAA';
const FORMA: SheetFigure = { id: 'f', kind: 'shape', shape: 'rect', x: 40, y: 24, w: 100, h: 60 };

const figuras = (h: Hoja): SheetFigure[] | undefined => h.guardado()?.sheets[0]!.figures;
const marco = (h: Hoja, id = 'f'): HTMLElement =>
  h.host.querySelector<HTMLElement>(`[data-figura="${id}"]`)!;
const tecla = (el: Element, key: string, mas: KeyboardEventInit = {}): void => {
  void act(() => {
    el.dispatchEvent(
      new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true, ...mas }),
    );
  });
};
const arrastrar = (el: Element, dx: number, dy: number): void => {
  (el as HTMLElement).setPointerCapture = () => {};
  const evento = (tipo: string, x: number, y: number): void => {
    void act(() => {
      el.dispatchEvent(
        new PointerEvent(tipo, { bubbles: true, clientX: x, clientY: y, button: 0, pointerId: 1 }),
      );
    });
  };
  evento('pointerdown', 0, 0);
  evento('pointermove', dx, dy);
  evento('pointerup', dx, dy);
};

test('una forma nace en la celda activa, elegida y con su panel', () => {
  const h = montarHoja({ A1: 'x' });
  act(() => dispatchSheetCommand('shapeadd', 'ellipse'));
  const [f] = figuras(h)!;
  expect(f).toMatchObject({ kind: 'shape', shape: 'ellipse', x: 40, y: 24, w: 160, h: 96 });
  expect(marco(h, f!.id).querySelector('ellipse')).not.toBeNull();
  expect(h.host.querySelector('[data-asa-tamano]')).not.toBeNull();
  expect(h.host.textContent).toContain('Formato del objeto');
  act(() => dispatchSheetCommand('shapeadd', 'esto no es una forma'));
  expect(figuras(h)).toHaveLength(1);
  h.cerrar();
});

test('se mueve, crece, se duplica, se quita y se deshace con el teclado', () => {
  const h = montarHoja({}, { figures: [FORMA] });
  tecla(marco(h), 'ArrowRight');
  tecla(marco(h), 'ArrowDown', { shiftKey: true });
  expect(figuras(h)![0]).toMatchObject({ x: 50, y: 24, w: 100, h: 70 });
  tecla(marco(h), 'd', { ctrlKey: true });
  expect(figuras(h)!.map((f) => [f.x, f.y])).toEqual([
    [50, 24],
    [70, 44],
  ]);
  tecla(marco(h), 'Delete');
  expect(figuras(h)!.map((f) => f.x)).toEqual([70]);
  tecla(marco(h, figuras(h)![0]!.id), 'z', { ctrlKey: true });
  expect(figuras(h)).toHaveLength(2);
  h.cerrar();
});

test('arrastrarla la mueve y su esquina la agranda, en un solo paso cada vez', () => {
  const h = montarHoja({}, { figures: [FORMA] });
  arrastrar(marco(h), 30, 12);
  expect(figuras(h)![0]).toMatchObject({ x: 70, y: 36, w: 100, h: 60 });
  arrastrar(h.host.querySelector('[data-asa-tamano]')!, 20, -10);
  expect(figuras(h)![0]).toMatchObject({ x: 70, y: 36, w: 120, h: 50 });
  tecla(marco(h), 'z', { ctrlKey: true });
  expect(figuras(h)![0]).toMatchObject({ x: 70, w: 100, h: 60 });
  h.cerrar();
});

test('una imagen guarda la proporción al cambiarla de tamaño', () => {
  const foto: SheetFigure = { id: 'f', kind: 'image', src: PIXEL, x: 0, y: 0, w: 200, h: 100 };
  const h = montarHoja({}, { figures: [foto] });
  arrastrar(marco(h), 0, 0); // la elige sin moverla
  arrastrar(h.host.querySelector('[data-asa-tamano]')!, 100, 3);
  expect(figuras(h)![0]).toMatchObject({ w: 300, h: 150 });
  h.cerrar();
});

test('Intro escribe en la forma y Escape guarda lo escrito', () => {
  const h = montarHoja({}, { figures: [FORMA] });
  tecla(marco(h), 'Enter');
  const campo = marco(h).querySelector('textarea')!;
  campo.value = 'Dos\nlíneas';
  tecla(campo, 'Escape');
  expect(figuras(h)![0]!.text).toBe('Dos\nlíneas');
  expect(marco(h).textContent).toBe('Dos\nlíneas');
  expect(marco(h).getAttribute('aria-label')).toBe('Rectángulo: Dos líneas');
  h.cerrar();
});

test('en una hoja protegida sin el permiso de objetos no se tocan', () => {
  const h = montarHoja({}, { figures: [FORMA], protect: {} });
  tecla(marco(h), 'ArrowRight');
  tecla(marco(h), 'Delete');
  arrastrar(marco(h), 30, 12);
  act(() => dispatchSheetCommand('shapeadd', 'rect'));
  expect(h.guardado()).toBeNull();
  expect(h.host.textContent).not.toContain('Formato del objeto');
  h.cerrar();
});

test('su enlace se escribe en el panel y se abre con el chip, Ctrl+clic o Alt+Intro', () => {
  const abiertos: string[] = [];
  const antes = window.open;
  window.open = ((u: string) => abiertos.push(u)) as unknown as typeof window.open;
  try {
    const h = montarHoja({}, { figures: [FORMA] });
    act(() => marco(h).focus());
    const campo = h.host.querySelector<HTMLInputElement>('input[inputmode="url"]')!;
    const escribir = (v: string): void => {
      void act(() => {
        campo.value = v;
        campo.dispatchEvent(new Event('change', { bubbles: true }));
      });
    };
    escribir('javascript:alert(1)');
    expect(h.guardado()).toBeNull();
    expect(campo.getAttribute('aria-invalid')).toBe('true');
    escribir('ejemplo.org/precios');
    expect(figuras(h)![0]!.link).toBe('https://ejemplo.org/precios');
    const chip = h.host.querySelector<HTMLAnchorElement>('[data-enlace-celda]')!;
    expect(chip.getAttribute('href')).toBe('https://ejemplo.org/precios');
    expect([chip.style.left, chip.style.top]).toEqual(['40px', '88px']);

    tecla(marco(h), 'Enter', { altKey: true });
    void act(() => {
      marco(h).dispatchEvent(
        new PointerEvent('pointerdown', { bubbles: true, button: 0, ctrlKey: true }),
      );
    });
    expect(abiertos).toEqual(['https://ejemplo.org/precios', 'https://ejemplo.org/precios']);
    expect(figuras(h)![0]).toMatchObject({ x: 40, y: 24 });
    h.cerrar();
  } finally {
    window.open = antes;
  }
});

test('sus tiradores amarillos la retocan, con el ratón y con las flechas, sin moverla', () => {
  const h = montarHoja({}, { figures: [{ ...FORMA, shape: 'roundRect' }] });
  tecla(marco(h), 'Tab'); // con el foco puesto enseña sus asas
  act(() => marco(h).focus());
  const tirador = (): HTMLElement => h.host.querySelector<HTMLElement>('[data-tirador]')!;
  expect(tirador().getAttribute('aria-label')).toBe('Ajustar la forma (1)');
  /** El radio de la esquina, en tantos por mil del lado menor. */
  const radio = (de: Hoja): number =>
    Math.round(Number(figuras(de)![0]!.shape!.replace('roundRect:', '')) / 100);
  arrastrar(tirador(), 11.2, 30); // de alto no se mueve: 11,2 de los 56 px de su lado menor
  expect(radio(h)).toBe(367);
  expect(figuras(h)![0]).toMatchObject({ x: 40, y: 24, w: 100, h: 60 });
  tecla(tirador(), 'ArrowRight');
  expect(radio(h)).toBe(402);
  expect(figuras(h)![0]!.x).toBe(40);
  arrastrar(tirador(), 500, 0);
  expect(figuras(h)![0]!.shape).toBe('roundRect:50000');
  tecla(marco(h), 'z', { ctrlKey: true });
  tecla(marco(h), 'z', { ctrlKey: true });
  tecla(marco(h), 'z', { ctrlKey: true });
  expect(figuras(h)![0]!.shape).toBe('roundRect');
  h.cerrar();
  // Girada un cuarto de vuelta y del revés: hacia abajo es hacia su izquierda.
  const g = montarHoja({}, { figures: [{ ...FORMA, shape: 'roundRect', rot: 90, flipH: true }] });
  act(() => marco(g).focus());
  arrastrar(g.host.querySelector('[data-tirador]')!, 0, -11.2);
  expect(radio(g)).toBe(367);
  g.cerrar();
  // Una sin ajustes no tiene, y con ellos no es una forma.
  const r = montarHoja({}, { figures: [FORMA] });
  act(() => marco(r).focus());
  expect(r.host.querySelector('[data-tirador]')).toBeNull();
  r.cerrar();
  expect(sanitizeFigure({ ...FORMA, shape: 'rightArrow:1,2' })?.shape).toBe('rightArrow:1,2');
  expect(sanitizeFigure({ ...FORMA, shape: 'heart:5' as 'rect' })).toBeNull();
});

test('una dirección de fuera no se carga, y lo que no se entiende se suelta', () => {
  const base = { kind: 'image', w: 10, h: 10 };
  expect(sanitizeFigure({ ...base, src: 'https://ejemplo.test/a.png' })).toBeNull();
  expect(sanitizeFigure({ ...base, src: 'data:text/html,<b>' })).toBeNull();
  expect(sanitizeFigure({ ...FORMA, shape: 'corazón' })).toBeNull();
  expect(sanitizeFigure({ ...FORMA, w: Number.NaN })).toBeNull();
  expect(sanitizeFigure({ ...FORMA, id: '', x: -5 })).toMatchObject({ x: 0 });
});

test('el texto se lee sobre cualquier relleno, y una foto grande entra reducida', () => {
  expect(tintaDe({ fill: '#FFFFFF' })).toBe('#0A0A0A');
  expect(tintaDe({ fill: '#7C3AED' })).toBe('#FFFFFF');
  expect(tintaDe({ fill: 'transparent' })).toBe('#0A0A0A');
  expect(tintaDe(nuevaForma('text', 0, 0))).toBe('#0A0A0A');
  expect(medidasImagen(4000, 3000)).toEqual({ w: 480, h: 360 });
  expect(medidasImagen(64, 32)).toEqual({ w: 64, h: 32 });
});
