/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Guardar los ajustes de una organización con Rooms caído (D1): suspenderla espera a
 * que Rooms confirme que sus miembros han perdido el acceso, y si no contesta Sytue ID
 * no cambia nada. El panel tiene que decirlo —y volver la fila a como estaba— en vez
 * de «inténtalo en unos segundos», que manda a repetir algo que falla igual hasta que
 * Rooms vuelva. Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import type { Tenant } from '../lib/types.js';

if (typeof document === 'undefined') GlobalRegistrator.register();
// En bun `import.meta.env` es `process.env`: el prefijo de la consola para `r()`.
process.env.BASE_URL ??= '/admin/';

const { default: TenantsPanel } = await import('./TenantsPanel.js');
const { useT: traductor } = await import('../i18n/index.js');
const t = traductor('es');

const ACME: Tenant = {
  slug: 'acme',
  name: 'Acme',
  mailDomain: 'acme.example',
  plan: 'business',
  userCount: 3,
  namespace: 'tenant-acme',
  createdAt: '2026-01-01T00:00:00Z',
  status: 'active',
  role: 'owner',
};

const json = (status: number, body: unknown) =>
  new Response(JSON.stringify(body), { status, headers: { 'content-type': 'application/json' } });

const fetchReal = globalThis.fetch;
let host: HTMLElement | null = null;
afterEach(async () => {
  globalThis.fetch = fetchReal;
  if (host) await act(async () => render(null, host!));
  document.body.innerHTML = '';
});

async function suspenderCon(respuesta: Response): Promise<void> {
  globalThis.fetch = (async () => respuesta) as unknown as typeof fetch;
  host = document.createElement('div');
  document.body.appendChild(host);
  await act(async () => {
    render(<TenantsPanel tenants={[ACME]} locale="es" />, host!);
  });
  const ajustes = document.querySelector<HTMLButtonElement>(
    `button[aria-label="${t('tenants.settingsFor', { name: 'Acme' })}"]`,
  );
  if (!ajustes) throw new Error('no hay botón de ajustes');
  await act(async () => ajustes.click());
  const estado = document.getElementById('e-status') as HTMLSelectElement;
  await act(async () => {
    estado.value = 'suspended';
    estado.dispatchEvent(new Event('change', { bubbles: true }));
  });
  const form = estado.closest('form');
  if (!form) throw new Error('no hay formulario de ajustes');
  await act(async () => {
    form.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    await new Promise((r) => setTimeout(r, 0));
  });
}

// VISTO EN ROJO (2026-12-13): con el `throw new Error(String(res.status))` de antes,
// el aviso decía «Reintenta en unos segundos.» y no nombraba a Rooms.
test('con Rooms caído, el aviso dice que no cambió nada y que se repite cuando vuelva', async () => {
  await suspenderCon(
    json(503, {
      error: 'upstream',
      code: 'matrix_revocation_unconfirmed',
      message: 'Rooms did not confirm…',
    }),
  );
  const texto = document.body.textContent ?? '';
  expect(texto).toContain(t('tenants.toast.settingsFailed'));
  expect(texto).toContain(t('org.roomsUnconfirmed'));
  expect(texto).not.toContain(t('common.tryAgain'));
  // La fila vuelve a como estaba: Sytue ID no ha cambiado nada.
  expect(texto).toContain(t('tenants.statusActive'));
});

test('otro fallo sigue diciendo lo de siempre', async () => {
  await suspenderCon(json(502, { error: 'upstream' }));
  const texto = document.body.textContent ?? '';
  expect(texto).toContain(t('common.tryAgain'));
  expect(texto).not.toContain(t('org.roomsUnconfirmed'));
});
