/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Dos documentos lado a lado: qué se dibuja, cómo se va de un cambio a otro —con la lista, con
 * las teclas y con la página—, qué se avisa, y cómo se ve con una sola columna.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, beforeAll, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { docsT } from '../i18n';
import type { Contenido } from './api';
import type { CambioComparado, ComparacionLado } from './comparado';
import type { Comparador } from './fuente';
import { VistaComparada } from './VistaComparada';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
let ancho = 1012; // dos columnas de 488
const MEDIDAS = { clientWidth: () => ancho, clientHeight: () => 700 };
const originales = Object.keys(MEDIDAS).map(
  (k) => [k, Object.getOwnPropertyDescriptor(HTMLElement.prototype, k)] as const,
);
beforeAll(() => {
  for (const [k, get] of Object.entries(MEDIDAS))
    Object.defineProperty(HTMLElement.prototype, k, { configurable: true, get });
});
afterAll(() => {
  for (const [k, d] of originales)
    if (d) Object.defineProperty(HTMLElement.prototype, k, d);
    else delete (HTMLElement.prototype as unknown as Record<string, unknown>)[k];
});

const contenido = (n: number, rotulos?: string[]) =>
  ({
    total: n,
    paginas: Array.from({ length: n }, (_, i) => ({
      numero: i + 1,
      ancho: 488,
      alto: 700,
      rotacion: 0,
      caja: [0, 0, 488, 700],
    })),
    rotulos: rotulos ? { paginas: rotulos } : null,
  }) as unknown as Contenido;
const en = (pagina: number, y = 600) => ({
  sitios: [{ pagina, zonas: [[10, y, 60, y + 12] as [number, number, number, number]] }],
});
const cambio = (pagina: number, x: Partial<CambioComparado> = {}): CambioComparado => ({
  tipo: 'texto',
  hace: 'cambiado',
  a: { texto: `viejo ${pagina}`, ...en(pagina) },
  b: { texto: `nuevo ${pagina}`, ...en(pagina) },
  ...x,
});
const resultado = (n: number, x: Partial<ComparacionLado> = {}): ComparacionLado => ({
  paginas_a: n,
  paginas_b: n,
  filas: Array.from({ length: n }, (_, i) => ({ a: i + 1, b: i + 1 })),
  cambios: [],
  iguales: false,
  ...x,
});

let host: HTMLElement;
let pedidas: string[];
let sueltas: number;
let salidas: number;
let guardadas: boolean[];
let visuales: [string, number, boolean][];
/** Lo que da comparar por el aspecto. */
let vistas: unknown;
const hojas = (de: string) => (paginas: string) => {
  pedidas.push(...paginas.split(',').map((p) => de + p));
  return Promise.resolve({
    paginas: Object.fromEntries(paginas.split(',').map((p) => [p, `<svg id="${de}${p}"></svg>`])),
  });
};
const espera = () => act(() => new Promise((r) => setTimeout(r, 0)));

async function abrir(
  r: ComparacionLado,
  x: { rotulos?: string[]; otro?: string; firmado?: boolean } = {},
) {
  const con: Comparador = {
    render: hojas('b'),
    comparar: () => Promise.reject(new Error('ya está')),
    visual: (parejas, tolerancia, alReves) => {
      visuales.push([parejas, tolerancia, alReves]);
      return Promise.resolve(vistas as never);
    },
    visualDePagina: (pareja, tolerancia, alReves) => {
      visuales.push([pareja, tolerancia, alReves]);
      const [pagina, pagina_b] = pareja.split('-').map(Number);
      return Promise.resolve({
        pagina: { pagina, pagina_b, regiones: [], porcentaje: 3, imagen: 'x', escala: 1 },
      } as never);
    },
    comentado: ({ alReves }) => {
      guardadas.push(alReves);
      return Promise.resolve({ path: '/v2 (x).pdf', copia: true, numeros: {} });
    },
    soltar: () => sueltas++,
  };
  const dibujar = hojas('a');
  const comparado = {
    con,
    nombre: x.otro ?? '/Contratos/v2.pdf',
    otro: contenido(x.firmado ? r.paginas_a : r.paginas_b, x.rotulos),
    resultado: r,
    ...(x.firmado && { firmado: true }),
  };
  const suyo = contenido(x.firmado ? r.paginas_b : r.paginas_a);
  await act(() =>
    render(
      <VistaComparada
        comparado={comparado}
        ruta="/Contratos/v1.pdf"
        contenido={suyo}
        dibujar={dibujar}
        onSalir={() => salidas++}
        locale="es"
        t={t}
      />,
      host,
    ),
  );
  for (let i = 0; i < 4; i++) await espera();
}

