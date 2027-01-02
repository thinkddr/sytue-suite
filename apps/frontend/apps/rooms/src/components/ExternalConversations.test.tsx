/* SPDX-License-Identifier: Apache-2.0 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, expect, spyOn, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { catalogs } from '@sytue/i18n';
import { I18nProvider } from '@sytue/i18n/preact';
import type { ExternalChatAccount } from '@sytue/api-clients';
import { roomsT } from '../i18n/index.js';

const registered = typeof document === 'undefined';
if (registered) GlobalRegistrator.register({ url: 'https://rooms.example/rooms/' });
const { ExternalConversations } = await import('./ExternalConversations.js');
const { externalConversations: api } = await import('../client/externalConversations.js');
const t = roomsT('es');
const root = document.createElement('div');
const initialURL = location.href;
const oldState = history.state;

async function show(items: ExternalChatAccount[], meeting = false, disabled = false) {
  const capabilities = {
    read: true,
    send: true,
    threads: true,
    edit: false,
    delete: false,
    attachments: true,
    e2ee: false,
  };
  const accounts = spyOn(api, 'accounts').mockResolvedValue({
    items,
    providers: [
      { provider: 'zoom', available: !disabled, disabled_by_org: disabled, capabilities },
    ],
    meetings: [{ provider: 'zoom', available: !disabled, disabled_by_org: disabled }],
  });
  const start = spyOn(api, 'connect').mockRejectedValue(new Error('unexpected OAuth'));
  const load = spyOn(api, 'channels').mockResolvedValue({ items: [] });
  const path = '/rooms/?connect-external=1&service=zoom' + (meeting ? '&meeting=1' : '');
  history.replaceState(null, '', path);
  document.body.appendChild(root);
  try {
    await act(async () =>
      render(
        <I18nProvider locale="es">
          <ExternalConversations t={t} onClose={() => undefined} />
        </I18nProvider>,
        root,
      ),
    );
    for (let i = 0; i < 4; i++) await act(async () => await new Promise((r) => setTimeout(r, 0)));
    expect(accounts).toHaveBeenCalledTimes(1);
    expect(start).not.toHaveBeenCalled();
    expect(load).not.toHaveBeenCalled();
    expect(location.search).toBe('');
  } finally {
    accounts.mockRestore();
    start.mockRestore();
    load.mockRestore();
  }
}

afterEach(() => {
  render(null, root);
  root.remove();
  history.replaceState(oldState, '', initialURL);
});
afterAll(async () => {
  if (registered) await GlobalRegistrator.unregister();
});
const button = (text: string) =>
  Array.from(document.querySelectorAll('button')).find((b) => b.textContent?.trim() === text);
const nextZoom = t('appConnection.continue', { provider: 'Zoom' });

test('la guía de Zoom abre el consentimiento de chat sin solicitarlo por su cuenta', async () => {
  await show([
    {
      provider: 'zoom',
      name: 'Fallida',
      instance_id: 'intento',
      connected: false,
      pending_consent: true,
    },
  ]);
  expect(button(nextZoom)?.disabled).toBe(false);
  expect(button(t('external.addAccount'))).toBeUndefined();
});

test('el enlace de videollamadas abre solamente la opción de reuniones', async () => {
  await show([], true);
  expect(document.querySelector('section[aria-label="Zoom"]')).not.toBeNull();
  expect(button(t('appConnection.authorize'))?.disabled).toBe(false);
  expect(button(nextZoom)).toBeUndefined();
});

test('con dos cuentas no se ofrece autorizar otra desde Continuar', async () => {
  await show(
    ['Ana', 'Bea'].map((name) => ({ provider: 'zoom', instance_id: name, name, connected: true })),
  );
  expect(document.body.textContent).toContain('Ana');
  expect(document.body.textContent).toContain('Bea');
  expect(button(t('external.addAccount'))?.disabled).toBe(false);
  const next = catalogs.es['ui.wizard.next'];
  expect(button(nextZoom)).toBeUndefined();
  expect(button(next)?.disabled).toBe(true);
  const choice = document.querySelector<HTMLInputElement>(
    'input[name="external-account"][value="Bea"]',
  )!;
  await act(() => choice.click());
  expect(choice.checked).toBe(true);
  expect(button(next)?.disabled).toBe(false);
});

test('el botón de autorización recupera una única cuenta con permisos parciales', async () => {
  await show([{ provider: 'zoom', name: 'Agenda', instance_id: 'reuniones', connected: false }]);
  const choice = document.querySelector<HTMLInputElement>('input[name="external-account"]');
  expect(choice?.checked).toBe(true);
  expect(button(nextZoom)?.disabled).toBe(false);
});

test('una organización puede deshabilitar Zoom también al seguir el enlace', async () => {
  await show([], false, true);
  expect(button(nextZoom)).toBeUndefined();
  expect(document.body.textContent).toContain(t('external.unavailable', { provider: 'Zoom' }));
});
