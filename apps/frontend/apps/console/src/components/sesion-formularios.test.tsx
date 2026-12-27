/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Formularios y paneles de la consola ante la sesión caída (D25): en los que hay algo
 * escrito o marcado (`EditarSamlSp`, `CerrarCuenta`, `FuentesRetenidas`) se ofrece volver
 * a entrar en una pestaña nueva sin perder el trabajo y sin guardar en otra organización;
 * en los de un clic (`OrgColorCard`, `AccessPolicyPanel`) se ofrece volver a entrar en
 * esta misma pestaña en vez de un fallo genérico. Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, spyOn, test } from 'bun:test';
import { render, type ComponentChild } from 'preact';
import { act } from 'preact/test-utils';
import { ToastProvider } from '@sytue/ui';
import { respuestaSinSesion } from '@sytue/auth/server';
import { catalogs } from '@sytue/i18n';
import type { AccessPolicy, DirectoryUser, SamlSp } from '../lib/types.js';

if (typeof document === 'undefined') GlobalRegistrator.register();

const { default: EditarSamlSp } = await import('./EditarSamlSp.js');
const { default: CerrarCuenta } = await import('./CerrarCuenta.js');
const { OrgColorCard } = await import('./OrgAppearanceCard.js');
const { default: FuentesRetenidas } = await import('./FuentesRetenidas.js');
const { default: AccessPolicyPanel } = await import('./AccessPolicyPanel.js');
const { olvidarSesionDeLaPagina, publicarIdentidad } = await import('@sytue/shell/sesion');
const { es } = await import('../i18n/messages/es.js');
const { es: esGestion } = await import('../i18n/gestion/messages/es.js');

const originalFetch = globalThis.fetch;
const comun = catalogs.es;
let host: HTMLElement | null = null;

afterEach(() => {
  globalThis.fetch = originalFetch;
  olvidarSesionDeLaPagina();
  if (host) render(null, host);
  host?.remove();
  host = null;
});

async function esperar(): Promise<void> {
  for (let i = 0; i < 6; i++) await act(async () => await new Promise((r) => setTimeout(r, 0)));
}

async function montar(nodo: ComponentChild): Promise<void> {
  publicarIdentidad({ id: 'admin-1', tenant: 'acme' });
  host = document.createElement('div');
  document.body.appendChild(host);
  await act(async () => render(<ToastProvider>{nodo}</ToastProvider>, host!));
  await esperar();
}

function boton(texto: string, donde: ParentNode = document): HTMLButtonElement {
  const b = [...donde.querySelectorAll('button')].find((x) => x.textContent?.trim() === texto);
  if (!b) throw new Error(`sin botón «${texto}»`);
  return b;
}

const SP_BASE = {
  id: 'sp-1',
  name: 'Gastos',
  entityId: 'urn:gastos',
  acsUrl: 'https://gastos.test/acs',
  certPem: '',
  nameIdFormat: 'urn:oasis:names:tc:SAML:1.1:nameid-format:emailAddress',
  attrs: {},
  idpInitiated: false,
  relayState: '',
  enabled: true,
} as unknown as SamlSp;

const PERSONA_BASE = {
  id: 'u-ana',
  email: 'ana@acme.test',
  name: 'Ana',
} as unknown as DirectoryUser;

