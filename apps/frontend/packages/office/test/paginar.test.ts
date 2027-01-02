/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El reparto en páginas contra sus vectores, los mismos que los de la app nativa. Los renglones
 * miden 10 px y en la hoja corriente caben diez.
 */
import { describe, expect, test } from 'bun:test';
import { paginar, type HojaDePapel, type Tramo } from '../src/editor/canvas/paginar';
import vectores from './vectores/paginado.json';

/** Un tramo escrito: `n` renglones o, si no se parte, hasta `y2`. */
interface Escrito extends Omit<Tramo, 'y2' | 'celdas' | 'renglones'> {
  y2?: number;
  n?: number;
  notasDe?: Record<string, number[]>;
  celdas?: Escrito[][];
}
interface Caso {
  nombre: string;
  hojas?: HojaDePapel[];
  notas?: number[];
  tramos: Escrito[];
  cortes: [string, number, number, number][];
  filas?: [string, number][];
  paginas: Record<string, unknown>[];
}

function leer({ n, notasDe, celdas, ...t }: Escrito): Tramo {
  const renglones = Array.from({ length: n ?? 0 }, (_, i) => ({
    y: t.y + i * 10,
    y2: t.y + i * 10 + 10,
    notas: notasDe?.[i] ?? [],
  }));
  return {
    ...t,
    y2: t.y2 ?? t.y + renglones.length * 10,
    ...(n !== undefined && { renglones: () => renglones }),
    ...(celdas && { celdas: celdas.map((c) => c.map(leer)) }),
  };
}

describe('en qué página cae cada renglón', () => {
  for (const c of vectores.casos as unknown as Caso[])
    test(c.nombre, () => {
      const r = paginar(
        c.tramos.map(leer),
        c.hojas ?? [vectores.hoja],
        c.notas ?? [],
        vectores.hueco,
      );
      expect(r.cortes.map((x) => [x.ruta.join('.'), x.renglon, x.baja, x.pagina])).toEqual(
        c.cortes,
      );
      expect(r.filas.map((f) => [f.ruta.join('.'), f.crece])).toEqual(c.filas ?? []);
      expect(r.paginas).toHaveLength(c.paginas.length);
      r.paginas.forEach((p, i) => expect(p).toMatchObject(c.paginas[i]!));
      expect(r.paginas.map((p) => p.blanca === true)).toEqual(
        c.paginas.map((p) => p.blanca === true),
      );
    });
});
