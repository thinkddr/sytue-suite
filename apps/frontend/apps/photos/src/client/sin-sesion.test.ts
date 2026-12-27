/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que dicen las rutas de Sytue AI del BFF al fallar llega con su código.
 *
 * Describir, preguntar y organizar lanzan un `Error` con el código del BFF, y la
 * pantalla lo mira (`ai_not_configured` dice «Sytue AI no está disponible»). Sin
 * sesión, el BFF contesta con `respuestaSinSesion()`, el sobre de httpx
 * (`{ error: { code } }`), y leer `error` como texto ponía de mensaje
 * «[object Object]». Se lee con `codigoDeError`, la pieza de toda la web (D25, ADR 0084).
 *
 * Ejecutar: `bun test`.
 */
import { afterEach, expect, test } from 'bun:test';
import { SIN_SESION } from '@sytue/auth';
import { respuestaSinSesion } from '@sytue/auth/server';
import { agruparFotos, describirFoto, preguntarFoto } from './photosApi.js';

const fetchReal = globalThis.fetch;
afterEach(() => {
  globalThis.fetch = fetchReal;
});

const llamadas = {
  describir: () => describirFoto('f1'),
  preguntar: () => preguntarFoto({ id: 'f1' }, '¿Dónde es?'),
  agrupar: () => agruparFotos([]),
};

function mensajeDe(e: unknown): string {
  return e instanceof Error ? e.message : String(e);
}

for (const [nombre, llamar] of Object.entries(llamadas)) {
  // VISTO EN ROJO (2026-12-14): leyendo `cuerpo.error` como texto, el mensaje del error
  // era «[object Object]» y no `unauthenticated`, en las tres.
  test(`${nombre}: el 401 sin sesión del BFF lleva su código`, async () => {
    globalThis.fetch = (async () => respuestaSinSesion()) as unknown as typeof fetch;
    expect(mensajeDe(await llamar().catch((e: unknown) => e))).toBe(SIN_SESION);
  });

  test(`${nombre}: el código de texto de los errores propios del BFF se sigue leyendo`, async () => {
    globalThis.fetch = (async () =>
      Response.json({ error: 'ai_not_configured' }, { status: 503 })) as unknown as typeof fetch;
    expect(mensajeDe(await llamar().catch((e: unknown) => e))).toBe('ai_not_configured');
  });

  test(`${nombre}: sin código, el estado`, async () => {
    globalThis.fetch = (async () =>
      new Response('upstream', { status: 502 })) as unknown as typeof fetch;
    expect(mensajeDe(await llamar().catch((e: unknown) => e))).toBe('ia_502');
  });
}