test('EditarSamlSp: 401 sin sesión abre pestaña nueva sin perder los campos editados ni guardar en otra org', async () => {
  let sesionActual: { id: string; tenant: string } | null = null;
  let patches = 0;
  globalThis.fetch = (async (url: RequestInfo | URL, init?: RequestInit) => {
    if (String(url).endsWith('/auth/session')) {
      return sesionActual
        ? Response.json({ authenticated: true, user: sesionActual })
        : Response.json({ authenticated: false }, { status: 401 });
    }
    if (init?.method === 'PATCH') {
      patches++;
      return respuestaSinSesion();
    }
    return new Response('{}', { status: 200 });
  }) as unknown as typeof fetch;

  const ir = spyOn(window.location, 'assign').mockImplementation(() => undefined);
  try {
    await montar(
      <EditarSamlSp
        sp={SP_BASE}
        locale="es"
        onGuardado={() => undefined}
        onCerrar={() => undefined}
      />,
    );
    const entidad = document.getElementById('editar-sp-entityId') as HTMLInputElement;
    entidad.value = 'urn:gastos-nuevo';
    await act(async () => {
      entidad.dispatchEvent(new Event('input', { bubbles: true }));
    });
    await act(async () => boton(es['common.save']).click());
    await esperar();

    expect(patches).toBe(1);
    expect(ir).not.toHaveBeenCalled();
    expect(entidad.value).toBe('urn:gastos-nuevo');
    expect(document.body.textContent).toContain(comun['session.endedKeepWork']);
    const enlace = document.querySelector('a[target="_blank"]');
    expect(enlace?.textContent?.trim()).toBe(comun['session.signInNewTab']);

    // Si en la otra pestaña se volvió con otra organización, no pisa el SP de la otra.
    sesionActual = { id: 'admin-1', tenant: 'otra-org' };
    await act(async () => boton(es['common.save']).click());
    await esperar();

    expect(patches).toBe(1);
    expect(document.body.textContent).toContain(comun['session.otherAccount']);
    expect(entidad.value).toBe('urn:gastos-nuevo');
  } finally {
    ir.mockRestore();
  }
});

test('CerrarCuenta: 401 sin sesión conserva el motivo escrito y ofrece entrar en otra pestaña', async () => {
  globalThis.fetch = (async () => respuestaSinSesion()) as unknown as typeof fetch;
  const ir = spyOn(window.location, 'assign').mockImplementation(() => undefined);
  try {
    await montar(
      <CerrarCuenta
        persona={PERSONA_BASE}
        ultimaPropietaria={false}
        locale="es"
        onCerrada={() => undefined}
      >
        <p>2 sesiones</p>
      </CerrarCuenta>,
    );
    await act(async () => boton('Cerrar la cuenta', host!).click());
    await esperar();

    const motivo = document.getElementById('cerrar-motivo') as HTMLTextAreaElement;
    motivo.value = 'Baja voluntaria confirmada';
    await act(async () => {
      motivo.dispatchEvent(new Event('input', { bubbles: true }));
    });
    await act(async () => boton('Cerrar la cuenta', host!).click());
    await esperar();

    expect(ir).not.toHaveBeenCalled();
    expect(motivo.value).toBe('Baja voluntaria confirmada');
    expect(host!.textContent).toContain(comun['session.endedKeepWork']);
    expect(host!.querySelector('a[target="_blank"]')?.textContent?.trim()).toBe(
      comun['session.signInNewTab'],
    );
  } finally {
    ir.mockRestore();
  }
});

test('CerrarCuenta: 401 insufficient_user_authentication sigue pidiendo reautenticación', async () => {
  globalThis.fetch = (async () =>
    new Response(JSON.stringify({ code: 'insufficient_user_authentication' }), {
      status: 401,
      headers: { 'content-type': 'application/json' },
    })) as unknown as typeof fetch;
  const ir = spyOn(window.location, 'assign').mockImplementation(() => undefined);
  try {
    await montar(
      <CerrarCuenta
        persona={PERSONA_BASE}
        ultimaPropietaria={false}
        locale="es"
        onCerrada={() => undefined}
      >
        <p>2 sesiones</p>
      </CerrarCuenta>,
    );
    await act(async () => boton('Cerrar la cuenta', host!).click());
    await esperar();

    const motivo = document.getElementById('cerrar-motivo') as HTMLTextAreaElement;
    motivo.value = 'Baja confirmada';
    await act(async () => {
      motivo.dispatchEvent(new Event('input', { bubbles: true }));
    });
    await act(async () => boton('Cerrar la cuenta', host!).click());
    await esperar();

    expect(ir).toHaveBeenCalledTimes(1);
    expect(String(ir.mock.calls[0]?.[0])).toContain('reauth=1');
  } finally {
    ir.mockRestore();
  }
});

