/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se teclea en una celda, en la barra de fórmulas o se pega, leído en el idioma de la
 * interfaz; y que nada de lo tecleado se pierda por el camino.
 */
import { afterEach, beforeAll, expect, test } from 'bun:test';
import { act } from 'preact/test-utils';
import { montarHoja, type Lienzo } from './lienzo-hoja';
import { dispatchSheetCommand } from '../src/editor/sheets/mando';
import { conEstructura } from '../src/editor/sheets/anclas';
import { cargarRegion } from '../src/editor/sheets/numfmt-mask';
import { escribirHtml, htmlDeEdicion, textoDeEdicion } from '../src/editor/sheets/edicion';
import { stripHtml } from '../src/editor/sheets/format';
import type { SheetData, SheetModel } from '../src/editor/types';

let l: Lienzo | null = null;
beforeAll(async () => {
  await cargarRegion();
  await import('parse5');
});
afterEach(() => {
  l?.cerrar();
  l = null;
});

const guardada = (ref: string): string | undefined => l!.guardado()?.sheets[0]!.cells[ref];
const formato = (ref: string): unknown => l!.guardado()?.sheets[0]!.formats?.[ref];

/** Teclea en una celda como quien se pone encima y escribe. */
function escribe(ref: string, texto: string): void {
  l!.pulsar(ref);
  l!.tecla(texto[0]!);
  l!.teclear(texto);
  l!.teclaEnCelda('Enter');
}

test('lo tecleado se guarda en su forma neutra, con su formato, y se lee como aquí', () => {
  l = montarHoja({ A9: '1' });
  escribe('A1', '1.234,50 €');
  expect(guardada('A1')).toBe('1234.50');
  expect(formato('A1')).toEqual({ id: 'currency', decimals: 2 });
  expect(l.texto('A1')).toBe('1.234,50\u00a0€');
  escribe('A2', '15/3/2024');
  expect(guardada('A2')).toBe('45366');
  expect(l.texto('A2')).toBe('15/3/2024');
  escribe('A3', '1,5');
  expect(guardada('A3')).toBe('1.5');
  expect(l.texto('A3')).toBe('1,5');
  escribe('A4', '=SUMA(A1;A3;0,5)');
  expect(guardada('A4')).toBe('=SUM(A1,A3,0.5)');
  expect(l.texto('A4')).toBe('1236,5');
  escribe('A5', '08001');
  expect(guardada('A5')).toBe("'08001");
  expect(l.texto('A5')).toBe('08001');
});

test('al editar se ve lo que se tecleó, en la celda y en la barra', () => {
  l = montarHoja(
    { A1: '45366', A2: '=SUM(A3,1.5)', A3: '0.075', A4: '1234.5' },
    { formats: { A1: { id: 'date' }, A3: { id: 'percent', decimals: 1 }, A4: { id: 'currency' } } },
  );
  for (const [ref, visto] of [
    ['A1', '15/3/2024'],
    ['A2', '=SUMA(A3;1,5)'],
    ['A3', '7,5%'],
    ['A4', '1234,5'],
  ] as const) {
    l.pulsar(ref);
    expect(l.barra().value).toBe(visto);
    l.tecla('F2');
    expect(l.enCurso()?.textContent).toBe(visto);
    l.teclaEnCelda('Enter');
  }
  expect(l.guardado()).toBeNull(); // entrar y salir no cambia nada
});

test('sustituir el texto de una celda conserva su negrita y su alineación', () => {
  l = montarHoja({ A1: '<div style="text-align: right;"><b>viejo</b></div>' });
  l.pulsar('A1');
  l.tecla('n');
  expect(l.enCurso()!.innerHTML).toBe('<div style="text-align: right;"><b>n</b></div>');
  l.teclaEnCelda('Enter');
  expect(guardada('A1')).toBe('<div style="text-align: right;"><b>n</b></div>');
});

