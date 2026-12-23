/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * A qué página se ajusta el zoom cuando no todas miden lo mismo.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { docsT } from '../i18n';
import type { Contenido } from './api';
import { PdfApp } from './PdfApp';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
const tick = (ms = 30): Promise<void> => new Promise((r) => setTimeout(r, ms));
const PASO = 2000;
const contenido = (mas: Partial<Contenido> = {}) =>
  ({
    // Una carta, un plano, otra carta y una hoja muy alta.
    paginas: [
      [600, 800],
      [1200, 600],
      [600, 800],
      [500, 1500],
    ].map(([ancho, alto], i) => ({ numero: i + 1, ancho, alto, caja: [0, 0, ancho, alto] })),
    total: 4,
    permisos: { Imprimir: true, Modificar: true, Anotar: true },
    huella: {},
    ...mas,
  }) as unknown as Contenido;

let doc: Contenido;
let montado: HTMLElement;
let ventana: number;
let alCambiar: (() => void)[];
const deSerie = { fetch: globalThis.fetch, ResizeObserver: globalThis.ResizeObserver };
const MEDIDAS = ['clientWidth', 'clientHeight', 'scrollWidth', 'offsetTop', 'offsetHeight'];
const medidas = MEDIDAS.map(
  (k) => [k, Object.getOwnPropertyDescriptor(HTMLElement.prototype, k)] as const,
);
const medida = (k: string, de: (el: HTMLElement) => number) =>
  Object.defineProperty(HTMLElement.prototype, k, {
    configurable: true,
    get(this: HTMLElement) {
      return de(this);
    },
  });
const cont = () => montado.querySelector<HTMLElement>('[role="region"][data-herramienta]')!;

beforeEach(() => {
  localStorage.clear();
  [doc, ventana, alCambiar] = [contenido(), 648, []];
  const deLaVentana = (n: () => number) => (el: HTMLElement) =>
    el.hasAttribute('data-herramienta') ? n() : 0;
  medida(
    'clientWidth',
    deLaVentana(() => ventana),
  );
  medida(
    'clientHeight',
    deLaVentana(() => 648),
  );
  medida(
    'scrollWidth',
    deLaVentana(() => 2648),
  );
  medida('offsetTop', (el) => 24 + (Number(el.dataset.pagina ?? 1) - 1) * PASO);
  medida('offsetHeight', () => PASO - 24);
  globalThis.ResizeObserver = class {
    constructor(f: () => void) {
      alCambiar.push(f);
    }
    observe() {}
    unobserve() {}
    disconnect() {}
  } as unknown as typeof ResizeObserver;
  globalThis.fetch = (async (_: string, init?: RequestInit) => {
    const { op, paginas = '1' } = JSON.parse(String(init?.body ?? '{}')) as Record<string, string>;
    const [a, b = a] = paginas.split('-').map(Number) as [number, number?];
    const dibujos: Record<string, string> = {};
    for (let n = a; n <= b; n++) dibujos[n] = `<svg data-n="${n}"></svg>`;
    const cuerpo =
      op === 'contenido' ? doc : op === 'render' ? { paginas: dibujos } : { versions: [] };
    return new Response(JSON.stringify(cuerpo));
  }) as typeof fetch;
});
afterEach(() => {
  render(null, montado);
  document.body.innerHTML = '';
  Object.assign(globalThis, deSerie);
  for (const [k, d] of medidas) {
    if (d) Object.defineProperty(HTMLElement.prototype, k, d);
    else delete (HTMLElement.prototype as unknown as Record<string, unknown>)[k];
  }
});

async function abrir(): Promise<void> {
  montado = document.createElement('div');
  document.body.append(montado);
  render(<PdfApp path="/a.pdf" locale="es" autor="Ana" persona="ana" />, montado);
  for (let i = 0; i < 200 && !montado.querySelector('svg[data-n]'); i++) await tick(5);
  await tick();
  await pulsar(t('ribbon.tab.view'));
}
const pulsar = async (rotulo: string): Promise<void> => {
  [...document.querySelectorAll<HTMLButtonElement>('button')]
    .findLast((x) => (x.getAttribute('aria-label') ?? x.textContent?.trim()) === rotulo)!
    .click();
  await tick();
};
const hasta = async (n: number): Promise<void> => {
  cont().scrollTop = (n - 1) * PASO;
  cont().dispatchEvent(new Event('scroll'));
  await tick();
};
const zoom = (): number => {
  const hoja = montado.querySelector<HTMLElement>('[data-pagina="1"] > div')!;
  return Math.round((parseFloat(hoja.style.width) / doc.paginas[0]!.ancho) * 1000) / 1000;
};
/** Se vuelve a medir tras pintar: hay que darle tiempo. */
const zoomEs = async (cuanto: number): Promise<void> => {
  for (let i = 0; i < 100 && zoom() !== cuanto; i++) await tick(5);
  expect(zoom()).toBe(cuanto);
};
const AL_ANCHO = t('pdf.zoom.width');

