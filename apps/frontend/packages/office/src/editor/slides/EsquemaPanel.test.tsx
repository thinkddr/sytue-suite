/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La vista de esquema con el teclado: qué hace cada tecla y dónde queda el cursor.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { docsT } from '../../i18n';
import { EditorI18nCtx } from '../context';
import type { Slide } from '../types';
import { EsquemaPanel } from './EsquemaPanel';
import { reorderSlides } from './secciones';

if (typeof document === 'undefined') GlobalRegistrator.register();

let host: HTMLElement;
let slides: Slide[];
let activa: number;
let grupos: (string | undefined)[];
let siguiente: number;

const diapo = (id: string, ...cajas: string[]): Slide =>
  ({
    id,
    boxes: cajas.map((html, k) => ({ id: `${id}-${k}`, x: 0, y: 0, w: 9, h: 9, html })),
  }) as Slide;

function pintar(soloLectura = false): void {
  act(() => {
    render(
      <EditorI18nCtx.Provider value={docsT('es')}>
        <EsquemaPanel
          slides={slides}
          activa={activa}
          soloLectura={soloLectura}
          nuevaTras={() => diapo(`n${siguiente++}`, '<h1>Título</h1>', '<p>Texto</p>')}
          onCambio={(s, i, grupo) => {
            [slides, activa] = [s, i];
            grupos.push(grupo);
            pintar();
          }}
          onIr={(i) => {
            activa = i;
          }}
          onMover={(de, a) => {
            slides = reorderSlides(slides, de, a);
          }}
        />
      </EditorI18nCtx.Provider>,
      host,
    );
  });
}

beforeEach(() => {
  slides = [
    diapo('a', '<h1>Uno</h1>', '<p>hola</p><ul><li>x</li></ul>'),
    diapo('b', '<h1>Dos</h1>', '<p>b</p>'),
  ];
  [activa, grupos, siguiente] = [0, [], 1];
  host = document.createElement('div');
  document.body.appendChild(host);
  pintar();
});
afterEach(() => {
  render(null, host);
  host.remove();
});

const campo = (caja: string): HTMLTextAreaElement => host.querySelector(`[data-caja="${caja}"]`)!;
const enfocada = (): string | undefined =>
  (document.activeElement as HTMLElement | null)?.dataset['caja'];
const valores = (): string[] => [...host.querySelectorAll('textarea')].map((x) => x.value);

/** Pulsa una tecla con el cursor en `pos` (o con la selección); true si el campo se la quedó. */
function tecla(
  caja: string,
  key: string,
  pos: number | [number, number],
  mods: KeyboardEventInit = {},
): boolean {
  const c = campo(caja);
  const e = new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true, ...mods });
  act(() => {
    c.focus();
    c.setSelectionRange(...((typeof pos === 'number' ? [pos, pos] : pos) as [number, number]));
    c.dispatchEvent(e);
  });
  return e.defaultPrevented;
}

test('se lee la presentación entera y escribir cambia solo esa caja', () => {
  expect(valores()).toEqual(['Uno', 'hola\n\tx', 'Dos', 'b']);
  const c = campo('a-1');
  act(() => {
    c.value = 'hola tú\n\tx';
    c.dispatchEvent(new Event('input', { bubbles: true }));
  });
  expect(slides[0]!.boxes[1]!.html).toBe('<p>hola tú</p><ul><li>x</li></ul>');
  // Lo que se escribe seguido en una caja se deshace de una vez.
  expect(grupos).toEqual(['esquema:a:a-1']);
});

test('Intro en el título crea otra diapositiva y el cursor va a su título', () => {
  expect(tecla('a-0', 'Enter', 3)).toBe(true);
  expect(valores()).toEqual(['Uno', 'hola\n\tx', '', '', 'Dos', 'b']);
  expect([enfocada(), activa]).toEqual(['n1-0', 1]);
});

test('Intro delante del título deja una en blanco antes, y el cursor donde estaba', () => {
  tecla('a-0', 'Enter', 0);
  expect(valores()).toEqual(['', '', 'Uno', 'hola\n\tx', 'Dos', 'b']);
  expect([enfocada(), activa, campo('a-0').selectionStart]).toEqual(['a-0', 1, 0]);
});