const vista = () => document.querySelector<HTMLElement>('[role="dialog"]')!;
const paginas = () => vista().querySelector<HTMLElement>('[role="region"]')!;
const filas = () =>
  [...paginas().querySelectorAll('[data-fila]')].map((f) => +f.getAttribute('data-fila')!);
const marcas = (sel = '') => [...paginas().querySelectorAll<HTMLElement>(`[data-marca]${sel}`)];
const boton = (nombre: string) =>
  [...vista().querySelectorAll<HTMLButtonElement>('button')].find(
    (b) => (b.getAttribute('aria-label') ?? b.textContent?.trim()) === nombre,
  )!;
const pulsar = async (b: HTMLElement) => {
  await act(() => b.click());
  await espera();
};
const tecla = async (key: string, x: KeyboardEventInit = {}) => {
  await act(() => {
    (document.activeElement ?? vista()).dispatchEvent(
      new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true, ...x }),
    );
  });
  await espera();
};
const dice = () => vista().querySelector('[role="status"]')!.textContent;

beforeEach(() => {
  ancho = 1012;
  pedidas = [];
  visuales = [];
  guardadas = [];
  vistas = { paginas: [], paginas_a: 1, paginas_b: 1, iguales: true };
  sueltas = salidas = 0;
  host = document.createElement('div');
  document.body.append(host);
});
afterEach(async () => {
  await act(() => render(null, host));
  host.remove();
});

test('de dos de cien páginas solo se dibujan las que se ven', async () => {
  await abrir(resultado(100, { cambios: [cambio(1), cambio(50)] }));
  expect(filas()).toEqual([0, 1]);
  expect(pedidas.sort()).toEqual(['a1', 'a2', 'b1', 'b2']);
  expect(paginas().querySelectorAll('svg')).toHaveLength(4);
  // Los identificadores de una copia no chocan con los de la otra.
  const ids = [...paginas().querySelectorAll('svg')].map((s) => s.id);
  expect(new Set(ids).size).toBe(4);
  await pulsar(boton(t('pdf.compare.next')));
  for (let i = 0; i < 4; i++) await espera();
  expect(filas()).toContain(49);
  expect(filas().length).toBeLessThanOrEqual(4);
  expect(new Set(pedidas).size).toBeLessThanOrEqual(12);
});

test('de un cambio a otro con los botones, con F3 y pulsando en la página', async () => {
  await abrir(
    resultado(2, {
      cambios: [
        cambio(1),
        cambio(1, { hace: 'quitado', b: en(1), a: { texto: 'fuera', ...en(1, 300) } }),
        cambio(2),
      ],
    }),
  );
  expect(dice()).toBe('Cambio 1 de 3. Cambiado: viejo 1 → nuevo 1');
  // Enmarcado en los dos lados.
  expect(marcas('[data-elegida]')).toHaveLength(2);
  await tecla('F3');
  expect(dice()).toBe('Cambio 2 de 3. Quitado: fuera');
  await tecla('F3', { shiftKey: true });
  await tecla('F3', { shiftKey: true });
  expect(dice()).toStartWith('Cambio 3 de 3');
  await pulsar(boton(t('pdf.compare.next')));
  expect(dice()).toStartWith('Cambio 1 de 3');
  await pulsar(marcas('[data-marca="quitado"]')[0]!);
  expect(dice()).toStartWith('Cambio 2 de 3');
  expect(vista().querySelector('[data-cual][aria-current="true"]')!.textContent).toContain('fuera');
});