test('el zoom se ajusta a la página que se ve al pedirlo, y leer las demás no lo cambia', async () => {
  await abrir();
  await zoomEs(1);
  await hasta(2);
  await tick(60);
  expect(zoom()).toBe(1);
  await pulsar(AL_ANCHO);
  await zoomEs(0.5);
  // Y se sigue en ella.
  expect(cont().scrollTop).toBe(PASO);
  await hasta(1);
  await tick(60);
  expect(zoom()).toBe(0.5);
  // Con otra ventana sigue siendo el de la suya.
  ventana = 348;
  alCambiar.forEach((f) => f());
  await zoomEs(0.25);
  await hasta(4);
  await pulsar(t('pdf.zoom.page'));
  await zoomEs(0.4);
});

test('girar y poner dos páginas también lo piden', async () => {
  await abrir();
  await hasta(3);
  await pulsar(t('pdf.view.twoUp'));
  await zoomEs(0.48);
  // La 2 va al lado de la 1: manda la más ancha de las dos.
  await hasta(1);
  await pulsar(AL_ANCHO);
  await zoomEs(0.24);
  await pulsar(t('pdf.view.twoUp'));
  await zoomEs(1);
  await hasta(4);
  await pulsar(t('pdf.view.rotate'));
  await zoomEs(0.4);
});

test('se abre ajustado a la página por la que se abre', async () => {
  doc = contenido({ apertura: { pagina: 1 } } as Partial<Contenido>);
  await abrir();
  await zoomEs(0.5);
});

test('un aviso de la ventana que llega tarde no deshace el zoom puesto a mano', async () => {
  await abrir();
  const antes = [...alCambiar];
  await pulsar(t('pdf.zoom.in'));
  const puesto = zoom();
  antes.forEach((f) => f());
  await tick();
  expect([puesto > 1, zoom()]).toEqual([true, puesto]);
});

test('lo ajustado queda en medio, también al volver a pedirlo', async () => {
  await abrir();
  expect(cont().scrollLeft).toBe(1000);
  cont().scrollLeft = 0;
  await hasta(3);
  expect(cont().scrollLeft).toBe(0);
  await pulsar(AL_ANCHO);
  expect([zoom(), cont().scrollLeft]).toEqual([1, 1000]);
  cont().scrollLeft = 0;
  await pulsar(t('pdf.page.next'));
  expect(cont().scrollLeft).toBe(1000);
  // Con el zoom a mano, lo que hay en medio sigue en medio, y no la hoja.
  cont().scrollLeft = 0;
  await pulsar(t('pdf.zoom.in'));
  expect(cont().scrollLeft).not.toBe(1000);
});

test('de dos en dos se sigue en la página que se miraba, y al volver también', async () => {
  const hojas = Array.from({ length: 9 }, (_, i) => ({ ...doc.paginas[0]!, numero: i + 1 }));
  doc = contenido({ paginas: hojas, total: 9 });
  // El sitio de cada una sale de su tamaño y de cuántas van por fila.
  const alto = () => hojas[0]!.alto * zoom();
  medida('offsetHeight', alto);
  medida('offsetTop', (el) => {
    const porFila = el.parentElement!.classList.contains('grid-cols-2') ? 2 : 1;
    return 24 + Math.floor((Number(el.dataset.pagina) - 1) / porFila) * (alto() + 24);
  });
  const hoja = (n: number) => cont().querySelector<HTMLElement>(`[data-pagina="${n}"]`)!;
  /** Cuánto de la 6 queda por encima de la ventana, y la página que dice la barra. */
  const donde = async () => {
    cont().dispatchEvent(new Event('scroll'));
    await tick();
    const barra = document.querySelector<HTMLInputElement>(
      `input[aria-label="${t('pdf.page.current')}"]`,
    )!;
    return [((cont().scrollTop - hoja(6).offsetTop) / alto()).toFixed(2), barra.value];
  };
  const mirar = async (parte: number) => {
    cont().scrollTop = hoja(6).offsetTop + parte * alto();
    await donde();
  };
  await abrir();
  await mirar(0.1);
  await pulsar(t('pdf.view.twoUp'));
  await zoomEs(0.48);
  expect(await donde()).toEqual(['0.10', '6']);
  await pulsar(t('pdf.view.twoUp'));
  await zoomEs(1);
  expect(await donde()).toEqual(['0.10', '6']);
  // Con lo dibujado por ancla, el navegador se llevaba después la página (medido en un móvil).
  expect(hoja(6).querySelector('[data-dibujo]')!.className).toContain('[overflow-anchor:none]');
  // Más abajo, al encoger, en medio de la ventana habría quedado ya la 7.
  await mirar(0.4);
  await pulsar(t('pdf.view.twoUp'));
  await zoomEs(0.48);
  expect(await donde()).toEqual(['0.16', '6']);
  // Y al hacer más ancha la ventana, que lo ajusta otra vez.
  await mirar(0.1);
  ventana = 1248;
  for (const f of alCambiar) f();
  await zoomEs(0.98);
  expect(await donde()).toEqual(['0.10', '6']);
  // Con el zoom a mano, que no cambia.
  await pulsar(t('pdf.view.twoUp'));
  await pulsar(t('pdf.zoom.out'));
  await mirar(0.2);
  await pulsar(t('pdf.view.twoUp'));
  expect(await donde()).toEqual(['0.20', '6']);
});
