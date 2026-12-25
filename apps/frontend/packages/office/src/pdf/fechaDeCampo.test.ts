/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
// Los mismos que pasa el motor (`TestElDiaDeUnCampoDeFecha`).
import casos from '../../../../../nucleo/pdf/testdata/fechas.json';
import type { Campo } from './api';
import { conDia, eligeDia, fechaEscrita } from './fechaDeCampo';

test('el calendario lee y escribe las fechas como el motor', () => {
  expect(casos.length).toBeGreaterThan(40);
  for (const { patron, escrito, fecha, dia, queda } of casos)
    expect([
      patron,
      escrito,
      fechaEscrita(patron, escrito)?.toISOString().slice(0, 19) ?? '',
      conDia(patron, escrito, dia),
    ]).toEqual([patron, escrito, fecha, queda]);
});

test('se elige en un calendario lo que lleva un día, un mes o un año', () => {
  const c = (patron: string, mas: Partial<Campo> = {}): Campo => ({
    nombre: 'f',
    tipo: 'texto',
    pagina: 0,
    rect: [0, 0, 1, 1],
    solo_lectura: false,
    obligatorio: false,
    formato: { clase: 'fecha', patron },
    ...mas,
  });
  for (const patron of ['dd/mm/yyyy', 'mm/yyyy', 'yyyy', 'mmm', 'd HH:MM'])
    expect([patron, eligeDia(c(patron))]).toEqual([patron, true]);
  for (const patron of ['HH:MM', 'dddd', '\\d', '', 'd'.repeat(65)])
    expect([patron, eligeDia(c(patron))]).toEqual([patron, false]);
  for (const mas of [
    { solo_lectura: true },
    { calculado: true },
    { varias_lineas: true },
    { tipo: 'desplegable' as const },
    { formato: { clase: 'hora', patron: 'd' } },
  ])
    expect(eligeDia(c('dd/mm/yyyy', mas as Partial<Campo>))).toBe(false);
});
