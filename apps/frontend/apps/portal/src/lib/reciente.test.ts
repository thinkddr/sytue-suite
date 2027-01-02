/* SPDX-License-Identifier: Apache-2.0 */
/**
 * Reglas puras de la mezcla de recientes con bóveda y de la programación diferida
 * tras el primer pintado (`lib/reciente.ts`).
 */
import type { SearchResult } from '@sytue/api-clients';
import { afterEach, expect, test } from 'bun:test';
import {
  despuesDePintar,
  mezclarRecientesConPrivados,
  sinProductoEnDispositivo,
} from './reciente.js';

const rafOriginal = globalThis.requestAnimationFrame;
const cancelRafOriginal = globalThis.cancelAnimationFrame;

afterEach(() => {
  globalThis.requestAnimationFrame = rafOriginal;
  globalThis.cancelAnimationFrame = cancelRafOriginal;
});

test('mezclarRecientesConPrivados sustituye lo del servidor de ese producto, ordena por fecha y quita repetidos', () => {
  const servidor: SearchResult[] = [
    {
      id: 'm1',
      source: 'mail',
      title: 'Correo reciente',
      url: 'https://mail.sytue.test/m1',
      timestamp: 300,
    },
    {
      id: 'f-viejo',
      source: 'drive',
      title: 'Congelado del servidor',
      url: 'https://drive.sytue.test/f-viejo',
      timestamp: 999,
    },
    {
      id: 'c1',
      source: 'calendar',
      title: 'Sin fecha',
      url: 'https://cal.sytue.test/c1',
    },
    {
      id: 'm2',
      source: 'mail',
      title: 'Correo antiguo',
      url: 'https://mail.sytue.test/m2',
      timestamp: 100,
    },
  ];
  const privados: SearchResult[] = [
    {
      id: 'f1',
      source: 'drive',
      title: 'Acta.pdf',
      url: 'https://drive.sytue.test/drive/acme/?file=f1',
      timestamp: 500,
    },
    {
      id: 'f1',
      source: 'drive',
      title: 'Acta repetida',
      url: 'https://drive.sytue.test/drive/acme/?file=f1',
      timestamp: 450,
    },
    {
      id: 'f2',
      source: 'drive',
      title: 'Hoja.xlsx',
      url: 'https://drive.sytue.test/drive/acme/?file=f2',
      timestamp: 200,
    },
  ];

  const mezclados = mezclarRecientesConPrivados(servidor, 'drive', privados);
  expect(mezclados.map((x) => `${x.source}:${x.id}`)).toEqual([
    'drive:f1',
    'mail:m1',
    'drive:f2',
    'mail:m2',
    'calendar:c1',
  ]);
  expect(mezclados[0]!.title).toBe('Acta.pdf');
});

test('sinProductoEnDispositivo retira solo el producto leído y conserva el resto', () => {
  expect(sinProductoEnDispositivo(['drive', 'notes', 'bases'], 'drive')).toEqual([
    'notes',
    'bases',
  ]);
  expect(sinProductoEnDispositivo(['drive'], 'drive')).toEqual([]);
  expect(sinProductoEnDispositivo(['notes'], 'drive')).toEqual(['notes']);
});

test('despuesDePintar espera a rAF + macrotarea y se puede cancelar antes de ejecutarse', async () => {
  const cola = new Map<number, FrameRequestCallback>();
  let nextId = 1;
  globalThis.requestAnimationFrame = ((cb: FrameRequestCallback) => {
    const id = nextId++;
    cola.set(id, cb);
    return id;
  }) as typeof requestAnimationFrame;
  globalThis.cancelAnimationFrame = ((id: number) => {
    cola.delete(id);
  }) as typeof cancelAnimationFrame;

  let ejecutado = 0;
  const cancelar = despuesDePintar(() => {
    ejecutado++;
  });
  expect(ejecutado).toBe(0);
  expect(cola.size).toBe(1);

  // Cancelado antes del frame: no llega a correr.
  cancelar();
  expect(cola.size).toBe(0);
  await new Promise((r) => setTimeout(r, 10));
  expect(ejecutado).toBe(0);

  // Sin cancelar: corre después del frame + turno de setTimeout.
  despuesDePintar(() => {
    ejecutado++;
  });
  expect(ejecutado).toBe(0);
  for (const cb of cola.values()) cb(16);
  // Sigue sin correr síncronamente dentro de rAF.
  expect(ejecutado).toBe(0);
  await new Promise((r) => setTimeout(r, 10));
  expect(ejecutado).toBe(1);
});
