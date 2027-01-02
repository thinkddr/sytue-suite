/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * En qué páginas sale una hoja: los mismos vectores que el servicio, que es quien imprime
 * (apps/nucleo/office/model/sheet_paginas_test.go).
 */
import { expect, test } from 'bun:test';
import { spanUnits } from '../src/editor/sheets/ocultas';
import { hiddenUnits } from '../src/editor/sheets/outline';
import { type PaginasHoja, paginasDeHoja } from '../src/editor/sheets/paginas';
import type { SheetData } from '../src/editor/types';
import vectores from './vectores/calcus-paginas.json';

interface Caso {
  nota: string;
  hoja: SheetData;
  cajas?: [number, number, number, number][];
  esperado: { escala: number; areas: PaginasHoja['areas'] | null };
}

for (const c of vectores.casos as unknown as Caso[])
  test(c.nota, () => {
    const filas = new Set([
      ...hiddenUnits(c.hoja.rowGroups ?? []),
      ...spanUnits(c.hoja.hiddenRows, 1000),
    ]);
    const cajas = (c.cajas ?? []).map(([x, y, w, h]) => ({ x, y, w, h }));
    const got = paginasDeHoja(c.hoja, { fila: (r) => filas.has(r), columna: () => false }, cajas);
    expect(got?.areas ?? null).toEqual(c.esperado.areas);
    if (got) expect(got.escala).toBeCloseTo(c.esperado.escala, 6);
  });
