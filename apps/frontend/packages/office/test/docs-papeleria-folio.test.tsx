/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los sobres y las hojas de etiquetas EN el folio: hacerlos, cambiarlos, deshacerlo, y la combinación
 * de correspondencia con ellos. Las cuentas están en docs-papeleria.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
if (!GlobalRegistrator.isRegistered) GlobalRegistrator.register();

import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render, type JSX } from 'preact';
import { useCallback, useState } from 'preact/hooks';
import { act } from 'preact/test-utils';
import { DialogosDelEditor, saneaHtmlDeDocumento, ToastProvider } from '@sytue/ui';
import { PageCanvas } from '../src/editor/canvas/PageCanvas';
import {
  combinar,
  escribirOrigen,
  leerOrigen,
  reemplazarPorCombinado,
  salirDeVista,
  verRegistro,
} from '../src/editor/canvas/combinacion';
import { getEditorRoot } from '../src/editor/canvas/exec';
import { moverHistoria } from '../src/editor/canvas/historia';
import { PapeleriaDialog } from '../src/editor/dialogs/PapeleriaDialog';
import { celdasDePieza, piezaDelFolio, textoDeCelda, valorDePieza } from '../src/editor/papeleria';
import { PAGINA_POR_DEFECTO } from '../src/editor/pagedecor';
import type { EditorContext, PageSetup } from '../src/editor/types';
import { docsT } from '../src/i18n';

const t = docsT('es');
const nada = (): void => {};

let host: HTMLElement;
let abrir: () => Promise<void>;
let guardado = '';
let pagina: PageSetup;
beforeEach(() => {
  host = document.createElement('div');
  document.body.appendChild(host);
});
afterEach(() => {
  render(null, host);
  host.remove();
});

async function montar(html: string): Promise<HTMLElement> {
  const fijo = {
    doc: { id: 'doc-1', kind: 'document', title: 'Carta' },
    kind: 'document',
    locale: 'es',
    t,
    title: 'Carta',
    content: html,
    contentEpoch: 1,
    connection: 'online',
    onContentInput: (x: string) => (guardado = x),
    exec: nada,
    ui: { panel: null, ruler: false, zoom: 100, formFill: false, track: false },
    setUi: nada,
    stats: { words: 0, pages: 1, page: 1 },
    reportStats: nada,
    peers: [],
    peerCursors: [],
    sendCursor: nada,
    cursorDots: { aPuntos: () => null, aOffsets: () => null },
    soloLectura: false,
  };
  const App = (): JSX.Element => {
    const [cuadro, setCuadro] = useState(false);
    const [pageSetup, setPagina] = useState<PageSetup>(PAGINA_POR_DEFECTO);
    const setPageSetup = useCallback(
      (p: Partial<PageSetup>) => setPagina((x) => ({ ...x, ...p })),
      [],
    );
    abrir = () => act(() => setCuadro(true));
    pagina = pageSetup;
    const ctx = { ...fijo, pageSetup, setPageSetup } as unknown as EditorContext;
    return (
      <ToastProvider>
        <PageCanvas ctx={ctx} />
        {cuadro && <PapeleriaDialog ctx={ctx} onClose={() => setCuadro(false)} />}
        <DialogosDelEditor />
      </ToastProvider>
    );
  };
  await act(() => render(<App />, host));
  return getEditorRoot()!;
}

const boton = (rotulo: string): HTMLButtonElement =>
  [...document.querySelectorAll('button')].find(
    (b) => (b.getAttribute('aria-label') ?? b.textContent)?.trim() === rotulo,
  )!;
const pulsar = (rotulo: string): Promise<void> => act(async () => boton(rotulo).click());
const campo = <E extends HTMLElement>(id: string): E => document.querySelector<E>(`#${id}`)!;
const escribir = (id: string, valor: string): Promise<void> =>
  act(() => {
    const el = campo<HTMLTextAreaElement>(id);
    el.value = valor;
    el.dispatchEvent(new Event('input', { bubbles: true }));
  });
const elegir = (id: string, valor: string): Promise<void> =>
  act(() => {
    const el = campo<HTMLSelectElement>(id);
    el.value = valor;
    el.dispatchEvent(new Event('change', { bubbles: true }));
  });

