/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import {
  corregirPixel,
  filtroDe,
  leerCorreccion,
  sanearCorreccion,
  textoCorreccion,
} from './correccion.js';

const VECTORES = new URL(
  '../../../../nucleo/office/escena/testdata/correcciones.json',
  import.meta.url,
);

const BUENAS = [
  '20 0',
  '-20 0',
  '0 40',
  '0 -40',
  '35 -60',
  '-35 60',
  '70 -70',
  '100 100',
  '-100 -100',
  '0 0 gray',
  '0 0 sepia',
  '0 0 mono',
  '10 20 gray',
  '-15 30 sepia',
  '40 -50 mono',
  '020 -00',
];
const MALAS = [
  '',
  '0 0',
  '-0 00',
  '20',
  '101 0',
  '0 -101',
  '20 0 rojo',
  ' 20 0',
  '1.5 0',
  '20 0 gray ',
];
const COLORES: [number, number, number][] = [
  [0, 0, 0],
  [255, 255, 255],
  [37, 99, 235],
  [220, 38, 38],
  [128, 128, 128],
  [127, 127, 127],
  [250, 204, 21],
];

test('se leen, se escriben y se pintan igual que en Go', async () => {
  const vectores = {
    buenas: BUENAS.map((v) => ({
      v,
      texto: sanearCorreccion(v),
      filtro: filtroDe(v),
      pixeles: COLORES.map((c) => ({ de: c, a: corregirPixel(leerCorreccion(v)!, ...c) })),
    })),
    malas: MALAS,
  };
  if (process.env['SYTUE_ACTUALIZAR'])
    await Bun.write(VECTORES, `${JSON.stringify(vectores, null, 2)}\n`);
  expect(await Bun.file(VECTORES).json()).toEqual(JSON.parse(JSON.stringify(vectores)));
});

test('lo que no corrige nada no se guarda', () => {
  for (const v of [...MALAS, undefined, 3]) expect(leerCorreccion(v)).toBeNull();
  expect(textoCorreccion({ brillo: 0.4, contraste: -0.4 })).toBeUndefined();
  expect(textoCorreccion({ brillo: 140, contraste: 12.6 })).toBe('100 13');
  expect(filtroDe('0 0')).toBe('');
});

/** Lo que hace el navegador con una de sus funciones, que recorta en cada paso. */
function pintar(filtro: string, rgb: [number, number, number]): number[] {
  let c = rgb.map((v) => v / 255);
  for (const [, f, a] of filtro.matchAll(/(\w+)\(([\d.]+)\)/g)) {
    const n = Number(a);
    const [r, g, b] = c as [number, number, number];
    if (f === 'brightness') c = c.map((v) => v * n);
    else if (f === 'contrast') c = c.map((v) => (v - 0.5) * n + 0.5);
    else if (f === 'invert') c = c.map((v) => 1 - v);
    else if (f === 'grayscale') c = c.map(() => 0.2126 * r + 0.7152 * g + 0.0722 * b);
    else
      c = [
        0.393 * r + 0.769 * g + 0.189 * b,
        0.349 * r + 0.686 * g + 0.168 * b,
        0.272 * r + 0.534 * g + 0.131 * b,
      ];
    c = c.map((v) => Math.min(1, Math.max(0, v)));
  }
  return c.map((v) => v * 255);
}

test('el filtro de CSS da los mismos píxeles', () => {
  for (const v of BUENAS)
    for (const c of COLORES) {
      const propio = corregirPixel(leerCorreccion(v)!, ...c);
      const suyo = pintar(filtroDe(v), c);
      // Una pendiente muy alta multiplica también el redondeo del paso de antes.
      const holgura = v === '100 100' || (v.includes('30') && v.includes('sepia')) ? 2.5 : 1.6;
      for (const [i, n] of propio.entries())
        expect(Math.abs(n - suyo[i]!), `${v} ${c} → ${propio} y ${suyo}`).toBeLessThan(holgura);
    }
});
