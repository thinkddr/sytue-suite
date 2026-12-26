/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las funciones de Docus que comparten reglas con la app nativa, contra los VECTORES
 * COMPARTIDOS (`vectores/docus-funciones.json`, que Go recorre en
 * `apps/fyne/editor/docus/funciones_test.go`), y los comandos nuevos sobre un folio de
 * verdad: que hacen lo que dicen, que no pierden contenido y que se deshacen en un paso.
 *   cd apps/frontend && bun test packages/office/test/docs-funciones.test.ts
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, describe, expect, test } from 'bun:test';
import { readFileSync } from 'node:fs';
import type { Autocorreccion, Correccion } from '../src/editor/autocorreccion';
import type { EstiloDeCita, Source } from '../src/editor/bibliography';
import type { Legibilidad } from '../src/editor/legibilidad';
import type { EditorCommand } from '../src/editor/types';
import type { TipoDeOrden } from '../src/editor/ordenTabla';

if (typeof document === 'undefined') GlobalRegistrator.register();

const { saneaHtmlDeDocumento } = await import('@sytue/ui');
const { docsT } = await import('../src/i18n');
const { compilarExpresion, casarExpresion, sustitutoDe } =
  await import('../src/editor/expresiones');
const { legibilidad, silabas } = await import('../src/editor/legibilidad');
const { ordenDeFilas } = await import('../src/editor/ordenTabla');
const { CARACTERES, buscarCaracteres, codigoDe } = await import('../src/editor/caracteres');
const { revisarAccesibilidad } = await import('../src/editor/accesibilidad');
const { AUTOCORRECCION, corregir } = await import('../src/editor/autocorreccion');
const { ESTILOS_DE_LISTA, numeroDeElemento, rotuloDeLista } =
  await import('../src/editor/canvas/listas');
const { leerNumeroDePagina, numeroEscrito } = await import('../src/editor/numeroPagina');
const { buildBibliographyList, citationText, entryHtml } =
  await import('../src/editor/bibliography');
const { nombreDeMarcador } = await import('../src/editor/canvas/marcadores');
const { escribirFuentes, leerFuentes } = await import('../src/editor/fuentes');
const { exec, setEditorRoot } = await import('../src/editor/canvas/exec');
const { hayHistoria, moverHistoria, olvidarHistoria } =
  await import('../src/editor/canvas/historia');
const { rangosDeExpresion } = await import('../src/editor/panels/SearchPanel');

interface Vectores {
  expresiones: {
    patron: string;
    texto: string;
    distinguir: boolean;
    error?: string;
    casa?: [number, number][];
    grupos?: string[][];
    con?: string;
    sale?: string[];
  }[];
  legibilidad: { idioma: string; texto: string; sale: Legibilidad | null }[];
  silabas: { idioma: string; palabra: string; sale: number }[];
  ordenTabla: {
    idioma: string;
    tipo: TipoDeOrden;
    valores: string[];
    asc: number[];
    desc: number[];
  }[];
  caracteres: [string, string, string][];
  buscarCaracteres: { busca: string; sale: string }[];
  autocorreccion: {
    lista: [string, string][];
    casos: { idioma: string; antes: string; tecla: string; sale: Correccion | null }[];
  };
  accesibilidad: { html: string; sale: [string, string][] }[];
  listas: { id: (typeof ESTILOS_DE_LISTA)[number][0]; css: string; sale: string[] }[];
  paginas: { valor: string; sale: string[] }[];
  marcadores: { nombre: string; sale: string | null }[];
  secciones: { html: string; orden: string; sale: string }[];
  escrito: {
    antes: string;
    ordenes: { en: string; hasta?: string; orden: EditorCommand; valor?: string }[];
    despues: string;
  };
  citas: {
    fuentes: Source[];
    citadas: string[];
    estilos: Record<EstiloDeCita, { cita: string[]; entrada: string[]; lista: string }>;
  };
}
const v = JSON.parse(
  readFileSync(new URL('./vectores/docus-funciones.json', import.meta.url), 'utf8'),
) as Vectores;

