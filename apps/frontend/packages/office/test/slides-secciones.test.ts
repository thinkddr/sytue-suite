/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Secciones de una presentación: los casos compartidos con la app nativa y lo que la web
 * añade (no mutar, conservar la identidad de lo que no cambia, protección).
 * Ejecutar: cd apps/frontend/packages/office && bun test test/slides-secciones.test.ts
 */
import { describe, expect, test } from 'bun:test';
import {
  borrarDiapo,
  moverSeccion,
  nombreDeSeccion,
  ponerSeccion,
  quitarSeccion,
  quitarSecciones,
  reorderSlides,
  seccionesDe,
} from '../src/editor/slides/secciones';
import { cambioProtegido, conBloqueadoOriginal } from '../src/editor/slides/proteger';
import type { Slide, SlidesModel } from '../src/editor/types';
import vectores from './vectores/diapos-secciones.json';

const diapos = (l: readonly string[]): Slide[] =>
  l.map((x) => {
    const [id, section] = x.split('=');
    return { id: id!, boxes: [], ...(section ? { section } : {}) };
  });
const escrito = (s: readonly Slide[]): string[] =>
  s.map((x) => ('section' in x ? `${x.id}=${x.section}` : x.id));

const aplicar = (s: Slide[], op: string, args: readonly (number | string)[]): Slide[] => {
  const [a, b] = args as [number, number];
  if (op === 'mover') return reorderSlides(s, a, b);
  if (op === 'borrar') return borrarDiapo(s, a);
  if (op === 'poner') return ponerSeccion(s, a, args[1] as string, 'Pred');
  if (op === 'quitar') return quitarSeccion(s, a);
  if (op === 'quitarTodas') return quitarSecciones(s);
  if (op === 'moverSeccion') return moverSeccion(s, a, b as -1 | 1);
  throw new Error(op);
};

describe('casos compartidos', () => {
  for (const c of vectores.casos)
    test(c.nombre, () => {
      const antes = diapos(c.antes);
      expect(escrito(aplicar(antes, c.op, c.args))).toEqual(c.despues);
      expect(escrito(antes)).toEqual(c.antes); // sin mutar
    });
  test('las secciones que se ven', () => {
    for (const l of vectores.listas)
      expect(
        seccionesDe(diapos(l.diapos)).map((s) => [s.nombre, s.desde, s.n] as (string | number)[]),
      ).toEqual(l.secciones);
  });
});

test('mover nunca pierde ni duplica diapositivas, y la primera sigue con marca', () => {
  const antes = diapos(['a=A', 'b', 'c=C', 'd=D', 'e', 'f']);
  for (let i = 0; i < antes.length; i++)
    for (let j = 0; j < antes.length; j++) {
      const out = reorderSlides(antes, i, j);
      expect(out[j]!.id).toBe(antes[i]!.id);
      expect(out.map((s) => s.id).toSorted()).toEqual(['a', 'b', 'c', 'd', 'e', 'f']);
      expect(out[0]!.section).toBeDefined();
    }
});

test('el nombre se recorta y lo que no es texto no vale', () => {
  expect(nombreDeSeccion('  Datos ')).toBe('Datos');
  expect([nombreDeSeccion(' '), nombreDeSeccion(3), nombreDeSeccion(undefined)]).toEqual([
    undefined,
    undefined,
    undefined,
  ]);
  expect(nombreDeSeccion('x'.repeat(500))).toHaveLength(200);
});

test('las secciones no son contenido de una diapositiva bloqueada', () => {
  const base: SlidesModel = { slides: diapos(['a', 'b']), protect: { slides: ['a'] } };
  const con: SlidesModel = { ...base, slides: ponerSeccion(base.slides, 1, 'B', 'Pred') };
  expect(cambioProtegido(base, con)).toBe(false);
  expect(escrito(conBloqueadoOriginal(con, base).slides)).toEqual(['a=Pred', 'b=B']);
  expect(
    cambioProtegido(base, { ...con, slides: con.slides.map((s) => ({ ...s, bg: '#000000' })) }),
  ).toBe(true);
});
