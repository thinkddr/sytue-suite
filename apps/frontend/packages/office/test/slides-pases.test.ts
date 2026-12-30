/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Presentaciones personalizadas (slides/pases.ts), con los vectores que recorre también la app
 * nativa. Lo que hace el diálogo está en slides-lienzo.test.tsx.
 *   cd apps/frontend && bun test packages/office/test/slides-pases.test.ts
 */
import { expect, test } from 'bun:test';
import vectores from './vectores/diapos-pases.json';
import { masterBoxesFor } from '../src/editor/slides/SlidesCanvas';
import { modeloDePase, moverEn, nombreLibre, sanitizePases } from '../src/editor/slides/pases';
import type { Slide, SlidesModel } from '../src/editor/types';

const diapo = (d: string): Slide => {
  const [id = '', a] = d.split('>');
  return {
    id,
    boxes: [
      { id: `${id}1`, x: 0, y: 0, w: 1, h: 1, html: '', ...(a ? { action: Number(a) } : {}) },
    ],
  };
};

for (const c of vectores.modelos)
  test(c.nombre, () => {
    const m: SlidesModel = { slides: c.diapos.map(diapo) };
    const antes = JSON.stringify(m);
    const p = modeloDePase(m, { id: 'p', name: 'P', slides: c.pase });
    expect(
      p.slides.map((s, i) => {
        const de = c.diapos.find((d) => d.split('>')[0] === s.id)!;
        return [s.id, p.numeros[i]!, ...(de.includes('>') ? [s.boxes[0]!.action ?? 0] : [])];
      }),
    ).toEqual(c.sale);
    expect(p.total).toBe(c.diapos.length);
    expect(JSON.stringify(m)).toBe(antes);
  });

test('solo entra lo bien formado', () => {
  for (const c of vectores.sanea) expect(sanitizePases(c.entra)).toEqual(c.sale);
});

test('el número de página es el de la presentación entera', () => {
  const m: SlidesModel = {
    slides: ['a', 'b', 'c'].map(diapo),
    master: { boxes: [{ id: 'n', x: 0, y: 0, w: 9, h: 9, html: '<p>{n}/{total}</p>' }] },
  };
  const p = modeloDePase(m, { id: 'p', name: 'P', slides: ['c'] });
  expect(masterBoxesFor(p, 0)[0]!.html).toBe('<p>3/3</p>');
  expect(masterBoxesFor(m, 0)[0]!.html).toBe('<p>1/3</p>');
});

test('nombre y orden', () => {
  expect(nombreLibre([{ name: 'P 1' }, { name: 'P 3' }], (n) => `P ${n}`)).toBe('P 2');
  expect(moverEn(['a', 'b', 'c'], 0, 1)).toEqual(['b', 'a', 'c']);
  expect(moverEn(['a', 'b'], 0, -1)).toEqual(['a', 'b']);
});
