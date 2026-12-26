/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Un texto que se leería como otra cosa («007», «=no es una fórmula») se guarda con un
 * apóstrofo delante: en la celda se lee sin él, no cuenta como número y al editarla se ve.
 */
import { afterEach, expect, test } from 'bun:test';
import { act } from 'preact/test-utils';
import { montarHoja, type Lienzo } from './lienzo-hoja';
import { lienzoDeHoja } from '../src/editor/sheets/mando';
import {
  cellStyleCss,
  htmlLiteral,
  sanitizeNumFmt,
  stripHtml,
  textoLiteral,
} from '../src/editor/sheets/format';

let l: Lienzo | null = null;
afterEach(() => {
  l?.cerrar();
  l = null;
});

test('el apóstrofo de un texto forzado no se lee, y el de un texto cualquiera sí', () => {
  expect(textoLiteral("'007")).toBe('007');
  expect(textoLiteral("<b>'=1+1</b>")).toBe('=1+1');
  expect(textoLiteral("''007")).toBe("'007");
  expect(textoLiteral("'90s")).toBe("'90s");
  expect(textoLiteral("l'hiver")).toBe("l'hiver");
  expect(htmlLiteral(`<div style="text-align:center"><b>'007</b></div>`)).toBe(
    '<div style="text-align:center"><b>007</b></div>',
  );
  expect(htmlLiteral("l'hiver")).toBe("l'hiver");
});

test('un salto escrito como <br> es un salto', () => {
  expect(stripHtml('uno<br>dos<BR />tres')).toBe('uno\ndos\ntres');
});

test('con el texto ajustado se respetan los saltos y los espacios', () => {
  expect(cellStyleCss({ wrap: true })['whiteSpace']).toBe('pre-wrap');
});

test('una máscara admite los 255 caracteres de Excel', () => {
  const mask = `0"${'x'.repeat(252)}"`;
  expect(sanitizeNumFmt({ id: 'custom', mask })).toEqual({ id: 'custom', mask });
});

test('en el lienzo se lee sin el apóstrofo y no suma', () => {
  l = montarHoja(
    { A1: "'007", A2: '5', A3: '=SUM(A1:A2)', A4: "'=1+1", A5: '=A1&"!"', B1: "'1234" },
    { formats: { B1: { id: 'thousands' } } },
  );
  expect(l.texto('A1')).toBe('007');
  expect(l.texto('A3')).toBe('5');
  expect(l.texto('A4')).toBe('=1+1');
  expect(l.texto('A5')).toBe('007!');
  expect(l.texto('B1')).toBe('1234');
});

test('combinar el contenido junta lo que se leía, y una sola celda se queda como estaba', () => {
  l = montarHoja({ A1: "'007", B1: '=1+1', A3: '=2+2' });
  const combinar = (de: string, a: string): void => {
    l!.pulsar(de);
    l!.pulsar(a, { shiftKey: true });
    act(() => lienzoDeHoja.sheetCommandHandler?.('merge', 'content'));
  };
  combinar('A1', 'B1');
  expect(l.guardado()?.sheets[0]?.cells['A1']).toBe('007 2');
  combinar('A3', 'B3');
  expect(l.guardado()?.sheets[0]?.cells['A3']).toBe('=2+2');
});
