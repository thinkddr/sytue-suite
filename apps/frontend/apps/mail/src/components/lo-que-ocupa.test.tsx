/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Qué ocupa más»: del que más pesa al que menos, por páginas, y tirar uno lo quita de la
 * lista y lo devuelve a su sitio si no se pudo. Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import type { Mailbox } from '../client/mailApi.js';

if (typeof document === 'undefined') GlobalRegistrator.register();

const { useT: textosDe } = await import('../i18n/index.js');
const { toEmailSummary } = await import('../client/mailPresentation.js');
const { PrivateMailApiContext } = await import('../client/privateMailApi.js');
const { LoQueOcupa } = await import('./LoQueOcupa.js');
type PrivateMailApi = NonNullable<Parameters<typeof PrivateMailApiContext.Provider>[0]['value']>;
const t = textosDe('es');

afterEach(() => {
  render(null, document.body);
  document.body.innerHTML = '';
});

/** Como lo da el servicio, y también el núcleo de la bóveda: el tamaño viene en `size`. */
const sobre = (id: string, size: number) =>
  toEmailSummary({
    id,
    thread_id: `h-${id}`,
    mailbox_id: 'in',
    subject: `Asunto ${id}`,
    from: 'ana@acme.eu',
    received_at: '2026-12-01T10:00:00Z',
    size,
  } as Parameters<typeof toEmailSummary>[0]);

const asuntos = (): string[] =>
  Array.from(document.querySelectorAll('li span.block:first-child')).map(
    (el) => el.textContent ?? '',
  );

test('ordena por tamaño leyendo todas las páginas, y tirar uno se puede deshacer', async () => {
  const todos = [
    ...Array.from({ length: 50 }, (_, i) => sobre(`p${i}`, 1000 + i)),
    sobre('enorme', 9_000_000),
    sobre('sinTamano', 0),
  ];
  let volver = (): void => undefined;
  await act(async () =>
    render(
      <PrivateMailApiContext.Provider
        value={
          {
            searchEmails: async (_q: string, o: { limit: number; position: number }) => ({
              emails: todos.slice(o.position, o.position + o.limit),
            }),
          } as unknown as PrivateMailApi
        }
      >
        <LoQueOcupa
          t={t}
          locale="es"
          open
          carpetas={[{ id: 'in', name: 'Inbox', role: 'inbox' } as Mailbox]}
          onAbrir={() => undefined}
          onTirar={(_, v) => (volver = v)}
          onClose={() => undefined}
        />
      </PrivateMailApiContext.Provider>,
      document.body,
    ),
  );
  for (let i = 0; i < 10; i++)
    await act(async () => {
      await new Promise((r) => setTimeout(r, 0));
    });
  expect(asuntos().slice(0, 3)).toEqual(['Asunto enorme', 'Asunto p49', 'Asunto p48']);
  expect(asuntos()).not.toContain('Asunto sinTamano');
  const tirar = document.querySelector<HTMLElement>(
    `[aria-label="${t('action.trash')}: Asunto enorme"]`,
  );
  await act(async () => tirar!.click());
  expect(asuntos()[0]).toBe('Asunto p49');
  await act(async () => volver());
  expect(asuntos()[0]).toBe('Asunto enorme');
});
