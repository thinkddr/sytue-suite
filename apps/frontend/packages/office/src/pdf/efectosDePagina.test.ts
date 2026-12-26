/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los efectos de página: empiezan en la de antes, acaban en la nueva y van hacia donde dicen.
 * Las mismas cifras que `transiciones_test.go`.
 */
import { expect, test } from 'bun:test';
import type { Transicion } from './api';
import { comoClip, fotograma, type Fotograma } from './efectosDePagina';

/** Cuánto de la pantalla es ya de la página que entra. */
const loNuevo = (f: Fotograma): number => {
  const seVe = (dx: number, dy: number, e: number) =>
    Math.max(0, (1 + e) / 2 - Math.abs(dx)) * Math.max(0, (1 + e) / 2 - Math.abs(dy));
  if (f.opacidad < 1) return f.opacidad;
  if (f.recorte) return f.recorte.reduce((n, [, , a, b]) => n + a * b, 0);
  if (f.saleDelante) return 1 - Math.min(1, seVe(f.sale.dx, f.sale.dy, 1));
  return Math.min(1, seVe(f.entra.dx, f.entra.dy, 1));
};

const TODAS: Transicion[] = [
  ...(['Split', 'Blinds'] as const).flatMap((estilo) => [
    { estilo },
    { estilo, vertical: true },
    { estilo, hacia_fuera: true },
  ]),
  { estilo: 'Box' },
  { estilo: 'Box', hacia_fuera: true },
  ...[0, 90, 180, 270].map((grados) => ({ estilo: 'Wipe', grados })),
  { estilo: 'Dissolve' },
  ...[0, 270, 315].map((grados) => ({ estilo: 'Glitter', grados })),
  ...['Fly', 'Push', 'Cover', 'Uncover'].flatMap((estilo) => [
    { estilo },
    { estilo, grados: 270 },
    { estilo, hacia_fuera: true },
  ]),
  { estilo: 'Fly', grados: -1 },
  { estilo: 'Fade' },
];

test('cada una empieza sin enseñar la nueva, avanza y acaba enseñándola entera', () => {
  for (const tr of TODAS) {
    const visto = [0, 0.25, 0.5, 0.75, 1].map((x) => loNuevo(fotograma(tr, x)));
    const como = JSON.stringify([tr, visto]);
    expect(visto[0], como).toBeCloseTo(0, 6);
    expect(visto[4], como).toBeCloseTo(1, 6);
    for (let i = 1; i < 5; i++) expect(visto[i]! > visto[i - 1]!, como).toBe(true);
  }
});

test('va hacia donde dice', () => {
  const recorte = (tr: Transicion) => fotograma(tr, 0.25).recorte;
  expect(recorte({ estilo: 'Wipe' })).toEqual([[0, 0, 0.25, 1]]);
  expect(recorte({ estilo: 'Wipe', grados: 90 })).toEqual([[0, 0.75, 1, 0.25]]);
  expect(recorte({ estilo: 'Wipe', grados: 180 })).toEqual([[0.75, 0, 0.25, 1]]);
  expect(recorte({ estilo: 'Wipe', grados: 270 })).toEqual([[0, 0, 1, 0.25]]);
  expect(recorte({ estilo: 'Split', hacia_fuera: true })).toEqual([[0, 0.375, 1, 0.25]]);
  expect(recorte({ estilo: 'Split', vertical: true })).toEqual([
    [0, 0, 0.125, 1],
    [0.875, 0, 0.125, 1],
  ]);
  const { entra, sale } = fotograma({ estilo: 'Push', grados: 270 }, 0.25);
  expect([entra.dx, entra.dy, sale.dx, sale.dy].map((x) => x + 0)).toEqual([0, -0.75, 0, 0.25]);
  expect(fotograma({ estilo: 'Uncover' }, 0.25)).toMatchObject({
    saleDelante: true,
    sale: { dx: 0.25 },
    entra: { dx: 0 },
  });
  expect(fotograma({ estilo: 'Fly', grados: -1, escala: 0.5 }, 0.5).entra).toEqual({
    dx: -0,
    dy: -0,
    escala: 0.75,
  });
  // La diagonal descubre antes la esquina de arriba a la izquierda.
  const diagonal = recorte({ estilo: 'Glitter', grados: 315 })!;
  expect(diagonal.some(([x, y]) => x < 0.1 && y < 0.1)).toBe(true);
  expect(diagonal.some(([x, y]) => x > 0.6 && y > 0.6)).toBe(false);
});

test('el recorte se escribe en píxeles, y sin nada no enseña nada', () => {
  expect(comoClip([[0, 0.5, 1, 0.25]], 200, 100)).toBe("path('M0 50h200v25h-200zM0 0z')");
  expect(comoClip([], 200, 100)).toBe("path('M0 0z')");
});
