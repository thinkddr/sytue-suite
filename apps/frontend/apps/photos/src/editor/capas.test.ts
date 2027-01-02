/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * EL MISMO PÍXEL AQUÍ Y EN EL SERVICIO. `pixeles.json` lo escribe Go con lo que da cada
 * receta sobre una foto que las dos partes se fabrican igual (`render/pixeles_test.go`): si
 * una fórmula cambia en un lado solo, lo que se descarga deja de ser lo que se vio.
 * Ejecutar: `bun test`.
 */
import { expect, test } from 'bun:test';
import { readFileSync } from 'node:fs';
import { pintarCapas, tablaDeCurva } from './capas.js';
import { corregirPerspectiva } from './geometria.js';
import { planoDe, type Plano } from './plano.js';
import { huella, validaReceta, type Paso, type Receta } from './receta.js';
import { retocar } from './retoque.js';
import { aplicarMatriz, transformacionDe } from './transformacion.js';

interface Caso {
  nombre: string;
  ancho: number;
  alto: number;
  receta: Receta;
  huella: string;
  w: number;
  h: number;
  /** En base64. */
  rgb: string;
}
const CASOS = JSON.parse(
  readFileSync(
    new URL('../../../../../nucleo/photos/render/testdata/pixeles.json', import.meta.url),
    'utf8',
  ),
) as Caso[];

/** La de `fotoDePrueba` en Go. */
function fotoDePrueba(w: number, h: number): Plano {
  const p = planoDe(w, h);
  const [cx, cy] = [Math.floor(w / 4), Math.floor(h / 2)];
  for (let y = 0; y < h; y += 1) {
    for (let x = 0; x < w; x += 1) {
      let c = [
        Math.floor((x * 255) / (w - 1)),
        Math.floor((y * 255) / (h - 1)),
        (x * y * 37) % 256,
      ];
      if ((x - cx) ** 2 + (y - cy) ** 2 <= Math.floor((h * h) / 16)) c = [210, 40, 45];
      else if (x > Math.floor((w * 2) / 3) && y > cy) c = [128, 128, 128];
      p.data.set([...c, 255], 4 * (y * w + x));
    }
  }
  return p;
}

/**
 * Lo que en el navegador hace Canvas 2D, que aquí no hay: cada píxel del marco, del punto de
 * la foto que dice la transformación. De paso comprueba esa cuenta contra la de Go.
 */
function conGeometria(foto: Plano, r: Receta): Plano {
  const q = r.pasos.find((p) => p.tipo === 'perspectiva')?.params;
  if (q) return corregirPerspectiva(foto, q.vertical!, q.horizontal!);
  const m = transformacionDe(foto.width, foto.height, r);
  const dst = planoDe(m.w, m.h);
  for (let y = 0; y < m.h; y += 1) {
    for (let x = 0; x < m.w; x += 1) {
      const [u, v] = aplicarMatriz(m.aOrigen, x + 0.5, y + 0.5);
      const o = 4 * (Math.floor(v) * foto.width + Math.floor(u));
      dst.data.set(foto.data.subarray(o, o + 4), 4 * (y * m.w + x));
    }
  }
  return dst;
}

test('hay un caso de cada paso, de cada fusión y de cada máscara', () => {
  expect(CASOS.length).toBeGreaterThan(75);
});

for (const c of CASOS) {
  test(`${c.nombre} (${c.huella}): los mismos píxeles que en Go`, async () => {
    expect(validaReceta(c.receta)).toBeNull();
    expect(await huella(c.receta)).toBe(c.huella);
    const foto = retocar(fotoDePrueba(c.ancho, c.alto), c.receta);
    const { width, height, data } = pintarCapas(
      conGeometria(foto, c.receta),
      c.receta,
      c.ancho,
      c.alto,
    );
    expect([width, height]).toEqual([c.w, c.h]);
    const fijados = Buffer.from(c.rgb, 'base64');
    let peor = 0;
    for (let i = 0; i < width * height; i += 1) {
      for (let k = 0; k < 3; k += 1) {
        peor = Math.max(peor, Math.abs(data[4 * i + k]! - fijados[3 * i + k]!));
      }
    }
    // Un punto de margen: las dos redondean en doble precisión, no en el mismo orden.
    expect(peor).toBeLessThanOrEqual(1);
  });
}

test('una curva pasa por sus puntos y no hace ondas entre ellos', () => {
  const tabla = tablaDeCurva([0, 0, 0.5, 0.5, 0.75, 0.5, 1, 1]);
  expect(tabla[512]).toBeCloseTo(0.5, 9);
  expect(tabla[768]).toBeCloseTo(0.5, 9);
  for (let i = 512; i <= 768; i += 1) expect(tabla[i]).toBeCloseTo(0.5, 9);
  for (let i = 1; i < tabla.length; i += 1)
    expect(tabla[i]!).toBeGreaterThanOrEqual(tabla[i - 1]! - 1e-12);
});

/** Una receta sobre un solo píxel. */
const pixel = (rgb: number[], ...pasos: Paso[]): number[] => {
  const p = planoDe(1, 1);
  p.data.set([...rgb, 255]);
  return Array.from(pintarCapas(p, { version: 1, pasos }, 1, 1).data.subarray(0, 3));
};
const valor = (tipo: Paso['tipo'], v: number): Paso => ({ tipo, params: { valor: v } });

test('un paso de exposición dobla la luz; −1 la halva', () => {
  expect(pixel([60, 60, 60], valor('exposicion', 1))).toEqual([120, 120, 120]);
  expect(pixel([120, 120, 120], valor('exposicion', -1))).toEqual([60, 60, 60]);
});

test('el contraste gira alrededor del gris medio, que no se mueve', () => {
  expect(pixel([200, 100, 127], valor('contraste', 0.5))).toEqual([236, 86, 127]);
});

test('saturación −1 deja gris; 0 no toca; la temperatura no cambia el verde', () => {
  const gris = pixel([230, 50, 25], valor('saturacion', -1));
  expect(new Set(gris).size).toBe(1);
  expect(pixel([230, 50, 25], valor('saturacion', 0))).toEqual([230, 50, 25]);
  const [r, g, b] = pixel([128, 128, 128], valor('temperatura', 1));
  expect([r! > 128, g, b! < 128]).toEqual([true, 128, true]);
});

// Entre pasos se conserva lo que el siguiente puede recuperar.
test('se recorta al final, no entre pasos', () => {
  const [sube, baja] = [valor('exposicion', 2), valor('exposicion', -2)];
  expect(pixel([128, 128, 128], sube, baja)).toEqual([128, 128, 128]);
  expect(pixel([230, 230, 230], sube)).toEqual([255, 255, 255]);
});

test('ni la geometría ni una capa oculta o a opacidad cero cambian el color', () => {
  const giro: Paso = { tipo: 'giro', params: { grados: 90 } };
  const oculta: Paso = { tipo: 'invertir', oculto: true };
  const transparente: Paso = { tipo: 'invertir', params: { opacidad: 0 } };
  expect(pixel([77, 153, 230], giro, oculta, transparente)).toEqual([77, 153, 230]);
});
