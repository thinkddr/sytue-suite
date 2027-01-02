/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los casos los comprueba también Fyne (`mirada_test.go`). Para rehacerlos:
 *
 *   ACTUALIZAR_MIRADA=1 bun test src/lib/mirada.test.ts
 */
import { expect, test } from 'bun:test';
import { readFileSync, writeFileSync } from 'node:fs';
import type { Punto } from '../editor/pincelada.js';
import {
  acercadaA,
  aMesa,
  ampliada,
  corrida,
  DE_ENTRADA,
  deCiento,
  deMesa,
  entera,
  girada,
  loQueSeVe,
  mirandoA,
  porCiento,
  topes,
  type Hueco,
  type Mirada,
} from './mirada.js';

const ANCHA: Hueco = { ancho: 1000, alto: 600, sitio: [1000, 800], escala: 0.25 };
const ALTA: Hueco = { ancho: 300, alto: 600, sitio: [900, 600], escala: 0.5 };
const PEQUENA: Hueco = { ancho: 64, alto: 48, sitio: [900, 600], escala: 1 };

const cerca = (a: readonly number[], b: readonly number[]) => {
  expect(a).toHaveLength(b.length);
  for (const [i, v] of a.entries()) expect(v).toBeCloseTo(b[i]!, 6);
};

test('el punto que se señala no se mueve al ampliar ni al girar', () => {
  for (const h of [ANCHA, ALTA]) {
    const p: Punto = [40, -60];
    let v = ampliada(DE_ENTRADA, h, 6, [0, 0]);
    for (const hace of [
      (x: Mirada) => ampliada(x, h, x.z * 1.5, p),
      (x: Mirada) => girada(x, h, x.giro + 15, p),
      (x: Mirada) => girada(x, h, -170, p),
      (x: Mirada) => ampliada(x, h, x.z / 1.2, p),
    ]) {
      const antes = deMesa(v, h, p);
      v = hace(v);
      cerca(deMesa(v, h, p), antes);
      cerca(aMesa(v, h, antes), p);
    }
  }
});

test('la que cabe se queda en el centro, y la que no, no se pierde de vista', () => {
  expect(corrida(DE_ENTRADA, ANCHA, 500, 500)).toEqual(DE_ENTRADA);
  // De alto aún cabe: solo se corre a lo ancho.
  const algo = corrida(ampliada(DE_ENTRADA, ANCHA, 1.2), ANCHA, 5000, 5000);
  expect([algo.x * 1000, algo.y]).toEqual([200, 0]);
  const mucho = corrida(ampliada(DE_ENTRADA, ANCHA, 4), ANCHA, 5000, -5000);
  cerca(aMesa(mucho, ANCHA, [0, 1]), [0, 0]);
  // Al alejarse vuelve al centro.
  expect(ampliada(mucho, ANCHA, 1)).toEqual(DE_ENTRADA);
});

test('hasta dónde se amplía', () => {
  expect(topes(ANCHA)).toEqual([0.1, 128]);
  expect(topes(PEQUENA)).toEqual([0.1, 32]);
  // De una foto enorme en una mesa enorme, lo que dibuja un navegador.
  expect(topes({ ...ANCHA, escala: 0.1, ancho: 1000 })[1]).toBeCloseTo(131.072);
  expect(ampliada(DE_ENTRADA, PEQUENA, 500).z).toBe(32);
  expect(ampliada(DE_ENTRADA, PEQUENA, 0).z).toBe(0.1);
});

test('girada cabe entera, y vista entera se ve entera', () => {
  for (const h of [ANCHA, ALTA, PEQUENA]) {
    for (const giro of [0, 15, 90, -135, 180]) {
      const v = entera(h, giro);
      for (const e of [
        [0, 0],
        [1, 0],
        [1, 1],
        [0, 1],
      ] as const) {
        const [x, y] = aMesa(v, h, e);
        expect(Math.abs(x)).toBeLessThanOrEqual(h.sitio[0] / 2 + 1e-9);
        expect(Math.abs(y)).toBeLessThanOrEqual(h.sitio[1] / 2 + 1e-9);
      }
    }
  }
  expect(entera(ANCHA, 0)).toEqual(DE_ENTRADA);
  // La pequeña se ve a su tamaño, y girada también.
  expect(entera(PEQUENA, 90).z).toBe(1);
});

