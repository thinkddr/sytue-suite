/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import {
  COMBINACIONES,
  combinar,
  conPuntos,
  formaDeTrazado,
  type Combinacion,
} from './combinar.js';
import { FORMAS_CATALOGO } from './catalogo.js';
import { contornoDe, esFormaLibre, soloLineas, trazadoDeForma } from './trazadoForma.js';
import { leer } from './serializar.js';

const VECTORES = new URL(
  '../../../../nucleo/office/escena/testdata/combinar.json',
  import.meta.url,
);

const caja = (x: number, y: number, w: number, h: number): string =>
  `M ${x} ${y} L ${x + w} ${y} L ${x + w} ${y + h} L ${x} ${y + h} Z`;
const movida = (d: string, dx: number, dy: number): string =>
  conPuntos(d, (x, y) => `${Math.round((x + dx) * 100) / 100} ${Math.round((y + dy) * 100) / 100}`);

const A = caja(0, 0, 100, 60);
const B = caja(50, 30, 100, 60);
const CIRCULO = contornoDe('ellipse', 80, 80);

/** Dentro o fuera de un trazado, por paridad, con las curvas en 64 cuerdas. */
function dentro(d: string, px: number, py: number): boolean {
  let si = false;
  const lado = (a: number, b: number, c: number, e: number): void => {
    if (b > py !== e > py && px < a + ((py - b) / (e - b)) * (c - a)) si = !si;
  };
  const t = d.split(' ');
  let [ix, iy, x, y] = [0, 0, 0, 0];
  for (let i = 0; i < t.length;) {
    const orden = t[i++];
    const n = (k: number): number => Number(t[i + k]);
    if (orden === 'C') {
      let [ax, ay] = [x, y];
      for (let k = 1; k <= 64; k++) {
        const [s, u] = [k / 64, 1 - k / 64];
        const de = (p: number, q: number, r: number, v: number): number =>
          u * u * u * p + 3 * u * u * s * q + 3 * u * s * s * r + s * s * s * v;
        const [bx, by] = [de(x, n(0), n(2), n(4)), de(y, n(1), n(3), n(5))];
        lado(ax, ay, bx, by);
        [ax, ay] = [bx, by];
      }
      [x, y] = [n(4), n(5)];
      i += 6;
    } else if (orden === 'Z') {
      lado(x, y, ix, iy);
      [x, y] = [ix, iy];
    } else {
      if (orden === 'M') {
        if (i > 1) lado(x, y, ix, iy);
        [ix, iy] = [n(0), n(1)];
      } else lado(x, y, n(0), n(1));
      [x, y] = [n(0), n(1)];
      i += 2;
    }
  }
  return si;
}

const CASOS: { op: Combinacion; formas: string[] }[] = COMBINACIONES.flatMap((op) =>
  [
    [A, B],
    [caja(0, 0, 200, 120), movida(CIRCULO, 60, 20)],
    [CIRCULO, movida(CIRCULO, 40, 0)],
    [A, caja(100, 0, 50, 60)],
    [A, A],
    [A, B, movida(CIRCULO, 30, 10)],
    [contornoDe('star', 120, 120, 1), movida(contornoDe('heart', 120, 120), 25.5, 12.25)],
    [contornoDe('cylinder', 90, 140), movida(contornoDe('cloud', 160, 90), 10, 40)],
  ].map((formas) => ({ op, formas })),
);

test('Go combina igual', async () => {
  const casos = CASOS.map((c) => ({ ...c, da: combinar(c.op, c.formas) }));
  const formas = ['rect', 'ellipse', 'star', 'cylinder', 'line', 'heart', 'donut', 'leftBrace'].map(
    (forma) => {
      const contorno = contornoDe(forma, 160, 90, 1.5);
      return { forma, contorno, ...(contorno && { libre: formaDeTrazado(contorno, 1.5) }) };
    },
  );
  const texto = `${JSON.stringify({ casos, formas }, null, 2)}\n`;
  if (process.env.SYTUE_ACTUALIZAR) await Bun.write(VECTORES, texto);
  expect(await Bun.file(VECTORES).json()).toEqual(JSON.parse(texto));
});

test('las cinco operaciones sobre dos rectángulos', () => {
  expect(combinar('union', [A, B])).toEqual([
    'M 0 0 L 100 0 L 100 30 L 150 30 L 150 90 L 50 90 L 50 60 L 0 60 Z',
  ]);
  expect(combinar('intersect', [A, B])).toEqual(['M 100 30 L 100 60 L 50 60 L 50 30 Z']);
  expect(combinar('subtract', [A, B])).toEqual(['M 0 0 L 100 0 L 100 30 L 50 30 L 50 60 L 0 60 Z']);
  expect(combinar('fragment', [A, B])).toHaveLength(3);
  expect(combinar('combine', [A, B])[0]!.match(/M/g)).toHaveLength(2);
});

test('lo que se pega se une sin costura, y lo que se quita a sí mismo no deja nada', () => {
  expect(combinar('union', [A, caja(100, 0, 50, 60)])).toEqual([caja(0, 0, 150, 60)]);
  expect(combinar('subtract', [A, A])).toEqual([]);
  expect(combinar('intersect', [A, caja(200, 0, 10, 10)])).toEqual([]);
  // Dos lados que casi coinciden no dejan una raya.
  expect(combinar('subtract', [caja(0, 0, 100, 100), caja(0.01, 0, 100, 100)])).toEqual([]);
});

