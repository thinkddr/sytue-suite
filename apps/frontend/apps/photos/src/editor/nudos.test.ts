/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import {
  asasDeNudos,
  cajaDeNudos,
  caminoDe,
  conCajas,
  conLoDeDentro,
  cuantosNudos,
  curvaDe,
  enElLazo,
  esCabo,
  finalesDe,
  nudoDe,
  porCenyir,
  tocar,
  vistaDe,
} from './nudos.js';
import type { Punto } from './pincelada.js';
import type { Paso } from './receta.js';
import crudos from '../../../../../nucleo/photos/trazado/testdata/nudos.json' with { type: 'json' };

interface Caso {
  que: string;
  marco: Punto;
  pasos: Paso[];
  elegidos?: number[];
  puntos?: Punto[];
  cerca?: number;
  decurvas?: boolean;
  ahora?: Paso[];
  base?: Paso[];
  sale: unknown;
}
const casos = crudos as unknown as Caso[];

function hecho(c: Caso): unknown {
  const v = vistaDe(c.pasos, c.marco);
  const elegidos = c.elegidos ?? [];
  switch (c.que) {
    case 'vista':
      return {
        nudos: v.flatMap(({ capa, primero, nudos }) =>
          nudos.map((n, i) => ({ capa, cabo: esCabo(v, primero + i), ...n })),
        ),
        asas: asasDeNudos(v, elegidos),
      };
    case 'tocar':
      return c.puntos!.map((p) => tocar(v, p, c.cerca!, elegidos));
    case 'lazo':
      return enElLazo(v, c.puntos!);
    case 'caja':
      return cajaDeNudos(v, elegidos, c.marco, c.decurvas);
    default:
      return conLoDeDentro(c.base ?? [], c.pasos, conLasMismas(c.pasos, c.ahora!), c.marco);
  }
}

/** Aquí lo que no cambia es el mismo objeto, y del JSON salen dos. */
function conLasMismas(antes: readonly Paso[], ahora: readonly Paso[]): Paso[] {
  const habia: Paso[][] = [];
  const apuntar = (pasos: readonly Paso[]) => {
    for (const p of pasos) {
      if (!p.pasos) continue;
      habia.push(p.pasos);
      apuntar(p.pasos);
    }
  };
  apuntar(antes);
  const con = (p: Paso): Paso => {
    if (!p.pasos) return p;
    const igual = habia.find((x) => JSON.stringify(x) === JSON.stringify(p.pasos));
    return { ...p, pasos: igual ?? p.pasos.map(con) };
  };
  return ahora.map(con);
}

/** Lo mismo, con los números a menos de una millonésima de lo que miden. */
function parecido(a: unknown, b: unknown, donde: string): void {
  if (typeof a === 'number' && typeof b === 'number') {
    if (Math.abs(a - b) > 2e-6 * Math.max(1, Math.abs(b))) expect(`${donde}: ${a}`).toBe(`${b}`);
  } else if (a && b && typeof a === 'object' && typeof b === 'object') {
    expect(`${donde}: ${Object.keys(a).sort()}`).toBe(`${donde}: ${Object.keys(b).sort()}`);
    for (const [k, v] of Object.entries(a)) parecido(v, (b as never)[k], `${donde}.${k}`);
  } else expect(a, donde).toBe(b as never);
}

test('los nudos se ven, se tocan y se rodean como en las apps nativas', () => {
  expect(casos.length).toBeGreaterThan(20);
  for (const [i, c] of casos.entries()) parecido(hecho(c), c.sale, `caso ${i}, ${c.que}`);
});

const cuadrado: Paso = {
  tipo: 'trazado',
  params: { x: 0.5, y: 0.5, ancho: 0.5 },
  curvas: [
    { nudos: [0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0.5, 0, 1, 1, 0, 0, 0, 0], cerrada: true },
    { nudos: [0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0] },
  ],
};

test('por dónde van las curvas, y su último tramo', () => {
  const v = vistaDe([cuadrado, { tipo: 'trazado', figura: 'elipse', params: {} }], [100, 100]);
  expect(caminoDe(v)).toBe(
    'M25 25C25 25 75 25 75 25C75 50 75 75 75 75C75 75 25 25 25 25ZM25 25C25 25 75 75 75 75',
  );
  expect(finalesDe(v)).toBe('M75 75C75 75 25 25 25 25M25 25C25 25 75 75 75 75');
  expect([cuantosNudos(v), cuantosNudos([])]).toEqual([5, 0]);
  expect(curvaDe(v, 4)).toEqual([v[1]!, 1]);
  expect([nudoDe(v, 5), nudoDe(v, 1)!.despues]).toEqual([null, [75, 50]]);
});

test('una compuesta se vuelve a ceñir si cambia lo de dentro, y no si se mueve entera', () => {
  const dentro: Paso[] = [
    { tipo: 'trazado', figura: 'elipse', params: { x: 0.5, y: 0.5, ancho: 0.5 } },
  ];
  const compuesta = (pasos: Paso[], x = 0.5): Paso => ({
    tipo: 'trazado',
    figura: 'compuesta',
    params: { x, y: 0.5, ancho: 0.5 },
    pasos,
  });
  const una = compuesta(dentro);
  const antes: Paso[] = [{ tipo: 'grupo', pasos: [una] }];
  expect(porCenyir(antes, antes)).toEqual([]);
  expect(porCenyir(antes, [{ ...antes[0]!, nombre: 'a' }])).toEqual([]);
  expect(porCenyir(antes, [{ ...una, params: { ...una.params, x: 0.2 } }])).toEqual([]);
  const otra = compuesta([compuesta([...dentro]), una]);
  const ahora: Paso[] = [{ tipo: 'invertir' }, { tipo: 'grupo', pasos: [otra] }];
  expect(porCenyir(antes, ahora)).toEqual([otra]);
  // Sin ninguna, no se toca nada.
  expect(conLoDeDentro([], [cuadrado], antes, [100, 100])).toBe(antes);

  // Lo que no cambia sigue siendo lo mismo: si no, habría que volver a ceñirlo.
  const igual = structuredClone(otra);
  expect(conCajas(ahora, [otra], [igual])).toBe(ahora);
  const cenyida = compuesta([compuesta(dentro, 0.4), compuesta(dentro)], 0.6);
  const sale = conCajas(ahora, [otra], [cenyida]);
  expect(sale[0]).toBe(ahora[0]);
  const nueva = sale[1]!.pasos![0]!;
  expect([nueva.params!.x, nueva.pasos![0]!.params!.x]).toEqual([0.6, 0.4]);
  expect(nueva.pasos![0]!.pasos).toBe(otra.pasos![0]!.pasos!);
  expect(nueva.pasos![1]).toBe(una);
});
