/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las máscaras de formato, con lo que enseña Excel para cada una. El motor de Go se compara
 * con este en apps/nucleo/formula/mascara_test.go.
 */
import { expect, test } from 'bun:test';
import mascaras from '../../../../nucleo/formula/testdata/mascaras.json' with { type: 'json' };
import { conMascara, REGION_CANONICA, splitSections, textoConMascara } from './mascara.js';

const es = { decimal: ',', miles: '.', idioma: 'es' };
const EUROS = '_-* #,##0.00\\ "€"_-;-* #,##0.00\\ "€"_-;_-* "-"??\\ "€"_-;_-@_-';

const DICEN: [string, number, string][] = [
  // Científica y de ingeniería.
  ['0.00E+00', 12345.678, '1.23E+04'],
  ['##0.0E+0', 12345.678, '12.3E+3'],
  ['0.00E-00', 0.00012, '1.20E-04'],
  ['0E+0', 9.99, '1E+1'],
  // Fracciones.
  ['# ?/?', 1.25, '1 1/4'],
  ['?/?', 1.25, '5/4'],
  ['# ?/8', 2.5, '2 4/8'],
  ['# ?/?', 3, '3    '],
  ['# ?/?', -0.25, '- 1/4'],
  // Literales entre las cifras.
  ['000-00-0000', 123456789, '123-45-6789'],
  ['(000) 000-0000', 9115551234, '(911) 555-1234'],
  // Miles: separan entre las cifras y dividen al final, también detrás de los decimales.
  ['0.0,,"M"', 1234567, '1.2M'],
  ['00,000', 12, '00,012'],
  ['#,##0', 1e21, '1,000,000,000,000,000,000,000'],
  // Las secciones: contable, con condición, y la que esconde el cero.
  ['#,##0_);(#,##0)', -1234, '(1,234)'],
  [EUROS, -1234.5, '-1,234.50 € '],
  [EUROS, 0, ' -   € '],
  ['[>=1000]0.0,"k";0', 1500, '1.5k'],
  ['[>=1000]0.0,"k";0', 15, '15'],
  ['0;;', 0, ''],
  // Lo que se pierde no se nota: un cero redondeado no lleva signo, y la mitad sube.
  ['0', -0.4, '0'],
  ['0 "m2"', -0.2, '0 m2'],
  ['0.00', 1.005, '1.01'],
  ['0%', 0.285, '29%'],
  // Horas: el total, las décimas, la mañana y la tarde, y el ruido binario.
  ['[h]:mm:ss', 1.5, '36:00:00'],
  ['[mm]:ss', 0.05, '72:00'],
  ['hh:mm:ss.00', 0.123456, '02:57:46.60'],
  ['h:mm AM/PM', 0.6, '2:24 PM'],
  ['hh:mm:ss', 10.5 / 24, '10:30:00'],
  // Fechas, con el 29 de febrero de 1900 que Excel cree que existió.
  ['yyyy-mm-dd', 60, '1900-02-29'],
  ['yyyy-mm-dd\\Thh:mm:ss', 45306.5, '2024-01-15T12:00:00'],
  ['[$-409]mmmm d, yyyy', 45306, 'January 15, 2024'],
  ['General "u."', 12.5, '12.5 u.'],
  ['0 m', 3, '3 m'],
];

test('una máscara enseña lo que enseña Excel', () => {
  for (const [m, n, quiero] of DICEN) {
    expect(`${m} → ${conMascara(m, n).text}`).toBe(`${m} → ${quiero}`);
  }
});

test('con la región cambian los separadores y los nombres, no la máscara', () => {
  expect(conMascara('#,##0.00', 1234.5, es).text).toBe('1.234,50');
  expect(conMascara('General', 12.5, es).text).toBe('12,5');
  expect(conMascara('dddd, d "de" mmmm', 45306, es).text).toBe('lunes, 15 de enero');
  // El idioma de la máscara manda sobre el de la región.
  expect(conMascara('[$-40C]dddd', 45306, es).text).toBe('lundi');
  // En los idiomas que declinan, el mes con su día va en genitivo.
  expect(conMascara('[$-415]d mmmm', 45306).text).toBe('15 stycznia');
  expect(conMascara('[$-415]mmmm', 45306).text).toBe('styczeń');
});

test('un texto pasa por la sección de la «@»', () => {
  expect(textoConMascara('0;-0;0;"<"@">"', 'hola').text).toBe('<hola>');
  expect(textoConMascara('0.00', 'hola').text).toBe('hola');
  expect(textoConMascara(';;;', 'hola').text).toBe('');
});

test('el color sale de la sección que toca', () => {
  expect(conMascara('[Red]-0.0;[Blue]0.0', 4)).toEqual({ text: '-4.0', color: '#DC2626' });
  expect(conMascara('[Red]-0.0;[Blue]0.0', -4)).toEqual({ text: '4.0', color: '#2563EB' });
  expect(splitSections('0;"a;b";[$-409]0')).toEqual(['0', '"a;b"', '[$-409]0']);
});

test('lo que se comprueba en Go es lo que da este motor', () => {
  for (const c of mascaras.casos) {
    mascaras.numeros.forEach((n, i) => {
      expect([c.m, n, conMascara(c.m, n, REGION_CANONICA).text]).toEqual([c.m, n, c.en[i]![0]!]);
    });
  }
});
