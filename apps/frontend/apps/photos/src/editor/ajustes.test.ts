/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los mismos casos que `ajustes_test.go` y `receta_test.go`: sus JSON viven con Fyne.
 */
import { expect, test } from 'bun:test';
import enderezar from '../../../../../fyne/apps/photos/testdata/enderezar.json';
import edicion from '../../../../../fyne/apps/photos/testdata/edicion.json';
import {
  conFiltro,
  conGrados,
  conValor,
  deshacer,
  DESLIZADORES,
  editar,
  FILTROS,
  filtroDe,
  girada,
  historialDe,
  pegarAjustes,
  recetaPendiente,
  rehacer,
  restablecer,
  valorDe,
  type Deslizador,
} from './ajustes.js';
import { cajaEnderezada } from './motor.js';
import { recetaVacia, validaReceta, type Paso, type Receta } from './receta.js';

/** «giro:90» → el paso. */
function paso(s: string): Paso {
  const [tipo, v] = s.split(':') as [Paso['tipo'], string];
  const clave = tipo === 'giro' || tipo === 'enderezar' ? 'grados' : 'valor';
  return { tipo, params: { [clave]: Number(v) } };
}
const receta = (pasos: readonly string[]): Receta => ({ version: 1, pasos: pasos.map(paso) });

test('la caja enderezada mide lo mismo que en Go', () => {
  for (const c of enderezar)
    expect(cajaEnderezada(c.ancho, c.alto, c.grados)).toEqual(c.queda as [number, number]);
});

test('los filtros son los de Fyne, se quitan al repetirlos y validan', () => {
  const valores = FILTROS.map((f): [string, number[]] => [f.id, [...f.valores]]);
  expect(Object.fromEntries(valores)).toEqual(edicion.filtros);
  for (const f of FILTROS) {
    const puesta = conFiltro(receta(['giro:90', 'exposicion:3']), f.id);
    expect(validaReceta(puesta)).toBeNull();
    expect(filtroDe(puesta)).toBe(f.id);
    expect(puesta.pasos[0]).toEqual(paso('giro:90'));
    expect(DESLIZADORES.map((d) => valorDe(puesta, d))).toEqual([...f.valores]);
    expect(conFiltro(puesta, f.id)).toEqual(receta(['giro:90']));
  }
  expect(filtroDe(recetaVacia())).toBeNull();
});

for (const c of edicion.historial)
  test(`historial: ${c.nombre}`, () => {
    let h = historialDe(receta(c.pasos));
    for (const orden of c.ordenes) {
      if (orden === 'deshacer') h = deshacer(h);
      else if (orden === 'rehacer') h = rehacer(h);
      else if (orden === 'restablecer') h = restablecer(h);
      else {
        const p = paso(orden);
        h = editar(
          h,
          p.tipo === 'enderezar'
            ? conGrados(h.receta, p.params!.grados!)
            : conValor(h.receta, p.tipo as Deslizador, p.params!.valor!),
        );
      }
    }
    expect(h.receta).toEqual(receta(c.quedan));
    expect(h.deshechos).toHaveLength(c.rehacibles);
  });

test('un cambio de varios pasos se deshace y se rehace de una vez', () => {
  const antes = receta(['giro:90', 'exposicion:0.3']);
  let h = editar(historialDe(antes), conFiltro(antes, 'vivido'));
  h = editar(h, conValor(h.receta, 'saturacion', 0.5));
  h = editar(h, girada(h.receta));
  h = deshacer(h);
  // El giro y el retoque son de un paso; el filtro, no: vuelve a la exposición de antes.
  h = deshacer(h);
  expect(DESLIZADORES.map((d) => valorDe(h.receta, d))).toEqual([0.1, 0.2, 0, 0]);
  h = deshacer(editar(historialDe(antes), conFiltro(antes, 'vivido')));
  expect(h.receta).toEqual(antes);
  expect(filtroDe(rehacer(h).receta)).toBe('vivido');
});

for (const c of edicion.pegar)
  test(`pegar ajustes: ${c.nombre}`, () => {
    const destino = receta(c.destino);
    expect(pegarAjustes(destino, receta(c.copiada), c.todo)).toEqual(receta(c.queda));
    expect(destino).toEqual(receta(c.destino));
  });

for (const c of edicion.lote)
  test(`girar varias: ${c.nombre}`, () => {
    const previo = c.previo && {
      base: receta(c.previo.base),
      objetivo: receta(c.previo.objetivo),
    };
    const r = recetaPendiente(receta(c.actual), girada, previo);
    expect(r?.objetivo ?? null).toEqual(c.queda && receta(c.queda));
  });

test('pegar lo que la foto ya tiene no es un guardado', () => {
  const r = receta(['exposicion:1']);
  expect(recetaPendiente(r, (x) => pegarAjustes(x, r))).toBeNull();
});
