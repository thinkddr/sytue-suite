/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * A qué página se ajusta el zoom cuando no todas miden lo mismo, y ampliar lo que se dibuja.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, describe, expect, test } from 'bun:test';
import { render } from 'preact';
import { docsT } from '../i18n';
import type { Contenido } from './api';
import { PdfApp } from './PdfApp';
import { PASO_DE_ZOOM, ZOOM_MAXIMO } from './visor';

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
const MEDIDAS = [
  'clientWidth',
  'clientHeight',
  'scrollWidth',
  'offsetTop',
  'offsetHeight',
  'offsetLeft',
  'offsetWidth',
];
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

describe('al contenido, sin márgenes', () => {
  const [Imagen, pinta] = [globalThis.Image, HTMLCanvasElement.prototype.getContext];
  /** Lo que tiene dibujado cada página: x, y, ancho y alto, en puntos. */
  let tinta: Record<number, [number, number, number, number]>;
  let miradas: number;
  /** Qué pasa al dibujarlas: salen, no se puede o siguen en ello. */
  let dibujar: 'onload' | 'onerror' | 'nada';
  beforeEach(() => {
    [miradas, dibujar] = [0, 'onload'];
    tinta = { 1: [100, 200, 300, 40], 2: [200, 100, 100, 300], 3: [60, 0, 480, 800] };
    globalThis.Image = class {
      onload?: () => void;
      onerror?: () => void;
      n = 0;
      set src(url: string) {
        this.n = Number(/data-n="(\d+)"/.exec(atob(url.split(',')[1]!))![1]);
        if (dibujar !== 'nada') setTimeout(() => this[dibujar as 'onload']?.());
      }
    } as unknown as typeof Image;
    HTMLCanvasElement.prototype.getContext = function (this: HTMLCanvasElement) {
      let n = 0;
      let papel = 0; // sin pintarlo es negro y transparente
      return {
        fillStyle: '',
        fillRect() {
          if (this.fillStyle === '#ffffff') papel = 255;
        },
        drawImage: (imagen: { n: number }) => (n = imagen.n),
        getImageData: (_: number, __: number, w: number, h: number) => {
          miradas++;
          const data = new Uint8ClampedArray(w * h * 4).fill(papel);
          const [x, y, ancho, alto] = tinta[n] ?? [0, 0, 0, 0];
          const escala = w / doc.paginas[n - 1]!.ancho;
          for (let f = y * escala; f < (y + alto) * escala; f++)
            data.fill(0, (f * w + x * escala) * 4, (f * w + (x + ancho) * escala) * 4);
          return { data };
        },
      };
    } as unknown as typeof pinta;
    medida('offsetWidth', (el) =>
      el.dataset.pagina ? doc.paginas[Number(el.dataset.pagina) - 1]!.ancho * zoom() : 0,
    );
    medida('offsetLeft', (el) => (el.dataset.pagina ? 24 : 0));
  });
  afterEach(() => {
    globalThis.Image = Imagen;
    HTMLCanvasElement.prototype.getContext = pinta;
  });
  const pedir = async (rotulo: string): Promise<void> => {
    document
      .querySelector<HTMLElement>(`button[aria-label^="${t('pdf.ribbon.group.zoom')}: "]`)!
      .click();
    await tick();
    [...document.querySelectorAll<HTMLElement>('[role="menuitemradio"]')]
      .find((x) => x.textContent === rotulo)!
      .click();
    await tick();
  };
  const elegido = async (): Promise<string[]> => {
    const boton = `button[aria-label^="${t('pdf.ribbon.group.zoom')}: "]`;
    document.querySelector<HTMLElement>(boton)!.click();
    await tick();
    const puestos = [...document.querySelectorAll('[role="menuitemradio"][aria-checked="true"]')];
    document.querySelector<HTMLElement>(boton)!.click();
    await tick();
    return puestos.map((x) => x.textContent!);
  };
  const AL_CONTENIDO = t('pdf.zoom.visible');

  test('lo que tiene la página ocupa la ventana y queda en medio, también girada', async () => {
    await abrir();
    expect(await elegido()).toEqual([AL_ANCHO]);
    await pedir(AL_CONTENIDO);
    await zoomEs(2); // 600 para los 300 que tiene
    // De 100 a 400: su mitad está 50 a la izquierda de la de la página.
    expect(cont().scrollLeft).toBe(24 + 250 * 2 - 324);
    expect([await elegido(), miradas]).toEqual([[AL_CONTENIDO], 1]);
    // Ni lo que se añada después en el margen, hasta que se vuelva a pedir.
    tinta[1] = [0, 200, 400, 40];
    alCambiar.forEach((f) => f());
    await tick();
    expect(zoom()).toBe(2);
    await pedir(AL_CONTENIDO);
    await zoomEs(1.5);
    tinta[1] = [100, 200, 300, 40];
    // Leer las demás no lo cambia; pedirlo en otra, sí.
    await hasta(3);
    expect(zoom()).toBe(1.5);
    await pedir(AL_CONTENIDO);
    await zoomEs(1.25);
    expect(cont().scrollLeft).toBe(24 + 300 * 1.25 - 324);
    // La 4 está en blanco: al ancho.
    await hasta(4);
    await pedir(AL_CONTENIDO);
    await zoomEs(1.2);
    await hasta(1);
    await pedir(AL_CONTENIDO);
    await zoomEs(2);
    // Girada a la derecha, lo que ocupa a lo ancho es lo que ocupaba a lo alto: de 560 a 600 (40 pt → zoom 15).
    await pulsar(t('pdf.view.rotate'));
    await zoomEs(15);
    expect(cont().scrollLeft).toBe(24 + 300 * 15 + (580 - 400) * 15 - 324);
    await pedir('6400 %');
    const tope = Math.round(ZOOM_MAXIMO * 1000) / 1000;
    await zoomEs(tope);
    await pulsar(t('pdf.zoom.in')); // no hay más allá del 6400 %
    expect(zoom()).toBe(tope);
  });

  test('de dos en dos, desde donde empieza una hasta donde acaba la otra', async () => {
    const cartas = [1, 2, 3].map((numero) => ({ ...doc.paginas[0]!, numero }));
    doc = contenido({ paginas: cartas, total: 3 });
    tinta = { 1: [100, 200, 300, 40], 2: [60, 0, 240, 800], 3: [0, 0, 150, 10] };
    medida('offsetLeft', (el) =>
      el.dataset.pagina === '2' ? 48 + 600 * zoom() : el.dataset.pagina ? 24 : 0,
    );
    await abrir();
    await pulsar(t('pdf.view.twoUp'));
    await zoomEs(0.48);
    ventana = 872;
    await pedir(AL_CONTENIDO);
    await zoomEs(1); // 500 de una y 300 de la otra, más el hueco
    expect(cont().scrollLeft).toBe((24 + 100 + (48 + 600 + 300) - 872) / 2);
    // La última va sola.
    await hasta(3);
    await pedir(AL_CONTENIDO);
    await zoomEs(5.493);
  });

  test('en cuatro se ajusta la que se mira, y queda en medio aunque el zoom se suelte', async () => {
    await abrir();
    const como = document.querySelector<HTMLSelectElement>('[data-division] select')!;
    como.value = 'cuatro';
    como.dispatchEvent(new Event('change', { bubbles: true }));
    await tick(60);
    // Con el mismo zoom que había, también.
    const antes = zoom();
    const cabe = 600 / antes;
    tinta[1] = [0, 200, cabe, 40];
    await pedir(AL_CONTENIDO);
    await tick(60);
    expect([zoom(), cont().scrollLeft]).toEqual([antes, 24 + (cabe / 2) * antes - 324]);
    tinta[1] = [100, 200, 300, 40];
    await pedir(AL_CONTENIDO);
    await zoomEs(2);
    expect(cont().scrollLeft).toBe(24 + 250 * 2 - 324);
    expect(await elegido()).toEqual(['150 %']);
  });

  test('del menú, un zoom puesto; y el tamaño real es el de la hoja de verdad', async () => {
    await abrir();
    await pedir(`100 % · ${t('pdf.initial.actual')}`);
    await zoomEs(1.333); // 96 píxeles por pulgada
    expect(await elegido()).toEqual([`100 % · ${t('pdf.initial.actual')}`]);
    await pulsar(t('pdf.zoom.in'));
    await zoomEs(1.467); // 110 %
    expect(await elegido()).toEqual([]);
  });

  test('de una hoja grande, y al ancho si no se puede dibujar', async () => {
    doc = contenido({ paginas: [{ ...doc.paginas[0]!, ancho: 1200, alto: 1600 }], total: 1 });
    tinta[1] = [200, 400, 400, 40];
    await abrir();
    await zoomEs(0.5);
    await pedir(AL_CONTENIDO);
    await zoomEs(1.5);
    // Mientras no se sabe lo que tiene, no se mueve nada.
    [dibujar, cont().scrollLeft] = ['nada', 7];
    await pedir(AL_CONTENIDO);
    expect([zoom(), cont().scrollLeft]).toEqual([1.5, 7]);
    dibujar = 'onerror';
    await pedir(AL_CONTENIDO);
    await zoomEs(0.5);
  });

  test('se recuerda, y se mide al abrir', async () => {
    localStorage.setItem(
      'sytue.docs.ana.pdfSitios',
      JSON.stringify([{ documento: '/a.pdf', pagina: 3, ajuste: 'contenido', zoom: 1 }]),
    );
    await abrir();
    await zoomEs(1.25);
  });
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

test('al girar la vista cada ventana sigue en su página, y al volver a ponerla recta también', async () => {
  const [carta, plano] = doc.paginas as [(typeof doc.paginas)[0], (typeof doc.paginas)[0]];
  const hojas = Array.from({ length: 9 }, (_, i) => ({
    ...(i % 3 ? carta : plano),
    numero: i + 1,
  }));
  doc = contenido({ paginas: hojas, total: 9 });
  // Lo que ocupa cada una, girada o no, con el zoom de su ventana.
  const alto = (el: HTMLElement) => {
    const { transform, width, height } = el.querySelector('div')!.style;
    return parseFloat(/rotate\((90|270)deg\)/.test(transform) ? width : height);
  };
  const suyas = (v: HTMLElement) => [...v.querySelectorAll<HTMLElement>('[data-pagina]')];
  const cima = (el: HTMLElement) => {
    const todas = suyas(el.closest('[data-herramienta]')!);
    return todas.slice(0, todas.indexOf(el)).reduce((y, x) => y + alto(x) + 24, 24);
  };
  medida('clientHeight', (el) => (el.dataset.herramienta === undefined ? 0 : 200));
  medida('offsetHeight', (el) => (el.dataset.pagina ? alto(el) : 0));
  medida('offsetTop', (el) =>
    el.closest('[data-herramienta]') && el.dataset.pagina ? cima(el) : 0,
  );
  const ventanas = () => [...document.querySelectorAll<HTMLElement>('[data-herramienta]')];
  const mirar = async (v: HTMLElement, n: number, parte: number) => {
    v.scrollTop = cima(suyas(v)[n - 1]!) + parte * alto(suyas(v)[n - 1]!);
    v.dispatchEvent(new Event('scroll'));
    await tick();
  };
  /** Cuánto queda por encima de la ventana de la página que tiene en medio, y cuál es. */
  const donde = (v: HTMLElement) => {
    const medio = v.scrollTop + v.clientHeight / 2;
    const el = suyas(v).find((x) => cima(x) <= medio && cima(x) + alto(x) >= medio)!;
    return `${el.dataset.pagina} ${((v.scrollTop - cima(el)) / alto(el)).toFixed(2)}`;
  };
  await abrir();
  const division = document.querySelector<HTMLSelectElement>('[data-division] select')!;
  division.value = 'lados';
  division.dispatchEvent(new Event('change', { bubbles: true }));
  await tick();
  const [una, otra] = ventanas() as [HTMLElement, HTMLElement];
  await mirar(una, 6, 0.1);
  await mirar(otra, 3, 0.2);
  expect([donde(una), donde(otra)]).toEqual(['6 0.10', '3 0.20']);
  for (let i = 0; i < 4; i++) {
    await pulsar(t('pdf.view.rotate'));
    await tick(60);
    expect([donde(una), donde(otra)]).toEqual(['6 0.10', '3 0.20']);
  }
  expect(una.querySelector('div')!.style.transform).toBe('');
});

test('en cuatro se sigue con el zoom que había, y se ajusta a la activa, una vez', async () => {
  await abrir();
  await zoomEs(1);
  // Las hojas miden según su zoom, y las que no son la activa son más estrechas.
  const largo = (el: HTMLElement) => {
    const hoja = el.firstElementChild as HTMLElement;
    return (
      (PASO * parseFloat(hoja.style.height)) / doc.paginas[Number(el.dataset.pagina) - 1]!.alto
    );
  };
  medida('offsetTop', (el) =>
    el.dataset.pagina ? (Number(el.dataset.pagina) - 1) * largo(el) : 0,
  );
  medida('offsetHeight', (el) => (el.dataset.pagina ? largo(el) : 0));
  medida('clientWidth', (el) => {
    if (!el.hasAttribute('data-herramienta')) return 0;
    return el.getAttribute('aria-current') === 'true' ? ventana : 348;
  });
  ventana = 448;
  const como = document.querySelector<HTMLSelectElement>('[data-division] select')!;
  como.value = 'cuatro';
  como.dispatchEvent(new Event('change', { bubbles: true }));
  await tick(60);
  alCambiar.forEach((f) => f());
  await tick(60);
  expect(zoom()).toBe(1);
  const van = () =>
    [...montado.querySelectorAll('[role="region"][data-herramienta]')].map((x) =>
      Math.round(x.scrollTop),
    );
  const ultima = montado.querySelectorAll('[role="region"][data-herramienta]')[3]!;
  ultima.scrollTop = PASO;
  ultima.dispatchEvent(new Event('scroll'));
  await tick();
  expect(van()).toEqual([0, 0, PASO, PASO]);

  ultima.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true }));
  await tick();
  await pulsar(AL_ANCHO);
  await zoomEs(0.333); // al ancho de la 2, que es la que mira
  // Cada una sigue en lo que se veía.
  await tick(60);
  expect(van()).toEqual([0, 0, 667, 667]);
  ventana = 348;
  alCambiar.forEach((f) => f());
  await tick(60);
  expect(zoom()).toBe(0.333);
});

