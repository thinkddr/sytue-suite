/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Comparar documentos» sobre el folio montado: qué se pide al servicio en cada caso, que lo que
 * vuelve queda en el folio como un solo paso de deshacer y que se acepta o se rechaza como los
 * demás cambios. La comparación en sí es de Go (comparar_test.go, con los mismos vectores).
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
if (typeof document === 'undefined') GlobalRegistrator.register();

import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { ToastProvider } from '@sytue/ui';
import { PageCanvas } from '../src/editor/canvas/PageCanvas';
import { getEditorRoot, resolveTrackedChanges, setTrackAuthor } from '../src/editor/canvas/exec';
import { moverHistoria } from '../src/editor/canvas/historia';
import { CompararDialog } from '../src/editor/dialogs/CompararDialog';
import type { EditorContext } from '../src/editor/types';
import { docsT } from '../src/i18n';
import comparados from './vectores/docus-comparar.json';

const caso = comparados.casos.find((c) => c.nombre === 'una palabra por otra')!;
const t = docsT('es');
const deVerdad = globalThis.fetch;
let host: HTMLElement;
let pedido: { url: string; cuerpo: Record<string, unknown> }[];
let panel: unknown;
let cerrado: number;

beforeEach(() => {
  host = document.createElement('div');
  document.body.appendChild(host);
  pedido = [];
  panel = null;
  cerrado = 0;
  setTrackAuthor({ name: 'Ana', id: 'ana' });
});
afterEach(() => {
  render(null, host);
  host.remove();
  globalThis.fetch = deVerdad;
  setTrackAuthor(null);
});

const nada = (): void => undefined;
const espera = (ms: number): Promise<void> => new Promise((listo) => setTimeout(listo, ms));

async function abrir(respuesta: { html: string; changes: number }): Promise<HTMLElement> {
  globalThis.fetch = ((url: string, init?: RequestInit) => {
    const cuerpo = typeof init?.body === 'string' ? JSON.parse(init.body) : {};
    pedido.push({ url, cuerpo });
    const con = url.startsWith('/api/versions')
      ? respuesta
      : url.startsWith('/api/documents')
        ? {
            documents: [
              { id: 'doc-1', title: 'Este' },
              { id: 'doc-2', title: 'Anexo' },
            ],
          }
        : { state: { registers: { 'doc:html': { value: '<!--sytue-track--><p>otro</p>' } } } };
    return Promise.resolve(Response.json(con));
  }) as unknown as typeof fetch;
  const ctx = {
    doc: { id: 'doc-1', kind: 'document', title: 'Contrato' },
    kind: 'document',
    locale: 'es',
    t,
    title: 'Contrato',
    content: caso.nuevo,
    contentEpoch: 1,
    connection: 'online',
    onContentInput: nada,
    exec: nada,
    ui: { panel: null, ruler: false, zoom: 100, formFill: false, track: false },
    setUi: (p: { panel?: unknown }) => (panel = p.panel),
    pageSetup: { margin: 96, landscape: false },
    setPageSetup: nada,
    stats: { words: 0, pages: 1, page: 1 },
    reportStats: nada,
    peers: [],
    peerCursors: [],
    sendCursor: nada,
    cursorDots: { aPuntos: () => null, aOffsets: () => null },
    soloLectura: false,
    versions: [{ id: 'v-1', label: 'Primera', created_at: '2026-12-01T10:00:00Z' }],
    loadVersions: () => Promise.resolve(),
  } as unknown as EditorContext;
  await act(() =>
    render(
      <ToastProvider>
        <PageCanvas ctx={ctx} />
        <CompararDialog ctx={ctx} onClose={() => (cerrado += 1)} />
      </ToastProvider>,
      host,
    ),
  );
  return getEditorRoot()!;
}

const boton = (texto: string): HTMLButtonElement =>
  [...document.querySelectorAll('button')].find((b) => b.textContent?.trim() === texto)!;
const pulsar = async (texto: string): Promise<void> => {
  await act(async () => {
    boton(texto).click();
    await espera(20);
  });
};

test('con una versión: el abierto es el revisado, y lo que vuelve se deshace de una vez', async () => {
  const root = await abrir({ html: caso.sale, changes: 2 });
  const antes = root.innerHTML;
  await pulsar(t('compare.run'));
  expect(pedido.at(-1)).toEqual({
    url: '/api/versions?id=doc-1&compare=1',
    cuerpo: {
      html: caso.nuevo,
      version_id: 'v-1',
      open_is_original: false,
      formatting: true,
      author: 'Ana',
    },
  });
  expect(cerrado).toBe(1);
  expect(panel).toBe('revision');
  expect(root.innerHTML).toBe(caso.sale);

  resolveTrackedChanges(false);
  expect(root.innerHTML).toBe(caso.original);
  moverHistoria(root);
  expect(root.innerHTML).toBe(caso.sale);
  moverHistoria(root);
  expect(root.innerHTML).toBe(antes);
});

test('con otro documento: va su contenido y el abierto es el original', async () => {
  await abrir({ html: '', changes: 0 });
  await pulsar(t('compare.document'));
  await act(() => espera(250));
  const opciones = [...document.querySelectorAll('option')].map((o) => o.textContent);
  expect(opciones).toContain('Anexo');
  expect(opciones).not.toContain('Este');
  await pulsar(t('compare.run'));
  expect(pedido.at(-1)?.cuerpo).toMatchObject({ other: '<p>otro</p>', open_is_original: true });
  // Sin diferencias, el folio ni se toca.
  expect(getEditorRoot()!.innerHTML).toBe(caso.nuevo);
  expect(panel).toBeNull();
});

test('sin fichero elegido no se puede comparar, y no se marca el formato', async () => {
  await abrir({ html: '', changes: 0 });
  await pulsar(t('compare.file'));
  expect(boton(t('compare.run')).disabled).toBe(true);
  expect(document.querySelector<HTMLInputElement>('input[role="switch"]')?.checked).toBe(false);
});