const ORIGEN = {
  fields: ['Nombre', 'Calle'],
  records: [
    { Nombre: 'Ana & "Cía"', Calle: '</div><b>1</b>' },
    { Nombre: 'Luis', Calle: '' },
    { Nombre: 'Eva', Calle: 'Mayor 3' },
  ],
};
const textos = (root: HTMLElement): string[] =>
  celdasDePieza(piezaDelFolio(root)!).map(textoDeCelda);

test('un sobre con su remite y su destinatario, en su página, y se deshace en un paso', async () => {
  const root = await montar('<p>una carta</p>');
  await abrir();
  await escribir('sytue-pieza-remite', 'Sytue\nMadrid');
  await escribir('sytue-pieza-destino', 'Ana <López>\nCalle Mayor, 1');
  await pulsar(t('action.insert'));
  // Con algo escrito, se confirma antes.
  expect(root.textContent).toBe('una carta');
  await pulsar(t('merge.replaceDocument'));

  const hay = piezaDelFolio(root)!;
  expect(valorDePieza(hay.pieza)).toBe('sobre 220 110 110 55');
  expect(textos(root)).toEqual(['Sytue\nMadrid', 'Ana <López>\nCalle Mayor, 1']);
  expect([pagina.width, pagina.height, pagina.landscape]).toEqual([831.5, 415.75, true]);
  expect(pagina.margins).toEqual([37.8, 37.8, 35.91, 37.8]);
  // Lo que se guarda no lo toca el saneador, y es lo que hay.
  expect(saneaHtmlDeDocumento(guardado)).toBe(guardado);
  expect(guardado).toContain('data-sytue-pieza="sobre 220 110 110 55"');

  await act(() => void moverHistoria(root));
  expect(root.innerHTML).toBe('<p>una carta</p>');
  expect(pagina.size ?? 'a4').toBe('a4');
  expect(pagina.landscape).toBe(false);
  await act(() => void moverHistoria(root, true));
  expect(textos(root)[0]).toBe('Sytue\nMadrid');
  expect(pagina.width).toBe(831.5);
});

test('una hoja de etiquetas de las que se ofrecen; en un documento vacío no se pregunta', async () => {
  const root = await montar('<p><br></p>');
  await abrir();
  await pulsar(t('mail.labels'));
  await elegir('sytue-pieza-medida', '11'); // 63,5 × 38,1
  await escribir('sytue-pieza-destino', 'Archivo 2026');
  await pulsar(t('action.insert'));
  const { pieza } = piezaDelFolio(root)!;
  expect(valorDePieza(pieza)).toBe('etiquetas 210 297 63.5 38.1 3 7 2.5 0 7.25 15.15');
  expect(new Set(textos(root))).toEqual(new Set(['Archivo 2026']));
  expect(pagina.size).toBe('a4');

  // Cambiarla: otra medida y el mismo texto, con el formato que se le hubiera dado.
  for (const td of celdasDePieza(piezaDelFolio(root)!)) td.innerHTML = '<p><b>Archivo 2026</b></p>';
  await abrir();
  expect(campo<HTMLTextAreaElement>('sytue-pieza-destino').value).toBe('Archivo 2026');
  await elegir('sytue-pieza-medida', '1');
  await pulsar(t('pivot.refresh'));
  expect(celdasDePieza(piezaDelFolio(root)!).map((td) => td.innerHTML)).toEqual(
    Array(4).fill('<p><b>Archivo 2026</b></p>'),
  );
});

test('a medida: lo que no cabe en el papel no se puede poner', async () => {
  const root = await montar('<p><br></p>');
  await abrir();
  await pulsar(t('mail.labels'));
  await elegir('sytue-pieza-medida', 'medida');
  await escribir('sytue-pieza-ancho', '90,5');
  expect(boton(t('action.insert')).disabled).toBe(true);
  expect(document.querySelector('form [role="alert"]')?.textContent).toBe(
    t('mail.measures.invalid'),
  );
  await escribir('sytue-pieza-columnas', '2');
  expect(boton(t('action.insert')).disabled).toBe(false);
  await pulsar(t('action.insert'));
  const { pieza } = piezaDelFolio(root)!;
  expect(pieza.tipo === 'etiquetas' && [pieza.ancho, pieza.columnas]).toEqual([90.5, 2]);
});

