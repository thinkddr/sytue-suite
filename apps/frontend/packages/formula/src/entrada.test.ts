/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se teclea en cada idioma y cómo se guarda. Lo mismo, contra Go, en
 * testdata/entradas.json (scripts/entradas.ts).
 */
import { describe, expect, test } from 'bun:test';
import {
  entradaDeCelda,
  formulaCanonica,
  formulaLocal,
  interpretarEntrada,
  regionDe,
  textoParaEditar,
  type FormatoDeEntrada,
} from './entrada.js';
import { cargarNombres } from './nombres.js';

const ES = regionDe('es', await cargarNombres('es'));
const DE = regionDe('de', await cargarNombres('de'));
const FR = regionDe('fr', await cargarNombres('fr'));
const EN = regionDe('en');
const PL = regionDe('pl', await cargarNombres('pl'));
const SV = regionDe('sv', await cargarNombres('sv'));

const lee = (s: string, r = ES): string => interpretarEntrada(s, r, 2026).raw;
const formato = (s: string, r = ES): FormatoDeEntrada | undefined =>
  interpretarEntrada(s, r, 2026).formato;

describe('números', () => {
  test('con la coma y los miles de cada sitio', () => {
    expect(lee('1,5')).toBe('1.5');
    expect(lee('-0,25')).toBe('-0.25');
    expect(lee('1.234,50')).toBe('1234.50');
    expect(formato('1.234,50')).toEqual({ id: 'thousands', decimals: 2 });
    expect(lee('1.234')).toBe('1234');
    expect(lee('1.234', EN)).toBe('1.234');
    expect(lee('1,234.5', EN)).toBe('1234.5');
    expect(lee('1 234,5', FR)).toBe('1234.5');
    expect(lee('1\u202f234,5', FR)).toBe('1234.5');
    expect(formato('1,5')).toBeUndefined();
  });

  test('un punto que no puede ser de miles es de decimales', () => {
    expect(lee('1.5')).toBe('1.5');
    expect(lee('0.125')).toBe('0.125');
    expect(lee('1,234.5')).toBe('1234.5');
  });

  test('moneda, porcentaje, contable, científica y fracción', () => {
    expect(interpretarEntrada('1.234,5 €', ES, 2026)).toEqual({
      raw: '1234.5',
      formato: { id: 'currency', decimals: 2 },
    });
    expect(lee('€ 12,30', regionDe('nl'))).toBe('12.30');
    expect(formato('$5')).toEqual({ id: 'custom', mask: '"$"#,##0' });
    expect(interpretarEntrada('7 %', ES, 2026)).toEqual({
      raw: '0.07',
      formato: { id: 'percent', decimals: 0 },
    });
    expect(lee('12,5%')).toBe('0.125');
    expect(lee('(1.234)')).toBe('-1234');
    expect(interpretarEntrada('1,5e3', ES, 2026)).toEqual({
      raw: '1.5e3',
      formato: { id: 'custom', mask: '0.00E+00' },
    });
    expect(lee('3 1/2')).toBe('3.5');
  });

  test('un código postal, un teléfono o una cuenta no pierden cifras', () => {
    expect(lee('08001')).toBe("'08001");
    expect(lee('+34600111222')).toBe("'+34600111222");
    expect(lee('4111111111111111')).toBe('4111111111111111'); // cabe entera
    expect(lee('12345678901234567890')).toBe("'12345678901234567890");
    expect(lee("'12")).toBe("'12");
  });

  test('lo que no es un número se queda en texto', () => {
    for (const s of ['1.2.3', '12,34,56', '1..2', '5 kg', 'A1', '-', '12-B', '1,2 %x']) {
      expect(lee(s)).toBe(s);
    }
  });
});

