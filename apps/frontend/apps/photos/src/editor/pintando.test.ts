/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import casos from '../../../../../nucleo/photos/pintando/testdata/pintando.json';
import { PINCELES_DE_SERIE } from './catalogo-pinceles.js';
import {
  alCogerlo,
  canalesDe,
  comoEsta,
  conTrazoMas,
  DE_ENTRADA,
  enSuMascara,
  estabilizadorDe,
  mismaCapa,
  obraDe,
  obraDeAjuste,
  pintado,
  puntaCon,
  sinLoDe,
  trazoCon,
  type DeColor,
  type DeParecido,
  type Mandos,
  type Obra,
  type Puesto,
} from './pintando.js';
import { MAX_PUNTAS, type Punta } from './pintura.js';
import { validaReceta, type Mascara, type Paso, type Receta, type Trazo } from './receta.js';

const con = (m: object) => ({ ...casos.deFabrica, ...m }) as unknown as Mandos;

/** Los mismos que pasa `apps/nucleo/photos/pintando/pintando_test.go`. */
test('lo que se pinta queda como en la app', () => {
  for (const c of casos.puntas) {
    const p = puntaCon(c.punta as Punta, con(c.mandos));
    expect(p).toEqual(c.queda as Punta | null);
    expect(canalesDe(p) as string[]).toEqual(c.canales);
  }
  for (const c of casos.trazos) {
    const mas = { ...c.color, ...c.parecido } as unknown as DeColor & DeParecido;
    expect(trazoCon(con(c.mandos), mas)).toEqual(c.queda as Trazo);
  }
  interface Caso {
    paso: Paso;
    trazo: Trazo;
    punta?: Punta;
    corte?: Mascara;
    queda: Paso;
  }
  for (const c of casos.mas as unknown as Caso[]) {
    expect(conTrazoMas(c.paso, c.trazo, c.punta ?? null)).toEqual(c.queda);
  }
  for (const c of casos.borra as unknown as Caso[]) {
    expect(sinLoDe(c.paso, c.trazo, c.punta ?? null, c.corte)).toEqual(c.queda);
  }
  for (const c of casos.siguen as unknown as { a: Paso; b: Paso; si: boolean }[]) {
    expect({ ...c, si: mismaCapa(c.a, c.b) }).toEqual(c);
  }
});

test('las herramientas hacen lo que en la app', () => {
  expect(DE_ENTRADA).toEqual(casos.deEntrada);
  for (const { punta, pone, con, queda } of casos.cogidos) {
    expect(alCogerlo(punta as Punta)).toEqual(pone);
    const op = { ...DE_ENTRADA, ...pone, ...con } as typeof DE_ENTRADA;
    expect(comoEsta(punta as Punta, op)).toEqual(queda as Punta);
  }
  const puesto = casos.puesto as unknown as Puesto;
  for (const { h, op, alterna, queda, ...x } of casos.obras) {
    const q = { ...puesto, ...x } as Puesto;
    const sale = obraDe(h as 'pintar', { ...DE_ENTRADA, ...op } as typeof DE_ENTRADA, q, alterna);
    expect(sale).toEqual(queda as unknown as Obra);
  }
  for (const { capa, op, borrar, queda } of casos.ajustes) {
    const suyas = { ...DE_ENTRADA, ...op } as typeof DE_ENTRADA;
    const sale = obraDeAjuste(capa as unknown as Paso, suyas, puesto, borrar);
    expect(sale).toEqual(queda as unknown as Obra);
  }
  type EnLaMascara = { paso: Paso; trazo: Trazo; punta?: Punta; queda: Paso };
  for (const c of casos.enLaMascara as unknown as EnLaMascara[]) {
    expect(enSuMascara(c.paso, c.trazo, c.punta ?? null)).toEqual(c.queda);
  }
  interface Caso extends Obra {
    nombre: string;
    receta: Receta;
    n: number;
    trazo: Trazo;
    seleccion?: Mascara;
    fallo?: string;
    queda: Receta;
    en: number;
  }
  for (const c of casos.pintadas as unknown as Caso[]) {
    const sale = pintado(c.receta, c.n < 0 ? null : c.n, c, c.trazo, c.seleccion);
    if (c.fallo) expect(sale).toBe(c.fallo as 'llena');
    else {
      expect({ nombre: c.nombre, sale }).toEqual({ nombre: c.nombre, sale: [c.queda, c.en] });
      expect(validaReceta(c.queda)).toBeNull();
    }
  }
  expect([0, 1, 2].map((estabiliza) => estabilizadorDe({ ...DE_ENTRADA, estabiliza }))).toEqual([
    [0, 13],
    [1, 0.03],
    [2, 13],
  ]);
});

test('coger uno de serie no lo cambia', () => {
  for (const { id, punta } of PINCELES_DE_SERIE.flatMap((c) => c.pinceles)) {
    const op = { ...DE_ENTRADA, ...alCogerlo(punta) } as typeof DE_ENTRADA;
    expect([id, comoEsta(punta, op)]).toEqual([id, punta]);
  }
});

test('a una capa llena de puntas no le cabe otra, y las suyas sí', () => {
  const t: Trazo = { radio: 0.1, dureza: 1, puntos: [0.5, 0.5] };
  let p: Paso = { tipo: 'pintura' };
  for (let i = 0; i < MAX_PUNTAS; i += 1) p = conTrazoMas(p, t, { params: { flujo: i / 100 } })!;
  expect(conTrazoMas(p, t, { params: { flujo: 0.99 } })).toBeNull();
  expect(conTrazoMas(p, t, { params: { flujo: 0.03 } })?.trazos?.at(-1)?.punta).toBe(4);
});
