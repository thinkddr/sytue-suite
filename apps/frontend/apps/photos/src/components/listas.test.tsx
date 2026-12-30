/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se hace con las fotos y los álbumes fuera de la galería: repetidas, papelera,
 * parecidas, compartidos, álbumes y el álbum abierto, con un servicio de mentira.
 */
import { expect, test } from 'bun:test';
import type { Album } from '../client/photosApi.js';
import { RUTA } from '../lib/ruta.js';
import { AlbumView } from './AlbumView.js';
import { Albums } from './Albums.js';
import { Cerca } from './Cerca.js';
import { Compartidos } from './Compartidos.js';
import { Duplicadas } from './Duplicadas.js';
import {
  calma,
  enPantalla,
  escribir,
  foto,
  hayMando,
  mando,
  pantallaDePrueba,
  persona,
  pulsar,
  responder,
  t,
  tecla,
  tesela,
  teselas,
} from './enPruebas.js';
import { Trash } from './Trash.js';

const { servicio, pedidos, montar } = pantallaDePrueba();
const suyo = { locale: 'es', user: persona, hubBaseUrl: '' } as const;

/** El «⋯» de una tarjeta: lleva el nombre de lo que hay en ella. */
const mandoDeMenu = (nombre: string) =>
  [...document.querySelectorAll<HTMLElement>('button[aria-haspopup="menu"]')].find((b) =>
    b.getAttribute('aria-label')?.includes(nombre),
  );

const grupos = () => [
  { items: [foto('a'), foto('b', { width: 4000, height: 3000 })] },
  { items: [foto('c', { favorite: true }), foto('d')] },
];
const conRepetidas = (falla: string[] = []) => {
  servicio.contesta = (metodo, ruta) =>
    metodo === 'DELETE' && falla.some((id) => ruta.endsWith(`/${id}`))
      ? 'falla'
      : ruta.includes('/duplicates')
        ? { groups: grupos() }
        : {};
};

test('repetidas: quedarse con las sugeridas tira las otras y se deshace entero', async () => {
  conRepetidas();
  await montar(<Duplicadas {...suyo} />);
  await pulsar(t('dup.keepAllBest'));
  expect(enPantalla()).toContain(t('dup.keepAllConfirm', { count: 2 }));
  await pulsar(t('dup.keepAllBest'));
  // La de más píxeles y la favorita se quedan.
  expect(new Set(pedidos('DELETE'))).toEqual(new Set(['/assets/a', '/assets/d']));
  await pulsar(t('gallery.undo'));
  expect(new Set(pedidos('POST'))).toEqual(new Set(['/assets/a/restore', '/assets/d/restore']));
  expect(hayMando(t('dup.keepAllBest'))).toBe(true);
});

test('repetidas: si no se pudo tirar ninguna, el grupo sigue ahí', async () => {
  conRepetidas(['a']);
  await montar(<Duplicadas {...suyo} />);
  const botones = () =>
    [...document.querySelectorAll('button')].filter((b) => b.textContent?.trim() === t('dup.keep'));
  const antes = botones().length;
  await pulsar(botones()[1]);
  expect(pedidos('DELETE')).toEqual(['/assets/a']);
  expect(botones()).toHaveLength(antes);
});

test('repetidas: un grupo descartado no vuelve al recargar, y se puede recuperar', async () => {
  conRepetidas();
  await montar(<Duplicadas {...suyo} />);
  await pulsar(t('dup.dismiss'));
  expect(localStorage.getItem('sytue.fotos.repetidas-descartadas.u1')).toBe('["c,d"]');
  await montar(<Duplicadas {...suyo} />);
  await pulsar(t('dup.showDismissed', { count: 1 }));
  await pulsar(t('dup.restoreGroup'));
  expect(localStorage.getItem('sytue.fotos.repetidas-descartadas.u1')).toBe('[]');
});

test('papelera: restaurar avisa y se deshace', async () => {
  servicio.contesta = (metodo, ruta) =>
    metodo === 'GET' && ruta.endsWith('/trash')
      ? { items: [foto('a'), foto('b')], retentionDays: 30 }
      : {};
  await montar(<Trash {...suyo} />);
  await pulsar(mandoDeMenu('a.jpg'));
  await pulsar(t('trash.restore'));
  expect(pedidos('POST')).toHaveLength(1);
  await pulsar(t('gallery.undo'));
  expect(pedidos('DELETE')).toHaveLength(1);
  // El plazo lo pone el servicio: se vuelve a pedir.
  expect(pedidos('GET').filter((r) => r === '/trash')).toHaveLength(2);
});

test('«Por aquí»: corazón, papelera con la siguiente a la vista y «Deshacer»', async () => {
  servicio.contesta = (_, ruta) =>
    ruta.includes('/nearby') ? { items: ['a', 'b', 'c'].map((x) => foto(x)) } : foto('ref');
  await montar(<Cerca {...suyo} id="ref" />);
  await pulsar(tesela('b'));
  const visor = () => document.querySelector<HTMLDialogElement>('dialog[open]');
  await tecla('f', {}, visor()!);
  expect(pedidos('PUT')).toEqual(['/assets/b/favorite']);
  await tecla('Delete', {}, visor()!);
  expect(visor()?.textContent).toContain('c.jpg');
  expect(teselas()).toEqual(['a', 'c']);
  await pulsar(t('gallery.undo'));
  expect(teselas()).toEqual(['a', 'b', 'c']);
});

