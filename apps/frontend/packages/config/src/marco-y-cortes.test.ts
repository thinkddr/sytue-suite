/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * UN `marco:` DE DISPLAY SIN CORTE SE COME EL `md:hidden` DE AL LADO.
 *
 * `marco:` va bajo `:root:not([data-forma='carril'])` y pesa (0,3,0); un `md:hidden` o un
 * `max-md:hidden` pesan (0,1,0) aunque vayan en su media query. Así que en una misma
 * lista de clases, `marco:inline-flex md:hidden` enseña el elemento también en el
 * escritorio con la forma Marco: el recuento del teléfono de la barra de lote
 * (`BulkActionBar`) salía al lado de «3 seleccionados» en el escritorio (2026-12-20).
 * Lo que es del teléfono en Marco se escribe `marco:max-md:inline-flex`; lo del
 * escritorio, `marco:md:…`.
 *
 * Se mira el código fuente, como los demás guardianes de este paquete: el fallo se
 * comete al escribir la clase, y happy-dom no evalúa ni las variantes ni las medias.
 * Se lee cada literal de texto por separado: una clase que se parte entre dos
 * argumentos de `cx()` no la ve, pero es la forma en que se escriben casi todas.
 * VISTO EN ROJO (2026-12-20) con la clase de `BulkActionBar` de antes del arreglo.
 */
import { expect, test } from 'bun:test';
import { leerFuentes } from './guardianes.js';

const RAIZ = new URL('../../../', import.meta.url);
const RECORRIDOS = [
  { glob: 'apps/*/src/**/*.{tsx,astro}', minimo: 600 },
  { glob: 'packages/*/src/**/*.{tsx,astro}', minimo: 150 },
];

const DISPLAY = '(?:inline-flex|flex|block|inline-block|grid|inline-grid|inline|table|contents)';
/** Un `hidden` con corte de ancho, sin otra variante delante (`md:hidden`, `max-md:hidden`). */
const OCULTO_POR_CORTE = /(?<![\w:-])(?:max-)?(?:sm|md|lg|xl|2xl):hidden(?![\w-])/;
/** Un display con `marco:` y sin corte detrás (`marco:inline-flex`, no `marco:max-md:flex`). */
const MARCO_SIN_CORTE = new RegExp(`(?<![\\w:-])marco:${DISPLAY}(?![\\w-])`);
const LITERAL = /'[^'\n]*'|"[^"\n]*"|`[^`]*`/g;

/** Cada literal que oculta por corte y a la vez muestra con `marco:` sin corte. */
export function mezclasDeMarcoYCorte(texto: string): string[] {
  return (texto.match(LITERAL) ?? []).filter(
    (literal) => OCULTO_POR_CORTE.test(literal) && MARCO_SIN_CORTE.test(literal),
  );
}

test('la regla ve la clase que rompió la barra de lote y deja pasar la buena', () => {
  const rota = `class="marco:bg-primary marco:inline-flex text-base md:hidden"`;
  const buena = `class="marco:bg-primary marco:max-md:inline-flex text-base md:hidden"`;
  expect(mezclasDeMarcoYCorte(rota)).toHaveLength(1);
  expect(mezclasDeMarcoYCorte(buena)).toEqual([]);
  // `max-md:hidden` cae igual: el `marco:flex` lo enseñaría en el teléfono.
  expect(mezclasDeMarcoYCorte(`'marco:flex max-md:hidden'`)).toHaveLength(1);
  // Ocultar por forma sin corte (el saludo del Portal) no es esto.
  expect(mezclasDeMarcoYCorte(`'marco:hidden'`)).toEqual([]);
});

test('ningún display con marco: sin corte convive con un hidden por corte', async () => {
  const hallazgos: string[] = [];
  let leidos = 0;
  for (const { glob, minimo } of RECORRIDOS) {
    for (const [rel, texto] of await leerFuentes({
      glob,
      cwd: RAIZ,
      minimo,
      filtro: (r) => !r.includes('node_modules') && !/\.test\.tsx?$/.test(r),
    })) {
      leidos++;
      for (const literal of mezclasDeMarcoYCorte(texto)) {
        hallazgos.push(`${rel}: ${literal.slice(0, 120)}`);
      }
    }
  }
  expect(leidos).toBeGreaterThan(750);
  expect(hallazgos).toEqual([]);
});
