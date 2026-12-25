/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Leer en una columna», con el visor montado de verdad y las medidas de mentira: cada pieza mide
 * lo mismo por su letra, y cada hoja, lo suyo.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { docsT } from '../i18n';
import type { Contenido } from './api';
import type { BloqueRefluido, Caja } from './columna';
import { PdfApp } from './PdfApp';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
const tick = (ms = 0): Promise<void> => new Promise((r) => setTimeout(r, ms));
async function hasta(cumple: () => unknown, que: string): Promise<void> {
  for (let i = 0; i < 300; i++) {
    if (cumple()) return;
    await tick(5);
  }
  throw new Error(`no llega: ${que}`);
}

/* ---- El documento --------------------------------------------------------------- */

const VENTANA = 400;
const ALTO_DE_HOJA = 800;
const PASO = ALTO_DE_HOJA + 20;
const PIEZAS = 4;
/** Cuatro párrafos por página, cada uno en su cuarto de la hoja. */
const parrafos = (n: number): BloqueRefluido[] =>
  Array.from({ length: PIEZAS }, (_, i) => ({
    tipo: 'P',
    caja: [50, 800 - 200 * (i + 1), 550, 800 - 200 * i] as Caja,
    trozos: [{ texto: `Página ${n}, párrafo ${i}` }],
  }));

const contenido = (total: number, mas: Partial<Contenido> = {}): Contenido =>
  ({
    paginas: Array.from({ length: total }, (_, i) => ({
      numero: i + 1,
      ancho: 600,
      alto: ALTO_DE_HOJA,
      rotacion: 0,
      caja: [0, 0, 600, ALTO_DE_HOJA],
    })),
    total,
    anotaciones: [{ pagina: 2, tipo: 'nota', rect: [10, 10, 30, 30], texto: 'Ojo aquí' }],
    permisos: {
      Imprimir: true,
      Modificar: true,
      Copiar: true,
      Anotar: true,
      RellenarCampos: true,
      Accesibilidad: true,
      Ensamblar: true,
      ImprimirEnAlta: true,
      SoloConClaveDeDueno: false,
    },
    huella: {},
    ...mas,
  }) as unknown as Contenido;

let doc: Contenido;
/** Lo que dice cada página; sin nada, sus párrafos. Un `null` es una que no llega. */
let dicen: Record<number, BloqueRefluido[] | null>;
let rtl = false;
let pedidas: string[] = [];
let guardados = 0;
let sinRefluido: Promise<void> | null;
let zonas: { pagina: number; zonas: Caja[]; texto: string }[] = [];
let montado: HTMLElement;
const fetchOriginal = globalThis.fetch;
const imprimirOriginal = window.print;

const json = (cuerpo: unknown): Response =>
  new Response(JSON.stringify(cuerpo), { headers: { 'content-type': 'application/json' } });

/* ---- Las medidas ----------------------------------------------------------------- */

const columna = () => document.querySelector<HTMLElement>('[data-columna]');
const cont = () => montado.querySelector<HTMLElement>('[role="region"][data-herramienta]')!;
const letraDe = () => Number(/\* ([\d.]+)/.exec(columna()!.style.getPropertyValue('--letra'))![1]);
const secciones = () => [...columna()!.querySelectorAll<HTMLElement>(':scope > [data-pagina]')];
const RAYA = 40;
const ENTRE_PAGINAS = 24;
const altoDe = (s: HTMLElement): number => {
  const n = s.querySelectorAll('[data-pieza]').length;
  if (n > 0) return RAYA + n * 100 * letraDe() + ENTRE_PAGINAS;
  const puesto = parseFloat(s.style.height);
  return puesto || parseFloat(columna()!.style.getPropertyValue('--alto-estimado')) || RAYA;
};
const arribaDe = (s: HTMLElement): number => {
  let y = 20;
  for (const x of secciones()) {
    if (x === s) break;
    y += altoDe(x);
  }
  return y;
};
const caja = (top: number, height: number, left = 0, width = 600) =>
  ({
    top,
    height,
    left,
    width,
    bottom: top + height,
    right: left + width,
    x: left,
    y: top,
  }) as DOMRect;
