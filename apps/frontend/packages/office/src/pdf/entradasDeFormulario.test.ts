/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { afterEach, expect, test } from 'bun:test';
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { guardar } from '../editor/recuerdos';
import type { Campo } from './api';
import {
  conLoEscrito,
  conNumeros,
  guardarEntradas,
  leerEntradas,
  seRecuerda,
  sinEntrada,
  sugerencias,
  type Entradas,
} from './entradasDeFormulario';

if (typeof document === 'undefined') GlobalRegistrator.register();

const campo = (nombre: string, mas: Partial<Campo> = {}): Campo =>
  ({ nombre, tipo: 'texto', pagina: 0, obligatorio: false, ...mas }) as Campo;
const VACIAS: Entradas = { numeros: false, lista: [] };
const textos = (e: Entradas) => e.lista.map((x) => x.texto);

afterEach(() => localStorage.clear());

test('apagado hasta que se pide, y al apagarlo se borra', () => {
  expect(leerEntradas()).toBeNull();
  const e = conLoEscrito(VACIAS, [campo('ciudad')], { ciudad: 'Oviedo' });
  guardarEntradas(e);
  expect(leerEntradas()).toEqual({
    numeros: false,
    lista: [{ texto: 'Oviedo', campos: ['ciudad'] }],
  });
  guardarEntradas(null);
  expect(localStorage.length).toBe(0);
  for (const roto of [3, 'x', [], { lista: 3 }]) {
    guardar('pdfEntradas', roto);
    expect(leerEntradas()).toBeNull();
  }
  guardar('pdfEntradas', {
    numeros: 1,
    lista: [
      null,
      { texto: 3, campos: [] },
      { texto: 'a', campos: 'b' },
      { texto: 'a', campos: [3] },
      { texto: 'sí', campos: [] },
    ],
  });
  expect(leerEntradas()).toEqual({ numeros: false, lista: [{ texto: 'sí', campos: [] }] });
});

test('solo se recuerda lo que se escribe a mano, en un renglón y a la vista', () => {
  expect(seRecuerda(campo('a'))).toBe(true);
  for (const mas of [
    { tipo: 'desplegable', editable: true },
    { contrasena: true },
    { solo_lectura: true },
    { calculado: true },
    { peine: true },
    { varias_lineas: true },
    { codigo: { clase: 'qr', nivel: 1 } },
  ] as Partial<Campo>[]) {
    const c = campo('a', mas);
    expect(seRecuerda(c)).toBe(false);
    expect(conLoEscrito(VACIAS, [c], { a: 'Oviedo' }).lista).toEqual([]);
  }
});

test('la última que se usa va delante, y no se repite', () => {
  const [a, b, c] = [campo('a'), campo('b'), campo('c')];
  let e = conLoEscrito(VACIAS, [a, b, c], { a: 'Ana  Prado ', b: 'Oviedo' });
  expect(textos(e)).toEqual(['Oviedo', 'Ana Prado']);
  e = conLoEscrito(e, [a, b, c], { c: 'ANA PRADO' });
  expect(e.lista).toEqual([
    { texto: 'ANA PRADO', campos: ['c', 'a'] },
    { texto: 'Oviedo', campos: ['b'] },
  ]);
  expect(textos(sinEntrada(e, 'Oviedo'))).toEqual(['ANA PRADO']);
});

test('ni una letra suelta, ni un texto largo, ni más de doscientas', () => {
  const de = (v: string) => textos(conLoEscrito(VACIAS, [campo('a')], { a: v }));
  expect(de('X')).toEqual([]);
  expect(de('𝒳')).toEqual([]); // una letra, aunque ocupe dos
  expect(de('𝒳𝒳')).toEqual(['𝒳𝒳']);
  expect(de('b'.repeat(100))).toHaveLength(1);
  expect(de('b'.repeat(101))).toEqual([]);
  let e = VACIAS;
  const letras = (n: number) => String.fromCharCode(97 + (n % 26), 97 + Math.floor(n / 26));
  for (let n = 0; n < 201; n++) e = conLoEscrito(e, [campo('a')], { a: letras(n) });
  expect(e.lista).toHaveLength(200);
  expect(textos(e)).not.toContain(letras(0));
  // De los campos en los que se puso, los seis últimos.
  let una = VACIAS;
  for (const n of '1234567') una = conLoEscrito(una, [campo(`c${n}`)], { [`c${n}`]: 'Oviedo' });
  expect(una.lista[0]!.campos).toEqual(['c7', 'c6', 'c5', 'c4', 'c3', 'c2']);
});

test('los documentos, las cuentas y los teléfonos, solo si se piden', () => {
  const c = campo('a');
  expect(textos(conLoEscrito(VACIAS, [c], { a: 'Bajo 2.º B' }))).toEqual(['Bajo 2.º B']);
  for (const n of [
    '2B',
    '--',
    '12345678Z',
    'ES91 2100 0418 4502 0005 1332',
    '+34 985 00 00 00',
    '٠١٢٣',
  ]) {
    expect(conLoEscrito(VACIAS, [c], { a: n }).lista).toEqual([]);
    expect(textos(conLoEscrito({ ...VACIAS, numeros: true }, [c], { a: n }))).toEqual([n]);
  }
  const e = conLoEscrito({ numeros: true, lista: [] }, [c, campo('b')], {
    a: '12345678Z',
    b: 'Calle Mayor 12',
  });
  expect(conNumeros(e, true).lista).toHaveLength(2);
  expect(conNumeros(e, false)).toEqual({
    numeros: false,
    lista: [{ texto: 'Calle Mayor 12', campos: ['b'] }],
  });
});

test('se ofrece lo que empieza igual, y antes lo del mismo campo', () => {
  const lista = ['Mario', 'Marina', 'Marta', 'Ana María', 'Mar', 'Martín', 'Marcos', 'Marc'].map(
    (texto) => ({
      texto,
      campos: [texto === 'Marcos' ? 'nombre' : texto === 'Marta' ? 'nom' : 'x'],
    }),
  );
  const e = { numeros: false, lista };
  // El de dentro de otro impreso se llama igual aunque cuelgue de otro sitio y lleve número.
  const c = campo('form1[0].Hoja.Nombre[0]', { etiqueta: ' NOM ' });
  expect(sugerencias(e, c, ' mAr')).toEqual(['Marta', 'Marcos', 'Mario', 'Marina', 'Martín']);
  expect(sugerencias(e, c, '  ')).toEqual([]);
  expect(sugerencias(e, c, 'ana  ')).toEqual(['Ana María']);
  expect(sugerencias(e, c, 'mar ')).toEqual([]);
  expect(sugerencias(e, c, 'aría')).toEqual([]);
  expect(sugerencias(e, { ...c, max_longitud: 4 }, 'ma')).toEqual(['Mar', 'Marc']);
  expect(
    sugerencias(e, { ...c, formato: { clase: 'especial', admite: '^M.*a$' } as never }, 'ma'),
  ).toEqual(['Marta', 'Marina']);
});
