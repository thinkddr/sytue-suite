/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La galería entera, con su servicio de mentira: el teclado de la selección, las búsquedas
 * recientes, la barra de direcciones, los recuerdos y qué se ve al tirar o quitar una.
 */
import { expect, test } from 'bun:test';
import type { Foto } from '../client/photosApi.js';
import { RUTA } from '../lib/ruta.js';
import {
  calma,
  enPantalla,
  escribir,
  foto,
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
import { PhotosApp } from './PhotosApp.js';

const { servicio, pedidos, montar } = pantallaDePrueba();

/** Un servicio con esas fotos; el resto contesta vacío. */
function con(
  fotos: Foto[],
  mas: (metodo: string, ruta: string) => unknown = () => undefined,
): void {
  servicio.contesta = (metodo, ruta) => {
    const suyo = mas(metodo, ruta);
    if (suyo !== undefined) return suyo;
    if (ruta.includes('/timeline/years')) return { years: [] };
    if (ruta.includes('/timeline')) return { items: fotos };
    if (ruta.includes('/memories')) return { memories: [] };
    if (ruta.includes('/albums')) return { items: [] };
    return {};
  };
}
const galeria = (favoritas = false) =>
  montar(<PhotosApp locale="es" user={persona} hubBaseUrl="" soloFavoritas={favoritas} />);
const marcadas = () =>
  teselas().filter((id) => tesela(id)?.getAttribute('aria-pressed') === 'true');
// La Sytue Shell trae su propio buscador: por el rótulo.
const buscador = () =>
  document.querySelector<HTMLInputElement>(`input[aria-label="${t('gallery.search')}"]`);
const dialogo = () => document.querySelector<HTMLDialogElement>('dialog[open]');
const visor = () => dialogo()?.textContent ?? '';
const enElVisor = (key: string) => tecla(key, {}, dialogo()!);

test('Ctrl+A marca lo cargado, F les pone el corazón y se deshace', async () => {
  con([foto('a'), foto('b', { favorite: true }), foto('c')]);
  await galeria();
  const e = await tecla('a', { ctrlKey: true });
  expect(e.defaultPrevented).toBe(true);
  expect(marcadas()).toEqual(['a', 'b', 'c']);
  await tecla('f');
  // La que ya lo era no se vuelve a pedir.
  expect(pedidos('PUT')).toEqual(['/assets/a/favorite', '/assets/c/favorite']);
  servicio.pedidos = [];
  await pulsar(t('gallery.undo'));
  expect(servicio.pedidos.filter((p) => p.metodo === 'PUT').map((p) => p.cuerpo)).toEqual([
    { favorite: false },
    { favorite: false },
  ]);
});

test('con el foco en el buscador, Ctrl+A y F son del texto', async () => {
  con([foto('a')]);
  await galeria();
  const e = await tecla('a', { ctrlKey: true }, buscador()!);
  expect(e.defaultPrevented).toBe(false);
  await tecla('f', {}, buscador()!);
  expect(marcadas()).toEqual([]);
  expect(pedidos('PUT')).toEqual([]);
});

test('el mes dice cuántas fotos tiene, menos el último mientras queden páginas', async () => {
  const una = [foto('a'), foto('b'), foto('c', { takenAt: '2026-08-01T10:00:00Z' })];
  con(una, (_, ruta) =>
    ruta.includes('/timeline?') ? { items: una, nextCursor: 'mas' } : undefined,
  );
  await galeria();
  const titulos = [...document.querySelectorAll('h2')].map((h) => h.textContent ?? '');
  expect(titulos[0]).toContain(t('gallery.photoCount', { count: 2 }));
  expect(titulos[1]).not.toContain(t('gallery.photoCount', { count: 1 }));
});

test('las opciones van en un menú: el tamaño de las fotos y saltar a una fecha', async () => {
  con([foto('a')], (_, ruta) =>
    ruta.includes('/timeline/years')
      ? {
          years: [
            { year: 2026, count: 1 },
            { year: 2019, count: 4 },
          ],
        }
      : undefined,
  );
  await galeria();
  await pulsar(t('gallery.options'));
  const grande = [...document.querySelectorAll<HTMLElement>('[role="menuitemcheckbox"]')].find(
    (x) => x.textContent === t('gallery.tile_l'),
  );
  await pulsar(grande);
  expect(
    document.querySelector<HTMLElement>('ul.filas')?.style.getPropertyValue('--fila-escala'),
  ).toBe('1.6');
  await pulsar(t('gallery.jumpToDate'));
  await pulsar('2019');
  expect(servicio.pedidos.some((p) => p.ruta.includes('desde=2019'))).toBe(true);
  // Con el año puesto se sigue eligiendo: salen sus meses.
  expect(document.querySelectorAll('[role="dialog"] [role="group"] button')).toHaveLength(12);
});

test('la búsqueda entra en la barra de direcciones y sale al borrarla', async () => {
  con([foto('a')]);
  window.history.replaceState(null, '', '/?otro=1');
  await galeria();
  await escribir(buscador(), 'playa');
  await calma(300);
  expect(window.location.search).toBe('?otro=1&q=playa');
  await escribir(buscador(), '');
  expect(window.location.search).toBe('?otro=1');
});

test('recientes: se apuntan con Intro, se recorren con flechas y se borran', async () => {
  con([foto('a')]);
  await galeria();
  await escribir(buscador(), 'playa');
  await tecla('Enter', {}, buscador()!);
  await escribir(buscador(), 'monte');
  await tecla('Enter', {}, buscador()!);
  // Lo que solo se escribe no se apunta.
  await escribir(buscador(), 'x que no');
  await escribir(buscador(), '');
  const lista = () =>
    [...document.querySelectorAll('[role="option"]')].map((o) => o.textContent?.trim());
  expect(lista()).toEqual([]);
  buscador()!.dispatchEvent(new FocusEvent('focusin', { bubbles: true }));
  await calma();
  expect(lista()).toEqual(['monte', 'playa']);
  await tecla('ArrowDown', {}, buscador()!);
  await tecla('ArrowDown', {}, buscador()!);
  const activa = buscador()!.getAttribute('aria-activedescendant');
  expect(document.getElementById(activa ?? '')?.textContent).toContain('playa');
  await tecla('Enter', {}, buscador()!);
  expect(buscador()!.value).toBe('playa');
  await escribir(buscador(), '');
  await pulsar(t('gallery.clearRecent'));
  expect(lista()).toEqual([]);
});

test('«Ver en la galería» entra en su día, enfoca la foto y limpia la barra', async () => {
  const lejos = foto('z', { takenAt: '2026-08-02T10:00:00Z' });
  con([], (_, ruta) => {
    if (!ruta.includes('/timeline?')) return undefined;
    // La foto está en la segunda página de ese día.
    return ruta.includes('cursor=')
      ? { items: [lejos] }
      : { items: [foto('y', { takenAt: '2026-08-02T11:00:00Z' })], nextCursor: 'mas' };
  });
  window.history.replaceState(null, '', '/?desde=2026-08-02&foto=z');
  await galeria();
  await calma(40);
  expect(servicio.pedidos.some((p) => p.ruta.includes('2026-08-02'))).toBe(true);
  expect(window.location.search).toBe('');
  expect(document.activeElement).toBe(tesela('z'));
});

test('al cerrar el visor se vuelve a la foto que se miraba, no a la que se pulsó', async () => {
  con([foto('a'), foto('b'), foto('c')]);
  await galeria();
  await pulsar(tesela('a'));
  await enElVisor('ArrowRight');
  await enElVisor('ArrowRight');
  expect(visor()).toContain('c.jpg');
  await pulsar(t('viewer.close'));
  expect(document.activeElement).toBe(tesela('c'));
});

test('tirar desde el visor sigue por la siguiente, y «Deshacer» la devuelve a su sitio', async () => {
  con([foto('a'), foto('b'), foto('c')]);
  await galeria();
  await pulsar(tesela('b'));
  await enElVisor('Delete');
  expect(pedidos('DELETE')).toEqual(['/assets/b']);
  expect(visor()).toContain('c.jpg');
  expect(teselas()).toEqual(['a', 'c']);
  await pulsar(t('gallery.undo'));
  expect(teselas()).toEqual(['a', 'b', 'c']);
});

test('en Favoritas, quitar el corazón pasa a la siguiente y se deshace en su sitio', async () => {
  con(['a', 'b', 'c'].map((x) => foto(x, { favorite: true })));
  await galeria(true);
  await pulsar(tesela('b'));
  await enElVisor('f');
  expect(visor()).toContain('c.jpg');
  expect(teselas()).toEqual(['a', 'c']);
  await pulsar(t('gallery.undo'));
  expect(teselas()).toEqual(['a', 'b', 'c']);
});

test('Favoritas vacía manda a Fotos, no a subir', async () => {
  con([]);
  await galeria(true);
  expect(mando(t('favorites.browse')).getAttribute('href')).toBe(RUTA);
});

test('comparar admite de dos a diez', async () => {
  con(Array.from({ length: 11 }, (_, i) => foto(`f${i}`)));
  await galeria();
  const compararApagado = async () => {
    await pulsar(t('gallery.more'));
    const apagado = mando(t('gallery.compare')).hasAttribute('disabled');
    await tecla('Escape');
    return apagado;
  };
  await tecla('a', { ctrlKey: true });
  expect(await compararApagado()).toBe(true);
  await pulsar(tesela('f0'));
  expect(await compararApagado()).toBe(false);
});

test('un recuerdo se mira con las fotos de su año, y se guarda como álbum', async () => {
  const suyas = [
    foto('r1', { takenAt: '2024-12-24T10:00:00Z' }),
    foto('r2', { takenAt: '2024-12-24T11:00:00Z' }),
  ];
  con([foto('a')], (metodo, ruta) => {
    if (ruta.includes('/memories')) return { memories: [{ year: 2024, items: suyas }] };
    if (metodo === 'POST' && ruta.endsWith('/albums')) return { id: 'nuevo', title: 'Nochebuena' };
    return undefined;
  });
  await galeria();
  const recuerdo = document.querySelector<HTMLElement>('[data-recuerdos] li')!;
  await pulsar(recuerdo.querySelector<HTMLElement>('[aria-haspopup="menu"]'));
  await pulsar(t('similar.saveAlbum'));
  // El nombre propuesto es su fecha.
  expect(document.querySelector<HTMLInputElement>('#sytue-prompt')?.value).toBe(
    '24 de diciembre de 2024',
  );
  await responder('Nochebuena', t('gallery.newAlbumCreate'));
  expect(
    servicio.pedidos.find((p) => p.metodo === 'POST' && p.ruta.endsWith('/assets'))?.cuerpo,
  ).toEqual({ ids: ['r1', 'r2'] });

  await pulsar(recuerdo.querySelector('button'));
  await enElVisor('Delete');
  expect(pedidos('DELETE')).toEqual(['/assets/r1']);
  expect(visor()).toContain('r2.jpg');
  // La que se queda sola en su año, al tirarla, cierra el visor.
  await enElVisor('Delete');
  expect(dialogo()).toBeNull();
  expect(teselas()).toEqual(['a']);
  expect(enPantalla()).not.toContain(t('memories.title'));
});
