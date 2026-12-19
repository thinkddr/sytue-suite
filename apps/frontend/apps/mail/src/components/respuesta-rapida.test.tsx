/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Pruebas de agrupación cronológica de la lista, clasificación de adjuntos y
 * respuesta rápida incrustada al pie del hilo.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { ThemeProvider, ToastProvider } from '@sytue/ui';
import type { EmailSummary } from '@sytue/api-clients';
import { extensionAdjunto, groupByThread, grupoDeFecha } from './utils.js';

if (typeof document === 'undefined') GlobalRegistrator.register();

const { MessageReader } = await import('./MessageReader.js');

const hosts: HTMLElement[] = [];
afterEach(() => {
  for (const h of hosts.splice(0)) {
    render(null, h);
    h.remove();
  }
});

test('grupoDeFecha clasifica hoy, ayer, esta semana, este mes y anteriores', () => {
  const ahora = new Date(2026, 11, 18, 15, 0, 0); // 18 dic 2026
  expect(grupoDeFecha(new Date(2026, 11, 18, 9, 0, 0).toISOString(), ahora)).toBe('today');
  expect(grupoDeFecha(new Date(2026, 11, 17, 22, 0, 0).toISOString(), ahora)).toBe('yesterday');
  expect(grupoDeFecha(new Date(2026, 11, 14, 12, 0, 0).toISOString(), ahora)).toBe('thisWeek');
  expect(grupoDeFecha(new Date(2026, 11, 2, 12, 0, 0).toISOString(), ahora)).toBe('thisMonth');
  expect(grupoDeFecha(new Date(2026, 10, 28, 12, 0, 0).toISOString(), ahora)).toBe('older');
});

test('extensionAdjunto identifica la extensión y su tono semántico', () => {
  expect(extensionAdjunto('factura-2026.pdf', 'application/pdf')).toEqual({
    ext: 'PDF',
    tone: 'danger',
  });
  expect(extensionAdjunto('presupuesto.xlsx')).toEqual({ ext: 'XLSX', tone: 'success' });
  expect(extensionAdjunto('captura.png', 'image/png')).toEqual({ ext: 'PNG', tone: 'info' });
  expect(extensionAdjunto('archivo.zip')).toEqual({ ext: 'ZIP', tone: 'warning' });
  expect(extensionAdjunto('sinextension', 'application/octet-stream')).toEqual({
    ext: 'OCTE',
    tone: 'neutral',
  });
});

test('la respuesta rápida se despliega al pulsar y envía con onQuickReply', async () => {
  const host = document.createElement('div');
  document.body.appendChild(host);
  hosts.push(host);
  const email: EmailSummary = {
    id: 'm1',
    threadId: 't1',
    subject: 'Presupuesto Q1',
    from: [{ name: 'Ana López', email: 'ana@ejemplo.eu' }],
    to: [{ name: 'Daniel', email: 'daniel@sytue.eu' }],
    cc: [],
    preview: 'Adjunto el borrador final.',
    receivedAt: '2026-12-18T10:00:00Z',
    keywords: { $seen: true },
    hasAttachment: false,
  };
  const conv = groupByThread([email])[0]!;
  const enviados: { mode: string; text: string }[] = [];
  const nada = () => {};

  act(() => {
    render(
      <ThemeProvider>
        <ToastProvider>
          <MessageReader
            locale="es"
            conversation={conv}
            onReply={nada}
            onQuickReply={async (_e, mode, replyText) => {
              enviados.push({ mode, text: replyText });
              return true;
            }}
            onCompose={nada}
            onToggleFlag={nada}
            onMarkUnread={nada}
            onArchive={null}
            onTrash={null}
            onSpam={null}
            onNotSpam={null}
            onPurge={null}
            onMove={nada}
            moveTargets={[]}
            labels={[]}
            onToggleLabel={nada}
          />
        </ToastProvider>
      </ThemeProvider>,
      host,
    );
  });

  const disparador = [...host.querySelectorAll('button')].find((b) =>
    b.textContent?.includes('Responder a Ana López'),
  );
  expect(disparador).toBeDefined();
  act(() => disparador!.click());

  const area = host.querySelector('textarea') as HTMLTextAreaElement | null;
  expect(area).not.toBeNull();
  act(() => {
    area!.value = 'Recibido, lo reviso hoy mismo.';
    area!.dispatchEvent(new Event('input', { bubbles: true }));
  });

  const enviar = [...host.querySelectorAll('button')].find(
    (b) => b.textContent?.trim() === 'Enviar',
  );
  expect(enviar).toBeDefined();
  await act(async () => {
    enviar!.click();
  });
  expect(enviados).toEqual([{ mode: 'reply', text: 'Recibido, lo reviso hoy mismo.' }]);
});
