// Referencias que no son una celda ni un rango escrito: operadores de referencia, funciones
// que devuelven una, tramos de hojas, errores escritos y nombres con acentos. Lo esperado es
// lo que da LibreOffice (o Excel, donde se dice). `bun test`.
import { expect, test } from 'bun:test';
import { Engine } from './engine.js';
import type { CellValue } from './values.js';

function libro(): Engine {
  const e = new Engine({ sheets: ['Hoja1', 'España', 'Ene', 'Feb', 'Mar', 'Hoja 2'] });
  [1, 2, 3, 4, 5].forEach((n, i) => {
    e.setCell('Hoja1', `A${i + 1}`, String(n));
    e.setCell('Hoja1', `B${i + 1}`, String(n * 10));
    e.setCell('Hoja1', `C${i + 1}`, String(n * 100));
  });
  e.setCell('España', 'A1', '7');
  e.setCell('Ene', 'B5', '1');
  e.setCell('Feb', 'B5', '20');
  e.setCell('Mar', 'B5', '300');
  e.setCell('Hoja 2', 'A1', '9');
  return e;
}

function da(e: Engine, formula: string, ref = 'Z9'): CellValue | string {
  e.setCell('Hoja1', ref, formula);
  const v = e.getValue('Hoja1', ref);
  return typeof v === 'object' ? v.code : v;
}

test('potencias encadenadas: de izquierda a derecha', () => {
  const e = libro();
  expect(da(e, '=2^3^2')).toBe(64);
  expect(da(e, '=2^(3^2)')).toBe(512);
  expect(da(e, '=-2^2^1')).toBe(4);
});

test('hojas y nombres con acentos, sin comillas y sin distinguir mayúsculas', () => {
  const e = libro();
  e.defineName('año', '2024');
  e.defineName('Señal_1', 'Hoja1!$A$1:$A$3');
  expect(da(e, '=España!A1')).toBe(7);
  expect(da(e, '=españa!a1+1')).toBe(8);
  expect(da(e, "='hoja 2'!A1")).toBe(9);
  expect(da(e, '=año*2')).toBe(4048);
  expect(da(e, '=SUM(señal_1)')).toBe(6);
});

test('una hoja que no existe es #REF!, no una celda vacía', () => {
  const e = libro();
  expect(da(e, '=NoHay!A1')).toBe('#REF!');
  expect(da(e, '=SUM(NoHay!A1:B9)')).toBe('#REF!');
});

test('los errores se pueden escribir', () => {
  const e = libro();
  expect(da(e, '=IF(A1=1,#N/A,0)')).toBe('#N/A');
  expect(da(e, '=IFERROR(#REF!,5)')).toBe(5);
  expect(da(e, '=ISNA(#N/A)')).toBe(true);
  expect(da(e, '=#DIV/0!+1')).toBe('#DIV/0!');
  // Lo que deja Excel al borrar una hoja, y lo que dejaba Calcus al borrar una fila.
  expect(da(e, '=#REF!$A$1:B2')).toBe('#REF!');
  expect(da(e, '=Hoja1!#REF!')).toBe('#REF!');
  expect(da(e, '=#¡REF!+1')).toBe('#REF!');
  expect(da(e, '=ERROR.TYPE(#NAME?)')).toBe(5);
});

test('unión e intersección', () => {
  const e = libro();
  expect(da(e, '=SUM((A1:A2,C1))')).toBe(103);
  expect(da(e, '=COUNT((A1:A2;C1;B1:C2))')).toBe(7);
  expect(da(e, '=LARGE((A1:A5,C1:C2),2)')).toBe(100);
  expect(da(e, '=AREAS((A1:A2,C1))')).toBe(2);
  expect(da(e, '=SUM(A1:B3 B2:C5)')).toBe(50);
  expect(da(e, '=B:B 3:3')).toBe(30);
  expect(da(e, '=A1:A2 C1:C2')).toBe('#NULL!');
  // Un espacio que no separa dos referencias sigue sin decir nada.
  expect(da(e, '= SUM ( A1 , 2 ) + 1')).toBe(4);
});

