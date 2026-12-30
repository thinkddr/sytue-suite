/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La ventana dividida en paneles (sheets/division.ts), sobre el lienzo montado: la rejilla de
 * verdad es una, los demás paneles son su imagen, y al pulsar en uno se muda a él.
 */
import { montarHoja, type Lienzo } from './lienzo-hoja';
import { afterEach, describe, expect, test } from 'bun:test';
import { act } from 'preact/test-utils';
import {
  divisionEn,
  panelesDe,
  sanearDivision,
  type EjeVisto,
} from '../src/editor/sheets/division';
import { dispatchSheetCommand, readSheetState } from '../src/editor/sheets/mando';
import type { SheetData, SheetSplit } from '../src/editor/types';

let l: Lienzo;
afterEach(() => {
  l?.cerrar();
  localStorage.clear();
});

const datos: Record<string, string> = {};
for (let r = 1; r <= 60; r++) for (const c of 'ABCDEFGHIJ') datos[`${c}${r}`] = `${c}${r}`;

const montar = (extra: Partial<SheetData> = {}, soloLectura = false): void => {
  l = montarHoja(datos, extra, 'es', soloLectura);
};
const hoja = (): SheetData => l.guardado()!.sheets[0]!;
const rejilla = (): HTMLElement => l.host.querySelector<HTMLElement>('[role="grid"]')!;
const caja = (): HTMLElement => rejilla().parentElement!.parentElement!;
const espejo = (clave: string): HTMLElement =>
  l.host.querySelector<HTMLElement>(`[data-espejo="${clave}"]`)!;
const separador = (eje: string): HTMLElement =>
  l.host.querySelector<HTMLElement>(`[data-separador="${eje}"]`)!;
const mandar = (valor?: string): void => {
  act(() => dispatchSheetCommand('split', valor));
};
const raton = (el: Element, tipo: string, extra: MouseEventInit = {}): void => {
  act(() => {
    el.dispatchEvent(new MouseEvent(tipo, { bubbles: true, cancelable: true, ...extra }));
  });
};
/** Corre una caja hasta ahí, con el aviso que da el navegador. */
const correr = (el: HTMLElement, left: number, top: number): void => {
  act(() => {
    el.scrollLeft = left;
    el.scrollTop = top;
    el.dispatchEvent(new Event('scroll'));
  });
};
/** Lo que haya bajo el puntero, mientras corre `fn`: happy-dom no maqueta. */
function conDebajo(ref: string, fn: () => void): void {
  const antes = document.elementsFromPoint;
  document.elementsFromPoint = () => {
    const el = rejilla().querySelector(`[data-ref="${ref}"]`);
    return el ? [el] : [];
  };
  fn();
  document.elementsFromPoint = antes;
}

test('por dónde se parte, y qué división vale', async () => {
  const v = (await Bun.file(
    new URL('../../../../nucleo/formula/analisis/testdata/division.json', import.meta.url),
  ).json()) as {
    donde: {
      nota: string;
      sel: { c: number; r: number };
      cols: EjeVisto;
      filas: EjeVisto;
      sale: SheetSplit | null;
    }[];
    sanear: { pone: unknown; sale: SheetSplit | null }[];
  };
  for (const x of v.donde)
    expect(divisionEn(x.sel, x.cols, x.filas) ?? null, x.nota).toEqual(x.sale);
  for (const x of v.sanear)
    expect(sanearDivision(x.pone) ?? null, JSON.stringify(x.pone)).toEqual(x.sale);
  expect(panelesDe({ y: 50, row: 1 })).toEqual([
    { x: 0, y: 0 },
    { x: 0, y: 1 },
  ]);
});

