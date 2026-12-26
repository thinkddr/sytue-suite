/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import { docsT } from '../i18n';
import { destinosEnOrden, detalleDeDestino, sitioDeLaDireccion } from './destinos';

const t = docsT('es');
const hay = [
  { id: '1', nombre: 'sección 10', pagina: 1, altura: 300 },
  { id: '2', nombre: 'Sección 2', pagina: 1, altura: 40 },
  { id: '3', nombre: 'Índice', pagina: 5 },
  { id: '4', nombre: 'roto', pagina: -1 },
];
const nombres = (busca: string, orden: 'nombre' | 'pagina') =>
  destinosEnOrden(hay, busca, orden, 'es').map((d) => d.nombre);

test('por nombre, los números como números; por página, los rotos al final', () => {
  expect(nombres('', 'nombre')).toEqual(['Índice', 'roto', 'Sección 2', 'sección 10']);
  expect(nombres('', 'pagina')).toEqual(['Sección 2', 'sección 10', 'Índice', 'roto']);
});

test('se busca sin mirar tildes ni mayúsculas', () => {
  expect(nombres(' SECCION', 'nombre')).toEqual(['Sección 2', 'sección 10']);
  expect(nombres('zz', 'nombre')).toEqual([]);
});

test('cómo se ve al llegar y quién lo usa', () => {
  const de = (mas: object) => detalleDeDestino({ id: '1', nombre: 'a', pagina: 0, ...mas }, t);
  expect(de({})).toBe('');
  expect(de({ zoom: 'ancho' })).toBe(t('pdf.zoom.width'));
  expect(de({ zoom: '150', marcadores: 2 })).toBe('150 % · Enlaces: 0 · Marcadores: 2');
  expect(de({ pagina: -1, zoom: 'pagina', enlaces: 1, apertura: true })).toBe(
    `${t('pdf.dest.noTarget')} · Enlaces: 1 · Marcadores: 0 · ${t('pdf.dest.opens')}`,
  );
});

test('la dirección dice la página o el destino', () => {
  const casos: [string, ReturnType<typeof sitioDeLaDireccion>][] = [
    ['#page=3', { pagina: 3 }],
    ['#zoom=200&page=3', { pagina: 3 }],
    ['#nameddest=cap%C3%ADtulo+1&page=3', { nombre: 'capítulo+1' }],
    ['#page=0', null],
    ['#page=1.5', null],
    ['#page=x', null],
    ['#main', null],
    ['', null],
  ];
  for (const [hash, pide] of casos) expect(sitioDeLaDireccion(hash), hash).toEqual(pide);
});
