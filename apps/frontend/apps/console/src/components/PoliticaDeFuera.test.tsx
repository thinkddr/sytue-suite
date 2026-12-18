/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Qué dice la política con gente de fuera cuando no se puede guardar: el nombre que no es
 * de organización, con su nombre, se lee con `codigoDeError` del cuerpo que aplana el BFF
 * (`lib/politicaDeFuera.ts`, `{ error: <código>, details: { org } }`); y el 401 sin
 * sesión, que trae el código en el sobre de httpx (D25), no se confunde con él. Contra un
 * BFF falso. Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { respuestaSinSesion } from '@sytue/auth/server';

if (typeof document === 'undefined') GlobalRegistrator.register();

const { PoliticaDeFuera } = await import('./PoliticaDeFuera.js');
const { es } = await import('../i18n/messages/es.js');

const CODIGO = 'pdf_signature_policy_org';
const original = globalThis.fetch;
let host: HTMLElement | null = null;

afterEach(() => {
  globalThis.fetch = original;
  if (host) render(null, host);
  host?.remove();
  host = null;
});

/** El BFF: el GET da la política guardada; el POST, `alGuardar()`. */
function bff(alGuardar: () => Response): void {
  globalThis.fetch = (async (_url: RequestInfo | URL, init?: RequestInit) =>
    (init?.method ?? 'GET') === 'GET'
      ? new Response(JSON.stringify({ mode: 'confianza', trusted: ['acme.eu'] }), { status: 200 })
      : alGuardar()) as unknown as typeof fetch;
}

async function esperar(): Promise<void> {
  for (let i = 0; i < 5; i++) await act(async () => await new Promise((r) => setTimeout(r, 0)));
}

async function guardar(): Promise<string> {
  host = document.createElement('div');
  document.body.appendChild(host);
  await act(async () =>
    render(
      <PoliticaDeFuera
        locale="es"
        ruta="/api/admin/external-signatures"
        nombre="firmas"
        codigoOrg={CODIGO}
        textos={{
          seccion: 'Firmas',
          ayudaModo: () => '',
          ayudaConfianza: '',
          cargaFallida: '',
        }}
      />,
      host!,
    ),
  );
  await esperar();
  const b = [...host!.querySelectorAll('button')].find(
    (x) => x.textContent?.trim() === es['externalSignatures.save'],
  );
  if (!b) throw new Error('sin botón de guardar');
  await act(async () => b.click());
  await esperar();
  return host!.querySelector('[role="alert"]')?.textContent ?? '';
}

// VISTO EN ROJO (2026-12-14): con la comparación invertida, el nombre que no es de
// organización salía como «No se pudo guardar» y sin decir cuál.
test('un nombre que no es de organización se dice con su nombre', async () => {
  bff(
    () =>
      new Response(JSON.stringify({ error: CODIGO, details: { org: 'gmail.com' } }), {
        status: 400,
      }),
  );
  expect(await guardar()).toBe(es['externalSignatures.badOrg'].replace('{org}', 'gmail.com'));
});

// VISTO EN ROJO (2026-12-14): tomando cualquier rechazo por un nombre que no es de
// organización, el 401 sin sesión decía ««» no es un nombre de organización».
test('el 401 sin sesión no se confunde con un nombre que no es de organización', async () => {
  bff(() => respuestaSinSesion());
  expect(await guardar()).toBe(es['externalSignatures.saveFailed']);
});
