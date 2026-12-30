/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import {
  FORMAS_BASE,
  FORMAS_CATALOGO,
  FORMAS_POR_GRUPO,
  GRUPOS_FORMA,
  cajaDeForma,
} from './catalogo.js';
import { leer } from './serializar.js';
import { aSvg } from './svg.js';
import { aPdf } from './pdf.js';
import { golpear } from './golpe.js';
import {
  conAjustes,
  contornoDeForma,
  esFormaAjustada,
  iconoDeForma,
  moverTirador,
  sinAjustes,
  soloLineas,
  tiradoresDe,
  trazadoDeForma,
} from './trazadoForma.js';
import type { Escena } from './tipos.js';

const GO = new URL('../../../../nucleo/office/escena/', import.meta.url);

/** Lo que Go tiene que sacar igual: cada forma, apaisada, de pie y diminuta. */
const CAJAS = [
  [240, 120],
  [90, 200],
  [8, 6],
] as const;

const AJUSTABLES = [...FORMAS_BASE, ...FORMAS_CATALOGO].flatMap((f) =>
  'aj' in f ? [{ id: f.id, aj: f.aj as readonly { v: number; max: string }[] }] : [],
);

/** Cada forma que se retoca, a poco, a mucho y pasada de largo. */
const RETOCADAS = AJUSTABLES.flatMap(({ id, aj }) =>
  [0.3, 1.4, 90].map((k) =>
    conAjustes(
      id,
      aj.map((a, i) => a.v * k + i),
    ),
  ),
);

test('la copia que lee Go es la de aquí, con sus vectores', async () => {
  const copias = {
    'formas.json': [...FORMAS_BASE, ...FORMAS_CATALOGO],
    'testdata/formas-vectores.json': FORMAS_CATALOGO.flatMap((f) =>
      CAJAS.map(([w, h]) => ({
        id: f.id,
        w,
        h,
        ...trazadoDeForma(f.id, w, h)!,
        clic: cajaDeForma(f.id, w, h),
        icono: iconoDeForma(f.id),
      })),
    ),
    'testdata/ajustes-vectores.json': [...AJUSTABLES.map((f) => f.id), ...RETOCADAS].flatMap((id) =>
      CAJAS.map(([w, h]) => {
        const tiradores = tiradoresDe(id, w, h);
        return {
          id,
          w,
          h,
          ...(id.includes(':') ? trazadoDeForma(id, w, h)! : {}),
          tiradores,
          movidas: tiradores.map(({ n }) => moverTirador(id, n, w, h, w / 3)),
        };
      }),
    ),
  };
  for (const [nombre, copia] of Object.entries(copias)) {
    const fichero = new URL(nombre, GO);
    const texto = `[\n${copia.map((x) => JSON.stringify(x)).join(',\n')}\n]\n`;
    if (process.env.SYTUE_ACTUALIZAR) await Bun.write(fichero, texto);
    expect(await Bun.file(fichero).text()).toBe(texto);
  }
});

test('cada forma tiene su nombre, un grupo y algo que dibujar', () => {
  expect(new Set(FORMAS_CATALOGO.map((f) => f.id)).size).toBe(FORMAS_CATALOGO.length);
  for (const g of GRUPOS_FORMA)
    expect([...FORMAS_BASE, ...FORMAS_CATALOGO].some((f) => f.grupo === g)).toBe(true);
  for (const f of FORMAS_CATALOGO) expect(f.d + f.l).not.toBe('');
});

test('al ponerlas de un clic guardan su proporción dentro de la caja del editor', () => {
  expect(cajaDeForma('heart', 288, 194)).toEqual({ w: 194, h: 194 });
  expect(cajaDeForma('rightArrow', 160, 96)).toEqual({ w: 160, h: 80 });
  expect(cajaDeForma('upDownArrow', 320, 180)).toEqual({ w: 72, h: 180 });
  for (const f of ['roundRect', 'star', 'line'])
    expect(cajaDeForma(f, 160, 96)).toEqual({ w: 160, h: 96 });
});

test('el icono de cada una cabe en 24×24', () => {
  expect(iconoDeForma('rect')).toBe('');
  for (const f of FORMAS_CATALOGO)
    for (const [x, y] of contornoDeForma(iconoDeForma(f.id)).flat()) {
      expect(Math.min(x, y)).toBeGreaterThan(2);
      expect(Math.max(x, y)).toBeLessThan(22);
    }
});

test('las que no tienen nada que rellenar', () => {
  expect(FORMAS_CATALOGO.map((f) => f.id).filter(soloLineas)).toEqual(['bracketPair', 'bracePair']);
  expect(soloLineas('rect')).toBe(false);
});

test('la galería las trae todas, una vez', () => {
  const todas = FORMAS_POR_GRUPO.flatMap((g) => g.formas);
  expect(todas).toHaveLength(FORMAS_BASE.length + FORMAS_CATALOGO.length);
  expect(new Set(todas).size).toBe(todas.length);
  expect(FORMAS_POR_GRUPO[1]!.formas.slice(0, 2)).toEqual(['rect', 'roundRect']);
});