const esSeccion = (el: HTMLElement) => el.parentElement?.hasAttribute('data-columna') === true;
const enLaColumna = (el: HTMLElement): { y: number; alto: number } => {
  const s = el.closest<HTMLElement>('[data-pagina]')!;
  if (el === s) return { y: arribaDe(s), alto: altoDe(s) };
  const suya = el.closest('[data-pieza]') ?? el.querySelector('[data-pieza]');
  const i = [...s.querySelectorAll('[data-pieza]')].indexOf(suya!);
  return { y: arribaDe(s) + RAYA + Math.max(i, 0) * 100 * letraDe(), alto: 100 * letraDe() };
};

const hojaEn = (el: HTMLElement): number =>
  24 + (Number(el.closest<HTMLElement>('[data-pagina]')?.dataset.pagina ?? 1) - 1) * PASO;

const MEDIDAS = ['offsetTop', 'offsetHeight', 'clientHeight', 'clientWidth', 'scrollHeight'];
const deSerie = MEDIDAS.map(
  (k) => [k, Object.getOwnPropertyDescriptor(HTMLElement.prototype, k)] as const,
);
const cajaDeSerie = Element.prototype.getBoundingClientRect;
const medida = (k: string, de: (el: HTMLElement) => number) =>
  Object.defineProperty(HTMLElement.prototype, k, {
    configurable: true,
    get(this: HTMLElement) {
      return de(this);
    },
  });

beforeEach(() => {
  localStorage.clear();
  doc = contenido(9);
  [dicen, pedidas, guardados, rtl, sinRefluido, zonas] = [{}, [], 0, false, null, []];
  medida('offsetTop', (el) => (esSeccion(el) ? arribaDe(el) : hojaEn(el)));
  medida('offsetHeight', (el) => (esSeccion(el) ? altoDe(el) : ALTO_DE_HOJA));
  medida('scrollHeight', () => {
    const ultima = columna() && secciones().at(-1);
    return ultima ? arribaDe(ultima) + altoDe(ultima) + 20 : 48 + doc.total * PASO;
  });
  medida('clientHeight', (el) => (el.hasAttribute('data-herramienta') ? VENTANA : 0));
  medida('clientWidth', (el) => (el.hasAttribute('data-herramienta') ? 648 : 0));
  Element.prototype.getBoundingClientRect = function (this: HTMLElement) {
    const c = this.closest('[data-herramienta]');
    if (!c || c === this) return caja(0, VENTANA, 0, 648);
    if (columna()?.contains(this)) {
      const { y, alto } = enLaColumna(this);
      return caja(y - c.scrollTop, alto);
    }
    return caja(hojaEn(this) - c.scrollTop, ALTO_DE_HOJA, 24);
  };
  globalThis.fetch = (async (url: string, init?: RequestInit) => {
    const cuerpo = JSON.parse(String(init?.body ?? '{}')) as Record<string, unknown>;
    if (String(url).includes('pdf-firmas')) return json({ received: [], sent: [] });
    if (String(url).includes('pdf-versiones')) return json({ versions: [] });
    if (String(url).includes('pdf-aplicar')) {
      guardados++;
      return json({ path: '/a.pdf' });
    }
    if (cuerpo.op === 'contenido') return json(doc);
    if (cuerpo.op === 'refluido') {
      pedidas.push(String(cuerpo.paginas));
      if (sinRefluido) await sinRefluido;
      const ns = String(cuerpo.paginas).split(',').map(Number);
      return json({
        paginas: ns
          .filter((n) => dicen[n] !== null)
          .map((n) => ({ pagina: n - 1, rtl, bloques: dicen[n] ?? parrafos(n) })),
      });
    }
    if (cuerpo.op === 'render') {
      const [a, b = a] = String(cuerpo.paginas).split('-').map(Number) as [number, number?];
      const paginas: Record<string, string> = {};
      for (let n = a; n <= b; n++) paginas[n] = `<svg data-n="${n}"></svg>`;
      return json({ paginas, total: doc.total });
    }
    if (cuerpo.op === 'articulos')
      return json({
        articulos: [{ titulo: 'Uno', cajas: [{ pagina: 2, rect: [0, 0, 300, 400] }] }],
      });
    if (cuerpo.op === 'buscar-zonas') return json({ coincidencias: zonas });
    return json({});
  }) as typeof fetch;
});

