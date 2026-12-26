/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * EL IDIOMA DE LO QUE NADIE ENVUELVE. Una pieza de `@sytue/ui` en una isla sin
 * `I18nProvider` pregunta el idioma a `detectLocale`; en el servidor no hay
 * `<html lang>` que mirar y contestaba siempre inglés.
 */
import { afterEach, expect, it } from 'bun:test';
import { detectLocale, type Locale } from '@sytue/i18n';
import type { APIContext } from 'astro';
import { middlewareDeIdioma } from './astro-middleware.js';

const documento = Object.getOwnPropertyDescriptor(globalThis, 'document');
afterEach(() => {
  if (documento) Object.defineProperty(globalThis, 'document', documento);
});

/** Pide una página en `idioma` y devuelve el que ve una pieza pintada `ms` más tarde. */
async function pintar(idioma: string, ms: number): Promise<{ pieza: Locale; locals: unknown }> {
  const locals: Record<string, unknown> = {};
  let pieza: Locale | undefined;
  await middlewareDeIdioma()(
    {
      locals,
      request: new Request('https://one.sytue.eu/', { headers: { 'accept-language': idioma } }),
    } as unknown as APIContext,
    async () => {
      await Bun.sleep(ms);
      pieza = detectLocale();
      return new Response();
    },
  );
  return { pieza: pieza!, locals: locals.locale };
}

it('en el servidor es el de la petición, y dos a la vez no se lo pisan', async () => {
  Reflect.deleteProperty(globalThis, 'document');
  expect(await Promise.all([pintar('es', 20), pintar('pt-PT', 5), pintar('xx', 10)])).toEqual([
    { pieza: 'es', locals: 'es' },
    { pieza: 'pt', locals: 'pt' },
    { pieza: 'en', locals: 'en' },
  ]);
  expect(detectLocale()).toBe('en');
});
