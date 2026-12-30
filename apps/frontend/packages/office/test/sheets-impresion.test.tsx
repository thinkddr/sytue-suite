/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Configurar la impresión de una hoja: lo que se entiende de lo escrito, que el área y los
 * títulos sigan a sus celdas y el cuadro sobre el lienzo montado.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
if (typeof document === 'undefined') GlobalRegistrator.register();
globalThis.fetch = (() =>
  Promise.resolve(new Response('{}', { status: 401 }))) as unknown as typeof fetch;

import { afterEach, describe, expect, test } from 'bun:test';
import { readFileSync } from 'node:fs';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { ToastProvider } from '@sytue/ui';
import { docsT } from '../src/i18n';
import { EditorCtx, EditorI18nCtx } from '../src/editor/context';
import {
  areaDeImpresion,
  columnasDeTitulo,
  filasDeTitulo,
  sanearImpresion,
  seleccionComoArea,
} from '../src/editor/sheets/impresion';
import {
  dispatchSheetCommand,
  readSheetState,
  type SheetCommand,
} from '../src/editor/sheets/mando';
import { moverRango } from '../src/editor/sheets/mover-rango';
import { moverObjetos } from '../src/editor/sheets/refshift';
import { sanitizeSheet, SheetCanvas } from '../src/editor/sheets/SheetCanvas';
import type { EditorContext, SheetModel, SheetPrint } from '../src/editor/types';

interface Caso {
  op: 'area' | 'filas' | 'columnas' | 'sanear' | 'mover';
  texto?: string;
  crudo?: unknown;
  antes?: SheetPrint;
  filas?: boolean;
  desde?: number;
  cantidad?: number;
  esperado: unknown;
}
const v = JSON.parse(
  readFileSync(
    new URL('../../../../nucleo/formula/analisis/testdata/impresion.json', import.meta.url),
    'utf8',
  ),
) as { casos: Caso[] };

test('las mismas reglas que la app nativa y el servicio', () => {
  expect(v.casos.length).toBeGreaterThan(0);
  const mover = (c: Caso): SheetPrint | null =>
    moverObjetos(
      { name: 'H', cells: {}, print: c.antes! },
      { eje: c.filas ? 'fila' : 'columna', desde: c.desde!, cantidad: c.cantidad!, tope: 16384 },
    ).print ?? null;
  for (const c of v.casos) {
    const got = {
      area: () => areaDeImpresion(c.texto!),
      filas: () => filasDeTitulo(c.texto!),
      columnas: () => columnasDeTitulo(c.texto!),
      sanear: () => sanearImpresion(c.crudo),
      mover: () => mover(c),
    }[c.op]();
    expect([c.op, c.texto ?? c.crudo ?? c.antes, got]).toEqual([
      c.op,
      c.texto ?? c.crudo ?? c.antes,
      c.esperado,
    ] as never);
  }
});

describe('sigue a sus celdas', () => {
  const con = (print: SheetPrint) => ({ name: 'H', cells: {}, print });

  test('al abrir el documento se conserva, y vacía no se guarda', () => {
    const buena: SheetPrint = { area: 'A1:C9', rows: '1:1', landscape: true, paper: 'A3' };
    expect(sanitizeSheet(con(buena), 0).print).toEqual(buena);
    expect('print' in sanitizeSheet(con({}), 0)).toBe(false);
  });

  test('al mover el rango con el ratón', () => {
    const m: SheetModel = { active: 0, sheets: [con({ area: 'A1:B2,D4' })] };
    const r = moverRango(m, 0, { c1: 0, r1: 0, c2: 1, r2: 1 }, { hoja: 0, c: 2, r: 5 });
    expect(r?.sheets[0]?.print).toEqual({ area: 'C6:D7,D4' });
  });
});

test('la selección, como área: las filas y las columnas enteras, como tales', () => {
  const area = (c1: number, r1: number, c2: number, r2: number): string =>
    seleccionComoArea({ c1, r1, c2, r2 }, 100, 26);
  expect(area(1, 2, 1, 2)).toBe('B3');
  expect(area(1, 2, 3, 5)).toBe('B3:D6');
  expect(area(1, 0, 3, 99)).toBe('B:D');
  expect(area(0, 1, 25, 4)).toBe('2:5');
  expect(area(0, 0, 25, 99)).toBe('');
});