afterEach(() => {
  render(null, montado);
  document.body.innerHTML = '';
  for (const [k, d] of deSerie) {
    if (d) Object.defineProperty(HTMLElement.prototype, k, d);
    else delete (HTMLElement.prototype as unknown as Record<string, unknown>)[k];
  }
  Element.prototype.getBoundingClientRect = cajaDeSerie;
  globalThis.fetch = fetchOriginal;
  window.print = imprimirOriginal;
});

/* ---- Lo que se hace ----------------------------------------------------------------- */

const boton = (rotulo: string): HTMLButtonElement => {
  const b = [...document.querySelectorAll<HTMLButtonElement>('button')].find(
    (x) => (x.getAttribute('aria-label') ?? x.textContent?.trim()) === rotulo,
  );
  if (!b) throw new Error(`no hay botón «${rotulo}»`);
  return b;
};
const pulsar = async (rotulo: string): Promise<void> => {
  boton(rotulo).click();
  await tick(30);
};
const tecla = async (key: string, o: KeyboardEventInit = {}): Promise<void> => {
  await tick(60);
  document.body.dispatchEvent(
    new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true, ...o }),
  );
  await tick(30);
};
async function abrir(conColumna = true): Promise<void> {
  montado = document.createElement('div');
  document.body.appendChild(montado);
  render(<PdfApp path="/a.pdf" locale="es" autor="Ana" persona="ana" />, montado);
  await hasta(() => montado.querySelector('[data-pagina="1"]'), 'el documento');
  await tick(30);
  await pulsar(t('ribbon.tab.view'));
  if (!conColumna) return;
  await conmutar();
}
const conmutar = async (): Promise<void> => {
  const entra = !columna();
  await pulsar(t('pdf.view.reflow'));
  if (entra) await hasta(() => leidas().length > 0, 'lo que dice la página');
  await tick(30);
};
const deslizar = async (y: number): Promise<void> => {
  cont().scrollTop = y;
  cont().dispatchEvent(new Event('scroll'));
  await tick(40);
};
const leidas = () =>
  secciones()
    .filter((s) => s.querySelector('[data-pieza]'))
    .map((s) => Number(s.dataset.pagina));
/** Lo primero que se ve, y a cuántos píxeles del borde. */
const loPrimero = (): [string, number] => {
  for (const el of columna()!.querySelectorAll<HTMLElement>('[data-pieza]')) {
    const { top, bottom } = el.getBoundingClientRect();
    if (bottom > 0.5) return [el.textContent ?? '', Math.round(top)];
  }
  return ['', 0];
};
const paginaActual = (): string =>
  document.querySelector<HTMLInputElement>(`input[aria-label="${t('pdf.page.current')}"]`)!.value;
/** Lo que se ve de la página 5: por la mitad de su segundo párrafo. */
const EN_LA_5 = 24 + 4 * PASO + 300;

/* ---- Por dónde se va ------------------------------------------------------------------- */

test('se entra por donde se iba, y sin moverse se vuelve al mismo punto', async () => {
  await abrir(false);
  await deslizar(EN_LA_5);
  expect(paginaActual()).toBe('5');
  await conmutar();
  expect(loPrimero()).toEqual(['Página 5, párrafo 1', -50]);
  expect(boton(t('pdf.view.reflow')).getAttribute('aria-pressed')).toBe('true');
  await conmutar();
  expect([!!columna(), cont().scrollTop]).toEqual([false, EN_LA_5]);
  // Con el final de una y el principio de la siguiente a la vista se entra por este.
  await deslizar(EN_LA_5 - 420);
  await conmutar();
  expect(loPrimero()).toEqual(['Página 5, párrafo 0', 60]);
  await conmutar();
  expect(cont().scrollTop).toBe(EN_LA_5 - 420);
});

test('al salir se ve en la página lo que se estaba leyendo', async () => {
  await abrir();
  await hasta(() => leidas().includes(2), 'la página 2');
  const segunda = secciones()[1]!;
  // El tercer párrafo de la página 2, con un cuarto por encima del borde.
  await deslizar(arribaDe(segunda) + RAYA + 225);
  expect([loPrimero(), paginaActual()]).toEqual([['Página 2, párrafo 2', -25], '2']);
  await conmutar();
  expect(cont().scrollTop).toBe(24 + PASO + 400 + 50);
  expect(paginaActual()).toBe('2');
});

