/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * LOS ARTÍCULOS: seguir uno de zona en zona, marcar las de otro y lo que pide cada opción —el
 * motor lee esos mismos datos (`CambioDeArticulo`, en `apps/nucleo/pdf/pdfarticulos.go`)—, sin
 * que el foco se pierda por el camino. Con el documento de verdad, en `vista.test.tsx`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { useEffect, useState } from 'preact/hooks';
import { act } from 'preact/test-utils';
import { docsT } from '../i18n';
import type { Articulo, Contenido, Pagina } from './api';
import {
  ArticulosDelDocumento,
  FranjaDeArticulos,
  useArticulos,
  ZonasDeArticulo,
  type EnArticulos,
} from './Articulos';
import { FuenteContext, type FuentePdf } from './fuente';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
let host: HTMLDivElement;
let hay: Articulo[];
let sale: boolean;
let pedidos: Record<string, unknown>[];
let pasos: unknown[];
/** Lo que hay montado: sus artículos y con qué se cambia el documento. */
let articulosDeAhora: EnArticulos;
let otroDocumento: (c: Contenido) => void;

const fuente = { articulos: async () => ({ articulos: hay }) } as unknown as FuentePdf;
const hoja = (numero: number) =>
  ({ numero, ancho: 600, alto: 800, caja: [0, 0, 600, 800], giro: 0 }) as unknown as Pagina;
const con = (total = 2) => ({ total, articulos: hay.length }) as Contenido;

function Panel() {
  const [contenido, setContenido] = useState(con);
  const [herramienta, setHerramienta] = useState(false);
  const articulos = useArticulos({
    contenido,
    onVer: (z, primera) => pasos.push([z.pagina, z.rect[0], primera]),
    onDejar: () => pasos.push('dejar'),
    onMarcar: (si) => {
      pasos.push(si ? 'marcar' : 'soltar');
      setHerramienta(si);
    },
  });
  useEffect(() => {
    [articulosDeAhora, otroDocumento] = [articulos, setContenido];
  }, [articulos]);
  const onAplicar = (cuerpo: Record<string, unknown>) => {
    pedidos.push(cuerpo.datos as Record<string, unknown>);
    expect(cuerpo.op).toBe('cambiar-articulo');
    if (sale) setContenido(con());
    return Promise.resolve(sale);
  };
  return (
    <FuenteContext.Provider value={fuente}>
      <ArticulosDelDocumento
        {...{ t, articulos, onAplicar }}
        path="/a.pdf"
        clave=""
        documento={contenido}
        total={hay.length}
        trabajando={false}
      />
      <FranjaDeArticulos
        {...{ t, articulos, onAplicar }}
        pagina={hoja(2)}
        conHerramienta={herramienta}
        trabajando={false}
      />
      {/* oxlint-disable-next-line jsx-a11y/no-noninteractive-tabindex -- como en `PdfApp` */}
      <div role="region" data-herramienta="mano" tabIndex={0} aria-label="Las hojas">
        {[1, 2].map((n) => (
          <div key={n} data-hoja={n}>
            <ZonasDeArticulo {...{ t, articulos }} pagina={hoja(n)} />
          </div>
        ))}
      </div>
    </FuenteContext.Provider>
  );
}

const calma = () => act(() => new Promise((r) => setTimeout(r, 0)));
const nombre = (x: Element | null) => x?.getAttribute('aria-label') ?? x?.textContent;
const boton = (que: string) =>
  [...document.querySelectorAll<HTMLElement>('button,[role=menuitem]')]
    .reverse()
    .find((x) => nombre(x) === que);