test('un salto de línea del navegador es un salto, sea un <br> o un bloque', () => {
  const lee = (html: string): string => escribirHtml(html, '', undefined, 2024).html;
  expect(lee('uno<br>dos')).toBe('uno\ndos');
  expect(lee('uno<div>dos</div><div>tres</div>')).toBe('uno\ndos\ntres');
  expect(lee('uno<br>')).toBe('uno');
  expect(lee('<br>')).toBe('');
  expect(lee('uno&nbsp;dos')).toBe('uno dos');
});

test('un texto con un trozo en negrita se edita y se guarda tal cual', () => {
  const html = 'uno <b>dos</b> tres';
  expect(htmlDeEdicion(html, undefined)).toBe(html);
  expect(escribirHtml(html, html, undefined)).toEqual({ html });
  expect(textoDeEdicion(html, undefined)).toBe('uno dos tres');
});

/* ---------- La barra de fórmulas ---------- */

test('salir de la barra escribe lo que había en ella, en su celda', () => {
  l = montarHoja({ B2: '2' });
  l.pulsar('A1');
  l.enBarra('=B2*1,5');
  l.pulsar('C3'); // tras un operando, el clic no señala: sale
  expect(guardada('A1')).toBe('=B2*1.5');
  expect(l.texto('A1')).toBe('3');
  expect(guardada('C3')).toBeUndefined();
});

test('Escape en la barra no escribe nada', () => {
  l = montarHoja({ A1: 'hola' });
  l.pulsar('A1');
  l.enBarra('adiós');
  act(() => {
    l!.barra().dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
  });
  expect(l.barra().value).toBe('hola');
  l.pulsar('B1');
  expect(l.guardado()).toBeNull();
});

test('Alt+Intro en la barra abre otra línea', () => {
  l = montarHoja({});
  l.pulsar('A1');
  l.enBarra('uno');
  const tecla = (mods: KeyboardEventInit): void => {
    const ev = new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, ...mods });
    act(() => {
      l!.barra().dispatchEvent(ev);
    });
  };
  tecla({ altKey: true });
  expect(l.barra().value).toBe('uno\n');
  l.enBarra('uno\ndos');
  tecla({});
  expect(guardada('A1')).toBe('uno\ndos');
  expect(l.guardado()!.sheets[0]!.styles?.['A1']?.wrap).toBe(true);
  expect(l.guardado()!.sheets[0]!.rowHeights?.['0']).toBeGreaterThan(24);
});

/* ---------- Lo que llega de otro mientras se escribe ---------- */

test('un cambio de otra persona no se lleva lo que se está escribiendo', () => {
  l = montarHoja({ A1: '1', B1: '=A1*2' });
  l.pulsar('B1');
  l.tecla('x');
  l.teclear('a medias');
  l.recibir({ A1: '5', B1: '=A1*2' }); // B1 pasa a valer 10
  expect(l.enCurso()?.textContent).toBe('a medias');
  l.teclaEnCelda('Enter');
  expect(guardada('B1')).toBe('a medias');
  expect(guardada('A1')).toBe('5');
  l.pulsar('C1');
  l.enBarra('en la barra');
  l.recibir({ A1: '6', B1: 'a medias' });
  expect(l.barra().value).toBe('en la barra');
  l.pulsar('D1');
  expect(guardada('C1')).toBe('en la barra');
  expect(guardada('A1')).toBe('6');
});

/* ---------- Teclado dentro de la celda ---------- */

test('Alt+Intro abre otra línea dentro de la celda y la fila crece', () => {
  l = montarHoja({});
  l.pulsar('A1');
  l.tecla('u');
  l.teclaEnCelda('Enter', { altKey: true });
  expect(l.enCurso()!.textContent).toBe('u\n\n'); // la segunda solo enseña la línea vacía
  l.teclear('u\nd');
  l.teclaEnCelda('Enter');
  expect(guardada('A1')).toBe('u\nd');
  const s = l.guardado()!.sheets[0]!;
  expect(s.styles?.['A1']).toEqual({ wrap: true });
  expect(s.rowHeights).toEqual({ '0': 41 });
});

