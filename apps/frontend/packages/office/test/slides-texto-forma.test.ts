/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La tinta del texto de una forma (`tintaDeForma`): la misma que pone `model.TintaDeForma`, con
 * los casos de slides_forma_texto_test.go.
 *   cd apps/frontend && bun test packages/office/test/slides-texto-forma.test.ts
 */
import { expect, test } from 'bun:test';
import { seEscribe, textoLlano, tintaDeForma } from '../src/editor/slides/textoForma';

test('la tinta de la diapositiva si se lee sobre el relleno; si no, blanca o negra', () => {
  expect(tintaDeForma('#475569', '#0A0A0A')).toBe('#FFFFFF');
  expect(tintaDeForma('#FED7AA', '#0A0A0A')).toBe('#0A0A0A');
  expect(tintaDeForma('#FED7AA', '#FFFFFF')).toBe('#0A0A0A');
  // Sin relleno se lee sobre la diapositiva: la suya.
  expect(tintaDeForma('transparent', '#0A0A0A')).toBe('#0A0A0A');
  // La que no dice el suyo lleva el de serie, que es oscuro.
  expect(tintaDeForma(undefined, '#0A0A0A')).toBe('#FFFFFF');
});

test('se escribe en los textos y en las formas, no en una línea', () => {
  expect(seEscribe({})).toBe(true);
  expect(seEscribe({ kind: 'shape', shape: 'ellipse' })).toBe(true);
  expect(seEscribe({ kind: 'shape', shape: 'line' })).toBe(false);
  expect(seEscribe({ kind: 'shape', shape: 'arrow' })).toBe(false);
  expect(seEscribe({ kind: 'image' })).toBe(false);
  expect(textoLlano('<p style="text-align:center">&nbsp;<br></p>')).toBe('');
});
