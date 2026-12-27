/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «EXPORTAR A…»: qué se le pide al motor en cada formato, con qué nombre se descarga y que, si
 * falla, el diálogo sigue abierto y dice por qué.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, beforeEach, expect, spyOn, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { docsT } from '../i18n';
import { ErrorPDF, type OpcionesDeExportar, type Pagina } from './api';
import { PasoContext } from './camposDeDialogo';
import { ExportarA, PasoDeExportar } from './ExportarA';
import { fuenteDelServidor, type FuentePdf } from './fuente';
import * as imagenes from './imagenes';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
const bajar = spyOn(imagenes, 'descargarBlob');
const fetchOriginal = globalThis.fetch;
let pedidos: unknown[][];
let contesta: () => Promise<Blob>;
let avisos: string[];
let cerrado: number;
let host: HTMLElement;

const fuente = {
  exportar: (...pedido: unknown[]) => {
    pedidos.push(pedido);
    return contesta();
  },
} as unknown as FuentePdf;

const hojas = Array.from({ length: 9 }, (_, i) => ({
  numero: i + 1,
  ancho: i === 8 ? 2384 : 595,
  alto: i === 8 ? 3370 : 842,
})) as Pagina[];

const abrir = (f: FuentePdf = fuente, formato?: OpcionesDeExportar['formato']): void =>
  void act(() =>
    render(
      <ExportarA
        t={t}
        fuente={f}
        clave="s3creta"
        nombre="Contrato"
        hojas={hojas}
        formato={formato}
        onAviso={(m) => void avisos.push(m)}
        onCerrar={() => void cerrado++}
      />,
      host,
    ),
  );

beforeEach(() => {
  pedidos = [];
  avisos = [];
  cerrado = 0;
  contesta = () => Promise.resolve(new Blob(['PK']));
  bajar.mockReset().mockImplementation(() => undefined);
  host = document.createElement('div');
  document.body.appendChild(host);
});
afterEach(() => {
  act(() => render(null, host));
  document.body.innerHTML = '';
  globalThis.fetch = fetchOriginal;
});
afterAll(() => bajar.mockRestore());

const dialogo = () => document.querySelector('[role="dialog"]')!;
const rotulos = () =>
  [...dialogo().querySelectorAll('label')].map((l) =>
    [...l.childNodes]
      .filter((n) => n.nodeType === 3)
      .map((n) => n.textContent)
      .join('')
      .trim(),
  );
const control = (rotulo: string) =>
  dialogo()
    .querySelectorAll('label')
    [rotulos().indexOf(rotulo)]!.querySelector<HTMLInputElement>('input,select')!;
const escribir = (rotulo: string, valor: string) =>
  act(async () => {
    const c = control(rotulo);
    c.value = valor;
    c.dispatchEvent(new Event(c.tagName === 'SELECT' ? 'change' : 'input', { bubbles: true }));
  });
const marcar = (rotulo: string) =>
  act(async () => {
    const c = control(rotulo);
    c.checked = true;
    c.dispatchEvent(new Event('change', { bubbles: true }));
  });
const enviar = () =>
  act(async () => {
    dialogo()
      .querySelector('form')!
      .dispatchEvent(new Event('submit', { cancelable: true }));
    await new Promise((r) => setTimeout(r, 5));
  });
const enviarBoton = () => dialogo().querySelector<HTMLButtonElement>('button[type="submit"]')!;
const pie = () => dialogo().textContent ?? '';

test('cada formato enseña y manda solo lo suyo, y se descarga con el nombre del PDF', async () => {
  abrir();
  expect(rotulos()).toEqual(['Formato', 'Páginas', 'Cuáles', 'Cómo queda', 'Sin imágenes']);
  expect(control('Cómo queda').getAttribute('aria-describedby')).toBe(
    [...dialogo().querySelectorAll('p')].find((p) =>
      p.textContent?.includes(t('pdf.export.layout.flow.note')),
    )!.id,
  );
  await enviar();
  await escribir('Cómo queda', 'page');
  expect(pie()).toContain(t('pdf.export.layout.page.note'));
  await escribir('Páginas', ' 1-3,5 ');
  await marcar('Sin imágenes');
  await enviar();

  // El RTF tiene las mismas opciones que Word, y se quedan como estaban.
  await escribir('Formato', 'rtf');
  expect(rotulos()).toEqual(['Formato', 'Páginas', 'Cuáles', 'Cómo queda', 'Sin imágenes']);
  expect(dialogo().querySelector('option[value=rtf]')?.textContent).toBe('RTF (.rtf)');
  await enviar();

  await escribir('Formato', 'xlsx');
  expect(rotulos()).toEqual([
    'Formato',
    'Páginas',
    'Cuáles',
    'Hojas de cálculo',
    'Solo las tablas',
  ]);
  await escribir('Hojas de cálculo', 'una');
  await marcar('Solo las tablas');
  await enviar();
  await escribir('Formato', 'pptx');
  expect(rotulos()).toEqual(['Formato', 'Páginas', 'Cuáles', 'Sin imágenes']);
  await enviar();
  await escribir('Formato', 'txt');
  expect(rotulos()).toEqual(['Formato', 'Páginas', 'Cuáles']);
  await enviar();

  const nombres = { documento: 'Contrato' };
  const deHojas = { tabla: 'Tabla', pagina: 'Página {n}', texto: 'Texto', ...nombres };
  expect(pedidos).toEqual([
    ['', { formato: 'docx', como_la_hoja: false, sin_imagenes: false, nombres }, 's3creta'],
    ['1-3,5', { formato: 'docx', como_la_hoja: true, sin_imagenes: true, nombres }, 's3creta'],
    ['1-3,5', { formato: 'rtf', como_la_hoja: true, sin_imagenes: true, nombres }, 's3creta'],
    ['1-3,5', { formato: 'xlsx', hojas: 'una', solo_tablas: true, nombres: deHojas }, 's3creta'],
    ['1-3,5', { formato: 'pptx', sin_imagenes: true, nombres }, 's3creta'],
    ['1-3,5', { formato: 'txt', nombres }, 's3creta'],
  ]);
  expect(bajar.mock.calls.map((c) => c[1])).toEqual([
    'Contrato.docx',
    'Contrato.docx',
    'Contrato.rtf',
    'Contrato.xlsx',
    'Contrato.pptx',
    'Contrato.txt',
  ]);
  expect(avisos[3]).toBe('Exportado como Contrato.xlsx.');
  expect(cerrado).toBe(6);
});