test('los filtros quitan de la lista, de la página y de la cuenta', async () => {
  await abrir(
    resultado(1, {
      cambios: [
        cambio(1),
        { tipo: 'imagen', hace: 'cambiado', a: en(1, 300), b: en(1, 300) },
        { tipo: 'comentario', clase: 'Highlight', hace: 'anadido', a: {}, b: en(1, 200) },
        { tipo: 'dibujo', hace: 'cambiado', a: en(1, 100), b: en(1, 100) },
      ],
    }),
  );
  const filtros = vista().querySelector(`[aria-label="${t('pdf.compare.filter')}"]`)!;
  expect([...filtros.querySelectorAll('button')].map((b) => b.textContent)).toEqual([
    'Texto 1',
    'Imágenes 1',
    'Comentarios 1',
    'Dibujos y formato 1',
  ]);
  expect(marcas()).toHaveLength(7);
  await pulsar(filtros.querySelector('button')!);
  expect(filtros.querySelector('button')!.getAttribute('aria-pressed')).toBe('false');
  expect(marcas()).toHaveLength(5);
  // Se mira el siguiente de los que quedan.
  expect(dice()).toBe('Cambio 1 de 3. Cambiado · Imagen');
  expect(vista().querySelectorAll('[data-cual]')).toHaveLength(3);
  await pulsar(filtros.querySelector('button')!);
  expect(marcas()).toHaveLength(7);
  // Quitar otros no mueve de donde se está; y sin siguiente, el anterior.
  for (let i = 0; i < 2; i++) await tecla('F3');
  expect(dice()).toBe('Cambio 4 de 4. Cambiado · Dibujos y formato');
  await pulsar(filtros.querySelector('button')!);
  expect(dice()).toBe('Cambio 3 de 3. Cambiado · Dibujos y formato');
  await pulsar(filtros.querySelectorAll('button')[3]!);
  expect(dice()).toStartWith('Cambio 2 de 2. Añadido');
});

test('intercambiar cambia los lados y las palabras, y no vuelve a dibujar', async () => {
  await abrir(resultado(1, { cambios: [cambio(1, { hace: 'quitado', b: {} })] }));
  const lados = () =>
    [...paginas().querySelectorAll('[data-lado]')].map((l) => l.querySelector('svg')!.id.slice(-2));
  expect(lados()).toEqual(['a1', 'b1']);
  const antes = pedidas.length;
  await pulsar(boton(t('pdf.compare.swap')));
  expect(lados()).toEqual(['b1', 'a1']);
  expect(dice()).toBe('Cambio 1 de 1. Añadido: viejo 1');
  expect(pedidas).toHaveLength(antes);
  const nombres = [...vista().querySelectorAll('[title$=".pdf"]')].map((x) => x.textContent);
  expect(nombres).toEqual(['v2.pdf', 'v1.pdf']);
});

test('la copia con los cambios comentados es del que esté a la derecha', async () => {
  // Una página en blanco no lleva comentario: no hay nada que guardar.
  await abrir(
    resultado(1, {
      paginas_b: 2,
      filas: [
        { a: 1, b: 1 },
        { b: 2, nueva: true },
      ],
    }),
  );
  expect(boton(t('pdf.compare.saveCopy'))).toBeUndefined();
  await act(() => render(null, host));
  await abrir(resultado(1, { cambios: [cambio(1)] }));
  await pulsar(boton(t('pdf.compare.saveCopy')));
  await pulsar(boton(t('pdf.compare.swap')));
  await pulsar(boton(t('pdf.compare.saveCopy')));
  expect(guardadas).toEqual([false, true]);
  expect(vista().querySelector(`a[href*="${encodeURIComponent('/v2 (x).pdf')}"]`)).not.toBeNull();
});

test('si se llaman igual, se dice dónde está cada uno', async () => {
  await abrir(resultado(1), { otro: '/Firmados/v1.pdf' });
  const nombres = [...vista().querySelectorAll('[title$=".pdf"]')].map((x) => x.textContent);
  expect(nombres).toEqual(['/Contratos/v1.pdf', '/Firmados/v1.pdf']);
});

test('una página de más deja un hueco que lo dice, y cada una se llama por su nombre', async () => {
  await abrir(
    resultado(1, {
      paginas_b: 3,
      filas: [{ a: 1, b: 1 }, { b: 2, nueva: true }, { b: 3 }],
    }),
    { rotulos: ['i', 'ii', 'iii'] },
  );
  const texto = paginas().textContent!;
  for (const x of ['Página ii (2)', 'Página añadida', 'No está en este documento'])
    expect(texto).toContain(x);
  expect(dice()).toBe('Cambio 1 de 1. Página añadida');
});

