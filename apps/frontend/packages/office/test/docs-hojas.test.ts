/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las secciones con papel propio: cómo se leen, contra los vectores que comparten con la app nativa
 * y con la exportación (`vectores/docus-secciones.json`), y lo que hacen sus órdenes sobre un folio.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, describe, expect, test } from 'bun:test';
import type { EditorContext, PageSetup } from '../src/editor/types';
import vectoresDeSalto from './vectores/docus-salto-seccion.json';
import vectores from './vectores/docus-secciones.json';

if (typeof document === 'undefined') GlobalRegistrator.register();

const { exec, setEditorRoot } = await import('../src/editor/canvas/exec');
const { moverHistoria } = await import('../src/editor/canvas/historia');
const {
  borrarSalto,
  estadoDeSeccion,
  formatoDeSeccion,
  numeracionDeSeccion,
  paginaActual,
  ponerPagina,
} = await import('../src/editor/canvas/ordenesDeSeccion');
const { regionDePagina } = await import('../src/editor/canvas/usePaginas');
const { MARCA, REGION, regionEn, seccionesDe } = await import('../src/editor/canvas/secciones');
const { leerPagina, margenesPagina, medidasPagina } = await import('../src/editor/pagedecor');
const { saneaHtmlDeDocumento } = await import('@sytue/ui');

function montar(html: string): HTMLElement {
  const root = document.createElement('div');
  root.contentEditable = 'true';
  root.innerHTML = html;
  document.body.replaceChildren(root);
  setEditorRoot(root);
  return root;
}
/** El cursor, en el primer texto que contiene `busca`, justo delante. */
function cursor(root: HTMLElement, busca: string): void {
  const w = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
  for (let n = w.nextNode(); n; n = w.nextNode()) {
    const en = (n as Text).data.indexOf(busca);
    if (en >= 0) return void document.getSelection()!.collapse(n, en);
  }
  throw new Error(`no está «${busca}»`);
}
/** El folio en corto: `p uno | #pagina 1123x794 | H first …`. */
const corto = (root: HTMLElement): string =>
  Array.from(root.children, (el) => {
    const texto = el.textContent ? ` ${el.textContent}` : '';
    if (el.matches(MARCA)) {
      const a = (n: string): string => el.getAttribute(n) ?? '';
      const desde = a('data-desde') && ` desde ${a('data-desde')}`;
      return `#${a('data-sytue-hoja')} ${a('data-width')}x${a('data-height')}${desde}`;
    }
    for (const c of ['header', 'footer'] as const) {
      const v = el.getAttribute(`data-doc-${c}`);
      if (v === null) continue;
      const otra = el.hasAttribute('data-first-page-different') ? '*' : '';
      return `${c === 'header' ? 'H' : 'F'}${otra}${v && ` ${v}`}${texto && `:${texto}`}`;
    }
    return el.tagName.toLowerCase() + texto;
  }).join(' | ');

afterEach(() => {
  setEditorRoot(null);
  document.body.replaceChildren();
});

describe('las secciones de un documento', () => {
  for (const { nombre, html, secciones } of vectores.casos)
    test(nombre, () => {
      const root = montar(html);
      const leidas = seccionesDe(root, leerPagina(root.querySelector('[data-sytue-page]')));
      const textos = leidas.map((): string[] => []);
      let i = 0;
      for (const el of root.children) {
        if (el.matches(MARCA)) i++;
        else if (!el.matches('[data-doc-header],[data-doc-footer]'))
          for (const p of [el, ...el.querySelectorAll('p')])
            if (p.matches('p')) textos[i]!.push(p.textContent ?? '');
      }
      const salen = leidas.map((s, k) => {
        const { w, h } = medidasPagina(s.pagina);
        const [encabezado, pie] = (['header', 'footer'] as const).map((c) => {
          const de = (primera: boolean, par: boolean): string | null =>
            regionEn(s, c, primera, par)?.textContent ?? null;
          return {
            distinta: s.distinta[c],
            primera: de(true, false),
            impar: de(false, false),
            par: de(false, true),
          };
        });
        return {
          salto: s.marca ? s.salto : null,
          papel: [w, h],
          margenes: [...margenesPagina(s.pagina)],
          desde: s.desde ?? null,
          formato: formatoDeSeccion(s),
          texto: textos[k]!.join(' '),
          encabezado,
          pie,
        };
      });
      expect(salen as unknown).toEqual(secciones);
    });

  test('el saneado las respeta', () => {
    for (const { html } of vectores.casos.slice(4, 8)) {
      const limpio = montar(saneaHtmlDeDocumento(html));
      const marcas = limpio.querySelectorAll(MARCA);
      expect(marcas.length).toBeGreaterThan(0);
      for (const m of marcas) expect(m.getAttribute('data-width')).toMatch(/^\d/);
      const n = montar(html).querySelectorAll(REGION).length;
      expect(montar(saneaHtmlDeDocumento(html)).querySelectorAll(REGION)).toHaveLength(n);
    }
  });
});

