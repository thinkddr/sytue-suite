/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
 * calendar, drive y en mail»): el vacío de cada carpeta dice lo suyo. Todas decían «No
 * hay correos en {carpeta}… escribe tú el primero» con el sobre vacío y «Redactar»:
 * Recibidos vacío es estar al día, no una carpeta triste; en Spam y la Papelera
 * «Redactar» no pinta nada; y una búsqueda o un filtro sin resultados llevaban el
 * mismo sobre que una carpeta vacía.
 *
 * Vigila: Recibidos con «Estás al día», la ilustración de «hecho» y «Redactar»; Spam
 * y Papelera con su texto y sin «Redactar»; el resto como siempre; y la búsqueda y el
 * filtro con la lupa. Fyne: `TestElVacioDeCadaCarpeta`. Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { es } from '../i18n/messages/es.js';
import type { FiltroRapido } from './utils.js';

if (typeof document === 'undefined') GlobalRegistrator.register();
(globalThis as { IntersectionObserver?: unknown }).IntersectionObserver ??= class {
  observe(): void {}
  disconnect(): void {}
};

const { MessageList } = await import('./MessageList.js');

afterEach(() => {
  render(null, document.body);
  document.body.innerHTML = '';
});

function vacia(opts: { rol?: string; busqueda?: string; filtro?: FiltroRapido }) {
  const nada = (): void => {};
  act(() => {
    render(
      <MessageList
        locale="es"
        conversations={[]}
        filtro={opts.filtro ?? 'todas'}
        onFiltro={nada}
        loading={false}
        error={false}
        selectedThreadId={null}
        mailboxName="Proyectos"
        query={opts.busqueda ?? ''}
        searchMode={Boolean(opts.busqueda)}
        hasMore={false}
        loadingMore={false}
        onLoadMore={nada}
        onQueryChange={nada}
        onSelect={nada}
        onCompose={nada}
        onRetry={nada}
        onToggleFlag={nada}
        onToggleSeen={nada}
        onArchive={null}
        onTrash={null}
        onSpam={null}
        onNotSpam={null}
        rolCarpeta={opts.rol}
        labels={[]}
        selected={new Set()}
        onToggleSelect={nada}
        onToggleSelectAll={nada}
        onClearSelection={nada}
        onBatchArchive={null}
        onBatchTrash={null}
        onBatchSpam={null}
        onBatchPurge={null}
        onBatchRead={nada}
        onBatchUnread={nada}
        onBatchLabel={nada}
      />,
      document.body,
    );
  });
  const texto = document.body.textContent ?? '';
  return {
    dice: (s: string) => texto.includes(s),
    redactar: [...document.querySelectorAll('button')].some(
      (b) => b.textContent?.trim() === es['nav.compose'],
    ),
    /** El nombre del dibujo: el `aria-label` del SVG de la ilustración. */
    dibujo: document.querySelector('svg[aria-label]')?.getAttribute('aria-label') ?? null,
  };
}

test('Recibidos vacío es estar al día, con su dibujo y «Redactar»', () => {
  const v = vacia({ rol: 'inbox' });
  expect(v.dice(es['list.inboxEmptyTitle'])).toBe(true);
  expect(v.dice(es['list.inboxEmptyDescription'])).toBe(true);
  expect(v.dibujo).toBe('Todo al día');
  expect(v.redactar).toBe(true);
});

test('Spam y la Papelera dicen lo suyo y no ofrecen «Redactar»', () => {
  const spam = vacia({ rol: 'junk' });
  expect(spam.dice(es['list.junkEmptyTitle'])).toBe(true);
  expect(spam.redactar).toBe(false);
  render(null, document.body);
  const papelera = vacia({ rol: 'trash' });
  expect(papelera.dice(es['list.trashEmptyTitle'])).toBe(true);
  expect(papelera.dice(es['list.trashEmptyDescription'])).toBe(true);
  expect(papelera.redactar).toBe(false);
});

test('otra carpeta, como siempre; la búsqueda y el filtro, con la lupa', () => {
  const propia = vacia({});
  expect(propia.dice('No hay correos en Proyectos')).toBe(true);
  expect(propia.dibujo).toBe('Bandeja vacía');
  expect(propia.redactar).toBe(true);
  render(null, document.body);
  // Buscar desde Recibidos no es estar al día: es no haber encontrado nada.
  const busqueda = vacia({ rol: 'inbox', busqueda: 'factura' });
  expect(busqueda.dice(es['list.inboxEmptyTitle'])).toBe(false);
  expect(busqueda.dibujo).toBe('Sin resultados');
  render(null, document.body);
  expect(vacia({ filtro: 'noLeidas' }).dibujo).toBe('Sin resultados');
});
