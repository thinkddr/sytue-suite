/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Pruebas unitarias de la experiencia móvil de Sytue Office (estilo OnlyOffice Mobile):
 * cabecera compacta, barra inferior de formato rápido, hoja inspectora con pestañas
 * (Formato · Insertar · Más), reflujo «Vista móvil» y modo lectura en Docus, y mandos
 * específicos de Calcus y Diapos.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
if (typeof document === 'undefined') GlobalRegistrator.register();

import { afterEach, describe, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { ToastProvider } from '@sytue/ui';
import type { DocKind, DocumentMeta } from '@sytue/api-clients';
import { docsT } from '../../i18n';
import { EditorCtx, EditorI18nCtx } from '../context';
import { EMPTY_FORMAT, type EditorContext, type EditorUi } from '../types';
import { EditorHeader } from '../layout/EditorHeader';
import { StatusBar } from '../layout/StatusBar';
import { SettingsPanel } from '../panels/SettingsPanel';
import { PageCanvas } from '../canvas/PageCanvas';
import { MobileEditorChrome } from './MobileEditorChrome';
import { lienzoDeHoja, type SheetCommand } from '../sheets/mando';
import { cargarEditorDe } from '../tipos';
import {
  registrarAccionesMovilDeDiapos,
  registrarComandosDeDiapos,
  type SlidesCommand,
  type SlidesMobileAction,
} from '../slides/mando';

let host: HTMLElement | null = null;

afterEach(() => {
  if (host) {
    render(null, host);
    host.remove();
    host = null;
  }
  lienzoDeHoja.sheetCommandHandler = null;
  lienzoDeHoja.sheetStateReader = null;
  registrarComandosDeDiapos(null);
  registrarAccionesMovilDeDiapos(null);
});

function crearHost(): HTMLElement {
  host = document.createElement('div');
  document.body.appendChild(host);
  return host;
}

function makeCtx(
  kind: DocKind,
  overrides: {
    ui?: Partial<EditorUi>;
    exec?: (cmd: string, value?: string) => void;
    setUi?: (patch: Partial<EditorUi>) => void;
    soloLectura?: boolean;
  } = {},
): EditorContext {
  const t = docsT('es');
  const ui: EditorUi = {
    panel: null,
    settingsOpen: false,
    ruler: true,
    zoom: 100,
    formFill: false,
    track: false,
    mobileView: true,
    mobileReadMode: false,
    mobileSheet: null,
    ...overrides.ui,
  };
  return {
    doc: { id: 'doc-1', kind, title: 'Informe móvil' } as unknown as DocumentMeta,
    kind,
    locale: 'es',
    t,
    aiEnabled: true,
    esPropietario: true,
    title: 'Informe móvil',
    setTitle: () => undefined,
    save: 'saved',
    connection: 'online',
    content: '<p>Hola mundo</p>',
    contentEpoch: 1,
    onContentInput: () => undefined,
    fmt: { ...EMPTY_FORMAT, canUndo: true, canRedo: true },
    exec: (cmd, value) => overrides.exec?.(cmd, value),
    ui,
    setUi: (patch) => overrides.setUi?.(patch),
    pageSetup: { margin: 96, landscape: false },
    setPageSetup: () => undefined,
    stats: { words: 42, pages: 2, page: 1 },
    reportStats: () => undefined,
    peers: [],
    peerCursors: [],
    sendCursor: () => undefined,
    cursorDots: { aPuntos: () => null, aOffsets: () => null },
    comments: [],
    addComment: async () => undefined,
    importComments: async () => undefined,
    resolveComment: async () => undefined,
    removeComment: async () => undefined,
    versions: [],
    loadVersions: async () => undefined,
    createVersion: async () => undefined,
    restoreVersion: async () => undefined,
    applyTheme: async () => undefined,
    exportAs: async () => undefined,
    print: async () => undefined,
    saveNow: () => undefined,
    sourceRef: '',
    soloLectura: overrides.soloLectura ?? false,
    savingToDrive: false,
    saveToDrive: async () => undefined,
  };
}

/** Las tintas (`text-…` de color) y los fondos sin variante de un botón. */
const TINTAS = /^text-(text|text-muted|primary-text|on-primary)$/;
const colores = (b: Element): string[] =>
  [...b.classList].filter((c) => TINTAS.test(c) || c.startsWith('bg-')).sort();

describe('una tinta por botón', () => {
  // Con `text-text-muted` y `text-primary-text` a la vez mandaba el orden de la hoja de estilos, y
  // «Presentar», «A» y «+» salían en gris; la app nativa los pintaba bien.
  test('cabecera y barra inferior no llevan dos colores que compitan', () => {
    for (const kind of ['document', 'spreadsheet', 'presentation'] as const) {
      for (const mobileSheet of [null, 'format'] as const) {
        const h = crearHost();
        const ctx = makeCtx(kind, { ui: { mobileSheet } });
        void act(() => {
          render(
            <EditorI18nCtx.Provider value={ctx.t}>
              <EditorCtx.Provider value={ctx}>
                <ToastProvider>
                  <EditorHeader ctx={ctx} />
                  <MobileEditorChrome ctx={ctx} />
                </ToastProvider>
              </EditorCtx.Provider>
            </EditorI18nCtx.Provider>,
            h,
          );
        });
        const botones = [...h.querySelectorAll('header button, [role="toolbar"] button')];
        expect(botones.length).toBeGreaterThan(5);
        for (const b of botones) {
          const tintas = colores(b).filter((c) => TINTAS.test(c));
          expect(`${b.getAttribute('aria-label')}: ${tintas.slice(1).join(' ')}`).toBe(
            `${b.getAttribute('aria-label')}: `,
          );
        }
        const formato = [...h.querySelectorAll('[role="toolbar"] button')].find(
          (b) => b.getAttribute('aria-label') === ctx.t('mobile.format'),
        )!;
        expect(colores(formato)).toEqual(
          mobileSheet === 'format' ? ['bg-primary', 'text-on-primary'] : ['text-text'],
        );
        render(null, h);
        h.remove();
      }
    }
  });
});

describe('Sytue Office móvil (web)', () => {
  test('la cabecera móvil expone Deshacer, Rehacer, Vista móvil y Más en Docus', () => {
    const ejecutados: string[] = [];
    const parches: Partial<EditorUi>[] = [];
    const ctx = makeCtx('document', {
      exec: (cmd) => ejecutados.push(cmd),
      setUi: (p) => parches.push(p),
    });

    const el = crearHost();
    render(
      <ToastProvider>
        <EditorI18nCtx.Provider value={ctx.t}>
          <EditorCtx.Provider value={ctx}>
            <EditorHeader ctx={ctx} />
          </EditorCtx.Provider>
        </EditorI18nCtx.Provider>
      </ToastProvider>,
      el,
    );

    const undo = el.querySelector<HTMLButtonElement>('button[aria-label="Deshacer"]');
    const redo = el.querySelector<HTMLButtonElement>('button[aria-label="Rehacer"]');
    const vista = el.querySelector<HTMLButtonElement>('button[aria-label="Diseño de página"]');
    const mas = el.querySelector<HTMLButtonElement>('button[aria-label="Más opciones"]');

    expect(undo).not.toBeNull();
    expect(redo).not.toBeNull();
    expect(vista).not.toBeNull();
    expect(mas).not.toBeNull();

    undo!.click();
    redo!.click();
    vista!.click();
    mas!.click();

    expect(ejecutados).toEqual(['undo', 'redo']);
    expect(parches).toContainEqual({ mobileView: false });
    expect(parches).toContainEqual({ mobileSheet: 'more' });
  });

  test('la cabecera móvil de Diapos lanza Presentar directamente', () => {
    const cmds: SlidesCommand[] = [];
    registrarComandosDeDiapos((cmd) => cmds.push(cmd));
    const ctx = makeCtx('presentation');

    const el = crearHost();
    render(
      <ToastProvider>
        <EditorI18nCtx.Provider value={ctx.t}>
          <EditorCtx.Provider value={ctx}>
            <EditorHeader ctx={ctx} />
          </EditorCtx.Provider>
        </EditorI18nCtx.Provider>
      </ToastProvider>,
      el,
    );

    const presentar = el.querySelector<HTMLButtonElement>('button[aria-label="Presentar"]');
    expect(presentar).not.toBeNull();
    presentar!.click();
    expect(cmds).toEqual(['presentar']);
  });

  test('la barra inferior móvil abre Formato/Insertar y despacha formato rápido en Docus', () => {
    const cmds: string[] = [];
    const parches: Partial<EditorUi>[] = [];
    const ctx = makeCtx('document', {
      exec: (cmd) => cmds.push(cmd),
      setUi: (p) => parches.push(p),
    });

    const el = crearHost();
    render(
      <ToastProvider>
        <EditorI18nCtx.Provider value={ctx.t}>
          <EditorCtx.Provider value={ctx}>
            <MobileEditorChrome ctx={ctx} />
          </EditorCtx.Provider>
        </EditorI18nCtx.Provider>
      </ToastProvider>,
      el,
    );

    const dock = el.querySelector('[role="toolbar"][aria-label="Formato rápido"]');
    expect(dock).not.toBeNull();

    const formato = dock!.querySelector<HTMLButtonElement>('button[aria-label="Formato"]');
    const insertar = dock!.querySelector<HTMLButtonElement>('button[aria-label="Insertar"]');
    const negrita = dock!.querySelector<HTMLButtonElement>('button[aria-label="Negrita"]');
    expect(formato).not.toBeNull();
    expect(insertar).not.toBeNull();
    expect(negrita).not.toBeNull();

    formato!.click();
    insertar!.click();
    negrita!.click();

    expect(parches).toEqual([{ mobileSheet: 'format' }, { mobileSheet: 'insert' }]);
    expect(cmds).toEqual(['bold']);
  });

  test('en modo lectura móvil de Docus desaparece el dock y aparece el botón flotante Editar', () => {
    const parches: Partial<EditorUi>[] = [];
    const ctx = makeCtx('document', {
      ui: { mobileReadMode: true },
      setUi: (p) => parches.push(p),
    });

    const el = crearHost();
    render(
      <ToastProvider>
        <EditorI18nCtx.Provider value={ctx.t}>
          <EditorCtx.Provider value={ctx}>
            <MobileEditorChrome ctx={ctx} />
          </EditorCtx.Provider>
        </EditorI18nCtx.Provider>
      </ToastProvider>,
      el,
    );

    expect(el.querySelector('[role="toolbar"][aria-label="Formato rápido"]')).toBeNull();
    const fab = el.querySelector<HTMLButtonElement>('button[aria-label="Editar documento"]');
    expect(fab).not.toBeNull();
    fab!.click();
    expect(parches).toEqual([{ mobileReadMode: false }]);
  });

  test('la hoja inspectora de Formato en Calcus conmuta pestañas y aplica bordes y formato numérico', async () => {
    const sheetCmds: [SheetCommand, string | undefined][] = [];
    lienzoDeHoja.sheetCommandHandler = (cmd, val) => sheetCmds.push([cmd, val]);
    await cargarEditorDe('spreadsheet'); // los bordes y los estilos bajan con él
    const ctx = makeCtx('spreadsheet', { ui: { mobileSheet: 'format' } });

    const el = crearHost();
    render(
      <ToastProvider>
        <EditorI18nCtx.Provider value={ctx.t}>
          <EditorCtx.Provider value={ctx}>
            <MobileEditorChrome ctx={ctx} />
          </EditorCtx.Provider>
        </EditorI18nCtx.Provider>
      </ToastProvider>,
      el,
    );

    const tabs = Array.from(el.querySelectorAll<HTMLButtonElement>('[role="tab"]'));
    expect(tabs.map((x) => x.textContent)).toEqual(['Texto', 'Alineación', 'Celda']);

    // Pestaña Texto: aumentar tamaño
    el.querySelector<HTMLButtonElement>(
      `button[aria-label="${ctx.t('format.fontGrow')}"]`,
    )?.click();
    expect(sheetCmds[0]).toEqual(['style', '{"size":12}']);

    // Cambiar a pestaña Alineación y aplicar bordes
    tabs[1]!.click();
    await Promise.resolve();
    const todos = Array.from(el.querySelectorAll('button')).find(
      (b) => b.textContent?.trim() === ctx.t('sheet.border.all'),
    );
    expect(todos).toBeDefined();
    todos!.click();
    expect(sheetCmds).toContainEqual(['border', '{"side":"all"}']);

    // Cambiar a pestaña Celda y aplicar formato Moneda
    tabs[2]!.click();
    await Promise.resolve();
    const moneda = Array.from(el.querySelectorAll('button')).find(
      (b) => b.textContent?.trim() === ctx.t('numfmt.currency'),
    );
    expect(moneda).toBeDefined();
    moneda!.click();
    expect(sheetCmds).toContainEqual(['numfmt', 'currency']);
  });

  test('la hoja Insertar en Diapos inserta diapositiva, caja de texto y forma', () => {
    const slideCmds: [SlidesCommand, string | undefined][] = [];
    const slideMobile: [SlidesMobileAction, string | undefined][] = [];
    registrarComandosDeDiapos((cmd, val) => slideCmds.push([cmd, val]));
    registrarAccionesMovilDeDiapos((act, val) => slideMobile.push([act, val]));
    const ctx = makeCtx('presentation', { ui: { mobileSheet: 'insert' } });

    const el = crearHost();
    render(
      <ToastProvider>
        <EditorI18nCtx.Provider value={ctx.t}>
          <EditorCtx.Provider value={ctx}>
            <MobileEditorChrome ctx={ctx} />
          </EditorCtx.Provider>
        </EditorI18nCtx.Provider>
      </ToastProvider>,
      el,
    );

    const nueva = Array.from(el.querySelectorAll('button')).find((b) =>
      b.textContent?.includes('Nueva diapositiva'),
    );
    const caja = Array.from(el.querySelectorAll('button')).find((b) =>
      b.textContent?.includes('Cuadro de texto'),
    );
    expect(nueva).toBeDefined();
    expect(caja).toBeDefined();
    nueva!.click();
    caja!.click();
    expect(slideCmds).toContainEqual(['nueva', undefined]);
    expect(slideMobile).toContainEqual(['cajaTexto', undefined]);
  });

  test('PageCanvas activa el atributo data-mobile-reflow en pantalla estrecha con Vista móvil', () => {
    const origMatch = window.matchMedia;
    window.matchMedia = ((q: string) => ({
      matches: q.includes('767px'),
      media: q,
      onchange: null,
      addEventListener: () => undefined,
      removeEventListener: () => undefined,
      addListener: () => undefined,
      removeListener: () => undefined,
      dispatchEvent: () => false,
    })) as typeof window.matchMedia;

    try {
      const el = crearHost();
      const ctx = makeCtx('document', { ui: { mobileView: true, mobileReadMode: false } });
      render(
        <EditorI18nCtx.Provider value={ctx.t}>
          <EditorCtx.Provider value={ctx}>
            <PageCanvas ctx={ctx} />
          </EditorCtx.Provider>
        </EditorI18nCtx.Provider>,
        el,
      );
      const page = el.querySelector<HTMLElement>('.sytue-page');
      expect(page?.hasAttribute('data-mobile-reflow')).toBe(true);
      expect(page?.getAttribute('contenteditable')).toBe('true');

      // Modo lectura móvil bloquea contenteditable
      const ctxRead = makeCtx('document', { ui: { mobileView: true, mobileReadMode: true } });
      render(
        <EditorI18nCtx.Provider value={ctxRead.t}>
          <EditorCtx.Provider value={ctxRead}>
            <PageCanvas ctx={ctxRead} />
          </EditorCtx.Provider>
        </EditorI18nCtx.Provider>,
        el,
      );
      expect(el.querySelector<HTMLElement>('.sytue-page')?.getAttribute('contenteditable')).toBe(
        'false',
      );
    } finally {
      window.matchMedia = origMatch;
    }
  });

  test('el inspector contextual de escritorio (SettingsPanel) se adapta a Calcus y Diapos', () => {
    const sheetCmds: [SheetCommand, string | undefined][] = [];
    lienzoDeHoja.sheetCommandHandler = (cmd, val) => sheetCmds.push([cmd, val]);
    const el = crearHost();

    // Calcus: muestra controles de celda (bordes, formato numérico, combinar)
    const ctxSheet = makeCtx('spreadsheet', { ui: { settingsOpen: true } });
    render(
      <EditorI18nCtx.Provider value={ctxSheet.t}>
        <EditorCtx.Provider value={ctxSheet}>
          <SettingsPanel ctx={ctxSheet} />
        </EditorCtx.Provider>
      </EditorI18nCtx.Provider>,
      el,
    );
    const moneda = Array.from(el.querySelectorAll('button')).find(
      (b) => b.textContent?.trim() === ctxSheet.t('numfmt.currency'),
    );
    expect(moneda).toBeDefined();
    moneda!.click();
    expect(sheetCmds).toContainEqual(['numfmt', 'currency']);

    // Diapos: muestra disposición, tema y notas del orador
    const slideCmds: [SlidesCommand, string | undefined][] = [];
    const slideMobile: [SlidesMobileAction, string | undefined][] = [];
    registrarComandosDeDiapos((cmd, val) => slideCmds.push([cmd, val]));
    registrarAccionesMovilDeDiapos((act, val) => slideMobile.push([act, val]));
    const ctxSlides = makeCtx('presentation', { ui: { settingsOpen: true } });
    render(
      <EditorI18nCtx.Provider value={ctxSlides.t}>
        <EditorCtx.Provider value={ctxSlides}>
          <SettingsPanel ctx={ctxSlides} />
        </EditorCtx.Provider>
      </EditorI18nCtx.Provider>,
      el,
    );
    const layoutBtn = Array.from(el.querySelectorAll('button')).find(
      (b) => b.textContent?.trim() === ctxSlides.t('slides.layout.title'),
    );
    expect(layoutBtn).toBeDefined();
    layoutBtn!.click();
    expect(slideCmds).toContainEqual(['disposicion', 'titulo']);

    // StatusBar en Diapos incluye botón de notas y en Docus incluye Ajustar al ancho
    render(
      <EditorI18nCtx.Provider value={ctxSlides.t}>
        <EditorCtx.Provider value={ctxSlides}>
          <StatusBar ctx={ctxSlides} />
        </EditorCtx.Provider>
      </EditorI18nCtx.Provider>,
      el,
    );
    const notasBtn = Array.from(el.querySelectorAll('button')).find((b) =>
      b.textContent?.includes(ctxSlides.t('slides.notes')),
    );
    expect(notasBtn).toBeDefined();
    notasBtn!.click();
    expect(slideMobile).toContainEqual(['notas', undefined]);
  });
});
