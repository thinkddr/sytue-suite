/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Interfaz móvil estilo modernized en web: píldoras de categoría con punto de no
 * leídos, estrella interactiva y avatar squircle en filas, búsqueda desplegable y
 * barra flotante inferior («No leídos [99+]», buscar, redactar).
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import type { EmailSummary } from '@sytue/api-clients';
import { groupByThread, type Conversation, type FiltroRapido } from './utils.js';
import type { CategoriaBandeja } from './categorias.js';

if (typeof document === 'undefined') GlobalRegistrator.register();
(globalThis as { IntersectionObserver?: unknown }).IntersectionObserver ??= class {
  observe(): void {}
  disconnect(): void {}
};

const { MessageList } = await import('./MessageList.js');
const { BarraFlotanteMovil } = await import('./BarraFlotanteMovil.js');

function correo(
  id: string,
  fromName: string,
  fromEmail: string,
  subject: string,
  opts: { unread?: boolean; flagged?: boolean; attachment?: boolean; threadId?: string } = {},
): EmailSummary {
  const keywords: Record<string, boolean> = {};
  if (!opts.unread) keywords.$seen = true;
  if (opts.flagged) keywords.$flagged = true;
  return {
    id,
    threadId: opts.threadId ?? `t-${id}`,
    subject,
    from: [{ name: fromName, email: fromEmail }],
    to: [],
    cc: [],
    preview: 'Vista previa de escritorio',
    receivedAt: '2026-12-19T18:47:00Z',
    keywords,
    hasAttachment: opts.attachment ?? false,
  };
}

const conversaciones: Conversation[] = groupByThread([
  correo('gp-1', 'Google Play', 'googleplay-noreply@google.com', 'Your Google Play Order Receipt', {
    unread: true,
    attachment: true,
  }),
  correo('yt-1', 'YouTube', 'noreply@youtube.com', 'Welcome to YouTube Premium', {
    unread: true,
    threadId: 't-yt',
  }),
  correo('yt-2', 'YouTube', 'noreply@youtube.com', 'Welcome to YouTube Premium', {
    unread: false,
    threadId: 't-yt',
  }),
]);

test('MessageList móvil enseña píldoras de categoría, estrella interactiva y selección por avatar squircle', () => {
  const host = document.createElement('div');
  document.body.appendChild(host);
  const categorias: CategoriaBandeja[] = [];
  const filtros: FiltroRapido[] = [];
  const destacadas: string[] = [];
  const seleccionadas: string[] = [];
  const abiertas: string[] = [];
  const nada = (): void => {};

  act(() => {
    render(
      <MessageList
        locale="es"
        conversations={conversaciones}
        filtro="todas"
        onFiltro={(f) => filtros.push(f)}
        categoria="principal"
        onCategoria={(c) => categorias.push(c)}
        categoriaNoLeidos={{ principal: 2, social: 4, promociones: 1, boletines: 0 }}
        enBandejaEntrada
        loading={false}
        error={false}
        selectedThreadId={null}
        mailboxName="Bandeja de entrada"
        query=""
        searchMode={false}
        hasMore={false}
        loadingMore={false}
        onLoadMore={nada}
        onQueryChange={nada}
        onSelect={(c) => abiertas.push(c.threadId)}
        onCompose={nada}
        onRetry={nada}
        onToggleFlag={(c) => destacadas.push(c.threadId)}
        onToggleSeen={nada}
        onArchive={null}
        onTrash={null}
        onSpam={null}
        onNotSpam={null}
        labels={[]}
        selected={new Set()}
        onToggleSelect={(id) => seleccionadas.push(id)}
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
      host,
    );
  });

  const grupoCat = host.querySelector('[role="group"][aria-label="Categorías de la bandeja"]');
  expect(grupoCat).not.toBeNull();
  const pills = [...(grupoCat?.querySelectorAll('button') ?? [])];
  expect(pills.map((b) => b.textContent?.trim())).toEqual([
    'Principal',
    'Social',
    'Promociones',
    'Boletines',
    'Destacados',
    'Con adjuntos',
  ]);
  expect(pills[0]?.getAttribute('aria-pressed')).toBe('true');
  expect(pills[1]?.getAttribute('aria-pressed')).toBe('false');

  // Social y Promociones tienen punto de no leídos; Boletines no.
  expect(pills[1]?.querySelector('.bg-primary.rounded-full')).not.toBeNull();
  expect(pills[2]?.querySelector('.bg-primary.rounded-full')).not.toBeNull();
  expect(pills[3]?.querySelector('.bg-primary.rounded-full')).toBeNull();

  act(() => pills[1]?.click());
  expect(categorias).toEqual(['social']);

  // Estrella interactiva en la fila móvil (no abre el hilo).
  const estrella = host.querySelector<HTMLButtonElement>(
    'button.md\\:hidden[aria-label="Destacar"]',
  );
  expect(estrella).not.toBeNull();
  act(() => estrella?.click());
  expect(destacadas).toEqual(['t-gp-1']);
  expect(abiertas).toEqual([]);

  // Botón squircle del avatar (selecciona sin abrir el hilo).
  const avatarBtn = host.querySelector<HTMLButtonElement>(
    'button.md\\:hidden[aria-label*="Seleccionar conversación"]',
  );
  expect(avatarBtn).not.toBeNull();
  expect(avatarBtn?.querySelector('[data-iniciales="G"]')).not.toBeNull();
  act(() => avatarBtn?.click());
  expect(seleccionadas).toEqual(['t-gp-1']);
  expect(abiertas).toEqual([]);

  // Los separadores cronológicos (Hoy, Ayer, Esta semana…) se enseñan también en móvil.
  const separadores = [...host.querySelectorAll('.sytue-mail-date-group')];
  expect(separadores.length).toBeGreaterThan(0);
  for (const sep of separadores) {
    expect(sep.className).not.toContain('max-md:hidden');
  }

  document.body.innerHTML = '';
});