test('desde el principio de una página se entra y se sale por su principio', async () => {
  await abrir();
  expect(loPrimero()).toEqual(['Página 1, párrafo 0', 60]);
  await pulsar(t('pdf.page.next'));
  await hasta(() => loPrimero()[0].startsWith('Página 2'), 'la 2');
  expect([secciones()[1]!.getBoundingClientRect().top, paginaActual()]).toEqual([20, '2']);
  await conmutar();
  expect(cont().scrollTop).toBe(24 + PASO - 12);
});

test('la letra crece con los botones del zoom, y no se pierde el sitio', async () => {
  await abrir(false);
  await deslizar(EN_LA_5);
  await conmutar();
  const texto = () => document.body.textContent ?? '';
  expect(texto()).toContain('100%');
  for (let i = 0; i < 4; i++) await pulsar(t('pdf.zoom.in'));
  expect([letraDe(), texto().includes('160%')]).toEqual([1.6, true]);
  expect(loPrimero()).toEqual(['Página 5, párrafo 1', -80]);
  for (const c of ['pdf.zoom.width', 'pdf.zoom.page', 'pdf.view.twoUp', 'pdf.view.rotate'] as const)
    expect([c, boton(t(c)).disabled]).toEqual([c, true]);
  // La página dibujada sigue como estaba.
  await tecla('0', { ctrlKey: true });
  expect(letraDe()).toBe(1.6);
  await conmutar();
  expect(texto()).toContain('75%'); // un píxel por punto
});

test('lo que llega por encima no mueve lo que se lee, y las de lejos no se montan', async () => {
  doc = contenido(300);
  dicen = { 199: parrafos(199).slice(0, 1), 198: parrafos(198).slice(0, 2) };
  await abrir();
  const escrita = document.querySelector<HTMLInputElement>(
    `input[aria-label="${t('pdf.page.current')}"]`,
  )!;
  escrita.value = '200';
  escrita.dispatchEvent(new Event('change', { bubbles: true }));
  await hasta(() => leidas().includes(200), 'la 200');
  await tick(100);
  expect([loPrimero(), paginaActual()]).toEqual([['Página 200, párrafo 0', 60], '200']);
  expect(secciones()).toHaveLength(300);
  expect(leidas().length).toBeLessThan(8);
  // Hacia arriba hay páginas de las que solo se conocía un alto a ojo.
  for (let i = 0; i < 12; i++) {
    const [antes, y] = loPrimero();
    await deslizar(cont().scrollTop - 60);
    const el = [...columna()!.querySelectorAll('[data-pieza]')].find(
      (x) => x.textContent === antes,
    );
    if (el) expect([antes, Math.round(el.getBoundingClientRect().top)]).toEqual([antes, y + 60]);
  }
  expect(leidas().length).toBeLessThan(9);
  const todas = pedidas.flatMap((x) => x.split(','));
  expect(new Set(todas).size).toBe(todas.length);
});

test('atrás y adelante recorren la columna', async () => {
  await abrir();
  await tecla('End');
  await hasta(() => loPrimero()[0] === 'Página 9, párrafo 0', 'la última');
  await pulsar(t('pdf.page.back'));
  await hasta(() => loPrimero()[0] === 'Página 1, párrafo 0', 'la primera');
  expect(paginaActual()).toBe('1');
});

test('lo buscado se marca en el texto y queda a la vista', async () => {
  // En el último párrafo de la página 7, que aún no se ha leído y no cabe al ir a ella.
  zonas = [{ pagina: 6, texto: 'párrafo', zonas: [[60, 100, 90, 110]] }];
  await abrir();
  await tecla('f', { ctrlKey: true });
  const b = document.querySelector<HTMLInputElement>('input[type="search"]')!;
  b.value = 'párrafo';
  b.dispatchEvent(new Event('input', { bubbles: true }));
  const marca = () => columna()!.querySelector('[data-hallazgo="actual"]');
  await hasta(marca, 'la marca');
  await tick(60);
  expect(marca()!.closest('[data-pieza]')!.textContent).toBe('Página 7, párrafo 3');
  expect(marca()!.textContent).toBe('párrafo');
  expect(marca()!.getBoundingClientRect().top).toBeCloseTo(VENTANA / 3, 0);
});

