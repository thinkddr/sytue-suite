/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Quitar un acceso deja el editor abierto: se suele venir a quitar o dar varios.
 * Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';

if (typeof document === 'undefined') GlobalRegistrator.register();

const { SharedMailboxesModal } = await import('./SharedMailboxesModal.js');
const { useT } = await import('../i18n/index.js');
const { PrivateMailApiContext } = await import('../client/privateMailApi.js');
const { ToastProvider } = await import('@sytue/ui');
type Api = NonNullable<Parameters<typeof PrivateMailApiContext.Provider>[0]['value']>;

// VISTO EN ROJO: el primer acceso quitado devolvía a la lista de buzones.
test('al quitar un acceso se sigue en el editor, y al volver la lista se recarga', async () => {
  const t = useT('es');
  let accesos = ['ana@example.org', 'luis@example.org'];
  let listas = 0;
  let avisos = 0;
  const api = {
    listSharedMailboxes: async () => {
      listas++;
      return {
        sharedMailboxes: [
          {
            accountId: 'b1',
            address: 'obra@example.org',
            displayName: 'Obra',
            kind: 'shared',
            permission: 'manage',
          },
        ],
      };
    },
    listDelegation: async () => ({ grants: [] }),
    listGrants: async () => ({ grants: accesos.map((g) => ({ grantee: g, permission: 'read' })) }),
    revokeAccess: async (_: string, g: string) => {
      accesos = accesos.filter((x) => x !== g);
    },
  } as unknown as Api;
  const host = document.body.appendChild(document.createElement('div'));
  const pausa = () => act(async () => void (await new Promise((r) => setTimeout(r, 0))));
  const boton = (nombre: string) =>
    [...document.querySelectorAll('button')].find(
      (b) => (b.getAttribute('aria-label') ?? b.textContent) === nombre,
    );
  await act(async () =>
    render(
      <ToastProvider>
        <PrivateMailApiContext.Provider value={api}>
          <SharedMailboxesModal locale="es" open onClose={() => {}} onChanged={() => avisos++} />
        </PrivateMailApiContext.Provider>
      </ToastProvider>,
      host,
    ),
  );
  await pausa();
  await act(async () => boton(t('shared.manageAccess'))!.click());
  await pausa();
  await act(async () => boton(t('shared.revokeAccess', { person: 'ana@example.org' }))!.click());
  await pausa();
  expect(boton(t('shared.revokeAccess', { person: 'luis@example.org' }))).toBeDefined();
  expect(boton(t('shared.revokeAccess', { person: 'ana@example.org' }))).toBeUndefined();
  expect([listas, avisos]).toEqual([1, 1]);
  await act(async () => boton(t('common.back'))!.click());
  await pausa();
  expect(boton(t('shared.manageAccess'))).toBeDefined();
  expect(listas).toBe(2);
  act(() => render(null, host));
  document.body.innerHTML = '';
});
