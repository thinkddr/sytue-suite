/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
 * calendar, drive y en mail»): la cabecera de un mensaje dice cuánto hace que llegó.
 * Solo traía la fecha larga, «4 de diciembre de 2026, 0:14», y saber si eso era ayer o
 * anteayer era echar la cuenta. Ahora, si es de la última semana, la acompaña «(hace
 * 2 días)», como Gmail; más atrás, la fecha sola.
 *
 * Vigila la regla (con el redondeo de `formatTimeAgo`: a los 6 días y 14 horas ya no
 * cuenta) y que el lector la use en la tarjeta desplegada. Fyne:
 * `TestLaCabeceraDiceCuantoHace`. Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import type { EmailSummary } from '@sytue/api-clients';
import { fechaLargaConHace, fullDate, groupByThread } from './utils.js';

if (typeof document === 'undefined') GlobalRegistrator.register();
process.env.BASE_URL ??= '/mail/';

const { ThemeProvider } = await import('@sytue/ui');
const { MessageReader } = await import('./MessageReader.js');

globalThis.fetch = (async () =>
  new Response(JSON.stringify({ text: 'Hola', html: '' }), {
    status: 200,
    headers: { 'content-type': 'application/json' },
  })) as unknown as typeof fetch;

const HORA = 3_600_000;
const ahora = Date.parse('2026-12-06T12:00:00Z');
const hace = (ms: number): string => new Date(ahora - ms).toISOString();

afterEach(() => {
  render(null, document.body);
  document.body.innerHTML = '';
});

test('de la última semana, la fecha larga con cuánto hace; más atrás, la fecha sola', () => {
  expect(fechaLargaConHace('es', hace(3 * HORA), ahora)).toBe(
    `${fullDate('es', hace(3 * HORA))} (hace 3 h)`,
  );
  expect(fechaLargaConHace('en', hace(2 * 24 * HORA), ahora)).toBe(
    `${fullDate('en', hace(2 * 24 * HORA))} (2 days ago)`,
  );
  // 6 días y 14 horas redondean a 7: ahí `formatTimeAgo` ya no cuenta.
  expect(fechaLargaConHace('es', hace((6 * 24 + 14) * HORA), ahora)).toBe(
    fullDate('es', hace((6 * 24 + 14) * HORA)),
  );
  expect(fechaLargaConHace('es', hace(30 * 24 * HORA), ahora)).toBe(
    fullDate('es', hace(30 * 24 * HORA)),
  );
  // Un reloj adelantado no dice «dentro de 2 horas».
  expect(fechaLargaConHace('es', hace(-2 * HORA), ahora)).toBe(fullDate('es', hace(-2 * HORA)));
});

test('la tarjeta desplegada del lector lo dice', async () => {
  const correo: EmailSummary = {
    id: 'm1',
    threadId: 'h1',
    subject: 'Presupuesto',
    from: [{ name: 'Ana Martín', email: 'ana@obra.eu' }],
    to: [{ email: 'yo@ejemplo.eu' }],
    cc: [],
    preview: 'Hola',
    receivedAt: new Date(Date.now() - 2 * HORA).toISOString(),
    keywords: { $seen: true },
    hasAttachment: false,
  };
  const nada = (): void => {};
  await act(async () => {
    render(
      <ThemeProvider>
        <MessageReader
          readOnly={false}
          locale="es"
          conversation={groupByThread([correo])[0] ?? null}
          onReply={nada}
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
      </ThemeProvider>,
      document.body,
    );
  });
  const fecha = document.querySelector('time')?.textContent ?? '';
  expect(fecha).toContain('(hace 2 h)');
});
