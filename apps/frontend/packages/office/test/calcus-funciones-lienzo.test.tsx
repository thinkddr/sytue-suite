/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las funciones de Calcus sobre el lienzo montado: que cada una deje UN paso de deshacer,
 * que respeten la protección y las combinadas, que lo oculto siga oculto y que lo que es
 * vista de cada persona no entre en el documento. Las reglas de cálculo, con sus vectores
 * compartidos, están en `calcus-funciones.test.ts`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
if (typeof document === 'undefined') GlobalRegistrator.register();
// El lienzo pregunta por la sesión (vistas de filtro personales); aquí no hay servidor.
globalThis.fetch = (() =>
  Promise.resolve(new Response('{}', { status: 401 }))) as unknown as typeof fetch;

import { afterEach, describe, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { Engine } from '@sytue/formula/motor';
import { ToastProvider } from '@sytue/ui';
import { docsT } from '../src/i18n';
import { EditorCtx, EditorI18nCtx } from '../src/editor/context';
import {
  dispatchSheetCommand,
  readSheetState,
  type SheetCommand,
} from '../src/editor/sheets/mando';
import { cargarRegion } from '../src/editor/sheets/numfmt-mask';
import { getSearchTarget } from '../src/editor/sheets/search';
import { SheetCanvas } from '../src/editor/sheets/SheetCanvas';
import { parseRangeRef, rawText } from '../src/editor/sheets/format';
import type { EditorContext, SheetData, SheetModel } from '../src/editor/types';
import v from './vectores/calcus-funciones.json';

const nada = (): void => undefined;
const nadaAsync = (): Promise<void> => Promise.resolve();
const t = docsT('es');

let host: HTMLElement | null = null;
let guardado: SheetModel | null = null;
let guardados = 0;

afterEach(() => {
  if (host) render(null, host);
  host?.remove();
  host = null;
  guardado = null;
  guardados = 0;
  localStorage.clear();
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
    onContentInput: (json: string) => {
      guardado = JSON.parse(json) as SheetModel;
      guardados++;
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

const libro = (cells: Record<string, string>, extra: Partial<SheetData> = {}): SheetModel => ({
  active: 0,
  sheets: [{ name: 'Hoja1', cells, ...extra }],
});
const hoja = (): SheetData => guardado!.sheets[0]!;

const celda = (h: HTMLElement, ref: string): HTMLElement =>
  h.querySelector<HTMLElement>(`[data-ref="${ref}"]`)!;

/** Bajar y soltar el ratón van en dos turnos, como en el navegador: entre uno y otro se pinta. */
function pulsar(el: HTMLElement, extra: MouseEventInit = {}): void {
  for (const tipo of ['mousedown', 'mouseup']) {
    act(() => {
      el.dispatchEvent(new MouseEvent(tipo, { bubbles: true, cancelable: true, ...extra }));
    });
  }
}

function marcar(h: HTMLElement, desde: string, hasta: string): void {
  pulsar(celda(h, desde));
  pulsar(celda(h, hasta), { shiftKey: true });
}

function tecla(h: HTMLElement, key: string, mods: KeyboardEventInit = {}): void {
  act(() => {
    h.querySelector<HTMLElement>('[role="grid"]')!.dispatchEvent(
      new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true, ...mods }),
    );
  });
}

const mandar = (cmd: SheetCommand, value?: string): void => {
  act(() => dispatchSheetCommand(cmd, value));
};
const deshacer = (h: HTMLElement): void => tecla(h, 'z', { ctrlKey: true });

describe('cada cambio es UN paso de deshacer', () => {
  const casos: [string, SheetCommand, string | undefined, string, string][] = [
    ['rellenar una serie', 'series', '{"type":"linear","step":1}', 'A1', 'A6'],
    [
      'ordenar por varias columnas',
      'sortmulti',
      '{"keys":[{"col":0,"desc":true},{"col":1}]}',
      'A1',
      'B3',
    ],
    ['un estilo de celda', 'cellstyle', 'good', 'A1', 'B3'],
    ['bordes por lado', 'border', '{"side":"outer","stroke":"double"}', 'A1', 'B3'],
    ['casillas', 'checkbox', undefined, 'A1', 'A3'],
    ['ocultar la cuadrícula', 'gridlines', undefined, 'A1', 'A1'],
  ];
  for (const [nombre, cmd, valor, a, b] of casos) {
    test(nombre, () => {
      const cells = { A1: '1', B1: 'x', A2: '5', B2: 'y', A3: '3' };
      const h = montar(libro(cells));
      marcar(h, a, b);
      mandar(cmd, valor);
      expect(guardados).toBe(1);
      expect(hoja()).not.toEqual({ name: 'Hoja1', cells });
      deshacer(h);
      expect(hoja().cells).toEqual(cells);
      expect({ ...hoja(), id: undefined }).toEqual({ name: 'Hoja1', cells, id: undefined });
    });
  }

  test('copiar formato: se coge, se pinta en la celda pulsada y se suelta sola', () => {
    const h = montar(
      libro({ A1: '<b>1</b>', C2: 'hola' }, { styles: { A1: { fill: '#FEF08A' } } }),
    );
    pulsar(celda(h, 'A1'));
    mandar('formatPainter');
    expect(readSheetState()?.painter).toBe(true);
    expect(guardados).toBe(0);
    pulsar(celda(h, 'C2'));
    expect(hoja().cells['C2']).toBe('<b>hola</b>');
    expect(hoja().styles?.['C2']).toEqual({ fill: '#FEF08A' });
    expect(readSheetState()?.painter).toBe(false);
    expect(guardados).toBe(1);
  });
});

describe('la hoja protegida', () => {
  test('ni series, ni estilos, ni casillas en celdas bloqueadas', () => {
    const h = montar(libro({ A1: '1' }, { protect: {} }));
    marcar(h, 'A1', 'A4');
    mandar('series', '{"type":"linear","step":1}');
    mandar('cellstyle', 'good');
    mandar('checkbox');
    mandar('border', '{"side":"all"}');
    expect(guardados).toBe(0);
  });

  test('la casilla de una celda desbloqueada sí se marca, con el espacio y con un clic', () => {
    const h = montar(
      libro(
        { A1: 'FALSE', A2: 'FALSE' },
        {
          protect: {},
          styles: { A1: { locked: false } },
          validations: [{ range: 'A1:A2', type: 'checkbox', strict: true }],
        },
      ),
    );
    pulsar(celda(h, 'A1'));
    tecla(h, ' ');
    expect(hoja().cells).toEqual({ A1: 'TRUE', A2: 'FALSE' });
    pulsar(celda(h, 'A2'));
    tecla(h, ' ');
    expect(hoja().cells).toEqual({ A1: 'TRUE', A2: 'FALSE' });
  });

  test('«Mostrar fórmulas» no enseña las ocultas, ni las señala «Ir a especial», ni el rastreo', () => {
    const h = montar(
      libro(
        { A1: '1', B1: '=A1+1', B2: '=A1*2' },
        { protect: {}, styles: { B1: { hidden: true } } },
      ),
    );
    mandar('showformulas');
    expect(celda(h, 'B2').textContent).toBe('=A1*2');
    expect(celda(h, 'B1').textContent).toBe('2');
    pulsar(celda(h, 'A1'));
    mandar('gotospecial', 'formula');
    expect(h.textContent).toContain('1 de 1');
    pulsar(celda(h, 'B1'));
    mandar('traceprec');
    expect(h.querySelector('[data-rastreo]')).toBeNull();
    // Es vista de quien mira: el documento no cambia.
    expect(guardados).toBe(0);
  });
});

describe('lo que es de cada persona y lo que es del documento', () => {
  test('fórmulas a la vista y cruz no se guardan en el documento; cuadrícula y encabezados sí', () => {
    const h = montar(libro({ A1: '1' }));
    mandar('showformulas');
    mandar('crosshair');
    expect(guardados).toBe(0);
    const estado = readSheetState()!;
    expect([estado.showFormulas, estado.crosshair]).toEqual([true, true]);
    mandar('gridlines');
    mandar('headings');
    expect(hoja().hideGrid).toBe(true);
    expect(hoja().hideHeadings).toBe(true);
    mandar('gridlines');
    expect('hideGrid' in hoja()).toBe(false);
    expect(h.querySelector('[data-colhead]')).toBeNull();
  });

  test('ocultar hojas: la última a la vista no se oculta', () => {
    montar({
      active: 0,
      sheets: [
        { name: 'Uno', cells: {} },
        { name: 'Dos', cells: {} },
      ],
    });
    mandar('hidesheet');
    expect(guardado!.sheets.map((s) => s.hidden === true)).toEqual([true, false]);
    expect(guardado!.active).toBe(1);
    const antes = guardados;
    mandar('hidesheet');
    expect(guardados).toBe(antes);
    mandar('showsheet');
    expect(guardado!.sheets.some((s) => s.hidden)).toBe(false);
    expect(guardado!.active).toBe(0);
  });
});

describe('buscar en todo el libro', () => {
  const opts = { matchCase: false, wholeWord: false, regex: false, libro: true };
  const varias = (): SheetModel => ({
    active: 0,
    sheets: [
      { name: 'Uno', cells: { A1: 'enero', B2: 'Enero 2' } },
      { name: 'Escondida', cells: { A1: 'enero' }, hidden: true },
      {
        name: 'Tres',
        cells: { C3: 'enero', A1: '="enero"', A2: '="enero"' },
        protect: {},
        styles: { A1: { hidden: true }, C3: { locked: false } },
      },
    ],
  });

  test('ni las hojas ocultas ni las fórmulas ocultas; y se salta a la hoja de cada una', () => {
    const h = montar(varias());
    let n = 0;
    act(() => {
      n = getSearchTarget()!.find('enero', { ...opts, libro: false });
    });
    expect(n).toBe(2);
    act(() => {
      n = getSearchTarget()!.find('enero', opts);
    });
    expect(n).toBe(4);
    act(() => getSearchTarget()!.goTo(3));
    expect(guardado!.active).toBe(2);
    expect(celda(h, 'C3').textContent).toContain('enero');
  });

  test('se busca en lo que enseña la barra, y lo reemplazado se entiende como al teclearlo', async () => {
    await cargarRegion();
    montar({
      active: 0,
      sheets: [
        {
          name: 'H',
          cells: { A1: '1.5', A2: '45366', A3: '=SUM(A1,0.5)' },
          formats: { A2: { id: 'date' } },
        },
      ],
    });
    const cuantas = (q: string): number => {
      let n = 0;
      act(() => {
        n = getSearchTarget()!.find(q, opts);
      });
      return n;
    };
    expect(['1,5', '2024', 'SUMA', '0,5', '45366', 'SUM('].map(cuantas)).toEqual([
      1, 1, 1, 1, 0, 0,
    ]);
    cuantas(',5');
    act(() => getSearchTarget()!.replaceAll(',25'));
    cuantas('15/3');
    act(() => void getSearchTarget()!.replace(0, '16/4'));
    expect(guardado!.sheets[0]!.cells).toEqual({ A1: '1.25', A2: '45398', A3: '=SUM(A1,0.25)' });
  });

  test('reemplazar todo es un solo paso, y lo bloqueado no se escribe', () => {
    const h = montar(varias());
    act(() => {
      getSearchTarget()!.find('enero', opts);
    });
    act(() => getSearchTarget()!.replaceAll('mayo'));
    expect(guardados).toBe(1);
    expect(guardado!.sheets.map((s) => s.cells)).toEqual([
      { A1: 'mayo', B2: 'mayo 2' },
      { A1: 'enero' },
      { C3: 'mayo', A1: '="enero"', A2: '="enero"' },
    ]);
    deshacer(h);
    expect(guardado!.sheets.map((s) => s.cells)).toEqual(varias().sheets.map((s) => s.cells));
  });
});

describe('lo que se ve al elegir una celda', () => {
  test('el mensaje de entrada de una celda validada', () => {
    const h = montar(
      libro(
        {},
        {
          validations: [
            {
              range: 'B1',
              type: 'number',
              integer: true,
              op: 'gt',
              a: '0',
              promptTitle: 'Unidades',
              prompt: 'Sin decimales',
            },
          ],
        },
      ),
    );
    pulsar(celda(h, 'A1'));
    expect(h.textContent).not.toContain('Sin decimales');
    pulsar(celda(h, 'B1'));
    expect(h.textContent).toContain('Unidades');
    expect(h.textContent).toContain('Sin decimales');
  });

  test('los precedentes se dibujan y se borran', () => {
    const h = montar(libro({ A1: '1', B2: '=A1' }));
    pulsar(celda(h, 'B2'));
    mandar('traceprec');
    expect(h.querySelector('[data-rastreo="prec"]')).not.toBeNull();
    mandar('traceclear');
    expect(h.querySelector('[data-rastreo]')).toBeNull();
  });
});

describe('ordenar y quitar duplicados: cada fila se queda con sus cuentas (vectores compartidos)', () => {
  for (const x of v.ordenadas) {
    test(x.nota, () => {
      const h = montar({ active: 0, sheets: x.hojas as unknown as SheetData[] });
      // Con las flechas: el lienzo de prueba solo pinta las primeras columnas.
      const [de, a] = [parseRangeRef(x.desde)!, parseRangeRef(x.hasta)!];
      pulsar(celda(h, x.desde));
      for (let i = de.c1; i !== a.c1; i += Math.sign(a.c1 - de.c1))
        tecla(h, a.c1 > de.c1 ? 'ArrowRight' : 'ArrowLeft', { shiftKey: true });
      for (let i = de.r1; i < a.r1; i++) tecla(h, 'ArrowDown', { shiftKey: true });
      mandar(x.cmd as SheetCommand, x.valor);
      expect(guardados).toBe(1);
      expect(hoja().cells).toEqual(x.sale as unknown as Record<string, string>);
      // Y no solo el texto: lo que da cada fila es lo que daba.
      const e = new Engine({ sheets: guardado!.sheets.map((s) => s.name) });
      for (const s of guardado!.sheets)
        for (const [ref, html] of Object.entries(s.cells)) e.setCell(s.name, ref, rawText(html));
      for (const [ref, n] of Object.entries(x.valores)) expect(e.getValue('Obra', ref)).toBe(n);
      deshacer(h);
      expect(hoja().cells).toEqual(x.hojas[0]!.cells as unknown as Record<string, string>);
    });
  }
});

describe('la marca para las nativas sin actualizar', () => {
  for (const x of v.formas.quitar) {
    test(`${x.nota}: se va la marca, y vuelve al deshacer`, () => {
      // Tal como está guardado: con su marca, que no cambia nada al abrir.
      const h = montar({
        active: 0,
        sheets: [{ name: 'Hoja1', ...x.hoja, forma: 2 } as unknown as SheetData],
      });
      expect(guardados).toBe(0);
      pulsar(celda(h, x.celda));
      mandar(x.cmd as SheetCommand, x.valor);
      expect(guardados).toBe(1);
      expect(hoja()).not.toHaveProperty('forma');
      deshacer(h);
      expect(hoja().forma).toBe(2);
      tecla(h, 'y', { ctrlKey: true });
      expect(hoja()).not.toHaveProperty('forma');
    });
  }

  test('el primer campo la pone, y otra hoja no se entera', () => {
    const m = libro({ A1: '1' });
    const h = montar({ ...m, sheets: [...m.sheets, { name: 'Hoja2', cells: { A1: '2' } }] });
    pulsar(celda(h, 'A1'));
    mandar('bold');
    expect(hoja()).not.toHaveProperty('forma');
    mandar('style', '{"indent":1}');
    expect(guardado!.sheets.map((s) => s.forma)).toEqual([2, undefined]);
  });
});

describe('fallos que ya estaban', () => {
  test('abrir y tocar un libro no pierde anchos, altos ni combinadas', () => {
    const extra = { colWidths: { 1: 180 }, rowHeights: { 0: 40 }, merges: ['A3:B3'] };
    const h = montar(libro({ A1: '1' }, extra as Partial<SheetData>));
    pulsar(celda(h, 'A1'));
    mandar('gridlines');
    expect(hoja()).toMatchObject(extra);
  });

  test('el icono de un formato condicional no se queda escrito en la celda', () => {
    const h = montar(
      libro(
        { A1: '1', A2: '5', A3: '9' },
        { condFormats: [{ range: 'A1:A3', kind: 'iconSet', icons: 'arrows' }] },
      ),
    );
    const c = celda(h, 'A3');
    expect(c.querySelector('svg')).not.toBeNull();
    act(() => {
      c.dispatchEvent(new MouseEvent('dblclick', { bubbles: true, cancelable: true }));
      c.dispatchEvent(new FocusEvent('focusin', { bubbles: true }));
    });
    act(() => {
      c.dispatchEvent(new FocusEvent('focusout', { bubbles: true }));
    });
    expect(guardado?.sheets[0]?.cells['A3'] ?? '9').toBe('9');
  });
});
