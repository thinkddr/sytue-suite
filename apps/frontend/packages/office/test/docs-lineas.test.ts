/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los números de línea (src/editor/canvas/lineas.ts), con los mismos casos que apps/nucleo/office/numeracion.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, test } from 'bun:test';
import { exec, setEditorRoot } from '../src/editor/canvas/exec';
import {
  leerLineas,
  lineasEscritas,
  numerarLineas,
  renglonesDe,
  sinNumeros,
} from '../src/editor/canvas/lineas';
import { paginaActual, ponerPagina } from '../src/editor/canvas/ordenesDeSeccion';
import { leerPagina, paginaHtml, PAGINA_POR_DEFECTO } from '../src/editor/pagedecor';
import vectores from './vectores/docus-lineas.json';

beforeAll(() => void GlobalRegistrator.register());
afterAll(() => GlobalRegistrator.unregister());

test.each(vectores.atributos)('el atributo «%s»', (v, sale) => {
  const l = leerLineas(v);
  expect(l ? lineasEscritas(l) : null).toBe(sale);
});

test.each(vectores.casos.map((c) => [c.nombre, c] as const))('%s', (_, c) => {
  const renglones = c.renglones.map(([seccion, pagina]) => ({
    seccion: seccion!,
    pagina: pagina!,
  }));
  expect(numerarLineas(c.secciones.map(leerLineas), renglones)).toEqual(c.numeros);
});

describe('en el documento', () => {
  let folio: HTMLElement;
  beforeEach(() => {
    folio = document.createElement('div');
    folio.contentEditable = 'true';
    document.body.append(folio);
    setEditorRoot(folio);
  });
  afterEach(() => {
    setEditorRoot(null);
    folio.remove();
  });
  const cursorEn = (sel: string, hasta = sel): void => {
    const r = document.createRange();
    r.setStart(folio.querySelector(sel)!.firstChild!, 1);
    r.setEnd(folio.querySelector(hasta)!.firstChild!, 1);
    const s = document.getSelection()!;
    s.removeAllRanges();
    s.addRange(r);
  };

  test('los de la primera sección van en la capa de la página, aunque el papel sea el de siempre', () => {
    const lineas = { modo: 'pagina', cada: 5, desde: 1 } as const;
    const html = paginaHtml({ ...PAGINA_POR_DEFECTO, lineas });
    expect(html).toContain(' data-margins="96 96 96 96" data-lineas="pagina 5 1" contenteditable');
    folio.innerHTML = html;
    expect(leerPagina(folio.firstElementChild).lineas).toEqual(lineas);
  });

  test('los de otra, en su marca, y un salto nuevo hereda los de la suya', () => {
    folio.innerHTML =
      '<p>uno</p><div data-sytue-hoja="pagina" data-width="794" data-height="1123" data-margins="96 96 96 96" contenteditable="false"></div><p id="b">dos</p>';
    cursorEn('#b');
    const ctx = { pageSetup: PAGINA_POR_DEFECTO, setPageSetup: () => undefined };
    ponerPagina(ctx, { lineas: { modo: 'seccion', cada: 1, desde: 3 } });
    expect(folio.querySelector('[data-sytue-hoja]')!.getAttribute('data-lineas')).toBe(
      'seccion 1 3',
    );
    expect(paginaActual(ctx).lineas).toEqual({ modo: 'seccion', cada: 1, desde: 3 });
    exec('sectionBreak', 'pagina');
    const marcas = Array.from(folio.querySelectorAll('[data-sytue-hoja]'));
    expect(marcas.map((m) => m.getAttribute('data-lineas'))).toEqual([
      'seccion 1 3',
      'seccion 1 3',
    ]);
    ponerPagina(ctx, { lineas: undefined });
    expect(folio.querySelectorAll('[data-lineas]')).toHaveLength(1);
  });

  test('la orden los quita de los párrafos elegidos y los devuelve', () => {
    folio.innerHTML = '<p id="a">uno</p><p id="b">dos</p><p id="c">tres</p>';
    cursorEn('#a', '#b');
    exec('suppressLineNumbers');
    const sin = (): boolean[] => Array.from(folio.children, sinNumeros);
    expect(sin()).toEqual([true, true, false]);
    exec('suppressLineNumbers');
    expect(sin()).toEqual([false, false, false]);
    expect(folio.innerHTML).not.toContain('sytue-lineas');
  });

  test('ni tablas ni cuadros ni párrafos sin números tienen renglones que contar', () => {
    folio.innerHTML =
      '<table><tr><td>a</td></tr></table><div data-marco><p>b</p></div><hr>' +
      '<p style="--sytue-lineas:no">c</p><blockquote style="--sytue-lineas: no"><p>d</p></blockquote>';
    for (const el of folio.children) expect(renglonesDe(el as HTMLElement, 1)).toEqual([]);
  });
});
