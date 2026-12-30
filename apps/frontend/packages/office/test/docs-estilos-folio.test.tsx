/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los estilos propios sobre el folio montado: ponerlos en lo elegido, el del párrafo siguiente, y el
 * cuadro que los crea, los cambia y los borra, cada cosa en un paso de deshacer.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
if (typeof document === 'undefined') GlobalRegistrator.register();

import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { ToastProvider } from '@sytue/ui';
import { PageCanvas } from '../src/editor/canvas/PageCanvas';
import { exec, getEditorRoot, getFormatState } from '../src/editor/canvas/exec';
import { trasNuevoParrafo } from '../src/editor/canvas/estilos';
import { moverHistoria } from '../src/editor/canvas/historia';
import { EstilosDialog } from '../src/editor/dialogs/EstilosDialog';
import { cssDeEstilo, estilosDe } from '../src/editor/estilosPropios';
import { fijarPropietario, fijarYo } from '../src/editor/state/proteccion';
import type { EditorContext } from '../src/editor/types';
import { docsT } from '../src/i18n';

const t = docsT('es');
const nada = (): void => undefined;
const ESTILOS = [
  {
    id: 'Clausula',
    name: 'Cláusula',
    type: 'p',
    based: 'h2',
    next: 'Cuerpo',
    css: 'color: #1A5276;',
  },
  {
    id: 'Cuerpo',
    name: 'Cuerpo legal',
    type: 'p',
    based: 'p',
    next: '',
    css: 'text-align: justify;',
  },
  {
    id: 'Leyes',
    name: 'Leyes',
    type: 'c',
    based: '',
    next: '',
    css: 'font-style: italic; color: #C0392B;',
  },
];
const CAPA = `<div data-sytue-styles="${JSON.stringify(ESTILOS).replaceAll('"', '&quot;')}" contenteditable="false" aria-hidden="true"></div>`;
const LEYES = 'data-sytue-style="Leyes" style="font-style: italic; color: #C0392B;"';

let host: HTMLElement;
beforeEach(() => {
  host = document.createElement('div');
  document.body.appendChild(host);
});
afterEach(() => {
  render(null, host);
  host.remove();
  fijarPropietario(false);
  fijarYo('');
});

async function montar(html: string, conCuadro = false): Promise<HTMLElement> {
  const ctx = {
    doc: { id: 'doc-1', kind: 'document', title: 'Contrato' },
    kind: 'document',
    locale: 'es',
    t,
    title: 'Contrato',
    content: html,
    contentEpoch: 1,
    connection: 'online',
    onContentInput: nada,
    exec: nada,
    ui: { panel: null, ruler: false, zoom: 100, formFill: false, track: false },
    setUi: nada,
    pageSetup: { margin: 96, landscape: false },
    setPageSetup: nada,
    stats: { words: 0, pages: 1, page: 1 },
    reportStats: nada,
    peers: [],
    peerCursors: [],
    sendCursor: nada,
    cursorDots: { aPuntos: () => null, aOffsets: () => null },
    soloLectura: false,
  } as unknown as EditorContext;
  const pintar = (cuadro: boolean): void =>
    render(
      <ToastProvider>
        <PageCanvas ctx={ctx} />
        {cuadro && <EstilosDialog ctx={ctx} onClose={() => pintar(false)} />}
      </ToastProvider>,
      host,
    );
  await act(() => pintar(false));
  abrir = () => act(() => pintar(true));
  if (conCuadro) await abrir();
  return getEditorRoot()!;
}
let abrir: () => Promise<void>;

/** El nodo de texto que empieza así. */
function texto(root: HTMLElement, empieza: string): Text {
  const w = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
  for (let n = w.nextNode(); n; n = w.nextNode())
    if ((n as Text).data.startsWith(empieza)) return n as Text;
  throw new Error(`no hay «${empieza}»`);
}
function elegir(a: Node, ao: number, b: Node = a, bo = ao): void {
  const r = document.createRange();
  r.setStart(a, ao);
  r.setEnd(b, bo);
  const sel = document.getSelection()!;
  sel.removeAllRanges();
  sel.addRange(r);
}
const sinCapa = (root: HTMLElement): string =>
  root.innerHTML.replace(/^<div data-sytue-styles=.*?<\/div>/, '');
