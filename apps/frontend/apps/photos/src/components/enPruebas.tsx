/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Montar una pantalla de Fotos en una prueba, con un servicio de mentira que apunta lo que
 * se le pide. Solo lo usan los `*.test.tsx`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, beforeAll, beforeEach } from 'bun:test';
import { render, type ComponentChild } from 'preact';
import { act } from 'preact/test-utils';
import type { SytueUser } from '@sytue/auth';
import { useT as traductor } from '../i18n/index.js';
import type { Foto } from '../client/photosApi.js';
import { baseOcupada } from '../lib/baseDePrueba.js';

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
        r instanceof Response
          ? r
          : r === 'falla'
            ? new Response('{"message":"no"}', { status: 503 })
            : Response.json(r ?? {}),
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

/**
 * happy-dom no pinta: el lienzo devuelve los grises que se le digan, uno por píxel, y una foto
 * se abre de 400 × 300 o no se abre.
 */
export function lienzoDePrueba() {
  const lienzo: {
    grises: number[];
    abre: boolean;
    /** Se le dice cada `drawImage`. */
    alDibujar: (...de: unknown[]) => void;
  } = { grises: [], abre: true, alDibujar: () => undefined };
  let contexto: unknown;
  let mapaDeBits: unknown;
  const global = globalThis as unknown as { createImageBitmap: unknown };
  beforeAll(() => {
    const pro = HTMLCanvasElement.prototype as unknown as { getContext: unknown };
    contexto = pro.getContext;
    pro.getContext = (tipo: string) =>
      tipo === '2d'
        ? new Proxy(
            {},
            {
              get: (_, que) =>
                que === 'getImageData'
                  ? () => ({
                      data: Uint8ClampedArray.from(lienzo.grises.flatMap((g) => [g, g, g, 255])),
                      width: lienzo.grises.length,
                      height: 1,
                    })
                  : que === 'measureText'
                    ? () => ({ width: 500 })
                    : que === 'drawImage'
                      ? (...de: unknown[]) => lienzo.alDibujar(...de)
                      : () => undefined,
              set: () => true,
            },
          )
        : null;
    mapaDeBits = global.createImageBitmap;
    global.createImageBitmap = () =>
      lienzo.abre
        ? Promise.resolve({ width: 400, height: 300, close: () => undefined })
        : Promise.reject(new Error('no es una imagen'));
  });
  beforeEach(() => {
    lienzo.grises = [0, 128, 255];
    lienzo.abre = true;
    lienzo.alDibujar = () => undefined;
  });
  afterAll(() => {
    global.createImageBitmap = mapaDeBits;
    if (typeof HTMLCanvasElement !== 'undefined')
      (HTMLCanvasElement.prototype as unknown as { getContext: unknown }).getContext = contexto;
  });
  return lienzo;
}

export const puntero = (
  tipo: string,
  x: number,
  y: number,
  donde: Element,
  teclas: PointerEventInit = {},
): void =>
  void act(
    () =>
      void donde.dispatchEvent(
        new PointerEvent(tipo, {
          clientX: x,
          clientY: y,
          pointerId: 1,
          isPrimary: true,
          button: 0,
          bubbles: true,
          cancelable: true,
          ...teclas,
        }),
      ),
  );
export const arrastrar = async (
  de: readonly [number, number],
  a: readonly [number, number],
  donde: Element,
  /** Con el puntero ya en su sitio y sin soltar. */
  alLlegar: () => void = () => undefined,
  /** Las que ya están pulsadas al empezar y las que lo están al llegar. */
  [alPulsar, alMover]: readonly [PointerEventInit?, PointerEventInit?] = [],
) => {
  puntero('pointerdown', ...de, donde, alPulsar);
  puntero('pointermove', ...a, donde, alMover);
  alLlegar();
  puntero('pointerup', ...a, donde, alMover);
  await calma();
};
export const tocar = async (en: readonly [number, number], donde: Element) => {
  puntero('pointerdown', ...en, donde);
  puntero('pointerup', ...en, donde);
  await calma();
};
/** La caja de la foto en la mesa, de 400 × 300. */
export const mesa = () => {
  const el = document.querySelector('canvas')!.parentElement!;
  el.getBoundingClientRect = () => new DOMRect(0, 0, 400, 300);
  return el;
};

const pasan = (ms: number) => new Promise<void>((r) => setTimeout(r, ms));
/** Pasa ese rato y, con la máquina cargada, el que haga falta para que acabe lo que se guarda. */
export const calma = (ms = 15) =>
  act(async () => {
    await pasan(ms);
    while (baseOcupada()) {
      await pasan(0);
      await pasan(0); // lo que se pida al acabar
    }
  });

const rotuloDe = (e: Element) => (e.getAttribute('aria-label') ?? e.textContent ?? '').trim();

/** El ÚLTIMO botón, entrada de menú o enlace con ese rótulo: el del diálogo de encima. */
export function mando(rotulo: string | RegExp): HTMLElement {
  const m = [
    ...document.querySelectorAll<HTMLElement>(
      'button, a, summary, [role="menuitem"], [role="slider"]',
    ),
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
/** Elige en la lista de un panel, por su rótulo: la última, o la de `dentro`. */
export const elegirEn = async (rotulo: string, valor: string, dentro: ParentNode = document) => {
  const s = [...dentro.querySelectorAll('select')].findLast(
    (x) =>
      (dentro !== document || x.closest('aside')) &&
      document.querySelector(`label[for="${x.id}"]`)?.textContent === rotulo,
  );
  if (!s) throw new Error(`no hay lista «${rotulo}»`);
  void act(() => {
    s.value = valor;
    s.dispatchEvent(new Event('change', { bubbles: true }));
  });
  await calma();
};
export const deslizar = async (id: string, valor: number) => {
  const d = document.getElementById(id) as HTMLInputElement | null;
  if (!d) throw new Error(`no hay deslizador «${id}»`);
  void act(() => {
    d.value = String(valor);
    d.dispatchEvent(new Event('input', { bubbles: true }));
  });
  await calma();
};
/** Contesta a la pregunta abierta (`usePrompt`). */
export const responder = async (texto: string, aceptar: string) => {
  await escribir(document.querySelector<HTMLInputElement>('#sytue-prompt'), texto);
  await pulsar(aceptar);
};
/** El sitio de una forma dibujada recta en la foto de 400 × 300, en partes de ella. */
export const cajaDeForma = ({ x, y, ancho, estirar }: Readonly<Record<string, number>> = {}) => {
  const [w, h] = [ancho!, (ancho! * estirar! * 400) / 300];
  const seis = (v: number) => Math.round(v * 1e6) / 1e6;
  return { x: seis(x! - w / 2), y: seis(y! - h / 2), ancho: seis(w), alto: seis(h) };
};

export const enPantalla = (): string => document.body.textContent ?? '';
/** Los ids de las fotos de las teselas, en su orden. */
export const teselas = (): string[] =>
  [...document.querySelectorAll<HTMLElement>('[data-foto-tesela]')].map(
    (e) => e.dataset.fotoTesela ?? '',
  );
export const tesela = (id: string) =>
  document.querySelector<HTMLElement>(`[data-foto-tesela="${id}"]`);
