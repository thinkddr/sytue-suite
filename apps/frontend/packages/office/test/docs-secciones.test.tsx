/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Secciones protegidas de Docus sobre el folio montado: el propietario protege unos párrafos y
 * elige quién los edita, y a los demás no les entra lo que escriban en una sección ajena. La
 * regla que manda es la del servidor (apps/nucleo/office/model/proteccion_secciones_test.go).
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
if (typeof document === 'undefined') GlobalRegistrator.register();

import { afterEach, beforeEach, describe, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { ToastProvider } from '@sytue/ui';
import { EditorI18nCtx } from '../src/editor/context';
import { PageCanvas } from '../src/editor/canvas/PageCanvas';
import { getEditorRoot, placeCaretIn } from '../src/editor/canvas/exec';
import { moverHistoria } from '../src/editor/canvas/historia';
import {
  desprotegerSeccion,
  permitidosDe,
  protegerSeccion,
} from '../src/editor/canvas/seccionesProtegidas';
import { ProtegerSeccionCuerpo } from '../src/editor/ribbon/docus/ProtegerSeccion';
import { fijarPropietario, fijarYo } from '../src/editor/state/proteccion';
import type { EditorContext } from '../src/editor/types';
import { docsT } from '../src/i18n';

const TRES = '<p>uno</p><p>dos</p><p>tres</p>';
const FIRMAS =
  '<p>uno</p><section data-sytue-seccion="firmas" data-sytue-puede="ana"><p>dos</p></section>';

let host: HTMLElement;
let guardado: string[];
const deVerdad = globalThis.fetch;

beforeEach(() => {
  guardado = [];
  host = document.createElement('div');
  document.body.appendChild(host);
});
afterEach(() => {
  render(null, host);
  host.remove();
  globalThis.fetch = deVerdad;
  fijarPropietario(false);
  fijarYo('');
});

function contexto(content: string, propietario: boolean): EditorContext {
  const nada = (): void => undefined;
  return {
    doc: { id: 'doc-1', kind: 'document', title: 'Contrato' },
    kind: 'document',
    locale: 'es',
    t: docsT('es'),
    esPropietario: propietario,
    title: 'Contrato',
    content,
    contentEpoch: 1,
    onContentInput: (html: string) => guardado.push(html),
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
}

/** El folio con ese contenido, abierto por esa persona. */
async function abrir(content: string, quien: 'propietario' | string): Promise<HTMLElement> {
  fijarPropietario(quien === 'propietario');
  fijarYo(quien);
  await act(() =>
    render(
      <ToastProvider>
        <PageCanvas ctx={contexto(content, quien === 'propietario')} />
      </ToastProvider>,
      host,
    ),
  );
  const root = getEditorRoot();
  if (!root) throw new Error('sin folio');
  return root;
}

const parrafo = (root: HTMLElement, i: number): Element => {
  const p = root.querySelectorAll('p')[i];
  if (!p) throw new Error(`no hay párrafo ${i}`);
  return p;
};

function elegir(desde: Element, hasta: Element): void {
  const r = document.createRange();
  r.setStart(desde.firstChild ?? desde, 0);
  r.setEnd(hasta.firstChild ?? hasta, 1);
  const sel = document.getSelection();
  sel?.removeAllRanges();
  sel?.addRange(r);
}

/** Lo que hace el navegador al teclear: pregunta y, si nadie lo impide, escribe y avisa. */
function teclear(root: HTMLElement, en: Element, texto: string): boolean {
  placeCaretIn(en);
  const antes = new InputEvent('beforeinput', {
    inputType: 'insertText',
    data: texto,
    bubbles: true,
    cancelable: true,
  });
  root.dispatchEvent(antes);
  if (antes.defaultPrevented) return false;
  en.append(texto);
  root.dispatchEvent(new InputEvent('input', { inputType: 'insertText', bubbles: true }));
  return true;
}

describe('proteger', () => {
  test('envuelve los párrafos elegidos, se deshace en un paso y se quita', async () => {
    const root = await abrir(TRES, 'propietario');
    elegir(parrafo(root, 0), parrafo(root, 1));
    expect(protegerSeccion({ personas: ['ana', 'leo'], grupos: ['legal'] })).toBe(true);

    const s = root.querySelector<HTMLElement>('section');
    if (!s) throw new Error('sin sección');
    expect(s.getAttribute('data-sytue-seccion')).toMatch(/^[A-Za-z0-9_-]{1,64}$/);
    expect(permitidosDe(s)).toEqual({ personas: ['ana', 'leo'], grupos: ['legal'] });
    expect(s.innerHTML).toBe('<p>uno</p><p>dos</p>');
    expect(s.nextElementSibling?.textContent).toBe('tres');
    expect(guardado.at(-1)).toContain('data-sytue-puede="ana leo"');

    expect(moverHistoria(root)).toBe(true);
    expect(root.innerHTML).toBe(TRES);
    expect(moverHistoria(root, true)).toBe(true);
    desprotegerSeccion(root.querySelector('section') as HTMLElement);
    expect(root.innerHTML).toBe(TRES);
  });

  test('no mete una sección dentro de otra ni se lleva las notas', async () => {
    const root = await abrir(
      `${FIRMAS}<section data-footnotes=""><p>nota</p></section>`,
      'propietario',
    );
    elegir(parrafo(root, 0), parrafo(root, 1));
    expect(protegerSeccion({ personas: [], grupos: [] })).toBe(false);
    elegir(parrafo(root, 2), parrafo(root, 2));
    expect(protegerSeccion({ personas: [], grupos: [] })).toBe(false);
  });
});

describe('a quien no puede cambiarla', () => {
  test('no le entra lo que teclea dentro, y fuera sí', async () => {
    const root = await abrir(FIRMAS, 'leo');
    expect(teclear(root, parrafo(root, 1), 'X')).toBe(false);
    expect(guardado).toEqual([]);
    expect(teclear(root, parrafo(root, 0), 'X')).toBe(true);
    expect(guardado.at(-1)).toContain('unoX');
  });

  test('ni borrar una selección que la incluye', async () => {
    const root = await abrir(`${FIRMAS}<p>tres</p>`, 'leo');
    elegir(parrafo(root, 0), parrafo(root, 2));
    const e = new InputEvent('beforeinput', {
      inputType: 'deleteContentBackward',
      bubbles: true,
      cancelable: true,
    });
    root.dispatchEvent(e);
    expect(e.defaultPrevented).toBe(true);
  });

  test('un cambio por otro camino se repone antes de guardarse', async () => {
    const root = await abrir(FIRMAS, 'leo');
    const s = root.querySelector('section') as HTMLElement;
    parrafo(root, 1).innerHTML = '<b>dos</b>';
    s.setAttribute('data-sytue-puede', 'ana leo');
    root.dispatchEvent(new Event('input', { bubbles: true }));
    expect(root.innerHTML).toBe(FIRMAS);
    expect(guardado).toEqual([FIRMAS]);
  });

  test('quien figura en ella, el propietario y un grupo que solo conoce el servidor sí escriben', async () => {
    for (const quien of ['ana', 'propietario']) {
      const root = await abrir(FIRMAS, quien);
      expect(teclear(root, parrafo(root, 1), 'X')).toBe(true);
      expect(guardado.at(-1)).toContain('dosX');
      render(null, host);
    }
    const root = await abrir(
      FIRMAS.replace('data-sytue-puede="ana"', 'data-sytue-grupos="legal"'),
      'leo',
    );
    expect(teclear(root, parrafo(root, 1), 'X')).toBe(true);
  });

  test('pegar una sección pega sus párrafos, sin la protección', async () => {
    const root = await abrir(TRES, 'leo');
    placeCaretIn(parrafo(root, 2));
    root.dispatchEvent(
      new InputEvent('beforeinput', {
        inputType: 'insertFromPaste',
        bubbles: true,
        cancelable: true,
      }),
    );
    root.insertAdjacentHTML('beforeend', '<section data-sytue-seccion="x"><p>pegado</p></section>');
    root.dispatchEvent(new InputEvent('input', { inputType: 'insertFromPaste', bubbles: true }));
    expect(root.innerHTML).toBe(`${TRES}<p>pegado</p>`);
  });
});

describe('el panel', () => {
  const PERMISOS = [
    { principal_kind: 'user', principal_id: 'ana', principal_name: 'Ana Gil', role: 'editor' },
    { principal_kind: 'user', principal_id: 'eva', principal_name: 'Eva Paz', role: 'viewer' },
    { principal_kind: 'group', principal_id: 'legal', role: 'editor' },
  ];

  async function panel(content: string, quien: string, cursor: number): Promise<HTMLElement> {
    globalThis.fetch = (async (url: string) =>
      url.startsWith('/api/sharing')
        ? Response.json({ permissions: PERMISOS, shares: [] })
        : Response.json({ sub: 'leo', email: 'leo@acme.eu' })) as unknown as typeof fetch;
    const root = await abrir(content, quien);
    placeCaretIn(parrafo(root, cursor));
    const caja = document.createElement('div');
    host.after(caja);
    const ctx = contexto(content, quien === 'propietario');
    await act(async () => {
      render(
        <EditorI18nCtx.Provider value={ctx.t}>
          <ProtegerSeccionCuerpo ctx={ctx} close={() => render(null, caja)} />
        </EditorI18nCtx.Provider>,
        caja,
      );
      await Bun.sleep(5);
    });
    await act(() => Bun.sleep(5)); // lo que contesta /api/sharing
    return caja;
  }
  const boton = (caja: HTMLElement, texto: string): HTMLButtonElement => {
    const b = Array.from(caja.querySelectorAll('button')).find((x) => x.textContent === texto);
    if (!b) throw new Error(`sin botón ${texto}: ${caja.textContent}`);
    return b;
  };

  test('ofrece a quien edita el documento y añade por correo', async () => {
    const caja = await panel(TRES, 'propietario', 1);
    expect(Array.from(caja.querySelectorAll('label'), (l) => l.textContent)).toEqual([
      'Ana Gil',
      'legal',
    ]);
    await act(() => (caja.querySelector('input[type=checkbox]') as HTMLInputElement).click());
    const correo = caja.querySelector('input[type=email]') as HTMLInputElement;
    await act(() => {
      correo.value = 'leo@acme.eu';
      correo.dispatchEvent(new Event('input', { bubbles: true }));
    });
    await act(async () => {
      caja
        .querySelector('form')
        ?.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
      await Bun.sleep(0);
    });
    await act(() => boton(caja, 'Proteger sección').click());
    const s = getEditorRoot()?.querySelector('section');
    expect(s?.getAttribute('data-sytue-puede')).toBe('ana leo');
    expect(s?.textContent).toBe('dos');
    expect(caja.textContent).toBe('');
    caja.remove();
  });

  test('dentro de una sección no pierde a quien no conoce, y la quita', async () => {
    const caja = await panel(FIRMAS.replace('="ana"', '="ana zoe"'), 'propietario', 1);
    expect(caja.textContent).toContain('Otra persona');
    await act(() => boton(caja, 'Guardar').click());
    const s = getEditorRoot()?.querySelector('section');
    expect(s?.getAttribute('data-sytue-puede')).toBe('ana zoe');
    caja.remove();

    const otra = await panel(FIRMAS, 'propietario', 1);
    await act(() => boton(otra, 'Quitar la protección').click());
    expect(getEditorRoot()?.innerHTML).toBe('<p>uno</p><p>dos</p>');
    otra.remove();
  });

  test('a quien no es propietario le dice por qué no', async () => {
    const caja = await panel(FIRMAS, 'leo', 0);
    expect(caja.textContent).toBe(
      'Solo quien es propietario del documento puede proteger secciones.',
    );
    caja.remove();
  });
});