test('tras empezar tecleando, las flechas salen; con F2, mueven el cursor', () => {
  l = montarHoja({ A1: 'hola' });
  const activa = (): string | null =>
    l!.host.querySelector('[role="grid"]')!.getAttribute('aria-activedescendant');
  l.pulsar('B2');
  l.tecla('x');
  expect(l.teclaEnCelda('ArrowRight').defaultPrevented).toBe(true);
  expect(guardada('B2')).toBe('x');
  expect(activa()).toEndWith('C2');
  l.pulsar('A1');
  l.tecla('F2');
  expect(l.teclaEnCelda('ArrowLeft').defaultPrevented).toBe(false);
  expect(l.enCurso()).not.toBeNull();
  l.teclaEnCelda('F2'); // y F2 otra vez cambia de modo
  l.teclaEnCelda('ArrowRight');
  expect(activa()).toEndWith('B1');
  l.tecla('y');
  l.teclaEnCelda('Enter', { shiftKey: true }); // Mayús+Intro sube
  expect(guardada('B1')).toBe('y');
  expect(activa()).toEndWith('B1');
});

test('al teclear el nombre de una función salen primero las que se llaman así aquí', () => {
  l = montarHoja({ A1: '1' });
  l.pulsar('A5');
  l.tecla('=');
  l.teclear('=SUM');
  const lista = [...document.querySelectorAll('[role="option"]')].map((x) => x.textContent);
  expect(lista.length).toBe(8);
  expect(lista[0]).toStartWith('SUMA');
  expect(lista[1]).toStartWith('SUMA.CUADRADOS');
});

test('con las flechas se señala una referencia, y con Mayús, un rango', () => {
  l = montarHoja({ A1: '1', A2: '2', A3: '3' });
  l.pulsar('A5');
  l.tecla('=');
  l.teclear('=SUMA(');
  l.teclaEnCelda('ArrowUp');
  expect(l.enCurso()!.textContent).toBe('=SUMA(A4');
  l.teclaEnCelda('ArrowUp');
  expect(l.enCurso()!.textContent).toBe('=SUMA(A3');
  l.teclaEnCelda('ArrowUp', { shiftKey: true, ctrlKey: true });
  expect(l.enCurso()!.textContent).toBe('=SUMA(A1:A3');
  l.teclear('=SUMA(A1:A3)');
  l.teclaEnCelda('Enter');
  expect(guardada('A5')).toBe('=SUM(A1:A3)');
  expect(l.texto('A5')).toBe('6');
});

test('una tilde o un teclado que compone abren la celda sin perder la tecla', () => {
  l = montarHoja({ A1: 'viejo' });
  l.pulsar('A1');
  const ev = l.tecla('Dead');
  expect(ev.defaultPrevented).toBe(false);
  expect(l.enCurso()?.dataset['ref']).toBe('A1');
  expect(l.enCurso()?.textContent).toBe('');
});

test('se insertan tantas filas como hay elegidas, y con una columna entera, una', () => {
  l = montarHoja({ A1: 'a', A2: 'b', B4: '=A1&A2' });
  l.pulsar('A1');
  l.pulsar('A2', { shiftKey: true });
  act(() => dispatchSheetCommand('insrow', 'below'));
  expect(guardada('B6')).toBe('=A1&A2');
  act(() => dispatchSheetCommand('insrow', 'above'));
  expect(guardada('A2')).toBe('a');
  act(() => {
    l!.host
      .querySelector('[data-colhead="0"]')!
      .dispatchEvent(new MouseEvent('mousedown', { bubbles: true, cancelable: true }));
  });
  act(() => dispatchSheetCommand('insrow', 'above'));
  expect(guardada('A3')).toBe('a');
});

test('con filas o columnas enteras, Ctrl++ las inserta y Ctrl+- las elimina', () => {
  l = montarHoja({ A1: 'a', B1: 'b', A2: 'c' });
  const ctrl = { ctrlKey: true };
  l.pulsar('A1');
  expect(l.tecla('+', ctrl).defaultPrevented).toBe(false); // es el zoom del editor
  l.tecla(' ', { shiftKey: true });
  expect(l.tecla('+', ctrl).defaultPrevented).toBe(true);
  expect(guardada('A2')).toBe('a');
  l.tecla(' ', { shiftKey: true });
  l.tecla('-', ctrl);
  expect(guardada('A1')).toBe('a');
  l.tecla(' ', ctrl);
  l.tecla('+', ctrl);
  expect(guardada('C1')).toBe('b');
  l.tecla(' ', ctrl);
  l.tecla('-', ctrl);
  expect(guardada('A2')).toBe('c');
});

