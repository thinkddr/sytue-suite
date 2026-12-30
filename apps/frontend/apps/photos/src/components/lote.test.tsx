/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se hace con varias fotos a la vez, montado de verdad y con un servicio de
 * mentira que falla a propósito: lo que no sale se queda marcado y se puede repetir.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, beforeAll, expect, test } from 'bun:test';
import { render, type ComponentChild } from 'preact';
import { act } from 'preact/test-utils';
import type { SytueUser } from '@sytue/auth';
import { useT as traductor } from '../i18n/index.js';
import type { Foto } from '../client/photosApi.js';
import { AlbumView } from './AlbumView.js';
import { AnyadirAlAlbum } from './AnyadirAlAlbum.js';
import { Comparar } from './Comparar.js';
import { Visor } from './Visor.js';

let registrado = false;
let fetchOriginal: typeof fetch;
/** Lo que se pidió, y quién contesta. */
let pedidos: { metodo: string; ruta: string; cuerpo: unknown }[] = [];
let contesta: (metodo: string, ruta: string, cuerpo: unknown) => unknown = () => ({});

beforeAll(() => {
  if (typeof document === 'undefined') {
    GlobalRegistrator.register({ url: 'https://acme.photos.sytue.test/' });
    registrado = true;
  }
  fetchOriginal = globalThis.fetch;
  globalThis.fetch = (async (entrada: RequestInfo | URL, init?: RequestInit) => {
    const url = new URL(
      entrada instanceof Request ? entrada.url : entrada.toString(),
      'https://acme.photos.sytue.test/',
    );
    const metodo = init?.method ?? 'GET';
    const cuerpo = typeof init?.body === 'string' ? (JSON.parse(init.body) as unknown) : undefined;
    const ruta = decodeURIComponent(url.pathname + url.search);
    pedidos.push({ metodo, ruta, cuerpo });
    const r = contesta(metodo, ruta, cuerpo);
    return r === 'falla'
      ? new Response('{"message":"no"}', { status: 503 })
      : Response.json(r ?? {});
  }) as unknown as typeof fetch;
});
afterAll(async () => {
  globalThis.fetch = fetchOriginal;
  if (registrado) await GlobalRegistrator.unregister();
});

const t = traductor('es');
const persona = { id: 'u1', name: 'Ana', email: 'ana@sytue.test' } as unknown as SytueUser;
const foto = (id: string, resto: Partial<Foto> = {}): Foto =>
  ({
    id,
    name: `${id}.jpg`,
    width: 400,
    height: 300,
    sizeBytes: 1000,
    favorite: false,
    takenAt: '2026-09-10T12:00:00Z',
    takenAtFromExif: true,
    ...resto,
  }) as unknown as Foto;

let host: HTMLElement;
afterEach(() => {
  act(() => render(null, host));
  host.remove();
  pedidos = [];
});
const calma = () => act(async () => void (await new Promise((r) => setTimeout(r, 15))));
async function montar(nodo: ComponentChild): Promise<void> {
  host = document.createElement('div');
  document.body.appendChild(host);
  act(() => render(nodo, host));
  await calma();
}
const boton = (rotulo: string | RegExp): HTMLButtonElement => {
  const b = [...document.querySelectorAll<HTMLButtonElement>('button')].find((x) => {
    const suyo = (x.getAttribute('aria-label') ?? x.textContent ?? '').trim();
    return typeof rotulo === 'string' ? suyo === rotulo : rotulo.test(suyo);
  });
  if (!b) throw new Error(`no hay botón «${String(rotulo)}»`);
  return b;
};
const pulsar = async (rotulo: string | RegExp) => {
  act(() => boton(rotulo).click());
  await calma();
};
/** «Seleccionar», que está en el menú de la cabecera. */
const seleccionar = async () => {
  await pulsar(t('gallery.options'));
  await pulsar(t('gallery.select'));
};
const teselas = () => [...document.querySelectorAll<HTMLButtonElement>('ul.filas button[title]')];
const marcadas = () =>
  teselas()
    .filter((b) => b.getAttribute('aria-pressed') === 'true')
    .map((b) => b.title);

test('álbum: quitar varias deja marcada la que falla, y repetir solo pide esa', async () => {
  let falla = true;
  contesta = (metodo, ruta) => {
    if (metodo === 'DELETE') return falla && ruta.endsWith('/b') ? 'falla' : {};
    if (ruta.endsWith('/assets')) return { items: ['a', 'b', 'c'].map((x) => foto(x)) };
    return { id: 'al1', title: 'Playa', count: 3 };
  };
  await montar(<AlbumView locale="es" id="al1" user={persona} hubBaseUrl="" />);
  await seleccionar();
  await pulsar(t('gallery.selectAll'));
  expect(marcadas()).toHaveLength(3);
  await pulsar(t('albums.remove'));
  expect(pedidos.filter((p) => p.metodo === 'DELETE')).toHaveLength(3);
  expect(teselas().map((b) => b.title)).toEqual(['b.jpg']);
  expect(marcadas()).toEqual(['b.jpg']);

  falla = false;
  pedidos = [];
  await pulsar(t('albums.remove'));
  expect(pedidos.filter((p) => p.metodo === 'DELETE').map((p) => p.ruta.slice(-2))).toEqual(['/b']);
  // Y vacío, el álbum ofrece añadir.
  expect(document.body.textContent).toContain(t('album.empty'));
});

