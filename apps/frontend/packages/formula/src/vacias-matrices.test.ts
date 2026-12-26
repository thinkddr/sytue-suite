/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que una fórmula hace con una celda vacía, con una matriz donde se espera un valor y con
 * un texto que dice un número. Los resultados son los de Excel; donde LibreOffice contesta
 * lo mismo, se midió con él.
 */
import { expect, test } from 'bun:test';
import { Engine } from './engine.js';

const DATOS: Record<string, string> = {
  A1: '3',
  A2: '7',
  A3: '1',
  A4: '9',
  B1: 'Ana',
  B2: 'Luis',
  B3: 'Ana',
  B4: 'Eva',
  C1: '=""',
  D1: '2',
  D2: 'x',
  D4: '#N/A',
  D5: '=1/0',
};

/** Lo que se ve en la celda de cada fórmula, sobre la misma hoja. */
function ve(formula: string, mas: Record<string, string> = {}, en = 'M20'): string {
  const e = new Engine({ sheets: ['H'] });
  for (const [k, v] of Object.entries({ ...DATOS, ...mas })) e.setCell('H', k, v);
  e.setCell('H', en, formula);
  return e.getDisplay('H', en);
}

function comprobar(casos: Record<string, string>): void {
  const sale = Object.fromEntries(Object.keys(casos).map((f) => [f, ve(f)]));
  expect(sale).toEqual(casos);
}

test('una celda vacía es 0, "" y FALSO según con qué se compare', () => {
  comprobar({
    '=Z9=0': 'TRUE',
    '=Z9=""': 'TRUE',
    '=Z9=FALSE': 'TRUE',
    '=Z9<1': 'TRUE',
    '=Z9': '0',
    '=Z9&"a"': 'a',
    '=LEN(Z9)': '0',
    '=IF(TRUE,Z9)': '0',
    '=IF(TRUE,,5)': '0',
    '=IF(Z9,1,2)': '2',
    '=IFERROR(Z9,"x")': '0',
    '=CHOOSE(2,1,Z9)': '0',
    '=INDEX(Z1:Z9,3)': '0',
    '=VLOOKUP(3,A1:C4,3,FALSE)&"|"': '|',
    '=VLOOKUP(7,A1:C4,3,FALSE)': '0',
    '=LET(x,Z9,x="")': 'TRUE',
    '=SUMPRODUCT((Z1:Z5=0)*1)': '5',
  });
});

test('el "" que da una fórmula no es una celda vacía', () => {
  comprobar({
    '=ISBLANK(C1)': 'FALSE',
    '=ISBLANK(Z1)': 'TRUE',
    '=ISTEXT(C1)': 'TRUE',
    '=C1=0': 'FALSE',
    '=C1+1': '#VALUE!',
    '=Z1+1': '1',
    '=COUNTA(C1:C2)': '1',
    '=COUNTBLANK(C1:C2)': '2',
    '=COUNTIF(C1:C3,"")': '3',
    '=COUNTIF(C1:C3,"=")': '2',
    '=COUNTIF(C1:C3,"<>")': '1',
    '=IF("",1,2)': '#VALUE!',
  });
});

test('una función de un solo valor con un rango da un resultado por celda', () => {
  comprobar({
    '=SUMPRODUCT(LEN(B1:B4))': '13',
    '=SUM(1/COUNTIF(B1:B4,B1:B4))': '3',
    '=SUM(LARGE(A1:A4,{1,2}))': '16',
    '=SUM(SUMIF(B1:B4,{"Ana","Eva"},A1:A4))': '13',
    '=SUM(VLOOKUP({3,9},A1:B4,1,FALSE))': '12',
    '=SUMPRODUCT(--ISNUMBER(A1:B4))': '4',
    '=SUMPRODUCT(--(MONTH(A1:A4)=1))': '4',
    '=AND(A1:A4>0)': 'TRUE',
    '=OR(A1:A4>8)': 'TRUE',
    '=XOR(A1:A4>5)': 'FALSE',
    '=SUM(INDEX(A1:A4,{1,3}))': '4',
    '=TEXTJOIN({"-","+"},TRUE,A1:A4)': '3-7+1-9',
    '=TYPE({1,2})': '64',
  });
});

test('MIN(IF(…)) no ve los FALSO de lo que no cumple', () => {
  comprobar({
    '=MIN(IF(B1:B4="Eva",A1:A4))': '9',
    '=AVERAGE(IF(B1:B4="Ana",A1:A4))': '2',
    '=COUNT(IF(A1:A4>5,1))': '2',
    '=SUM({TRUE,2})': '2',
    '=SUM(TRUE,2)': '3',
    '=SUM({"5",2})': '2',
    '=SUM("5",2)': '7',
  });
});

test('CHOOSE e IF con una matriz dan la vuelta a las columnas para buscar a la izquierda', () => {
  comprobar({
    '=VLOOKUP("Luis",CHOOSE({1,2},B1:B4,A1:A4),2,FALSE)': '7',
    '=VLOOKUP("Luis",IF({1,0},B1:B4,A1:A4),2,FALSE)': '7',
  });
});