const montado = (html: string): HTMLElement => {
  const d = document.createElement('div');
  d.innerHTML = html;
  return d;
};

describe('los vectores compartidos con la app nativa', () => {
  for (const c of v.expresiones) {
    test(`la expresión ${JSON.stringify(c.patron)}`, () => {
      const ex = compilarExpresion(c.patron, c.distinguir);
      if ('error' in ex) {
        expect(ex.error).toBe(c.error as typeof ex.error);
        return;
      }
      expect(c.error).toBeUndefined();
      const casa = casarExpresion(ex, c.texto, 500);
      expect(casa.map((x) => [x.desde, x.hasta])).toEqual(c.casa!);
      expect(casa.map((x) => x.grupos)).toEqual(c.grupos!);
      if (c.con !== undefined) expect(casa.map((x) => sustitutoDe(x, c.con!))).toEqual(c.sale!);
    });
  }
  test('la legibilidad y las sílabas', () => {
    for (const c of v.legibilidad) expect(legibilidad(c.texto, c.idioma)).toEqual(c.sale);
    for (const c of v.silabas)
      expect([c.palabra, silabas(c.palabra, c.idioma)]).toEqual([c.palabra, c.sale]);
  });
  test('el orden de una columna', () => {
    for (const c of v.ordenTabla) {
      expect(ordenDeFilas(c.valores, c.tipo, false, c.idioma)).toEqual(c.asc);
      expect(ordenDeFilas(c.valores, c.tipo, true, c.idioma)).toEqual(c.desc);
    }
  });
  test('los caracteres y su búsqueda', () => {
    expect(CARACTERES.map((x) => [x.c, x.g, x.n] as [string, string, string])).toEqual(
      v.caracteres,
    );
    const t = docsT('es');
    for (const c of v.buscarCaracteres)
      expect(
        buscarCaracteres(c.busca, t)
          .map((x) => codigoDe(x.c))
          .join(' '),
      ).toBe(c.sale);
  });
  test('la autocorrección', () => {
    const pref: Autocorreccion = { ...AUTOCORRECCION, lista: v.autocorreccion.lista };
    for (const c of v.autocorreccion.casos) {
      expect({ ...c, sale: corregir(c.antes, c.tecla, c.idioma, pref) }).toEqual(c);
      expect(corregir(c.antes, c.tecla, c.idioma, { ...pref, activa: false })).toBeNull();
    }
  });
  test('la revisión de accesibilidad', () => {
    for (const c of v.accesibilidad)
      expect(
        revisarAccesibilidad(montado(c.html)).map((h) => [h.tipo, h.texto] as [string, string]),
      ).toEqual(c.sale);
  });
  test('los rótulos de lista, el número de página y los nombres de marcador', () => {
    expect(ESTILOS_DE_LISTA.map(([id, css]) => [id, css])).toEqual(
      v.listas.map((l) => [l.id, l.css] as never),
    );
    const n = [1, 2, 4, 26, 27, 53, 1999, 4000];
    for (const c of v.listas) expect(n.map((x) => rotuloDeLista(x, c.id))).toEqual(c.sale);
    for (const c of v.paginas)
      expect([1, 2, 9].map((p) => numeroEscrito(p, leerNumeroDePagina(c.valor)))).toEqual(c.sale);
    for (const c of v.marcadores) expect(nombreDeMarcador(c.nombre)).toBe(c.sale);
  });
  test('las citas y la bibliografía en cada estilo', () => {
    const { fuentes, citadas, estilos } = v.citas;
    for (const [e, c] of Object.entries(estilos) as [EstiloDeCita, (typeof estilos)['apa']][]) {
      expect(fuentes.map((f, i) => citationText(f, e, i + 1))).toEqual(c.cita);
      expect(fuentes.map((f, i) => entryHtml(f, e, i + 1))).toEqual(c.entrada);
      expect(buildBibliographyList(fuentes, citadas, e)).toBe(c.lista);
    }
  });
});

