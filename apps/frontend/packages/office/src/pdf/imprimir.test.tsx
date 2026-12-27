/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * IMPRIMIR ES IMPRIMIR EL DOCUMENTO ENTERO.
 *
 * Las hojas se dibujan por lotes según se llega a ellas, así que Ctrl+P a secas sacaba
 * la página del navegador con las cuatro primeras y la cinta encima. Lo que se fija
 * aquí: que antes de llamar a `print` se piden al motor las que faltan —en lotes, sin
 * repetir las que ya están— y que en el contenedor de papel están TODAS; que Ctrl+P
 * hace lo mismo que el botón; y que lo que el documento prohíbe no se imprime ni con
 * el atajo.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { docsT } from '../i18n';
import { rangosQueFaltan, type Contenido, type Permisos } from './api';
import { conIdsDe } from './CopiaDePagina';
import { PdfApp } from './PdfApp';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
const tick = (ms = 0): Promise<void> => new Promise((r) => setTimeout(r, ms));

const TODO: Permisos = {
  Imprimir: true,
  Modificar: true,
  Copiar: true,
  Anotar: true,
  RellenarCampos: true,
  Accesibilidad: true,
  Ensamblar: true,
  ImprimirEnAlta: true,
  SoloConClaveDeDueno: false,
};

function contenido(total: number, permisos: Permisos = TODO): Contenido {
  return {
    paginas: Array.from({ length: total }, (_, i) => ({
      numero: i + 1,
      ancho: 595,
      alto: 842,
      rotacion: 0,
      caja: [0, 0, 595, 842] as [number, number, number, number],
    })),
    total,
    indice: null,
    enlaces: null,
    adjuntos: null,
    anotaciones: null,
    campos: null,
    firmas: null,
    cifrado: false,
    permisos,
    huella: {
      Autor: '',
      Creador: '',
      Productor: '',
      Titulo: '',
      Asunto: '',
      Palabras: '',
      Creado: '',
      Modificado: '',
      ConXMP: false,
      ConAdjuntos: false,
      ConJS: false,
      ParaLaWeb: false,
      Idioma: '',
    },
  };
}

/** Los rangos que se han pedido al motor, en orden; con la escala, si no es la de siempre. */
let pedidos: string[] = [];
/** Las páginas que el motor da pintadas. */
let pintadas = new Set<number>();
/** Cuántas hojas había en el contenedor de papel cada vez que se llamó a `print`. */
let alImprimir: number[] = [];
let doc: Contenido;
let montado: HTMLElement | null = null;
const fetchOriginal = globalThis.fetch;
const printOriginal = window.print;

function json(cuerpo: unknown): Response {
  return new Response(JSON.stringify(cuerpo), {
    status: 200,
    headers: { 'content-type': 'application/json' },
  });
}

beforeEach(() => {
  pedidos = [];
  pintadas = new Set();
  alImprimir = [];
  globalThis.fetch = (async (url: string, init?: RequestInit) => {
    if (String(url).includes('pdf-firmas')) return json({ received: [], sent: [] });
    const c = JSON.parse(String(init?.body ?? '{}')) as {
      op: string;
      paginas?: string;
      escala?: number;
      anotaciones?: string;
    };
    if (c.op === 'contenido') return json(doc);
    if (c.op === 'render') {
      const escala = c.escala ?? 1;
      const ver = c.anotaciones ? ` ${c.anotaciones}` : '';
      pedidos.push((escala === 1 ? c.paginas! : `${c.paginas} a ${escala}`) + ver);
      const [a, b = a] = c.paginas!.split('-').map(Number) as [number, number?];
      const paginas: Record<string, string> = {};
      for (let n = a; n <= b; n++)
        paginas[n] =
          `<svg data-n="${n}"><clipPath id="sypdf-h-p${n}-rec1"/><g clip-path="url(#sypdf-h-p${n}-rec1)"/>${pintadas.has(n) ? `<image data-mapa="${2 * escala}"/>` : ''}</svg>`;
      return json({ paginas, total: doc.total });
    }
    return json({});
  }) as typeof fetch;
  // El espía cuenta lo que ESTÁ MONTADO en el momento de imprimir: imprimir antes de
  // tener las hojas es exactamente el fallo que se corrige.
  window.print = () => {
    alImprimir.push(document.querySelectorAll('[data-impresion] [data-hoja-impresa]').length);
  };
});

afterEach(() => {
  globalThis.fetch = fetchOriginal;
  window.print = printOriginal;
  // Desmontar de verdad: el atajo de teclado de una app que se queda colgada del
  // `document` imprimiría también en la prueba siguiente.
  if (montado) render(null, montado);
  montado = null;
  document.body.innerHTML = '';
});