/* ---------- Pegar ---------- */

const manda = async (cmd: 'copy' | 'paste' | 'text2cols', valor?: string): Promise<void> => {
  await act(async () => {
    dispatchSheetCommand(cmd, valor);
    for (let i = 0; i < 20; i++) await Promise.resolve();
    await new Promise((r) => setTimeout(r, 15)); // un Blob se lee aparte
  });
};

const enPortapapeles = (texto: string, html?: string): void => {
  const tipos: Record<string, string> = { 'text/plain': texto, 'text/html': html ?? '' };
  const uno = {
    types: Object.keys(tipos),
    getType: (tipo: string) => Promise.resolve(new Blob([tipos[tipo]!])),
  };
  Object.defineProperty(navigator, 'clipboard', {
    configurable: true,
    value: {
      readText: () => Promise.resolve(texto),
      ...(html === undefined ? {} : { read: () => Promise.resolve([uno]) }),
    },
  });
};

test('lo pegado de otro programa se lee como si se tecleara', async () => {
  l = montarHoja({});
  const tsv = 'Fecha\tImporte\tNota\n15/3/2024\t1.234,50 €\t"dos\nlíneas"\n';
  enPortapapeles(tsv);
  l.pulsar('A1');
  await manda('paste');
  const s = l.guardado()!.sheets[0]!;
  expect(s.cells).toEqual({
    A1: 'Fecha',
    B1: 'Importe',
    C1: 'Nota',
    A2: '45366',
    B2: '1234.50',
    C2: 'dos\nlíneas',
  });
  expect(s.formats).toEqual({ A2: { id: 'date' }, B2: { id: 'currency', decimals: 2 } });
});

test('separar en columnas lee cada trozo', async () => {
  l = montarHoja({ A1: 'ana;1,5;007' });
  l.pulsar('A1');
  await manda('text2cols', ';');
  expect(l.guardado()!.sheets[0]!.cells).toEqual({ A1: 'ana', B1: '1.5', C1: "'007" });
});

/* ---------- Lo que traía el fichero ---------- */

test('al abrir se dice lo que el fichero traía y aquí no se guarda, y no se olvida', () => {
  l = montarHoja({});
  l.recibir({
    active: 0,
    lost: ['print', 'macros', 'otra' as 'print'],
    sheets: [{ name: 'H', cells: { A1: '1' } }],
  });
  const avisos = (): number =>
    document.body.textContent.split('las macros y los saltos de página puestos a mano').length - 1;
  const dichos = avisos();
  expect(dichos).toBeGreaterThan(0);
  l.recibir({
    active: 0,
    lost: ['macros', 'print'],
    sheets: [{ name: 'H', cells: { A1: '2' } }],
  });
  expect(avisos()).toBe(dichos);
  l.pulsar('B1');
  l.tecla('x');
  l.teclaEnCelda('Enter');
  expect(l.guardado()!.lost).toEqual(['macros', 'print']);
});

test('de un .xlsm se dice que sus macros no se ejecutan, y lo que las ata a sus hojas no se pierde', () => {
  l = montarHoja({});
  l.recibir({
    active: 0,
    macros: true,
    codeName: 'EsteLibro',
    sheets: [{ name: 'H', codeName: 'Hoja1', cells: { A1: '1' } }],
  });
  expect(document.body.textContent).toContain('Aquí no se ejecutan');
  act(() =>
    document.querySelector<HTMLButtonElement>('button[aria-label="Duplicar hoja"]')!.click(),
  );
  l.pulsar('B1');
  l.tecla('x');
  l.teclaEnCelda('Enter');
  const g = l.guardado()!;
  expect([g.macros, g.codeName, g.lost]).toEqual([true, 'EsteLibro', undefined]);
  // El código es de la hoja de la que sale la copia, no de la copia.
  expect(g.sheets.map((s) => s.codeName)).toEqual(['Hoja1', undefined]);
});

