/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El orden y los filtros de los comentarios contra los VECTORES COMPARTIDOS con la app nativa
 * (`listacomentarios_test.go`).
 */
import { expect, test } from 'bun:test';
import { readFileSync } from 'node:fs';
import { docsT } from '../i18n';
import type { AnotacionLeida } from './api';
import {
  abrenHilo,
  agruparComentarios,
  hilosVisibles,
  ORDENES,
  type FiltroDeComentarios,
} from './listaDeComentarios';
import { filtroQueVale, opcionesDeFiltro } from './OrdenDeComentarios';

const v = JSON.parse(
  readFileSync(new URL('../../test/vectores/certipdf-comentarios.json', import.meta.url), 'utf8'),
) as {
  anotaciones: AnotacionLeida[];
  ordenes: Record<string, [string, string, number[]][]>;
  opciones: Record<string, [string, string][]>;
  filtros: { filtro: FiltroDeComentarios; sale: number[] }[];
};
const t = docsT('es');

test('por página, autor, fecha, tipo, estado y color', () => {
  for (const [orden] of ORDENES) {
    const grupos = agruparComentarios(v.anotaciones, abrenHilo(v.anotaciones), orden, t, 'es');
    expect(grupos.map((g) => [g.clave, g.titulo, g.de])).toEqual(v.ordenes[orden]!);
  }
  expect(agruparComentarios([], [], 'pagina', t, 'es')).toEqual([]);
});

test('lo que se filtra', () => {
  for (const { filtro, sale } of v.filtros) {
    expect(hilosVisibles(v.anotaciones, filtro, 'Ana')).toEqual(sale);
  }
});

test('se ofrece lo que hay, y lo que ya no está no filtra', () => {
  const opciones = opcionesDeFiltro(v.anotaciones, t, 'es', 'Ana');
  expect(opciones).toEqual(v.opciones as typeof opciones);
  // Sin saber quién mira no hay marca suya.
  expect(opcionesDeFiltro(v.anotaciones, t, 'es', '').estado).toEqual(
    v.opciones.estado!.filter(([k]) => k !== 'visto' && k !== 'sinver'),
  );
  expect(filtroQueVale({ texto: 'x', autor: 'Eva', tipo: 'pdf.kind.Square' }, opciones)).toEqual({
    texto: 'x',
    tipo: 'pdf.kind.Square',
  });
  expect(filtroQueVale({ autor: '' }, opciones)).toEqual({ autor: '' });
});
