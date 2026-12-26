/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El hilo del lector va sobre la hoja (`--sytue-sheet-bg`) y no sobre `bg-bg`. La hoja
 * tiene su token porque no siempre es el lienzo: con el cromo «papel» vale lo mismo que
 * `bg` (ADR 0092), pero con el cromo de color, en el traslúcido, es `surface-raised`, y
 * un `bg-bg` dentro de ella sale como una mancha. Se mira el código porque montar el
 * lector exige el servicio detrás. Ejecutar: `bun test`.
 *
 * VISTO EN ROJO (2026-11-06): el contenedor del hilo llevaba `bg-bg`, entonces el gris
 * del lienzo dentro de una hoja blanca.
 */
import { expect, test } from 'bun:test';

const lector = await Bun.file(new URL('./MessageReader.tsx', import.meta.url)).text();

test('el contenedor del hilo pinta el fondo de la hoja', () => {
  const hilo = lector.match(/<div[^>]*\sclass="([^"]*@container[^"]*)"/);
  expect(hilo).not.toBeNull();
  const clases = hilo![1]!.split(/\s+/);
  expect(clases).toContain('bg-[var(--sytue-sheet-bg)]');
  expect(clases).not.toContain('bg-bg');
});
