/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las ecuaciones EN el folio: cómo se pintan sin entrar en lo que se guarda, ponerlas en la línea y
 * aparte, cambiarlas, quitarlas y deshacerlo. Lo que se entiende de LaTeX está en docs-ecuaciones.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
if (!GlobalRegistrator.isRegistered) GlobalRegistrator.register();

import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { ToastProvider } from '@sytue/ui';
import { PageCanvas } from '../src/editor/canvas/PageCanvas';
import { ecuacionDelCursor, elegirEcuacion } from '../src/editor/canvas/ecuaciones';
import {
  exec,
  getEditorRoot,
  resolveTrackedChanges,
  setTrackAuthor,
  trackDelete,
  trackInsert,
} from '../src/editor/canvas/exec';
import { moverHistoria } from '../src/editor/canvas/historia';
import { EcuacionDialog } from '../src/editor/dialogs/EcuacionDialog';
import { ECUACION, ecuacionHtml } from '../src/editor/ecuaciones';
import { listTrackedChanges } from '../src/editor/trackchanges';
import type { EditorContext } from '../src/editor/types';
import { docsT } from '../src/i18n';

const t = docsT('es');
const nada = (): void => {};

let host: HTMLElement;
beforeEach(() => {
  host = document.createElement('div');
  document.body.appendChild(host);
});
afterEach(() => {
  render(null, host);
  host.remove();
});

async function montar(html: string, track = false): Promise<HTMLElement> {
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
    ui: { panel: null, ruler: false, zoom: 100, formFill: false, track },
    setUi: (u: { ecuacion?: boolean }) => {
      if (u.ecuacion !== undefined) pintar(u.ecuacion);
    },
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
        {cuadro && <EcuacionDialog ctx={ctx} onClose={() => pintar(false)} />}
      </ToastProvider>,
      host,
    );
  await act(() => pintar(false));
  abrir = () => act(() => pintar(true));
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
const campo = (): HTMLTextAreaElement =>
  document.querySelector<HTMLTextAreaElement>('#sytue-ecuacion')!;
const escribir = (valor: string): Promise<void> =>
  act(() => {
    const el = campo();
    el.value = valor;
    el.dispatchEvent(new Event('input', { bubbles: true }));
  });
const boton = (rotulo: string): HTMLButtonElement =>
  [...document.querySelectorAll('button')].find(
    (b) => (b.getAttribute('aria-label') ?? b.textContent)?.trim() === rotulo,
  )!;
const pulsar = (rotulo: string): Promise<void> => act(() => boton(rotulo).click());

const math = (el: Element): string => el.shadowRoot?.querySelector('math')?.outerHTML ?? '';
const tecla = (el: Element, key: string): KeyboardEvent => {
  const e = new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true });
  el.dispatchEvent(e);
  return e;
};

test('se pintan en su sombra: lo que se guarda no cambia', async () => {
  const html = `<p>Sea ${ecuacionHtml('x^2', false)} y ya</p>`;
  const root = await montar(html);
  expect(root.innerHTML).toBe(html);
  expect(math(root.querySelector(ECUACION)!)).toContain('<msup>');
});

test('una en la línea: se escribe, se ve y entra donde estaba el cursor', async () => {
  const root = await montar('<p>Sea x real</p>');
  elegir(texto(root, 'Sea'), 4, texto(root, 'Sea'), 5);
  await abrir();
  expect(boton('Insertar').disabled).toBe(true);
  await escribir('\\frac{1}{2}');
  expect(document.querySelector('[data-vista-previa] mfrac')).not.toBeNull();
  await pulsar('Insertar');
  expect(root.innerHTML).toBe(`<p>Sea ${ecuacionHtml('\\frac{1}{2}', false)} real</p>`);
  expect(math(root.querySelector(ECUACION)!)).toContain('<mfrac>');
  moverHistoria(root);
  expect(root.innerHTML).toBe('<p>Sea x real</p>');
  moverHistoria(root, true);
  expect(root.querySelectorAll(ECUACION)).toHaveLength(1);
});

test('aparte: en su párrafo, centrado, y lo de detrás sigue en el suyo', async () => {
  const root = await montar('<p style="color: red;">antes detrás</p>');
  elegir(texto(root, 'antes'), 6);
  await abrir();
  await escribir('E=mc^2');
  await pulsar('En su propio renglón');
  await pulsar('Insertar');
  expect(root.innerHTML).toBe(
    `<p style="color: red;">antes </p><p style="text-align: center;">${ecuacionHtml('E=mc^2', true)}</p>` +
      '<p style="color: red;">detrás</p>',
  );
  expect(math(root.querySelector(ECUACION)!)).toContain('display="block"');
});