describe('fechas y horas', () => {
  test('con día, mes y año', () => {
    for (const s of ['15/3/2024', '15-3-2024', '15.3.2024', '2024-03-15', '15/3/24']) {
      expect(interpretarEntrada(s, ES, 2026)).toEqual({ raw: '45366', formato: { id: 'date' } });
    }
    expect(lee('15. 3. 2024', regionDe('cs'))).toBe('45366');
    expect(lee('2024. 03. 15.', regionDe('hu'))).toBe('45366');
    expect(lee('31/2/2024')).toBe('31/2/2024');
  });

  test('sin año es de este, y con el nombre del mes', () => {
    expect(interpretarEntrada('15/3', ES, 2026)).toEqual({
      raw: '46096',
      formato: { id: 'custom', mask: 'd-mmm' },
    });
    expect(lee('15 de marzo de 2024')).toBe('45366');
    expect(lee('15 mar 2024')).toBe('45366');
    expect(lee('15 März 2024', DE)).toBe('45366');
    expect(lee('15 marca 2024', PL)).toBe('45366');
    expect(lee('mar-24')).toBe('45352');
  });

  test('un resultado, una versión o un rótulo no son fechas', () => {
    for (const s of ['3-1', '1.2.3', 'Marzo 2024', 'may', '10.4.12']) expect(lee(s)).toBe(s);
  });

  test('horas, duraciones y fecha con hora', () => {
    expect(interpretarEntrada('14:30', ES, 2026)).toEqual({
      raw: String(14.5 / 24),
      formato: { id: 'custom', mask: 'h:mm' },
    });
    expect(lee('2:30 pm')).toBe(String(14.5 / 24));
    expect(formato('30:15')?.mask).toBe('[h]:mm');
    expect(Number(lee('15/3/2024 12:00'))).toBe(45366.5);
    expect(formato('15/3/2024 12:00')?.mask).toBe('d/m/yyyy h:mm');
  });
});

describe('fórmulas', () => {
  test('con los nombres y los separadores de aquí', () => {
    expect(lee('=SUMA(A1:A3;1,5)')).toBe('=SUM(A1:A3,1.5)');
    expect(lee('=suma(A1;A2)')).toBe('=SUM(A1,A2)');
    expect(lee('=WENN(A1>1,5;"ja; nein";SUMME(B1:B3))', DE)).toBe(
      '=IF(A1>1.5,"ja; nein",SUM(B1:B3))',
    );
    expect(lee('=SI(VERDADERO;1;2)')).toBe('=IF(TRUE,1,2)');
    expect(lee('=SUMA({1\\2;3\\4,5})')).toBe('=SUM({1,2;3,4.5})');
    expect(lee('=OM(SANT;1;2)', SV)).toBe('=IF(TRUE,1,2)');
  });

  test('las escritas a la inglesa, también', () => {
    for (const s of [
      '=SUM(A1,A2)',
      '=SUM(A1:A3,1.5)',
      '=IF(A1>5,"sí",0.5)',
      '=VLOOKUP(A1,B1:C9,2,FALSE)',
      '=1.5*A1',
    ]) {
      expect(lee(s)).toBe(s);
    }
  });

  test('no toca cadenas, hojas, tablas ni nombres', () => {
    expect(lee("='Ventas; 1,5'!A1*2")).toBe("='Ventas; 1,5'!A1*2");
    expect(lee('=SUMA(Ventas[Coste; neto])')).toBe('=SUM(Ventas[Coste; neto])');
    expect(lee('=suma*2')).toBe('=suma*2'); // un nombre, no la función
    expect(lee('=A1&"1,5;2"')).toBe('=A1&"1,5;2"');
  });

  test('ida y vuelta', () => {
    for (const f of [
      '=SUM(A1:A3,1.5)',
      '=IF(A1>=0.5,"a,b;c",TRUE)',
      "=SUMPRODUCT({1,2;3,4.5}*'Hoja 2'!A1:B2)",
      '=XLOOKUP(A1,B:B,C:C,"",0)',
      '=LET(x,1.5,x*2)',
      '=SUM(Ventas[[Ene]:[Mar]],2)',
      '=TRIM(A1)&MIRR(A1:A3,0.1,0.2)',
    ]) {
      for (const r of [ES, DE, FR, EN, PL, SV]) {
        expect(formulaCanonica(formulaLocal(f, r), r)).toBe(f);
      }
    }
    expect(formulaLocal('=SUM(A1:A3,1.5)', ES)).toBe('=SUMA(A1:A3;1,5)');
  });

  test('«+A1» y «-B2*2» son fórmulas, y «-hola» no', () => {
    expect(lee('+A1')).toBe('=A1');
    expect(lee('-B2*1,5')).toBe('=-B2*1.5');
    expect(lee('-SUMA(A1:A3)')).toBe('=-SUM(A1:A3)');
    for (const s of ['-hola', '- pan', '-B2 y más', '+34 600 111 222']) expect(lee(s)).toBe(s);
  });
});

