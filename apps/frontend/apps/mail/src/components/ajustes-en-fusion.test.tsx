/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Con el correo en la bóveda, crear una etiqueta o una carpeta, borrarla, guardar una
 * regla, una plantilla o la respuesta automática escribe en ella, y una fusión de la
 * organización no lo deja hasta que acaba. Eso no es una avería: se dice como la
 * puerta (`vault.releaseMerging`, sin rojo) y lo escrito se queda donde estaba, para
 * hacerlo cuando acabe. Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, test } from 'bun:test';
import { render, type ComponentChildren } from 'preact';
import { act } from 'preact/test-utils';

if (typeof document === 'undefined') GlobalRegistrator.register();

const { ToastProvider } = await import('@sytue/ui');
const { PqVaultError } = await import('@sytue/offline/vault');
const { catalogs } = await import('@sytue/i18n');
const { LabelsModal } = await import('./LabelsModal.js');
const { FoldersModal } = await import('./FoldersModal.js');
const { PrivateMailApiContext } = await import('../client/privateMailApi.js');
const { es } = await import('../i18n/messages/es.js');
type PrivateMailApi = NonNullable<Parameters<typeof PrivateMailApiContext.Provider>[0]['value']>;

const FUSION = catalogs.es['vault.releaseMerging'] as string;

afterEach(() => {
  document.body.innerHTML = '';
});

async function asentar(): Promise<void> {
  for (let i = 0; i < 6; i++)
    await act(async () => {
      await new Promise((r) => setTimeout(r, 0));
    });
}

async function montar(api: Partial<PrivateMailApi>, hijo: ComponentChildren): Promise<void> {
  const host = document.createElement('div');
  document.body.appendChild(host);
  await act(async () =>
    render(
      <ToastProvider>
        <PrivateMailApiContext.Provider value={api as PrivateMailApi}>
          {hijo}
        </PrivateMailApiContext.Provider>
      </ToastProvider>,
      host,
    ),
  );
  await asentar();
}

function avisos(): { tono: string; texto: string }[] {
  return [...document.querySelectorAll<HTMLElement>('[data-toast]')].map((a) => ({
    tono: a.dataset.toast ?? '',
    texto: a.textContent ?? '',
  }));
}

function boton(texto: string): HTMLButtonElement | undefined {
  return [...document.querySelectorAll('button')].find((b) => b.textContent?.trim() === texto);
}

async function escribir(id: string, valor: string): Promise<void> {
  const campo = document.getElementById(id) as HTMLInputElement;
  await act(async () => {
    campo.value = valor;
    campo.dispatchEvent(new Event('input', { bubbles: true }));
  });
}

const merging = () => Promise.reject(new PqVaultError('merging'));

// VISTO EN ROJO (2026-12-14), con los `catch` anteriores: `danger` «No se pudo crear
// la etiqueta…» y `danger` «No se pudo crear la carpeta. Inténtalo otra vez.» donde
// se esperaba el aviso de la fusión.
test('crear una etiqueta o una carpeta durante una fusión no es un fallo y no se pierde', async () => {
  await montar(
    { listLabels: async () => ({ labels: [] }), createLabel: merging },
    <LabelsModal locale="es" open onClose={() => undefined} onChanged={() => undefined} />,
  );
  await escribir('lbl-name', 'Facturas');
  await act(async () => boton(es['labels.addLabel'])?.click());
  await asentar();
  expect(avisos()).toEqual([{ tono: 'info', texto: expect.stringContaining(FUSION) }]);
  expect((document.getElementById('lbl-name') as HTMLInputElement).value).toBe('Facturas');
  document.body.innerHTML = '';

  await montar(
    { createMailbox: merging },
    <FoldersModal
      locale="es"
      open
      mailboxes={[]}
      onClose={() => undefined}
      onChanged={() => undefined}
    />,
  );
  await escribir('fld-name', 'Facturas');
  await act(async () => boton(es['folderNew.create'])?.click());
  await asentar();
  expect(avisos()).toEqual([{ tono: 'info', texto: expect.stringContaining(FUSION) }]);
  expect((document.getElementById('fld-name') as HTMLInputElement).value).toBe('Facturas');
});

// Y lo contrario: no todo fallo se convierte en el aviso de la fusión.
//
// VISTO EN ROJO (2026-12-14), con `avisoDeFallo` dando siempre el aviso de la fusión:
// `["info"]` donde se esperaba `["danger"]`.
test('una avería de verdad al crear sigue siendo un fallo', async () => {
  await montar(
    {
      listLabels: async () => ({ labels: [] }),
      createLabel: () => Promise.reject(new Error('el servidor no contesta')),
    },
    <LabelsModal locale="es" open onClose={() => undefined} onChanged={() => undefined} />,
  );
  await escribir('lbl-name', 'Facturas');
  await act(async () => boton(es['labels.addLabel'])?.click());
  await asentar();
  expect(avisos().map((a) => a.tono)).toEqual(['danger']);
});
