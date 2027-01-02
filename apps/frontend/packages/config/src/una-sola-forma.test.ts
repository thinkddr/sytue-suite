/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * LA SUITE TIENE UNA SOLA FORMA (ADR 0104).
 *
 * Hubo dos, «Marco» y «Carril», con un eje para elegirlas: el atributo `data-forma`, la
 * preferencia `sytue-forma` y las variantes de clase `marco:` y `carril:`. Cada pieza se
 * diseñaba y se probaba dos veces. Este test falla si algo de eso vuelve a una fuente de
 * la web: una variante que ya no existe en theme.css no pinta nada y no avisa.
 */
import { expect, test } from 'bun:test';
import { leerFuentes } from './guardianes.js';

const RESTOS =
  /(?<![\w-])(?:marco|carril):(?=[\w[-]*[\w\])])(?!\s)|data-forma|sytue-forma|@custom-variant (?:marco|carril)\b/g;

/** Las líneas de `texto` que usan el eje retirado, sin contar los comentarios. */
function restos(texto: string): string[] {
  return texto
    .split('\n')
    .filter((l) => !/^\s*(?:\/?\*|\/\/)/.test(l) && l.search(RESTOS) !== -1)
    .map((l) => l.trim());
}

test('ninguna fuente de la web usa las variantes ni el atributo de la forma', async () => {
  const malos: string[] = [];
  for (const [rel, texto] of await leerFuentes({
    glob: '{apps,packages}/*/{src,test}/**/*.{ts,tsx,astro,css}',
    cwd: new URL('../../../', import.meta.url),
    minimo: 1000,
    filtro: (r) => !r.includes('node_modules') && !r.endsWith('una-sola-forma.test.ts'),
  })) {
    for (const l of restos(texto)) malos.push(`${rel}: ${l.slice(0, 120)}`);
  }
  expect(malos).toEqual([]);
});

test('el guardián reconoce lo que vigila', () => {
  expect(restos(`<div class="px-2 marco:rounded-full" />`)).toHaveLength(1);
  expect(restos(`'max-md:flex carril:[--x:0px]'`)).toHaveLength(1);
  expect(restos(`:root:not([data-forma='carril']) {`)).toHaveLength(1);
  expect(restos(`localStorage.getItem('sytue-forma')`)).toHaveLength(1);
  // Un campo que se llama «marco» no es una variante, ni un comentario un uso.
  expect(restos('  marco: Marco;')).toEqual([]);
  expect(restos(' * hubo `marco:` y `data-forma`')).toEqual([]);
});