/** Abre un panel de los de la izquierda. */
const panel = async (rotulo: string): Promise<void> => {
  [...document.querySelectorAll<HTMLElement>('[role="tab"]')]
    .find((x) => x.textContent?.startsWith(rotulo))!
    .click();
  await tick(30);
};

test('al cambiar el documento se vuelve a leer, y se sigue en el mismo sitio', async () => {
  await abrir(false);
  await deslizar(EN_LA_5);
  await conmutar();
  // Ahora la página dice algo más, delante de lo que se leía.
  const nuevo = { tipo: 'P', caja: [50, 798, 550, 800] as Caja, trozos: [{ texto: 'Nuevo' }] };
  dicen = { 5: [nuevo, ...parrafos(5)] };
  doc = contenido(9, { anotaciones: [] });
  await panel(t('pdf.panel.comments'));
  await pulsar(t('pdf.comments.delete'));
  await hasta(() => columna()?.textContent?.includes('Nuevo'), 'el cambio');
  await tick(30);
  expect(guardados).toBe(1);
  expect(loPrimero()).toEqual(['Página 5, párrafo 1', -50]);
});

test('de dos cosas a la misma altura, al cambiar el documento se sigue en la que se leía', async () => {
  const [uno, , ...resto] = parrafos(5);
  const lado = (texto: string, x: number): BloqueRefluido => ({
    tipo: 'P',
    caja: [x, 400, x + 200, 600],
    trozos: [{ texto }],
  });
  dicen = { 5: [uno!, lado('El código', 50), lado('Su comentario', 300), ...resto] };
  await abrir(false);
  await deslizar(EN_LA_5);
  await conmutar();
  const suyo = [...columna()!.querySelectorAll('[data-pieza]')].find(
    (x) => x.textContent === 'Su comentario',
  )!;
  await deslizar(cont().scrollTop + suyo.getBoundingClientRect().top + 30);
  expect(loPrimero()).toEqual(['Su comentario', -30]);
  const antes = pedidas.length;
  doc = contenido(9, { anotaciones: [] });
  await panel(t('pdf.panel.comments'));
  await pulsar(t('pdf.comments.delete'));
  await hasta(() => pedidas.length > antes && leidas().includes(5), 'el cambio');
  await tick(30);
  expect(loPrimero()).toEqual(['Su comentario', -30]);
});

test('si entretanto ha cambiado el ancho, se vuelve a lo que se leía y no a la misma altura', async () => {
  const deVerdad = globalThis.ResizeObserver;
  const alMedir = new Map<Element, () => void>();
  globalThis.ResizeObserver = class {
    constructor(private avisa: () => void) {}
    observe(el: Element) {
      alMedir.set(el, this.avisa);
    }
    unobserve() {}
    disconnect() {}
  } as unknown as typeof ResizeObserver;
  try {
    await abrir(false);
    await deslizar(EN_LA_5 - 420);
    await conmutar();
    alMedir.get(cont())!();
    medida('clientWidth', (el) => (el.hasAttribute('data-herramienta') ? 500 : 0));
    alMedir.get(cont())!();
    await conmutar();
    expect(cont().scrollTop).toBe(24 + 4 * PASO - 12);
  } finally {
    globalThis.ResizeObserver = deVerdad;
  }
});

test('se recuerda que se leía así, y con qué letra', async () => {
  await abrir();
  await pulsar(t('pdf.zoom.in'));
  await hasta(() => localStorage.getItem('sytue.docs.ana.pdfSitios')?.includes('1.15'), 'el sitio');
  render(null, montado);
  montado.remove();
  await abrir(false);
  expect([!!columna(), letraDe()]).toEqual([true, 1.15]);
  await conmutar();
  await hasta(() => !localStorage.getItem('sytue.docs.ana.pdfSitios')?.includes('a.pdf'), 'olvido');
});

/* ---- Lo que se hace sobre la página ------------------------------------------------------ */

