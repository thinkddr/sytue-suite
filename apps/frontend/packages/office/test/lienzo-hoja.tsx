/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El lienzo de una hoja montado como en el editor, para las pruebas que miran lo que se ve en
 * las celdas y lo que se guarda.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
if (typeof document === 'undefined') GlobalRegistrator.register();
// El lienzo pregunta por la sesión (vistas de filtro personales); aquí no hay servidor.
globalThis.fetch = (() =>
  Promise.resolve(new Response('{}', { status: 401 }))) as unknown as typeof fetch;

import { render } from 'preact';
import { act } from 'preact/test-utils';
import { ToastProvider } from '@sytue/ui';
import { docsT } from '../src/i18n';
import { EditorCtx, EditorI18nCtx } from '../src/editor/context';
import { SheetCanvas } from '../src/editor/sheets/SheetCanvas';
import type { EditorContext, SheetData, SheetModel } from '../src/editor/types';

const nada = (): void => undefined;
const nadaAsync = (): Promise<void> => Promise.resolve();

export interface Lienzo {
  host: HTMLElement;
  /** El modelo que se ha guardado, o null si no se ha cambiado nada. */
  guardado: () => SheetModel | null;
  celda: (ref: string) => HTMLElement;
  /** Lo que se lee en una celda. */
  texto: (ref: string) => string;
  pulsar: (ref: string, extra?: MouseEventInit) => void;
  tecla: (key: string, mods?: KeyboardEventInit) => KeyboardEvent;
  /** Lo que hay en la celda que se edita, o null si no se edita ninguna. */
  enCurso: () => HTMLElement | null;
  /** Deja `texto` en la celda que se edita, con el cursor al final. */
  teclear: (texto: string) => void;
  /** Una tecla en la celda que se edita. */
  teclaEnCelda: (key: string, mods?: KeyboardEventInit) => KeyboardEvent;
  /** La barra de fórmulas. */
  barra: () => HTMLTextAreaElement;
  /** Teclea en la barra, sin confirmar. */
  enBarra: (texto: string) => void;
  /** Lo que llega de otra persona. */
  recibir: (que: Record<string, string> | SheetModel) => void;
  cerrar: () => void;
}

export function montarHoja(
  cells: Record<string, string>,
  extra: Partial<SheetData> = {},
  idioma: Parameters<typeof docsT>[0] = 'es',
  soloLectura = false,
): Lienzo {
  const t = docsT(idioma);
  let guardado: SheetModel | null = null;
  let epoca = 1;
  const ctx = {
    doc: { id: 'h', kind: 'spreadsheet', title: 'Hoja' },
    kind: 'spreadsheet',
    locale: idioma,
    t,
    aiEnabled: false,
    title: 'Hoja',
    setTitle: nada,
    save: 'saved',
    connection: 'online',
    content: JSON.stringify({ active: 0, sheets: [{ name: 'Hoja1', cells, ...extra }] }),
    contentEpoch: 1,
    onContentInput: (json: string) => {
      guardado = JSON.parse(json) as SheetModel;
    },
    exec: nada,
    ui: { panel: null, settingsOpen: false, ruler: true, zoom: 100, formFill: false, track: false },
    setUi: nada,
    pageSetup: { margin: 96, landscape: false },
    setPageSetup: nada,
    stats: { words: 0, pages: 1, page: 1 },
    reportStats: nada,
    peers: [],
    peerCursors: [],
    sendCursor: nada,
    comments: [],
    addComment: nadaAsync,
    resolveComment: nadaAsync,
    removeComment: nadaAsync,
    versions: [],
    loadVersions: nadaAsync,
    createVersion: nadaAsync,
    restoreVersion: nadaAsync,
    applyTheme: nadaAsync,
    exportAs: nadaAsync,
    saveNow: nada,
    sourceRef: '',
    esPropietario: false,
    cursorDots: { aPuntos: () => null, aOffsets: () => null },
    soloLectura,
    savingToDrive: false,
    saveToDrive: nadaAsync,
  } as unknown as EditorContext;
  const host = document.createElement('div');
  document.body.appendChild(host);
  const pintar = (de: EditorContext): void => {
    act(() => {
      render(
        <ToastProvider>
          <EditorI18nCtx.Provider value={t}>
            <EditorCtx.Provider value={de}>
              <SheetCanvas ctx={de} />
            </EditorCtx.Provider>
          </EditorI18nCtx.Provider>
        </ToastProvider>,
        host,
      );
    });
  };
  pintar(ctx);
  const enCurso = (): HTMLElement | null => {
    const el = document.activeElement as HTMLElement | null;
    return el?.dataset['ref'] ? el : null;
  };
  const alFinal = (el: HTMLElement): void => {
    const r = document.createRange();
    r.selectNodeContents(el);
    r.collapse(false);
    const s = window.getSelection()!;
    s.removeAllRanges();
    s.addRange(r);
  };
  const barra = (): HTMLTextAreaElement =>
    host.querySelector<HTMLTextAreaElement>('#sytue-hoja-fx')!;
  const celda = (ref: string): HTMLElement =>
    host.querySelector<HTMLElement>(`[data-ref="${ref}"]`)!;
  return {
    host,
    guardado: () => guardado,
    celda,
    texto: (ref) => celda(ref).textContent ?? '',
    pulsar: (ref, mods = {}) => {
      act(() => {
        for (const tipo of ['mousedown', 'mouseup']) {
          celda(ref).dispatchEvent(
            new MouseEvent(tipo, { bubbles: true, cancelable: true, ...mods }),
          );
        }
      });
    },
    tecla: (key, mods = {}) => {
      const ev = new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true, ...mods });
      act(() => {
        host.querySelector<HTMLElement>('[role="grid"]')!.dispatchEvent(ev);
      });
      return ev;
    },
    enCurso,
    teclear: (texto) => {
      const el = enCurso()!;
      act(() => {
        el.textContent = texto;
        alFinal(el);
        el.dispatchEvent(new Event('input', { bubbles: true }));
      });
    },
    teclaEnCelda: (key, mods = {}) => {
      const ev = new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true, ...mods });
      act(() => {
        enCurso()!.dispatchEvent(ev);
      });
      return ev;
    },
    barra,
    enBarra: (texto) => {
      act(() => {
        const el = barra();
        el.focus();
        el.value = texto;
        el.setSelectionRange(texto.length, texto.length);
        el.dispatchEvent(new Event('input', { bubbles: true }));
      });
    },
    recibir: (que) => {
      const libro = Array.isArray(que['sheets'])
        ? que
        : { active: 0, sheets: [{ name: 'Hoja1', ...extra, cells: que }] };
      pintar({ ...ctx, content: JSON.stringify(libro), contentEpoch: (epoca += 1) });
    },
    cerrar: () => {
      render(null, host);
      host.remove();
    },
  };
}
