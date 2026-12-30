/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import { COMBINACIONES, contornoDe } from '@sytue/escena';
import { combinarCajas, seCombina } from '../src/editor/slides/combinar';
import { reanclarConectores } from '../src/editor/slides/connector';
import { formaDe } from '../src/editor/formas';
import type { SlideBox } from '../src/editor/types';

const VECTORES = new URL('./vectores/diapos-combinar.json', import.meta.url);
const SH = 540;

const caja = (id: string, x: number, y: number, mas: Partial<SlideBox> = {}): SlideBox => ({
  id,
  x,
  y,
  w: 20,
  h: 20,
  kind: 'shape',
  shape: 'rect',
  html: '',
  ...mas,
});
const ids = (): (() => string) => {
  let n = 0;
  return () => `n${++n}`;
};

const CAJAS: SlideBox[] = [
  caja('a', 10, 10, { fill: '#112233', html: '<p>Hola</p>', groupId: 'g', strokeWidth: 6 }),
  { id: 't', x: 0, y: 0, w: 10, h: 10, html: '<p>Texto</p>' },
  caja('b', 20, 20, { shape: 'ellipse', rot: 30, anims: [{ type: 'fade', order: 1 }] }),
  caja('c', 25, 5, { shape: 'rightArrow', flipH: true, w: 30, groupId: 'g' }),
  caja('l', 50, 50, { shape: 'line' }),
];

test('Go combina las cajas igual', async () => {
  const casos = COMBINACIONES.flatMap((op) =>
    [
      ['a', 'b'],
      ['b', 'a'],
      ['c', 't', 'a', 'b', 'l'],
    ].map((sel) => ({ op, sel, da: combinarCajas(CAJAS, sel, op, SH, ids()) })),
  );
  const texto = `${JSON.stringify({ alto: SH, cajas: CAJAS, casos }, null, 2)}\n`;
  if (process.env.SYTUE_ACTUALIZAR) await Bun.write(VECTORES, texto);
  expect(await Bun.file(VECTORES).json()).toEqual(JSON.parse(texto));
});

test('manda la primera que se eligió: su aspecto, su texto y su id', () => {
  const r = combinarCajas(CAJAS, ['b', 'a'], 'subtract', SH, ids())!;
  expect(r.ids).toEqual(['b']);
  expect(r.boxes.map((b) => b.id)).toEqual(['t', 'b', 'c', 'l']);
  const b = r.boxes[1]!;
  expect(b).toMatchObject({ kind: 'shape', html: '', anims: [{ type: 'fade' }] });
  // El giro ya está en el trazado.
  expect(b.rot).toBeUndefined();
  expect(formaDe(b.shape)?.labelKey).toBe('slides.shape.freeform');
  const u = combinarCajas(CAJAS, ['a', 'b'], 'union', SH, ids())!.boxes[1]!;
  expect(u).toMatchObject({ id: 'a', fill: '#112233', html: '<p>Hola</p>', strokeWidth: 6 });
});

test('dos rectángulos unidos se quedan donde estaban', () => {
  const dos = [caja('a', 10, 10), caja('b', 30, 10)];
  const r = combinarCajas(dos, ['a', 'b'], 'union', SH, ids())!;
  // El rectángulo se pinta a 1 px de su caja y lo que sale, a 2: una raya de un punto.
  const [u] = r.boxes;
  expect(u!.x).toBeCloseTo(10 - 100 / 960, 2);
  expect(u!.w).toBeCloseTo(40 + 200 / 960, 2);
  const pinta = contornoDe(u!.shape!, (u!.w / 100) * 960, (u!.h / 100) * SH);
  expect(pinta.startsWith('M 2 2 L')).toBe(true);
});

test('al fragmentar, cada trozo es una forma y solo la primera lleva el texto', () => {
  const r = combinarCajas(CAJAS, ['a', 'b'], 'fragment', SH, ids())!;
  expect(r.ids.length).toBeGreaterThan(2);
  expect(r.ids[0]).toBe('a');
  const sueltas = r.boxes.filter((b) => r.ids.slice(1).includes(b.id));
  expect(sueltas.every((b) => b.html === '' && b.fill === '#112233')).toBe(true);
});

test('un grupo que se queda en una caja deja de serlo', () => {
  expect(combinarCajas(CAJAS, ['a', 'b'], 'union', SH, ids())!.boxes[1]!.groupId).toBe('g');
  expect(combinarCajas(CAJAS, ['a', 'c'], 'union', SH, ids())!.boxes[2]!.groupId).toBeUndefined();
});

test('sin dos formas o sin nada que dejar no cambia nada', () => {
  expect(CAJAS.filter(seCombina).map((b) => b.id)).toEqual(['a', 'b', 'c']);
  expect(combinarCajas(CAJAS, ['a', 't', 'l'], 'union', SH, ids())).toBeNull();
  const lejos = [caja('a', 0, 0), caja('b', 60, 60)];
  expect(combinarCajas(lejos, ['a', 'b'], 'intersect', SH, ids())).toBeNull();
});

test('los conectores siguen a la forma que queda', () => {
  const c = (id: string, a: string, b: string) => ({
    id,
    kind: 'straight' as const,
    from: { boxId: a, anchor: 'top' as const },
    to: { boxId: b, anchor: 'left' as const },
  });
  const r = reanclarConectores([c('1', 'b', 't'), c('2', 'a', 'b')], new Set(['b']), 'a');
  expect(r).toEqual([c('1', 'a', 't')]);
});
