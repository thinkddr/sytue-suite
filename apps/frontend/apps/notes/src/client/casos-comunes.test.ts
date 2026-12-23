/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que la web y Fyne calculan por separado y tiene que salir igual: los datos de una
 * tabla, MAYÚSCULAS/minúsculas/Título, ordenar una lista, copiar como Markdown, las
 * menciones sin enlazar y el atrás/adelante. Los casos son los JSON de `apps/fyne/apps/notes/testdata`, que leen también las pruebas de Go.
 */
import './html-estatico.js';
import { readFileSync } from 'node:fs';
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, beforeAll, describe, expect, test } from 'bun:test';
import { htmlAMarkdown } from './a-markdown.js';
import { acabaEnPalabra, cambiarCaja, type Caja } from './caja.js';
import { alternarCasilla } from './en-nota.js';
import { listaDe, ordenarLista, type AccionDeLista } from './listas.js';
import { enlazarMenciones, vecesNombrada } from './menciones.js';
import { SIN_RECORRIDO, pasoDe, visitar, type Lugar } from './recorrido.js';
import {
  csvDe,
  decimalDe,
  filaDeTotales,
  numeroDe,
  ordenDeFilas,
  tablaDeTexto,
  type OperacionDeTabla,
} from './tabla-datos.js';

let registrado = false;
beforeAll(() => {
  if (typeof document === 'undefined') {
    GlobalRegistrator.register();
    registrado = true;
  }
});
afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

const casos = <T>(fichero: string): T =>
  JSON.parse(
    readFileSync(
      new URL(`../../../../../fyne/apps/notes/testdata/${fichero}.json`, import.meta.url),
      'utf8',
    ),
  ) as T;
const comparar = new Intl.Collator('es', { numeric: true }).compare;

describe('los datos de una tabla', () => {
  const c = casos<{
    numeros: { texto: string; decimal: string; n: number | null; decimales?: number }[];
    orden: { nombre: string; textos: string[]; desc: boolean; decimal: string; quiere: number[] }[];
    totales: {
      op: OperacionDeTabla;
      rotulo: string;
      decimal: string;
      filas: string[][];
      quiere: string[] | null;
    }[];
    csv: { filas: string[][]; quiere: string }[];
    pegado: { nombre: string; texto: string; quiere: string[][] | null }[];
  }>('tabla_datos');

  test('un número escrito a mano', () => {
    for (const x of c.numeros) {
      const n = numeroDe(x.texto, x.decimal);
      expect([x.texto, n?.n ?? null]).toEqual([x.texto, x.n]);
      if (n) expect(n.decimales).toBe(x.decimales!);
    }
  });
  for (const x of c.orden)
    test(`ordenar: ${x.nombre}`, () =>
      expect(ordenDeFilas(x.textos, x.desc, x.decimal, comparar)).toEqual(x.quiere));
  test('la fila de totales', () => {
    for (const x of c.totales)
      expect(filaDeTotales(x.filas, x.op, x.rotulo, x.decimal)).toEqual(x.quiere);
  });
  test('a CSV', () => {
    for (const x of c.csv) expect(csvDe(x.filas)).toBe(x.quiere);
  });
  for (const x of c.pegado)
    test(`pegar: ${x.nombre}`, () => expect(tablaDeTexto(x.texto)).toEqual(x.quiere));
  test('el separador decimal es el del idioma', () => {
    expect([decimalDe('es-ES'), decimalDe('en-GB')]).toEqual([',', '.']);
  });
});

test('MAYÚSCULAS, minúsculas y Título', () => {
  for (const x of casos<{ texto: string; caja: Caja; seguido: boolean; quiere: string }[]>('caja'))
    expect(cambiarCaja(x.texto, x.caja, 'es', x.seguido)).toBe(x.quiere);
  expect(acabaEnPalabra('ho')).toBe(true);
  expect(acabaEnPalabra('ho ')).toBe(false);
});

describe('ordenar una lista', () => {
  for (const x of casos<
    { nombre: string; html: string; bloque: number; accion: AccionDeLista; quiere: string }[]
  >('listas'))
    test(x.nombre, () => {
      const caja = document.createElement('div');
      caja.innerHTML = x.html;
      const lista = listaDe(caja.children[x.bloque]!)!;
      expect(ordenarLista(lista, x.accion, comparar)).toBe(true);
      expect(caja.innerHTML.replaceAll(' checked=""', ' checked')).toBe(x.quiere);
    });
  test('un párrafo no es una lista', () => {
    expect(listaDe(document.createElement('p'))).toBeNull();
  });
});

describe('copiar como Markdown', () => {
  for (const x of casos<{ nombre: string; html: string; md: string }[]>('a_markdown'))
    test(x.nombre, () => expect(htmlAMarkdown(x.html)).toBe(x.md));
});

test('marcar una casilla del texto sin abrir el editor', () => {
  const html =
    '<div class="task-row"><input type="checkbox"> <span>a</span></div>' +
    '<div class="task-row"><input type="checkbox" checked=""> <span>b</span></div>';
  expect(alternarCasilla(html, 0)).toContain('<input type="checkbox" checked=""> <span>a</span>');
  expect(alternarCasilla(html, 1)).toContain('<input type="checkbox"> <span>b</span>');
  expect(alternarCasilla(html, 7)).toBe(html);
  const fija = '<input type="checkbox" disabled="">';
  expect(alternarCasilla(fija, 0)).toBe(fija);
});

describe('menciones sin enlazar', () => {
  for (const x of casos<
    { nombre: string; titulo: string; html: string; veces: number; quiere: string }[]
  >('menciones'))
    test(x.nombre, () => {
      expect(vecesNombrada(x.html, x.titulo)).toBe(x.veces);
      const enlazado = enlazarMenciones(x.html, x.titulo, 'https://n.es/?note=1');
      expect(enlazado).toBe(x.quiere);
      expect(vecesNombrada(enlazado, x.titulo)).toBe(0);
    });
});

describe('atrás y adelante', () => {
  for (const x of casos<
    {
      nombre: string;
      pasos: string[];
      borrados: string[];
      quiere: string;
      atras: string;
      adelante: string;
    }[]
  >('recorrido'))
    test(x.nombre, () => {
      const existe = (l: Lugar) => !x.borrados.includes(l.cuaderno);
      let r = SIN_RECORRIDO;
      for (const p of x.pasos) {
        if (p === '<' || p === '>') {
          r = pasoDe(r, p === '<' ? -1 : 1, existe)!;
          continue;
        }
        const [cuaderno, nota] = p.replace('.', '').split('/');
        r = visitar(r, { cuaderno: cuaderno!, nota: nota ?? null }, p.endsWith('.'));
      }
      const donde = (q: typeof r | null) => {
        const l = q?.lugares[q.i];
        return l ? [l.cuaderno, l.nota].filter(Boolean).join('/') : '';
      };
      expect([donde(r), donde(pasoDe(r, -1, existe)), donde(pasoDe(r, 1, existe))]).toEqual([
        x.quiere,
        x.atras,
        x.adelante,
      ]);
    });
});
