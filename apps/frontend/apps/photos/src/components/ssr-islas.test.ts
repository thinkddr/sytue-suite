/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * GUARDIÁN DE SSR PARA LAS ISLAS `client:load` DE SYTUE PHOTOS.
 *
 * Las páginas `.astro` pintan cada isla en Node antes de hidratarla en el navegador;
 * `dev/app.astro` usa `client:only="preact"` y los tests de componentes registran
 * happy-dom, así que un acceso a `window` durante el primer pintado (como
 * `window.devicePixelRatio` en `useMirada.ts`) pasaba todos los tests y tumbaba
 * `/photos/<org>/edit` en producción con 500 Internal Server Error.
 *
 * Esta prueba corre SIN DOM (`window` y `document` indefinidos) y pasa todas las
 * islas `client:load` por el renderizador real de `@astrojs/preact/server.js`.
 */
import renderer from '@astrojs/preact/server.js';
import type { SytueUser } from '@sytue/auth';
import { describe, expect, test } from 'bun:test';
import { Albums } from './Albums.js';
import { AlbumView } from './AlbumView.js';
import { Cerca } from './Cerca.js';
import { Compartidos } from './Compartidos.js';
import { Duplicadas } from './Duplicadas.js';
import { Editor } from './Editor.js';
import { PhotosApp } from './PhotosApp.js';
import { Similares } from './Similares.js';
import { Trash } from './Trash.js';
import { VisorPublico } from './VisorPublico.js';

const usuario = {
  id: 'u1',
  name: 'Ana',
  email: 'ana@sytue.test',
  tenant: 'acme',
} as unknown as SytueUser;

const hubBaseUrl = 'https://hub.sytue.eu';

async function pintarEnServidor(
  Componente: unknown,
  props: Record<string, unknown>,
): Promise<string> {
  const { html } = await renderer.renderToStaticMarkup.call(
    { result: {} } as never,
    Componente,
    props,
    {},
    undefined,
  );
  return html;
}

describe('SSR sin DOM de las islas client:load de Photos', () => {
  test('el entorno de prueba no tiene window ni document', () => {
    expect(typeof window).toBe('undefined');
    expect(typeof document).toBe('undefined');
  });

  test('Editor pinta en SSR (edit.astro)', async () => {
    const html = await pintarEnServidor(Editor, {
      locale: 'es',
      persona: usuario.id,
      id: 'foto-1',
      volverA: undefined,
      album: undefined,
    });
    expect(html.length).toBeGreaterThan(0);

    const conVuelta = await pintarEnServidor(Editor, {
      locale: 'en',
      persona: usuario.id,
      id: 'foto-1',
      volverA: '/drive/acme/f/123',
      album: 'album-1',
    });
    expect(conVuelta.length).toBeGreaterThan(0);
  });

  const islas: readonly [string, unknown, Record<string, unknown>][] = [
    ['PhotosApp (index.astro)', PhotosApp, { locale: 'es', user: usuario, hubBaseUrl }],
    [
      'PhotosApp favoritas (favorites.astro)',
      PhotosApp,
      { soloFavoritas: true, locale: 'es', user: usuario, hubBaseUrl },
    ],
    ['Albums (albums.astro)', Albums, { locale: 'es', user: usuario, hubBaseUrl }],
    ['AlbumView (album.astro)', AlbumView, { locale: 'es', user: usuario, hubBaseUrl, id: 'a1' }],
    ['Cerca (nearby.astro)', Cerca, { locale: 'es', user: usuario, hubBaseUrl, id: 'f1' }],
    [
      'Compartidos (shared.astro)',
      Compartidos,
      { locale: 'es', user: usuario, hubBaseUrl, album: null },
    ],
    ['Duplicadas (duplicates.astro)', Duplicadas, { locale: 'es', user: usuario, hubBaseUrl }],
    [
      'Similares (similar.astro)',
      Similares,
      { locale: 'es', user: usuario, hubBaseUrl, ids: ['f1', 'f2'] },
    ],
    ['Trash (trash.astro)', Trash, { locale: 'es', user: usuario, hubBaseUrl }],
    ['VisorPublico (p/[token].astro)', VisorPublico, { locale: 'es', fotos: [] }],
  ];

  for (const [nombre, Componente, props] of islas) {
    test(`${nombre} pinta en SSR`, async () => {
      const html = await pintarEnServidor(Componente, props);
      expect(typeof html).toBe('string');
    });
  }
});