test('una columna entera donde se espera un valor es la celda de la fila', () => {
  expect(ve('=A:A*2', {}, 'F2')).toBe('14');
  expect(ve('=ROUND(A:A,0)', {}, 'F4')).toBe('9');
  expect(ve('=VLOOKUP(A:A,A1:B4,2,FALSE)', {}, 'F2')).toBe('Luis');
  expect(ve('=2:2', {}, 'B9')).toBe('Luis');
  // Pero donde se pide una matriz, es la columna.
  expect(ve('=SUM(A:A)', {}, 'F2')).toBe('20');
  expect(ve('=SUMPRODUCT(LEN(A:A))', {}, 'F2')).toBe('4');
  expect(ve('=SUM(IF(B:B="Ana",A:A))', {}, 'F2')).toBe('4');
});

test('derramar al vuelo pone al día a quien ya leyó la celda vacía', () => {
  const e = new Engine({ sheets: ['H'] });
  e.setCell('H', 'A1', '1');
  e.setCell('H', 'A2', '2');
  e.setCell('H', 'E1', '=C2+1');
  expect(e.getDisplay('H', 'E1')).toBe('1');
  e.setCell('H', 'C1', '=DEC2BIN(A1:A2)');
  expect(e.getDisplay('H', 'C1')).toBe('1');
  expect(e.getDisplay('H', 'C2')).toBe('10');
  expect(e.getDisplay('H', 'E1')).toBe('11');
});

test('los criterios de COUNTIF y SUMIF', () => {
  comprobar({
    '=COUNTIF(D1:D5,"<>2")': '4', // también la vacía y los errores
    '=COUNTIF(D1:D5,"<>x")': '4',
    '=COUNTIF(D1:D5,"<>")': '4',
    '=COUNTIF(D1:D5,"#DIV/0!")': '1',
    '=COUNTIF(A1:A4,Z9)': '0', // un criterio vacío es un 0
    '=COUNTIF(A1:A4,">1/1/1900 0:00")': '3',
    '=COUNTIF(A1:A4,">1900-01-02")': '3',
    '=SUMIF(A1:A4,">2,5")': '19',
  });
});

test('la búsqueda aproximada se salta el rótulo y las vacías', () => {
  const mas = { G1: 'Precio', G2: '1', G3: '5', G5: '9' };
  expect(ve('=MATCH(6,G1:G9,1)', mas)).toBe('3');
  expect(ve('=MATCH(9,G1:G9,1)', mas)).toBe('5');
  expect(ve('=VLOOKUP(100,G1:H9,1)', mas)).toBe('9');
  expect(ve('=XMATCH(Z9,G1:G9)', mas)).toBe('4'); // buscar lo vacío
  expect(ve('=MATCH("",G1:G9,0)', mas)).toBe('#N/A');
});

test('un texto que dice un número, una hora o una fecha vale en una cuenta', () => {
  comprobar({
    '="2024-03-15"+1': '45367',
    '="10:30"*24': '10.5',
    '=VALUE("36:30")*24': '36.5',
    '=VALUE("2024-03-15T12:00")': '45366.5',
    '=VALUE("5 Jan 2024")': '45296',
    '=VALUE("(12)")': '-12',
    '=VALUE("12-")': '-12',
    '=VALUE("1 1/2")': '1.5',
    '=VALUE("1,234.5")': '1234.5',
    '=VALUE("1.234,56")': '1234.56',
    '=VALUE("1.234.567")': '1234567',
    '=VALUE("12,50 €")': '12.5',
    '=VALUE("$ 1,234")': '1234',
    '=VALUE("50 %")': '0.5',
    '=VALUE("1,2,3")': '#VALUE!',
    '=VALUE("2023-02-29")': '#VALUE!',
    '=VALUE("")': '#VALUE!',
    '=VALUE(Z9)': '0',
    '=1E21&""': '1E+21',
    '=1/3E7&""': '3.33333333333333E-08',
  });
});

test('restar dos números iguales salvo el redondeo da 0, y un desbordamiento es #NUM!', () => {
  comprobar({
    '=0.3-0.2-0.1': '0',
    '=0.1+0.2-0.3=0': 'TRUE',
    '=1000000000000001-1000000000000000': '1',
    '=SUM(1E308,1E308)': '#NUM!',
    '=SUM(1E308*{1,1})': '#NUM!',
  });
});

test('funciones que daban otra cosa', () => {
  comprobar({
    '=YEARFRAC(DATE(2024,1,1),DATE(2025,1,1),1)': '1',
    '=YEARFRAC(DATE(2023,6,1),DATE(2024,6,1),1)': '1',
    '=ROUND(YEARFRAC(DATE(2023,1,31),DATE(2023,3,1),1)*365,0)': '29',
    '=VDB(2400,300,10,0.5,2)': '624',
    '=VDB(2400,300,10,0.25,0.75)': '240',
    '=TAKE(A1:B4,,1)': '3',
    '=TAKE(A1:B4,-1)': '9',
    '=SORT(A1:A4,,-1)': '9',
  });
  const base = { H1: 'n', H2: 'a', H3: 'a', H4: 'b', I1: 'v', I2: 'x', I3: '2', I4: '3' };
  expect(ve('=DCOUNT(H1:I4,,H1:H2)', base)).toBe('2');
});

test('un saldo que se arrastra miles de filas se calcula desde la última', () => {
  const e = new Engine({ sheets: ['H'] });
  e.setCell('H', 'A1', '1');
  for (let i = 2; i <= 20_000; i++) e.setCell('H', `A${i}`, `=IF(TRUE,A${i - 1}+1,0)`);
  expect(e.getValue('H', 'A20000')).toBe(20_000);
  e.setCell('H', 'A1', '=A20000');
  expect(e.getDisplay('H', 'A20000')).toBe('#CIRC!');
});
