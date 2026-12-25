/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El panel de imprenta: que diga lo que ha encontrado el motor y dónde, que vuelva a mirar al
 * cambiar de papel o de límite, y lo que manda para hacer la copia.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { docsT } from '../i18n';
import { ErrorPDF, type Contenido } from './api';
import type { FuentePdf } from './fuente';
import { detalleDe, type InformeDeImprenta, type OpcionesDeImprenta } from './imprenta';
import { PanelDeImprenta } from './PanelDeImprenta';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
const doc = () =>
  ({
    total: 9,
    huella: { Titulo: 'Folleto' },
    paginas: Array.from({ length: 9 }, (_, i) => ({ numero: i + 1 })),
  }) as unknown as Contenido;
const informe = (con: Partial<InformeDeImprenta> = {}): InformeDeImprenta => ({
  paginas: 9,
  limites: { ppp: 225, ppplinea: 550, sangre: 3, margen: 3, tinta: 300 },
  ancho: 209.9,
  alto: 297,
  tintas: [
    { nombre: 'Cyan', paginas: 9 },
    { nombre: 'PANTONE 485 C', plana: true, color: '#d52b1e', paginas: 1 },
  ],
  problemas: [
    { codigo: 'sinIntencion', nivel: 'nota', veces: 1, sitios: [{ pagina: -1 }] },
    {
      codigo: 'tintaExcesiva',
      nivel: 'aviso',
      veces: 1,
      sitios: [{ pagina: 0, detalle: 'forma', valor: 345 }],
    },
    {
      codigo: 'imagenBorrosa',
      nivel: 'error',
      veces: 12,
      sitios: [
        { pagina: 2, rect: [10, 20, 110, 90], valor: 96.4 },
        { pagina: 4, valor: 72 },
      ],
    },
    {
      codigo: 'fuenteSinIncrustar',
      nivel: 'error',
      veces: 1,
      sitios: [{ pagina: -1, detalle: 'Arial' }],
    },
  ],
  ...con,
});
const RESUMEN = `${t('pdf.press.bad')}: 2 · ${t('pdf.press.risk')}: 1`;

let contesta: () => Promise<InformeDeImprenta>;
let pedidos: OpcionesDeImprenta[];
let vistos: (string | null)[];
let mandado: Record<string, unknown>[];
let falla: ErrorPDF | null;
let host: HTMLDivElement;

const fuente = {
  comprobarImprenta: (o: OpcionesDeImprenta) => {
    pedidos.push(o);
    return contesta();
  },
} as unknown as FuentePdf;

const esperar = () => act(async () => void (await new Promise((r) => setTimeout(r, 10))));
const pintar = async (contenido = doc()) => {
  await act(() => {
    render(
      <PanelDeImprenta
        fuente={fuente}
        clave=""
        contenido={contenido}
        onVer={(s) => vistos.push(s && `${s.pagina} ${s.rect?.join() ?? ''}`)}
        pagina={1}
        onVerEnTintas={() => undefined}
        onAplicar={async (cuerpo, _mensaje, alFallar) => {
          mandado.push(cuerpo);
          if (falla) alFallar?.(falla);
          return !falla;
        }}
        trabajando={false}
        locale="es"
        t={t}
      />,
      host,
    );
  });
  await esperar();
};
/** El perfil elegido se lee antes de mandarlo, y eso tarda lo que tarde. */
const hastaQueSeMande = async (veces: number) => {
  for (let vez = 0; vez < 200 && mandado.length < veces; vez++) await esperar();
  expect(mandado).toHaveLength(veces);
};
const estado = () => host.querySelector('[role="status"]')!.textContent;
const boton = (rotulo: string) =>
  [...document.querySelectorAll('button')].find((b) => b.textContent === rotulo)!;
const pulsar = async (rotulo: string) => {
  await act(() => boton(rotulo).click());
  await esperar();
};
const poner = async (campo: HTMLInputElement, valor: string) => {
  await act(() => {
    campo.value = valor;
    campo.dispatchEvent(new Event('change', { bubbles: true }));
  });
  await esperar();
};
const campoDe = (rotulo: string) =>
  [...document.querySelectorAll('label')]
    .filter((l) => l.textContent?.includes(rotulo))
    .at(-1)!
    .querySelector<HTMLInputElement>('input,select')!;