/* ---------- Lo que no se podría guardar ---------- */

/** Lo que ponen en el portapapeles tres hojas de cálculo: lo que se ve, y su tabla. */
const ORIGENES = {
  // Google Sheets: `data-sheets-value` dice el tipo (2 texto, 3 número, 4 booleano) y el valor.
  sheets: `<google-sheets-html-origin><style type="text/css"><!--td {border: 1px solid #cccccc;}--></style>
    <table xmlns="http://www.w3.org/1999/xhtml" cellspacing="0" style="font-size:10pt"><colgroup><col width="100"/></colgroup><tbody>
    <tr><td style="background-color:#1f4e78;font-weight:bold;color:#ffffff;" data-sheets-value="{&quot;1&quot;:2,&quot;2&quot;:&quot;Código&quot;}">Código</td>
    <td style="font-weight:bold;font-style:italic;text-align:center;">Importe</td></tr>
    <tr><td data-sheets-value="{&quot;1&quot;:2,&quot;2&quot;:&quot;007&quot;}">007</td>
    <td style="text-align:right;" data-sheets-value="{&quot;1&quot;:3,&quot;3&quot;:1234.5678}" data-sheets-numberformat="{&quot;1&quot;:2,&quot;2&quot;:&quot;#,##0.00&quot;,&quot;3&quot;:1}">1.234,57</td></tr>
    <tr><td data-sheets-value="{&quot;1&quot;:4,&quot;4&quot;:1}">VERDADERO</td><td data-sheets-value="{&quot;1&quot;:3,&quot;3&quot;:45366}">15/3/2024</td></tr>
    <tr><td colspan="2" rowspan="1" data-sheets-value="{&quot;1&quot;:2,&quot;2&quot;:&quot;junta&quot;}">junta</td></tr></tbody></table>`,
  // LibreOffice: `sdval` es el número (su `data-sheets-value` lo trunca), y sin él es un texto.
  libre: `<html><head><meta name="generator" content="LibreOffice 24.2.7.2 (Linux)"/></head><body>
    <table cellspacing="0" border="0"><colgroup span="2" width="64"></colgroup>
    <tr><td height="20" align="left" valign=bottom bgcolor="#1F4E78"><b><font face="Cambria" color="#FFFFFF">Código</font></b></td>
    <td align="center" valign=bottom><b><i><font face="Cambria">Importe</font></i></b></td></tr>
    <tr><td align="left"><font color="#000000">007</font></td>
    <td align="right" sdval="1234.5678" sdnum="3082;0;#.##0,00" data-sheets-value="{ &quot;1&quot;: 3, &quot;3&quot;: 1234}"><font color="#000000">1.234,57</font></td></tr>
    <tr><td align="right" sdval="1" sdnum="3082;0;BOOLEANO" data-sheets-value="{ &quot;1&quot;: 4, &quot;4&quot;: 1}">VERDADERO</td>
    <td align="right" sdval="45366" sdnum="3082;0;DD/MM/AAAA">15/3/2024</td></tr>
    <tr><td colspan=2 align="left">junta</td></tr></table></body></html>`,
  // Excel: clases con `mso-number-format`; «\@» es un texto.
  excel: `<html xmlns:x="urn:schemas-microsoft-com:office:excel"><head><style><!--table {mso-displayed-decimal-separator:"\\,";}
    td {color:black; font-size:11.0pt; font-weight:400; text-align:general; vertical-align:bottom; white-space:nowrap;}
    .xl65 {color:white; font-weight:700; background:#1F4E78; mso-pattern:black none;}
    .xl66 {font-weight:700; font-style:italic; text-align:center;}
    .xl67 {mso-number-format:"\\@";}
    .xl68 {mso-number-format:"\\#\\,\\#\\#0\\.00";}--></style></head><body><table border=0><!--StartFragment-->
    <tr height=20><td class=xl65>Código</td><td class=xl66>Importe</td></tr>
    <tr><td class=xl67>007</td><td class=xl68 align=right x:num="1234.5678">1.234,57</td></tr>
    <tr><td align=center>VERDADERO</td><td align=right>15/3/2024</td></tr>
    <tr><td colspan=2>junta</td></tr><!--EndFragment--></table></body></html>`,
};

