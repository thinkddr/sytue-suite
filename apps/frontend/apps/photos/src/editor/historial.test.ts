/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import casos from '../../../../../nucleo/photos/historia/testdata/casos.json' with { type: 'json' };
import {
  alEmpezar,
  conCaptura,
  corregir,
  editar,
  futurosDe,
  historialDe,
  irA,
  otroFuturo,
  paraGuardar,
  queCambio,
  restaurada,
  seleccionar,
  sinCaptura,
  type Historial,
  type Momento,
} from './historial.js';
import { validaReceta, type Mascara, type Paso, type Receta } from './receta.js';

const momento = (receta: Receta, seleccion?: Mascara, captura?: string): Momento => ({
  id: 1,
  antes: 0,
  sigue: 0,
  receta,
  seleccion,
  cuando: 0,
  captura,
});

interface CasoDeCambio {
  nombre: string;
  antes: Receta | null;
  habia?: Mascara;
  ahora: Receta;
  cogido?: Mascara;
  captura?: string;
  que: string;
  tipo?: string;
  parte?: string;
}
for (const c of casos.cambios as unknown as CasoDeCambio[])
  test(`qué cambió: ${c.nombre}`, () => {
    const sale = queCambio(
      c.antes ? momento(c.antes, c.habia) : undefined,
      momento(c.ahora, c.cogido, c.captura),
    );
    expect({ que: sale.que, tipo: sale.paso?.tipo, parte: sale.parte }).toEqual({
      que: c.que as typeof sale.que,
      tipo: c.tipo as never,
      parte: c.parte,
    });
  });

interface Orden {
  receta?: Receta;
  ir?: number;
  otro?: number;
  coge?: Mascara | null;
  captura?: string;
  cuando?: number;
  quita?: number;
  restaura?: number;
}
function hecha(h: Historial, o: Orden, n: number): Historial {
  const { cuando = (n + 1) * 1000 } = o;
  if (o.receta) return editar(h, o.receta, undefined, cuando);
  if (o.ir) return irA(h, o.ir);
  if (o.otro) return otroFuturo(h, o.otro);
  if (o.captura !== undefined) return conCaptura(h, o.captura, cuando);
  if (o.quita) return sinCaptura(h, o.quita);
  if (o.restaura) {
    const cual = h.capturas.find((c) => c.cuando === o.restaura)!;
    return restaurada(h, cual, cual.nombre ?? '', cuando);
  }
  return seleccionar(h, o.coge ?? undefined, undefined, cuando);
}

interface CasoDeGuardar {
  nombre: string;
  receta: Receta;
  hace: Orden[];
  bytes: number;
  queda: Receta;
}
for (const c of casos.guardar as unknown as CasoDeGuardar[])
  test(`lo que se guarda: ${c.nombre}`, () => {
    const sale = paraGuardar(c.hace.reduce(hecha, historialDe(c.receta)), c.bytes);
    expect(sale).toEqual(c.queda);
    expect(validaReceta(sale)).toBeNull();
    expect(paraGuardar(historialDe(sale), c.bytes)).toEqual(sale);
  });

test('mover un mando y quitar otra cosa a la vez son un cambio aparte', () => {
  const [mando, otra]: Paso[] = [
    { tipo: 'exposicion', params: { valor: 1 } },
    { tipo: 'invertir', params: { opacidad: 1 } },
  ];
  const con = (...pasos: Paso[]): Receta => ({ version: 1, pasos });
  let h = historialDe(con(otra!));
  h = editar(h, con(mando!, otra!));
  h = editar(h, con({ ...mando!, params: { valor: 2 } }));
  expect(h.momentos).toHaveLength(4);
});

test('solo se cuentan los futuros de donde se cambió de idea', () => {
  const con = (tipo: Paso['tipo']): Receta => ({ version: 1, pasos: [{ tipo }] });
  let h = editar(historialDe({ version: 1, pasos: [] }), con('invertir'));
  h = editar(irA(editar(h, con('byn')), 1), con('giro'));
  expect([...futurosDe(h)]).toEqual([[1, 2]]);
});

test('el historial no crece sin fin', () => {
  const numero = (n: number): Receta => ({
    version: 1,
    pasos: [{ tipo: 'invertir', nombre: `n${n}`, params: { opacidad: 1 } }],
  });
  let h = historialDe({ version: 1, pasos: [] });
  for (let n = 0; n < 540; n += 1) h = editar(h, numero(n));
  expect(h.momentos).toHaveLength(500);
  expect(h.momentos[0]).toMatchObject({ antes: 0, receta: numero(40) });
  expect(h.receta).toEqual(numero(539));
});

test('no caben más capturas de las que hay, ni de las que admite el servicio de una vez', () => {
  const muchas = (h: Historial) =>
    Array.from({ length: 20 }, (_, n) => n).reduce((x, n) => conCaptura(x, '', n), h).capturas;
  expect(muchas(historialDe({ version: 1, pasos: [] }))).toHaveLength(16);
  const tabla = 'a'.repeat(200 * 1024);
  expect(muchas(historialDe({ version: 1, pasos: [{ tipo: 'lut', tabla }] }))).toHaveLength(2);
});

test('lo que el núcleo termina después no es otro cambio', () => {
  const con = (...pasos: Paso[]): Receta => ({ version: 1, pasos });
  const [a, b, c, d] = [0, 1, 2, 3].map((valor) =>
    con({ tipo: 'exposicion', params: { valor: valor / 10 } }),
  ) as [Receta, Receta, Receta, Receta];
  let h = editar(historialDe(a), b, 'x');
  h = editar(h, c, 'x');
  // Un gesto sale de lo que había antes de él, no de cómo va.
  expect(alEmpezar(h, 'x')).toEqual(a);
  expect(alEmpezar(h, 'y')).toBe(c);
  expect(alEmpezar(h)).toBe(c);
  const hecha = corregir(h, c, d);
  expect(hecha.receta).toBe(d);
  expect(hecha.momentos).toHaveLength(h.momentos.length);
  expect(irA(hecha, hecha.ahora).receta).toBe(d);
  // Si ya hay otra, llega tarde.
  expect(corregir(hecha, c, b)).toBe(hecha);
});
