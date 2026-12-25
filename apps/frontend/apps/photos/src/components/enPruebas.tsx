/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Montar una pantalla de Fotos en una prueba, con un servicio de mentira que apunta lo que
 * se le pide. Solo lo usan los `*.test.tsx`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, beforeAll } from 'bun:test';
import { render, type ComponentChild } from 'preact';
import { act } from 'preact/test-utils';
import type { SytueUser } from '@sytue/auth';
import { useT as traductor } from '../i18n/index.js';
import type { Foto } from '../client/photosApi.js';

export const t = traductor('es');
export const persona = {
  id: 'u1',
  name: 'Ana',
  email: 'ana@sytue.test',
} as unknown as SytueUser;

export const foto = (id: string, resto: Partial<Foto> = {}): Foto => ({
  id,
  name: `${id}.jpg`,
  contentType: 'image/jpeg',
  width: 400,
  height: 300,
  sizeBytes: 1000,
  favorite: false,
  takenAt: '2026-09-10T12:00:00Z',
  takenAtFromExif: true,
  driveFileId: '',
  ...resto,
});

export interface Pedido {
  metodo: string;
  ruta: string;
  cuerpo: unknown;
}

/** El DOM falso y el servicio, solo mientras corre el fichero que lo llama. */
export function pantallaDePrueba() {
  const servicio: {
    pedidos: Pedido[];
    /** Lo que contesta; `'falla'` es un 503. */
    contesta: (metodo: string, ruta: string, cuerpo: unknown) => unknown;
  } = { pedidos: [], contesta: () => ({}) };
  let registrado = false;
  let fetchOriginal: typeof fetch;
  let host: HTMLElement | null = null;
  beforeAll(() => {
    if (typeof document === 'undefined') {
      GlobalRegistrator.register({ url: 'https://acme.photos.sytue.test/' });
      registrado = true;
    }
    fetchOriginal = globalThis.fetch;
    globalThis.fetch = ((entrada: RequestInfo | URL, init?: RequestInit) => {
      const url = new URL(
        entrada instanceof Request ? entrada.url : entrada.toString(),
        'https://acme.photos.sytue.test/',
      );
      const metodo = init?.method ?? 'GET';
      const cuerpo =
        typeof init?.body === 'string' ? (JSON.parse(init.body) as unknown) : undefined;
      const ruta = decodeURIComponent(url.pathname + url.search);
      servicio.pedidos.push({ metodo, ruta, cuerpo });
      const r = servicio.contesta(metodo, ruta, cuerpo);
      return Promise.resolve(
        r === 'falla' ? new Response('{"message":"no"}', { status: 503 }) : Response.json(r ?? {}),
      );
    }) as unknown as typeof fetch;
  });
  const desmontar = () => {
    if (host) {
      const h = host;
      void act(() => render(null, h));
      h.remove();
    }
    host = null;
  };
  afterEach(() => {
    desmontar();
    servicio.pedidos = [];
    localStorage.clear();
    sessionStorage.clear();
    window.history.replaceState(null, '', '/');
  });
  afterAll(async () => {
    globalThis.fetch = fetchOriginal;
    if (registrado) await GlobalRegistrator.unregister();
  });
  return {
    servicio,
    /** Los pedidos de un método, solo con lo que cuelga de la API. */
    pedidos: (metodo: string) =>
      servicio.pedidos
        .filter((p) => p.metodo === metodo && p.ruta.includes('/api/v1/'))
        .map((p) => p.ruta.split('/api/v1')[1])
        // La presencia es de la Sytue Shell.
        .filter((ruta) => ruta !== '/presence'),
    montar: async (nodo: ComponentChild) => {
      desmontar();
      host = document.createElement('div');
      document.body.appendChild(host);
      const h = host;
      void act(() => render(nodo, h));
      await calma();
      // Bajo carga en el runner, el fetch de prueba y el segundo pintado pueden pasar de
      // 15 ms: esperar a que se retire el esqueleto antes de seguir con las comprobaciones.
      for (let i = 0; i < 200 && h.querySelector('[data-esqueleto]'); i++) {
        await calma(10);
      }
    },
  };
}

export const calma = (ms = 15) => act(() => new Promise<void>((r) => setTimeout(r, ms)));

const rotuloDe = (e: Element) => (e.getAttribute('aria-label') ?? e.textContent ?? '').trim();

/** El ÚLTIMO botón, entrada de menú o enlace con ese rótulo: el del diálogo de encima. */
export function mando(rotulo: string | RegExp): HTMLElement {
  const m = [
    ...document.querySelectorAll<HTMLElement>('button, a, [role="menuitem"], [role="slider"]'),
  ].findLast((x) =>
    typeof rotulo === 'string' ? rotuloDe(x) === rotulo : rotulo.test(rotuloDe(x)),
  );
  if (!m) throw new Error(`no hay mando «${String(rotulo)}»`);
  return m;
}
export const hayMando = (rotulo: string): boolean =>
  [...document.querySelectorAll('button, a, [role="menuitem"]')].some(
    (x) => rotuloDe(x) === rotulo,
  );
export const pulsar = async (que: string | RegExp | HTMLElement | null | undefined) => {
  const el = typeof que === 'string' || que instanceof RegExp ? mando(que) : que;
  if (!el) throw new Error('no está lo que hay que pulsar');
  void act(() => el.click());
  await calma();
};
export const tecla = async (
  key: string,
  mas: KeyboardEventInit = {},
  donde: EventTarget = document.body,
) => {
  const e = new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true, ...mas });
  void act(() => {
    donde.dispatchEvent(e);
  });
  await calma();
  return e;
};
export const escribir = async (campo: HTMLInputElement | null, texto: string) => {
  if (!campo) throw new Error('no está el campo');
  void act(() => {
    campo.value = texto;
    campo.dispatchEvent(new Event('input', { bubbles: true }));
  });
  await calma();
};
/** Contesta a la pregunta abierta (`usePrompt`). */
export const responder = async (texto: string, aceptar: string) => {
  await escribir(document.querySelector<HTMLInputElement>('#sytue-prompt'), texto);
  await pulsar(aceptar);
};
export const enPantalla = (): string => document.body.textContent ?? '';
/** Los ids de las fotos de las teselas, en su orden. */
export const teselas = (): string[] =>
  [...document.querySelectorAll<HTMLElement>('[data-foto-tesela]')].map(
    (e) => e.dataset.fotoTesela ?? '',
  );
export const tesela = (id: string) =>
  document.querySelector<HTMLElement>(`[data-foto-tesela="${id}"]`);