async function abrir(d: Contenido): Promise<HTMLElement> {
  doc = d;
  const host = document.createElement('div');
  document.body.appendChild(host);
  montado = host;
  render(<PdfApp path="/contrato.pdf" locale="es" autor="Ana" />, host);
  // Abierto de verdad: con la cinta pintada y el primer lote ya en pantalla.
  for (let i = 0; i < 200 && !host.querySelector('[data-pagina="1"] svg[data-n]'); i++)
    await tick(5);
  return host;
}

async function irAOrganizar(host: HTMLElement): Promise<void> {
  const pestana = [...host.querySelectorAll<HTMLButtonElement>('[role="tab"]')].find(
    (x) => x.textContent?.trim() === t('pdf.menu.organize'),
  )!;
  pestana.click();
  await tick();
}

const boton = (host: HTMLElement, texto: string): HTMLButtonElement | undefined =>
  [...host.querySelectorAll<HTMLButtonElement>('button')].find(
    (b) => b.textContent?.trim() === texto,
  );

async function hastaImprimir(): Promise<void> {
  for (let i = 0; i < 200 && alImprimir.length === 0; i++) await tick(5);
}

test('«Imprimir» pide las páginas que faltan y monta las veinte antes de llamar a print', async () => {
  const host = await abrir(contenido(20));
  // Abierto en la primera: el motor solo ha dibujado el primer lote.
  expect(pedidos).toEqual(['1-4']);
  await irAOrganizar(host);
  boton(host, t('pdf.menu.print'))!.click();
  await hastaImprimir();

  expect(pedidos).toEqual(['1-4', '5-8', '9-12', '13-16', '17-20']);
  expect(alImprimir).toEqual([20]);
  const hojas = [...document.querySelectorAll<HTMLElement>('[data-hoja-impresa]')];
  expect(hojas.map((h) => Number(h.dataset.hojaImpresa))).toEqual(
    Array.from({ length: 20 }, (_, i) => i + 1),
  );
  expect(hojas[19]!.querySelector('svg')?.getAttribute('data-n')).toBe('20');
  // Fuera del marco de la app, que en papel recorta al primer folio.
  expect(document.querySelector('[data-impresion]')?.parentElement).toBe(document.body);
  // Sus recursos son suyos: los de la copia de pantalla están apagados en papel.
  expect(hojas[19]!.querySelector('clipPath')?.id).toBe('sypdf-papel-h-p20-rec1');
  expect(hojas[19]!.querySelector('g')?.getAttribute('clip-path')).toBe(
    'url(#sypdf-papel-h-p20-rec1)',
  );
  // Lo de pantalla no va al papel: el panel y el documento a medio dibujar.
  expect(host.querySelector('#pdf-panel')?.closest('.sytue-no-print')).not.toBeNull();
  expect(document.querySelector('[data-impresion]')?.closest('.sytue-no-print')).toBeNull();

  // Al cerrar el diálogo de impresión las hojas se desmontan.
  window.dispatchEvent(new Event('afterprint'));
  await tick();
  expect(document.querySelector('[data-impresion]')).toBeNull();
});

test('ninguna copia de una página usa los identificadores de otra', async () => {
  const host = await abrir(contenido(3));
  // En el móvil el panel no se ve: la hoja, que va detrás, se quedaba sin degradados ni recortes.
  const sinRepetir = (cuantas: number) => {
    const ids = [...document.querySelectorAll('clipPath')].map((e) => e.id);
    expect([ids.length, new Set(ids).size]).toEqual([cuantas, cuantas]);
    for (const e of document.querySelectorAll('[clip-path]'))
      expect(e.getAttribute('clip-path')).toBe(`url(#${e.previousElementSibling!.id})`);
  };
  sinRepetir(6);
  // Y la miniatura no mete el texto de la página en el nombre de su botón.
  expect(host.querySelector('button clipPath')!.closest('[aria-hidden="true"]') === null).toBe(
    false,
  );
  await irAOrganizar(host);
  boton(host, t('pdf.menu.pages'))!.click();
  await tick(20);
  sinRepetir(9);
  document
    .querySelector('[role="dialog"]')!
    .dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
  await tick(20);
  const vista = [...host.querySelectorAll<HTMLButtonElement>('[role="tab"]')].find(
    (x) => x.textContent?.trim() === t('ribbon.tab.view'),
  )!;
  vista.click();
  await tick();
  host.querySelector<HTMLButtonElement>(`[aria-label="${t('slides.present')}"]`)!.click();
  await tick(20);
  sinRepetir(7);
  const enseñada = document.querySelector('[data-diapositiva] clipPath')!;
  expect(enseñada.closest('[aria-hidden]') === null).toBe(true);
});

