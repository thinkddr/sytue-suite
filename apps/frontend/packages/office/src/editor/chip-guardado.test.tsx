/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El chip «Guardado hace 2 min» de la cabecera (layout/EditorHeader.tsx) se pulsa: abre
 * el historial de versiones —el mismo desplegable que «Historial» de Colaboración
 * (HistorialVersiones.tsx)— y, con el guardado en error, reintenta ya. Sin red es texto.
 *
 * VISTO EN ROJO (2026-11-05): con el chip como <span>, no había botón que pulsar y el
 * historial no se pedía.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { docsT } from '../i18n';
import { EditorHeader } from './layout/EditorHeader';
import type { EditorContext, SaveState } from './types';

if (typeof document === 'undefined') GlobalRegistrator.register();

const tick = (): Promise<void> => new Promise((r) => setTimeout(r, 0));
const fetchOriginal = globalThis.fetch;
afterEach(() => {
  globalThis.fetch = fetchOriginal;
  render(null, document.body);
});

function ctxDe(
  save: SaveState,
  connection: 'online' | 'offline',
  llamadas: { versiones: number; guardar: number },
): EditorContext {
  return {
    t: docsT('es'),
    locale: 'es',
    kind: 'document',
    doc: { id: '3f2b6d1c-8a4e-4c1b-9d2e-5a6b7c8d9e0f', title: 'Acta' },
    title: 'Acta',
    save,
    connection,
    peers: [],
    peerCursors: [],
    versions: [{ id: 'v1', label: 'Antes del cierre', created_at: '2026-11-05T10:00:00Z' }],
    loadVersions: () => {
      llamadas.versiones++;
      return Promise.resolve();
    },
    saveNow: () => {
      llamadas.guardar++;
    },
    setTitle: () => undefined,
    exportAs: () => Promise.resolve(),
    soloLectura: false,
    esPropietario: true,
    sourceRef: '',
  } as unknown as EditorContext;
}

function montar(save: SaveState, connection: 'online' | 'offline' = 'online') {
  // La cabecera pregunta por la llamada en curso: aquí no hay ninguna.
  globalThis.fetch = (() => Promise.resolve(new Response('{}'))) as unknown as typeof fetch;
  const llamadas = { versiones: 0, guardar: 0 };
  document.body.innerHTML = '';
  render(<EditorHeader ctx={ctxDe(save, connection, llamadas)} />, document.body);
  const chip = [...document.querySelectorAll('button')].find((b) =>
    b.textContent?.includes(
      save === 'error' ? 'Error al guardar' : save === 'saving' ? 'Guardando' : 'Guardado',
    ),
  );
  return { chip, llamadas };
}

test('guardado: el chip abre el historial de versiones y lo pide', async () => {
  const { chip, llamadas } = montar('saved');
  expect(chip).toBeDefined();
  expect(chip!.getAttribute('aria-haspopup')).toBe('menu');
  expect(chip!.title).toBe('Historial de versiones');
  chip!.click();
  await tick();
  expect(llamadas.versiones).toBe(1);
  expect(document.body.textContent).toContain('Antes del cierre');
  expect(llamadas.guardar).toBe(0);
});

test('en error: el chip reintenta el guardado, sin abrir nada', async () => {
  const { chip, llamadas } = montar('error');
  expect(chip).toBeDefined();
  expect(chip!.title).toBe('Reintentar el guardado');
  expect(chip!.getAttribute('aria-haspopup')).toBeNull();
  chip!.click();
  await tick();
  expect(llamadas).toEqual({ versiones: 0, guardar: 1 });
});

test('sin red: el chip es texto, no un botón', () => {
  const { chip } = montar('saved', 'offline');
  expect(chip).toBeUndefined();
  expect(document.body.textContent).toContain('Guardado en este dispositivo');
});

/* Una región viva que se inserta ya con texto no la anuncia ningún lector: el estado
   del chip tiene que cambiar DENTRO del mismo nodo aria-live, también al cambiar de
   rama (menú de historial → botón de reintento → texto sin red). VISTO EN ROJO
   (2026-11-06) con el aria-live dentro de cada rama: el nodo de 'error' era otro. */
test('el anuncio del chip vive en un solo nodo aria-live que no se desmonta', async () => {
  const { llamadas } = montar('saving');
  const vivaDe = (texto: string): Element | undefined =>
    [...document.querySelectorAll('[aria-live]')].find((n) => n.textContent?.includes(texto));
  const antes = vivaDe('Guardando');
  expect(antes).toBeDefined();
  render(<EditorHeader ctx={ctxDe('error', 'online', llamadas)} />, document.body);
  await tick();
  expect(vivaDe('Error al guardar')).toBe(antes);
  render(<EditorHeader ctx={ctxDe('error', 'offline', llamadas)} />, document.body);
  await tick();
  expect(vivaDe('Guardado en este dispositivo')).toBe(antes);
  // Y una sola región dice el estado: dos anunciarían cada cambio dos veces.
  expect(
    [...document.querySelectorAll('[aria-live]')].filter((n) =>
      n.textContent?.includes('Guardado en este dispositivo'),
    ),
  ).toHaveLength(1);
});

