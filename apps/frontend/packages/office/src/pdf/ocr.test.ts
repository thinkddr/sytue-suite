/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import { LOCALE_NAMES, LOCALES } from '@sytue/i18n';
import {
  esLegible,
  idiomasDeDocumento,
  juntar,
  MAX_PAGINAS,
  nombreDeIdioma,
  opcionesDeIdioma,
  paginasALeer,
  paginasAReconocer,
} from './ocr.js';

const TODOS =
  'bul ces dan deu ell eng est fin fra gle hrv hun isl ita lav lit mlt nld nor pol por ron slk slv spa swe'.split(
    ' ',
  );

// Se empieza por donde está mirando quien pregunta, no por la portada.
test('lee desde la página actual hacia delante', () => {
  expect(paginasALeer(100, 40, 5)).toEqual([40, 41, 42, 43, 44]);
});

test('cerca del final completa hacia atrás sin pasarse del tope', () => {
  expect(paginasALeer(10, 9, 5)).toEqual([5, 6, 7, 8, 9, 10].slice(-5));
  expect(paginasALeer(10, 9, 5)).toHaveLength(5);
});

test('un documento corto se lee entero y una sola vez', () => {
  expect(paginasALeer(3, 2)).toEqual([1, 2, 3]);
});

test('los bordes no se salen del documento', () => {
  expect(paginasALeer(0, 1)).toEqual([]);
  expect(paginasALeer(5, 99, 3)).toEqual([3, 4, 5]);
  expect(paginasALeer(5, -4, 2)).toEqual([1, 2]);
});

test('el tope por defecto acota lo que se paga', () => {
  expect(paginasALeer(500, 1)).toHaveLength(MAX_PAGINAS);
});

// La marca de página es lo que deja al asistente citar dónde está lo que dice.
test('lo leído se junta en orden y con su página', () => {
  expect(
    juntar([
      { pagina: 3, texto: ' tres ' },
      { pagina: 1, texto: 'uno' },
    ]),
  ).toBe('[página 1]\nuno\n\n[página 3]\ntres');
});

// Una página vacía le dice al modelo que ahí no hay nada, y es falso.
test('las páginas sin texto no salen', () => {
  expect(juntar([{ pagina: 1, texto: '   ' }])).toBe('');
});

test('cuatro caracteres sueltos no son un documento legible', () => {
  expect(esLegible('a b c')).toBe(false);
  expect(esLegible('x'.repeat(40))).toBe(true);
});

// Se proponía «español + inglés» a todo el mundo, estuviera instalado o no: en griego
// salía un texto plausible y mal, y sin el español, un error.
test('los idiomas del reconocedor: primero el de quien lo usa, con su nombre', () => {
  const instalados = ['spa', 'ell', 'eng', 'osd'];
  expect(opcionesDeIdioma(instalados, 'es')).toEqual(['spa+eng', 'ell+eng', 'spa', 'ell', 'eng']);
  expect(opcionesDeIdioma(instalados, 'el')).toEqual(['ell+eng', 'spa+eng', 'ell', 'spa', 'eng']);
  expect(opcionesDeIdioma(instalados, 'en')).toEqual(['eng', 'spa', 'ell', 'spa+eng', 'ell+eng']);
  // El suyo no está instalado: se propone algo que sí.
  expect(opcionesDeIdioma(instalados, 'pl')[0]).toBe('spa+eng');
  expect(opcionesDeIdioma([], 'es')).toEqual([]);
  for (const l of LOCALES) {
    const [suyo] = opcionesDeIdioma(['xxx', ...TODOS], l);
    expect(nombreDeIdioma(suyo!)).toBe(l === 'en' ? 'English' : `${LOCALE_NAMES[l]} + English`);
  }
  expect(nombreDeIdioma('xxx')).toBe('xxx');
});

test('rehacer lo reconocido: las escritas mandan, y sin ellas las que tienen capa', () => {
  expect(paginasAReconocer(' 2-3 ', [0, 4])).toBe('2-3');
  expect(paginasAReconocer('  ', [0, 4])).toBe('1,5');
  // Nada que decir: el motor elige las que no tienen texto.
  expect(paginasAReconocer('', [])).toBe('');
});

test('un documento puede decir cualquiera de los de la suite, los cooficiales y el que ya dice', () => {
  const hay = idiomasDeDocumento('es');
  expect(hay.map((x) => x.codigo).sort()).toEqual([...LOCALES, 'ca', 'eu', 'gl'].sort());
  expect(hay.find((x) => x.codigo === 'ca')!.nombre).toBe('Català');
  const nombres = hay.map((x) => x.nombre);
  expect(nombres).toEqual([...nombres].sort((a, b) => a.localeCompare(b)));
  expect(idiomasDeDocumento('')).toEqual(hay);
  const [suyo, ...otros] = idiomasDeDocumento('es-MX');
  expect(otros).toEqual(hay);
  expect(suyo!.codigo).toBe('es-MX');
  expect(suyo!.nombre).toMatch(/^español de méxico$/i);
  expect(idiomasDeDocumento('no es un idioma')[0]!.nombre).toBe('no es un idioma');
});
