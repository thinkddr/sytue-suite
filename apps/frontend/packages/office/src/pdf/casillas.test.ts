/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * A un `<Checkbox>` sin `label`, un `class` le quita su tamaño: si se le pone, que diga el suyo.
 * Sin él se quedaba en los 13 px del navegador.
 */
import { expect, test } from 'bun:test';
import { Glob } from 'bun';

test('ninguna casilla se queda sin tamaño', async () => {
  const sin: string[] = [];
  let hay = 0;
  const src = `${import.meta.dir}/..`;
  for await (const f of new Glob('{pdf,editor}/**/*.tsx').scan(src)) {
    const texto = await Bun.file(`${src}/${f}`).text();
    for (const [casilla] of texto.matchAll(/<Checkbox\b[^]*?\/>/g)) {
      hay++;
      const clases = /\bclass="([^"]*)"/.exec(casilla)?.[1];
      if (clases !== undefined && !/\blabel=|\bw-/.test(casilla)) sin.push(`${f}: ${clases}`);
    }
  }
  expect(hay).toBeGreaterThan(50);
  expect(sin).toEqual([]);
});