const PAPEL = t('pdf.poster.paper');

beforeEach(() => {
  contesta = () => Promise.resolve(informe());
  [pedidos, vistos, mandado, falla] = [[], [], [], null];
  host = document.createElement('div');
  document.body.append(host);
});
afterEach(async () => {
  await act(() => render(null, host));
  host.remove();
});

test('dice lo que ha encontrado, lo peor primero, y lleva a su sitio', async () => {
  await pintar();
  expect(estado()).toBe(RESUMEN);
  const filas = [...host.querySelectorAll('h3, li > details > summary, section > ul > li > div')];
  expect(filas.map((x) => x.textContent)).toEqual([
    t('pdf.press.bad'),
    `${t('pdf.press.blurry')}12`,
    `${t('pdf.archive.fontNotEmbedded')} (Arial)`,
    t('pdf.press.risk'),
    `${t('pdf.press.tooMuchInk')}1`,
    t('pdf.press.know'),
    t('pdf.press.noIntent'),
    t('pdf.press.inks'),
  ]);
  expect(host.textContent).toContain(`${t('pdf.press.ink.cyan')}PANTONE 485 C`);
  expect(host.textContent).toContain('209,9 × 297 mm');
  await pulsar('Página 3 · 96 ppp');
  expect(boton('Página 3 · 96 ppp').getAttribute('aria-pressed')).toBe('true');
  expect(boton('Página 1 · Forma · 345\u00a0%')).toBeDefined();
  expect(vistos.at(-1)).toBe('2 10,20,110,90');
  // Con otra lectura, lo señalado deja de estarlo.
  await pintar(doc());
  expect(vistos.at(-1)).toBeNull();
  expect(boton('Página 3 · 96 ppp').getAttribute('aria-pressed')).toBe('false');
});

test('sin nada que pueda salir mal lo dice, aunque haya notas', async () => {
  contesta = () =>
    Promise.resolve(informe({ tintas: null, problemas: [informe().problemas![0]!] }));
  await pintar();
  expect(estado()).toBe(t('pdf.press.ok'));
  expect(host.textContent).toContain(t('pdf.press.noIntent'));
});

test('al cambiar de papel o de límite vuelve a mirar, y no vale lo que llegue tarde', async () => {
  const lentas: ((i: InformeDeImprenta) => void)[] = [];
  await pintar();
  expect(campoDe(PAPEL).value).toBe('fogra39');
  contesta = () => new Promise((r) => lentas.push(r));
  await poner(campoDe(PAPEL), 'ifra26');
  await poner(campoDe(t('pdf.press.limit.photo')), '100');
  expect(pedidos).toEqual([{}, { condicion: 'ifra26' }, { condicion: 'ifra26', ppp: 100 }]);
  // Lo de antes sigue a la vista mientras tanto.
  expect(host.querySelectorAll('li > details')).toHaveLength(2);
  lentas[1]!(informe({ problemas: null }));
  lentas[0]!(informe());
  await esperar();
  expect(estado()).toBe(t('pdf.press.ok'));
  // Un límite imposible no se pide.
  await poner(campoDe(t('pdf.press.limit.photo')), '9000');
  expect(pedidos).toHaveLength(3);
});

test('el papel que ya declara el documento sale elegido, y la copia lo deja', async () => {
  contesta = () => Promise.resolve(informe({ condicion: 'FOGRA51', declara: 'PDF/X-4' }));
  await pintar();
  expect(campoDe(PAPEL).value).toBe('suyo');
  expect(host.textContent).toContain(t('pdf.press.paper.own', { name: 'FOGRA51' }));
  expect(host.textContent).toContain('297 mm · PDF/X-4');
  await pulsar(t('pdf.press.copy'));
  expect(document.querySelector('[role="dialog"]')!.textContent).toContain('(FOGRA51)');
  await pulsar(t('pdf.press.copy.run'));
  expect(mandado[0]!.campos).not.toHaveProperty('condicion');
  await poner(campoDe(PAPEL), 'fogra47');
  await poner(campoDe(PAPEL), 'suyo');
  expect(pedidos.map((x) => x.condicion)).toEqual([undefined, 'fogra47', undefined]);
});

