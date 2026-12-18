/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Guardar en Drive» con el Drive en la bóveda, durante una fusión de la organización:
 * la bóveda no admite escrituras hasta que acaba. No es un fallo del documento (sigue
 * guardado en el servicio): se dice con el texto común de la puerta, en tono de aviso,
 * no con «No se pudo guardar en Drive». Aquí se monta `useDocument` de verdad, con el
 * servicio simulado por `fetch` y el guardado en la bóveda rechazado por la valla.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, mock, test } from 'bun:test';
import { render } from 'preact';
import { useLayoutEffect } from 'preact/hooks';
import { ToastProvider } from '@sytue/ui';
import { PqVaultError } from '@sytue/offline/vault';
import { catalogs } from '@sytue/i18n';
import { EditorI18nCtx } from '../context';
import { docsT } from '../../i18n';
import type { UseDocumentResult } from './useDocument';

if (typeof document === 'undefined') GlobalRegistrator.register();

/**
 * El guardado en la bóveda, rechazado por la valla solo mientras corre esta prueba. El
 * mock de un módulo vale para todo el proceso de `bun test`: fuera de ella delega en el
 * de verdad, que es lo que prueba driveCifrado.test.ts.
 */
const real = await import('./driveCifrado');
// La función de verdad se guarda ANTES de simular el módulo: `mock.module` cambia también
// lo ya importado, y `real.guardarDocumentoEnBoveda` pasaría a ser la simulada.
const guardarDeVerdad = real.guardarDocumentoEnBoveda;
let enFusion = false;
mock.module('./driveCifrado', () => ({
  ...real,
  guardarDocumentoEnBoveda: (...args: Parameters<typeof guardarDeVerdad>) =>
    enFusion ? Promise.reject(new PqVaultError('merging')) : guardarDeVerdad(...args),
}));
const { useDocument } = await import('./useDocument');

const FUSION = catalogs.es['vault.releaseMerging'] as string;
const fetchOriginal = globalThis.fetch;
afterEach(() => {
  render(null, document.body);
  globalThis.fetch = fetchOriginal;
  enFusion = false;
});

async function hasta(cond: () => boolean, que: string): Promise<void> {
  for (let i = 0; i < 200; i++) {
    if (cond()) return;
    await new Promise((r) => setTimeout(r, 5));
  }
  throw new Error(`no ha pasado: ${que}`);
}

const avisos = (): { tono: string; texto: string }[] =>
  [...document.querySelectorAll<HTMLElement>('[data-toast]')].map((a) => ({
    tono: a.dataset.toast ?? '',
    texto: a.textContent ?? '',
  }));

// VISTO EN ROJO (2026-12-14), con la rama `'fusion'` de `guardarCifrado` quitada: el
// aviso `warning` «Tu Drive está cifrado de extremo a extremo / No se ha podido guardar
// en él desde aquí. Descarga el documento y súbelo desde Sytue Drive.», falso: basta
// con esperar a que acabe la fusión.
test('guardar en el Drive de la bóveda durante una fusión se dice como la puerta', async () => {
  enFusion = true;
  globalThis.fetch = ((input: RequestInfo | URL): Promise<Response> => {
    const url = String(input);
    if (url.startsWith('/api/documents?'))
      return Promise.resolve(
        Response.json({
          document: {
            id: 'd1',
            kind: 'document',
            title: 'Acta',
            source_ref: 'vault:0b6f3f1e-5d1c-4c8a-9a51-2f7f3a0e8c11',
          },
          role: 'owner',
        }),
      );
    if (url.startsWith('/api/state?'))
      return Promise.resolve(
        Response.json({ seq: 1, state: { lamport: 1, registers: {}, elements: null } }),
      );
    if (url.startsWith('/api/collab?')) return Promise.resolve(new Response('', { status: 404 }));
    return Promise.resolve(Response.json({}));
  }) as typeof fetch;

  const sonda: { actual: UseDocumentResult | null } = { actual: null };
  function Sonda(): null {
    const resultado = useDocument('d1', 'u1');
    useLayoutEffect(() => {
      sonda.actual = resultado;
    });
    return null;
  }
  render(
    <EditorI18nCtx.Provider value={docsT('es')}>
      <ToastProvider>
        <Sonda />
      </ToastProvider>
    </EditorI18nCtx.Provider>,
    document.body,
  );
  await hasta(() => sonda.actual?.status === 'ready', 'el documento se abre');
  await sonda.actual!.saveToDrive();
  await hasta(() => avisos().length > 0, 'un aviso');
  expect(avisos()).toEqual([{ tono: 'info', texto: expect.stringContaining(FUSION) }]);
});