test('de una copia solo cambian los identificadores: el grosor mínimo sigue siendo el del papel', () => {
  const estilo =
    '<style>@font-face{font-family:"sypdf-h-p1-"}.sypdf-h-p1-f1{stroke-width:var(--sypdf-px,.5px)}</style>';
  expect(
    conIdsDe('papel', `<svg id="sypdf-h-p1-g1">${estilo}<use href="#sypdf-h-p1-g1"/></svg>`),
  ).toBe(`<svg id="sypdf-papel-h-p1-g1">${estilo}<use href="#sypdf-papel-h-p1-g1"/></svg>`);
});

test('una página pintada va al papel con más detalle que a la pantalla', async () => {
  pintadas = new Set([2]);
  await abrir(contenido(6));
  document.dispatchEvent(new KeyboardEvent('keydown', { key: 'p', ctrlKey: true }));
  await hastaImprimir();
  expect(pedidos.at(-1)).toBe('2 a 2');
  const hoja = document.querySelector('[data-hoja-impresa="2"]')!;
  expect(hoja.querySelector('[data-mapa]')?.getAttribute('data-mapa')).toBe('4');
  expect((hoja as HTMLElement).style.getPropertyValue('--sypdf-px')).toBe('0.24px');
});

test('sin los comentarios, tampoco los lleva la que se vuelve a pedir con más detalle', async () => {
  pintadas = new Set([2]);
  const host = await abrir(contenido(2));
  pedidos = [];
  await irAOrganizar(host);
  boton(host, t('pdf.print.some'))!.click();
  await tick();
  const dialogo = document.querySelector('[role="dialog"]')!;
  const paginas = dialogo.querySelector('input')!;
  paginas.value = '2';
  paginas.dispatchEvent(new Event('input', { bubbles: true }));
  const que = dialogo.querySelector<HTMLSelectElement>('select:has(option[value="solo-pagina"])')!;
  que.value = 'solo-pagina';
  que.dispatchEvent(new Event('change', { bubbles: true }));
  await tick();
  paginas.form!.requestSubmit();
  await hastaImprimir();
  expect(pedidos).toEqual(['2-2 solo-pagina', '2 a 2 solo-pagina']);
});

test('Ctrl+P imprime el documento entero, no la página del navegador', async () => {
  await abrir(contenido(20));
  const e = new KeyboardEvent('keydown', { key: 'p', ctrlKey: true, cancelable: true });
  document.dispatchEvent(e);
  expect(e.defaultPrevented).toBe(true);
  await hastaImprimir();
  expect(alImprimir).toEqual([20]);
});

test('lo que el documento prohíbe imprimir no se imprime: ni el botón ni el atajo', async () => {
  const host = await abrir(contenido(6, { ...TODO, Imprimir: false, SoloConClaveDeDueno: true }));
  await irAOrganizar(host);
  const b = boton(host, t('pdf.menu.print'))!;
  expect(b.disabled).toBe(true);
  expect(b.title).toBe(t('pdf.blocked.print'));

  const e = new KeyboardEvent('keydown', { key: 'p', ctrlKey: true, cancelable: true });
  document.dispatchEvent(e);
  expect(e.defaultPrevented).toBe(true);
  await tick(20);
  expect(alImprimir).toEqual([]);
  expect(pedidos).toEqual(['1-4']);
  expect(host.querySelector('[role="alert"]')?.textContent).toContain(t('pdf.blocked.print'));
});

test('«Descargar» está en la cinta y baja el original de Drive', async () => {
  const host = await abrir(contenido(3));
  await irAOrganizar(host);
  const a = [...host.querySelectorAll<HTMLAnchorElement>('a')].find(
    (x) => x.textContent?.trim() === t('pdf.menu.download'),
  );
  expect(a).toBeDefined();
  expect(a!.getAttribute('href')).toContain(
    `/api/pdf-descargar?path=${encodeURIComponent('/contrato.pdf')}`,
  );
  expect(a!.hasAttribute('download')).toBe(true);
});

test('los rangos que faltan van en lotes y no repiten lo que ya está dibujado', () => {
  const ya = (ns: number[]): Record<number, string> =>
    Object.fromEntries(ns.map((n) => [n, '<svg/>']));
  expect(rangosQueFaltan(ya([1, 2, 3, 4]), 10, 4)).toEqual([
    [5, 8],
    [9, 10],
  ]);
  // Un hueco en medio (se pasó por la 6) corta el tramo.
  expect(rangosQueFaltan(ya([1, 6]), 8, 4)).toEqual([
    [2, 5],
    [7, 8],
  ]);
  // Una que el motor no supo dibujar ('') cuenta como dibujada: no se reintenta.
  expect(rangosQueFaltan({ 1: '', 2: '<svg/>' }, 2, 4)).toEqual([]);
  expect(rangosQueFaltan({}, 0, 4)).toEqual([]);
});