describe('la ventana dividida', () => {
  test('«Dividir» parte por la celda activa, quita lo inmovilizado y se deshace', () => {
    montar({ freeze: { cols: 1, rows: 0 } });
    l.pulsar('C5');
    mandar();
    expect(hoja().split).toEqual({ x: 192, col: 2, y: 96, row: 4 });
    expect(hoja().freeze).toBeUndefined();
    expect(readSheetState()?.split).toBe(true);
    // La rejilla va al panel de abajo a la derecha, que empieza en C5 y no lleva cabeceras.
    expect(caja().dataset['panel']).toBe('11');
    expect([caja().scrollLeft, caja().scrollTop]).toEqual([192, 96]);
    expect(rejilla().querySelector('[role="columnheader"], [role="rowheader"]')).toBeNull();
    expect(l.host.querySelectorAll('[role="grid"]')).toHaveLength(1);
    expect(espejo('00').querySelectorAll('[role="columnheader"]').length).toBeGreaterThan(2);
    expect(espejo('01').querySelector('[role="columnheader"]')).toBeNull();
    expect(espejo('10').querySelector('[role="rowheader"]')).toBeNull();
    // Los identificadores son de la rejilla, y no se repiten en sus imágenes.
    const ids = [...l.host.querySelectorAll('[id]')].map((x) => x.id);
    expect(new Set(ids).size).toBe(ids.length);
    mandar();
    expect(hoja().split).toBeUndefined();
    expect(l.host.querySelectorAll('[data-espejo], [data-separador]')).toHaveLength(0);
  });

  test('inmovilizar quita la división', () => {
    montar({ split: { y: 96, row: 4 } });
    act(() => dispatchSheetCommand('freeze', '0,1'));
    expect(hoja().freeze).toEqual({ cols: 0, rows: 1 });
    expect(hoja().split).toBeUndefined();
  });

  test('los de una columna corren juntos a lo ancho, y los de una fila, a lo alto', () => {
    montar({ split: { x: 192, col: 2, y: 96, row: 4 } });
    expect(caja().dataset['panel']).toBe('00');
    expect([espejo('11').scrollLeft, espejo('11').scrollTop]).toEqual([192, 96]);
    correr(espejo('11'), 500, 960);
    expect([espejo('10').scrollLeft, espejo('10').scrollTop]).toEqual([500, 0]);
    expect([espejo('01').scrollLeft, espejo('01').scrollTop]).toEqual([0, 960]);
    expect([caja().scrollLeft, caja().scrollTop]).toEqual([0, 0]);
    // Cada uno pinta lo suyo.
    expect(espejo('11').querySelector('[data-ref="H45"]')).not.toBeNull();
    expect(rejilla().querySelector('[data-ref="H45"]')).toBeNull();
  });

  test('pulsar en otro panel trae la rejilla, con la pulsación', () => {
    montar({ split: { y: 96, row: 4 } });
    correr(espejo('01'), 0, 960);
    conDebajo('B45', () => raton(espejo('01'), 'mousedown'));
    expect(caja().dataset['panel']).toBe('01');
    expect(caja().scrollTop).toBe(960);
    expect(readSheetState()?.selection).toBe('B45');
    expect(document.activeElement).toBe(rejilla());
    expect(espejo('00').scrollTop).toBe(0);
    expect(l.guardado()).toBeNull();
  });

  test('una fórmula señala en otro panel y al acabar vuelve al suyo', () => {
    montar({ split: { y: 96, row: 4 } });
    correr(espejo('01'), 0, 960);
    l.pulsar('A2');
    l.tecla('=');
    l.teclear('=');
    conDebajo('B45', () => raton(espejo('01'), 'mousedown'));
    raton(rejilla(), 'mouseup');
    expect(caja().dataset['panel']).toBe('01');
    expect(l.enCurso()!.textContent).toBe('=B45');
    // En el panel de la celda se sigue viendo lo que se escribe.
    expect(espejo('00').querySelector('[data-ref="A2"]')!.textContent).toBe('=B45');
    l.teclaEnCelda('Enter');
    expect(hoja().cells['A2']).toBe('=B45');
    expect(caja().dataset['panel']).toBe('00');
  });

  test('F6 recorre los paneles y, tras el último, deja la tecla a la cinta', () => {
    montar({ split: { x: 192, col: 2, y: 96, row: 4 } });
    let ala = 0;
    const cinta = (e: Event): void => void ((e as KeyboardEvent).key === 'F6' && ala++);
    window.addEventListener('keydown', cinta);
    const van: (string | undefined)[] = [];
    for (let i = 0; i < 4; i++) {
      l.tecla('F6');
      van.push(caja().dataset['panel']);
    }
    window.removeEventListener('keydown', cinta);
    expect(van).toEqual(['10', '01', '11', '00']);
    expect(ala).toBe(1);
  });

  test('el corte se mueve con las flechas, se quita con Supr o con dos clics, y se deshace', () => {
    montar({ split: { x: 192, col: 2, y: 96, row: 4 } });
    expect(separador('x').getAttribute('aria-valuenow')).toBe('192');
    separador('x').parentElement!.getBoundingClientRect = () => new DOMRect(0, 0, 900, 600);
    act(() => {
      separador('x').dispatchEvent(
        new KeyboardEvent('keydown', { key: 'ArrowRight', bubbles: true }),
      );
    });
    expect(hoja().split).toEqual({ x: 216, col: 2, y: 96, row: 4 });
    act(() => {
      separador('x').dispatchEvent(new KeyboardEvent('keydown', { key: 'Delete', bubbles: true }));
    });
    expect(hoja().split).toEqual({ y: 96, row: 4 });
    raton(separador('y'), 'dblclick');
    expect(hoja().split).toBeUndefined();
  });

  test('en un documento de solo lectura se ve dividida y no se mueve', () => {
    montar({ split: { x: 192, col: 2 } }, true);
    expect(espejo('10')).not.toBeNull();
    expect(separador('x')).toBeNull();
  });
});
