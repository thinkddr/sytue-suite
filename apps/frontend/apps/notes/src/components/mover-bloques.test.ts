/** Subir, bajar, duplicar, quitar y soltar un bloque de primer nivel de la nota. */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, beforeAll, expect, test } from 'bun:test';
import {
  bloqueDe,
  duplicarBloque,
  enPanel,
  llevarBloque,
  moverBloque,
  quitarBloque,
  quitarColumnas,
} from './mover-bloques.js';

let registrado = false;
beforeAll(() => {
  if (typeof document === 'undefined') {
    GlobalRegistrator.register();
    registrado = true;
  }
});
afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

function campo(): HTMLElement {
  const c = document.createElement('div');
  c.innerHTML = '<h1>a</h1><p>b <b>c</b></p><ul><li>d</li></ul>';
  return c;
}

test('el bloque de primer nivel se encuentra desde lo más hondo', () => {
  const c = campo();
  expect(bloqueDe(c.querySelector('b')!.firstChild, c)?.tagName).toBe('P');
  expect(bloqueDe(c.querySelector('li')!, c)?.tagName).toBe('UL');
  expect(bloqueDe(document.body, c)).toBeNull();
});

test('subir y bajar un puesto, y en los extremos nada', () => {
  const c = campo();
  const p = c.querySelector('p')!;
  expect(moverBloque(p, -1)).toBe(true);
  expect(c.innerHTML).toBe('<p>b <b>c</b></p><h1>a</h1><ul><li>d</li></ul>');
  expect(moverBloque(p, -1)).toBe(false);
  expect(moverBloque(c.querySelector('ul')!, 1)).toBe(false);
  moverBloque(p, 1);
  moverBloque(p, 1);
  expect(c.innerHTML).toBe('<h1>a</h1><ul><li>d</li></ul><p>b <b>c</b></p>');
});

test('duplicar, quitar (dejando dónde escribir) y envolver en panel', () => {
  const c = campo();
  duplicarBloque(c.querySelector('h1')!);
  expect(c.innerHTML.startsWith('<h1>a</h1><h1>a</h1>')).toBe(true);
  // Una copia: la colección de hijos está viva y se vacía al quitar.
  for (const b of Array.from(c.children)) quitarBloque(b as HTMLElement, c);
  expect(c.innerHTML).toBe('<p><br></p>');
  enPanel(c.querySelector('p')!, 'aviso');
  expect(c.innerHTML).toBe('<div data-panel="aviso"><p><br></p></div>');
});

test('soltar un bloque delante o detrás de otro, no sobre sí mismo', () => {
  const c = campo();
  const [h1, p, ul] = [...c.children] as HTMLElement[];
  expect(llevarBloque(ul!, h1!, true)).toBe(true);
  expect(c.innerHTML).toBe('<ul><li>d</li></ul><h1>a</h1><p>b <b>c</b></p>');
  expect(llevarBloque(p!, p!, false)).toBe(false);
});

/*
 * «Quitar columnas» deja lo de cada columna en su sitio, una detrás de otra, con sus
 * paneles; las columnas vacías (un párrafo sin nada, como salen al insertarlas) no dejan
 * nada, y si todas lo son queda un párrafo vacío. Los mismos casos que
 * `TestQuitarColumnasDejaElContenidoSeguido` en Fyne (quitar_columnas_test.go).
 *
 * VISTO EN ROJO (2026-12-05): sin saltar las columnas vacías fallaron «la vacía…» y
 * «todas vacías…»; moviendo las columnas enteras en vez de lo de dentro, «dos
 * columnas», «la vacía…» y «el panel…».
 */
const VACIA = '<div data-columna=""><p><br></p></div>';
const COLUMNAS: [string, string, string][] = [
  [
    'dos columnas',
    '<p>antes</p><div data-columnas="2"><div data-columna=""><p>a</p></div><div data-columna=""><p>b</p><p>c</p></div></div>',
    '<p>antes</p><p>a</p><p>b</p><p>c</p>',
  ],
  [
    'la vacía no deja nada',
    `<div data-columnas="3"><div data-columna=""><p>a</p></div>${VACIA}<div data-columna=""><p>b</p></div></div>`,
    '<p>a</p><p>b</p>',
  ],
  ['todas vacías dejan un párrafo', `<div data-columnas="2">${VACIA}${VACIA}</div>`, '<p><br></p>'],
  [
    'el panel sigue siendo un panel',
    '<div data-columnas="2"><div data-columna=""><div data-panel="info"><p>x</p></div></div><div data-columna=""><p>y</p></div></div>',
    '<div data-panel="info"><p>x</p></div><p>y</p>',
  ],
];

for (const [nombre, html, quiero] of COLUMNAS) {
  test(`quitar columnas: ${nombre}`, () => {
    const c = document.createElement('div');
    c.innerHTML = html;
    const columnas = c.querySelector<HTMLElement>('[data-columnas]')!;
    const primero = quitarColumnas(columnas);
    expect(c.innerHTML).toBe(quiero);
    // Devuelve lo primero que queda de ellas, en el campo, para poner ahí el cursor.
    expect(primero?.parentNode).toBe(c);
    expect(primero?.previousElementSibling?.textContent ?? '').toBe(
      html.startsWith('<p>antes') ? 'antes' : '',
    );
  });
}

test('quitar columnas fuera de unas columnas no hace nada', () => {
  const c = campo();
  const antes = c.innerHTML;
  expect(quitarColumnas(c.firstElementChild as HTMLElement)).toBeNull();
  expect(c.innerHTML).toBe(antes);
});
