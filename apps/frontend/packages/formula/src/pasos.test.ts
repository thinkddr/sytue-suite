/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import vectores from '../../../../nucleo/formula/testdata/pasos.json';
import { Engine } from './index.js';
import { pasosDeFormula } from './pasos.js';

test('los pasos son los del motor de Go', () => {
  const e = new Engine({ sheets: ['Hoja1'] });
  for (const [ref, v] of Object.entries(vectores.celdas)) e.setCell('Hoja1', ref, v);
  for (const [nombre, v] of Object.entries(vectores.nombres)) e.defineName(nombre, v);
  for (const c of vectores.casos)
    expect({
      f: c.f,
      pasos: pasosDeFormula(e, 'Hoja1', c.f, 5, 5).map((p) => [
        p.antes,
        p.parte,
        p.despues,
        p.valor,
      ]),
    }).toEqual(c);
});

test('una fórmula enorme no pasa de unos cientos de pasos y acaba en su resultado', () => {
  const e = new Engine({ sheets: ['Hoja1'] });
  e.setCell('Hoja1', 'A1', '1');
  const pasos = pasosDeFormula(e, 'Hoja1', `=${Array(400).fill('A1').join('+')}`, 1, 1);
  expect(pasos.length).toBeLessThan(310);
  expect(pasos.at(-1)).toMatchObject({ antes: '', despues: '', valor: '400' });
});