test('un agujero sigue siendo curvo y se queda en su pieza', () => {
  const [hueco] = combinar('subtract', [caja(0, 0, 200, 120), movida(CIRCULO, 60, 20)]);
  expect(hueco!.match(/M/g)).toHaveLength(2);
  expect(hueco!.match(/C/g)).toHaveLength(4);
  const piezas = combinar('fragment', [caja(0, 0, 200, 120), movida(CIRCULO, 60, 20)]);
  expect(piezas.map((p) => p.match(/M/g)!.length).sort((a, b) => a - b)).toEqual([1, 2]);
});

test('cada punto queda dentro o fuera según la operación, con formas al azar', () => {
  let semilla = 7;
  const azar = (n: number): number => {
    semilla = (semilla * 48_271) % 2_147_483_647;
    return semilla % n;
  };
  const ids = ['rect', 'ellipse', 'triangle', 'star', 'cylinder', 'callout'].concat(
    FORMAS_CATALOGO.filter((f) => !soloLineas(f.id)).map((f) => f.id),
  );
  const una = (): string =>
    movida(
      contornoDe(ids[azar(ids.length)]!, 40 + azar(160), 40 + azar(160)),
      azar(100),
      azar(100),
    );
  for (let vez = 0; vez < 60; vez++) {
    const formas = Array.from({ length: 2 + azar(2) }, una);
    const salen = COMBINACIONES.map((op) => combinar(op, formas));
    for (let k = 0; k < 60; k++) {
      const [x, y] = [azar(3000) / 10 + 0.037, azar(3000) / 10 + 0.041];
      const en = formas.map((d) => dentro(d, x, y));
      const n = en.filter(Boolean).length;
      // Pegado a un borde, las cuerdas de una prueba y de otra no tienen por qué coincidir.
      const cerca = [-0.4, 0.4].some((dx) =>
        [-0.4, 0.4].some((dy) => formas.some((d, i) => dentro(d, x + dx, y + dy) !== en[i])),
      );
      if (cerca) continue;
      const quiero = [n > 0, n % 2 === 1, n > 0, n === formas.length, n === 1 && en[0]];
      salen.forEach((ds, i) => {
        const cuantas = ds.filter((d) => dentro(d, x, y)).length;
        expect([vez, COMBINACIONES[i], cuantas]).toEqual([
          vez,
          COMBINACIONES[i],
          quiero[i] ? 1 : 0,
        ]);
      });
    }
  }
});

test('el resultado es una forma que se pinta donde estaba', () => {
  const [d] = combinar('subtract', [caja(10, 20, 200, 120), movida(CIRCULO, 60, 40)]);
  const r = formaDeTrazado(d!, 1);
  expect(esFormaLibre(r.forma)).toBe(true);
  [r.x, r.y, r.w, r.h].forEach((n, i) => expect(n).toBeCloseTo([7, 17, 206, 126][i]!, 6));
  const otra = movida(contornoDe(r.forma, r.w, r.h, 1), r.x, r.y);
  const numeros = (s: string): number[] =>
    s
      .split(' ')
      .map(Number)
      .filter((n) => !Number.isNaN(n));
  numeros(otra).forEach((n, i) => expect(Math.abs(n - numeros(d!)[i]!)).toBeLessThan(0.02));
});

test('una forma libre es solo un trazado con su gramática', () => {
  for (const f of ['M 0 0 L 1 0 L 1 1 Z', '|M 0 0 L 1 1', 'M 0 0 C 0 1 1 1 1 0 Z|M 0.5 0 L 0.5 1'])
    expect(esFormaLibre(f)).toBe(true);
  for (const f of [
    '',
    '|',
    'M 0 0',
    'M 0 0 L 1',
    'L 0 0 Z',
    'M 0 0 L 1e9 0 Z',
    'M 0 0 L 1 1"><script>',
  ])
    expect(esFormaLibre(f)).toBe(false);
  expect(esFormaLibre(`M 0 0${' L 1 1'.repeat(8000)}`)).toBe(false);
  expect(soloLineas('|M 0 0 L 1 1')).toBe(true);
  expect(trazadoDeForma('M 0 0 L 1 1 Z', 104, 54)).toEqual({
    cuerpo: 'M 2 2 L 102 52 Z',
    lineas: '',
  });
});

test('una escena guarda una forma libre y no lo que no lo es', () => {
  const con = (forma: string): unknown => {
    const l = leer(
      JSON.stringify({
        v: 1,
        ancho: 100,
        alto: 100,
        capas: [
          {
            id: 'c',
            nombre: 'c',
            visible: true,
            bloqueada: false,
            nodos: [{ id: 'a', tipo: 'forma', forma, x: 0, y: 0, w: 10, h: 10 }],
          },
        ],
      }),
    );
    return l.ok && (l.escena.capas[0]!.nodos[0] as { forma: string }).forma;
  };
  expect(con('M 0 0 L 1 0 L 1 1 Z')).toBe('M 0 0 L 1 0 L 1 1 Z');
  expect(con('M 0 0 <')).toBe('rect');
});