test('un artículo se sigue sobre la página', async () => {
  doc = contenido(9, { articulos: 1 });
  await abrir();
  await panel(t('pdf.panel.outline'));
  const seccion = document.querySelector('details')!;
  seccion.open = true;
  seccion.dispatchEvent(new Event('toggle'));
  await hasta(() => seccion.querySelector('li button'), 'la lista');
  seccion.querySelector<HTMLElement>('li button')!.click();
  await tick(30);
  expect([!!columna(), document.querySelectorAll('[data-zona-de-articulo]').length]).toEqual([
    false,
    1,
  ]);
});

test('las herramientas, los comentarios y «Ver en la página» vuelven a ella', async () => {
  await abrir();
  await pulsar(t('pdf.ribbon.tab.annotate'));
  await pulsar(t('pdf.tool.rect'));
  await hasta(() => !columna(), 'la página');
  expect(document.body.textContent).toContain(t('pdf.view.reflow.leave'));
  expect(cont().dataset.herramienta).toBe('rectangulo');

  await pulsar(t('ribbon.tab.view'));
  await conmutar();
  expect(cont().dataset.herramienta).toBe('mano');
  await panel(t('pdf.panel.comments'));
  await pulsar(t('pdf.comments.goto'));
  // El comentario está al pie de la página 3.
  expect([!!columna(), cont().scrollTop]).toEqual([false, 24 + 2 * PASO + 770 - 24]);

  await conmutar();
  await hasta(() => columna()!.textContent?.includes('Página 3, párrafo 3'), 'la 3');
  const el = [...columna()!.querySelectorAll('[data-pieza]')].find(
    (x) => x.textContent === 'Página 3, párrafo 3',
  )!;
  const derecho = () =>
    el.dispatchEvent(new MouseEvent('contextmenu', { bubbles: true, cancelable: true }));
  derecho();
  await tick(30);
  await pulsar(t('pdf.view.reflow.onPage'));
  expect([!!columna(), cont().scrollTop]).toEqual([false, 24 + 2 * PASO + 600 - 24]);
});

test('lo que no tiene sitio en la página no se ofrece verlo en ella', async () => {
  dicen = {
    1: [{ tipo: 'H1', caja: [0, 0, 0, 0], trozos: [{ texto: 'Sin sitio' }] }, ...parrafos(1)],
  };
  await abrir();
  const menu = async (texto: string) => {
    [...columna()!.querySelectorAll('[data-pieza]')]
      .find((x) => x.textContent === texto)!
      .dispatchEvent(new MouseEvent('contextmenu', { bubbles: true, cancelable: true }));
    await tick(30);
    const v = [...document.querySelectorAll('[role="menuitem"]')].map((x) => x.textContent?.trim());
    await tecla('Escape');
    return v;
  };
  expect(await menu('Sin sitio')).toEqual([t('cmd.copy')]);
  expect(await menu('Página 1, párrafo 0')).toEqual([t('cmd.copy'), t('pdf.view.reflow.onPage')]);
});

const dice = (n: number, i: number, texto: string): BloqueRefluido[] =>
  parrafos(n).map((b, k) => (k === i ? { ...b, trozos: [{ texto }] } : b));

test('la palabra que parten dos páginas se lee entera, lleguen juntas o no', async () => {
  // Se leen primero la 1 y la 2, y luego las demás.
  dicen = {
    1: dice(1, PIEZAS - 1, 'Una infor-'),
    2: [...dice(2, 0, 'mación corta'), ...dice(2, PIEZAS - 1, 'Otra pala-').slice(1)],
    3: dice(3, 0, 'bra larga'),
  };
  await abrir();
  await deslizar(arribaDe(secciones()[1]!));
  await hasta(() => leidas().includes(3), 'la página 3');
  const piezas = [...columna()!.querySelectorAll('[data-pieza]')].map((x) => x.textContent);
  expect(piezas).toEqual(
    expect.arrayContaining(['Una información', 'corta', 'Otra palabra', 'larga']),
  );
});

test('y también subiendo, cuando la que llega es la primera de las dos', async () => {
  for (const { numero: n } of doc.paginas)
    dicen[n] = [...dice(n, 0, 'mación corta'), ...dice(n, PIEZAS - 1, 'Una infor-').slice(1)];
  await abrir(false);
  await deslizar(EN_LA_5);
  await conmutar();
  for (let n = 4; n > 0; n--) {
    await deslizar(arribaDe(secciones()[n - 1]!));
    await hasta(() => leidas().includes(n), `la página ${n}`);
  }
  expect(columna()!.textContent).toContain('Una información');
  expect(columna()!.textContent).not.toContain('infor-');
});