test('OrgColorCard: 401 sin sesión avisa para volver a entrar en lugar del fallo genérico', async () => {
  globalThis.fetch = (async () => respuestaSinSesion()) as unknown as typeof fetch;
  await montar(<OrgColorCard locale="es" color="indigo" />);

  const radios = [...host!.querySelectorAll<HTMLButtonElement>('[role="radio"]')];
  const otro = radios.find((r) => r.getAttribute('aria-checked') === 'false')!;
  await act(async () => otro.click());
  await esperar();

  expect(host!.textContent).toContain(comun['session.ended']);
  expect(host!.textContent).not.toContain(es['orgColor.error']);
  expect(boton(comun['session.signInAgain'], host!)).toBeDefined();
});

test('FuentesRetenidas: 401 sin sesión al soltar deja abierto el diálogo con el aviso en otra pestaña', async () => {
  globalThis.fetch = (async (url: RequestInfo | URL, init?: RequestInit) => {
    if (String(url).includes('/api/admin/retained-sources') && init?.method === 'POST') {
      return respuestaSinSesion();
    }
    return Response.json({
      people: [
        {
          subject: 'u-ex',
          email: 'ex@acme.test',
          name: 'Ex',
          situation: 'departed',
          sources: [
            {
              product: 'notes',
              epoch: 'ep-1',
              mode: 'retained',
              releasable: true,
              started_at: '2026-11-01T00:00:00Z',
            },
          ],
        },
      ],
      more: false,
    });
  }) as unknown as typeof fetch;

  await montar(<FuentesRetenidas locale="es" />);
  const casilla = host!.querySelector<HTMLInputElement>('input[type="checkbox"]')!;
  casilla.checked = true;
  await act(async () => {
    casilla.dispatchEvent(new Event('change', { bubbles: true }));
  });
  await esperar();

  await act(async () => boton(esGestion['gestion.retenidas.soltar'], host!).click());
  await esperar();

  const dialogo = document.querySelector<HTMLElement>('[role="dialog"]')!;
  const entiendo = dialogo.querySelector<HTMLInputElement>('input[type="checkbox"]')!;
  entiendo.checked = true;
  await act(async () => {
    entiendo.dispatchEvent(new Event('change', { bubbles: true }));
  });
  await esperar();

  await act(async () => boton(esGestion['gestion.retenidas.soltar'], dialogo).click());
  await esperar();

  expect(document.querySelector('[role="dialog"]')).not.toBeNull();
  expect(dialogo.textContent).toContain(comun['session.endedKeepWork']);
  expect(dialogo.querySelector('a[target="_blank"]')?.textContent?.trim()).toBe(
    comun['session.signInNewTab'],
  );
  expect(document.body.textContent).not.toContain(esGestion['gestion.retenidas.fallo']);
});

test('AccessPolicyPanel: 401 sin sesión al alternar una regla enseña volver a entrar sin toast genérico', async () => {
  globalThis.fetch = (async () => respuestaSinSesion()) as unknown as typeof fetch;
  const regla = {
    id: 'pol-1',
    name: 'Oficina',
    priority: 10,
    enabled: true,
    action: 'require_mfa',
    includeUsers: [],
    includeGroups: [],
    excludeUsers: [],
    excludeGroups: [],
    ipRanges: [],
    ipNegate: false,
    requireTrustedDevice: false,
    clientIds: [],
    daysMask: 0,
    startMinute: -1,
    endMinute: -1,
  } as unknown as AccessPolicy;

  await montar(<AccessPolicyPanel locale="es" policies={[regla]} groups={[]} users={[]} live />);
  const interruptor = host!.querySelector<HTMLInputElement>('input[type="checkbox"]')!;
  interruptor.checked = false;
  await act(async () => {
    interruptor.dispatchEvent(new Event('change', { bubbles: true }));
  });
  await esperar();

  expect(host!.textContent).toContain(comun['session.ended']);
  expect(document.body.textContent).not.toContain(es['common.toggleFailed']);
});