test('un álbum compartido sin fotos lo dice, con la vuelta', async () => {
  servicio.contesta = (_, ruta) =>
    ruta.includes('/api/shared')
      ? { album: { id: 'al', title: 'Playa', count: 0, permission: 'read' }, items: [] }
      : {};
  await montar(<Compartidos {...suyo} album="al" />);
  expect(enPantalla()).toContain(t('album.empty'));
  expect(mando(/Compartid/).getAttribute('href')).toBe(`${RUTA}shared`);
});

const album = (id: string, title: string, count = 1) => ({ id, title, count }) as Album;

test('álbumes: fijar arriba y buscar sin tildes', async () => {
  servicio.contesta = (metodo, ruta) =>
    ruta.endsWith('/albums') && metodo === 'GET'
      ? { items: [album('1', 'Alpes'), album('2', 'Berlín'), album('3', 'Cádiz')] }
      : {};
  await montar(<Albums {...suyo} />);
  const titulos = () =>
    [...document.querySelectorAll<HTMLElement>('a[href*="album?id="]')].map((a) =>
      new URLSearchParams(a.getAttribute('href')!.split('?')[1]).get('id')!,
    );
  const antes = titulos();
  await pulsar(mandoDeMenu('Cádiz'));
  await pulsar(t('albums.pin'));
  expect(titulos()).toEqual(['3', ...antes.filter((x) => x !== '3')]);
  await escribir(
    document.querySelector<HTMLInputElement>(`input[aria-label="${t('albums.search')}"]`),
    'berlin',
  );
  expect(titulos()).toEqual(['2']);
});

test('álbumes: ordenar va en el menú, se marca el puesto y cambia la lista', async () => {
  servicio.contesta = (metodo, ruta) =>
    ruta.endsWith('/albums') && metodo === 'GET'
      ? { items: [album('1', 'Zamora', 2), album('2', 'Alpes', 9)] }
      : {};
  await montar(<Albums {...suyo} />);
  const titulos = () =>
    [...document.querySelectorAll<HTMLElement>('main a[href*="album?id="]')].map((a) =>
      new URLSearchParams(a.getAttribute('href')!.split('?')[1]).get('id')!,
    );
  await pulsar(t('gallery.options'));
  const orden = (o: 'recent' | 'title' | 'count') =>
    [...document.querySelectorAll<HTMLElement>('[role="menuitemcheckbox"]')].find(
      (x) => x.textContent === t(`albums.sort.${o}`),
    );
  expect(document.querySelector('[role="group"]')?.getAttribute('aria-label')).toBe(
    t('albums.sort.label'),
  );
  expect(orden('recent')?.getAttribute('aria-checked')).toBe('true');
  await pulsar(orden('title'));
  expect(titulos()).toEqual(['2', '1']);
  // Marcar no recoge el menú: se prueban varios órdenes mirando la lista.
  expect(orden('title')?.getAttribute('aria-checked')).toBe('true');
});

test('álbumes: el «+» pregunta el título y crea', async () => {
  servicio.contesta = (metodo, ruta) =>
    ruta.endsWith('/albums')
      ? metodo === 'POST'
        ? 'falla'
        : { items: [album('1', 'Alpes')] }
      : {};
  await montar(<Albums {...suyo} />);
  await pulsar(t('albums.new'));
  await responder('  Lisboa ', t('albums.create'));
  expect(servicio.pedidos.filter((p) => p.metodo === 'POST').map((p) => p.cuerpo)).toEqual([
    { title: 'Lisboa' },
  ]);
  // Sin servicio se puede volver a intentar.
  expect(mando(t('albums.new')).hasAttribute('disabled')).toBe(false);
});

test('el álbum: la vuelta del editor enfoca la foto; buscar y ordenar cambian el visor', async () => {
  servicio.contesta = (_, ruta) =>
    ruta.endsWith('/assets')
      ? {
          items: [
            foto('a', { name: 'mar.jpg', takenAt: '2026-01-01T00:00:00Z' }),
            foto('b', { name: 'monte.jpg', takenAt: '2026-02-01T00:00:00Z' }),
            foto('c', { name: 'mar2.jpg', takenAt: '2026-03-01T00:00:00Z' }),
          ],
        }
      : album('al1', 'Playa', 3);
  window.history.replaceState(null, '', '/album?id=al1&foto=b');
  await montar(<AlbumView {...suyo} id="al1" />);
  expect(document.activeElement).toBe(tesela('b'));
  expect(window.location.search).toBe('?id=al1');
  await escribir(
    document.querySelector<HTMLInputElement>(`input[aria-label="${t('album.search')}"]`),
    'mar',
  );
  expect(teselas().sort()).toEqual(['a', 'c']);
  await pulsar(tesela(teselas()[0]!));
  expect(document.querySelector('dialog[open]')?.textContent).toContain('1 / 2');
});

test('renombrar un álbum desde su tarjeta', async () => {
  servicio.contesta = (metodo, ruta) =>
    metodo === 'PATCH'
      ? album('1', 'Pirineos')
      : ruta.endsWith('/albums')
        ? { items: [album('1', 'Alpes')] }
        : {};
  await montar(<Albums {...suyo} />);
  await pulsar(mandoDeMenu('Alpes'));
  await pulsar(t('album.rename'));
  await responder('Pirineos', 'Guardar');
  await calma();
  expect(servicio.pedidos.find((p) => p.metodo === 'PATCH')?.cuerpo).toEqual({ title: 'Pirineos' });
  expect(enPantalla()).toContain('Pirineos');
});