test('en imágenes se eligen la resolución, el color, la calidad y si van todas en una', async () => {
  abrir(fuente, 'png');
  const deTodas = ['Formato', 'Páginas', 'Cuáles', 'Resolución', 'Color'];
  expect(rotulos()).toEqual([
    ...deTodas,
    'Entrelazado (progresivo)',
    'Todas las páginas en una sola imagen',
  ]);
  await escribir('Páginas', '2,2');
  await escribir('Resolución', '300');
  await enviar();
  await escribir('Páginas', '1-3');
  await marcar('Entrelazado (progresivo)');
  await marcar('Todas las páginas en una sola imagen');
  await escribir('Color', 'gris');
  await enviar();
  await escribir('Formato', 'jpg');
  expect(rotulos()).toEqual([...deTodas, 'Calidad', 'Todas las páginas en una sola imagen']);
  await escribir('Calidad', '50');
  await enviar();
  await escribir('Formato', 'tiff');
  expect(rotulos()).toEqual(deTodas);
  await escribir('Color', 'bn');
  await enviar();

  const nombres = { documento: 'Contrato' };
  expect(pedidos.map((p) => p.slice(0, 2))).toEqual([
    ['2', { formato: 'png', ppp: 300, color: '', nombres }],
    ['1-3', { formato: 'png', ppp: 300, color: 'gris', una: true, entrelazado: true, nombres }],
    ['1-3', { formato: 'jpg', ppp: 300, color: 'gris', calidad: 50, una: true, nombres }],
    ['1-3', { formato: 'tiff', ppp: 300, color: 'bn', desde: 0, sigue: false, nombres }],
  ]);
  expect(bajar.mock.calls.map((c) => c[1])).toEqual([
    'Contrato-2.png',
    'Contrato.png',
    'Contrato.jpg',
    'Contrato.tiff',
  ]);
});

test('si a esa resolución no cabe, dice a cuál saldrá', async () => {
  abrir(fuente, 'png');
  const nota = () => control('Resolución').getAttribute('aria-describedby');
  expect([nota(), pie().includes('saldrá a')]).toEqual([null, false]);
  await escribir('Resolución', '600');
  expect(pie()).toContain('Para que quepa en una imagen, saldrá a 318 ppp.');
  expect(document.getElementById(nota()!)?.textContent).toContain('318 ppp');
  await escribir('Páginas', '1-8');
  expect(nota()).toBeNull();
  await marcar('Todas las páginas en una sola imagen');
  expect(pie()).toContain('saldrá a 451 ppp.');
  await escribir('Formato', 'tiff');
  expect(nota()).toBeNull();
});

test('muchas páginas se piden por tandas, y se va diciendo por cuál va', async () => {
  const espera: ((b: Blob) => void)[] = [];
  contesta = () => new Promise((r) => void espera.push(r));
  const seguir = (b: Blob) =>
    act(async () => {
      espera.shift()!(b);
      await new Promise((r) => setTimeout(r, 5));
    });
  abrir(fuente, 'tiff');
  await escribir('Resolución', '300');
  await escribir('Páginas', '1-8');
  await enviar();
  expect(dialogo().querySelector('[role="status"]')).toBeNull();
  await seguir(new Blob(['II*']));
  expect(dialogo().querySelector('[role="status"]')!.textContent).toBe('Guardando 5 de 8…');
  await seguir(new Blob(['fin']));
  expect(pedidos.map((p) => p[0])).toEqual(['1-5', '6-8']);
  expect(await bajar.mock.calls[0]![0].text()).toBe('II*fin');
  // Cerrado a medias, no pide el resto.
  abrir(fuente, 'tiff');
  await enviar();
  act(() => render(null, host));
  await seguir(new Blob(['II*']));
  expect([pedidos.length, bajar.mock.calls.length]).toEqual([3, 1]);
});