test('qué se avisa: iguales, lo mismo dicho de otra forma, a medias y escaneos', async () => {
  const avisos = async (x: Partial<ComparacionLado>) => {
    await abrir(resultado(2, x));
    return [
      'pdf.compare.same',
      'pdf.dialog.comparar.same',
      'pdf.compare.layout',
      'pdf.dialog.comparar.visual.truncado',
      'pdf.compare.more',
      'pdf.compare.scans',
    ].filter((k) => vista().textContent!.includes(t(k as never, { count: 2, n: 1 })));
  };
  expect(await avisos({ iguales: true })).toEqual(['pdf.compare.same']);
  // Lo que no se ha comparado del todo no es igual: dice lo mismo.
  expect(await avisos({ sin_dibujos: 2 })).toEqual([
    'pdf.dialog.comparar.same',
    'pdf.compare.layout',
  ]);
  expect(await avisos({ leidas: 1 })).toEqual(['pdf.dialog.comparar.visual.truncado']);
  expect(await avisos({ cambios: [cambio(1)], hay_mas: true })).toEqual(['pdf.compare.more']);
  expect(await avisos({ iguales: true, sin_texto_a: [2], sin_texto_b: [2] })).toEqual([
    'pdf.compare.scans',
  ]);
});

test('de un escaneo se pasa a comparar por su aspecto, que no se repite al volver', async () => {
  await abrir(resultado(1, { sin_texto_a: [1], sin_texto_b: [1] }));
  expect(visuales).toEqual([]);
  const enlace = [...vista().querySelectorAll('button')].filter(
    (b) =>
      b.textContent === t('pdf.dialog.comparar.modo.visual') && !b.closest('[role="radiogroup"]'),
  );
  await pulsar(enlace[0]!);
  expect(visuales).toEqual([['1-1', 48, false]]);
  await pulsar(boton(t('pdf.dialog.comparar.modo.texto')));
  await pulsar(boton(t('pdf.dialog.comparar.modo.visual')));
  expect(visuales).toHaveLength(1);
  // Otra sensibilidad se compara otra vez.
  const s = vista().querySelector('select')!;
  await act(() => {
    s.value = s.options[2]!.value;
    s.dispatchEvent(new Event('change', { bubbles: true }));
  });
  await espera();
  expect(visuales.map((v) => v[1])).toEqual([48, 96]);
});

test('por su aspecto, cada página va con su pareja, y se llama por las dos', async () => {
  const sola = { pagina: 0, pagina_b: 2, solo_en: 'b', regiones: [] };
  const distinta = { pagina: 2, pagina_b: 3, regiones: [], porcentaje: 3 };
  vistas = { paginas: [sola, distinta], paginas_a: 2, paginas_b: 3, iguales: false };
  await abrir(
    resultado(2, {
      paginas_b: 3,
      filas: [
        { a: 1, b: 1 },
        { b: 2, nueva: true },
        { a: 2, b: 3 },
      ],
    }),
  );
  await pulsar(boton(t('pdf.dialog.comparar.modo.visual')));
  // De la que está sola no hay imagen que pedir.
  expect(visuales).toEqual([['1-1 0-2 2-3', 48, false]]);
  expect(vista().textContent).toContain(t('pdf.dialog.comparar.visual.soloB', { n: 2 }));
  await pulsar(boton(t('nav.nextItem')));
  expect(visuales.at(-1)).toEqual(['2-3', 48, false]);
  expect(vista().querySelector('img')!.alt).toContain('2 → 3');
});

test('con lo que se firmó, eso va el primero y no se cambian de sitio', async () => {
  await abrir(resultado(1, { cambios: [cambio(1)] }), {
    firmado: true,
    otro: t('pdf.compare.signed'),
  });
  const lados = [...paginas().querySelectorAll('[data-lado]')];
  // El otro, que dibuja «b», es el de la izquierda.
  expect(lados.map((l) => l.querySelector('svg')!.id.slice(-2))).toEqual(['b1', 'a1']);
  expect(vista().textContent).toContain(t('pdf.compare.signed'));
  expect(boton(t('pdf.compare.swap'))).toBeUndefined();
  expect(dice()).toBe('Cambio 1 de 1. Cambiado: viejo 1 → nuevo 1');
});