test('álbum: invertir la selección, y el peso de lo marcado', async () => {
  contesta = (_, ruta) =>
    ruta.endsWith('/assets')
      ? { items: [foto('a'), foto('b', { sizeBytes: 5_000_000 }), foto('c')] }
      : { id: 'al1', title: 'Playa', count: 3 };
  await montar(<AlbumView locale="es" id="al1" user={persona} hubBaseUrl="" />);
  await seleccionar();
  act(() => teselas()[0]?.click());
  await pulsar(t('gallery.more'));
  const invertir = [...document.querySelectorAll<HTMLElement>('[role="menuitem"]')].find(
    (m) => m.textContent?.trim() === t('gallery.invertSelection'),
  );
  act(() => invertir?.click());
  await calma();
  expect(marcadas()).toEqual(['b.jpg', 'c.jpg']);
  expect(document.body.textContent).toMatch(/5(,0)?\sMB|4,8\sMB/);
});

test('añadir al álbum: las de dentro no se marcan y, si una tanda falla, el resto sigue', async () => {
  const todas = Array.from({ length: 150 }, (_, i) => foto(`f${i}`));
  let tandas = 0;
  contesta = (metodo, ruta) => {
    if (metodo === 'POST') return ++tandas === 2 ? 'falla' : {};
    return ruta.includes('timeline') ? { items: todas } : {};
  };
  const entradas: number[] = [];
  let cerrado = 0;
  await montar(
    <AnyadirAlAlbum
      t={t}
      locale="es"
      album={{ id: 'al1', title: 'Playa' }}
      dentro={new Set(['f0'])}
      alCerrar={() => cerrado++}
      alAnyadir={(n) => {
        entradas.push(n);
      }}
    />,
  );
  const filas = [...document.querySelectorAll<HTMLButtonElement>('ul.filas li button')];
  act(() => filas[0]?.click());
  expect(boton(t('album.addPhotosConfirm', { count: 0 })).disabled).toBe(true);
  act(() => filas[1]?.click());
  act(() => {
    filas[149]?.dispatchEvent(new MouseEvent('click', { bubbles: true, shiftKey: true }));
  });
  await pulsar(t('album.addPhotosConfirm', { count: 149 }));
  expect(entradas).toEqual([100]);
  expect(cerrado).toBe(0);
  await pulsar(t('album.addPhotosConfirm', { count: 49 }));
  expect(entradas).toEqual([100, 49]);
  expect(cerrado).toBe(1);
  const ids = pedidos
    .filter((p) => p.metodo === 'POST')
    .map((p) => Object.values(p.cuerpo as Record<string, string[]>)[0]!.length);
  expect(ids).toEqual([100, 49, 49]);
});

test('comparar tres: la que se queda se mide con la siguiente y solo al final sobra algo', async () => {
  contesta = () => ({});
  const fin: string[][] = [];
  await montar(
    <Comparar
      t={t}
      locale="es"
      fotos={[foto('a'), foto('b'), foto('c')]}
      alCerrar={() => undefined}
      alQuedarse={(e, s) => fin.push([e.id, ...s.map((f) => f.id)])}
    />,
  );
  const quedarse = (i: number) =>
    act(() =>
      [...document.querySelectorAll<HTMLButtonElement>('button')]
        .filter((b) => b.textContent?.trim() === t('dup.keep'))
        [i]?.click(),
    );
  const vistas = () =>
    [...document.querySelectorAll('[role=dialog] img')].map((i) => i.getAttribute('alt'));
  act(() => boton(t('compare.zoomIn')).click());
  // El mismo encuadre en las dos: es lo que hace que se pueda comparar.
  const estilos = [...document.querySelectorAll<HTMLElement>('[role=dialog] img')].map(
    (i) => i.style.cssText,
  );
  expect(estilos[0]).toContain('scale(1.5)');
  expect(estilos[1]).toBe(estilos[0]!);
  quedarse(1);
  expect(fin).toEqual([]);
  expect(vistas()).toEqual(['c.jpg', 'b.jpg']);
  quedarse(0);
  expect(fin).toEqual([['c', 'a', 'b']]);
});

test('etiquetas: se guarda sobre lo que hay AHORA, sin pisar lo que añadió otro', async () => {
  contesta = (metodo, ruta) => {
    if (metodo === 'GET' && ruta.endsWith('/assets/f1'))
      return foto('f1', { description: 'La cala', tags: ['mar', 'de-otro'] });
    return {};
  };
  await montar(
    <Visor
      persona="u1"
      foto={foto('f1', { description: '', tags: ['mar'] })}
      t={t}
      locale="es"
      onClose={() => undefined}
      onDescribe={() => undefined}
    />,
  );
  await pulsar(t('viewer.info'));
  const campo = document.querySelector<HTMLInputElement>(
    `input[aria-label="${t('viewer.addTag')}"]`,
  )!;
  act(() => {
    campo.value = '#verano';
    campo.dispatchEvent(new Event('input', { bubbles: true }));
  });
  act(() => {
    campo.closest('form')?.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
  });
  await calma();
  const puesto = pedidos.find((p) => p.metodo === 'PUT')?.cuerpo as {
    description: string;
    tags: string[];
  };
  expect(puesto).toEqual({ description: 'La cala', tags: ['mar', 'de-otro', 'verano'] });
  expect(document.body.textContent).toContain(t('viewer.tagsMerged'));
});
