/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Auditoría de `cierraAlElegir` en Mail: los menús de acción única se recogen al elegir
 * (y devuelven el foco), mientras que las etiquetas (casillas) y el tamaño de texto
 * (varios pasos seguidos) dejan el menú abierto. Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import type { EmailSummary } from '@sytue/api-clients';

if (typeof document === 'undefined') GlobalRegistrator.register();
process.env.BASE_URL ??= '/mail/';

const { ThemeProvider, ToastProvider } = await import('@sytue/ui');
const { I18nProvider } = await import('@sytue/i18n/preact');
const { MessageReader } = await import('./MessageReader.js');
const { PosponerMenu } = await import('./PosponerMenu.js');
const { groupByThread } = await import('./utils.js');

const fetchOriginal = globalThis.fetch;
let host: HTMLElement;

beforeEach(() => {
  globalThis.fetch = (async () =>
    Response.json({ id: null, text: 'Hola' })) as unknown as typeof fetch;
  host = document.createElement('div');
  document.body.appendChild(host);
});

afterEach(() => {
  render(null, host);
  document.body.innerHTML = '';
  globalThis.fetch = fetchOriginal;
});

const correo: EmailSummary = {
  id: 'm1',
  threadId: 'h1',
  subject: 'Resumen',
  from: [{ name: 'Ana', email: 'ana@ejemplo.eu' }],
  to: [{ email: 'yo@acme.eu' }],
  cc: [],
  preview: 'Hola',
  receivedAt: '2026-12-10T10:00:00Z',
  keywords: { $seen: true },
  hasAttachment: false,
};

function opcionDeMenu(texto: string): HTMLElement | undefined {
  return [
    ...document.querySelectorAll<HTMLElement>(
      '[role="menuitem"], [role="menuitemcheckbox"], [role="menuitemradio"]',
    ),
  ].find((el) => el.textContent?.includes(texto));
}

test('PosponerMenu se cierra al elegir una opción', async () => {
  const elegidas: Date[] = [];
  await act(async () => {
    render(
      <I18nProvider locale="es">
        <ThemeProvider>
          <PosponerMenu locale="es" onPosponer={(f) => elegidas.push(f)} />
        </ThemeProvider>
      </I18nProvider>,
      host,
    );
  });

  const disparador = host.querySelector<HTMLButtonElement>('button[aria-label="Posponer"]')!;
  await act(async () => disparador.click());
  expect(document.querySelector('[role="menu"]')).not.toBeNull();

  const primera = document.querySelector<HTMLElement>('[role="menuitem"]')!;
  await act(async () => primera.click());
  expect(elegidas).toHaveLength(1);
  expect(document.querySelector('[role="menu"]')).toBeNull();
});

test('MessageReader: «Mover a…» y acciones únicas cierran; «Etiquetar» y tamaño de texto siguen abiertos', async () => {
  const movidas: string[] = [];
  const etiquetadas: [string, boolean][] = [];
  const tamanos: number[] = [];
  const noLeidas: string[] = [];
  const nada = (): void => {};

  await act(async () => {
    render(
      <I18nProvider locale="es">
        <ThemeProvider>
          <ToastProvider>
            <MessageReader
              locale="es"
              conversation={groupByThread([correo])[0] ?? null}
              onReply={nada}
              onCompose={nada}
              onToggleFlag={nada}
              onMarkUnread={(c) => noLeidas.push(c.threadId)}
              onArchive={null}
              onTrash={null}
              onSpam={null}
              onNotSpam={null}
              onPurge={null}
              onMove={(_c, m) => movidas.push(m.id)}
              moveTargets={[{ id: 'cl', name: 'Clientes', totalEmails: 0, unreadEmails: 0 }]}
              labels={[
                { id: 'l1', name: 'Urgente', color: 'red', totalEmails: 0, unreadEmails: 0 },
              ]}
              onToggleLabel={(_c, id, v) => etiquetadas.push([id, v])}
              tamanoTexto={100}
              onTamanoTexto={(v) => tamanos.push(v)}
            />
          </ToastProvider>
        </ThemeProvider>
      </I18nProvider>,
      host,
    );
  });

  // 1. Mover a carpeta (acción única) cierra el menú al elegir.
  const btnMover = host.querySelector<HTMLButtonElement>('[data-atajo="mover"]')!;
  await act(async () => btnMover.click());
  expect(document.querySelector('[role="menu"]')).not.toBeNull();
  await act(async () => opcionDeMenu('Clientes')?.click());
  expect(movidas).toEqual(['cl']);
  expect(document.querySelector('[role="menu"]')).toBeNull();

  // 2. Etiquetar (casillas de varias marcas) mantiene el menú abierto al alternar.
  const btnEtiquetar = host.querySelector<HTMLButtonElement>('[data-atajo="etiquetar"]')!;
  await act(async () => btnEtiquetar.click());
  expect(document.querySelector('[role="menu"]')).not.toBeNull();
  await act(async () => opcionDeMenu('Urgente')?.click());
  expect(etiquetadas).toEqual([['l1', true]]);
  expect(document.querySelector('[role="menu"]')).not.toBeNull();
  // Cerramos el de etiquetas antes de probar «Más acciones».
  await act(async () => btnEtiquetar.click());
  expect(document.querySelector('[role="menu"]')).toBeNull();

  // 3. «Más acciones»: agrandar el texto mantiene el menú abierto; una acción única lo cierra.
  const btnMas = host.querySelector<HTMLButtonElement>('button[aria-label="Más acciones"]')!;
  await act(async () => btnMas.click());
  await act(async () => opcionDeMenu('Agrandar el texto')?.click());
  expect(tamanos).toEqual([115]);
  expect(document.querySelector('[role="menu"]')).not.toBeNull();

  await act(async () => opcionDeMenu('Marcar como no leído')?.click());
  expect(noLeidas).toEqual(['h1']);
  expect(document.querySelector('[role="menu"]')).toBeNull();
});
