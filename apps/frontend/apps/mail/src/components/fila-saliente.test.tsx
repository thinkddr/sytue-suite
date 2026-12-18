/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
 * calendar, drive y en mail»): en Enviados, Borradores y Salida la fila dice a quién
 * va. Quien manda lo que hay ahí es siempre quien mira, y la lista era una columna
 * entera con su propio nombre y su propio avatar: no se distinguía un correo de otro
 * sin abrirlo. Ahora dice «Para: …» con todos los destinatarios (Para, CC y CCO) y
 * lleva el avatar del primero; sin destinatarios (un borrador a medias), el remitente.
 *
 * Vigila: la fila de lo que sale, la de lo que entra (sin cambios) y el borrador sin
 * destinatarios. Fyne: `TestEnLoQueSaleLaFilaDiceAQuienVa`. Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import type { EmailSummary } from '@sytue/api-clients';
import { groupByThread } from './utils.js';

if (typeof document === 'undefined') GlobalRegistrator.register();
(globalThis as { IntersectionObserver?: unknown }).IntersectionObserver ??= class {
  observe(): void {}
  disconnect(): void {}
};

const { MessageList } = await import('./MessageList.js');

const yo = { name: 'Ada Lovelace', email: 'ada@ejemplo.eu' };
const ana = { name: 'Ana Martín', email: 'ana@obra.eu' };
const luis = { email: 'luis@proveedor.es' };

function correo(id: string, extra: Partial<EmailSummary>): EmailSummary {
  return {
    id,
    threadId: `h-${id}`,
    subject: `Asunto ${id}`,
    from: [yo],
    to: [],
    cc: [],
    preview: '',
    receivedAt: '2026-11-05T10:00:00Z',
    keywords: { $seen: true },
    hasAttachment: false,
    ...extra,
  };
}

afterEach(() => {
  render(null, document.body);
  document.body.innerHTML = '';
});

function montar(emails: EmailSummary[], rolCarpeta: string): HTMLElement[] {
  const nada = (): void => {};
  act(() => {
    render(
      <MessageList
        locale="es"
        conversations={groupByThread(emails)}
        filtro="todas"
        onFiltro={nada}
        loading={false}
        error={false}
        selectedThreadId={null}
        mailboxName="Enviados"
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
        rolCarpeta={rolCarpeta}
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
  return [...document.querySelectorAll<HTMLElement>('[role="option"]')];
}

/** El nombre del avatar de la fila: el `aria-label` de las iniciales o el `alt` del logo. */
const avatar = (fila: HTMLElement): string | null => {
  const el = fila.querySelector('[role="img"], img');
  return el?.getAttribute('aria-label') ?? el?.getAttribute('alt') ?? null;
};

test('en lo que sale, «Para: …» con todos los destinatarios y el avatar del primero', () => {
  const [fila] = montar([correo('s1', { to: [ana], cc: [luis] })], 'sent');
  expect(fila).toBeDefined();
  expect(fila!.textContent).toContain('Para: Ana Martín, luis@proveedor.es');
  expect(fila!.textContent).not.toContain('Ada Lovelace');
  expect(avatar(fila!)).toBe('Ana Martín');
});

test('la CCO también cuenta: un envío solo con copia oculta no se queda sin destinatario', () => {
  const [fila] = montar([correo('s2', { bcc: [luis] })], 'outbox');
  expect(fila!.textContent).toContain('Para: luis@proveedor.es');
});

test('en lo que entra, y en un borrador sin destinatarios, el remitente', () => {
  const [entrada] = montar([correo('r1', { from: [ana], to: [yo] })], 'inbox');
  expect(entrada!.textContent).toContain('Ana Martín');
  expect(entrada!.textContent).not.toContain('Para:');

  const [borrador] = montar([correo('d1', {})], 'drafts');
  expect(borrador!.textContent).toContain('Ada Lovelace');
  expect(borrador!.textContent).not.toContain('Para:');
  expect(avatar(borrador!)).toBe('Ada Lovelace');
});