test('con una columna se ve uno cada vez, y se va al lado donde está el cambio', async () => {
  ancho = 390;
  await abrir(resultado(1, { cambios: [cambio(1), cambio(1, { hace: 'quitado', b: {} })] }));
  const lado = () =>
    [...paginas().querySelectorAll('[data-lado]')].map((l) => l.getAttribute('data-lado'));
  expect(lado()).toEqual(['b']);
  expect(pedidas).toEqual(['b1']);
  await pulsar(boton(t('pdf.compare.next')));
  // Lo quitado solo está en el primero.
  expect(lado()).toEqual(['a']);
  await pulsar(boton('v2.pdf'));
  expect(lado()).toEqual(['b']);
});

test('es un diálogo: coge el foco, sus teclas no llegan al visor, y al cerrar lo devuelve', async () => {
  const antes = document.createElement('button');
  document.body.append(antes);
  antes.focus();
  const alVisor: string[] = [];
  const oye = (e: KeyboardEvent) => alVisor.push(e.key);
  document.addEventListener('keydown', oye);
  await abrir(resultado(1, { cambios: [cambio(1)] }));
  expect(document.activeElement === vista()).toBe(true);
  await tecla('Tab', { shiftKey: true });
  expect(vista().contains(document.activeElement)).toBe(true);
  const ultimo = document.activeElement;
  await tecla('Tab');
  expect(vista().contains(document.activeElement)).toBe(true);
  expect(document.activeElement === ultimo).toBe(false);
  await tecla('a');
  expect(alVisor).toEqual([]);
  // Con la lista abierta, Escape cierra la lista.
  await pulsar(boton(t('pdf.compare.list')));
  await tecla('Escape');
  expect(salidas).toBe(0);
  await tecla('Escape');
  expect(salidas).toBe(1);
  // Si el que tenía el foco se apaga, las teclas llegan al documento.
  (document.activeElement as HTMLElement).blur();
  expect(document.activeElement === document.body).toBe(true);
  await tecla('Escape');
  expect(salidas).toBe(2);
  expect(alVisor).toEqual([]);
  await act(() => render(null, host));
  expect(sueltas).toBe(1);
  expect(document.activeElement === antes).toBe(true);
  document.removeEventListener('keydown', oye);
  antes.remove();
});

test('el tamaño, con los botones y con el teclado, y ampliar pide más ancho para las dos', async () => {
  await abrir(resultado(1, { cambios: [cambio(1)] }));
  const hoja = () => paginas().querySelector<HTMLElement>('[data-pagina]')!.style.width;
  expect(hoja()).toBe('488px');
  await pulsar(boton(t('pdf.zoom.in')));
  expect(hoja()).toBe('610px');
  await tecla('+', { ctrlKey: true });
  expect(hoja()).toBe('732px');
  await tecla('0', { ctrlKey: true });
  expect(hoja()).toBe('488px');
  for (let i = 0; i < 2; i++) await tecla('-', { ctrlKey: true });
  expect(hoja()).toBe('244px');
  expect(boton(t('pdf.zoom.out')).disabled).toBe(true);
});

test('al ampliar, el cambio en que se está no se mueve de donde se ve', async () => {
  await abrir(resultado(1, { cambios: [cambio(1)] }));
  // La marca, a 400 px del borde de su columna y a 300 de la ventana.
  const suya = marcas('[data-elegida]')[0]!;
  suya.getBoundingClientRect = () => new DOMRect(380, 290, 40, 20);
  paginas().dispatchEvent(new Event('scroll'));
  await pulsar(boton(t('pdf.zoom.in')));
  await pulsar(boton(t('pdf.zoom.in')));
  // A 150 %, lo que estaba a 400 de 488 está a 600: hay que correr 200.
  expect(Math.round(paginas().scrollLeft)).toBe(200);
  expect(Math.round(paginas().scrollTop)).toBe(Math.round((300 - 28) * 1.5 + 28 - 300));
});
