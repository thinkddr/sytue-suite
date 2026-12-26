/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * EL FILO DE LO INMOVILIZADO SOBRE EL PAPEL: la última columna y la última fila congeladas
 * llevan una línea fuerte. En las CELDAS va sobre `--editor-page-bg`, blanco en los dos
 * temas, y es tinta de papel (`--editor-grid-edge`); con `border-border-strong`, que es del
 * tema, en oscuro salía su tinta clara sobre blanco, (244, 247, 247), y el filo no se veía.
 * En las CABECERAS va sobre `bg-subtle`, que sí es del tema, y sigue siendo el del tema.
 *
 * Chromium, con colors.css y superficie-hoja.css: el filo de las celdas pinta (131, 146, 152)
 * en claro y en oscuro (antes, (130, 137, 139) y (244, 247, 247)).
 *
 * Los bordes de estilo que no traen color van sobre las mismas celdas y llevan la misma
 * tinta, con el token del tema de reserva para lo que se pinte fuera de `.sytue-editor`.
 *
 * Ejecutar: cd apps/frontend/packages/office && bun test src/editor/sheets/filoPapel.test.tsx
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register();
// El lienzo pregunta por la sesión (vistas de filtro personales); aquí no hay servidor.
const fetchDeAntes = globalThis.fetch;
globalThis.fetch = (() =>
  Promise.resolve(new Response('{}', { status: 401 }))) as unknown as typeof fetch;

import { afterAll, afterEach, expect, test } from 'bun:test';
import { readFileSync } from 'node:fs';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { ToastProvider } from '@sytue/ui';
import { docsT } from '../../i18n';
import { EditorCtx, EditorI18nCtx } from '../context';
import { cellStyleCss } from './format';
import { SheetCanvas } from './SheetCanvas';
import type { EditorContext, SheetModel } from '../types';

const nada = (): void => undefined;
const nadaAsync = (): Promise<void> => Promise.resolve();
const t = docsT('es');

let host: HTMLElement | null = null;

afterEach(() => {
  if (host) render(null, host);
  host?.remove();
  host = null;
});

afterAll(async () => {
  globalThis.fetch = fetchDeAntes;
  if (registrado) await GlobalRegistrator.unregister();
});

function montar(modelo: SheetModel): HTMLElement {
  const ctx = {
    doc: { id: 'h', kind: 'spreadsheet', title: 'Hoja' },
    kind: 'spreadsheet',
    locale: 'es',
    t,
    aiEnabled: false,
    title: 'Hoja',
    setTitle: nada,
    save: 'saved',
    connection: 'online',
    content: JSON.stringify(modelo),
    contentEpoch: 1,
    onContentInput: nada,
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
    soloLectura: false,
    savingToDrive: false,
    saveToDrive: nadaAsync,
  } as unknown as EditorContext;
  const el = document.createElement('div');
  host = el;
  document.body.appendChild(el);
  act(() => {
    render(
      <ToastProvider>
        <EditorI18nCtx.Provider value={t}>
          <EditorCtx.Provider value={ctx}>
            <SheetCanvas ctx={ctx} />
          </EditorCtx.Provider>
        </EditorI18nCtx.Provider>
      </ToastProvider>,
      el,
    );
  });
  return el;
}

// Las columnas A y B y la fila 1 inmovilizadas: el filo vertical cae en B, el horizontal en
// la fila 1.
const modelo = {
  active: 0,
  sheets: [{ name: 'Hoja1', cells: { A1: 'Región', B1: 'Ventas' }, freeze: { cols: 2, rows: 1 } }],
} as SheetModel;

const clases = (h: HTMLElement, selector: string): string[] => [
  ...h.querySelector<HTMLElement>(selector)!.classList,
];

const PAPEL_R = 'border-r-[var(--editor-grid-edge)]';
const PAPEL_B = 'border-b-[var(--editor-grid-edge)]';

