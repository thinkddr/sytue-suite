/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las reglas que Photos aplica igual en la web y en Fyne: buscar y ordenar en un álbum,
 * lo apuntado por persona, la repetida que se propone, los ajustes de la toma, la luz de
 * la foto y el marco del recorte. Los casos son los de `apps/fyne/apps/photos/testdata/`,
 * los mismos que comprueban las pruebas de Go.
 */
import { describe, expect, test } from 'bun:test';
import { readFileSync } from 'node:fs';
import type { Locale } from '@sytue/i18n';
import { ajusteAutomatico, BARRAS, histograma } from '../editor/histograma.js';
import { moverMarco, type GestoDeMarco } from '../editor/marco.js';
import type { Lienzo, Marco } from '../editor/proporcion.js';
import { leerToma, type Toma } from './exif.js';
import { mejorDeGrupo } from './mejorRepetida.js';
import {
  buscarEnAlbum,
  conOrden,
  leerOrdenesDeFotos,
  ordenarFotos,
  type OrdenFotos,
} from './ordenFotos.js';
import {
  anotarBusqueda,
  claveDeGrupo,
  coincide,
  conDescarte,
  conFijados,
  leerFiltros,
  leerTextos,
  type FiltroPropio,
} from './personal.js';
import { textoDeToma } from './toma.js';

const casos = <T>(nombre: string): T =>
  JSON.parse(
    readFileSync(
      new URL(`../../../../../fyne/apps/photos/testdata/${nombre}.json`, import.meta.url),
      'utf8',
    ),
  ) as T;

describe('lo apuntado por persona', () => {
  const c = casos<{
    coincide: { texto: string; campos: string[]; ok: boolean }[];
    busquedas: { antes: string[]; texto: string; despues: string[] }[];
    descartes: { ids: string[]; clave: string }[];
    fijados: { ordenados: string[]; fijados: string[]; orden: string[] }[];
    filtros: { guardado: string; leido: FiltroPropio[] }[];
  }>('personal');

  test('buscar por palabras, sin tildes ni mayúsculas', () => {
    for (const x of c.coincide)
      expect([x.texto, coincide(x.texto, x.campos)]).toEqual([x.texto, x.ok]);
  });
  test('las búsquedas recientes', () => {
    for (const x of c.busquedas) expect(anotarBusqueda(x.antes, x.texto)).toEqual(x.despues);
  });
  test('la clave de un grupo no depende de cómo venga', () => {
    for (const x of c.descartes) expect(claveDeGrupo(x.ids)).toBe(x.clave);
  });
  test('los fijados van delante', () => {
    for (const x of c.fijados) {
      const lista = x.ordenados.map((id) => ({ id }));
      expect(conFijados(lista, x.fijados).map((a) => a.id)).toEqual(x.orden);
    }
  });
  test('los filtros guardados se sanean', () => {
    for (const x of c.filtros) expect(leerFiltros(x.guardado)).toEqual(x.leido);
  });
  test('una lista que no lo es se lee vacía', () => {
    expect(leerTextos(null)).toEqual([]);
    expect(leerTextos('{"a":1}')).toEqual([]);
    expect(leerTextos('["a",3,""]')).toEqual(['a']);
  });
  test('los descartes no crecen sin fin: caen los primeros', () => {
    const llenos = Array.from({ length: 300 }, (_, i) => `g${i}`);
    const con = conDescarte(llenos, 'nuevo');
    expect(con).toHaveLength(300);
    expect(con[0]).toBe('g1');
    expect(con.at(-1)).toBe('nuevo');
    expect(conDescarte(['a', 'b'], 'a')).toEqual(['b', 'a']);
  });
});

