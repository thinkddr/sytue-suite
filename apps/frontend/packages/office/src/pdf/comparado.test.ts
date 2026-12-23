/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que dice el motor que cambia entre dos documentos, puesto para la pantalla: en qué fila y
 * en qué página está cada cosa, por qué se filtra, cómo se dice, y dónde cae cada fila.
 */
import { describe, expect, test } from 'bun:test';
import { docsT } from '../i18n';
import type { Pagina } from './api';
import {
  alturaDe,
  cajaDe,
  cotejar,
  enUnaFrase,
  estaEnDosFilas,
  filasEntre,
  medir,
  paginasDelCambio,
  parejasDe,
  principal,
  puntoEn,
  type CambioComparado,
  type ComparacionLado,
} from './comparado';

const t = docsT('es');
const en = (pagina: number, ...zonas: [number, number, number, number][]) => ({
  pagina,
  zonas: zonas.length ? zonas : [[10, 700, 60, 712] as [number, number, number, number]],
});

/** Al segundo le han puesto una página en medio, y otra en blanco al final. */
const R: ComparacionLado = {
  paginas_a: 2,
  paginas_b: 4,
  filas: [
    { a: 1, b: 1, cambios: 2 },
    { b: 2, nueva: true, cambios: 1 },
    { a: 2, b: 3 },
    { b: 4, nueva: true },
  ],
  cambios: [
    {
      tipo: 'texto',
      hace: 'cambiado',
      a: { texto: '2025', sitios: [en(1)] },
      b: { texto: '2026', sitios: [en(1)] },
    },
    {
      tipo: 'texto',
      hace: 'quitado',
      a: { texto: 'sin recargo', sitios: [en(1)] },
      b: { sitios: [en(1, [80, 700, 80, 712])] },
    },
    { tipo: 'imagen', hace: 'anadido', a: {}, b: { sitios: [en(2)] } },
    {
      tipo: 'texto',
      hace: 'cambiado',
      adorno: true,
      a: { texto: 'v1', sitios: [en(1), en(2)] },
      b: { texto: 'v2', sitios: [en(1), en(2), en(3)] },
    },
  ],
  sin_texto_b: [2],
  iguales: false,
};

describe('lo que cambia, en su sitio', () => {
  test('cada cambio sabe su fila, y cada página lo suyo', () => {
    const c = cotejar(R);
    expect(c.cambios.map((x) => [x.filtro, x.filas.a, x.filas.b])).toEqual([
      ['texto', 0, 0],
      ['texto', 0, 0],
      ['imagen', undefined, 1],
      ['adorno', 0, 0],
      ['pagina', undefined, 3],
    ]);
    expect(c.enPagina.b.get(2)!.map((x) => x.cual)).toEqual([2, 3]);
    expect(c.enPagina.a.get(2)!.map((x) => x.cual)).toEqual([3]);
    expect(paginasDelCambio(c.cambios[3]!, 'b')).toEqual([1, 2, 3]);
  });

  test('una página en blanco que está solo en uno se dice, en su orden', () => {
    const texto = (a: number, b: number): CambioComparado => ({
      tipo: 'texto',
      hace: 'cambiado',
      a: { texto: 'x', sitios: [en(a)] },
      b: { texto: 'y', sitios: [en(b)] },
    });
    const sola = cotejar({
      ...R,
      filas: [
        { b: 1, nueva: true },
        { a: 1, b: 2 },
        { b: 3, nueva: true },
        { a: 2, b: 4 },
      ],
      cambios: [texto(1, 2), texto(2, 4)],
    });
    expect(sola.cambios.map((x) => [x.tipo, x.filas.b])).toEqual([
      ['pagina', 0],
      ['texto', 1],
      ['pagina', 2],
      ['texto', 3],
    ]);
    expect(sola.cambios[0]).toMatchObject({ hace: 'anadido', b: { sitios: [{ pagina: 1 }] } });
    // Si lo que tiene ya se dice, no se repite; y si el texto ocupa más, no es una página nueva.
    expect(cotejar({ ...R, filas: [{ a: 1, b: 1 }, { b: 2 }] }).cambios).toHaveLength(4);
  });

  test('al revés, lo añadido es quitado y todo cambia de lado', () => {
    const c = cotejar(R, true);
    expect(c.filas[1]).toEqual({ a: 2, nueva: true, cambios: 1 });
    expect(c.cambios.map((x) => x.hace)).toEqual([
      'cambiado',
      'anadido',
      'quitado',
      'cambiado',
      'quitado',
    ]);
    expect([c.cambios[0]!.a.texto, c.cambios[0]!.b.texto]).toEqual(['2026', '2025']);
    expect([c.paginas_a, c.paginas_b, c.sin_texto_a, c.sin_texto_b]).toEqual([4, 2, [2], []]);
  });

  test('se mira donde está lo que se dice', () => {
    const [cambiado, quitado, imagen] = cotejar(R).cambios;
    expect([cambiado, quitado, imagen].map((c) => principal(c!))).toEqual(['b', 'a', 'b']);
    // Una imagen que se quitó no tiene sitio en el otro.
    expect(principal(cotejar(R, true).cambios[2]!)).toBe('a');
  });

  test('lo movido de una fila a otra está en dos', () => {
    const movido: CambioComparado = {
      tipo: 'texto',
      hace: 'movido',
      a: { texto: 'x', sitios: [en(1)] },
      b: { texto: 'x', sitios: [en(3)] },
    };
    const [c, igual] = cotejar({
      ...R,
      cambios: [movido, { ...movido, b: { texto: 'x', sitios: [en(1)] } }],
    }).cambios;
    expect([c, igual].map((x) => estaEnDosFilas(x!))).toEqual([true, false]);
    expect(c!.filtro).toBe('movido');
  });
});