test('rangos con un extremo calculado', () => {
  const e = libro();
  expect(da(e, '=SUM(A1:INDEX(A:A,3))')).toBe(6);
  expect(da(e, '=SUM(INDEX(A1:C5,2,1):INDEX(A1:C5,3,2))')).toBe(55);
  expect(da(e, '=SUM(OFFSET(A1,1,0):A3)')).toBe(5);
  expect(da(e, '=SUM(A1:A2:B4)')).toBe(110);
  expect(da(e, '=SUM(A1:INDEX(A:A,3))')).toBe(6);
  e.setCell('Hoja1', 'A2', '50'); // nadie sabe de antemano que A2 cuenta
  expect(e.getValue('Hoja1', 'Z9')).toBe(54);
});

test('lo que devuelve una referencia sirve donde se pide una', () => {
  const e = libro();
  expect(da(e, '=ROW(INDEX(A1:A5,4))')).toBe(4);
  expect(da(e, '=SUM(ROW(INDIRECT("1:10")))')).toBe(55);
  expect(da(e, '=ROWS(OFFSET(A1,0,0,3,2))')).toBe(3);
  expect(da(e, '=SUMIF(OFFSET(A1,0,0,5,1),">3",OFFSET(B1,0,0,5,1))')).toBe(90);
  expect(da(e, '=SUM(OFFSET(IF(A1=1,B1,C1),0,0,2,1))')).toBe(30);
  expect(da(e, '=SUM(OFFSET(CHOOSE(2,A1,C1),1,0))')).toBe(200);
  expect(da(e, '=SUM(OFFSET(A5,0,0,-3,1))')).toBe(12);
  expect(da(e, '=SUM(OFFSET(A1,1,0,,2))')).toBe(22);
  e.defineName('Lista', 'Hoja1!$A$1:$A$5');
  expect(da(e, '=SUM(OFFSET(Lista,0,1))')).toBe(150);
  expect(da(e, '=SUM(INDIRECT("Lista"))')).toBe(15);
});

test('INDIRECT en estilo R1C1', () => {
  const e = libro();
  expect(da(e, '=INDIRECT("R2C1",FALSE)')).toBe(2);
  expect(da(e, '=SUM(INDIRECT("R1C1:R3C2",FALSE))')).toBe(66);
  expect(da(e, '=INDIRECT("R[-1]C",FALSE)', 'B6')).toBe(50);
  expect(da(e, '=INDIRECT("España!R1C1",FALSE)')).toBe(7);
  expect(da(e, '=INDIRECT("nada",FALSE)')).toBe('#REF!');
});

test('un tramo de hojas suma la misma celda de todas', () => {
  const e = libro();
  expect(da(e, '=SUM(Ene:Mar!B5)')).toBe(321);
  expect(da(e, "=AVERAGE('Ene:Feb'!B1:B9)")).toBe(10.5);
  expect(da(e, '=SUM(Mar:Ene!B:B)')).toBe(321);
  expect(da(e, '=SUM(Ene:NoHay!B5)')).toBe('#REF!');
  da(e, '=SUM(Ene:Mar!B5)');
  e.setCell('Feb', 'B5', '0');
  expect(e.getValue('Hoja1', 'Z9')).toBe(301);
});

test('@ se queda con la celda de su fila y # con lo que derrama', () => {
  const e = libro();
  expect(da(e, '=@A1:A5*2', 'Z3')).toBe(6);
  expect(da(e, '=@A1:C1', 'B9')).toBe(10);
  expect(da(e, '=@A1:A5', 'Z8')).toBe('#VALUE!');
  e.setCell('Hoja1', 'E1', '=SEQUENCE(4)');
  expect(da(e, '=SUM(E1#)')).toBe(10);
  expect(da(e, '=ROWS(E1#)')).toBe(4);
  expect(da(e, '=SUM(A1#)')).toBe('#REF!');
  e.setCell('Hoja1', 'E1', '=SEQUENCE(2)');
  da(e, '=SUM(E1#)');
  expect(e.getValue('Hoja1', 'Z9')).toBe(3);
});

test('un nombre visto desde otra hoja', () => {
  const e = libro();
  e.defineName('Tope', '1');
  e.defineName('Tope', '2', 'Ene', true);
  expect(da(e, '=Tope')).toBe(1);
  expect(da(e, '=Ene!Tope')).toBe(2);
});