describe('las fotos de un álbum', () => {
  interface F {
    id: string;
    name: string;
    takenAt: string;
    description: string;
    tags: string[];
  }
  const c = casos<{
    fotos: F[];
    orden: Record<OrdenFotos, string[]>;
    buscar: { texto: string; ids: string[] }[];
  }>('album');

  test('se ordenan de cuatro maneras', () => {
    for (const [orden, ids] of Object.entries(c.orden)) {
      expect([orden, ordenarFotos(c.fotos, orden as OrdenFotos, 'es').map((f) => f.id)]).toEqual([
        orden,
        ids,
      ]);
    }
  });
  test('se buscan por nombre, descripción y etiquetas', () => {
    for (const x of c.buscar) {
      expect([x.texto, buscarEnAlbum(c.fotos, x.texto).map((f) => f.id)]).toEqual([x.texto, x.ids]);
    }
  });
  test('el orden de siempre no se guarda', () => {
    expect(conOrden({ a: 'nuevas' }, 'a', 'anyadidas')).toEqual({});
    expect(conOrden({ a: 'nuevas' }, 'b', 'nombre')).toEqual({ a: 'nuevas', b: 'nombre' });
    expect(leerOrdenesDeFotos('{"a":"nuevas","b":"raro","c":"anyadidas"}')).toEqual({
      a: 'nuevas',
    });
    expect(leerOrdenesDeFotos('[1]')).toEqual({});
    expect(leerOrdenesDeFotos('{')).toEqual({});
  });
});

describe('la repetida que se propone', () => {
  type F = Parameters<typeof mejorDeGrupo>[0][number];
  for (const x of casos<{ nombre: string; fotos: F[]; mejor: string }[]>('mejor-repetida')) {
    test(x.nombre, () => {
      expect(mejorDeGrupo(x.fotos)?.id).toBe(x.mejor);
      expect(mejorDeGrupo([...x.fotos].reverse())?.id).toBe(x.mejor);
    });
  }
});

describe('los ajustes de la toma', () => {
  interface C {
    nombre: string;
    cabecera: string;
    toma: Toma | null;
    es: string;
    en: string;
  }
  for (const x of casos<C[]>('toma')) {
    test(x.nombre, () => {
      const toma = leerToma(new Uint8Array(Buffer.from(x.cabecera, 'base64')));
      expect(toma).toEqual(x.toma);
      expect(textoDeToma(toma, 'es')).toBe(x.es);
      expect(textoDeToma(toma, 'en' as Locale)).toBe(x.en);
    });
  }
});

const barrasDe = (sueltas: Record<string, number>): number[] =>
  Array.from({ length: BARRAS }, (_, i) => sueltas[i] ?? 0);

describe('la luz de la foto', () => {
  interface H {
    nombre: string;
    pixeles: [number, number, number][];
    barras: Record<string, number>;
    sombras: number;
    luces: number;
  }
  for (const x of casos<H[]>('histograma')) {
    test(x.nombre, () => {
      const rgba = new Uint8ClampedArray(x.pixeles.flatMap((p) => [...p, 255]));
      expect(histograma(rgba)).toEqual({
        barras: barrasDe(x.barras),
        sombras: x.sombras,
        luces: x.luces,
      });
    });
  }
  interface A {
    nombre: string;
    histograma: Record<string, number>;
    resultado: { exposicion: number; contraste: number } | null;
  }
  for (const x of casos<A[]>('ajuste-automatico')) {
    test(`ajuste automático: ${x.nombre}`, () => {
      expect(ajusteAutomatico(barrasDe(x.histograma))).toEqual(x.resultado);
    });
  }
});

describe('el marco del recorte', () => {
  interface M {
    nombre: string;
    marco: Marco;
    gesto: GestoDeMarco;
    dx: number;
    dy: number;
    proporcion: number | null;
    lienzo: Lienzo;
    resultado: Marco;
  }
  for (const x of casos<M[]>('marco-recorte')) {
    test(x.nombre, () => {
      const m = moverMarco(x.marco, x.gesto, x.dx, x.dy, x.proporcion, x.lienzo);
      for (const k of ['x', 'y', 'w', 'h'] as const) expect(m[k]).toBeCloseTo(x.resultado[k], 9);
    });
  }
  test('un lado suelto no rompe la proporción', () => {
    const marco = { x: 0.2, y: 0.2, w: 0.3, h: 0.4 };
    expect(moverMarco(marco, 'e', 0.2, 0, 1, { ancho: 800, alto: 600 })).toEqual(marco);
  });
});