const campo = (rotulo: string): HTMLInputElement =>
  document.querySelector<HTMLInputElement>(`[aria-label="${rotulo}"]`) ??
  document.querySelector<HTMLInputElement>(
    `#${[...document.querySelectorAll('label')].find((l) => l.textContent?.startsWith(rotulo))?.htmlFor}`,
  )!;
const escribir = (rotulo: string, valor: string): Promise<void> =>
  act(() => {
    const el = campo(rotulo);
    el.value = valor;
    el.dispatchEvent(new Event(el.tagName === 'SELECT' ? 'change' : 'input', { bubbles: true }));
  });
const boton = (rotulo: string): HTMLButtonElement =>
  [...document.querySelectorAll('button')].find(
    (b) => (b.getAttribute('aria-label') ?? b.textContent)?.trim() === rotulo,
  )!;
const pulsar = (rotulo: string): Promise<void> => act(() => boton(rotulo).click());

test('uno de párrafo: a los párrafos elegidos, y la cinta lo dice', async () => {
  const root = await montar(`${CAPA}<p>uno</p><p><b>dos</b></p><ul><li>tres</li></ul>`);
  const antes = root.innerHTML;
  elegir(texto(root, 'uno'), 0, texto(root, 'tres'), 1);
  exec('paragraphStyle', 'Cuerpo');
  const CUERPO = 'data-sytue-style="Cuerpo" style="text-align: justify;"';
  expect(sinCapa(root)).toBe(
    `<p ${CUERPO}>uno</p><p ${CUERPO}><b>dos</b></p><ul><li ${CUERPO}>tres</li></ul>`,
  );
  expect(getFormatState()).toMatchObject({ heading: 'Cuerpo', textStyle: '' });
  expect(estilosDe(root)).toHaveLength(3);
  exec('heading', 'p'); // de vuelta al normal, también el elemento de lista
  expect(root.innerHTML).toBe(antes);
  moverHistoria(root);
  moverHistoria(root);
  expect(root.innerHTML).toBe(antes);
});

test('uno de carácter: parte lo que haga falta, quita lo que repite y se alterna', async () => {
  const root = await montar(`${CAPA}<p>la <i>Ley <b>uno</b></i> y <a href="#x">otra</a> más</p>`);
  const antes = root.innerHTML;
  elegir(texto(root, 'uno'), 0, texto(root, 'otra'), 2);
  exec('paragraphStyle', 'Leyes');
  // La cursiva ya la da el estilo y se va de lo elegido; la negrita y el enlace se quedan.
  expect(sinCapa(root)).toBe(
    `<p>la <i>Ley </i><b><span ${LEYES}>uno</span></b><span ${LEYES}> y </span>` +
      `<a href="#x"><span ${LEYES}>ot</span>ra</a> más</p>`,
  );
  expect(getFormatState().textStyle).toBe('Leyes');
  exec('paragraphStyle', 'Leyes');
  expect(root.querySelector('[data-sytue-style]')).toBeNull();
  moverHistoria(root);
  moverHistoria(root);
  expect(root.innerHTML).toBe(antes);
});

test('sin nada elegido va a la palabra, y «Borrar formato» lo quita de un trozo', async () => {
  const root = await montar(`${CAPA}<p>la Ley dice</p>`);
  elegir(texto(root, 'la'), 4);
  exec('paragraphStyle', 'Leyes');
  expect(sinCapa(root)).toBe(`<p>la <span ${LEYES}>Ley</span> dice</p>`);
  const ley = texto(root, 'Ley');
  elegir(ley, 0, ley, 1);
  exec('clearFormat');
  expect(sinCapa(root)).toBe(`<p>la L<span ${LEYES}>ey</span> dice</p>`);
});