test('las celdas del filo llevan la tinta del papel y las cabeceras la del tema', () => {
  const h = montar(modelo);

  // B1: última columna y última fila inmovilizadas, los dos filos.
  const b1 = clases(h, '[data-ref="B1"]');
  expect(b1).toContain(PAPEL_R);
  expect(b1).toContain(PAPEL_B);
  expect(b1).not.toContain('border-r-border-strong');
  expect(b1).not.toContain('border-b-border-strong');
  // A1: solo el de abajo. B2: solo el de la derecha. C2: ninguno.
  expect(clases(h, '[data-ref="A1"]')).toContain(PAPEL_B);
  expect(clases(h, '[data-ref="A1"]')).not.toContain(PAPEL_R);
  expect(clases(h, '[data-ref="B2"]')).toContain(PAPEL_R);
  expect(clases(h, '[data-ref="B2"]')).not.toContain(PAPEL_B);
  const c2 = clases(h, '[data-ref="C2"]');
  expect(c2.filter((c) => c.includes('editor-grid-edge') || c.includes('border-strong'))).toEqual(
    [],
  );

  // Las cabeceras van sobre `bg-subtle`, que es del tema: su filo también.
  const colB = clases(h, '[data-colhead="1"]');
  expect(colB).toContain('border-r-border-strong');
  expect(colB).not.toContain(PAPEL_R);
  const fila1 = clases(h, '[data-rowhead="0"]');
  expect(fila1).toContain('border-b-border-strong');
  expect(fila1).not.toContain(PAPEL_B);
});

test('la tinta del filo es el `border-strong` del papel, marina al 54 %', () => {
  const css = readFileSync(new URL('./superficie-hoja.css', import.meta.url), 'utf8');
  const mezcla = 'color-mix(in srgb, var(--sytue-accent-800) 54%, transparent)';
  // Declarada en `.sytue-editor`, que envuelve la rejilla, y con el mismo valor que el
  // `border-strong` de `.sytue-papel`: si uno cambia sin el otro, el filo y el contorno de
  // las tarjetas dejan de ser la misma tinta.
  expect(css).toContain(`--editor-grid-edge: ${mezcla};`);
  expect(css).toContain(`--sytue-border-strong: ${mezcla};`);
  const editor = css.slice(css.indexOf('.sytue-editor {'));
  expect(editor.slice(0, editor.indexOf('}'))).toContain('--editor-grid-edge:');
});

/*
 * Los bordes de estilo sin color (`cellStyleCss`, de la cinta o de un libro importado sin
 * `<color>`): la tinta del filo, accent-800 #1a3541 al 54 %, compuesta sobre el fondo de la
 * celda como cualquier borde translúcido —fondo + α·(tinta − fondo), α = 138/255 = 0,5412—:
 *
 *   sobre el blanco: 255 + 0,5412·(26 − 255) = 131,07
 *                    255 + 0,5412·(53 − 255) = 145,68
 *                    255 + 0,5412·(65 − 255) = 152,18   → (131, 146, 152)
 *   sobre #FEF08A:   254 + 0,5412·(26 − 254) = 130,61
 *                    240 + 0,5412·(53 − 240) = 138,80
 *                    138 + 0,5412·(65 − 138) =  98,49   → (131, 139, 98)
 *
 * Chromium, con estos estilos y las clases de las celdas de SheetCanvas, igual en claro y en
 * oscuro: (130, 145, 151) y (130, 138, 98), en el fino, el discontinuo, el doble y el grueso.
 * Con `var(--sytue-border-strong)`, el de antes: (129, 136, 138) y (128, 129, 82) en claro, y
 * (244, 246, 246) y (243, 237, 179) en oscuro, un borde que no se veía. Fuera de
 * `.sytue-editor` (no hay tal sitio hoy: la rejilla solo se monta dentro del editor) queda el
 * del tema, el de siempre.
 */
test('los bordes de estilo sin color llevan la tinta del filo, con la del tema de reserva', () => {
  const tinta = 'var(--editor-grid-edge, var(--sytue-border-strong))';
  expect(cellStyleCss({ border: { t: true, r: true, b: true, l: true } })).toEqual({
    borderTop: `1px solid ${tinta}`,
    borderRight: `1px solid ${tinta}`,
    borderBottom: `1px solid ${tinta}`,
    borderLeft: `1px solid ${tinta}`,
  });
  // Con trazo y sin color: el trazo, y la misma tinta.
  expect(
    cellStyleCss({
      border: {
        t: true,
        ts: 'thick',
        r: true,
        rs: 'dashed',
        b: true,
        bs: 'dotted',
        l: true,
        ls: 'double',
      },
    }),
  ).toEqual({
    borderTop: `3px solid ${tinta}`,
    borderRight: `1px dashed ${tinta}`,
    borderBottom: `1px dotted ${tinta}`,
    borderLeft: `3px double ${tinta}`,
  });
  // El color propio manda, con trazo y sin él.
  expect(
    cellStyleCss({ border: { t: true, tc: '#DC2626', b: true, bs: 'medium', bc: '#00B050' } }),
  ).toEqual({
    borderTop: '1px solid #DC2626',
    borderBottom: '2px solid #00B050',
  });
});
