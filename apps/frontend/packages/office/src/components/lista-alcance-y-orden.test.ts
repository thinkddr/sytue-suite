/*
 * «MÍOS / COMPARTIDOS CONMIGO» Y ORDEN POR TÍTULO EN LA PORTADA.
 *
 * Los resuelve el servicio (`?scope=`, `?sort=title`): con paginación keyset, filtrar
 * u ordenar la página traída mentiría en cuanto hubiera dos. La primera página y las
 * siguientes salen de la misma función, o la segunda seguiría otro orden. Sin red, la
 * caché local aplica el mismo alcance y el mismo orden.
 */
import { expect, test } from 'bun:test';
import type { DocumentMeta } from '@sytue/api-clients';
import { altoEsqueleto, parametrosLista, sinNadaQueFiltrar, vistaSinRed } from './DocList.js';

const base = { q: '', starred: false, scope: '' as const, sort: 'updated' as const };

test('la consulta lleva el alcance y el orden, también con cursor', () => {
  const p = parametrosLista({ ...base, scope: 'shared', sort: 'title' }, 'document', 't~QQ~x');
  expect(p.get('scope')).toBe('shared');
  expect(p.get('sort')).toBe('title');
  expect(p.get('cursor')).toBe('t~QQ~x');
  expect(p.get('kind')).toBe('document');
});

test('sin filtros, la consulta es la de siempre', () => {
  const p = parametrosLista(base, '');
  expect(p.has('scope')).toBe(false);
  expect(p.has('sort')).toBe(false);
});

const doc = (id: string, title: string, ownerId: string): DocumentMeta => ({
  id,
  title,
  ownerId,
  kind: 'document',
  createdAt: '',
  updatedAt: '',
  version: 0,
  starred: false,
});

test('sin red, «Míos» y «Compartidos conmigo» se separan por dueño y el título ordena sin acentos', () => {
  const docs = [doc('1', 'Diario', 'yo'), doc('2', 'balance', 'otra'), doc('3', 'Álbum', 'yo')];
  expect(vistaSinRed(docs, 'yo', 'mine', 'updated').map((d) => d.id)).toEqual(['1', '3']);
  expect(vistaSinRed(docs, 'yo', 'shared', 'updated').map((d) => d.id)).toEqual(['2']);
  expect(vistaSinRed(docs, 'yo', '', 'title').map((d) => d.title)).toEqual([
    'Álbum',
    'balance',
    'Diario',
  ]);
});

// La biblioteca vacía de verdad no pinta filtros: no hay nada que filtrar. Con un filtro
// puesto o a medio escribir sí, que es con lo que se sale del vacío; y mientras carga o
// tras un fallo también, porque aún no se sabe que esté vacía.
test('los filtros de «Recientes» solo se quitan con la biblioteca vacía y sin filtro', () => {
  const vacia = { docs: [], error: false, q: '', escrito: '', scope: '' as const, starred: false };
  expect(sinNadaQueFiltrar(vacia)).toBe(true);
  expect(sinNadaQueFiltrar({ ...vacia, docs: null })).toBe(false);
  expect(sinNadaQueFiltrar({ ...vacia, docs: [doc('1', 'Acta', 'yo')] })).toBe(false);
  expect(sinNadaQueFiltrar({ ...vacia, error: true })).toBe(false);
  expect(sinNadaQueFiltrar({ ...vacia, q: 'acta' })).toBe(false);
  expect(sinNadaQueFiltrar({ ...vacia, escrito: 'ac' })).toBe(false);
  expect(sinNadaQueFiltrar({ ...vacia, scope: 'mine' })).toBe(false);
  expect(sinNadaQueFiltrar({ ...vacia, starred: true })).toBe(false);
});

// La tesela de carga mide lo que la que llega (medido en Chromium: 186 en fila a 1280,
// 164 en la columna única a 360), para que la rejilla no salte al cargar.
test('el esqueleto mide lo que la tesela: 186 en fila y 164 en la columna única', () => {
  expect(altoEsqueleto(6)).toBe('186px');
  expect(altoEsqueleto(2)).toBe('186px');
  expect(altoEsqueleto(1)).toBe('164px');
});