test('lo que se imprime no cambia', async () => {
  let impreso = '';
  window.print = () => {
    impreso = document.querySelector('[data-impresion]')?.outerHTML ?? '';
    window.dispatchEvent(new Event('afterprint'));
  };
  await abrir();
  await tecla('p', { ctrlKey: true });
  await hasta(() => impreso, 'la impresión');
  expect(impreso).toContain('data-hoja-impresa="9"');
  expect(impreso).not.toContain('párrafo');
  expect(!!columna()).toBe(true);
});

/* ---- Lo que se ve -------------------------------------------------------------------------- */

const unaPagina = async (...bloques: BloqueRefluido[]): Promise<HTMLElement> => {
  doc = contenido(1, { anotaciones: [] });
  dicen = { 1: bloques };
  await abrir(false);
  await pulsar(t('pdf.view.reflow'));
  await hasta(() => columna()?.querySelector('[data-pieza]'), 'lo que dice la página');
  await tick(60);
  return secciones()[0]!;
};
const b = (tipo: string, texto = '', mas: Partial<BloqueRefluido> = {}): BloqueRefluido => ({
  tipo,
  caja: [100, 300, 400, 500],
  ...(texto ? { trozos: [{ texto }] } : {}),
  ...mas,
});

test('cada cosa con su elemento: títulos, listas, índices, tablas y enlaces', async () => {
  const s = await unaPagina(
    b('H1', 'Título'),
    b('P', '', {
      trozos: [
        { texto: 'Un ' },
        { texto: 'sitio', negrita: true, enlace: { url: 'https://a.example', destino: -1 } },
        { texto: ' de fuera', cursiva: true, enlace: { url: 'https://a.example', destino: -1 } },
        { texto: '2', sube: 1 },
      ],
    }),
    b('L', '', {
      bloques: [
        b('LI', 'Primero', {
          rotulo: 'a)',
          bloques: [b('L', '', { bloques: [b('LI', 'Dentro')] })],
        }),
        b('L', '', { bloques: [b('LI', 'Suelta')] }),
      ],
    }),
    b('TOC', '', {
      bloques: [
        b('TOCI', '', { trozos: [{ texto: 'Uno\t', enlace: { destino: 0 } }, { texto: '7' }] }),
      ],
    }),
    b('Table', '', {
      bloques: [
        b('Caption', 'Cuadro 1'),
        b('THead', '', { bloques: [b('TR', '', { bloques: [b('TH', 'A'), b('TH', 'B')] })] }),
        b('TR', '', {
          bloques: [
            b('TH', 'Fila', { filas: 2 }),
            b('TD', '', { columnas: 3, bloques: [b('P', 'x')] }),
          ],
        }),
      ],
    }),
    b('BlockQuote', 'Cita'),
    b('Code', 'a = 1\nb = 2'),
  );
  expect(s.querySelector('h1')!.textContent).toBe('Título');
  const a = s.querySelectorAll<HTMLAnchorElement>('a[target="_blank"]');
  expect([a.length, a[0]!.textContent, a[0]!.rel]).toEqual([
    1,
    'sitio de fuera',
    'noopener noreferrer nofollow',
  ]);
  expect([...s.querySelectorAll('strong, em, sup')].map((x) => [x.tagName, x.textContent])).toEqual(
    [
      ['STRONG', 'sitio'],
      ['EM', ' de fuera'],
      ['SUP', '2'],
    ],
  );
  const listas = [...s.querySelectorAll('ul')];
  expect(listas.every((x) => [...x.children].every((y) => y.tagName === 'LI'))).toBe(true);
  expect(listas[0]!.querySelector('li')!.textContent).toBe('a)PrimeroDentro');
  const indice = s.querySelector('a[href="#1"]')!;
  expect([indice.textContent, indice.closest('p')!.lastElementChild!.textContent]).toEqual([
    'Uno',
    ' 7',
  ]);
  const celdas = [...s.querySelectorAll('th, td')].map((x) => [
    x.textContent,
    x.getAttribute('scope'),
    x.getAttribute('rowspan') ?? x.getAttribute('colspan'),
  ]);
  expect(celdas).toEqual([
    ['A', 'col', null],
    ['B', 'col', null],
    ['Fila', 'row', '2'],
    ['x', null, '3'],
  ]);
  expect(s.querySelector('table')!.textContent).not.toContain('Cuadro 1');
  expect([s.querySelector('blockquote')!.textContent, s.querySelector('pre')!.textContent]).toEqual(
    ['Cita', 'a = 1\nb = 2'],
  );
});

