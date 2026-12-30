/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las reglas, la cuadrícula, a qué se pega lo que se mueve y lo que mide, con los casos de Go.
 *
 * VISTO EN ROJO (2026-12-29) con unos setenta fallos puestos a mano en las cuentas, uno cada vez.
 */
import { expect, test } from 'bun:test';
import crudo from '../../../../../nucleo/photos/ayudas/testdata/casos.json';
import type { Ayudas } from './ayudas.js';
import {
  casillasDe,
  compasDe,
  familiasDe,
  fina,
  lineasDeFamilia,
  aLaMarca,
  marcasDe,
  margenesDe,
  rumbosDe,
  type Compas,
  type Rect,
  type Tramo,
} from './cuadriculas.js';
import {
  conTallas,
  cuadrar,
  dianasDe,
  elegirCandidatas,
  pegar,
  pegarEnRecta,
  piezaDePunto,
  piezaEntera,
  siguen,
  type Iman,
  type Rama,
} from './iman.js';
import { areaDe, entrePuntos, perimetroDe, recta, separacion } from './medir.js';
import { contiene, deRect, objetoDe, type Objeto } from './objetos.js';
import type { Punto } from './pincelada.js';
import type { Paso } from './receta.js';

type Params = Record<string, number>;

const CASOS = crudo as unknown as {
  compases: { unidad: number; escala: number; enteras: boolean; sale: Compas }[];
  marcas: {
    desde: number;
    hasta: number;
    origen: number;
    unidad: number;
    compas: Compas;
    sale: unknown;
    sitios: Punto;
    cerca: Punto;
  }[];
  cuadriculas: {
    q: Params;
    hoja: Punto;
    minimo: number;
    gruesas: (Tramo[] | null)[] | null;
    finas: (Tramo[] | null)[] | null;
    margenes: Rect | null;
    casillas: Rect[] | null;
    rumbos: number[];
    rectas: [Punto, Punto][];
  }[];
  medidas: { a: Rect; b: Rect; entre: unknown; separacion: Tramo[] }[];
  objetos: {
    paso: Paso;
    hoja: Punto;
    mide: Punto | null;
    sale: Objeto | null;
    area: number;
    perimetro: number;
    dentro: { punto: Punto; si: boolean }[] | null;
  }[];
  pegadas: {
    iman: Iman;
    ayudas: Ayudas;
    hoja: Punto;
    capas: Paso[] | null;
    cogido: Rect | null;
    entera: Rect | null;
    punto: Punto;
    ejes: [boolean, boolean];
    fijo: Punto | null;
    hacia: [number, number];
    sale: { d: Punto; senyales: unknown[] | null };
    recta: { d: Punto; senyales: unknown[] | null };
    cuadrar: Punto;
  }[];
  candidatas: {
    iman: Iman;
    ramas: Rama[];
    movidas: number[] | null;
    recientes: number[] | null;
    sale: number[];
  }[];
  siguen: { cuales: number[]; antes: number[]; ahora: number[] | null; sale: number[] | null }[];
};
const REGLAS = [
  { cada: 100, partes: 10 },
  { cada: 100, partes: 10 },
] as const;

/** `hay`, con los números de `quiere` donde son el mismo: no todas las máquinas redondean igual. */
function casi(hay: unknown, quiere: unknown): unknown {
  if (typeof hay === 'number' && typeof quiere === 'number')
    return Math.abs(hay - quiere) < 1e-5 ? quiere : hay;
  if (Array.isArray(hay)) {
    const suyos = Array.isArray(quiere) ? (quiere as unknown[]) : [];
    return hay.map((v, i) => casi(v, suyos[i]));
  }
  if (hay === null || typeof hay !== 'object') return hay;
  const suyo = (quiere ?? {}) as Record<string, unknown>;
  return Object.fromEntries(Object.entries(hay).map(([k, v]) => [k, casi(v, suyo[k])]));
}
const esCasi = (que: string, hay: unknown, quiere: unknown): void =>
  expect({ que, es: casi(hay, quiere) }).toEqual({ que, es: quiere });

test('las reglas, como en Go', () => {
  for (const [i, c] of CASOS.compases.entries())
    esCasi(`el compás ${i}`, compasDe(c.unidad, c.escala, c.enteras), c.sale);
  for (const [i, c] of CASOS.marcas.entries()) {
    esCasi(`la regla ${i}`, marcasDe(c.desde, c.hasta, c.origen, c.unidad, c.compas), c.sale);
    const cerca = c.sitios.map((v) => aLaMarca(v, c.origen, c.unidad, c.compas));
    esCasi(`su marca más cercana, ${i}`, cerca, c.cerca);
  }
});