test('una expresión que retrocede no cuelga: se para sola', () => {
  const ex = compilarExpresion('(x+x+)+y');
  if ('error' in ex) throw new Error(ex.error);
  const t0 = performance.now();
  expect(casarExpresion(ex, 'x'.repeat(20_000), 500)).toEqual([]);
  expect(performance.now() - t0).toBeLessThan(5000);
});

/* ---------- Sobre el folio ---------- */

let folio: HTMLElement | null = null;
afterEach(() => {
  folio?.remove();
  folio = null;
  setEditorRoot(null);
  olvidarHistoria();
});
const montar = (html: string): HTMLElement => {
  folio = document.createElement('div');
  folio.contentEditable = 'true';
  folio.innerHTML = html;
  document.body.appendChild(folio);
  setEditorRoot(folio);
  return folio;
};
function elegir(desde: Node, hasta: Node = desde, ini = 0, fin?: number): void {
  const r = document.createRange();
  r.setStart(desde, ini);
  r.setEnd(hasta, fin ?? (hasta instanceof Text ? hasta.length : hasta.childNodes.length));
  const sel = document.getSelection()!;
  sel.removeAllRanges();
  sel.addRange(r);
}
const cursorEn = (n: Node, i = 0): void => elegir(n, n, i, i);

/** Un comando cambia el folio, avisa una vez como lo tecleado, y Ctrl+Z lo deja como estaba. */
function unPaso(f: HTMLElement, orden: () => void): string {
  const antes = f.innerHTML;
  let avisos = 0;
  const oir = (): void => void avisos++;
  f.addEventListener('input', oir);
  orden();
  f.removeEventListener('input', oir);
  const despues = f.innerHTML;
  expect(despues).not.toBe(antes);
  expect(avisos).toBeGreaterThan(0);
  expect(hayHistoria(f)).toBe(true);
  moverHistoria(f);
  expect(f.innerHTML).toBe(antes);
  moverHistoria(f, true);
  expect(f.innerHTML).toBe(despues);
  return despues;
}

