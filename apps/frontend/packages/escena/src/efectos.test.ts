/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import {
  bordesSuaves,
  estiloReflejo,
  filtroDentro,
  filtroResplandor,
  filtroSuave,
  idDentro,
  sanearBisel,
  sanearInterior,
  sanearReflejo,
  sanearResplandor,
  sombrasDentro,
} from './efectos.js';

// Los mismos casos que `efectos_test.go`.
test('el resplandor se lee, se escribe y se pinta', () => {
  expect(sanearResplandor('8 #2563eb')).toBe('8 #2563EB');
  expect(sanearResplandor('08 #2563EB')).toBe('8 #2563EB');
  for (const v of [
    '0 #2563EB',
    '61 #2563EB',
    '8',
    '8 rojo',
    '8 #2563EB ',
    '-3 #2563EB',
    undefined,
    8,
  ])
    expect(sanearResplandor(v)).toBeUndefined();
  expect(filtroResplandor('8 #2563EB')).toBe(
    'drop-shadow(0 0 4px #2563EB) drop-shadow(0 0 4px #2563EB)',
  );
  expect(filtroResplandor('8')).toBe('');
});

test('los bordes suaves son un radio', () => {
  expect([0, -1, 0.4, 1, 6.4, 90, Number.NaN, '6', undefined].map(bordesSuaves)).toEqual([
    undefined,
    undefined,
    undefined,
    1,
    6,
    50,
    undefined,
    undefined,
    undefined,
  ]);
  expect(filtroSuave(6)).toContain('id="suave-6"');
});

test('el reflejo es una parte y una distancia', () => {
  expect(['55 4', '055 04', '100 0'].map(sanearReflejo)).toEqual(['55 4', '55 4', '100 0']);
  for (const v of ['0 4', '101 0', '55', '55 100', '55 -1', '5.5 4', '', undefined, 55])
    expect(sanearReflejo(v)).toBeUndefined();
  expect(estiloReflejo({ parte: 55, distancia: 4 })).toEqual({
    top: 'calc(100% + 4px)',
    scale: '1 -1',
    maskImage: 'linear-gradient(to top, rgb(0 0 0 / 0.5), transparent 55%)',
  });
});

const VECTORES = new URL(
  '../../../../nucleo/office/escena/testdata/efectos-dentro.json',
  import.meta.url,
);
/** Lo guardado de una sombra interior y de un bisel, bueno y malo. */
const DENTRO: [string, string][] = [
  ['5 4 45', ''],
  ['9 0 0', ''],
  ['05 04 045', 'circle 6'],
  ['', 'angle 6'],
  ['', 'circle 1'],
  ['0 6 270', 'angle 40'],
  ['60 60 359', ''],
  ['0 0 0', 'circle 0'],
  ['61 4 45', 'round 6'],
  ['5 4 360', 'angle 41'],
  ['5 4', 'circle'],
  ['-1 4 45', 'circle 6.5'],
];

test('la sombra interior y el bisel se leen y se pintan igual que en Go', async () => {
  const vectores = DENTRO.map(([inner, bevel]) => ({
    inner,
    bevel,
    interior: sanearInterior(inner) ?? '',
    bisel: sanearBisel(bevel) ?? '',
    sombras: sombrasDentro(inner, bevel),
  }));
  if (process.env['SYTUE_ACTUALIZAR'])
    await Bun.write(VECTORES, `${JSON.stringify(vectores, null, 2)}\n`);
  expect(await Bun.file(VECTORES).json()).toEqual(vectores);
  expect(idDentro('5 4 45', 'circle 6')).toBe('dentro-5-4-45-circle-6');
  expect(filtroDentro('5 4 45', 'circle 6').match(/<feFlood/g)).toHaveLength(3);
  expect(idDentro('5 4', undefined) + filtroDentro('', undefined)).toBe('');
});
