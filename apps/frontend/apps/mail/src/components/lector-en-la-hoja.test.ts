/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El hilo del lector va sobre el lienzo de la aplicación (`bg-bg`), como el resto del
 * panel: con otra superficie sale como una mancha dentro de él. Se mira el código porque
 * montar el lector exige el servicio detrás. Ejecutar: `bun test`.
 */
import { expect, test } from 'bun:test';

const lector = await Bun.file(new URL('./MessageReader.tsx', import.meta.url)).text();

test('el contenedor del hilo pinta el lienzo de la aplicación', () => {
  const hilo = lector.match(/<div[^>]*\sclass="([^"]*@container[^"]*)"/);
  expect(hilo).not.toBeNull();
  const clases = hilo![1]!.split(/\s+/);
  expect(clases).toContain('bg-bg');
  expect(clases.filter((c) => c.startsWith('bg-'))).toEqual(['bg-bg']);
});