describe('las órdenes de sección', () => {
  test('el salto parte el párrafo del cursor y se deshace en un paso', () => {
    const root = montar('<p>uno dos</p><p>tres</p>');
    cursor(root, 'dos');
    exec('sectionBreak', 'impar');
    expect(corto(root)).toBe('p uno  | #impar 794x1123 | p dos | p tres');
    expect(estadoDeSeccion()).toMatchObject({ i: 1, vinculada: true });
    moverHistoria(root, false);
    expect(corto(root)).toBe('p uno dos | p tres');
  });

  test('en un extremo del párrafo no deja uno vacío, y al final abre uno donde escribir', () => {
    const root = montar('<p>uno</p><p>dos</p>');
    cursor(root, 'dos');
    exec('sectionBreak', 'pagina');
    expect(corto(root)).toBe('p uno | #pagina 794x1123 | p dos');
    document.getSelection()!.collapse(root.lastElementChild!.firstChild, 3);
    exec('sectionBreak', 'par');
    expect(corto(root)).toBe('p uno | #pagina 794x1123 | p dos | #par 794x1123 | p');
  });

  test('una tabla no se parte: la sección empieza detrás', () => {
    const root = montar('<table><tbody><tr><td><p>celda</p></td></tr></tbody></table><p>dos</p>');
    cursor(root, 'celda');
    exec('sectionBreak', 'pagina');
    expect(corto(root)).toBe('table celda | #pagina 794x1123 | p dos');
  });

  test('el pie del final sigue siendo de lo de delante, y lo de detrás lo hereda', () => {
    const root = montar(
      '<div data-doc-header="">A</div><p>uno</p><p>dos</p><div data-doc-footer="">Pie</div>',
    );
    cursor(root, 'dos');
    exec('sectionBreak', 'pagina');
    expect(corto(root)).toBe('H: A | F: Pie | p uno | #pagina 794x1123 | p dos');
  });

  test('el papel es el de la sección del cursor', () => {
    const root = montar('<p>uno</p><p>dos</p>');
    let pageSetup: PageSetup = { margin: 96, landscape: false };
    const ctx = {
      get pageSetup() {
        return pageSetup;
      },
      setPageSetup: (p) => (pageSetup = { ...pageSetup, ...p }),
    } as Pick<EditorContext, 'pageSetup' | 'setPageSetup'>;
    cursor(root, 'dos');
    exec('sectionBreak', 'pagina');
    ponerPagina(ctx, { landscape: true });
    expect(corto(root)).toBe('p uno | #pagina 1123x794 | p dos');
    expect(paginaActual(ctx).landscape).toBe(true);
    expect(pageSetup.landscape).toBe(false);
    cursor(root, 'uno');
    expect(paginaActual(ctx).landscape).toBe(false);
    ponerPagina(ctx, { margin: 48 });
    expect(leerPagina(root.querySelector('[data-sytue-page]')).margin).toBe(48);
    expect(leerPagina(root.querySelector(MARCA)).margin).toBe(96);
    // El color del papel es de todo el documento, esté donde esté el cursor.
    cursor(root, 'dos');
    ponerPagina(ctx, { color: '#FFF8E1' });
    expect(pageSetup.color).toBe('#FFF8E1');
  });

  test('primera página distinta: pone la suya y, al quitarla, conserva lo escrito', () => {
    const root = montar('<div data-doc-header="">A</div><p>uno</p>');
    cursor(root, 'uno');
    exec('differentFirstPage');
    expect(corto(root)).toBe('H*: A | H first | p uno');
    exec('differentFirstPage');
    expect(corto(root)).toBe('H: A | p uno');
    exec('differentFirstPage');
    root.children[1]!.textContent = 'Portada';
    exec('differentFirstPage');
    expect(corto(root)).toBe('H: A | H first: Portada | p uno');
  });

  test('pares distintas es de todo el documento', () => {
    const marca = vectores.casos[6]!.html.match(/<div data-sytue-hoja.*?<\/div>/)![0];
    const root = montar(
      `<div data-doc-header="">A</div><p>uno</p>${marca}<div data-doc-header="">B</div><p>dos</p>`,
    );
    cursor(root, 'uno');
    exec('oddEvenHeaders');
    expect(corto(root)).toBe('H: A | H even | p uno | #pagina 794x1123 | H: B | H even | p dos');
    expect(estadoDeSeccion().pares).toBe(true);
    exec('oddEvenHeaders');
    expect(corto(root)).toBe('H: A | p uno | #pagina 794x1123 | H: B | p dos');
  });

  test('vincular al anterior quita los suyos, y desvincular los copia', () => {
    const root = montar('<div data-doc-header="">A</div><p>uno</p><p>dos</p>');
    cursor(root, 'dos');
    exec('linkHeaders'); // en la primera no hay anterior
    expect(corto(root)).toBe('H: A | p uno | p dos');
    exec('sectionBreak', 'pagina');
    exec('linkHeaders');
    expect(corto(root)).toBe('H: A | p uno | #pagina 794x1123 | H: A | p dos');
    expect(estadoDeSeccion().vinculada).toBe(false);
    exec('linkHeaders');
    expect(corto(root)).toBe('H: A | p uno | #pagina 794x1123 | p dos');
  });

  test('cada sección se numera a su manera', () => {
    const campo = '<span data-page-field="lower-roman 1">i</span>';
    const root = montar(`<div data-doc-footer="">${campo}</div><p>uno</p><p>dos</p>`);
    cursor(root, 'dos');
    exec('sectionBreak', 'pagina');
    expect(numeracionDeSeccion()).toEqual({
      hayCampo: true,
      primera: false,
      formato: 'lower-roman',
    });
    // Con el mismo formato no hace falta un pie propio.
    exec('pageNumberFormat', 'lower-roman 4');
    expect(corto(root)).toBe('F: i | p uno | #pagina 794x1123 desde 4 | p dos');
    exec('pageNumberFormat', 'upper-roman 1');
    expect(corto(root)).toBe('F: i | p uno | #pagina 794x1123 desde 1 | F: I | p dos');
    exec('pageNumberFormat', 'upper-roman sigue');
    expect(numeracionDeSeccion()).toMatchObject({ formato: 'upper-roman' });
    expect(root.querySelector(MARCA)!.hasAttribute('data-desde')).toBe(false);
    cursor(root, 'uno');
    expect(numeracionDeSeccion()).toMatchObject({
      primera: true,
      formato: 'lower-roman',
      desde: 1,
    });
  });
});