test('en un documento vacío queda dónde seguir escribiendo', async () => {
  const root = await montar('<p><br></p>');
  elegir(root.firstChild!, 0);
  await abrir();
  await escribir('a+b');
  await pulsar('En su propio renglón');
  tecla(campo(), 'Enter');
  await act(nada);
  expect(root.innerHTML).toBe(
    `<p style="text-align: center;">${ecuacionHtml('a+b', true)}</p><p><br></p>`,
  );
});

test('la del cursor se abre con doble clic e Intro, se cambia y se quita', async () => {
  const root = await montar(`<p>Sea ${ecuacionHtml('x', false)} y ya</p>`);
  const eq = root.querySelector<HTMLElement>(ECUACION)!;
  elegir(texto(root, ' y ya'), 0);
  expect(ecuacionDelCursor()).toBe(eq);
  elegir(texto(root, ' y ya'), 2);
  expect(ecuacionDelCursor()).toBeNull();
  elegirEcuacion(eq);
  document.dispatchEvent(new Event('selectionchange'));
  expect(math(eq)).toContain('data-elegida');
  let intro: KeyboardEvent;
  await act(() => {
    intro = tecla(root, 'Enter');
  });
  expect(intro!.defaultPrevented).toBe(true);
  expect(campo().value).toBe('x');
  await escribir('y_1');
  await pulsar('Guardar');
  expect(root.innerHTML).toBe(`<p>Sea ${ecuacionHtml('y_1', false)} y ya</p>`);
  expect(math(eq)).toContain('<msub>');
  await act(() => {
    eq.dispatchEvent(new MouseEvent('dblclick', { bubbles: true }));
  });
  expect(campo().value).toBe('y_1');
  await pulsar('Eliminar');
  expect(root.innerHTML).toBe('<p>Sea  y ya</p>');
  moverHistoria(root);
  expect(root.querySelector(ECUACION)?.getAttribute('data-sytue-eq')).toBe('y_1');
});

test('elegida, toma entera el color y el cuerpo', async () => {
  const root = await montar(`<p>Sea ${ecuacionHtml('x', false)} y ya</p>`);
  const eq = root.querySelector<HTMLElement>(ECUACION)!;
  elegirEcuacion(eq);
  exec('color', '#C0392B');
  exec('size', '18pt');
  expect(eq.getAttribute('style')?.toLowerCase()).toBe('color: #c0392b; font-size: 18pt;');
  expect(root.textContent).toBe('Sea x y ya');
  exec('clearFormat');
  expect(eq.hasAttribute('style')).toBe(false);
  moverHistoria(root);
  expect(eq.style.fontSize).toBe('18pt');
});

test('las plantillas y los símbolos se escriben solos, y Tabulador va al siguiente hueco', async () => {
  const root = await montar('<p>Sea </p>');
  elegir(texto(root, 'Sea'), 4);
  await abrir();
  await pulsar('Fracción');
  expect(campo().value).toBe('\\frac{□}{□}');
  expect(campo().value.slice(campo().selectionStart, campo().selectionEnd)).toBe('□');
  await pulsar('π \\pi');
  expect(campo().value).toBe('\\frac{\\pi }{□}');
  await act(() => {
    tecla(campo(), 'Enter'); // con huecos por llenar no guarda: pasa al siguiente
  });
  expect(campo().selectionStart).toBe('\\frac{\\pi }{'.length);
  campo().setSelectionRange(0, 0);
  expect(tecla(campo(), 'Tab').defaultPrevented).toBe(true);
  expect(campo().selectionStart).toBe('\\frac{\\pi }{'.length);
  await escribir('\\frac{\\pi }{2}');
  expect(tecla(campo(), 'Tab').defaultPrevented).toBe(false);
  await escribir('\\nada{x}');
  expect(document.body.textContent).toContain('No se entiende «\\nada»');
});

/* ---- Con el control de cambios ---- */

const cambios = (root: HTMLElement): string[] =>
  listTrackedChanges(root).map((c) => `${c.type} ${c.text}`);
const latexs = (root: HTMLElement): (string | null)[] =>
  [...root.querySelectorAll(ECUACION)].map((e) => e.getAttribute('data-sytue-eq'));

async function conRastreo(html: string): Promise<HTMLElement> {
  setTrackAuthor({ name: 'Ana', id: 'ana' });
  return montar(html, true);
}
afterEach(() => setTrackAuthor(null));