test('si falla una tanda lo dice, y ya no va por ninguna', async () => {
  contesta = () =>
    pedidos.length > 1 ? Promise.reject(new Error('sin red')) : Promise.resolve(new Blob(['II*']));
  abrir(fuente, 'tiff');
  await escribir('Resolución', '300');
  await escribir('Páginas', '1-8');
  await enviar();
  expect(pedidos).toHaveLength(2);
  expect(dialogo().querySelector('[role="alert"]')).not.toBeNull();
  expect(pie()).not.toContain('Guardando');
  expect([bajar.mock.calls.length, cerrado]).toEqual([0, 0]);
});

test('si no hay nada que exportar lo dice al pie, sin cerrarse', async () => {
  contesta = () => Promise.reject(new ErrorPDF('nothing to export', 'pdf_export_empty', 422));
  abrir();
  await enviar();
  expect(pie()).toContain(t('pdf.export.empty'));
  await escribir('Formato', 'xlsx');
  await enviar();
  expect(pie()).toContain(t('pdf.export.empty'));
  await marcar('Solo las tablas');
  await enviar();
  expect(pie()).toContain(t('pdf.export.noTables'));
  contesta = () => Promise.reject(new ErrorPDF('x', 'pdf_copy_not_allowed', 422));
  await enviar();
  expect(pie()).toContain(t('pdf.blocked.copy'));
  contesta = () => Promise.reject(new ErrorPDF('nothing to export', 'pdf_export_empty', 422));
  // Marcado para Excel, en otro formato no cuenta.
  await escribir('Formato', 'html');
  await enviar();
  expect(pie()).toContain(t('pdf.export.empty'));
  expect([bajar.mock.calls.length, avisos.length, cerrado]).toEqual([0, 0, 0]);
  expect(enviarBoton().disabled).toBe(false);
});

test('como paso de una acción sale con lo que tenía', async () => {
  const pasos: OpcionesDeExportar[] = [
    { formato: 'docx', como_la_hoja: true, sin_imagenes: true },
    {
      formato: 'xlsx',
      hojas: 'pagina',
      solo_tablas: true,
      nombres: { tabla: 'Tabla', pagina: 'Página {n}', texto: 'Texto' },
    },
    { formato: 'png', ppp: 150, color: '', entrelazado: true },
    { formato: 'jpg', ppp: 200, color: 'bn', calidad: 95, una: true },
    { formato: 'tiff', ppp: 96, color: '' },
  ];
  const elegidos: unknown[] = [];
  for (const datos of pasos) {
    act(() =>
      render(
        <PasoContext.Provider
          value={{ op: 'exportar', titulo: '', guardar: true, campos: {}, datos }}
        >
          <PasoDeExportar
            t={t}
            onAplicar={(x) => Promise.resolve(elegidos.push(x) > 0)}
            onCerrar={() => void cerrado++}
          />
        </PasoContext.Provider>,
        host,
      ),
    );
    expect(rotulos()).not.toContain('Páginas');
    await enviar();
    act(() => render(null, host));
  }
  expect(elegidos).toEqual(pasos.map((datos) => ({ op: 'exportar', datos })));
  expect([cerrado, pedidos.length]).toEqual([5, 0]);
});

test('mientras se exporta no se pide otra vez, y cerrado a medias no se descarga', async () => {
  let acabar!: (b: Blob) => void;
  contesta = () => Promise.reject(new ErrorPDF('x', 'pdf_export_empty', 422));
  abrir();
  await enviar();
  expect(pie()).toContain(t('pdf.export.empty'));
  contesta = () => new Promise((r) => void (acabar = r));
  await enviar();
  expect(pie()).not.toContain(t('pdf.export.empty'));
  expect([enviarBoton().disabled, enviarBoton().textContent]).toEqual([true, t('pdf.working')]);
  await enviar();
  expect(pedidos).toHaveLength(2);
  act(() => render(null, host));
  await act(async () => acabar(new Blob(['PK'])));
  expect([bajar.mock.calls.length, avisos.length]).toEqual([0, 0]);
});

test('el servidor contesta el fichero, o el código de por qué no', async () => {
  let cuerpo: unknown;
  let respuesta = new Response('PK');
  globalThis.fetch = ((_: unknown, o?: RequestInit) => {
    cuerpo = JSON.parse(o?.body as string);
    return Promise.resolve(respuesta);
  }) as typeof fetch;
  abrir(fuenteDelServidor('/a.pdf'));
  await enviar();
  expect(cuerpo).toEqual({
    path: '/a.pdf',
    op: 'exportar',
    paginas: '',
    exportar: {
      formato: 'docx',
      como_la_hoja: false,
      sin_imagenes: false,
      nombres: { documento: 'Contrato' },
    },
    clave: 's3creta',
  });
  expect(await bajar.mock.calls[0]![0].text()).toBe('PK');
  respuesta = Response.json({ error: 'pdf_failed', code: 'pdf_export_empty' }, { status: 422 });
  await enviar();
  expect(pie()).toContain(t('pdf.export.empty'));
});