test('una categoría secundaria vacía ofrece volver a Principal', () => {
  const host = document.createElement('div');
  document.body.appendChild(host);
  const categorias: CategoriaBandeja[] = [];
  const nada = (): void => {};

  act(() => {
    render(
      <MessageList
        locale="es"
        conversations={[]}
        filtro="todas"
        onFiltro={nada}
        categoria="social"
        onCategoria={(c) => categorias.push(c)}
        enBandejaEntrada
        loading={false}
        error={false}
        selectedThreadId={null}
        mailboxName="Bandeja de entrada"
        query=""
        searchMode={false}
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
      host,
    );
  });

  expect(host.textContent).toContain('No hay correos en Social');
  const volver = [...host.querySelectorAll('button')].find(
    (b) => b.textContent?.trim() === 'Volver a Principal',
  );
  expect(volver).toBeDefined();
  act(() => volver?.click());
  expect(categorias).toEqual(['principal']);

  document.body.innerHTML = '';
});

test('BarraFlotanteMovil pinta «No leídos 99+» y dispara no leídos, buscar y redactar', () => {
  const host = document.createElement('div');
  document.body.appendChild(host);
  const eventos: string[] = [];

  act(() => {
    render(
      <BarraFlotanteMovil
        locale="es"
        unreadCount={142}
        unreadActive={false}
        onToggleUnread={() => eventos.push('unread')}
        onSearch={() => eventos.push('search')}
        onCompose={() => eventos.push('compose')}
      />,
      host,
    );
  });

  const botones = [...host.querySelectorAll('button')];
  expect(botones).toHaveLength(3);
  expect(botones[0]?.textContent).toContain('No leídos');
  expect(botones[0]?.textContent).toContain('99+');
  expect(botones[0]?.getAttribute('aria-pressed')).toBe('false');
  expect(botones[1]?.getAttribute('aria-label')).toBe('Buscar en el correo');
  expect(botones[2]?.getAttribute('aria-label')).toBe('Redactar');

  act(() => {
    botones[0]?.click();
    botones[1]?.click();
    botones[2]?.click();
  });
  expect(eventos).toEqual(['unread', 'search', 'compose']);

  document.body.innerHTML = '';
});
