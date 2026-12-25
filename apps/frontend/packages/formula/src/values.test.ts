import { describe, expect, test } from 'bun:test';
import { coerceNumber, ERR, textoDeLiteral, textoForzado, valorLiteral } from './values.js';

test('coerceNumber acepta decimales y exponentes sin ambigüedad', () => {
  expect(coerceNumber('12')).toBe(12);
  expect(coerceNumber('12.')).toBe(12);
  expect(coerceNumber('.5')).toBe(0.5);
  expect(coerceNumber('1.25e-2')).toBe(0.0125);
  expect(coerceNumber('1.2.3')).toBe(ERR.VALUE);
});

test('coerceNumber maneja una entrada numérica larga', () => {
  expect(coerceNumber(`${'1'.repeat(100_000)}x`)).toBe(ERR.VALUE);
});

describe('el texto de una celda', () => {
  test('un apóstrofo delante lo deja en texto, y no se lee', () => {
    expect(valorLiteral('007')).toBe(7);
    expect(valorLiteral("'007")).toBe('007');
    expect(valorLiteral("'=1+1")).toBe('=1+1');
    expect(valorLiteral("'TRUE")).toBe('TRUE');
    expect(valorLiteral("'90s")).toBe("'90s"); // aquí es una letra más
  });

  test('textoForzado y textoDeLiteral son inversas', () => {
    for (const s of ['007', '1.50', '12%', 'TRUE', '=x', ' {=A1}', "'007", "'90s", 'hola', '']) {
      expect(textoDeLiteral(textoForzado(s))).toBe(s);
      expect(valorLiteral(textoForzado(s))).toBe(s);
    }
    expect(textoForzado('hola')).toBe('hola');
  });
});