test('ninguna se sale de su caja ni deja números raros', () => {
  for (const f of FORMAS_CATALOGO)
    for (const [w, h] of CAJAS) {
      const { cuerpo, lineas } = trazadoDeForma(f.id, w, h)!;
      for (const d of [cuerpo, lineas].filter(Boolean)) {
        expect(d).toMatch(/^M \d+(?:\.\d+)? \d+(?:\.\d+)?(?: (?:[MLCZ]|-?\d+(?:\.\d+)?))+$/);
        for (const [x, y] of contornoDeForma(d).flat()) {
          expect(x).toBeGreaterThan(0.9);
          expect(x).toBeLessThan(w - 0.9);
          expect(y).toBeGreaterThan(0.9);
          expect(y).toBeLessThan(h - 0.9);
        }
      }
    }
});

test('retocadas de cualquier manera siguen dentro de su caja', () => {
  for (const id of RETOCADAS)
    for (const [w, h] of CAJAS) {
      const { cuerpo, lineas } = trazadoDeForma(id, w, h)!;
      for (const [x, y] of contornoDeForma(`${cuerpo} ${lineas}`.trim()).flat()) {
        expect(Math.min(x, y)).toBeGreaterThan(0.9);
        expect(x).toBeLessThan(w - 0.9);
        expect(y).toBeLessThan(h - 0.9);
      }
    }
});

test('un tirador va donde se le lleva, sin pasar de su tope', () => {
  // La esquina de un rectángulo redondeado llega a media altura, y ni un pelo más.
  expect(tiradoresDe('roundRect', 204, 104)).toEqual([{ n: 0, x: 18.67, y: 2, eje: 'x' }]);
  expect(moverTirador('roundRect', 0, 204, 104, 32)).toBe('roundRect:30000');
  expect(moverTirador('roundRect:30000', 0, 204, 104, 150)).toBe('roundRect:50000');
  expect(moverTirador('roundRect', 0, 204, 104, -20)).toBe('roundRect:0');
  // Una flecha: el cuerpo se mide en su alto y la punta, en su lado menor. El otro ajuste se queda.
  const fina = moverTirador('rightArrow', 0, 204, 104, 42);
  expect(fina).toBe('rightArrow:20000,50000');
  expect(moverTirador(fina, 1, 204, 104, 177)).toBe('rightArrow:20000,25000');
  expect(moverTirador(fina, 1, 204, 104, 2)).toBe('rightArrow:20000,200000');
  expect(moverTirador('heart', 0, 100, 100, 20)).toBe('heart');
  for (const id of [...AJUSTABLES.map((f) => f.id), ...RETOCADAS])
    for (const { n, eje, ...en } of tiradoresDe(id, 300, 180)) {
      const movida = moverTirador(id, n, 300, 180, en[eje]);
      expect(tiradoresDe(movida, 300, 180).find((x) => x.n === n)![eje]).toBeCloseTo(en[eje], 1);
    }
});

test('el nombre de una retocada', () => {
  expect(conAjustes('roundRect', [16667])).toBe('roundRect');
  expect(conAjustes('rightArrow', [undefined, 25000.4])).toBe('rightArrow:50000,25000');
  expect(conAjustes('heart', [3])).toBe('heart');
  expect(sinAjustes('triangle:20000')).toBe('triangle');
  for (const x of [
    'roundRect:',
    'roundRect:1,2',
    'heart:3',
    'nada:3',
    'roundRect:-3',
    'roundRect:3"',
    3,
  ])
    expect(esFormaAjustada(x)).toBe(false);
  // Con la mitad del ajuste, un triángulo es el de siempre.
  expect(trazadoDeForma('triangle:50000', 100, 60)!.cuerpo).toBe('M 50 2 L 98 58 L 2 58 Z');
});

test('las esquinas y las puntas no se deforman al estirar', () => {
  // La punta de una flecha de bloque mide medio lado menor, sea la caja como sea.
  expect(trazadoDeForma('rightArrow', 204, 104)!.cuerpo).toContain('L 152 2 L 202 52 L 152 102');
  expect(trazadoDeForma('rightArrow', 404, 104)!.cuerpo).toContain('L 352 2 L 402 52 L 352 102');
});

test('en una escena se leen, se pintan y se tocan', () => {
  const leida = leer(
    JSON.stringify({
      v: 1,
      ancho: 300,
      alto: 200,
      capas: [
        {
          id: 'c',
          nombre: 'Capa',
          visible: true,
          bloqueada: false,
          nodos: [
            { id: 'a', tipo: 'forma', forma: 'donut', x: 0, y: 0, w: 100, h: 100 },
            { id: 'b', tipo: 'forma', forma: 'cube', x: 150, y: 0, w: 100, h: 100 },
          ],
        },
      ],
    }),
  );
  expect(leida.ok).toBe(true);
  const escena = (leida as { escena: Escena }).escena;
  expect(escena.capas[0]!.nodos).toHaveLength(2);
  expect(aSvg(escena).match(/<path /g)).toHaveLength(3);
  expect(aPdf(escena).length).toBeGreaterThan(500);
  expect(golpear(escena, 12, 50)?.id).toBe('a');
  expect(golpear(escena, 50, 50)).toBeUndefined(); // el hueco del anillo
  expect(golpear(escena, 200, 50)?.id).toBe('b');
});