describe('los comandos sobre el folio', () => {
  test('editar un enlace cambia su dirección, y la que enseña si es ella; quitarlo deja el texto', () => {
    const f = montar('<p>ve <a href="https://uno.test">https://uno.test</a> ya</p>');
    cursorEn(f.querySelector('a')!.firstChild!, 3);
    expect(unPaso(f, () => exec('editLink', 'dos.test'))).toBe(
      '<p>ve <a href="https://dos.test">https://dos.test</a> ya</p>',
    );
    cursorEn(f.querySelector('a')!.firstChild!, 3);
    expect(unPaso(f, () => exec('removeLink'))).toBe('<p>ve https://dos.test ya</p>');
  });

  test('un enlace no admite javascript:', () => {
    const f = montar('<p><a href="https://uno.test">uno</a></p>');
    cursorEn(f.querySelector('a')!.firstChild!, 1);
    exec('editLink', 'javascript:alert(1)');
    expect(f.querySelector('a')!.getAttribute('href')).not.toMatch(/^\s*javascript:/i);
  });

  test('versalitas se pone en lo elegido y se quita sin dejar rastro', () => {
    const f = montar('<p>uno <b>dos</b> tres</p>');
    elegir(f.querySelector('b')!.firstChild!);
    const con = unPaso(f, () => exec('smallCaps'));
    expect(con).toMatch(
      /^<p>uno <b><span style="font-variant: ?small-caps;?">dos<\/span><\/b> tres<\/p>$/,
    );
    elegir(f.querySelector('span')!.firstChild!);
    exec('smallCaps');
    expect(f.innerHTML).toBe('<p>uno <b>dos</b> tres</p>');
  });

  test('borde y sombreado de párrafo se ponen y se quitan', () => {
    const f = montar('<p>uno</p><p>dos</p>');
    cursorEn(f.firstChild!.firstChild!, 1);
    exec('paragraphBorder', 'box');
    exec('paragraphShading', '#fef3c7');
    const p = f.firstElementChild as HTMLElement;
    expect(p.style.borderTopStyle).toBe('solid');
    expect(p.style.backgroundColor).toBeTruthy();
    expect((f.lastElementChild as HTMLElement).getAttribute('style')).toBeNull();
    // Cada lado va entero en su propiedad: con `border-width` y compañía sueltas la app nativa
    // no sabría leer el estilo y dejaría el documento en solo lectura.
    expect(p.getAttribute('style')).not.toMatch(/border-(width|style|color|image)/);
    exec('paragraphBorder', 'top');
    expect(p.getAttribute('style')).not.toMatch(/border-(width|style|color|image)/);
    expect([p.style.borderTopStyle, p.style.borderLeftStyle]).toEqual(['', 'solid']);
    exec('paragraphBorder', 'none');
    exec('paragraphShading', '');
    expect(p.getAttribute('style')).toBeNull();
  });

  test('ordenar la tabla mueve filas enteras y deja la cabecera', () => {
    const f = montar(
      '<table><tbody><tr><th>Quién</th><th>Cuánto</th></tr>' +
        '<tr><td><b>Ana</b></td><td>10</td></tr><tr><td>Eva</td><td>9</td></tr></tbody></table>',
    );
    cursorEn(f.querySelectorAll('td')[1]!.firstChild!, 0);
    unPaso(f, () => exec('tableSort', 'asc:auto:1'));
    expect(Array.from(f.querySelectorAll('tr')).map((r) => r.textContent)).toEqual([
      'QuiénCuánto',
      'Eva9',
      'Ana10',
    ]);
    expect(f.querySelector('b')?.textContent).toBe('Ana');
  });

  test('una tabla con celdas combinadas no se ordena', () => {
    const f = montar(
      '<table><tbody><tr><td rowspan="2">b</td><td>2</td></tr><tr><td>1</td></tr></tbody></table>',
    );
    const antes = f.innerHTML;
    cursorEn(f.querySelectorAll('td')[1]!.firstChild!, 0);
    exec('tableSort', 'asc:auto:0');
    expect(f.innerHTML).toBe(antes);
  });

  test('texto en tabla y tabla en texto, ida y vuelta, con su formato', () => {
    const f = montar('<p>uno; <b>dos</b></p><p>tres;cuatro; cinco</p>');
    elegir(f.firstChild!, f.lastChild!);
    unPaso(f, () => exec('textToTable', ''));
    const filas = Array.from(f.querySelectorAll('tr')).map((r) =>
      Array.from(r.children).map((c) => c.textContent),
    );
    expect(filas).toEqual([
      ['uno', 'dos', ''],
      ['tres', 'cuatro', 'cinco'],
    ]);
    expect(f.querySelector('td b')?.textContent).toBe('dos');
    cursorEn(f.querySelector('td')!.firstChild!, 0);
    unPaso(f, () => exec('tableToText', ';'));
    expect(f.querySelector('table')).toBeNull();
    expect(
      Array.from(f.querySelectorAll('p'))
        .map((p) => p.textContent)
        .slice(0, 2),
    ).toEqual(['uno;dos;', 'tres;cuatro;cinco']);
  });

  test('la tabla con listas y fotos dentro no pierde nada al volverse texto', () => {
    const f = montar(
      '<table><caption>Pie</caption><tbody><tr><td><ul><li>a</li></ul></td><td>b<img src="data:,x" alt="foto"></td></tr>' +
        '<tr><td><p>c</p><p>d</p></td><td>e</td></tr></tbody></table>',
    );
    cursorEn(f.querySelectorAll('td')[1]!.firstChild!, 0);
    unPaso(f, () => exec('tableToText', '\t'));
    expect(Array.from(f.children).map((x) => x.textContent)).toEqual([
      'Pie',
      'a',
      'b',
      'c',
      'd',
      'e',
    ]);
    expect(f.querySelectorAll('img, ul')).toHaveLength(2);
  });

  test('el estilo de una lista y su comienzo', () => {
    const f = montar('<p>uno</p><p>dos</p>');
    elegir(f.firstChild!, f.lastChild!);
    unPaso(f, () => exec('listStyle', 'lower-alpha-par'));
    const ol = f.querySelector('ol')!;
    expect(ol.style.listStyleType).toBe('sytue-lower-alpha-par');
    expect(ol.children).toHaveLength(2);
    cursorEn(ol.children[1]!.firstChild!, 0);
    unPaso(f, () => exec('listStart', '5'));
    expect(numeroDeElemento(ol.children[1] as HTMLElement)).toBe(5);
    exec('listStart', 'continue');
    expect(numeroDeElemento(ol.children[1] as HTMLElement)).toBe(2);
  });

  test('una lista retoma la cuenta de la anterior', () => {
    const f = montar('<ol><li>a</li><li>b</li></ol><p>x</p><ol><li>c</li><li>d</li></ol>');
    const c = f.querySelectorAll('li')[2]!;
    cursorEn(c.firstChild!, 0);
    unPaso(f, () => exec('listStart', 'continue'));
    expect(numeroDeElemento(f.querySelectorAll('li')[3]!)).toBe(4);
  });

  test('Título y Subtítulo son párrafos: el índice no los cuenta y llega al nivel 6', () => {
    const f = montar('<p>Mi obra</p><h1>Uno</h1><h4>Cuatro</h4><h6>Seis</h6><p>fin</p>');
    cursorEn(f.firstChild!.firstChild!, 0);
    unPaso(f, () => exec('paragraphStyle', 'title'));
    expect((f.firstElementChild as HTMLElement).style.fontSize).toBe('28pt');
    cursorEn(f.lastChild!.firstChild!, 0);
    unPaso(f, () => exec('insertToc'));
    expect(
      Array.from(f.querySelectorAll('nav li')).map((l) => l.getAttribute('data-level')),
    ).toEqual(['1', '4', '6']);
    cursorEn(f.firstChild!.firstChild!, 0);
    exec('paragraphStyle', 'p');
    expect(f.firstElementChild!.outerHTML).toBe('<p>Mi obra</p>');
  });

  test('el índice de tablas reúne sus leyendas y deja el general en paz', () => {
    const f = montar(
      '<nav data-toc=""><p><b>x</b></p></nav>' +
        '<p data-caption="tabla" id="cap-1">Tabla 1. Gasto</p><p data-caption="figura" id="cap-2">Figura 1</p><p>y</p>',
    );
    cursorEn(f.lastChild!.firstChild!, 0);
    unPaso(f, () => exec('insertCaptionIndex', 'tabla'));
    const nav = f.querySelector('nav[data-toc="tabla"]')!;
    expect(
      Array.from(nav.querySelectorAll('a')).map((a) => [a.getAttribute('href'), a.textContent]),
    ).toEqual([['#cap-1', 'Tabla 1. Gasto']]);
    expect(f.querySelector('nav[data-toc=""]')!.textContent).toBe('x');
  });

  test('mover una sección lleva todo lo suyo y no pierde ni un título de dentro de una tabla', () => {
    const f = montar(
      '<p>antes</p><h1>A</h1><p>a</p><h2>A.1</h2><table><tbody><tr><td><h1>dentro</h1></td></tr></tbody></table>' +
        '<h1>B</h1><p>b</p><section data-footnotes=""><p>nota</p></section>',
    );
    const trozos = f.querySelectorAll('*').length;
    // El esquema cuenta también el título de la celda: A, A.1, dentro, B.
    unPaso(f, () => exec('moveSection', '3:up'));
    expect(f.textContent).toBe('antesBbAaA.1dentronota');
    expect(f.querySelectorAll('*').length).toBe(trozos);
    expect(f.lastElementChild!.matches('section[data-footnotes]')).toBe(true);
    // El de dentro de la tabla no tiene vecina con la que cambiarse: no se mueve.
    const antes = f.innerHTML;
    exec('moveSection', '3:up');
    exec('moveSection', '0:up');
    expect(f.innerHTML).toBe(antes);
  });

  test('mover secciones, los mismos casos que la nativa: tablas, columnas y lo que cierra', () => {
    for (const c of v.secciones) {
      const f = montar(c.html);
      exec('moveSection', c.orden);
      expect(f.innerHTML).toBe(c.sale);
      if (c.sale !== c.html) {
        exec('undo');
        expect(f.innerHTML).toBe(c.html);
      }
    }
  });

  test('un marcador se pone, se enlaza y al quitarlo no deja enlaces colgando', () => {
    const f = montar('<p>destino</p><p>ir <a href="#Mi_sitio">allí</a></p>');
    cursorEn(f.firstChild!.firstChild!, 0);
    unPaso(f, () => exec('insertBookmark', 'Mi sitio'));
    expect(f.firstElementChild!.id).toBe('Mi_sitio');
    unPaso(f, () => exec('removeBookmark', 'Mi_sitio'));
    expect(f.innerHTML).toBe('<p>destino</p><p>ir allí</p>');
  });

  test('el formato del número de página llega a todos los campos', () => {
    const f = montar('<div data-doc-footer=""><p>pág. <span data-page-field="">1</span></p></div>');
    unPaso(f, () => exec('pageNumberFormat', 'lower-roman 3'));
    const campo = f.querySelector('[data-page-field]')!;
    expect([campo.getAttribute('data-page-field'), campo.textContent]).toEqual([
      'lower-roman 3',
      'iii',
    ]);
  });
});