describe('volver a editar', () => {
  test('enseña lo que se teclearía, y al confirmarlo no cambia nada', () => {
    const casos: [string, FormatoDeEntrada | undefined, string][] = [
      ['1.5', undefined, '1,5'],
      ['1234.5', { id: 'currency' }, '1234,5'],
      ['0.07', { id: 'percent' }, '7%'],
      ['45366', { id: 'date' }, '15/3/2024'],
      ['45366.5', { id: 'custom', mask: 'd/m/yyyy h:mm' }, '15/3/2024 12:00:00'],
      ['0.6041666666666666', { id: 'custom', mask: 'h:mm' }, '14:30:00'],
      ['1.5', { id: 'custom', mask: '[h]:mm' }, '36:00:00'],
      ['=SUM(A1,1.5)', undefined, '=SUMA(A1;1,5)'],
      ['TRUE', undefined, 'VERDADERO'],
      ["'007", undefined, "'007"],
      ['hola, 1.5', undefined, 'hola, 1.5'],
    ];
    for (const [raw, f, visto] of casos) {
      expect(textoParaEditar(raw, f, ES)).toBe(visto);
      const v = lee(visto);
      if (Number.isFinite(Number(raw))) expect(Number(v)).toBeCloseTo(Number(raw), 12);
      else expect(v).toBe(raw);
    }
  });
});

describe('teclear en una celda', () => {
  const pon = (texto: string, raw = '', f?: FormatoDeEntrada): object =>
    entradaDeCelda(texto, { raw, formato: f }, ES, 2026);

  test('el formato lo pone lo tecleado solo si la celda no tiene', () => {
    expect(pon('5 €')).toEqual({ raw: '5', formato: { id: 'currency', decimals: 0 } });
    expect(pon('5 €', '3', { id: 'thousands', decimals: 2 })).toEqual({ raw: '5' });
  });

  test('en una celda de porcentaje, «7» y «0,07» son un 7 %', () => {
    const pct: FormatoDeEntrada = { id: 'percent', decimals: 0 };
    expect(pon('7', '', pct)).toEqual({ raw: '0.07' });
    expect(pon('0,07', '', pct)).toEqual({ raw: '0.07' });
    expect(pon('0,5%', '', pct)).toEqual({ raw: '0.005' });
    expect(pon('150', '', { id: 'custom', mask: '0.0%' })).toEqual({ raw: '1.5' });
  });

  test('en una celda de texto todo es texto', () => {
    const texto: FormatoDeEntrada = { id: 'custom', mask: '@' };
    expect(pon('007', '', texto)).toEqual({ raw: "'007" });
    expect(pon('=A1', '', texto)).toEqual({ raw: "'=A1" });
    expect(pon('1,5', '', texto)).toEqual({ raw: '1,5' });
  });

  test('confirmar sin haber cambiado nada deja la celda como estaba', () => {
    expect(pon('0,333333333333333', '0.333333333333333')).toEqual({ raw: '0.333333333333333' });
    expect(pon('3/1/2024', '45294.123', { id: 'date' })).not.toEqual({ raw: '45294.123' });
    expect(pon('08001', '08001')).toEqual({ raw: '08001' });
  });
});