test('una figura es su trozo de la página, con su descripción, y lleva a ella', async () => {
  const s = await unaPagina(b('Figure', '', { alt: 'Un mapa' }), b('Formula'));
  const [mapa, formula] = s.querySelectorAll<HTMLElement>('button[data-pieza]');
  const enPagina = t('pdf.view.reflow.onPage');
  expect(mapa!.getAttribute('aria-label')).toBe(`Un mapa. ${enPagina}`);
  expect(formula!.getAttribute('aria-label')).toBe(`${t('group.image')}. ${enPagina}`);
  await hasta(() => mapa!.querySelector('img'), 'el dibujo');
  const img = mapa!.querySelector('img')!;
  // La caja mide 300×200 puntos, a 100 del borde izquierdo y a 300 de arriba en una de 600×800.
  expect([img.style.width, img.style.height, img.style.left, img.style.top]).toEqual([
    '200%',
    '400%',
    `${(-100 / 300) * 100}%`,
    '-150%',
  ]);
  expect(atob(img.src.split(',')[1]!)).toContain('data-n="1"');
  mapa!.click();
  await tick(30);
  expect([!!columna(), cont().scrollTop]).toEqual([false, 24 + 300 - 24]);
  expect(document.activeElement === cont()).toBe(true);
});

test('un escaneo ofrece reconocer su texto; una página que no llega se ve dibujada, y ya', async () => {
  const hoja: BloqueRefluido = { tipo: 'Figure', caja: [0, 0, 600, 800] };
  const s = await unaPagina(hoja);
  const ocr = () =>
    [...s.querySelectorAll('button')].some((x) => x.textContent === t('pdf.tools.ocr'));
  expect(ocr()).toBe(true);
  await pulsar(t('pdf.tools.ocr'));
  expect(document.querySelector('[role="dialog"]')).not.toBeNull();
  render(null, montado);
  montado.remove();

  doc = contenido(2);
  dicen = { 1: null };
  await abrir();
  const [una, dos] = secciones();
  expect([
    una!.querySelectorAll('button').length,
    una!.querySelector('button')!.dataset.pieza,
  ]).toEqual([1, '0']);
  expect(dos!.textContent).toContain('Página 2, párrafo 0');
  // Al volver a entrar se intenta otra vez.
  dicen = {};
  await conmutar();
  await conmutar();
  await hasta(() => secciones()[0]!.textContent?.includes('Página 1, párrafo 0'), 'la 1');
});

test('el idioma es el que dice el documento', async () => {
  const lang = () => secciones()[0]!.querySelector('[lang]')!.getAttribute('lang');
  doc = contenido(1, { huella: { Idioma: 'pt-BR' } as Contenido['huella'] });
  await abrir();
  expect(lang()).toBe('pt-BR');
});

test('lo que se lee de derecha a izquierda, y el idioma que no se sabe', async () => {
  rtl = true;
  const s = await unaPagina(b('P', 'مرحبا'), b('P', 'Sytue ID'));
  expect([s.dir, ...[...s.querySelectorAll('p')].map((x) => x.dir)]).toEqual(['rtl', 'rtl', 'ltr']);
  expect(s.querySelector('[lang]')!.getAttribute('lang')).toBe('');
});

test('la columna va del color del papel', async () => {
  await abrir();
  expect(cont().style.background).toContain('#ffffff');
  const papel = document.querySelector<HTMLSelectElement>(
    `select[aria-label="${t('pdf.view.paper')}"]`,
  )!;
  papel.value = 'noche';
  papel.dispatchEvent(new Event('change', { bubbles: true }));
  await tick(30);
  expect([cont().style.background, cont().style.colorScheme]).toEqual(['#1a1a1a', 'dark']);
  await conmutar();
  expect(cont().style.background).toBe('');
});