test('el origen de datos se guarda, y sus campos van a la pieza', async () => {
  const root = await montar('<p><br></p>');
  await act(() => escribirOrigen(root, ORIGEN));
  // El saneador —al guardar y al abrir— no se lo lleva.
  expect(saneaHtmlDeDocumento(guardado)).toBe(guardado);
  const copia = document.createElement('div');
  copia.innerHTML = guardado;
  expect(leerOrigen(copia)).toEqual(ORIGEN);

  await abrir();
  await escribir('sytue-pieza-remite', 'Sytue');
  await escribir('sytue-pieza-destino', '');
  const selector = document.querySelector<HTMLSelectElement>(
    `select[aria-label="${t('mail.mergeField.insert')}"]`,
  )!;
  for (const c of ['Nombre', 'Calle'])
    await act(() => {
      selector.value = c;
      selector.dispatchEvent(new Event('change', { bubbles: true }));
    });
  expect(campo<HTMLTextAreaElement>('sytue-pieza-destino').value).toBe('«Nombre»«Calle»');
  await escribir('sytue-pieza-destino', '«Nombre»\n«Calle»\nEspaña');
  await pulsar(t('action.insert'));
  expect(root.querySelectorAll('span[data-mergefield]')).toHaveLength(2);
  expect(leerOrigen(root)).toEqual(ORIGEN); // se queda

  verRegistro(root, ORIGEN, 2);
  expect(textos(root)[1]).toBe('Eva\nMayor 3\nEspaña');
  salirDeVista(root);
  expect(textos(root)[1]).toBe('«Nombre»\n«Calle»\nEspaña');

  // Un sobre por registro; la línea que se queda sin nada se quita.
  await act(() => reemplazarPorCombinado(root, ORIGEN));
  expect(textos(root)).toEqual([
    'Sytue',
    'Ana & "Cía"\n</div><b>1</b>\nEspaña',
    'Sytue',
    'Luis\nEspaña',
    'Sytue',
    'Eva\nMayor 3\nEspaña',
  ]);
  expect(root.querySelector('[data-page-break]')).toBeNull();
  expect(leerOrigen(root)).toBeNull();
  // Cambiar el remite es el de todos, y los demás destinatarios se quedan.
  await abrir();
  await escribir('sytue-pieza-remite', 'Otra');
  await pulsar(t('pivot.refresh'));
  expect(textos(root)).toEqual([
    'Otra',
    'Ana & "Cía"\n</div><b>1</b>\nEspaña',
    'Otra',
    'Luis\nEspaña',
    'Otra',
    'Eva\nMayor 3\nEspaña',
  ]);
  await act(() => void moverHistoria(root));
  await act(() => void moverHistoria(root));
  expect(textos(root)[1]).toBe('«Nombre»\n«Calle»\nEspaña');
  expect(leerOrigen(root)).toEqual(ORIGEN);
});

test('en una hoja de etiquetas, cada una es de un registro', async () => {
  const root = await montar('<p><br></p>');
  await act(() => escribirOrigen(root, ORIGEN));
  await abrir();
  await pulsar(t('mail.labels'));
  await elegir('sytue-pieza-medida', '0'); // dos por hoja
  await escribir('sytue-pieza-destino', '«Nombre»');
  await pulsar(t('action.insert'));
  verRegistro(root, ORIGEN, 1);
  expect(textos(root)).toEqual(['Luis', 'Eva']);
  salirDeVista(root);
  const fuera = document.createElement('div');
  fuera.innerHTML = combinar(root, ORIGEN);
  expect(textos(fuera)).toEqual(['Ana & "Cía"', 'Luis', 'Eva', '']);
});