describe('Retroceso y Suprimir en el salto de sección', () => {
  for (const { que, html, tecla, en, queda } of vectoresDeSalto) {
    test(que, () => {
      const root = montar(html);
      const p = Array.from(root.querySelectorAll('p')).find((x) => x.textContent === String(en))!;
      const atras = tecla === 'Backspace';
      document.getSelection()!.collapse(p.firstChild, atras ? 0 : 1);
      expect(borrarSalto(root, atras)).toBe(true);
      expect(root.innerHTML).toBe(queda);
      if (html !== queda) {
        moverHistoria(root, false);
        expect(root.innerHTML).toBe(html);
      }
      // En medio del texto, o entre dos párrafos, es del navegador.
      document.getSelection()!.collapse(p.firstChild, atras ? 1 : 0);
      expect(borrarSalto(root, atras)).toBe(false);
    });
  }
});

test('el encabezado de una página es el suyo: el de la primera, el de las pares o el normal', () => {
  const root = montar(
    '<div data-doc-header="" data-first-page-different="">N</div><div data-doc-header="first">P</div>' +
      '<div data-doc-header="even">E</div><p>uno</p>',
  );
  const de = (numero: number, primera: boolean, blanca?: true): string | undefined =>
    regionDePagina(
      root,
      { hoja: 0, numero, primera, blanca } as Parameters<typeof regionDePagina>[1],
      'header',
    )?.textContent;
  expect([de(1, true), de(2, false), de(3, false), de(4, false, true)]).toEqual([
    'P',
    'E',
    'N',
    undefined,
  ]);
});
