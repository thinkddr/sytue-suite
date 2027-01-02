/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import type { SearchResult } from '@sytue/api-clients';
import {
  MAX_INTERACCIONES,
  correosABuscar,
  respuestaValida,
  unirInteracciones,
} from './interacciones.js';

/** Un resultado de los casos: origen, id e instante en milisegundos (o ninguno). */
type Caso = [string, string, number | null];
interface Casos {
  correos: { nombre: string; crudos: string[]; quiero: string[] }[];
  union: { nombre: string; listas: Caso[][]; quiero: string[] }[];
  validas: { nombre: string; hay: number; caidos: string[]; quiero: boolean }[];
}

// Los mismos casos que recorre interacciones_test.go en las apps nativas.
const casos = (await Bun.file(
  new URL('../../../../../fyne/contactos/testdata/interacciones.json', import.meta.url),
).json()) as Casos;

const r = ([source, id, timestamp]: Caso): SearchResult =>
  ({
    source,
    id,
    title: id,
    url: `/${source}/${id}`,
    ...(timestamp === null ? {} : { timestamp }),
  }) as SearchResult;

test.each(casos.correos)('correosABuscar: $nombre', ({ crudos, quiero }) => {
  expect(correosABuscar(crudos)).toEqual(quiero);
});

test.each(casos.union)('unirInteracciones: $nombre', ({ listas, quiero }) => {
  const out = unirInteracciones(listas.map((l) => l.map(r)));
  expect(out.map((x) => `${x.source}:${x.id}`)).toEqual(quiero);
  expect(out.length).toBeLessThanOrEqual(MAX_INTERACCIONES);
});

test.each(casos.validas)('respuestaValida: $nombre', ({ hay, caidos, quiero }) => {
  const results = Array.from({ length: hay }, (_, i) => r(['mail', String(i), i]));
  const fallidos = caidos.map((source) => ({ source, error: 'x' }) as never);
  expect(respuestaValida({ results, fallidos })).toBe(quiero);
});
