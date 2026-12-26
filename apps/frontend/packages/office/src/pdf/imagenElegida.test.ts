/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { expect, test } from 'bun:test';
import type { HuecoDeImagen } from './api';
import { MAX_PHOTO_BYTES } from '@sytue/ui';
import { cajaDeImagen, imagenElegida } from './imagenElegida';

if (typeof document === 'undefined') GlobalRegistrator.register();

// Las cuentas del motor (`TestLaImagenDeUnCampoQuedaEnSuSitio`): un hueco de 100 × 50.
test('la imagen se encaja en su hueco como al guardar', () => {
  const en = (mas: Partial<HuecoDeImagen>, ancho: number, alto: number) => {
    const c = cajaDeImagen(
      { en: [10, 10, 110, 60], cuando: 'A', x: 0.5, y: 0.5, ...mas },
      { ancho, alto },
    );
    return [c.x, c.y, c.ancho, c.alto];
  };
  expect(en({}, 200, 200)).toEqual([25, 0, 50, 50]);
  expect(en({ x: 0, y: 1 }, 400, 100)).toEqual([0, 25, 100, 25]);
  expect(en({ deforma: true }, 200, 200)).toEqual([0, 0, 100, 50]);
  // Solo si es más grande, solo si es más pequeña, nunca.
  expect(en({ cuando: 'B' }, 20, 10)).toEqual([40, 20, 20, 10]);
  expect(en({ cuando: 'B' }, 20, 100)).toEqual([45, 0, 10, 50]);
  expect(en({ cuando: 'S' }, 20, 10)).toEqual([0, 0, 100, 50]);
  expect(en({ cuando: 'S' }, 20, 60)).toEqual([40, -5, 20, 60]);
  expect(en({ cuando: 'N' }, 200, 200)).toEqual([-50, -75, 200, 200]);
});

test('la imagen que no cabe se reduce, y si no se puede, se dice', async () => {
  const mapas = globalThis.createImageBitmap;
  globalThis.createImageBitmap = (() =>
    Promise.resolve({ width: 40, height: 30, close: () => undefined })) as never;
  try {
    const cabe = new Blob([new Uint8Array(MAX_PHOTO_BYTES)], { type: 'image/png' });
    expect(await imagenElegida(cabe)).toMatchObject({ ancho: 40, alto: 30 });
    // Aquí no hay dónde dibujarla más pequeña.
    const enorme = new Blob([new Uint8Array(MAX_PHOTO_BYTES + 1)], { type: 'image/png' });
    expect(await imagenElegida(enorme).catch((e: Error) => e.message)).toBe('no cabe');
  } finally {
    globalThis.createImageBitmap = mapas;
  }
});
