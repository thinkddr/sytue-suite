/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Qué hace `ConnectionsPanel` ante los dos fallos que antes salían igual («No se pudo
 * guardar»): el 503 `operator_token_invalid` / `operator_token_missing` del BFF de
 * conexiones (token de operador mal desplegado o ausente en Sytue Integrations: es una
 * avería del despliegue, no una sesión caída) y el 401 sin sesión (vuelve a entrar en
 * otra pestaña para no perder el `client_id` y el secreto ya pegados). Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { respuestaSinSesion } from '@sytue/auth/server';
import { catalogs } from '@sytue/i18n';

if (typeof document === 'undefined') GlobalRegistrator.register();

const { default: ConnectionsPanel } = await import('./ConnectionsPanel.js');
const { olvidarSesionDeLaPagina, publicarIdentidad } = await import('@sytue/shell/sesion');
const { es } = await import('../i18n/messages/es.js');

const originalFetch = globalThis.fetch;
let host: HTMLElement | null = null;

afterEach(() => {
  globalThis.fetch = originalFetch;
  olvidarSesionDeLaPagina();
  if (host) render(null, host);
  host?.remove();
  host = null;
});

const comun = catalogs.es;

async function esperar(): Promise<void> {
  for (let i = 0; i < 6; i++) await act(async () => await new Promise((r) => setTimeout(r, 0)));
}

async function montar(): Promise<void> {
  publicarIdentidad({ id: 'admin-1', tenant: 'sytue' });
  host = document.createElement('div');
  document.body.appendChild(host);
  await act(async () =>
    render(
      <ConnectionsPanel
        locale="es"
        clients={[
          {
            template_key: 'google-workspace',
            client_id: 'old-client-id',
            has_secret: true,
            updated_by: 'admin@sytue.eu',
            updated_at: '2026-12-10T10:00:00Z',
          },
        ]}
        templates={[
          { key: 'google-workspace', name: 'Google Workspace', enabled: true },
          { key: 'microsoft-365', name: 'Microsoft 365', enabled: true },
        ]}
        publicUrl="https://integrations.sytue.eu"
      />,
      host!,
    ),
  );
  await esperar();
}

function boton(texto: string, donde: ParentNode = document): HTMLButtonElement {
  const b = [...donde.querySelectorAll('button')].find((x) => x.textContent?.trim() === texto);
  if (!b) throw new Error(`sin botón «${texto}»`);
  return b;
}

function textoVisible(): string {
  return document.body.textContent ?? '';
}

test('503 operator_token_invalid al guardar avisa de despliegue sin configurar y no de sesión caída', async () => {
  globalThis.fetch = (async () =>
    new Response(
      JSON.stringify({
        error: 'operator_token_invalid',
        message: 'Sytue Integrations rechaza el token de operador.',
      }),
      { status: 503, headers: { 'content-type': 'application/json' } },
    )) as unknown as typeof fetch;

  await montar();
  await act(async () => boton(es['conn.add'], host!).click());
  await esperar();

  const dialogo = document.querySelector<HTMLElement>('[role="dialog"]')!;
  const entradas = [...dialogo.querySelectorAll('input')];
  entradas[0]!.value = 'ms-client-id';
  await act(async () => {
    entradas[0]!.dispatchEvent(new Event('input', { bubbles: true }));
  });
  entradas[1]!.value = 'ms-secret-123';
  await act(async () => {
    entradas[1]!.dispatchEvent(new Event('input', { bubbles: true }));
  });

  await act(async () => boton(es['common.save'], dialogo).click());
  await esperar();

  const texto = textoVisible();
  expect(texto).toContain(es['conn.error.unavailable']);
  expect(texto).toContain(es['conn.error.unavailableBody']);
  expect(texto).not.toContain(es['conn.toast.failed']);
  expect(texto).not.toContain(comun['session.endedKeepWork']);
});

test('503 operator_token_invalid al cambiar disponibilidad revierte el interruptor y explica la avería', async () => {
  globalThis.fetch = (async () =>
    new Response(JSON.stringify({ error: 'operator_token_invalid' }), {
      status: 503,
      headers: { 'content-type': 'application/json' },
    })) as unknown as typeof fetch;

  await montar();
  const interruptor = host!.querySelector<HTMLInputElement>('input[type="checkbox"]')!;
  expect(interruptor.checked).toBe(true);

  interruptor.checked = false;
  await act(async () => {
    interruptor.dispatchEvent(new Event('change', { bubbles: true }));
  });
  await esperar();

  expect(interruptor.checked).toBe(true);
  expect(textoVisible()).toContain(es['conn.error.unavailable']);
  expect(textoVisible()).toContain(es['conn.error.unavailableBody']);
});

test('503 operator_token_missing al quitar proveedor muestra la avería de despliegue', async () => {
  globalThis.fetch = (async () =>
    new Response(JSON.stringify({ error: 'operator_token_missing' }), {
      status: 503,
      headers: { 'content-type': 'application/json' },
    })) as unknown as typeof fetch;

  await montar();
  await act(async () => boton(es['conn.remove'], host!).click());
  await esperar();

  expect(textoVisible()).toContain(es['conn.error.unavailable']);
  expect(textoVisible()).toContain(es['conn.error.unavailableBody']);
});

test('401 sin sesión al guardar en el diálogo pide volver a entrar en otra pestaña sin perder lo escrito', async () => {
  globalThis.fetch = (async () => respuestaSinSesion()) as unknown as typeof fetch;

  await montar();
  await act(async () => boton(es['conn.add'], host!).click());
  await esperar();

  const dialogo = document.querySelector<HTMLElement>('[role="dialog"]')!;
  const entradas = [...dialogo.querySelectorAll('input')];
  entradas[0]!.value = 'mi-client-id-pegado';
  await act(async () => {
    entradas[0]!.dispatchEvent(new Event('input', { bubbles: true }));
  });
  entradas[1]!.value = 'mi-secreto-pegado';
  await act(async () => {
    entradas[1]!.dispatchEvent(new Event('input', { bubbles: true }));
  });

  await act(async () => boton(es['common.save'], dialogo).click());
  await esperar();

  expect(dialogo.textContent).toContain(comun['session.endedKeepWork']);
  expect(dialogo.querySelector('a[target="_blank"]')?.textContent).toContain(
    comun['session.signInNewTab'],
  );
  expect(entradas[0]!.value).toBe('mi-client-id-pegado');
  expect(entradas[1]!.value).toBe('mi-secreto-pegado');
  expect(textoVisible()).not.toContain(es['conn.toast.failed']);
});

test('un 500 genérico sigue avisando con «No se pudo guardar»', async () => {
  globalThis.fetch = (async () =>
    new Response(JSON.stringify({ error: 'internal' }), {
      status: 500,
      headers: { 'content-type': 'application/json' },
    })) as unknown as typeof fetch;

  await montar();
  await act(async () => boton(es['conn.remove'], host!).click());
  await esperar();

  expect(textoVisible()).toContain(es['conn.toast.failed']);
  expect(textoVisible()).not.toContain(es['conn.error.unavailable']);
});