test('la que se inserta queda marcada, y rechazarla la quita', async () => {
  const root = await conRastreo('<p>Sea x real</p>');
  elegir(texto(root, 'Sea'), 4, texto(root, 'Sea'), 5);
  await abrir();
  await escribir('y^2');
  await pulsar('Insertar');
  expect(cambios(root)).toEqual(['delete x', 'insert y^2']);
  const eq = root.querySelector(ECUACION)!;
  expect(eq.getAttribute('data-author-id')).toBe('ana');
  expect(eq.getAttribute('data-track-color')).toBe('5');
  resolveTrackedChanges(false);
  expect(root.innerHTML).toBe('<p>Sea x real</p>');
});

test('dentro de lo que se está insertando, lo parte en dos y sigue contando', async () => {
  const root = await conRastreo('<p>Sea </p>');
  elegir(texto(root, 'Sea'), 4);
  trackInsert('uno dos');
  elegir(texto(root, 'uno'), 4);
  await abrir();
  await escribir('x');
  await pulsar('Insertar');
  expect(cambios(root)).toEqual(['insert uno ', 'insert x', 'insert dos']);
  resolveTrackedChanges(true);
  expect(root.textContent).toBe('Sea uno xdos');
  expect(root.querySelector('ins,[data-track-nodo],[data-author]')).toBeNull();
});

test('cambiar la de otro saca la vieja y mete la nueva; la propia se cambia sin más', async () => {
  const root = await conRastreo(`<p>Sea ${ecuacionHtml('x', false)} real</p>`);
  elegirEcuacion(root.querySelector<HTMLElement>(ECUACION)!);
  await abrir();
  await escribir('x^2');
  await pulsar('Guardar');
  expect(cambios(root)).toEqual(['delete x', 'insert x^2']);
  elegirEcuacion(root.querySelectorAll<HTMLElement>(ECUACION)[1]!);
  await abrir();
  await escribir('x^3');
  await pulsar('Guardar');
  expect(cambios(root)).toEqual(['delete x', 'insert x^3']);
  resolveTrackedChanges(false);
  expect(latexs(root)).toEqual(['x']);
});

test('borrar un trozo con una ecuación y una imagen las conserva marcadas', async () => {
  const html = `<p>Sea ${ecuacionHtml('x^2', false)} y <img src="data:image/png;base64,AA==" alt="foto"> ya</p>`;
  const root = await conRastreo(html);
  const p = root.querySelector('p')!;
  trackDelete(
    {
      startContainer: p.firstChild!,
      startOffset: 1,
      endContainer: p.lastChild!,
      endOffset: 1,
      collapsed: false,
    },
    true,
  );
  expect(cambios(root)).toEqual([
    'delete ea ',
    'delete x^2',
    'delete  y ',
    'delete foto',
    'delete  ',
  ]);
  const cursor = document.getSelection()!.getRangeAt(0).cloneRange();
  cursor.setStart(p, 0);
  expect(cursor.toString()).toBe('S');
  resolveTrackedChanges(false);
  p.normalize();
  expect(root.innerHTML).toBe(html);
});

test('una imagen insertada también queda marcada', async () => {
  const root = await conRastreo('<p>Sea x real</p>');
  elegir(texto(root, 'Sea'), 4, texto(root, 'Sea'), 5);
  exec('insertImage', 'data:image/png;base64,AA==');
  expect(cambios(root)).toEqual(['delete x', 'insert ']);
  expect(root.querySelector('img')?.getAttribute('data-author')).toBe('Ana');
  moverHistoria(root);
  expect(root.innerHTML).toBe('<p>Sea x real</p>');
  render(null, host); // apagado el modo, ya no
  const otro = await montar('<p>Sea x real</p>');
  elegir(texto(otro, 'Sea'), 4);
  exec('insertImage', 'data:image/png;base64,AA==');
  expect(otro.querySelector('[data-track-nodo]')).toBeNull();
});

test('el formato también queda marcado, y se deshace con su marca', async () => {
  const root = await conRastreo('<p>Uno</p><p>Dos</p>');
  elegir(texto(root, 'Uno'), 1);
  exec('lineHeight', '2');
  expect(cambios(root)).toEqual(['format Uno']);
  moverHistoria(root);
  expect(root.innerHTML).toBe('<p>Uno</p><p>Dos</p>');
  moverHistoria(root, true);
  expect(cambios(root)).toEqual(['format Uno']);
  resolveTrackedChanges(false);
  expect(root.innerHTML).toBe('<p>Uno</p><p>Dos</p>');
});
