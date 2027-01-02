/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { describe, expect, test } from 'bun:test';
import {
  alDia,
  alternarCodigo,
  CODIGOS,
  componer,
  conAspecto,
  LINEA,
  llevaCodigo,
  mismasMarcas,
  mismoAspecto,
  normal,
  ordenDePaginas,
  reordenarMarcas,
  tintaDe,
} from './aspectoDeCensura';
import type { MarcaCensura, Zona } from './censurarBusqueda';

test('solo se escribe lo que se aparta del recuadro negro', () => {
  expect(normal(undefined)).toEqual({});
  expect(normal({ relleno: '#000000', texto: '  ', negrita: true, tamano: 9 })).toEqual({});
  expect(
    normal({
      relleno: '#FFFFFF',
      texto: ' (b)(6) ',
      color: '#C00000',
      tamano: 900,
      alineacion: 'derecha',
      repetir: true,
      remates: true,
      negrita: true,
    }),
  ).toEqual({
    relleno: '#ffffff',
    texto: '(b)(6)',
    color: '#c00000',
    tamano: 200,
    alineacion: 'derecha',
    repetir: true,
    remates: true,
    negrita: true,
  });
  // Lo que ya haría el motor, no; y lo que no entiende, tampoco: contestaría que no.
  expect(normal({ texto: 'a', color: '#ffffff', alineacion: 'centro', tamano: 0.4 })).toEqual({
    texto: 'a',
  });
  expect(normal({ relleno: 'red', texto: 'a', color: 3, alineacion: 'x', repetir: 1 })).toEqual({
    texto: 'a',
  });
  expect(normal({ relleno: 'no' })).toEqual({ relleno: 'no' });
});

test('como lo devuelve el fichero es el mismo aspecto', () => {
  const leido = { relleno: '#000000', texto: 'x', color: '#ffffff', alineacion: 'centro' } as const;
  expect(mismoAspecto({ texto: 'x' }, leido)).toBe(true);
  expect(mismoAspecto(undefined, { relleno: '#000000' })).toBe(true);
  expect(mismoAspecto({ relleno: 'no' }, undefined)).toBe(false);
});

test('la letra se lee sobre su recuadro', () => {
  expect(
    [{}, { relleno: '#ffffff' }, { relleno: 'no' }, { relleno: '#1f4e79' }].map(tintaDe),
  ).toEqual(['#ffffff', '#000000', '#000000', '#ffffff']);
  expect(tintaDe({ color: '#C00000' })).toBe('#c00000');
});

test('la zona que ya se ve así no se toca: en el documento sigue siendo la misma', () => {
  const m: MarcaCensura = {
    indice: 3,
    pagina: 0,
    rect: [0, 0, 5, 5],
    encima: { relleno: '#000000', texto: '(b)(6)', color: '#ffffff' },
  };
  expect(conAspecto(m, { texto: '(b)(6)' })).toBe(m);
  expect(conAspecto(m, { texto: '(b)(5)' })).toEqual({ ...m, encima: { texto: '(b)(5)' } });
  expect(conAspecto(m, {})).not.toHaveProperty('encima');
});

test('los códigos se suman con coma y se quitan sin tocar lo demás', () => {
  let s = alternarCodigo('', '(b)(6)');
  s = alternarCodigo(s, '(b)(7)(C)');
  expect(s).toBe('(b)(6), (b)(7)(C)');
  expect(alternarCodigo(s, '(b)(6)')).toBe('(b)(7)(C)');
  expect(alternarCodigo(alternarCodigo(s, '(b)(6)'), '(b)(7)(C)')).toBe('');
  expect(alternarCodigo('Datos de terceros, (b)(6), sic', '(b)(6)')).toBe('Datos de terceros, sic');
  // Uno que empieza igual no es el mismo.
  expect(llevaCodigo('(b)(7)(C)', '(b)(7)')).toBe(false);
  expect(CODIGOS.foia).toHaveLength(14);
  expect(CODIGOS.foia.slice(6, 8)).toEqual(['(b)(7)(A)', '(b)(7)(B)']);
  expect(CODIGOS.privacy).toEqual(
    '(d)(5) (j)(2) (k)(1) (k)(2) (k)(3) (k)(4) (k)(5) (k)(6) (k)(7)'.split(' '),
  );
});

describe('cómo cabe', () => {
  const medir = (s: string) => s.length / 2;
  test('del tamaño que quepa, hasta catorce puntos y sin partir palabras', () => {
    expect(componer({ texto: '(b)(6)' }, 200, 100, medir)).toEqual({
      tamano: 14,
      lineas: ['(b)(6)'],
    });
    // De alto caben cuatro puntos y pico.
    const bajo = componer({ texto: '(b)(6)' }, 200, 5, medir);
    expect(bajo.tamano * LINEA).toBeLessThanOrEqual(5);
    expect(bajo.tamano).toBeGreaterThan(4);
    const dos = componer({ texto: 'Ley Orgánica' }, 32, 40, medir);
    expect(dos.lineas).toEqual(['Ley', 'Orgánica']);
    expect(dos.tamano).toBe(7.5);
  });
  test('si ni a cuatro, se parte la palabra', () => {
    const { tamano, lineas } = componer({ texto: 'confidencial' }, 12, 60, medir);
    expect(tamano).toBe(4);
    expect(lineas).toEqual(['confi', 'denci', 'al']);
  });
  test('el tamaño pedido manda, y los saltos se respetan', () => {
    expect(componer({ texto: 'a\nb', tamano: 20 }, 200, 10, medir)).toEqual({
      tamano: 20,
      lineas: ['a', 'b'],
    });
  });
  test('repetido llena la zona, con el texto entero', () => {
    const { tamano, lineas } = componer({ texto: '(b)(6)', repetir: true }, 102, 40, medir);
    expect(tamano).toBe(8);
    expect(lineas).toEqual(Array(4).fill('(b)(6) (b)(6) (b)(6)'));
    // De dos líneas, a pares.
    const largo = componer({ texto: 'uno\ndos', repetir: true }, 102, 30, medir);
    expect(largo.lineas).toEqual(['uno', 'dos']);
  });
});