test('si no se puede leer dice por qué, y se vuelve a intentar', async () => {
  contesta = () => Promise.reject(new ErrorPDF('x', 'pdf_print_unreadable'));
  await pintar();
  const dicho = host.querySelector('[role="alert"]')!.textContent;
  expect(dicho).toContain(t('pdf.error.press.unreadable'));
  contesta = () => Promise.resolve(informe());
  await pulsar(t('pdf.retry'));
  expect(estado()).toBe(RESUMEN);
});

test('la copia va sin los comentarios si no se piden, y el fallo no cierra el diálogo', async () => {
  await pintar();
  await poner(campoDe(PAPEL), 'fogra47');
  await pulsar(t('pdf.press.copy'));
  const dialogo = () => document.querySelector('[role="dialog"]');
  expect(dialogo()!.textContent).toContain(`Papel: ${t('pdf.press.paper.uncoated')}`);
  falla = new ErrorPDF('x', 'pdf_print_fonts', 422, { fuentes: 'Symbol' });
  await pulsar(t('pdf.press.copy.run'));
  const campos = {
    condicion: 'fogra47',
    titulo: 'Folleto',
    sangre: '0',
    anotaciones: 'sin-comentarios',
  };
  expect(mandado).toEqual([{ op: 'imprenta', campos, sufijo: t('pdf.suffix.press') }]);
  expect(document.body.textContent).toContain(t('pdf.error.press.fonts', { fuentes: 'Symbol' }));
  falla = null;
  await act(() => campoDe(t('pdf.press.copy.comments')).click());
  await act(() => campoDe(t('pdf.press.copy.marks')).click());
  const sangre = campoDe(t('pdf.press.bleed'));
  await act(() => {
    sangre.value = '5';
    sangre.dispatchEvent(new Event('input', { bubbles: true }));
  });
  await pulsar(t('pdf.press.copy.run'));
  expect(mandado[1]!.campos).toEqual({
    condicion: 'fogra47',
    titulo: 'Folleto',
    sangre: '5',
    marcas: '1',
  });
  expect(dialogo()).toBeNull();
});

test('el perfil de quien lo imprime va en la copia, y manda sobre el papel', async () => {
  await pintar();
  await poner(campoDe(PAPEL), 'ifra26');
  const f = host.querySelector<HTMLInputElement>('input[type="file"]')!;
  Object.defineProperty(f, 'files', { value: [new File(['icc'], 'prensa.icc')] });
  await act(() => void f.dispatchEvent(new Event('change', { bubbles: true })));
  await esperar();
  expect(pedidos.at(-1)).toEqual({ condicion: undefined });
  const papel = campoDe(PAPEL) as unknown as HTMLSelectElement;
  expect(papel.selectedOptions[0]!.textContent).toBe('prensa.icc');
  await pulsar(t('pdf.press.copy'));
  expect(document.querySelector('[role="dialog"]')!.textContent).toContain('Papel: prensa.icc');
  await pulsar(t('pdf.press.copy.run'));
  await hastaQueSeMande(1);
  expect(mandado[0]!.campos).toMatchObject({ perfil: btoa('icc') });
  expect(mandado[0]!.campos).not.toHaveProperty('condicion');
  // Al elegir otro papel, el perfil ya no va.
  await poner(campoDe(PAPEL), 'fogra47');
  await pulsar(t('pdf.press.copy'));
  await pulsar(t('pdf.press.copy.run'));
  await hastaQueSeMande(2);
  expect(mandado[1]!.campos).toMatchObject({ condicion: 'fogra47' });
  expect(mandado[1]!.campos).not.toHaveProperty('perfil');
});

test('de cada sitio, qué es y cuánto', () => {
  const de = (codigo: string, s: { detalle?: string; valor?: number }) =>
    detalleDe(codigo, { pagina: 0, ...s }, t, 'es');
  expect(de('rayaFina', { valor: 0.1 })).toBe('0,1 pt');
  expect(de('rayaFina', {})).toBe('');
  expect(de('letraEnVariasTintas', { valor: 8 })).toBe('8 pt');
  expect(de('otroTamano', { detalle: '210 × 148 mm' })).toBe('210 × 148 mm');
  expect(de('colorDePantalla', { detalle: 'degradado' })).toBe('Degradado');
});