test('la cuadrícula, los márgenes, las columnas e ir recto, como en Go', () => {
  for (const [i, c] of CASOS.cuadriculas.entries()) {
    const hay = familiasDe(c.q, c.hoja, REGLAS).map((f) =>
      lineasDeFamilia(fina(f, c.minimo), c.hoja),
    );
    const que = `la cuadrícula ${i}`;
    esCasi(
      que,
      [hay.map((l) => l.gruesas), hay.map((l) => l.finas)],
      [(c.gruesas ?? []).map((l) => l ?? []), (c.finas ?? []).map((l) => l ?? [])],
    );
    esCasi(que, margenesDe(c.q, c.hoja) ?? null, c.margenes);
    esCasi(que, casillasDe(c.q, c.hoja), c.casillas ?? []);
    esCasi(que, rumbosDe(c.q, c.hoja), c.rumbos);
    for (const [p, r] of c.rectas) esCasi(que, recta([50, 50], p, c.rumbos), r);
  }
});

test('lo que mide, como en Go', () => {
  for (const [i, { a, b, entre, separacion: lineas }] of CASOS.medidas.entries()) {
    esCasi(`la medida ${i}`, entrePuntos([a[0], a[1]], [b[2], b[3]]), entre);
    esCasi(`la separación ${i}`, separacion(a, b), lineas);
  }
  for (const [i, c] of CASOS.objetos.entries()) {
    const o = objetoDe(c.paso, c.hoja, () => c.mide ?? undefined);
    const que = `el objeto ${i}`;
    if (!c.sale || !o) {
      expect({ que, hay: !!o }).toEqual({ que, hay: !!c.sale });
      continue;
    }
    // De los redondos, en los casos no va el contorno.
    esCasi(que, { ...o, borde: c.sale.borde ? o.borde : null }, c.sale);
    for (const { punto, si } of c.dentro!) {
      expect({ que, punto, si: contiene(o, punto, 30) }).toEqual({ que, punto, si });
    }
    expect(areaDe(o.borde)).toBeCloseTo(c.area, 4);
    expect(areaDe(o.borde.toReversed())).toBeCloseTo(c.area, 4);
    expect(perimetroDe(o.borde, o.abierto)).toBeCloseTo(c.perimetro, 4);
  }
});

test('a qué se pega lo que se mueve, como en Go', () => {
  for (const [i, c] of CASOS.pegadas.entries()) {
    const objetos = (c.capas ?? [])
      .map((p) => objetoDe(p, c.hoja, () => [80, 40]))
      .filter((o) => o !== undefined);
    const familias = familiasDe(c.ayudas.params ?? {}, c.hoja, REGLAS);
    const todas = dianasDe(c.iman, c.ayudas, c.hoja, objetos, c.cogido ?? undefined, familias);
    const d = c.fijo ? conTallas(todas, c.fijo, c.hacia) : todas;
    const z = c.entera
      ? piezaEntera(c.entera, deRect(c.entera).claves)
      : piezaDePunto(c.punto, c.ejes);
    const sale = pegar(d, z, c.iman.alcance);
    esCasi(`la pegada ${i}`, sale, { ...c.sale, senyales: c.sale.senyales ?? [] });
    const recto = pegarEnRecta(d, [30, 40], c.punto, c.iman.alcance);
    esCasi(`la recta ${i}`, recto, { ...c.recta, senyales: c.recta.senyales ?? [] });
    esCasi(`el cuadre ${i}`, cuadrar(c.iman, [z.caja[0], z.caja[1]], sale.d), c.cuadrar);
  }
});

test('de la punta de un contorno abierto no se vuelve a su principio', () => {
  const borde: Punto[] = [
    [0, 0],
    [100, 0],
    [100, 100],
  ];
  const a = (abierto: boolean) => {
    const codo = { caja: [0, 0, 100, 100], borde, claves: [], abierto } as const;
    const d = { lineas: [], familias: [], cajas: [], claves: [], bordes: [codo] };
    return pegar(d, piezaDePunto([50, 52]), 8).d;
  };
  expect([a(false), a(true)]).toEqual([
    [1, -1],
    [0, 0],
  ]);
});

test('a qué capas, como en Go', () => {
  for (const [i, c] of CASOS.candidatas.entries()) {
    const m = { ...c.iman, candidatas: c.iman.candidatas || 'todas' };
    const sale = elegirCandidatas(m, c.ramas, c.movidas ?? [], c.recientes ?? []);
    expect({ i, sale }).toEqual({ i, sale: c.sale });
  }
  for (const c of CASOS.siguen) {
    expect([c.ahora, siguen(c.cuales, c.antes, c.ahora ?? [])]).toEqual([c.ahora, c.sale ?? []]);
  }
});
