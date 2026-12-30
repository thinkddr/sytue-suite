/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * De dónde salen las otras fotos de una edición: del servicio, sin su receta, o de la bóveda.
 * VISTO EN ROJO (2026-12-28) cada una, rompiendo a mano lo que mira.
 */
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { huella, recetaVacia, type Paso } from '../editor/receta.js';
import { useT as traductor } from '../i18n/index.js';
import type { FotoDeGaleria } from './galeriaCifrada.js';
import { MAXIMO_A_LA_VISTA } from './driveCifrado.js';
import {
  galeriaDeLaBoveda,
  galeriaDelServicio,
  SubidaFallida,
  type GaleriaAbierta,
} from './galeriaDelEditor.js';

const t = traductor('es');
const antes = globalThis.fetch;
const pedidos: string[] = [];
let contesta: (metodo: string, ruta: string) => Response = () => Response.json({});
beforeEach(() => {
  pedidos.length = 0;
  globalThis.fetch = ((que: string | URL, init?: RequestInit) => {
    const ruta = String(que).split('/api/v1')[1] ?? String(que);
    pedidos.push(ruta);
    return Promise.resolve(contesta(init?.method ?? 'GET', ruta));
  }) as typeof fetch;
});
afterEach(() => {
  globalThis.fetch = antes;
});
const no = (status: number) => new Response('{"message":"no"}', { status });

test('la del servicio se pide sin su receta; si no está, no hay foto, y si falla lo dice', async () => {
  const g = galeriaDelServicio(t);
  contesta = () => no(404);
  expect(await g.abrir('a', 2048)).toBeNull();
  expect(pedidos).toEqual([`/assets/a/variants/previa?f=${await huella(recetaVacia())}`]);
  expect(await g.una('a')).toBeNull();
  contesta = () => no(503);
  await expect(g.abrir('a', 2048)).rejects.toMatchObject({ status: 503 });
  await expect(g.una('a')).rejects.toMatchObject({ status: 503 });
});

test('de la del servicio se sabe lo que mide y lo que tiene hecho', async () => {
  const pasos: Paso[] = [{ tipo: 'invertir', params: { opacidad: 1 } }];
  contesta = (_, ruta) =>
    Response.json(
      ruta.endsWith('/recipe')
        ? { recipe: { version: 1, pasos }, fingerprint: 'h' }
        : { id: 'a', name: 'mar.jpg', width: 4, height: 3 },
    );
  expect(await galeriaDelServicio(t).una('a')).toEqual({
    foto: { id: 'a', nombre: 'mar.jpg', ancho: 4, alto: 3 },
    edicion: pasos,
  });
});

test('con el Drive en la bóveda no se sube, y se dice por qué', async () => {
  const g = galeriaDelServicio(t);
  const f = new File(['x'], 'mar.jpg', { type: 'image/jpeg' });
  contesta = () => no(500);
  await expect(g.subir(f)).rejects.toEqual(
    new SubidaFallida(t('gallery.uploadFailed', { name: 'mar.jpg' })),
  );
  contesta = () => Response.json({ error: 'drive_private_vault' }, { status: 409 });
  await expect(g.subir(f)).rejects.toEqual(new SubidaFallida(t('editor.photoVault')));
});

const cifrada = (id: string, mas: Partial<FotoDeGaleria> = {}): FotoDeGaleria =>
  ({
    id,
    nombre: `${id}.jpg`,
    tipo: 'image/jpeg',
    bytes: 9,
    suma: 's',
    entrada: { nombre: '', ancho: 4, alto: 3, tomada: '2026-01-01', albumes: [] },
    ...mas,
  }) as unknown as FotoDeGaleria;

test('las de la bóveda van de 60 en 60, sin las que no se pueden abrir', async () => {
  const pedidas: number[] = [];
  const fotos = Array.from({ length: 62 }, (_, i) => cifrada(`f${i}`));
  const viva: GaleriaAbierta = {
    galeria: { original: () => Promise.reject(new Error('rota')) },
    indice: { fotos: [cifrada('enorme', { bytes: MAXIMO_A_LA_VISTA + 1 }), ...fotos] },
    url: (f) => `blob:${f.id}`,
    pedir: (son) => void pedidas.push(son.length),
    subir: () => Promise.resolve(cifrada('nueva')),
  };
  const g = galeriaDeLaBoveda(t, () => viva);
  const una = await g.buscar('');
  expect([una.items.length, una.items[0]?.id, una.nextCursor]).toEqual([60, 'f0', '60']);
  const otra = await g.buscar('', una.nextCursor);
  expect([otra.items.length, otra.nextCursor]).toEqual([2, undefined]);
  // De las que se ven se piden las miniaturas.
  expect(pedidas).toEqual([60, 2]);
  expect((await g.buscar('f61')).items.map((f) => f.nombre)).toEqual(['f61.jpg']);
  expect(g.miniatura('f1')).toBe('blob:f1');
  await expect(g.abrir('f1', 9)).rejects.toThrow('rota');
  expect(await g.abrir('tirada', 9)).toBeNull();
});

test('la recién subida se puede poner antes de que el índice la tenga', async () => {
  const viva: GaleriaAbierta = {
    galeria: null,
    indice: { fotos: [] },
    url: () => undefined,
    pedir: () => undefined,
    subir: (f) =>
      f.name === 'mal.jpg' ? Promise.reject(new Error('no')) : Promise.resolve(cifrada('nueva')),
  };
  const g = galeriaDeLaBoveda(t, () => viva);
  expect(await g.una('nueva')).toBeNull();
  await g.subir(new File(['x'], 'bien.jpg'));
  expect(await g.una('nueva')).toEqual({
    foto: { id: 'nueva', nombre: 'nueva.jpg', ancho: 4, alto: 3 },
    edicion: [],
  });
  await expect(g.subir(new File(['x'], 'mal.jpg'))).rejects.toEqual(
    new SubidaFallida(t('gallery.uploadFailed', { name: 'mal.jpg' })),
  );
});