test('de Excel vienen los cuatro subrayados', async () => {
  l = montarHoja({});
  const clases = ['', 'double', 'single-accounting', 'double-accounting'];
  const css = clases.map(
    (c, i) => `.x${i} {text-decoration:underline; text-underline-style:${c || 'single'};}`,
  );
  enPortapapeles(
    'a\nb\nc\nd\n',
    `<html xmlns:x="urn:schemas-microsoft-com:office:excel"><head><style><!--${css.join('\n')}--></style></head><body><table>${clases
      .map((_, i) => `<tr><td class=x${i}>${'abcd'[i]}</td></tr>`)
      .join('')}</table></body></html>`,
  );
  l.pulsar('A1');
  await manda('paste');
  expect(l.guardado()!.sheets[0]!.styles).toEqual({
    A1: { u: true },
    A2: { u: true, ul: 'double' },
    A3: { u: true, ul: 'singleAccounting' },
    A4: { u: true, ul: 'doubleAccounting' },
  });
});

for (const [origen, html] of Object.entries(ORIGENES)) {
  test(`lo pegado de otra hoja trae el número entero, los textos y el formato (${origen})`, async () => {
    l = montarHoja({ D1: 'fuera' }, { merges: ['A2:B2'] });
    const tsv = 'Código\tImporte\n007\t1.234,57\nVERDADERO\t15/3/2024\njunta\t\n';
    enPortapapeles(tsv, html);
    l.pulsar('A1');
    await manda('paste');
    const s = l.guardado()!.sheets[0]!;
    const cells: Record<string, string> = {
      ...s.cells,
      A3: stripHtml(s.cells['A3']!),
    };
    expect(cells).toEqual({
      A1: '<b>Código</b>',
      B1: '<div style="text-align: center;"><b><i>Importe</i></b></div>',
      A2: "'007",
      B2: '1234.5678',
      A3: 'TRUE',
      B3: '45366',
      A4: 'junta',
      D1: 'fuera',
    });
    expect(l.texto('B2')).toBe('1.234,57');
    expect(l.texto('B3')).toBe('15/3/2024');
    expect(s.styles).toEqual({ A1: { color: '#ffffff', fill: '#1f4e78' } });
    expect(s.merges).toEqual(['A4:B4']);
    // Solo los valores: el número entero, sin su aspecto.
    l.pulsar('A11');
    await manda('paste', 'values');
    const v = l.guardado()!.sheets[0]!;
    expect([v.cells['A11'], v.cells['A12'], v.cells['B12']]).toEqual([
      'Código',
      "'007",
      '1234.5678',
    ]);
    expect(v.styles).toEqual(s.styles!);
  });
}

test('de una página web solo se toma el texto, y si la tabla no casa con él también', async () => {
  l = montarHoja({}, { styles: { A1: { fill: '#ffff00' } } });
  const fila =
    '<tr><td style="color:red" onclick="x()"><img src=x onerror=x()>1</td><td>2</td></tr>';
  enPortapapeles('1\t2\n', `<table>${fila}</table>`);
  l.pulsar('A1');
  await manda('paste');
  expect(l.guardado()!.sheets[0]!.cells).toEqual({ A1: '1', B1: '2' });
  expect(l.guardado()!.sheets[0]!.styles).toEqual({ A1: { fill: '#ffff00' } });
  enPortapapeles('3\t4\n', `<table data-sheets-root="1">${fila}${fila}</table>`);
  l.pulsar('A1');
  await manda('paste');
  expect(l.guardado()!.sheets[0]!.cells).toEqual({ A1: '3', B1: '4' });
  // Casa: el HTML de la celda no entra, solo su texto y un estilo conocido.
  enPortapapeles('5\t6\n', `<table data-sheets-root="1">${fila}</table>`);
  l.pulsar('A1');
  await manda('paste');
  expect(l.guardado()!.sheets[0]!.cells).toEqual({ A1: '5', B1: '6' });
  expect(l.guardado()!.sheets[0]!.styles).toEqual({ A1: { color: '#ff0000' } });
});

