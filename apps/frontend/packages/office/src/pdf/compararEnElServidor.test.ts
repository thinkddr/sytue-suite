/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se le pide al servidor para comparar: qué documento va el primero, con qué contraseña y
 * a cuál se le ponen los comentarios.
 */
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { ErrorPDF } from './api';
import { fuenteDelServidor } from './fuente';

const deVerdad = globalThis.fetch;
let pedidos: Record<string, unknown>[];
beforeEach(() => {
  pedidos = [];
  globalThis.fetch = ((ruta: string, init?: RequestInit) => {
    pedidos.push({ ruta, ...(JSON.parse(init!.body as string) as object) });
    return Promise.resolve(Response.json({ anotaciones: ['una'], hojas_a: ['hoja'] }));
  }) as typeof fetch;
});
afterEach(() => {
  globalThis.fetch = deVerdad;
});
const copia = { rotulos: '{}', sufijo: 'x', firmados: false };
const pasos = [{ op: 'anotar', datos: ['una'] }];

test('con otro documento: cada uno con su contraseña, o la del abierto si no se dice', async () => {
  const con = fuenteDelServidor('/a.pdf').compararCon({ de: '/b.pdf', clave: 'suya' }, 'mía');
  await con.comparar();
  expect(pedidos.splice(0)).toMatchObject([
    { path: '/b.pdf', op: 'contenido', clave: 'suya' },
    { path: '/a.pdf', path2: '/b.pdf', modo: 'lado', clave: 'mía', clave2: 'suya' },
  ]);
  await con.render('1', 2);
  await con.visual('1-1 0-2', 16, false);
  await con.visualDePagina('2-1', 16, true);
  expect(pedidos.splice(0)).toMatchObject([
    { path: '/b.pdf', op: 'render', clave: 'suya' },
    { path: '/a.pdf', path2: '/b.pdf', parejas: '1-1 0-2', clave: 'mía', clave2: 'suya' },
    { path: '/b.pdf', path2: '/a.pdf', parejas: '2-1', clave: 'suya', clave2: 'mía' },
  ]);
  await con.comentado({ ...copia, alReves: false });
  await con.comentado({ ...copia, alReves: true });
  expect(pedidos.splice(0)).toMatchObject([
    { path: '/a.pdf', clave: 'mía', clave2: 'suya' },
    { path: '/b.pdf', clave: 'suya' },
    { path: '/b.pdf', clave: 'suya', clave2: 'mía' },
    { path: '/a.pdf', clave: 'mía' },
  ]);
  const sinClave = fuenteDelServidor('/a.pdf').compararCon({ de: '/b.pdf', clave: '' }, 'mía');
  await sinClave.render('1', 1);
  await sinClave.comparar();
  expect(pedidos.map(({ clave }) => clave)).toEqual(['mía', 'mía', 'mía']);
});

test('con lo que se firmó: un fichero, y las páginas que trae', async () => {
  const con = fuenteDelServidor('/a.pdf').compararCon({ firma: 2 }, 'mía');
  expect((await con.comparar()).otro.paginas).toEqual(['hoja'] as never);
  await con.render('1', 1);
  await con.comentado({ ...copia, alReves: false });
  expect(pedidos.map(({ path, path2, firma }) => [path, path2, firma])).toEqual([
    ['/a.pdf', undefined, 2],
    ['/a.pdf', undefined, 2],
    ['/a.pdf', undefined, 2],
    ['/a.pdf', undefined, undefined],
  ]);
});

test('los comentarios se le ponen al segundo, que al revés es el abierto', async () => {
  const con = fuenteDelServidor('/a.pdf').compararCon({ de: '/b.pdf' });
  await con.comentado({ ...copia, alReves: false });
  await con.comentado({ ...copia, alReves: true, firmados: true });
  expect(pedidos).toMatchObject([
    { path: '/a.pdf', path2: '/b.pdf', modo: 'lado', salida: 'comentarios', rotulos: '{}' },
    { ruta: '/api/pdf-aplicar', path: '/b.pdf', pasos, sufijo: 'x', firmados: false },
    { path: '/b.pdf', path2: '/a.pdf', salida: 'comentarios' },
    { ruta: '/api/pdf-aplicar', path: '/a.pdf', pasos, firmados: true },
  ]);
});

test('en el servidor, uno del equipo no', () => {
  const de = new File([''], 'x.pdf');
  expect(() => fuenteDelServidor('/a.pdf').compararCon({ de })).toThrow(ErrorPDF);
});