describe('con el documento releído', () => {
  const z = (x: number, mas: Partial<MarcaCensura> = {}): MarcaCensura => ({
    pagina: 0,
    rect: [x, 0, x + 5, 5] as Zona,
    ...mas,
  });
  const rojo = { relleno: '#c00000' };
  test('entran las suyas y lo dibujado sigue', () => {
    expect(alDia([z(1)], [], [z(9, { indice: 0 })])).toEqual([z(9, { indice: 0 }), z(1)]);
  });
  test('lo que se quitó o se cambió aquí, sin guardar, no vuelve a como estaba', () => {
    const antes = [z(1, { indice: 0 }), z(9, { indice: 1 }), z(20, { indice: 2 })];
    // Entre medias alguien ha puesto un comentario delante, y otra marca.
    const ahora = [
      z(1, { indice: 1 }),
      z(9, { indice: 2 }),
      z(20, { indice: 3 }),
      z(30, { indice: 4 }),
    ];
    expect(alDia([z(9, { indice: 1, encima: rojo }), antes[2]!], antes, ahora)).toEqual([
      z(9, { indice: 2, encima: rojo }),
      z(20, { indice: 3 }),
      z(30, { indice: 4 }),
    ]);
  });
  test('lo recién guardado es lo del fichero, con su redondeo', () => {
    const ahora = [z(1.004, { indice: 0, encima: { relleno: '#c00000', color: '#ffffff' } })];
    expect(alDia([z(1, { encima: rojo })], [], ahora)).toEqual(ahora);
    expect(mismasMarcas([z(1, { encima: rojo })], ahora)).toBe(true);
    expect(mismasMarcas([z(1)], ahora)).toBe(false);
    expect(mismasMarcas([], ahora)).toBe(false);
  });
  test('la que ya no está en el documento se va', () => {
    expect(alDia([z(1, { indice: 0 })], [z(1, { indice: 0 })], [])).toEqual([]);
  });
});

describe('al reordenar o quitar páginas', () => {
  const m = (pagina: number, mas: Partial<MarcaCensura> = {}): MarcaCensura => ({
    pagina,
    rect: [10, 20, 40, 50] as Zona,
    ...mas,
  });
  const hojas = (n: number) => Array.from({ length: n }, () => ({ ancho: 595, alto: 842 }));
  test('las zonas sin guardar siguen a su página y se caen si se borra', () => {
    // 4 páginas (0..3) pasan a [3, 1, 0] (la 2 se borra).
    expect(reordenarMarcas([m(0), m(1), m(2), m(3)], [3, 1, 0])).toEqual([m(0), m(1), m(2)]);
    // Con x distinto por página para verificar que cada marca aterriza en su página nueva.
    const a: MarcaCensura = { pagina: 0, rect: [1, 0, 5, 5] };
    const b: MarcaCensura = { pagina: 1, rect: [2, 0, 5, 5] };
    const c: MarcaCensura = { pagina: 2, rect: [3, 0, 5, 5] };
    const d: MarcaCensura = { pagina: 3, rect: [4, 0, 5, 5] };
    expect(reordenarMarcas([a, b, c, d], [3, 1, 0])).toEqual([
      { ...d, pagina: 0 },
      { ...b, pagina: 1 },
      { ...a, pagina: 2 },
    ]);
    // Duplicar una página duplica la marca sin arrastrar el mismo `indice`.
    const conId: MarcaCensura = { indice: 7, pagina: 0, rect: [1, 0, 5, 5] };
    expect(reordenarMarcas([conId], [0, 0])).toEqual([
      { indice: 7, pagina: 0, rect: [1, 0, 5, 5] },
      { pagina: 1, rect: [1, 0, 5, 5] },
    ]);
  });
  test('ordenDePaginas calcula la permutación de extraer, borrar, invertir, insertar y reemplazar', () => {
    expect(ordenDePaginas({ op: 'extraer', paginas: '3, 1, 2' }, 3, hojas(3))).toEqual([2, 0, 1]);
    expect(ordenDePaginas({ op: 'borrar', paginas: '2' }, 4, hojas(4))).toEqual([0, 2, 3]);
    expect(ordenDePaginas({ op: 'invertir' }, 3, hojas(3))).toEqual([2, 1, 0]);
    expect(ordenDePaginas({ op: 'invertir', paginas: '2-4' }, 5, hojas(5))).toEqual([
      0, 3, 2, 1, 4,
    ]);
    expect(ordenDePaginas({ op: 'insertar', tras: '1' }, 3, hojas(3), 5)).toEqual([
      0, -1, -1, 1, 2,
    ]);
    expect(ordenDePaginas({ op: 'indice', tras: '0' }, 3, hojas(3), 4)).toEqual([-1, 0, 1, 2]);
    expect(ordenDePaginas({ op: 'reemplazar', paginas: '2' }, 3, hojas(3), 4)).toEqual([
      0, -1, -1, 2,
    ]);
  });
});
