/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El editor sobre lo que ya hay escrito: ordenar y totalizar una tabla, pegar una hoja de
 * cálculo, MAYÚSCULAS, llevar un trozo a otra nota, y el tamaño y el pie de una imagen.
 * Lo que sale es HTML del que admite el saneador del servicio.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { olvidarMedidas } from './BarraConMas.js';
import {
  boton,
  instalarEdicionDePrueba,
  montarEditor,
  seleccionar,
  tick,
  type EdicionDePrueba,
  type EditorMontado,
} from './edicion-de-prueba.js';

if (typeof document === 'undefined') GlobalRegistrator.register();

let edicion: EdicionDePrueba;
let editor: EditorMontado | null = null;
const cajaOriginal = Range.prototype.getBoundingClientRect;
beforeEach(() => {
  olvidarMedidas();
  edicion = instalarEdicionDePrueba();
  // happy-dom no maqueta: la selección mide algo para que la burbuja tenga dónde ir.
  Range.prototype.getBoundingClientRect = () =>
    ({ left: 100, top: 200, bottom: 220, right: 160, width: 60, height: 20 }) as DOMRect;
});
afterEach(() => {
  Range.prototype.getBoundingClientRect = cajaOriginal;
  editor?.desmontar();
  editor = null;
  edicion.quitar();
});

const TABLA =
  '<table><thead><tr><th>Qué</th><th>Euros</th></tr></thead><tbody>' +
  '<tr><td>pan</td><td>10</td></tr><tr><td>té</td><td>2,5</td></tr><tr><td>uva</td><td>9</td></tr>' +
  '</tbody></table>';
const filas = () =>
  [...editor!.campo.querySelectorAll('tr')].map((f) =>
    [...f.children].map((c) => c.textContent?.trim()).join('|'),
  );
const menuDeCelda = async (celda: Element) => {
  document.getSelection()!.collapse(celda, 0);
  celda.dispatchEvent(
    new MouseEvent('contextmenu', { bubbles: true, cancelable: true, clientX: 5, clientY: 5 }),
  );
  await tick();
  return document.querySelector<HTMLElement>('[role="menu"][aria-label="editor.tableTools"]')!;
};

test('ordenar por la columna del cursor compara números y deja la cabecera y los totales', async () => {
  editor = await montarEditor(TABLA);
  const celda = editor.campo.querySelector('tbody tr td:last-child')!;
  boton(await menuDeCelda(celda), 'editor.totalSum').click();
  await tick();
  expect(filas().at(-1)).toMatch(/^editor\.totalSum\|21[.,]5$/);
  boton(
    await menuDeCelda(editor.campo.querySelector('tbody tr td:last-child')!),
    'editor.sortAsc',
  ).click();
  await tick();
  expect(filas().slice(0, 4)).toEqual(['Qué|Euros', 'té|2,5', 'uva|9', 'pan|10']);
  expect(filas().at(-1)).toMatch(/21[.,]5$/);
  boton(
    await menuDeCelda(editor.campo.querySelector('tbody tr td:last-child')!),
    'editor.sortDesc',
  ).click();
  await tick();
  expect(filas().slice(0, 4)).toEqual(['Qué|Euros', 'pan|10', 'uva|9', 'té|2,5']);
  expect(editor.cambios.at(-1)).not.toContain('style=');
});

test('con celdas combinadas no se puede ordenar, y se dice por qué', async () => {
  editor = await montarEditor(TABLA.replace('<td>pan</td>', '<td rowspan="2">pan</td>'));
  const menu = await menuDeCelda(editor.campo.querySelector('tbody td')!);
  expect((boton(menu, 'editor.sortAsc') as HTMLButtonElement).disabled).toBe(true);
  expect(menu.textContent).toContain('editor.tableMerged');
});

test('pegar celdas de una hoja de cálculo pone una tabla', async () => {
  editor = await montarEditor('<p>antes</p>');
  const datos = new DataTransfer();
  datos.setData('text/plain', 'a\tb\n1\t2');
  const e = new ClipboardEvent('paste', { bubbles: true, cancelable: true });
  Object.defineProperty(e, 'clipboardData', { value: datos });
  editor.campo.dispatchEvent(e);
  await tick();
  expect(filas()).toEqual(['a|b', '1|2']);
});

async function abrirMasFormato(de: string) {
  editor!.campo.focus();
  seleccionar(editor!.campo, de);
  document.dispatchEvent(new Event('selectionchange'));
  await tick();
  const burbuja = document.querySelector<HTMLElement>(
    '[role="toolbar"][aria-label="editor.selectionTools"]',
  );
  boton(burbuja!, 'editor.moreFormatting').click();
  await tick(20);
  return document.querySelector<HTMLElement>('[role="menu"]')!;
}

test('MAYÚSCULAS cambia solo lo elegido y conserva su formato', async () => {
  editor = await montarEditor('<p>una <b>casa</b> grande</p>');
  const menu = await abrirMasFormato('casa');
  boton(menu, 'editor.caseUpper').click();
  await tick();
  expect(editor.cambios.at(-1)).toContain('una <b>CASA</b> grande');
});

for (const va of [true, false])
  test(`llevar a una nota nueva ${va ? 'deja su enlace en el sitio' : 'que no se crea deja el texto como estaba'}`, async () => {
    const pedidas: string[] = [];
    editor = await montarEditor('<p>una casa grande</p>', {
      onNotaNueva: async ({ texto }) => {
        pedidas.push(texto);
        return va ? { url: 'https://n.es/?note=9', label: 'casa' } : null;
      },
    });
    boton(await abrirMasFormato('casa'), 'editor.toNewNote').click();
    await tick(20);
    expect(pedidas).toEqual(['casa']);
    expect(editor.campo.textContent).toBe('una casa grande');
    expect(editor.campo.querySelector('a')?.getAttribute('href') ?? null).toBe(
      va ? 'https://n.es/?note=9' : null,
    );
  });

test('pulsar una imagen deja elegir su tamaño, sin el alto que la deformaría, y su pie', async () => {
  const adjunto = { id: 'f1', name: 'IMG.jpg', type: 'image/png', size: 1, dataUrl: 'data:,' };
  editor = await montarEditor(
    '<p>a<img src="adjunto:f1" alt="IMG.jpg" width="900" height="400"></p>',
    { adjuntos: [adjunto] },
  );
  editor.campo.querySelector('img')!.dispatchEvent(new MouseEvent('click', { bubbles: true }));
  await tick(20);
  const barra = document.querySelector<HTMLElement>('[role="toolbar"][aria-label="editor.image"]')!;
  boton(barra, 'editor.imageSize').click();
  await tick();
  [...document.querySelectorAll<HTMLElement>('[role="menuitemradio"]')]
    .find((x) => x.textContent === 'editor.imageMedium')!
    .click();
  await tick();
  expect(document.querySelector('[role="menu"][aria-label="editor.imageSize"]')).toBeNull();
  expect(editor.cambios.at(-1)).toContain('width="480"');
  expect(editor.cambios.at(-1)).not.toContain('height');
  const pie = barra.querySelector<HTMLInputElement>('input')!;
  // El nombre del fichero no es un pie: el campo sale vacío.
  expect(pie.value).toBe('');
  pie.value = 'El salón';
  pie.dispatchEvent(new Event('change', { bubbles: true }));
  await tick();
  expect(editor.cambios.at(-1)).toContain('alt="El salón"');
});