describe('el cuadro', () => {
  let host: HTMLElement | null = null;
  let guardado: SheetModel | null = null;
  let impresas: unknown[] = [];
  const nada = (): void => undefined;
  const t = docsT('es');

  afterEach(() => {
    if (host) render(null, host);
    host?.remove();
    host = null;
    guardado = null;
    impresas = [];
  });

  const montar = (
    print?: SheetPrint,
    soloLectura = false,
    cells: Record<string, string> = { A1: '1', C4: '2' },
  ): void => {
    const modelo: SheetModel = {
      active: 0,
      sheets: [{ name: 'Uno', cells, ...(print ? { print } : {}) }],
    };
    const ctx = {
      doc: { id: 'h', kind: 'spreadsheet', title: 'Hoja' },
      kind: 'spreadsheet',
      locale: 'es',
      t,
      aiEnabled: false,
      title: 'Hoja',
      connection: 'online',
      content: JSON.stringify(modelo),
      contentEpoch: 1,
      onContentInput: (json: string) => {
        guardado = JSON.parse(json) as SheetModel;
      },
      ui: { panel: null, settingsOpen: false, ruler: true, zoom: 100 },
      setUi: nada,
      reportStats: nada,
      peers: [],
      peerCursors: [],
      sendCursor: nada,
      comments: [],
      versions: [],
      print: (parte?: unknown) => {
        impresas.push(parte);
        return Promise.resolve();
      },
      sourceRef: '',
      cursorDots: { aPuntos: () => null, aOffsets: () => null },
      soloLectura,
    } as unknown as EditorContext;
    host = document.createElement('div');
    document.body.appendChild(host);
    void act(() =>
      render(
        <ToastProvider>
          <EditorI18nCtx.Provider value={t}>
            <EditorCtx.Provider value={ctx}>
              <SheetCanvas ctx={ctx} />
            </EditorCtx.Provider>
          </EditorI18nCtx.Provider>
        </ToastProvider>,
        host!,
      ),
    );
  };
  const mandar = (cmd: SheetCommand, valor?: string): void => {
    void act(() => void dispatchSheetCommand(cmd, valor));
  };
  const cuadro = (): HTMLElement => document.querySelector<HTMLElement>('[role="dialog"]')!;
  const campo = (rotulo: string): HTMLInputElement => {
    const l = [...cuadro().querySelectorAll('label')].find((x) => x.textContent === rotulo)!;
    return document.getElementById(l.htmlFor) as HTMLInputElement;
  };
  const poner = (rotulo: string, valor: string, tipo: 'input' | 'change' = 'input'): void => {
    const c = campo(rotulo);
    void act(() => {
      c.value = valor;
      c.dispatchEvent(new Event(tipo, { bubbles: true }));
    });
  };
  const boton = (texto: string): HTMLButtonElement =>
    [...cuadro().querySelectorAll('button')].find((b) => b.textContent?.trim() === texto)!;
  const aplicar = (): void => {
    void act(() => {
      cuadro()
        .querySelector('form')!
        .dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    });
  };

  test('lo elegido se guarda en la hoja, y lo de serie no ensucia', () => {
    montar();
    mandar('pagesetup');
    void act(() => boton('Usar la selección').click());
    expect(campo('Área de impresión').value).toBe('A1');
    poner('Área de impresión', 'a1:c4');
    poner('Filas que se repiten en cada página', '1');
    poner('Tamaño de página', 'A3', 'change');
    poner('Orientación', 'landscape', 'change');
    poner('Márgenes de página', 'custom', 'change');
    poner('Arriba (mm)', '12,5');
    poner('Tamaño al imprimir', 'pages', 'change');
    poner('Páginas de alto', '3');
    aplicar();
    expect(cuadro()).toBeNull();
    expect(guardado!.sheets[0]!.print).toEqual({
      area: 'A1:C4',
      rows: '1:1',
      landscape: true,
      paper: 'A3',
      margins: [12.5, 18, 19, 18],
      fitH: 3,
    });
    mandar('pagesetup', '{}');
    expect('print' in guardado!.sheets[0]!).toBe(false);
  });

  test('lo que no se entiende lo dice y no deja aplicar', () => {
    montar({ scale: 80, margins: [19, 6.4, 19, 6.4] });
    mandar('pagesetup');
    expect(campo('Márgenes de página').value).toBe('narrow');
    expect(campo('Porcentaje').value).toBe('80');
    poner('Porcentaje', '5');
    expect(cuadro().textContent).toContain('Escribe un número del 10 al 400.');
    poner('Porcentaje', '100');
    poner('Área de impresión', 'esto no');
    expect(cuadro().textContent).toContain('Escribe un rango como A1:F40.');
    aplicar();
    expect(guardado).toBeNull();
  });

  test('imprimir no cambia nada, tampoco en solo lectura', () => {
    montar(undefined, true);
    mandar('print');
    elegir('B3');
    mandar('printselection');
    expect(impresas).toEqual([undefined, { selection: { sheet: 0, range: 'B3' } }]);
    expect(guardado).toBeNull();
  });

  const elegir = (ref: string): void => {
    const celda = document.querySelector<HTMLElement>(`[data-ref="${ref}"]`)!;
    void act(() => {
      celda.dispatchEvent(new MouseEvent('mousedown', { bubbles: true }));
      celda.dispatchEvent(new MouseEvent('mouseup', { bubbles: true }));
    });
  };

  test('los saltos se ponen y se quitan en la celda activa, y el cuadro los respeta', () => {
    montar();
    mandar('rowbreak'); // antes de la primera no hay nada que cortar
    expect(guardado).toBeNull();
    expect(readSheetState()!.breaks).toEqual({ row: false, col: false, any: false });
    elegir('B3');
    mandar('rowbreak');
    mandar('colbreak');
    expect(guardado!.sheets[0]!.print).toEqual({ rowBreaks: [3], colBreaks: [2] });
    expect(readSheetState()!.breaks).toEqual({ row: true, col: true, any: true });
    mandar('pagesetup');
    poner('Orientación', 'landscape', 'change');
    aplicar();
    expect(guardado!.sheets[0]!.print).toEqual({
      landscape: true,
      rowBreaks: [3],
      colBreaks: [2],
    });
    mandar('rowbreak');
    expect(guardado!.sheets[0]!.print).toEqual({ landscape: true, colBreaks: [2] });
    mandar('clearbreaks');
    expect(guardado!.sheets[0]!.print).toEqual({ landscape: true });
  });

  test('la vista enseña dónde corta cada página, sin tocar el libro, y se recuerda', () => {
    montar({ rowBreaks: [3] }, true, { A1: 'x', C60: 'x' });
    expect(document.querySelector('[data-saltos]')).toBeNull();
    mandar('breakview');
    expect(readSheetState()!.breakView).toBe(true);
    const capa = document.querySelector<HTMLElement>('[data-saltos]')!;
    // Tres páginas: el salto de la fila 3 y el que sale solo 40 filas después.
    const saltos = [...capa.querySelectorAll<HTMLElement>('[data-salto]')];
    expect(saltos.map((x) => [x.dataset['salto'], x.style.top])).toEqual([
      ['mano', `${24 * 3 - 1}px`],
      ['auto', `${24 * 43 - 1}px`],
    ]);
    expect(capa.textContent).toBe('Página 1Página 2Página 3');
    expect(capa.querySelector('[title]')).toBeNull(); // en solo lectura no se arrastran
    expect(guardado).toBeNull();
    mandar('breakview');
    expect(document.querySelector('[data-saltos]')).toBeNull();
  });

  test('un salto puesto a mano se arrastra; fuera de la hoja, se quita', () => {
    montar({ rowBreaks: [3] }, false, { A1: 'x', C60: 'x' });
    mandar('breakview');
    const arrastrar = (y: number): void => {
      const asa = document.querySelector<HTMLElement>('[data-salto="mano"] [title]')!;
      for (const [tipo, clientY] of [
        ['pointerdown', 72],
        ['pointermove', y],
        ['pointerup', y],
      ] as const)
        void act(
          () =>
            void asa.dispatchEvent(
              new PointerEvent(tipo, {
                bubbles: true,
                button: 0,
                pointerId: 1,
                clientX: 200,
                clientY,
              }),
            ),
        );
    };
    arrastrar(24 * 10 + 5); // sobre la fila 10
    expect(guardado!.sheets[0]!.print).toEqual({ rowBreaks: [10] });
    arrastrar(24 + 5); // sobre la primera
    expect('print' in guardado!.sheets[0]!).toBe(false);
    mandar('breakview');
  });

  /** Las seis zonas: tres arriba y tres abajo. */
  const zonas = (): HTMLTextAreaElement[] => [...cuadro().querySelectorAll('textarea')];
  const escribir = (i: number, valor: string): void => {
    void act(() => {
      const c = zonas()[i]!;
      c.focus();
      c.value = valor;
      c.setSelectionRange(valor.length, valor.length);
      c.dispatchEvent(new Event('input', { bubbles: true }));
    });
  };
  const marcar = (rotulo: string): void => {
    void act(() => {
      [...cuadro().querySelectorAll('label')]
        .find((l) => l.textContent?.trim() === rotulo)!
        .querySelector('input')!
        .click();
    });
  };

  test('el encabezado se escribe por zonas, con sus campos donde está el cursor', () => {
    montar({ rowBreaks: [3] });
    mandar('headerfooter');
    // Parte de los de serie, para que se vea lo que ya sale.
    expect(zonas().map((z) => z.value)).toEqual([
      '',
      '',
      '',
      '',
      '[Hoja]   [Página] / [Páginas]',
      '',
    ]);
    escribir(0, 'Pérez & Hijos ');
    void act(() => boton('Fecha').click());
    expect(zonas()[0]!.value).toBe('Pérez & Hijos [Fecha]');
    expect(document.activeElement).toBe(zonas()[0]!);
    const negrita = cuadro().querySelector<HTMLButtonElement>('[aria-label="Negrita"]')!;
    void act(() => negrita.click());
    expect(negrita.getAttribute('aria-pressed')).toBe('true');
    void act(() => zonas()[0]!.setSelectionRange(0, 5));
    void act(() => cuadro().querySelector<HTMLButtonElement>('[aria-label="Cursiva"]')!.click());
    expect(zonas()[0]!.value).toBe('[i]Pérez[i] & Hijos [Fecha]');
    aplicar();
    expect(cuadro()).toBeNull();
    expect(guardado!.sheets[0]!.print).toEqual({
      rowBreaks: [3],
      headerFooter: {
        header: ['&B&IPérez&I && Hijos &D', '', ''],
        footer: ['', '&A   &P / &N', ''],
      },
    });
    // El cuadro de la impresión lo respeta, y los de serie no se guardan.
    mandar('pagesetup');
    aplicar();
    expect(guardado!.sheets[0]!.print?.headerFooter?.header?.[0]).toContain('Pérez');
    mandar('headerfooter');
    void act(() => boton('Restablecer').click());
    aplicar();
    expect(guardado!.sheets[0]!.print).toEqual({ rowBreaks: [3] });
  });

  test('la primera página y las pares pueden llevar otros, también en blanco', () => {
    montar();
    mandar('headerfooter');
    escribir(1, '');
    escribir(4, 'todas');
    marcar('Páginas pares distintas');
    expect(zonas()[4]!.value).toBe('[Hoja]   [Página] / [Páginas]');
    escribir(4, '[página]');
    marcar('Primera página distinta');
    expect(
      zonas()
        .map((z) => z.value)
        .join(''),
    ).toBe('');
    const opciones = [...cuadro().querySelectorAll('[role="radio"]')].map((x) => x.textContent);
    expect(opciones).toEqual(['Impares', 'Pares', 'Primera página']);
    aplicar();
    expect(guardado!.sheets[0]!.print).toEqual({
      headerFooter: {
        footer: ['', 'todas', ''],
        even: { footer: ['', '&P', ''] },
        first: {},
      },
    });
  });

  test('uno que Excel no abriría lo dice y no deja aplicar', () => {
    montar();
    mandar('headerfooter');
    escribir(0, 'x'.repeat(200));
    escribir(2, 'x'.repeat(41));
    expect(cuadro().textContent).toContain('Como mucho 240 caracteres en total');
    aplicar();
    expect(guardado).toBeNull();
  });
});
