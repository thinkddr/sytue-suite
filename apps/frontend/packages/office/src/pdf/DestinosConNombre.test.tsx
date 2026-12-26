/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * LOS DESTINOS CON NOMBRE BAJO EL ÍNDICE: lo que pide cada opción —el motor lee esos mismos
 * datos (`CambioDeDestino`, en `apps/nucleo/pdf/pdfdestinos.go`)—, lo que se avisa antes de
 * quitar uno que se usa, y que el foco vuelve a su sitio cuando llega la lista nueva.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { useState } from 'preact/hooks';
import { act } from 'preact/test-utils';
import { docsT } from '../i18n';
import type { DestinoConNombre } from './api';
import { DestinosConNombre } from './DestinosConNombre';
import { FuenteContext, type FuentePdf } from './fuente';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
let host: HTMLDivElement;
let hay: DestinoConNombre[];
let cuantos: number;
let falla: boolean;
let sale: boolean;
let lecturas: number;
let pedidos: Record<string, unknown>[];
let idas: unknown[][];
/** Lo que se ve; cambia mientras se escribe el nombre. */
let viendo: { pagina: number; altura: number };

const fuente = {
  destinos: async () => {
    lecturas++;
    if (falla) throw new Error('red');
    return { destinos: hay, total: cuantos || hay.length };
  },
} as unknown as FuentePdf;

function Panel() {
  const [documento, setDocumento] = useState({});
  return (
    <FuenteContext.Provider value={fuente}>
      <DestinosConNombre
        t={t}
        path="/a.pdf"
        clave=""
        documento={documento}
        total={hay.length}
        paginaActual={3}
        sitio={() => viendo}
        onIrA={(...x) => idas.push(x)}
        trabajando={false}
        onAplicar={(cuerpo) => {
          pedidos.push(cuerpo.datos as Record<string, unknown>);
          expect(cuerpo.op).toBe('cambiar-destino');
          if (sale) setDocumento({});
          return Promise.resolve(sale);
        }}
      />
    </FuenteContext.Provider>
  );
}

const calma = () => act(() => new Promise((r) => setTimeout(r, 0)));
const botones = () => [...document.querySelectorAll<HTMLElement>('button,[role=menuitem]')];
const nombre = (x: Element) => x.getAttribute('aria-label') ?? x.textContent;
const pulsar = async (que: string) => {
  const b = botones()
    .reverse()
    .find((x) => nombre(x) === que);
  if (!b) throw new Error(`no hay «${que}»`);
  await act(async () => {
    b.focus();
    b.click();
  });
  await calma();
};
const escribir = async (campo: HTMLInputElement, valor: string) => {
  await act(async () => {
    campo.value = valor;
    campo.dispatchEvent(new Event('input', { bubbles: true }));
  });
};
const pregunta = () => document.querySelector<HTMLInputElement>('#sytue-prompt')!;
/** El diálogo va en el idioma de la suite: el suyo es el último. */
const guardar = async () => {
  const b = [...pregunta().closest('[role=dialog]')!.querySelectorAll('button')].at(-1)!;
  await act(async () => b.click());
  await calma();
};
const opciones = (v: string) => t('pdf.dest.options', { v });
const filas = () => [...host.querySelectorAll('li')].map((x) => x.firstElementChild!.textContent);
const abrir = async () => {
  await act(async () => {
    host.querySelector('details')!.open = true;
    host.querySelector('details')!.dispatchEvent(new Event('toggle'));
  });
  await calma();
};

beforeEach(() => {
  hay = [
    { id: 'Yg==', nombre: 'b', pagina: 0, altura: 80, zoom: '150', enlaces: 2, marcadores: 1 },
    { id: 'YQ==', nombre: 'a', pagina: 4 },
    { id: 'Yw==', nombre: 'c', pagina: -1 },
  ];
  [cuantos, falla, sale, lecturas] = [0, false, true, 0];
  [pedidos, idas] = [[], []];
  viendo = { pagina: 2, altura: 40 };
  host = document.createElement('div');
  document.body.appendChild(host);
  act(() => render(<Panel />, host));
});
afterEach(() => {
  act(() => render(null, host));
  document.body.innerHTML = '';
});

test('no se leen hasta que se abre, y pulsar uno lleva a su altura', async () => {
  await calma();
  expect(lecturas).toBe(0);
  expect(host.querySelector('summary')!.textContent).toBe(`${t('pdf.dest.title')}3`);
  await abrir();
  expect(filas()).toEqual([
    'a5',
    'b1150 % · Enlaces: 2 · Marcadores: 1',
    `c${t('pdf.dest.noTarget')}`,
  ]);
  const [a, b] = [...host.querySelectorAll('li')].map((x) => x.firstElementChild as HTMLElement);
  b!.click();
  a!.click();
  expect(idas).toEqual([
    [1, false, 80],
    [5, false, undefined],
  ]);
  // El que no lleva a ninguna página no es un botón, y se puede arreglar igual.
  expect(host.querySelectorAll('li')[2]!.querySelectorAll('button')).toHaveLength(1);
  await pulsar(opciones('c'));
  await pulsar(t('pdf.dest.move'));
  expect(pedidos).toEqual([{ id: 'Yw==', sitio: { pagina: 2, altura: 40 } }]);
});

