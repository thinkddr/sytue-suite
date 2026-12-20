/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Vectores compartidos con Fyne (`apps/fyne/apps/mail/testdata/categorias-bandeja.json`)
 * para el clasificador de categorías de la bandeja. Ejecutar: `bun test`.
 */
import { expect, test } from 'bun:test';
import { readFileSync } from 'node:fs';
import { clasificarMensaje, formatoContadorNoLeidos, type CategoriaBandeja } from './categorias.js';

interface Caso {
  nombre: string;
  de: string;
  nombre_de: string;
  asunto: string;
  extracto: string;
  esperado: CategoriaBandeja;
}

const { casos } = JSON.parse(
  readFileSync(
    new URL('../../../../../fyne/apps/mail/testdata/categorias-bandeja.json', import.meta.url),
    'utf8',
  ),
) as { casos: Caso[] };

test('hay vectores compartidos de categorías', () => {
  expect(casos.length).toBeGreaterThanOrEqual(15);
});

for (const c of casos) {
  test(c.nombre, () => {
    expect(clasificarMensaje(c.de, c.nombre_de, c.asunto, c.extracto)).toBe(c.esperado);
  });
}

test('formatoContadorNoLeidos muestra 99+ a partir de 100', () => {
  expect(formatoContadorNoLeidos(0)).toBe('0');
  expect(formatoContadorNoLeidos(7)).toBe('7');
  expect(formatoContadorNoLeidos(99)).toBe('99');
  expect(formatoContadorNoLeidos(100)).toBe('99+');
  expect(formatoContadorNoLeidos(420)).toBe('99+');
});
