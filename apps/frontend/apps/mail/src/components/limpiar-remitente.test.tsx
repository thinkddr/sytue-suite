/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Limpiar lo de este remitente»: solo mueve lo suyo de Recibidos, deja el último si se
 * pide, lee todas las páginas y no ofrece mover lo que no se ha podido contar.
 * Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import type { EmailSummary } from '../client/mailApi.js';

if (typeof document === 'undefined') GlobalRegistrator.register();

const { useT: textosDe } = await import('../i18n/index.js');
const { PrivateMailApiContext } = await import('../client/privateMailApi.js');
const { LimpiarRemitente } = await import('./LimpiarRemitente.js');
type PrivateMailApi = NonNullable<Parameters<typeof PrivateMailApiContext.Provider>[0]['value']>;
const t = textosDe('es');

afterEach(() => {
  render(null, document.body);
  document.body.innerHTML = '';
});

const correo = (n: number, de = 'ana@acme.eu', mailboxId = 'in'): EmailSummary =>
  ({
    id: `m${n}`,
    threadId: `h${n}`,
    mailboxId,
    subject: 'x',
    from: [{ email: de }],
    to: [],
    cc: [],
    preview: '',
    receivedAt: new Date(Date.UTC(2026, 10, 1) + n * 1000).toISOString(),
    keywords: {},
    hasAttachment: false,
  }) as EmailSummary;

const boton = (texto: string): HTMLButtonElement | undefined =>
  [...document.querySelectorAll<HTMLButtonElement>('button')].find(
    (b) => b.textContent?.trim() === texto,
  );

async function abrir(
  buscar: (q: string, position: number) => Promise<EmailSummary[]>,
): Promise<{ archivados: string[][]; tirados: string[][] }> {
  const movidos = { archivados: [] as string[][], tirados: [] as string[][] };
  const api = {
    searchEmails: async (q: string, o: { position: number }) => ({
      emails: await buscar(q, o.position),
    }),
  } as unknown as PrivateMailApi;
  await act(async () =>
    render(
      <PrivateMailApiContext.Provider value={api}>
        <LimpiarRemitente
          t={t}
          direccion="ana@acme.eu"
          entradaId="in"
          onArchivar={(ids) => movidos.archivados.push(ids)}
          onTirar={(ids) => movidos.tirados.push(ids)}
          onClose={() => undefined}
        />
      </PrivateMailApiContext.Provider>,
      document.body,
    ),
  );
  for (let i = 0; i < 8; i++)
    await act(async () => {
      await new Promise((r) => setTimeout(r, 0));
    });
  return movidos;
}

test('mueve lo suyo de Recibidos y conserva el último', async () => {
  const todos = [
    ...Array.from({ length: 50 }, (_, i) => correo(i)),
    correo(50, 'luis@otra.eu'),
    correo(51, 'ana@acme.eu', 'ar'),
    correo(52),
  ];
  const consultas: string[] = [];
  const movidos = await abrir(async (q, desde) => {
    consultas.push(q);
    return todos.slice(desde, desde + 50);
  });
  // La página llena pide la siguiente.
  expect(consultas).toEqual(['from:ana@acme.eu', 'from:ana@acme.eu']);
  expect(document.querySelector('[role="status"]')?.textContent).toContain('51');
  await act(async () => boton(t('action.archive'))!.click());
  expect(movidos.archivados[0]).toHaveLength(50);
  expect(movidos.archivados[0]).not.toContain('m52');
  expect(movidos.archivados[0]).not.toContain('m50');
  expect(movidos.archivados[0]).not.toContain('m51');
  expect(movidos.tirados).toEqual([]);
});

test('sin poder contarlos no se mueve nada, y se puede volver a intentar', async () => {
  let intentos = 0;
  await abrir(() => {
    intentos++;
    return intentos === 1 ? Promise.reject(new Error('sin red')) : Promise.resolve([correo(1)]);
  });
  expect(document.body.textContent).toContain(t('list.errorTitle'));
  expect(boton(t('action.archive'))?.disabled).toBe(true);
  await act(async () => boton(t('common.retry'))!.click());
  for (let i = 0; i < 5; i++)
    await act(async () => {
      await new Promise((r) => setTimeout(r, 0));
    });
  expect(document.querySelector('[role="status"]')?.textContent).toContain('1');
  // Uno solo, y es el que se conserva.
  expect(boton(t('action.archive'))?.disabled).toBe(true);
});
