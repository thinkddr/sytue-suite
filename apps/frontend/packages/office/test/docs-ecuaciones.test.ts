/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las ecuaciones de la web y las del núcleo dicen lo mismo: vectores de
 * test/vectores/docus-ecuaciones.json, que escribe apps/nucleo/office/ecuacion.
 */
import { describe, expect, test } from 'bun:test';
import {
  HUECO,
  MAX_LATEX,
  PALETAS,
  PLANTILLAS,
  ecuacionHtml,
  limpiar,
  lineal,
  insertarPieza,
  loRaro,
  mathml,
} from '../src/editor/ecuaciones';
import vectores from './vectores/docus-ecuaciones.json';

interface Caso {
  latex: string;
  lineal: string;
  mathml: string;
  raro?: string;
  aparte?: string;
}

describe('ecuaciones: lo mismo que el núcleo', () => {
  for (const c of vectores.casos as Caso[]) {
    test(c.latex || '(vacía)', () => {
      expect(lineal(c.latex)).toBe(c.lineal);
      expect(loRaro(c.latex)).toBe(c.raro ?? '');
      expect(mathml(c.latex, false)).toBe(c.mathml);
      expect(mathml(c.latex, true)).toBe(
        c.aparte ?? c.mathml.replace('display="inline"', 'display="block"'),
      );
    });
  }
});

describe('ecuaciones: las paletas y las plantillas', () => {
  test('cada pieza se escribe como en el núcleo', () => {
    for (const { antes = '', elegido = '', pieza, texto, hueco } of vectores.piezas as {
      antes?: string;
      elegido?: string;
      pieza: string;
      texto: string;
      hueco: number;
    }[]) {
      const ini = antes.length;
      const fin = ini + elegido.length;
      const a = ini + (hueco < 0 ? texto.length : hueco);
      expect(insertarPieza({ texto: `${antes}${elegido}|`, ini, fin }, pieza)).toEqual({
        texto: `${antes}${texto}|`,
        ini: a,
        fin: hueco < 0 ? a : a + 1,
      });
    }
  });
  test('todo lo que ofrecen se entiende', () => {
    for (const [, latex] of PLANTILLAS) {
      expect(loRaro(latex)).toBe('');
      expect(latex).toContain(HUECO);
    }
    for (const lista of Object.values(PALETAS)) {
      for (const [orden, c] of lista) {
        expect(loRaro(`\\${orden}`)).toBe('');
        expect(lineal(`\\${orden}`)).toBe(c);
      }
    }
  });
});

describe('ecuaciones: lo que llega de fuera', () => {
  test('ni una hondura absurda ni un texto enorme la tumban', () => {
    expect(loRaro('{'.repeat(3000))).not.toBe('');
    expect(mathml('\\sqrt'.repeat(700), true)).toContain('<msqrt>');
    expect(lineal('x'.repeat(MAX_LATEX + 50))).toHaveLength(MAX_LATEX);
    expect(limpiar(`  a\n b${'x'.repeat(MAX_LATEX)}`)).toHaveLength(MAX_LATEX);
  });
  test('su texto no se escapa de su atributo ni de su MathML', () => {
    const malo = '\\text{<img src=x>}" onclick="x';
    expect(ecuacionHtml(malo, false)).not.toContain('<img');
    expect(ecuacionHtml(malo, false)).not.toContain('" onclick="');
    expect(mathml(malo, false)).not.toContain('<img');
    expect(mathml('constructor \\toString \\begin{__proto__}a\\end{__proto__}', false)).toContain(
      'toString',
    );
  });
});
