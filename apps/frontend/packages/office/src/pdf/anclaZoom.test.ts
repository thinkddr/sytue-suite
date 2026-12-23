/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import { anclar, volverAlAncla } from './anclaZoom';

/** Tres hojas de 100 × 200, la segunda el doble de ancha, con 24 de margen y de hueco. */
const hojas = (zoom: number) =>
  [0, 1, 2].map((i) => ({
    offsetLeft: 24 + (i === 1 ? 0 : 50 * zoom),
    offsetTop: 24 + i * (200 * zoom + 24),
    offsetWidth: (i === 1 ? 200 : 100) * zoom,
    offsetHeight: 200 * zoom,
  }));
const ventana = (scrollLeft: number, scrollTop: number) => ({
  scrollLeft,
  scrollTop,
  clientHeight: 300,
});
/** Lleva la ventana de un zoom a otro con el punto (x, y) fijo. */
const pasar = (v: ReturnType<typeof ventana>, a: number, b: number, x = 0, y = 0) =>
  volverAlAncla(v, hojas(b), anclar(v, hojas(a), x, y)!);

test('lo que hay bajo el cursor no se mueve al cambiar el zoom', () => {
  // A un cuarto de la segunda hoja: 24 + 224 + 50 = 298, con el cursor a 100 del borde.
  const v = ventana(0, 198);
  pasar(v, 1, 3, 74, 100); // 74 − 24 = 50: un cuarto de sus 200
  expect(v.scrollTop).toBe(24 + 624 + 150 - 100);
  expect(v.scrollLeft).toBe(24 + 150 - 74);
  pasar(v, 3, 1, 74, 100);
  expect(v).toEqual(ventana(0, 198));
});

test('arriba del todo se queda arriba, y entre hojas el hueco no crece', () => {
  const v = ventana(0, 0);
  pasar(v, 1, 2.5);
  expect(v.scrollTop).toBe(0);
  // 10 px por debajo de la primera: más cerca de ella que de la segunda.
  v.scrollTop = 234;
  pasar(v, 1, 2);
  expect(v.scrollTop).toBe(24 + 400 + 10);
  // 10 por encima de la segunda.
  v.scrollTop = 238;
  pasar(v, 1, 2);
  expect(v.scrollTop).toBe(24 + 424 - 10);
});

test('con dos hojas por fila, la que está bajo el cursor', () => {
  const fila = (zoom: number) =>
    [0, 1].map((i) => ({
      offsetLeft: 24 + i * (100 * zoom + 24),
      offsetTop: 24,
      offsetWidth: 100 * zoom,
      offsetHeight: 200 * zoom,
    }));
  const v = ventana(0, 0);
  const a = anclar(v, fila(1), 198, 124)!;
  expect(a.hoja).toBe(1);
  volverAlAncla(v, fila(2), a);
  expect(v).toEqual(ventana(24 + 224 + 100 - 198, 24 + 200 - 124));
});

test('sin hojas no hay nada que fijar', () => {
  expect(anclar({ scrollLeft: 0, scrollTop: 0 }, [], 0, 0)).toBeNull();
  const v = ventana(3, 4);
  volverAlAncla(v, [], anclar({ scrollLeft: 0, scrollTop: 0 }, hojas(1), 0, 0)!);
  expect(v).toEqual(ventana(3, 4));
});

test('la que se mira sigue en medio de la ventana aunque encoja', () => {
  const v = ventana(0, 0);
  const pasarMirando = (scrollTop: number, a: number, b: number) => {
    v.scrollTop = scrollTop;
    volverAlAncla(v, hojas(b), { ...anclar(v, [hojas(a)[1]!], 0, 0)!, hoja: 1, seMira: true });
    return v.scrollTop;
  };
  // La segunda va de 648 a 1248 al triple, y de 248 a 448: a la mitad de una, a la mitad de la otra.
  expect(pasarMirando(948, 3, 2)).toBe(448 + 200);
  // Casi al final, lo de en medio de la ventana sería ya la tercera.
  expect(pasarMirando(1068, 3, 1)).toBe(448 - 150);
  // Y antes de que empiece, la primera.
  expect(pasarMirando(300, 3, 3)).toBe(648 - 150);
});
