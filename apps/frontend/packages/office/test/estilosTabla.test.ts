/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los estilos de tabla. Los mismos casos los mira `apps/nucleo/office/tablas`; para regenerarlos:
 * SYTUE_ACTUALIZAR=1 bun test, y `bun run format`.
 */
import { expect, test } from 'bun:test';
import {
  aspectosDeTabla,
  COLORES_DE_TABLA,
  conOrdenDeTabla,
  escribirEstiloDeTabla,
  FAMILIAS_DE_TABLA,
  leerEstiloDeTabla,
  PARTES_DE_TABLA,
  type SitioDeCelda,
} from '../src/editor/estilosTabla';

const rejilla = (filas: number, columnas: number): SitioDeCelda[] =>
  Array.from({ length: filas * columnas }, (_, k) => ({
    r: Math.floor(k / columnas),
    c: k % columnas,
    rs: 1,
    cs: 1,
  }));

/** 4 × 4, con celdas que ocupan varias filas y columnas, también en el encabezado y en el total. */
const COMBINADA: SitioDeCelda[] = [
  { r: 0, c: 0, rs: 2, cs: 1 },
  { r: 0, c: 1, rs: 1, cs: 3 },
  { r: 1, c: 1, rs: 2, cs: 2 },
  { r: 1, c: 3, rs: 1, cs: 1 },
  { r: 2, c: 0, rs: 1, cs: 1 },
  { r: 2, c: 3, rs: 2, cs: 1 },
  { r: 3, c: 0, rs: 1, cs: 3 },
];

const ATRIBUTOS = [
  null,
  '',
  'media-blue',
  '  oscura-red   filas  encabezado inventada ',
  'media-blue ultima primera total',
  'media-fucsia encabezado',
  'MEDIA-blue',
  'encabezado media-blue',
];
const ORDENES = [
  'rejilla-green',
  'none',
  'parte:total',
  'parte:filas',
  'parte:otra',
  'rejilla-green total',
  'rejilla',
  '',
];

test('los estilos de tabla, iguales en la web y en la nativa', async () => {
  const puesto = leerEstiloDeTabla('media-blue filas ultima')!;
  const todas = PARTES_DE_TABLA.join(' ');
  const tablas = [
    ...FAMILIAS_DE_TABLA.flatMap((f, k) => [
      { estilo: `${f}-${COLORES_DE_TABLA[k]!} encabezado filas`, filas: 4, columnas: 3 },
      { estilo: `${f}-${COLORES_DE_TABLA[k + 2]!} ${todas}`, filas: 4, columnas: 4 },
      { estilo: `${f}-blue ${todas}`, filas: 4, columnas: 4, celdas: COMBINADA },
    ]),
    { estilo: 'media-red', filas: 2, columnas: 2 },
    { estilo: 'oscura-red total encabezado', filas: 1, columnas: 2 },
    { estilo: 'lineas-red columnas primera', filas: 2, columnas: 4 },
  ];
  const casos = {
    atributos: ATRIBUTOS.map((v) => {
      const da = leerEstiloDeTabla(v);
      return { v, da, escrito: da && escribirEstiloDeTabla(da) };
    }),
    ordenes: ORDENES.flatMap((orden) =>
      [null, puesto].map((de) => {
        const da = conOrdenDeTabla(de, orden);
        return {
          orden,
          de: de && escribirEstiloDeTabla(de),
          vale: da !== undefined,
          da: da ? escribirEstiloDeTabla(da) : null,
        };
      }),
    ),
    tablas: tablas.map(({ estilo, filas, columnas, ...x }) => {
      const celdas = 'celdas' in x ? x.celdas! : rejilla(filas, columnas);
      return {
        estilo,
        filas,
        columnas,
        celdas: celdas.map((s) => [s.r, s.c, s.rs, s.cs]),
        da: aspectosDeTabla(leerEstiloDeTabla(estilo)!, celdas, filas, columnas).map((a) =>
          [a.fondo, a.tinta, a.negrita ? 'n' : '', ...a.bordes].join('|'),
        ),
      };
    }),
  };
  const fichero = `${import.meta.dir}/vectores/tablas.json`;
  if (process.env.SYTUE_ACTUALIZAR) await Bun.write(fichero, JSON.stringify(casos, null, 2));
  expect(casos).toEqual(await Bun.file(fichero).json());
});

test('la letra blanca de los encabezados se lee sobre su color', () => {
  const luz = (h: string): number =>
    [0, 2, 4]
      .map((k) => Number.parseInt(h.slice(k, k + 2), 16) / 255)
      .map((v) => (v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4))
      .reduce((s, v, k) => s + v * [0.2126, 0.7152, 0.0722][k]!, 0);
  for (const color of COLORES_DE_TABLA) {
    const [a] = aspectosDeTabla(
      { familia: 'media', color, partes: ['encabezado'] },
      rejilla(2, 1),
      2,
      1,
    );
    expect(a!.tinta).toBe('FFFFFF');
    expect(1.05 / (luz(a!.fondo) + 0.05)).toBeGreaterThanOrEqual(4.5);
  }
});

test('las rayas que comparten dos celdas son la misma', () => {
  for (const familia of FAMILIAS_DE_TABLA) {
    const as = aspectosDeTabla(
      { familia, color: 'blue', partes: [...PARTES_DE_TABLA] },
      rejilla(3, 3),
      3,
      3,
    );
    for (const k of [0, 1, 2, 3, 4, 5]) expect(as[k]!.bordes[2]).toBe(as[k + 3]!.bordes[0]);
    for (const k of [0, 1, 3, 4, 6, 7]) expect(as[k]!.bordes[1]).toBe(as[k + 1]!.bordes[3]);
  }
});