const pulsar = async (que: string) => {
  const b = boton(que);
  if (!b) throw new Error(`no hay «${que}»`);
  await act(async () => {
    b.focus();
    b.click();
  });
  await calma();
};
const conTitulo = async (antes: string, titulo: string) => {
  const campo = document.querySelector<HTMLInputElement>('#sytue-prompt')!;
  expect(campo.value).toBe(antes);
  await act(async () => {
    campo.value = titulo;
    campo.dispatchEvent(new Event('input', { bubbles: true }));
  });
  // El diálogo va en el idioma de la suite: el suyo es el último.
  await act(async () =>
    [...campo.closest('[role=dialog]')!.querySelectorAll('button')].at(-1)!.click(),
  );
  await calma();
};
const enfocado = () => nombre(document.activeElement);
const opciones = (v: string) => t('pdf.article.options', { v });
const dice = () => host.querySelector('[role=group] [role=status]')?.textContent;
const zonas = () =>
  [...host.querySelectorAll<HTMLElement>('[data-zona-de-articulo]')].map((z) =>
    [
      (z.parentElement as HTMLElement).dataset.hoja,
      z.style.left,
      z.style.top,
      z.style.width,
      z.textContent,
    ].join(' '),
  );

beforeEach(async () => {
  hay = [
    {
      titulo: 'Crónica',
      cajas: [
        { pagina: 0, rect: [60, 400, 300, 720] },
        { pagina: 1, rect: [300, 0, 600, 800] },
      ],
    },
    { titulo: '', cajas: [{ pagina: 1, rect: [0, 0, 60, 80] }] },
    { titulo: 'Roto', cajas: [] },
  ];
  [sale, pedidos, pasos] = [true, [], []];
  host = document.createElement('div');
  document.body.appendChild(host);
  act(() => render(<Panel />, host));
  await act(async () => {
    host.querySelector('details')!.open = true;
    host.querySelector('details')!.dispatchEvent(new Event('toggle'));
  });
  await calma();
});
afterEach(() => {
  act(() => render(null, host));
  document.body.innerHTML = '';
});

test('se sigue de zona en zona, y al dejarlo el foco vuelve a la lista', async () => {
  const filas = [...host.querySelectorAll('li')].map((x) => x.firstElementChild!);
  const sinTitulo = t('pdf.article.untitled');
  expect(filas.map((x) => x.textContent)).toEqual([
    'Crónica1Zonas: 2',
    `${sinTitulo}2Zonas: 1`,
    'RotoZonas: 0',
  ]);
  // El roto no lleva a ningún sitio.
  expect(filas.map((x) => x.tagName)).toEqual(['BUTTON', 'BUTTON', 'SPAN']);
  await pulsar('Crónica1Zonas: 2');
  expect(dice()).toBe('CrónicaZona 1 de 2');
  expect(zonas()).toEqual(['1 10% 10% 40% ']);
  expect(enfocado()).toBe(t('nav.nextItem'));
  const vale = (que: string) => boton(que)!.getAttribute('aria-disabled') !== 'true';
  expect([vale(t('nav.previous')), vale(t('nav.nextItem'))]).toEqual([false, true]);
  await pulsar(t('nav.previous'));
  await pulsar(t('nav.nextItem'));
  expect(dice()).toBe('CrónicaZona 2 de 2');
  expect(zonas()).toEqual(['2 50% 0% 50% ']);
  expect([vale(t('nav.previous')), vale(t('nav.nextItem'))]).toEqual([true, false]);
  await pulsar(t('nav.nextItem'));
  await pulsar(t('pdf.close'));
  expect(pasos).toEqual([[0, 60, true], [1, 300, false], 'dejar']);
  expect(dice()).toBeUndefined();
  expect(enfocado()).toBe('Crónica1Zonas: 2');
  // Con el panel cerrado, a la página.
  const fila = boton('Crónica1Zonas: 2')!;
  await pulsar('Crónica1Zonas: 2');
  fila.focus = () => {};
  await pulsar(t('pdf.close'));
  expect(enfocado()).toBe('Las hojas');
});