test('uno nuevo se pone donde se estaba al pedirlo, y un nombre que ya está no vale', async () => {
  await abrir();
  await pulsar(t('pdf.dest.add', { n: '3' }));
  viendo = { pagina: 7, altura: 0 };
  await escribir(pregunta(), 'a');
  expect(document.body.textContent).toContain(t('pdf.error.destName'));
  await escribir(pregunta(), ' nuevo ');
  hay = [...hay, { id: 'bg==', nombre: 'nuevo', pagina: 2 }];
  await guardar();
  expect(pedidos).toEqual([{ nombre: 'nuevo', sitio: { pagina: 2, altura: 40 } }]);
  expect(filas()).toHaveLength(4);
});

test('al renombrar, el foco vuelve a su menú; con el mismo nombre no se pide nada', async () => {
  await abrir();
  await pulsar(opciones('b'));
  await pulsar(t('file.rename'));
  expect(pregunta().value).toBe('b');
  await guardar();
  expect(pedidos).toEqual([]);
  expect(nombre(document.activeElement!)).toBe(opciones('b'));
  await pulsar(opciones('b'));
  await pulsar(t('file.rename'));
  await escribir(pregunta(), 'zz');
  hay = [...hay.slice(1), { ...hay[0]!, id: 'eno=', nombre: 'zz' }];
  await guardar();
  expect(pedidos).toEqual([{ id: 'Yg==', nombre: 'zz' }]);
  // Era el segundo y ahora es el último.
  expect(filas().map((x) => x![0])).toEqual(['a', 'c', 'z']);
  expect(nombre(document.activeElement!)).toBe(opciones('zz'));
});

test('antes de quitar uno que se usa se dice quién se queda sin él; los demás se quitan', async () => {
  await abrir();
  await pulsar(opciones('b'));
  await pulsar(t('pdf.dest.remove'));
  expect(pedidos).toEqual([]);
  const dice = document.querySelector('[role=dialog],[role=alertdialog]')!.textContent;
  expect(dice).toContain(t('pdf.dest.confirm', { v: 'b' }));
  expect(dice).toContain('Enlaces: 2 · Marcadores: 1.');
  expect(dice).not.toContain(t('pdf.dest.opens'));
  hay = [hay[1]!, hay[2]!];
  await pulsar(t('pdf.dest.remove'));
  expect(pedidos).toEqual([{ id: 'Yg==', quitar: true }]);
  // El foco pasa al que queda en su sitio.
  expect(nombre(document.activeElement!)).toBe(opciones('c'));
  await pulsar(opciones('a'));
  await pulsar(t('pdf.dest.remove'));
  expect(pedidos.at(-1)).toEqual({ id: 'YQ==', quitar: true });
  // El que abre el documento, aunque no lo use nadie más.
  hay = [{ id: 'YQ==', nombre: 'a', pagina: 0, apertura: true }];
  await pulsar(opciones('c'));
  await pulsar(t('pdf.dest.remove'));
  await pulsar(opciones('a'));
  await pulsar(t('pdf.dest.remove'));
  expect(document.body.textContent).toContain(`${t('pdf.dest.opens')}.`);
});

test('muchos: se busca por el nombre, se ordena y se dice cuántos no se ven', async () => {
  hay = Array.from({ length: 230 }, (_, i) => ({ id: `${i}`, nombre: `s${i}`, pagina: 229 - i }));
  cuantos = 12000;
  await abrir();
  const dice = () => host.querySelector('[role=status]')!.textContent;
  expect(filas()).toHaveLength(200);
  expect(filas()[2]).toBe('s2228');
  expect(dice()).toBe(t('pdf.dest.limit', { n: '200', total: '12000' }));
  const orden = host.querySelector('select')!;
  await act(async () => {
    orden.value = 'pagina';
    orden.dispatchEvent(new Event('change', { bubbles: true }));
  });
  expect(filas()[0]).toBe('s2291');
  cuantos = 0;
  hay = hay.slice(0, 13);
  await pulsar(opciones('s229'));
  await pulsar(t('pdf.dest.remove'));
  expect(dice()).toBe('');
  const busca = host.querySelector<HTMLInputElement>('input[type=search]')!;
  await escribir(busca, 'S12');
  expect(filas()).toEqual(['s12218']);
  await escribir(busca, 'zz');
  expect(dice()).toBe(t('pdf.dest.none'));
});

test('si no se dejan leer se dice, y no se ofrece poner otro', async () => {
  falla = true;
  await abrir();
  expect(host.textContent).toContain(t('pdf.error.offline'));
  const poner = botones().find((x) => nombre(x) === t('pdf.dest.add', { n: '3' }))!;
  expect((poner as HTMLButtonElement).disabled).toBe(true);
});
