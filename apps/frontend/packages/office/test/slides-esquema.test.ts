/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La vista de esquema: los casos compartidos con la app nativa y lo que la web añade (no
 * mutar, conservar la identidad de lo que no cambia).
 * Ejecutar: cd apps/frontend/packages/office && bun test test/slides-esquema.test.ts
 */
import { describe, expect, test } from 'bun:test';
import {
  ascender,
  borrarSiVacia,
  cajasDeEsquema,
  conRenglones,
  degradar,
  escribirEnEsquema,
  leerValor,
  partirDiapo,
  renglonesDe,
  valorDe,
} from '../src/editor/slides/esquema';
import type { Slide, SlideBox } from '../src/editor/types';
import vectores from './vectores/diapos-esquema.json';

const diapo = (cajas: readonly string[], i: number): Slide => ({
  id: `s${i}`,
  boxes: cajas.map((html, k) => ({ id: `b${k}`, x: 0, y: 0, w: 10, h: 10, html }) as SlideBox),
});

describe('los renglones de una caja', () => {
  for (const [caso, html, quiero] of vectores.renglones as [string, string, string | null][])
    test(`lee: ${caso}`, () => {
      const rs = renglonesDe(html);
      expect(rs && valorDe(rs)).toBe(quiero);
    });

  for (const [caso, html, nuevo, quiero] of vectores.escribir as [string, string, string, string][])
    test(`escribe: ${caso}`, () => {
      const queda = conRenglones(html, leerValor(nuevo));
      expect(queda).toBe(quiero);
      const rs = renglonesDe(queda);
      if (rs) expect(valorDe(rs)).toBe(nuevo);
    });

  // Escribir y borrar letra a letra, que es lo que hace quien teclea: cada paso se lee igual que
  // se escribió, o el cursor saltaría al final.
  test('teclear letra a letra se lee siempre como se escribe', () => {
    const texto = 'Hola  mundo ↵\n\tuno \n\t\tdos↵\n\n\ttres & <4>\u00a0';
    let html = '<h1><span style="color:red">x</span></h1>';
    for (let n = 0; n <= texto.length * 2; n++) {
      const v = texto.slice(0, n <= texto.length ? n : texto.length * 2 - n);
      html = conRenglones(html, leerValor(v));
      expect(valorDe(renglonesDe(html)!)).toBe(v);
    }
  });
});

describe('las diapositivas', () => {
  for (const c of vectores.diapos)
    test(c.caso, () => {
      const slides = c.slides.map(diapo);
      if (c.extra)
        Object.assign(slides[c.extra[0] as number]!, { [c.extra[1] as string]: c.extra[2] });
      const antes = structuredClone(slides);
      const [i, caja, a, b] = c.args as [number, number, never, never];
      const nueva = diapo(c.nueva ?? [], 99);
      const sale =
        c.op === 'partir'
          ? partirDiapo(slides, i, `b${caja}`, a, b, nueva)
          : c.op === 'ascender'
            ? ascender(slides, i, `b${caja}`, a, nueva)
            : c.op === 'degradar'
              ? degradar(slides, i)
              : borrarSiVacia(slides, i);
      expect(sale && sale.map((s) => s.boxes.map((x) => x.html))).toEqual(c.sale as string[][]);
      expect(slides).toEqual(antes);
    });

  test('escribir en una no toca la identidad de las demás', () => {
    const slides = [diapo(['<h1>a</h1>', '<p>x</p>'], 0), diapo(['<h1>b</h1>'], 1)];
    const sale = escribirEnEsquema(slides, 0, 'b0', 'aa');
    expect(sale[1]).toBe(slides[1]!);
    expect(sale[0]!.boxes[1]).toBe(slides[0]!.boxes[1]!);
    expect(sale[0]!.boxes[0]!.html).toBe('<h1>aa</h1>');
  });

  test('el título es la caja que empieza por un encabezado, y mejor si dice algo', () => {
    const s = diapo(['<p>pie</p>', '<h1><br></h1>', '<h2>Sí</h2>'], 0);
    expect(cajasDeEsquema(s).titulo?.id).toBe('b2');
    expect(cajasDeEsquema(s).resto.map((b) => b.id)).toEqual(['b0', 'b1']);
    expect(cajasDeEsquema(diapo(['<p>solo texto</p>'], 0)).titulo).toBeUndefined();
  });
});
