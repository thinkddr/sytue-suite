/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Escribe los nombres de los meses y de los días en los idiomas de una máscara de fecha, tal
 * como los da Intl, para el motor de Go, que no lo tiene:
 *
 *   bun scripts/nombres-de-fecha.ts
 */
import { IDIOMAS, nombre } from '../src/mascara.js';

const out: Record<string, string[]> = {};
for (const idioma of [...new Set(Object.values(IDIOMAS))].sort()) {
  const meses = (estilo: 'long' | 'short', conDia = false): string =>
    Array.from({ length: 12 }, (_x, m) =>
      nombre(idioma, 'month', estilo, Date.UTC(2023, m, 1), conDia),
    ).join('|');
  // El 1 de enero de 2023 fue domingo.
  const dias = (estilo: 'long' | 'short'): string =>
    Array.from({ length: 7 }, (_x, d) =>
      nombre(idioma, 'weekday', estilo, Date.UTC(2023, 0, 1 + d), false),
    ).join('|');
  out[idioma] = [meses('long'), meses('long', true), meses('short'), dias('long'), dias('short')];
}
await Bun.write(
  new URL('../../../../nucleo/formula/nombres_de_fecha.json', import.meta.url),
  `${JSON.stringify(out, null, 1)}\n`,
);
