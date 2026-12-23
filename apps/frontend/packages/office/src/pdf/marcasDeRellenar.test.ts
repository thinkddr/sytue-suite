/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import type { Pagina } from './api';
import { anotacionDeMarca, sitioDeMarca, type Medidas } from './marcasDeRellenar';

const pagina = {
  numero: 2,
  ancho: 600,
  alto: 800,
  rotacion: 0,
  caja: [0, 0, 600, 800],
} as Pagina;
const g = { x0: 100, y0: 100, x1: 120, y1: 140 };

test('cada una es el comentario que la dibuja', () => {
  const de = (m: Parameters<typeof anotacionDeMarca>[1], gesto = g) =>
    anotacionDeMarca(pagina, m, gesto, [0, 0, 0], 2);
  expect(de('visto')).toMatchObject({
    pagina: 1,
    tipo: 'tinta',
    trazos: [
      [
        [100, 678],
        [107, 660],
        [120, 700],
      ],
    ],
  });
  expect(de('aspa').trazos).toEqual([
    [
      [100, 700],
      [120, 660],
    ],
    [
      [120, 700],
      [100, 660],
    ],
  ]);
  expect(de('punto')).toMatchObject({
    tipo: 'elipse',
    rect: [100, 660, 120, 700],
    color_interior: [0, 0, 0],
  });
  expect(de('aro').color_interior).toBeUndefined();
  // La raya va de donde se empieza a donde se suelta, también hacia atrás.
  const atras = { x0: 50, y0: 10, x1: 20, y1: 10 };
  expect(de('raya', atras)).toMatchObject({
    tipo: 'linea',
    puntos: [
      [50, 790],
      [20, 790],
    ],
  });
});

test('un clic la centra con la medida que se dejó, y un temblor no la cambia', () => {
  const medidas: Medidas = {};
  const clic = { x0: 100, y0: 100, x1: 101, y1: 102 };
  expect(sitioDeMarca('raya', clic, medidas)).toEqual({ x0: 88, y0: 100, x1: 112, y1: 100 });
  // Casi horizontal vale para una raya, y no para un aspa.
  const plana = { x0: 0, y0: 0, x1: 60, y1: 1 };
  expect(sitioDeMarca('aspa', plana, medidas)).toEqual({ x0: -6, y0: -6, x1: 6, y1: 6 });
  expect(sitioDeMarca('raya', plana, medidas)).toBe(plana);
  expect(sitioDeMarca('raya', clic, medidas)).toEqual({ x0: 70, y0: 99.5, x1: 130, y1: 100.5 });
  expect(medidas).toEqual({ raya: [60, 1] });
});