/* En un teléfono (<768 px, modo móvil OnlyOffice) el desplegable del chip de historial se
   retira de la cabecera (`max-md:hidden`) para no desbordar un ancho de 320 px junto a
   Deshacer/Rehacer/Vista/Más; el historial vive en la hoja «Más» y el anuncio de estado
   sigue en el nodo `aria-live`. */
test('en un teléfono el desplegable del chip se retira para no desbordar 320 px', () => {
  const { chip } = montar('saved');
  const disparador = chip!.parentElement!;
  const desplegable = disparador.parentElement!;
  expect(desplegable.parentElement!.tagName).toBe('HEADER');
  expect(desplegable.className.split(/\s+/)).toContain('max-md:hidden');
});

/* Con cuatro personas en el documento y el botón de llamar, la cabecera en alemán se salía
   33 px a 768 y 51 a 1024: el chip no podía encoger por encima de `md`. Cede el título
   primero, y el chip después, en sus tres capas. La medida de verdad está en
   `test/e2e/accesibilidad-office.mjs` («la cabecera llena»). */
test('el chip encoge a cualquier ancho, y el título antes que él', () => {
  const { chip } = montar('saved');
  const capa = chip!.parentElement!;
  for (const e of [chip!, capa, capa.parentElement!]) {
    const clases = e.className.split(/\s+/);
    expect(clases).toContain('min-w-0');
    expect(clases).not.toContain('shrink-0');
  }
  expect(chip!.querySelector('.truncate')).not.toBeNull();
  const titulo = document.getElementById('editor-title-input')!;
  expect(titulo.className.split(/\s+/)).toContain('shrink-[999]');
});

// Un título que no cabe (en el teléfono le quedan ~40vw) acaba en puntos suspensivos
// mientras no se edita, en vez de cortarse a media letra. happy-dom no maqueta: se
// comprueba la clase que lo hace.
test('el título de la cabecera se corta con puntos suspensivos', () => {
  montar('saved');
  const titulo = document.getElementById('editor-title-input');
  expect(titulo).not.toBeNull();
  expect(titulo!.className).toContain('text-ellipsis');
});

/* Entre 768 y 1023 px la cabecera no cabe con los rótulos largos: en alemán, «Aus dem
   Dokument anrufen» (~200 px) y «Herunterladen» la sacaban de la pantalla 21 px en un
   iPad mini y 10 px en un Galaxy S24 apaisado (barrido móvil de producción del
   21-12-2026). Descargar se queda en icono por debajo de `lg`, y Llamar, por debajo de
   `xl`: a 1024 y con el dedo su rótulo se montaba sobre los avatares. El rótulo sigue para
   el lector de pantalla. happy-dom no maqueta: se comprueban las clases que lo hacen. */
test('donde no caben, Llamar y Descargar se quedan en icono sin perder el nombre', async () => {
  globalThis.fetch = (() =>
    Promise.resolve(
      new Response(JSON.stringify({ available: true, active: true, participants: [{ sub: 'a' }] })),
    )) as unknown as typeof fetch;
  const llamadas = { versiones: 0, guardar: 0 };
  const ctx = { ...ctxDe('saved', 'online', llamadas), t: docsT('de'), locale: 'de' };
  document.body.innerHTML = '';
  render(<EditorHeader ctx={ctx as unknown as EditorContext} />, document.body);
  /* El sondeo sale de un useEffect, que Preact deja para después del siguiente
     fotograma (requestAnimationFrame en happy-dom): dos vueltas de setTimeout(0) no
     bastaban siempre y el CI lo vio en rojo una vez (21-12-2026). Se espera a la
     respuesta, con tope. */
  const botonLlamar = (): Element | undefined =>
    [...document.querySelectorAll('header button')].find((b) =>
      b.getAttribute('title')?.startsWith(docsT('de')('call.join')),
    );
  for (let i = 0; i < 200 && !botonLlamar(); i++) await new Promise((r) => setTimeout(r, 5));
  const botones = [...document.querySelectorAll('header button')];
  const llamar = botonLlamar();
  expect(llamar).toBeDefined();
  expect(llamar!.querySelector('svg')).not.toBeNull();
  const rotulo = [...llamar!.querySelectorAll('span')].find((s) =>
    s.textContent?.startsWith(docsT('de')('call.join')),
  );
  expect(rotulo?.className.split(/\s+/)).toContain('max-xl:sr-only');
  // Con el dedo, el suelo de 44 px deja encoger un botón por debajo de su rótulo.
  expect(llamar!.className.split(/\s+/)).toContain('shrink-0');
  const descargar = botones.find((b) => b.getAttribute('title') === docsT('de')('header.download'));
  expect(descargar).toBeDefined();
  const rotuloDescarga = [...descargar!.querySelectorAll('span')].find(
    (s) => s.textContent === docsT('de')('header.download'),
  );
  expect(rotuloDescarga?.className.split(/\s+/)).toContain('max-lg:sr-only');
});