test('un cambio en una frase', () => {
  const de = (c: Partial<CambioComparado>) =>
    enUnaFrase(
      cotejar({
        ...R,
        filas: [],
        cambios: [{ tipo: 'texto', hace: 'cambiado', a: {}, b: {}, ...c }],
      }).cambios[0]!,
      t,
    );
  expect(de({ a: { texto: 'uno' }, b: { texto: 'dos' } })).toBe('Cambiado: uno → dos');
  expect(de({ hace: 'quitado', a: { texto: 'uno' } })).toBe('Quitado: uno');
  expect(de({ hace: 'movido', a: { texto: 'uno' }, b: { texto: 'uno' } })).toBe('Movido: uno');
  expect(de({ hace: 'anadido', adorno: true, b: { texto: 'v2' } })).toBe(
    'Añadido · Encabezado y pie: v2',
  );
  expect(de({ tipo: 'campo', campo: 'Importe', b: { texto: '7' } })).toBe(
    'Cambiado · Campo: Importe: 7',
  );
  expect(de({ tipo: 'imagen', hace: 'anadido' })).toBe('Añadido · Imagen');
  // De un comentario, su clase, aunque no diga nada.
  expect(de({ tipo: 'comentario', clase: 'Highlight', hace: 'anadido' })).toBe(
    'Añadido · Resaltado',
  );
  expect(de({ tipo: 'dibujo' })).toBe('Cambiado · Dibujos y formato');
  expect(enUnaFrase(cotejar(R).cambios.at(-1)!, t)).toBe('Página añadida');
});

test('las parejas se piden como están las filas', () => {
  expect(parejasDe(R.filas)).toBe('1-1 0-2 2-3 0-4');
  expect(parejasDe(cotejar(R, true).filas)).toBe('1-1 2-0 3-2 4-0');
});

describe('dónde cae cada fila', () => {
  const hoja = { ancho: 600, alto: 800 };
  const apaisada = { ancho: 1200, alto: 600 };
  const paginas = { a: [hoja, hoja], b: [hoja, apaisada, hoja, hoja] };
  const m = medir(R.filas, paginas, { ancho: 300, rotulo: 20, hueco: 10 });

  test('las dos de una fila, a la misma escala, y llena la más ancha', () => {
    expect(m.escalas).toEqual([0.5, 0.25, 0.5, 0.5]);
    expect(m.cimas).toEqual([0, 430, 610, 1040, 1470]);
    const juntas = medir([{ a: 1, b: 2 }], paginas, { ancho: 300, rotulo: 20, hueco: 10 });
    expect(juntas).toEqual({ escalas: [0.25], cimas: [0, 230], rotulo: 20 });
  });

  test('qué filas asoman', () => {
    expect(filasEntre(m, 0, 430)).toEqual([0, 1]);
    expect(filasEntre(m, 430, 611)).toEqual([1, 3]);
    expect(filasEntre(m, -200, 5000)).toEqual([0, 4]);
    expect(filasEntre(m, 9000, 9100)).toEqual([3, 4]);
  });

  test('un punto del documento es el mismo a otro tamaño', () => {
    const doble = medir(R.filas, paginas, { ancho: 600, rotulo: 20, hueco: 10 });
    const punto = puntoEn(m, 430 + 20 + 75);
    expect(punto).toEqual({ fila: 1, delRotulo: 20, puntos: 300 });
    expect(alturaDe(m, punto)).toBe(525);
    expect(alturaDe(doble, punto)).toBe(830 + 20 + 150);
    // El rótulo mide siempre lo mismo.
    expect(alturaDe(doble, puntoEn(m, 430 + 15))).toBe(830 + 15);
  });

  test('la caja de varias zonas, desde arriba', () => {
    const p = { ancho: 600, alto: 800, rotacion: 0, caja: [0, 0, 600, 800] } as unknown as Pagina;
    expect(
      cajaDe(p, [
        [10, 700, 60, 712],
        [200, 650, 240, 662],
      ]),
    ).toEqual({ x: 10, y: 88, ancho: 230, alto: 62 });
    expect(cajaDe(p, [])).toBeNull();
  });
});