test('una hoja empezada: se dice en qué etiqueta se sigue, y las de antes se quedan en blanco', async () => {
  const root = await montar('<p><br></p>');
  await act(() => escribirOrigen(root, ORIGEN));
  await abrir();
  await pulsar(t('mail.labels'));
  await elegir('sytue-pieza-medida', '1'); // cuatro por hoja
  await escribir('sytue-pieza-destino', '«Nombre»');
  for (const mala of ['', '0', '5', '1,5', 'x']) {
    await escribir('sytue-pieza-desde', mala);
    expect(boton(t('action.insert')).disabled).toBe(true);
    expect(document.body.textContent).toContain(t('pdf.fields.invalid.range', { min: 1, max: 4 }));
  }
  await escribir('sytue-pieza-desde', '3');
  await pulsar(t('action.insert'));
  expect(textos(root)).toEqual(['', '', '«Nombre»', '«Nombre»']);

  // Con un registro sin nombre, la vista previa no toma su etiqueta por gastada.
  const conVacio = { ...ORIGEN, records: [{ Nombre: '', Calle: '' }, ...ORIGEN.records] };
  verRegistro(root, conVacio, 0);
  expect(textos(root)).toEqual(['', '', '', 'Ana & "Cía"']);
  verRegistro(root, conVacio, 1);
  expect(textos(root)).toEqual(['', '', 'Ana & "Cía"', 'Luis']);
  salirDeVista(root);

  // En la segunda hoja no falta ninguna.
  await act(() => reemplazarPorCombinado(root, ORIGEN));
  expect(textos(root)).toEqual(['', '', 'Ana & "Cía"', 'Luis', 'Eva', '', '', '']);
  // Se vuelve a imprimir en otra hoja empezada: lo escrito se corre, sin perder ninguna.
  await abrir();
  expect(campo<HTMLInputElement>('sytue-pieza-desde').value).toBe('3');
  await escribir('sytue-pieza-desde', '2');
  await pulsar(t('pivot.refresh'));
  expect(textos(root)).toEqual(['', 'Ana & "Cía"', 'Luis', 'Eva']);
});

test('el remite se recuerda si se pide, y al dejar de pedirlo se olvida', async () => {
  localStorage.clear();
  const casilla = (): HTMLInputElement =>
    document.querySelector<HTMLInputElement>('form input[type="checkbox"]')!;
  const conRemite = async (remite: string | null): Promise<void> => {
    render(null, host);
    await montar('<p><br></p>');
    await abrir();
    if (remite !== null) await escribir('sytue-pieza-remite', remite);
  };
  await conRemite('Sytue\nMadrid');
  expect(casilla().checked).toBe(false);
  await pulsar(t('action.insert'));
  expect(localStorage.length).toBe(0);

  await conRemite('Sytue\nMadrid');
  await act(() => casilla().click());
  await pulsar(t('action.insert'));
  await conRemite(null);
  expect(campo<HTMLTextAreaElement>('sytue-pieza-remite').value).toBe('Sytue\nMadrid');
  expect(casilla().checked).toBe(true);
  await act(() => casilla().click());
  await pulsar(t('action.insert'));
  expect(localStorage.length).toBe(0);
});

test('una carta sigue siendo una copia por registro', async () => {
  const root = await montar('<p><br></p>');
  await act(() => escribirOrigen(root, ORIGEN));
  root.insertAdjacentHTML(
    'beforeend',
    '<p>Hola <span data-mergefield="Nombre" contenteditable="false">«Nombre»</span></p>',
  );
  const html = combinar(root, ORIGEN);
  expect(html.match(/data-page-break/g)).toHaveLength(2);
  expect(html).not.toContain('data-sytue-mailmerge');
  expect(html).toContain('<p>Hola Ana &amp; &quot;Cía&quot;</p>');
});

test('un origen roto no es un origen, y lo que no es texto se queda vacío', () => {
  const root = document.createElement('div');
  const con = (v: string): ReturnType<typeof leerOrigen> => {
    root.innerHTML = '<div></div>';
    root.firstElementChild!.setAttribute('data-sytue-mailmerge', v);
    return leerOrigen(root);
  };
  for (const v of ['', '{', 'null', '[]', '{"fields":["a"]}', '{"fields":1,"records":[]}'])
    expect(con(v)).toBeNull();
  expect(con('{"fields":["a",1],"records":[{"a":{"b":1}},null,{"a":"x","z":"y"}]}')).toEqual({
    fields: ['a'],
    records: [{ a: '' }, { a: '' }, { a: 'x' }],
  });
});