test('se amplía lo que se dibuja, en la ventana en que se dibuja, y un toque da un paso', async () => {
  // Todas iguales, una debajo de otra, con lo que mide cada una a su zoom.
  const hojas = Array.from({ length: 4 }, (_, i) => ({ ...doc.paginas[0]!, numero: i + 1 }));
  doc = contenido({ paginas: hojas });
  const lado = (el: HTMLElement, k: 'width' | 'height') => {
    const { style } = el.querySelector('div')!;
    const giro = /rotate\((90|270)deg\)/.test(style.transform);
    return parseFloat(style[giro ? (k === 'width' ? 'height' : 'width') : k]);
  };
  const esHoja = (el: HTMLElement) =>
    el.dataset.pagina !== undefined && el.closest('[data-herramienta]');
  medida('offsetHeight', (el) => (esHoja(el) ? lado(el, 'height') : 0));
  medida('offsetWidth', (el) => (esHoja(el) ? lado(el, 'width') : 0));
  medida('offsetLeft', () => 0);
  medida('offsetTop', (el) =>
    esHoja(el) ? (Number(el.dataset.pagina) - 1) * (lado(el, 'height') + 24) : 0,
  );
  const ventanas = () => [...document.querySelectorAll<HTMLElement>('[data-herramienta]')];
  const suyo = (v: HTMLElement) =>
    parseFloat(v.querySelector<HTMLElement>('[data-pagina] div')!.style.width) / 600;
  /** Qué página, y qué parte de ella, hay en ese punto de la ventana. */
  const loQueHay = (v: HTMLElement, x: number, y: number) => {
    const el = [...v.querySelectorAll<HTMLElement>('[data-pagina]')].findLast(
      (h) => h.offsetTop <= v.scrollTop + y,
    )!;
    const parte = (n: number, largo: number) => (n / largo).toFixed(3);
    return [
      el.dataset.pagina,
      parte(v.scrollLeft + x - el.offsetLeft, el.offsetWidth),
      parte(v.scrollTop + y - el.offsetTop, el.offsetHeight),
    ].join(' ');
  };
  const dedo = async (v: HTMLElement, tipo: string, x: number, y: number, shiftKey = false) => {
    const que = { bubbles: true, cancelable: true, pointerId: 1, shiftKey };
    const caja = v.querySelector('[data-pagina="2"] div')!;
    caja.dispatchEvent(new PointerEvent(`pointer${tipo}`, { ...que, clientX: x, clientY: y }));
    await tick(5);
  };
  const dibujar = async (v: HTMLElement, a: [number, number], b: [number, number]) => {
    await dedo(v, 'down', ...a);
    await dedo(v, 'move', ...b);
  };
  const recuadro = () => montado.querySelector<HTMLElement>('[data-recuadro]')?.style;
  const espera = async (v: HTMLElement, cuanto: number) => {
    for (let i = 0; i < 100 && Math.abs(suyo(v) - cuanto) > 1e-6; i++) await tick(5);
    expect(suyo(v)).toBeCloseTo(cuanto, 6);
  };
  const AMPLIAR = t('pdf.zoom.marquee');
  const puesta = () => ventanas().map((v) => v.dataset.herramienta);

  await abrir();
  const una = ventanas()[0]!;
  await pulsar(AMPLIAR);
  expect(puesta()).toEqual(['ampliar']);
  [una.scrollTop, una.scrollLeft] = [900, 0];
  const antes = loQueHay(una, 181, 281);
  await dibujar(una, [262, 362], [100, 200]);
  expect([recuadro()!.left, recuadro()!.top, recuadro()!.width, recuadro()!.height]).toEqual([
    '100px',
    '200px',
    '162px',
    '162px',
  ]);
  await dedo(una, 'up', 100, 200);
  await espera(una, 4);
  expect(recuadro()).toBeUndefined();
  expect(loQueHay(una, 324, 324)).toBe(antes);

  // Al máximo (6400 %) ya no crece, pero lo dibujado va al centro igual.
  await dibujar(una, [0, 0], [20, 20]);
  await dedo(una, 'up', 20, 20);
  await espera(una, ZOOM_MAXIMO);
  const otro = loQueHay(una, 150, 150);
  await dibujar(una, [100, 100], [200, 200]);
  await dedo(una, 'up', 200, 200);
  await espera(una, ZOOM_MAXIMO);
  expect(loQueHay(una, 324, 324)).toBe(otro);

  // Escape suelta primero lo que se está dibujando.
  await dibujar(una, [100, 100], [200, 200]);
  const escape = () =>
    document.body.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
  escape();
  await tick();
  expect([recuadro(), puesta()]).toEqual([undefined, ['ampliar']]);
  escape();
  await tick();
  expect(puesta()).toEqual(['mano']);
  await dibujar(una, [100, 100], [200, 200]);
  expect(recuadro()).toBeUndefined();

  // Girada, y un toque: un paso en ese punto, o al revés con Mayús.
  await pulsar(AL_ANCHO);
  await pulsar(AMPLIAR);
  await pulsar(t('pdf.view.rotate'));
  await tick(60);
  expect([puesta(), una.querySelector<HTMLElement>('[data-pagina] div')!.style.transform]).toEqual([
    ['ampliar'],
    'rotate(90deg)',
  ]);
  [una.scrollTop, una.scrollLeft] = [500, 0];
  const base = suyo(una);
  const ahi = loQueHay(una, 302, 251);
  const tocar = async (mayus: boolean) => {
    await dedo(una, 'down', 300, 250);
    await dedo(una, 'up', 302, 251, mayus);
  };
  await tocar(false);
  await espera(una, base + PASO_DE_ZOOM);
  expect(loQueHay(una, 302, 251)).toBe(ahi);
  await tocar(true);
  await espera(una, base);

  // Lo que se pulsa con ella no llega a la página, salvo con el teclado.
  const llegan = () => {
    const clics: number[] = [];
    const cosa = ventanas()[0]!.querySelector<HTMLElement>('[data-pagina="2"] div')!;
    cosa.onclick = (e) => clics.push(e.detail);
    for (const detail of [1, 0])
      cosa.dispatchEvent(new MouseEvent('click', { bubbles: true, detail }));
    return clics;
  };
  expect(llegan()).toEqual([0]);
  // Ni es suya la barra de desplazamiento.
  await dibujar(una, [650, 100], [200, 200]);
  expect(recuadro()).toBeUndefined();

  // Partida, sin tener que activar antes la otra.
  const division = document.querySelector<HTMLSelectElement>('[data-division] select')!;
  division.value = 'lados';
  division.dispatchEvent(new Event('change', { bubbles: true }));
  await tick();
  expect(puesta()).toEqual(['ampliar', 'ampliar']);
  const segunda = ventanas()[1]!;
  await dibujar(segunda, [100, 100], [424, 424]);
  await dedo(segunda, 'up', 424, 424);
  await espera(segunda, base * 2);
  expect([suyo(una), segunda.getAttribute('aria-current')]).toEqual([base, 'true']);

  // En cuatro manda ella, aunque las otras avisen antes de que se han movido.
  division.value = 'cuatro';
  division.dispatchEvent(new Event('change', { bubbles: true }));
  await tick();
  const ultima = ventanas()[3]!;
  [ultima.scrollTop, ultima.scrollLeft] = [700, 90];
  ultima.dispatchEvent(new Event('scroll'));
  const iba = suyo(ultima);
  const suya = loQueHay(ultima, 262, 262);
  await dibujar(ultima, [100, 100], [424, 424]);
  await dedo(ultima, 'up', 424, 424);
  await espera(ultima, iba * 2);
  for (const v of ventanas()) v.dispatchEvent(new Event('scroll'));
  expect(loQueHay(ultima, 324, 324)).toBe(suya);
  expect([ventanas()[2]!.scrollTop, ventanas()[1]!.scrollLeft]).toEqual([
    ultima.scrollTop,
    ultima.scrollLeft,
  ]);

  await pulsar(AMPLIAR);
  expect(new Set(puesta())).toEqual(new Set(['mano']));
  expect(llegan()).toEqual([1, 0]);
});
