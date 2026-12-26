/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las páginas en imágenes: a qué resolución salen y en cuántos viajes (lo mismo que en el
 * escritorio), y que lo que se junta aquí es un ZIP o un TIFF como si viniera de una vez.
 */
import { expect, test } from 'bun:test';
import { readFileSync } from 'node:fs';
import { type EntradaZip, zipAlmacenado } from '@sytue/ui/browser/zip';
import { abrirZip, extraer } from '@sytue/ui/browser/zip-lectura';
import type { OpcionesDeExportar } from './api';
import { exportarEnImagenes, type Hoja, resolucionDeSalida, tandasDe } from './enImagenes';

interface Caso {
  de: string;
  ppp: number;
  una?: boolean;
}
const vectores = JSON.parse(
  readFileSync(new URL('../../test/vectores/certipdf-imagenes.json', import.meta.url), 'utf8'),
) as {
  salidas: (Caso & { hojas: [number, number][]; sale: number })[];
  tandas: (Caso & { hojas: number; tandas: number[] })[];
};
const cartas = (cuantas: number): Hoja[] =>
  Array.from({ length: cuantas }, (_, i) => ({ numero: i + 1, ancho: 612, alto: 792 }));

test.each(vectores.salidas)('a cuántos ppp sale $de', ({ hojas, ppp, una, sale }) => {
  const son = hojas.map(([ancho, alto], i) => ({ numero: i + 1, ancho, alto }));
  expect(Math.floor(resolucionDeSalida(son, ppp, una))).toBe(sale);
});

test.each(vectores.tandas)('en cuántos viajes: $de', ({ hojas, ppp, una, tandas }) => {
  const salen = tandasDe(cartas(hojas), ppp, una);
  expect(salen.map((x) => x.length)).toEqual(tandas);
  expect(salen.flat()).toEqual(cartas(hojas));
});

/** Un motor que por cada página devuelve su número, como lo devuelve el de verdad. */
async function sacar(hojas: Hoja[], opciones: OpcionesDeExportar, total = 30) {
  const pedidos: [string, OpcionesDeExportar][] = [];
  const van: number[] = [];
  const sale = await exportarEnImagenes({
    pedir: async (paginas, o) => {
      pedidos.push([paginas, o]);
      const [de, a = de] = paginas.split('-').map(Number) as [number, number?];
      const son = Array.from({ length: a - de + 1 }, (_, i) => de + i);
      if (o.formato === 'tiff' || o.una) return new Blob([`<${son.join()}>`]);
      if (son.length === 1) return new Blob([`p${de}`]);
      return zipAlmacenado(
        son.map((n): EntradaZip => ({ ruta: `otro-${n}`, datos: new Blob([`p${n}`]) })),
      );
    },
    hojas,
    opciones,
    total,
    nombre: 'Acta',
    onVa: (n) => van.push(n),
    sigue: () => true,
  });
  return { ...sale!, pedidos, van };
}
const dentro = async (zip: Blob) => {
  const salen: string[] = [];
  for (const e of await abrirZip(zip))
    salen.push(`${e.ruta}=${new TextDecoder().decode(await extraer(zip, e))}`);
  return salen;
};

test('un ZIP por viajes es uno solo, con cada página por su número', async () => {
  const { fichero, name, pedidos, van } = await sacar(cartas(11), { formato: 'png', ppp: 300 });
  expect(pedidos.map((p) => p[0])).toEqual(['1-5', '6-10', '11']);
  expect(van).toEqual([0, 5, 10]);
  expect(name).toBe('Acta.zip');
  expect(await dentro(fichero)).toEqual(
    cartas(11).map(({ numero: n }) => `Acta-${String(n).padStart(2, '0')}.png=p${n}`),
  );
  // De una vez, el del motor.
  const corto = await sacar(cartas(2), { formato: 'jpg' });
  expect([corto.name, corto.pedidos.length]).toEqual(['Acta.zip', 1]);
  expect(await dentro(corto.fichero)).toEqual(['otro-1=p1', 'otro-2=p2']);
});

test('una página sola se llama por su número, y la de un documento de una como él', async () => {
  const suelta = await sacar(cartas(7).slice(6), { formato: 'png' });
  expect([suelta.name, await suelta.fichero.text()]).toEqual(['Acta-07.png', 'p7']);
  expect((await sacar(cartas(1), { formato: 'png' }, 1)).name).toBe('Acta.png');
  const todas = await sacar(cartas(14), { formato: 'jpg', ppp: 300, una: true });
  expect([todas.name, todas.pedidos.length]).toEqual(['Acta.jpg', 1]);
});

test('las partes de un TIFF van en fila: dónde empieza cada una y si detrás va otra', async () => {
  const { fichero, name, pedidos } = await sacar(cartas(11), { formato: 'tiff', ppp: 300 });
  expect([name, fichero.type, await fichero.text()]).toEqual([
    'Acta.tiff',
    'image/tiff',
    '<1,2,3,4,5><6,7,8,9,10><11>',
  ]);
  expect(pedidos.map(([, o]) => [o.desde, o.sigue])).toEqual([
    [0, true],
    [11, true],
    [23, false],
  ]);
});
