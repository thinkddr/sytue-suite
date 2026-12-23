/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se dibuja pulsando esquinas: el trazo, las teclas y los botones con que se termina.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { docsT } from '../i18n';
import type { Pagina } from './api';
import type { Herramienta } from './Barra';
import { DibujoPorPuntos } from './DibujoPorPuntos';
import type { Punto } from './porPuntos';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
const pagina = { numero: 1, ancho: 200, alto: 300, rotacion: 0, caja: [0, 0, 200, 300] } as Pagina;
let host: HTMLDivElement;
let puntos: Punto[] = [];
let hechos = 0;

const pintar = (herramienta: Herramienta, p: Punto[]): void => {
  puntos = p;
  void act(() => {
    render(
      <DibujoPorPuntos
        pagina={pagina}
        herramienta={herramienta}
        puntos={p}
        color="#ff0000"
        grosor={2}
        zoom={2}
        donde={(e) => [e.clientX / 2, e.clientY / 2]}
        onPuntos={(q) => {
          puntos = q;
        }}
        onTerminar={() => hechos++}
        t={t}
      />,
      host,
    );
  });
};
const tecla = (key: string): boolean => {
  const e = new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true });
  void act(() => {
    document.dispatchEvent(e);
  });
  return e.defaultPrevented;
};
const boton = (clave: 'pdf.points.finish' | 'pdf.cancel') =>
  [...host.querySelectorAll('button')].find((b) => b.textContent === t(clave))!;

beforeEach(() => {
  host = document.createElement('div');
  document.body.append(host);
  hechos = 0;
});
afterEach(() => {
  render(null, host);
  host.remove();
});

test('la línea sigue al puntero, y una figura cerrada se cierra', () => {
  pintar('polilinea', []);
  expect(host.innerHTML).toBe('');
  pintar('polilinea', [[10, 10]]);
  void act(() => {
    window.dispatchEvent(new PointerEvent('pointermove', { clientX: 60, clientY: 80 }));
  });
  expect(host.querySelector('polyline')?.getAttribute('points')).toBe('10,10 30,40');
  pintar('nube', [[10, 10]]);
  expect(host.querySelector('polygon')).not.toBeNull();
});

test('Intro termina, Retroceso quita la última esquina y Escape lo deja', () => {
  pintar('area', [
    [10, 10],
    [50, 10],
    [50, 50],
  ]);
  expect(tecla('Backspace')).toBe(true);
  expect(puntos).toHaveLength(2);
  expect(tecla('Enter')).toBe(true);
  expect(hechos).toBe(1);
  expect(tecla('a')).toBe(false);
  expect(tecla('Escape')).toBe(true);
  expect(puntos).toHaveLength(0);
});

test('sin teclado se termina con los botones, cuando hay bastante dibujado', () => {
  pintar('area', [
    [10, 10],
    [50, 10],
  ]);
  expect(boton('pdf.points.finish').disabled).toBe(true);
  pintar('polilinea', puntos);
  void act(() => boton('pdf.points.finish').click());
  expect(hechos).toBe(1);
  void act(() => boton('pdf.cancel').click());
  expect(puntos).toHaveLength(0);
});
