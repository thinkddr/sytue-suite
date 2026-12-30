/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Reutilizar diapositivas» (slides/reutilizar.ts), con los vectores que recorre también la app
 * nativa. Lo que hace el diálogo está en slides-lienzo.test.tsx.
 *   cd apps/frontend && bun test packages/office/test/slides-reutilizar.test.ts
 */
import { expect, test } from 'bun:test';
import vectores from './vectores/diapos-reutilizar.json';
import { slideVisuals } from '../src/editor/slides/SlidesCanvas';
import { conEstilo, reutilizar } from '../src/editor/slides/reutilizar';
import { sanearModelo } from '../src/editor/slides/cargar';
import {
  comentariosDeFichero,
  comentariosParaLlevar,
  leerAnclaDiapo,
} from '../src/editor/slides/anclaDiapo';
import type { CommentItem, Slide, SlideLayout, SlidesModel } from '../src/editor/types';

const op = (tras: number, conservar: boolean) => {
  let n = 0;
  return {
    tras,
    conservar,
    titulo: 'Origen',
    nuevoId: () => `n${++n}`,
    aspecto: slideVisuals,
    serie: () => vectores.serie as SlideLayout[],
  };
};

for (const c of vectores.casos)
  test(c.nombre, () => {
    const destino = c.destino as unknown as SlidesModel;
    const antes = JSON.stringify([destino, c.origen]);
    const r = reutilizar(
      destino,
      c.origen as unknown as SlidesModel,
      c.indices,
      op(c.tras, c.conservar),
    );
    expect(r.slides.slice(c.tras + 1, c.tras + 1 + r.n)).toEqual(c.slides as never);
    expect(r.slides.filter((s) => destino.slides.includes(s))).toEqual(destino.slides);
    expect(r.master).toEqual(('master' in c ? c.master : undefined) as never);
    expect(JSON.stringify([destino, c.origen])).toBe(antes);
  });

for (const c of vectores.secciones)
  test(`secciones: ${c.nombre}`, () => {
    const con = (xs: (string | null)[], p: string): Slide[] =>
      xs.map((section, i) => ({ id: `${p}${i}`, boxes: [], ...(section !== null && { section }) }));
    const r = reutilizar(
      { slides: con(c.destino, 'd') },
      { slides: con(c.origen, 'o') },
      c.indices,
      {
        ...op(c.tras, false),
        secciones: 'Resto',
      },
    );
    expect(r.slides.map((s) => s.section ?? null)).toEqual(c.sale);
    expect([...r.ids.keys()]).toEqual(c.indices.map((i) => `o${i}`));
    expect([...r.ids.values()]).toEqual(
      r.slides.slice(c.tras + 1, c.tras + 1 + r.n).map((s) => s.id),
    );
    // Sin pedirlas, se quedan en la otra.
    const sin = reutilizar(
      { slides: con(c.destino, 'd') },
      { slides: con(c.origen, 'o') },
      c.indices,
      op(c.tras, false),
    );
    expect(sin.slides.filter((s) => s.section).length).toBe(c.destino.filter(Boolean).length);
  });

test('los hilos se van con sus diapositivas: los abiertos, con sus respuestas y su autoría', () => {
  const { entran, nuevas, salen } = vectores.comentarios;
  expect(
    comentariosParaLlevar(
      entran as unknown as CommentItem[],
      new Map(Object.entries(nuevas)),
      (id) => `En ${id}`,
    ),
  ).toEqual(salen as never);
  for (const mala of [null, 'x', {}, { slide: '' }, { slide: 3 }, { slide: 'x'.repeat(301) }])
    expect(leerAnclaDiapo(mala)).toBeNull();
});

test('los hilos de un fichero se llevan igual, con la autoría que ya traen', () => {
  const { entran, salen } = vectores.comentariosDeFichero;
  expect(
    comentariosParaLlevar(
      comentariosDeFichero(entran),
      new Map([['s2', 'n1']]),
      (id) => `En ${id}`,
    ),
  ).toEqual(salen as never);
});

test('el estilo se escribe por párrafos y no toca lo que ya dice el suyo', () => {
  for (const c of vectores.estilo) expect(conEstilo(c.html, 'color:#FF0000')).toBe(c.sale);
});

test('traer dos veces con el tema de origen no repite la disposición', () => {
  const c = vectores.casos[4]!;
  const destino = c.destino as unknown as SlidesModel;
  const origen = c.origen as unknown as SlidesModel;
  const uno = reutilizar(destino, origen, [0], op(0, true));
  const dos = reutilizar({ ...destino, ...uno }, origen, [1], op(0, true));
  expect(dos.master).toBeUndefined();
  expect(dos.slides[1]!.layout).toBe('diseno-1');
});

test('lo que no es una presentación no se abre', () => {
  for (const x of [null, 3, {}, { slides: [] }, { slides: [null] }, { slides: [{ id: 'a' }] }])
    expect(sanearModelo(x)).toBeNull();
});