test('un pegado con el que el libro ya no se podría guardar no se aplica, y se dice', async () => {
  l = montarHoja({ A1: 'a' });
  l.pulsar('B1');
  const filas = (n: number): string => Array.from({ length: n }, (_, i) => `${i}\tdato`).join('\n');
  enPortapapeles(filas(40_000));
  await manda('paste');
  expect(guardada('B1')).toBeUndefined();
  expect(document.body.textContent).toContain('El libro ocuparía más de lo que se puede guardar');
  enPortapapeles(filas(3000));
  await manda('paste');
  expect(guardada('C3000')).toBe('dato');
});

/* ---------- Validación ---------- */

test('la validación mira lo que vale lo tecleado', () => {
  l = montarHoja(
    {},
    {
      validations: [
        { range: 'A1', type: 'date', op: 'ge', a: '01/01/2024', strict: true },
        { range: 'A2', type: 'number', op: 'between', a: '1', b: '2,5', strict: true },
        { range: 'A3', values: ['1,5', 'sí'], strict: true },
      ],
    },
  );
  escribe('A1', '31/12/2023');
  expect(guardada('A1')).toBeUndefined();
  escribe('A1', '15/3/2024');
  expect(guardada('A1')).toBe('45366');
  escribe('A2', '2,6');
  expect(guardada('A2')).toBeUndefined();
  escribe('A2', '2,4');
  expect(guardada('A2')).toBe('2.4');
  escribe('A2', '=1+1');
  expect(guardada('A2')).toBe('=1+1');
  escribe('A3', '1,5');
  expect(guardada('A3')).toBe('1.5');
  escribe('A3', 'no');
  expect(guardada('A3')).toBe('1.5');
});

test('la lista que depende de otra celda da a cada una la suya', () => {
  l = montarHoja(
    { A1: 'D1:D2', A2: 'E1:E3', A3: 'nada', D1: 'pera', D2: 'uva', E1: 'col', E3: 'col' },
    { validations: [{ range: 'B1:B3', formula: '=INDIRECT($A1)', strict: true }] },
  );
  const lista = (ref: string): (string | null)[] => {
    l!.pulsar(ref);
    const boton = l!.host.querySelector<HTMLButtonElement>(`button[aria-label*="${ref}"]`);
    if (!boton) return [];
    act(() => boton.click());
    const hay = [...l!.host.querySelectorAll('[role="option"]')].map((x) => x.textContent);
    act(() => boton.click());
    return hay;
  };
  expect(lista('B1')).toEqual(['pera', 'uva']);
  expect(lista('B2')).toEqual(['col']);
  expect(lista('B3')).toEqual([]);
  escribe('B1', 'col');
  expect(guardada('B1')).toBeUndefined();
  escribe('B2', 'col');
  expect(guardada('B2')).toBe('col');
  escribe('B3', 'cualquiera'); // lo que no se puede leer no rechaza nada
  expect(guardada('B3')).toBe('cualquiera');
});

/* ---------- Filtro ---------- */