test('imprimir con marcas, sangrado, sobreimpresión y marcadores pide el PDF al motor', async () => {
  const peticiones: Record<string, unknown>[] = [];
  const docConIndice: Contenido = {
    ...contenido(6),
    indice: [
      { titulo: 'Portada', pagina: 0, nivel: 0, abierto: true },
      { titulo: 'Capítulo 1', pagina: 1, nivel: 0, abierto: true },
      { titulo: 'Sección 1.1', pagina: 2, nivel: 1, abierto: false },
      { titulo: 'Anexo', pagina: 4, nivel: 0, abierto: false },
    ],
  };
  const origCreate = URL.createObjectURL;
  const origRevoke = URL.revokeObjectURL;
  const blobs: Blob[] = [];
  URL.createObjectURL = (b: Blob) => {
    blobs.push(b);
    return `blob:impresion-prueba-${blobs.length}`;
  };
  URL.revokeObjectURL = () => undefined;
  try {
    const host = await abrir(docConIndice);
    const fetchAntes = globalThis.fetch;
    globalThis.fetch = (async (url: string, init?: RequestInit) => {
      if (String(url).includes('pdf-aplicar')) {
        peticiones.push(JSON.parse(String(init?.body ?? '{}')) as Record<string, unknown>);
        return new Response('%PDF-impresion', {
          status: 200,
          headers: { 'content-type': 'application/pdf' },
        });
      }
      return fetchAntes(url, init);
    }) as typeof fetch;

    await irAOrganizar(host);
    // 1) Marcas de corte con sangrado personalizado + sobreimpresión sobre páginas concretas.
    boton(host, t('pdf.print.some'))!.click();
    await tick();
    let dialogo = document.querySelector('[role="dialog"]')!;
    const paginas = dialogo.querySelector<HTMLInputElement>('input')!;
    paginas.value = '2-4';
    paginas.dispatchEvent(new Event('input', { bubbles: true }));
    const casilla = (texto: string) =>
      [...dialogo.querySelectorAll('label')]
        .find((l) => l.textContent?.includes(texto))!
        .querySelector<HTMLInputElement>('input[type="checkbox"]')!;
    casilla(t('pdf.print.marks')).click();
    await tick();
    const sangrado = dialogo.querySelector<HTMLInputElement>('input[type="number"]')!;
    expect(sangrado.value).toBe('3');
    sangrado.value = '5';
    sangrado.dispatchEvent(new Event('input', { bubbles: true }));
    casilla(t('pdf.print.overprint')).click();
    await tick();
    paginas.form!.requestSubmit();
    for (let i = 0; i < 100 && peticiones.length < 1; i++) await tick(5);
    await tick(10);

    expect(peticiones[0]).toEqual({
      path: '/contrato.pdf',
      op: 'paginas',
      destino: 'imprimir',
      campos: {
        op: 'imprimir',
        paginas: '2-4',
        marcas: '1',
        sangrado: '5',
        sobreimpresion: '1',
      },
    });
    expect(blobs.length).toBeGreaterThanOrEqual(1);
    expect(await blobs[0]!.text()).toBe('%PDF-impresion');

    // 2) Elegir por marcadores: oculta el rango de páginas y manda `marcadores` (0-based preorden) sin `paginas`.
    boton(host, t('pdf.print.some'))!.click();
    await tick();
    dialogo = document.querySelector('[role="dialog"]')!;
    casilla(t('pdf.print.byBookmarks')).click();
    await tick();
    const enviarBtn = [...dialogo.querySelectorAll<HTMLButtonElement>('button')].find(
      (b) => b.textContent?.trim() === t('pdf.menu.print'),
    )!;
    // Sin marcar ninguno, el botón queda deshabilitado.
    expect(enviarBtn.disabled).toBe(true);
    const items = [
      ...dialogo.querySelectorAll<HTMLInputElement>('[data-imprimir-marcadores] input'),
    ];
    expect(items).toHaveLength(4);
    items[0]!.click();
    items[3]!.click();
    await tick();
    expect(enviarBtn.disabled).toBe(false);
    dialogo.querySelector<HTMLFormElement>('form')!.requestSubmit();
    for (let i = 0; i < 100 && peticiones.length < 2; i++) await tick(5);

    expect(peticiones[1]).toEqual({
      path: '/contrato.pdf',
      op: 'paginas',
      destino: 'imprimir',
      campos: {
        op: 'imprimir',
        marcadores: '0,3',
      },
    });
    expect((peticiones[1]!.campos as Record<string, string>).paginas).toBeUndefined();
  } finally {
    URL.createObjectURL = origCreate;
    URL.revokeObjectURL = origRevoke;
  }
});
