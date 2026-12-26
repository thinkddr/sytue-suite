/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test, beforeEach } from 'bun:test';
import { readFileSync } from 'node:fs';
import {
  decidirEstado,
  expiryAt,
  guardarEstado,
  leerEstado,
  recortarEstado,
  type EstadoAnunciado,
  type PresenciaViva,
  type StatusExpiry,
} from './estado.js';

// localStorage en memoria para el entorno de test (bun no trae DOM).
//
// `defineProperty` y no una asignación: desde que bun trae su propio
// `localStorage`, la propiedad global es un ACCESOR de solo lectura y asignarle
// algo revienta con «Attempted to assign to readonly property». `defineProperty` la
// redefine tanto si existe como si no, así que vale con y sin DOM.
beforeEach(() => {
  const store = new Map<string, string>();
  Object.defineProperty(globalThis, 'localStorage', {
    configurable: true,
    writable: true,
    value: {
      getItem: (k: string) => store.get(k) ?? null,
      setItem: (k: string, v: string) => void store.set(k, v),
      removeItem: (k: string) => void store.delete(k),
      clear: () => store.clear(),
      key: (i: number) => [...store.keys()][i] ?? null,
      get length() {
        return store.size;
      },
    } as Storage,
  });
});

// Miércoles 2026-07-15, 10:00 hora local, como referencia estable.
const NOW = new Date('2026-07-15T10:00:00').getTime();

test('expiryAt: «No borrar» no caduca', () => {
  expect(expiryAt('never', NOW)).toBeNull();
});

test('expiryAt: 30 min y 1 h son desplazamientos exactos', () => {
  expect(expiryAt('30m', NOW)).toBe(NOW + 30 * 60_000);
  expect(expiryAt('1h', NOW)).toBe(NOW + 60 * 60_000);
});

test('expiryAt: «Hoy» es la próxima medianoche local (dentro de las próximas 24 h)', () => {
  const end = expiryAt('today', NOW)!;
  expect(end).toBeGreaterThan(NOW);
  expect(end).toBeLessThanOrEqual(NOW + 24 * 60 * 60_000);
  const d = new Date(end);
  expect(d.getHours()).toBe(0);
  expect(d.getMinutes()).toBe(0);
});

test('expiryAt: «Esta semana» cae en un lunes a medianoche local, en el futuro', () => {
  const end = expiryAt('week', NOW)!;
  expect(end).toBeGreaterThan(expiryAt('today', NOW)!);
  const d = new Date(end);
  expect(d.getDay()).toBe(1); // lunes
  expect(d.getHours()).toBe(0);
});

test('se guarda por persona; vacío lo quita', () => {
  guardarEstado('ana', { texto: '🌴 De vacaciones', caduca: expiryAt('1h', NOW) });
  expect(leerEstado('ana', NOW)).toEqual({
    texto: '🌴 De vacaciones',
    caduca: NOW + 60 * 60_000,
  });
  expect(leerEstado('luis', NOW)).toBeNull();
  guardarEstado('ana', { texto: '', caduca: null });
  expect(leerEstado('ana', NOW)).toBeNull();
});

test('al llegar su hora deja de leerse y se borra, aunque la app estuviera cerrada', () => {
  guardarEstado('ana', { texto: '☕ Pausa', caduca: expiryAt('30m', NOW) });
  expect(leerEstado('ana', NOW + 30 * 60_000 - 1)?.texto).toBe('☕ Pausa');
  expect(leerEstado('ana', NOW + 30 * 60_000)).toBeNull();
  expect(localStorage.length).toBe(0);
  guardarEstado('ana', { texto: '🎧 Concentrado', caduca: null });
  expect(leerEstado('ana', NOW + 10 * 24 * 60 * 60_000)?.texto).toBe('🎧 Concentrado');
});

test('el que Rooms guardaba con su clave se muda una vez', () => {
  localStorage.setItem(
    'sytue-rooms:custom-status',
    JSON.stringify({ status: 'En obras', expiresAt: NOW + 1000 }),
  );
  expect(leerEstado('ana', NOW)).toEqual({ texto: 'En obras', caduca: NOW + 1000 });
  expect(localStorage.getItem('sytue-rooms:custom-status')).toBeNull();
  expect(leerEstado('luis', NOW)).toBeNull();
});

test('algo ilegible o sin almacenamiento no rompe la página', () => {
  localStorage.setItem('sytue:estado:ana', '{');
  expect(leerEstado('ana', NOW)).toBeNull();
  delete (globalThis as { localStorage?: Storage }).localStorage;
  expect(() => guardarEstado('ana', { texto: 'x', caduca: null })).not.toThrow();
  expect(leerEstado('ana', NOW)).toBeNull();
});

// Los mismos casos que la nativa (`sesion/mensaje_estado_test.go`, `ui/bloqueestado_test.go`).
interface Casos {
  decidir: {
    caso: string;
    vivo: PresenciaViva | null;
    propio: string | null;
    previo: EstadoAnunciado | null;
    texto: string;
    adoptado: boolean;
    olvidar: boolean;
  }[];
  caducar: { plazo: StatusExpiry; ahora: string; hasta: string | null }[];
  recortar: { texto: string; quiero: string }[];
}
const casos = JSON.parse(
  readFileSync(new URL('../../../../fyne/sesion/testdata/estado.json', import.meta.url), 'utf8'),
) as Casos;

test.each(casos.decidir)('el próximo latido: $caso', (c) => {
  const propio = c.propio === null ? null : { texto: c.propio, caduca: null };
  expect(decidirEstado(c.vivo, propio, c.previo)).toEqual({
    texto: c.texto,
    adoptado: c.adoptado,
    olvidar: c.olvidar,
  });
});

test.each(casos.caducar)('$plazo desde $ahora caduca $hasta', (c) => {
  const hasta = c.hasta === null ? null : new Date(c.hasta).getTime();
  expect(expiryAt(c.plazo, new Date(c.ahora).getTime())).toBe(hasta);
});

test.each(casos.recortar)('recorta $texto', (c) => {
  expect(recortarEstado(c.texto)).toBe(c.quiero);
});