test('Intro en el texto sigue en el mismo nivel, y Mayús+Intro parte la línea', () => {
  tecla('a-1', 'Enter', 7);
  expect(slides[0]!.boxes[1]!.html).toBe('<p>hola</p><ul><li>x</li><li><br></li></ul>');
  tecla('b-1', 'Enter', 1, { shiftKey: true });
  expect(slides[1]!.boxes[1]!.html).toBe('<p>b<br><br></p>');
});

test('Ctrl+Intro va del título al texto, y del texto a otra diapositiva', () => {
  tecla('a-0', 'Enter', 0, { ctrlKey: true });
  expect(enfocada()).toBe('a-1');
  tecla('a-1', 'Enter', 0, { ctrlKey: true });
  expect(valores()).toEqual(['Uno', 'hola\n\tx', '', '', 'Dos', 'b']);
  expect(enfocada()).toBe('n1-0');
});

test('Tabulador baja de nivel los renglones elegidos y conserva la selección', () => {
  tecla('a-1', 'Tab', [2, 6]);
  expect(campo('a-1').value).toBe('\thola\n\t\tx');
  expect(slides[0]!.boxes[1]!.html).toBe('<ul><li>hola<ul><li>x</li></ul></li></ul>');
  expect([campo('a-1').selectionStart, campo('a-1').selectionEnd]).toEqual([3, 8]);
  // Nadie baja más de uno por debajo del de arriba.
  tecla('a-1', 'Tab', 1);
  expect(campo('a-1').value).toBe('\thola\n\t\tx');
  tecla('a-1', 'Tab', 8, { shiftKey: true });
  expect(campo('a-1').value).toBe('\thola\n\tx');
});

test('Mayús+Tabulador en un párrafo lo hace título de una diapositiva nueva', () => {
  tecla('a-1', 'Tab', 0, { shiftKey: true });
  expect(valores()).toEqual(['Uno', '', 'hola', '\tx', 'Dos', 'b']);
  expect([enfocada(), activa]).toEqual(['n1-0', 1]);
});

test('Tabulador en un título junta la diapositiva con la de delante', () => {
  tecla('b-0', 'Tab', 0);
  expect(valores()).toEqual(['Uno', 'hola\n\tx\nDos\nb']);
  expect([enfocada(), activa]).toEqual(['a-1', 0]);
});

test('Esc suelta el tabulador: el siguiente sale del campo', () => {
  tecla('a-1', 'Escape', 0);
  expect(tecla('a-1', 'Tab', 0)).toBe(false);
  expect(valores()[1]).toBe('hola\n\tx');
  // Solo el siguiente.
  expect(tecla('a-1', 'Tab', 0)).toBe(true);
});

test('Retroceso en una diapositiva vacía la quita', () => {
  tecla('a-0', 'Enter', 3);
  expect(tecla('n1-0', 'Backspace', 0)).toBe(true);
  expect(valores()).toEqual(['Uno', 'hola\n\tx', 'Dos', 'b']);
  expect(enfocada()).toBe('a-1');
  expect(tecla('b-0', 'Backspace', 0)).toBe(false);
});

test('las flechas pasan de un campo al siguiente', () => {
  tecla('a-1', 'ArrowDown', 7);
  expect(enfocada()).toBe('b-0');
  tecla('b-0', 'ArrowUp', 0);
  expect(enfocada()).toBe('a-1');
  expect(tecla('a-1', 'ArrowDown', 1)).toBe(false);
});

test('en solo lectura se lee y no se escribe', () => {
  pintar(true);
  expect(campo('a-0').readOnly).toBe(true);
  expect(tecla('a-0', 'Tab', 0)).toBe(false);
  expect(tecla('a-0', 'Enter', 0)).toBe(false);
  expect(host.textContent).not.toContain('Esc');
});

test('una caja con una tabla se lee, y se escribe en la diapositiva', () => {
  slides = [diapo('a', '<h1>Uno</h1>', '<table><tr><td>x</td><td>y</td></tr></table>')];
  pintar();
  expect(valores()).toEqual(['Uno']);
  expect(host.querySelector('li p')!.textContent).toBe('x\ny');
});