/* Las mismas órdenes, en el mismo documento, dan el mismo HTML aquí y en la app nativa
   (`TestLasOrdenesDanElDocumentoDeLaWeb`). Go, además, lo abre, lo edita y lo guarda: si la web
   cambia lo que escribe, se ve antes de que la app nativa lo abra en solo lectura. */
test('las órdenes escriben el documento que abre la app nativa', () => {
  const f = montar(v.escrito.antes);
  const de = (texto: string): Node =>
    Array.from(f.querySelectorAll('p,li,h1,h2,h5,td,th')).find((e) => e.textContent === texto)!;
  const hoja = (n: Node): Node => (n.firstChild ? hoja(n.firstChild) : n);
  for (const { en, hasta, orden, valor } of v.escrito.ordenes) {
    if (hasta) elegir(hoja(de(en)), hoja(de(hasta)));
    else cursorEn(hoja(de(en)));
    exec(orden, valor);
  }
  expect(f.innerHTML).toBe(v.escrito.despues);
  // Y el saneado con que se abre y se guarda no le quita nada.
  expect(montado(saneaHtmlDeDocumento(f.innerHTML)).innerHTML).toBe(f.innerHTML);
});

describe('las expresiones en el panel de búsqueda', () => {
  test('casan dentro de un párrafo aunque esté partido en trozos, y no lo saltan', () => {
    const f = montar('<p>el <b>01/0</b>2/2026</p><p>9</p><p>/9</p>');
    const ex = compilarExpresion('\\d+/\\d+');
    if ('error' in ex) throw new Error(ex.error);
    expect(rangosDeExpresion(f, ex, 500, false).map((h) => h.range.toString())).toEqual(['01/02']);
  });
});

describe('las fuentes de la bibliografía', () => {
  const fuentes = v.citas.fuentes;
  test('sobreviven al saneado con que se abre y se guarda un documento', () => {
    const f = montar('<p>hola</p>');
    escribirFuentes(f, { estilo: 'ieee', fuentes });
    const otra = montado(saneaHtmlDeDocumento(f.innerHTML));
    expect(leerFuentes(otra)).toEqual({ estilo: 'ieee', fuentes });
  });
  test('las del guion de antes se leen y pasan a su sitio nuevo', () => {
    const f = montar(
      `<p>hola</p><script type="application/json" data-sytue-sources="">${JSON.stringify(fuentes)}</script>`,
    );
    const era = leerFuentes(f);
    expect(era.fuentes).toHaveLength(fuentes.length);
    escribirFuentes(f, era);
    expect(f.querySelector('script')).toBeNull();
    expect(leerFuentes(f)).toEqual({ estilo: 'apa', fuentes });
  });
});
