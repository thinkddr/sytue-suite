/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El PDF de un correo se dibuja en el motor propio, con tope de páginas, y el worker se
 * cierra siempre: dentro queda el documento descifrado. Ejecutar: `bun test`.
 */
import { expect, test } from 'bun:test';
import { PAGINAS_DE_MUESTRA, paginasDePdf } from './paginasPdf.js';

const json = (v: unknown): Uint8Array => new TextEncoder().encode(JSON.stringify(v));

function motorFalso(total: number, falla = false) {
  const visto = { pedidas: '', cerrado: 0 };
  return {
    visto,
    abrir: async () => ({
      invoke: async <R>(p: Record<string, unknown>): Promise<R> => {
        if (p.operation === 'pdf.abrir') return { doc: 'd1', contenido: json({ total }) } as R;
        if (falla) return { error: 'roto' } as R;
        const { paginas } = JSON.parse(new TextDecoder().decode(p.campos as Uint8Array)) as {
          paginas: string;
        };
        visto.pedidas = paginas;
        const hasta = Number(paginas.split('-')[1]);
        const dibujos = Object.fromEntries(
          Array.from({ length: hasta }, (_, i) => [String(hasta - i), `<svg id="${hasta - i}"/>`]),
        );
        return { body: json({ paginas: dibujos }) } as R;
      },
      close: () => {
        visto.cerrado++;
      },
    }),
  };
}

test('pide las primeras páginas, las devuelve en orden y cierra el motor', async () => {
  const m = motorFalso(40);
  const r = await paginasDePdf(new Uint8Array([1]), new AbortController().signal, m.abrir);
  expect(m.visto).toEqual({ pedidas: `1-${PAGINAS_DE_MUESTRA}`, cerrado: 1 });
  expect(r.total).toBe(40);
  expect(await Promise.all(r.paginas.map((p) => p.text()))).toEqual(
    Array.from({ length: PAGINAS_DE_MUESTRA }, (_, i) => `<svg id="${i + 1}"/>`),
  );
  expect(r.paginas[0]?.type).toBe('image/svg+xml');
});

test('si el dibujo falla, lo dice y cierra igual', async () => {
  const m = motorFalso(2, true);
  const intento = paginasDePdf(new Uint8Array([1]), new AbortController().signal, m.abrir);
  expect(await intento.catch((e: Error) => e.message)).toBe('pdf_failed');
  expect(m.visto.cerrado).toBe(1);
});