test('el filtro lee los valores como la hoja, los busca y los marca todos a la vez', () => {
  const cells: Record<string, string> = { A1: 'Día' };
  const formats: Record<string, { id: 'date' }> = {};
  for (let i = 0; i < 12; i++) {
    cells[`A${i + 2}`] = String(45366 + i * 20); // 15/3/2024…
    formats[`A${i + 2}`] = { id: 'date' };
  }
  l = montarHoja(cells, { formats, autofilter: { row: 0, c1: 0, c2: 0 } });
  act(() =>
    l!.host.querySelector<HTMLButtonElement>('[aria-label="Filtro de la columna A"]')!.click(),
  );
  const filas = (): HTMLLabelElement[] => [
    ...l!.host.querySelectorAll<HTMLLabelElement>('[role="listbox"] label'),
  ];
  const pon = (i: number): void => {
    act(() => filas()[i]!.querySelector('input')!.click());
  };
  const ocultos = (): string[] => l!.guardado()!.sheets[0]!.autofilter?.excl?.['0'] ?? [];
  expect(
    filas()
      .map((f) => f.textContent)
      .slice(0, 3),
  ).toEqual(['(Seleccionar todo)', '15/3/2024', '4/4/2024']);
  pon(0);
  expect(ocultos()).toHaveLength(12);
  pon(1);
  expect(ocultos()).not.toContain('45366');
  // Con algo buscado, «todo» es lo que sale.
  const busca = l.host.querySelector<HTMLInputElement>('input[type="search"]')!;
  act(() => {
    busca.value = '/4/';
    busca.dispatchEvent(new Event('input', { bubbles: true }));
  });
  expect(filas().map((f) => f.textContent)).toEqual([
    '(Seleccionar todo)',
    '4/4/2024',
    '24/4/2024',
  ]);
  pon(0);
  expect(ocultos()).toHaveLength(9);
});

/* ---------- Con otra persona en el libro ---------- */

const libro = (hojas: Record<string, SheetData['cells']>, active = 0): SheetModel => ({
  active,
  sheets: Object.entries(hojas).map(([name, cells]) => ({ name, id: `h:${name}`, cells })),
});
const activa = (): string | null | undefined =>
  l!.host.querySelector('[role="grid"]')!.getAttribute('aria-activedescendant');

test('lo que llega de otra persona no mueve de hoja ni de celda a quien mira', () => {
  l = montarHoja({ A1: 'uno' });
  l.recibir(libro({ Hoja1: { A1: 'uno' }, Hoja2: { A1: 'dos' } }));
  l.pulsar('C5');
  l.recibir(libro({ Hoja1: { A1: 'cambiado' }, Hoja2: { A1: 'dos' } }, 1)); // la otra mira Hoja2
  expect(l.texto('A1')).toBe('cambiado');
  expect(activa()).toEndWith('C5');
});

test('si insertan filas por encima, se sigue en la misma fila, también escribiendo', () => {
  l = montarHoja({ A1: 'uno', A2: 'dos' });
  l.pulsar('B2');
  l.tecla('x');
  l.teclear('de dos');
  const nuevas = conEstructura({ name: 'Hoja1', cells: {} }, 'fila', 0, 1);
  l.recibir({
    active: 0,
    sheets: [{ name: 'Hoja1', id: 'h:Hoja1', cells: { A2: 'uno', A3: 'dos' }, ...nuevas }],
  });
  expect(l.guardado()!.sheets[0]!.cells).toEqual({ A2: 'uno', A3: 'dos', B3: 'de dos' });
  expect(activa()).toEndWith('B3');
});

test('deshacer quita lo propio y deja lo de la otra persona, y enseña dónde', () => {
  l = montarHoja({ A1: 'uno' });
  l.recibir(libro({ Hoja1: { A1: 'uno' }, Hoja2: {} }));
  escribe('B2', 'mío');
  l.recibir(libro({ Hoja1: { A1: 'suyo', B2: 'mío' }, Hoja2: {} }));
  l.pulsar('D9');
  l.tecla('z', { ctrlKey: true });
  expect(l.guardado()!.sheets[0]!.cells).toEqual({ A1: 'suyo' });
  expect(activa()).toEndWith('B2');
  l.tecla('y', { ctrlKey: true });
  expect(l.guardado()!.sheets[0]!.cells).toEqual({ A1: 'suyo', B2: 'mío' });
});

test('cambiar de hoja no es un paso de deshacer', () => {
  l = montarHoja({});
  l.recibir(libro({ Hoja1: {}, Hoja2: {} }));
  escribe('A1', 'x');
  act(() => {
    [...l!.host.querySelectorAll('button')].find((x) => x.textContent === 'Hoja2')!.click();
  });
  expect(l.guardado()!.active).toBe(1);
  l.tecla('z', { ctrlKey: true });
  expect(l.guardado()!.sheets[0]!.cells).toEqual({});
  expect(l.guardado()!.active).toBe(0); // se enseña lo que se ha deshecho
});