test('una vista guardada vuelve a mirar al mismo sitio, y un trozo cabe entero', () => {
  const v = mirandoA(ANCHA, [0.7, 0.3], 5, 30);
  cerca(deMesa(v, ANCHA, [0, 0]), [0.7, 0.3]);
  const trozo = [0.2, 0.3, 0.4, 0.5] as const;
  const c = acercadaA(ANCHA, trozo, 20);
  for (const e of [
    [0.2, 0.3],
    [0.4, 0.5],
  ] as const) {
    const [x, y] = aMesa(c, ANCHA, e);
    expect(Math.abs(x) <= 500 && Math.abs(y) <= 400).toBe(true);
  }
  // Lo que se ve lo rodea.
  const xs = loQueSeVe(c, ANCHA).map((p) => p[0]);
  expect(Math.min(...xs)).toBeLessThan(0.2);
  expect(Math.max(...xs)).toBeGreaterThan(0.4);
  // Un trozo de nada no amplía sin fin.
  expect(acercadaA(ANCHA, [0.5, 0.5, 0.5, 0.5], 0).z).toBe(128);
});

test('a 100 cada píxel de la foto es uno de la pantalla', () => {
  expect(porCiento(4, ANCHA, 1)).toBe(100);
  expect(porCiento(4, ANCHA, 2)).toBe(200);
  expect(deCiento(100, ANCHA, 2)).toBe(2);
});

// Una sesión entera, para que los dos lados hagan lo mismo con lo mismo.
const HUECOS = { ANCHA, ALTA, PEQUENA };
const PASOS: readonly (readonly [string, ...number[]])[] = [
  ['ampliar', 3.7, 120, -80],
  ['correr', 45.5, -300],
  ['girar', 15, 33, 12],
  ['girar', 200, -50, 140],
  ['ampliar', 0.4, 10, 10],
  ['ampliar', 900, -7, 3],
  ['mirar', 0.123, 0.9, 2.5, -40],
  ['correr', 9999, 9999],
  ['acercar', 0.6, 0.1, 0.9, 0.35, 75],
  ['entera', -33],
];
const pasoAPaso = (h: Hueco) => {
  let v = DE_ENTRADA;
  return PASOS.map(([que, a = 0, b = 0, c = 0, d = 0, e = 0]) => {
    if (que === 'ampliar') v = ampliada(v, h, a, [b, c]);
    else if (que === 'correr') v = corrida(v, h, a, b);
    else if (que === 'girar') v = girada(v, h, a, [b, c]);
    else if (que === 'mirar') v = mirandoA(h, [a, b], c, d);
    else if (que === 'acercar') v = acercadaA(h, [a, b, c, d], e);
    else v = entera(h, a);
    return [v.z, v.x, v.y, v.giro, ...loQueSeVe(v, h).flat(), ...aMesa(v, h, [0.3, 0.8])];
  });
};

test('los casos comunes con la app nativa', () => {
  const donde = `${import.meta.dir}/../../../../../fyne/apps/photos/testdata/mirada.json`;
  const casos = Object.entries(HUECOS).map(([nombre, hueco]) => ({
    nombre,
    hueco: [hueco.ancho, hueco.alto, ...hueco.sitio, hueco.escala],
    salen: pasoAPaso(hueco).map((f) => f.map((x) => Number(x.toFixed(9)) + 0)),
  }));
  const texto = `{"pasos": ${JSON.stringify(PASOS)},\n"casos": [\n${casos.map((c) => JSON.stringify(c)).join(',\n')}\n]}\n`;
  if (process.env.ACTUALIZAR_MIRADA) writeFileSync(donde, texto);
  const guardados = JSON.parse(readFileSync(donde, 'utf8')) as { casos: typeof casos };
  for (const [i, c] of casos.entries()) {
    for (const [n, f] of c.salen.entries()) cerca(f, guardados.casos[i]!.salen[n]!);
  }
});