test('Intro al final abre el estilo que dice que va detrás', async () => {
  const SUYO = 'data-sytue-style="Clausula" style="color: #1A5276;"';
  const root = await montar(
    `${CAPA}<h2 ${SUYO}>Primera</h2><p><br></p><h2 ${SUYO}>dos</h2><h2 ${SUYO}>tres</h2>`,
  );
  const nuevo = root.querySelector('p')!; // lo que deja el navegador detrás de un título
  elegir(nuevo, 0);
  trasNuevoParrafo(root);
  expect(sinCapa(root)).toStartWith(
    `<h2 ${SUYO}>Primera</h2><p data-sytue-style="Cuerpo" style="text-align: justify;"><br></p>`,
  );
  elegir(texto(root, 'tres'), 0); // partido por en medio, sigue siendo el mismo
  const antes = root.innerHTML;
  trasNuevoParrafo(root);
  expect(root.innerHTML).toBe(antes);
});

test('el cuadro crea uno con el formato del párrafo, lo cambia en todas partes y lo borra', async () => {
  const inicial = '<h1>Título</h1><p style="text-align: center;"><b>uno</b></p><p>dos</p>';
  const root = await montar(inicial);
  elegir(texto(root, 'uno'), 0);
  await abrir();
  expect(boton(t('format.bold')).getAttribute('aria-pressed')).toBe('true');
  expect(boton(t('align.center')).getAttribute('aria-pressed')).toBe('true');
  expect(boton(t('action.save')).disabled).toBe(true); // le falta el nombre
  await escribir(t('common.name'), 'Destacado');
  await act(() => {
    const talla = campo(t('font.size'));
    talla.value = '18';
    talla.dispatchEvent(new Event('input', { bubbles: true }));
  });
  await act(() => {
    campo(t('font.size')).dispatchEvent(
      new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }),
    );
  });
  await pulsar(t('action.save'));
  expect(sinCapa(root)).toBe(
    '<h1>Título</h1><p style="text-align: center; font-weight: 700; font-size: 18pt;" data-sytue-style="Destacado">uno</p><p>dos</p>',
  );

  elegir(texto(root, 'dos'), 0);
  exec('paragraphStyle', 'Destacado');
  await abrir();
  expect(campo(t('common.name')).value).toBe('Destacado');
  await escribir(t('common.name'), 'Aviso');
  await pulsar(t('format.bold'));
  await escribir(t('settings.spacing.after'), '3');
  await pulsar(t('action.save'));
  const css = 'text-align: center; font-size: 18pt; margin-bottom: 3pt;';
  expect(root.querySelectorAll(`p[style="${css}"]`)).toHaveLength(2);
  expect(estilosDe(root)).toEqual([
    { id: 'Destacado', name: 'Aviso', type: 'p', based: 'p', next: '', css },
  ]);

  await abrir();
  await escribir(t('group.styles'), '');
  await escribir(t('common.name'), 'aviso');
  expect(boton(t('action.save')).disabled).toBe(true);
  expect(document.body.textContent).toContain(t('sheet.msg.nameTaken'));
  await escribir(t('group.styles'), 'Destacado');
  await pulsar(t('tile.delete'));
  expect(root.innerHTML).toBe('<h1>Título</h1><p>uno</p><p>dos</p>');
  for (let i = 0; i < 4; i += 1) moverHistoria(root);
  expect(root.innerHTML).toBe(inicial);
});

test('y uno de carácter para lo elegido', async () => {
  const root = await montar('<p>la <b>Ley</b> dice</p>');
  const ley = texto(root, 'Ley');
  elegir(ley, 0, ley, 3);
  await abrir();
  await pulsar(t('style.character'));
  expect(campo(t('style.next'))).toBeNull();
  await escribir(t('common.name'), 'Leyes');
  await pulsar(t('action.save'));
  expect(sinCapa(root)).toBe(
    '<p>la <span data-sytue-style="Leyes" style="font-weight: 700;">Ley</span> dice</p>',
  );
  expect(estilosDe(root)[0]!.css).toBe(cssDeEstilo('font-weight: 700', 'c'));
});