test('se marca uno: con zonas, páginas enteras y un título', async () => {
  await pulsar(t('pdf.article.add'));
  expect(enfocado()).toBe(t('pdf.article.page', { n: '2' }));
  const guardar = () => boton(t('action.save')) as HTMLButtonElement;
  expect(guardar().disabled).toBe(true);
  await act(async () => articulosDeAhora.poner({ pagina: 0, rect: [0, 0, 60, 80] }));
  await act(async () => articulosDeAhora.poner({ pagina: 0, rect: [60, 0, 120, 80] }));
  await pulsar(t('pdf.article.page', { n: '2' }));
  expect(dice()).toBe(`${t('pdf.article.mark')}Zonas: 3`);
  expect(zonas()).toEqual(['1 0% 90% 10% 1', '1 10% 90% 10% 2', '2 0% 0% 100% 3']);
  await pulsar(t('pdf.article.unmark', { n: '3' }));
  // El botón se ha ido con su zona.
  expect(enfocado()).toBe(t('pdf.article.page', { n: '2' }));
  await pulsar(t('pdf.article.unmark', { n: '1' }));
  expect(boton(t('pdf.article.resume'))).toBeUndefined();

  // Si no se guarda, lo marcado sigue.
  sale = false;
  await pulsar(t('action.save'));
  await conTitulo('', ' ');
  expect(pedidos).toEqual([]);
  await pulsar(t('action.save'));
  await conTitulo('', ' Nuevo ');
  const suyo = { cajas: [{ pagina: 0, rect: [60, 0, 120, 80] }], titulo: 'Nuevo' };
  expect(pedidos).toEqual([suyo]);
  expect(zonas()).toHaveLength(1);
  sale = true;
  hay = [...hay, { ...suyo } as Articulo];
  await pulsar(t('action.save'));
  await conTitulo('', 'Nuevo');
  expect(pedidos).toEqual([suyo, suyo]);
  expect(dice()).toBeUndefined();
  expect(pasos).toEqual(['marcar', 'soltar', 'soltar']);
  expect(host.querySelectorAll('li')).toHaveLength(4);
});

test('se le cambian las zonas, el título o se quita', async () => {
  await pulsar(opciones('Crónica'));
  await pulsar(t('pdf.article.change'));
  expect(dice()).toBe(`${t('pdf.article.mark')}Zonas: 2`);
  await pulsar(t('pdf.article.unmark', { n: '2' }));
  await pulsar(t('action.save'));
  // Sin preguntar cómo se llama, que ya lo dice.
  expect(pedidos).toEqual([{ cual: 0, cajas: [hay[0]!.cajas[0]] }]);
  expect(enfocado()).toBe(opciones('Crónica'));

  await pulsar(opciones(t('pdf.article.untitled')));
  await pulsar(t('file.rename'));
  hay = [hay[0]!, { ...hay[1]!, titulo: 'Aviso' }, hay[2]!];
  await conTitulo('', 'Aviso');
  expect(pedidos.at(-1)).toEqual({ cual: 1, titulo: 'Aviso' });
  expect(enfocado()).toBe(opciones('Aviso'));

  await pulsar(opciones('Crónica'));
  await pulsar(t('pdf.article.remove'));
  expect(pedidos).toHaveLength(2);
  expect(document.querySelector('[role=dialog],[role=alertdialog]')!.textContent).toContain(
    t('pdf.article.confirm', { v: 'Crónica' }),
  );
  hay = hay.slice(1);
  await pulsar(t('pdf.article.remove'));
  expect(pedidos.at(-1)).toEqual({ cual: 0, quitar: true });
  expect(enfocado()).toBe(opciones('Aviso'));
});

test('se lee o se marca, no las dos cosas', async () => {
  await pulsar(t('pdf.article.add'));
  await pulsar('Crónica1Zonas: 2');
  expect(dice()).toBe('CrónicaZona 1 de 2');
  await pulsar(t('pdf.close'));
  expect(pasos.splice(0)).toEqual(['marcar', [0, 60, true], 'dejar']);
  await pulsar('Crónica1Zonas: 2');
  await pulsar(t('pdf.article.add'));
  expect(dice()).toBe(`${t('pdf.article.mark')}Zonas: 0`);
  expect(pasos).toEqual([[0, 60, true], 'dejar', 'marcar']);
});

test('lo que se hace con uno no pasa a otras páginas', async () => {
  await pulsar(t('pdf.article.add'));
  await act(async () => otroDocumento(con()));
  expect(dice()).toBeDefined();
  await act(async () => otroDocumento(con(1)));
  expect(dice()).toBeUndefined();
  expect(pasos).toEqual(['marcar', 'soltar']);
  await pulsar('Crónica1Zonas: 2');
  hay = hay.slice(1);
  await act(async () => otroDocumento(con(1)));
  expect(dice()).toBeUndefined();
});