test('lo de una sección protegida de otra persona se queda como estaba', async () => {
  fijarPropietario(false);
  fijarYo('bea');
  const CUERPO = 'data-sytue-style="Cuerpo" style="text-align: justify;"';
  const root = await montar(
    `${CAPA}<p ${CUERPO}>uno</p><section data-sytue-seccion="s1"><p ${CUERPO}>dos</p></section>`,
  );
  elegir(texto(root, 'uno'), 0);
  await abrir();
  await pulsar(t('align.center'));
  await pulsar(t('action.save'));
  expect(sinCapa(root)).toBe(
    `<p data-sytue-style="Cuerpo" style="text-align: center;">uno</p>` +
      `<section data-sytue-seccion="s1"><p ${CUERPO}>dos</p></section>`,
  );
});

test('cambiar uno de siempre llega a todo lo que lo usa, y «Restablecer» lo deja como venía', async () => {
  const inicial = '<h1>uno</h1><p>cuerpo</p><h1>dos</h1>';
  const root = await montar(inicial);
  elegir(texto(root, 'uno'), 0);
  await abrir();
  await escribir(t('group.styles'), 'h1');
  expect(campo(t('common.name'))).toBeNull(); // su nombre y su base no se cambian
  expect(campo(t('style.basedOn'))).toBeNull();
  expect(boton(t('pdf.fields.reset')).disabled).toBe(true);
  await pulsar(t('format.italic'));
  await pulsar(t('action.save'));
  const H1 = 'data-sytue-style="h1" style="font-style: italic;"';
  expect(sinCapa(root)).toBe(`<h1 ${H1}>uno</h1><p>cuerpo</p><h1 ${H1}>dos</h1>`);
  expect(getFormatState().heading).toBe('h1');

  elegir(texto(root, 'cuerpo'), 0); // el que se ponga después, también
  exec('heading', 'h1');
  expect(sinCapa(root)).toContain(`<h1 ${H1}>cuerpo</h1>`);
  exec('heading', 'p');
  expect(sinCapa(root)).toContain('<p>cuerpo</p>');

  await abrir();
  await escribir(t('group.styles'), 'h1');
  await pulsar(t('pdf.fields.reset'));
  expect(root.innerHTML).toBe(inicial);
  for (let i = 0; i < 4; i += 1) moverHistoria(root);
  expect(root.innerHTML).toBe(inicial);
});

test('guardar uno de siempre sin cambiarle nada no deja rastro', async () => {
  const root = await montar('<p>uno</p>');
  elegir(texto(root, 'uno'), 0);
  await abrir();
  await escribir(t('group.styles'), 'h2');
  await pulsar(t('action.save'));
  expect(root.innerHTML).toBe('<p>uno</p>');
});

test('lo que nace o llega coge los de siempre cambiados', async () => {
  const capa = CAPA.replace(
    '[',
    `[${JSON.stringify([
      { id: 'p', name: 'p', type: 'p', based: '', next: '', css: 'text-align: justify;' },
      { id: 'h1', name: 'h1', type: 'p', based: '', next: '', css: 'color: #C0392B;' },
    ])
      .slice(1, -1)
      .replaceAll('"', '&quot;')},`,
  );
  const P = 'data-sytue-style="p" style="text-align: justify;"';
  const H1 = 'data-sytue-style="h1" style="color: #C0392B;"';
  const root = await montar(`${capa}<h1 ${H1}>uno</h1><p><br></p>`);
  elegir(root.querySelector('p')!, 0); // Intro al final de un título abre uno normal: el del documento
  trasNuevoParrafo(root);
  expect(sinCapa(root)).toBe(`<h1 ${H1}>uno</h1><p ${P}><br></p>`);

  // Lo pegado llega con lo suyo, y lo que no dice es de los estilos del documento.
  root.insertAdjacentHTML('beforeend', '<h1>dos</h1><p style="text-align: right;">tres</p>');
  await act(() => {
    root.dispatchEvent(new InputEvent('input', { bubbles: true, inputType: 'insertFromPaste' }));
  });
  expect(sinCapa(root)).toBe(
    `<h1 ${H1}>uno</h1><p ${P}><br></p><h1 ${H1}>dos</h1>` +
      `<p style="text-align: right;" data-sytue-style="p">tres</p>`,
  );
});
