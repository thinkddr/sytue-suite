/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Con el buzón en la bóveda, la web no ofrece lo que va por el servidor al lado del
 * correo y con la bóveda falla siempre (deuda `mail-privado-drive-importar-imap`,
 * `packages/config/src/paridad.ts`): «Trae tus datos», «Clientes de correo» y
 * «Adjuntar de Drive» («Guardar en Drive», en `lector-boveda.test.tsx`). La app de
 * Fyne ya los dejaba fuera.
 *
 * VISTO EN ROJO (2026-12-05): la web los seguía ofreciendo con la bóveda. «Trae tus
 * datos» importa por el JMAP del buzón del servidor, que contesta «congelado»; un
 * cliente IMAP lee el buzón del servidor, al que ya no llega nada; y el selector de
 * Drive lista el Drive del servidor, una copia congelada. Y el distintivo de la
 * respuesta automática en Ajustes se le pedía al servidor: nunca salía.
 * Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import type { SytueUser } from '@sytue/auth';

const ORIGEN = 'https://sytue.test/mail/';
if (typeof document === 'undefined') GlobalRegistrator.register({ url: ORIGEN });
else (window as unknown as { happyDOM?: { setURL: (u: string) => void } }).happyDOM?.setURL(ORIGEN);
process.env.BASE_URL ??= '/mail/';
(globalThis as { IntersectionObserver?: unknown }).IntersectionObserver ??= class {
  observe(): void {}
  disconnect(): void {}
};

const { I18nProvider } = await import('@sytue/i18n/preact');
const { ToastProvider } = await import('@sytue/ui');
const { MailApp } = await import('./MailApp.js');
const { MailSettings } = await import('./MailSettings.js');
const { ComposeModal } = await import('./ComposeModal.js');
const { useT } = await import('../i18n/index.js');
const { CorreoEnBovedaContext, PrivateMailApiContext } =
  await import('../client/privateMailApi.js');
type PrivateMailApi = NonNullable<Parameters<typeof PrivateMailApiContext.Provider>[0]['value']>;

const fetchOriginal = globalThis.fetch;
let pedidas: string[] = [];
const hosts: HTMLElement[] = [];

beforeEach(() => {
  pedidas = [];
  globalThis.fetch = (async (input: RequestInfo | URL) => {
    const ruta = new URL(String(input instanceof Request ? input.url : input), ORIGEN).pathname;
    pedidas.push(ruta);
    const cuerpo: Record<string, unknown> = {
      '/api/mailboxes': {
        mailboxes: [{ id: 'in', name: 'Inbox', role: 'inbox', unread: 0 }],
      },
      '/api/emails': { emails: [], nextCursor: '' },
      '/api/changes': { changed: [], destroyed: [], state: 's1', hasMore: false },
      '/api/import': { origins: [], jobs: [] },
      '/api/vacation': { enabled: false, subject: '', body: '' },
    };
    const vacio = { items: [], labels: [], aliases: [], sharedMailboxes: [], primary: '' };
    return Response.json(cuerpo[ruta] ?? vacio);
  }) as typeof fetch;
});

afterEach(() => {
  globalThis.fetch = fetchOriginal;
  for (const h of hosts.splice(0)) {
    render(null, h);
    h.remove();
  }
  document.body.innerHTML = '';
  window.history.replaceState(null, '', '/mail/');
});

async function hasta(listo: () => boolean): Promise<void> {
  for (let i = 0; i < 300 && !listo(); i++) await new Promise((r) => setTimeout(r, 10));
  if (!listo()) throw new Error('la condición no se cumplió a tiempo');
}

async function asentar(): Promise<void> {
  for (let i = 0; i < 8; i++)
    await act(async () => {
      await new Promise((r) => setTimeout(r, 0));
    });
}

function host(): HTMLElement {
  const h = document.createElement('div');
  document.body.appendChild(h);
  hosts.push(h);
  return h;
}

const usuario = { sub: 'u', email: 'yo@ejemplo.eu', name: 'Yo', roles: [] } as unknown as SytueUser;

test('con el buzón en la bóveda, «Trae tus datos» no se ofrece; sin ella, sí', async () => {
  for (const enBoveda of [true, false]) {
    pedidas = [];
    const h = host();
    render(
      <I18nProvider locale="es">
        <ToastProvider>
          <CorreoEnBovedaContext.Provider value={enBoveda}>
            <MailApp
              user={usuario}
              hubBaseUrl="https://hub.example.eu"
              idBaseUrl="https://id.example.eu"
              locale="es"
            />
          </CorreoEnBovedaContext.Provider>
        </ToastProvider>
      </I18nProvider>,
      h,
    );
    // Hasta que el lateral ha pedido lo suyo: los efectos han corrido.
    await hasta(() => pedidas.includes('/api/quota') && pedidas.includes('/api/emails'));
    await asentar();
    // El bloque pregunta por los orígenes al montarse: sin montarse, no pregunta.
    expect(pedidas.includes('/api/import')).toBe(!enBoveda);
    render(null, h);
  }
});

function Ajustes(props: { api?: PrivateMailApi }): preact.JSX.Element {
  const t = useT('es');
  const pagina = (
    <MailSettings
      t={t}
      locale="es"
      signature=""
      version={0}
      undoSend={10}
      onUndoSendChange={() => undefined}
      onOpen={() => undefined}
    />
  );
  return (
    <CorreoEnBovedaContext.Provider value={props.api !== undefined}>
      {props.api ? (
        <PrivateMailApiContext.Provider value={props.api}>{pagina}</PrivateMailApiContext.Provider>
      ) : (
        pagina
      )}
    </CorreoEnBovedaContext.Provider>
  );
}

test('en los ajustes con la bóveda: sin «Clientes de correo», y la autorespuesta se lee de la bóveda', async () => {
  const boveda = {
    getVacation: async () => ({ enabled: true, subject: 'Fuera', body: 'Vuelvo el lunes' }),
  } as unknown as PrivateMailApi;
  const h = host();
  await act(async () => render(<Ajustes api={boveda} />, h));
  await asentar();
  expect(h.querySelector('[data-ajuste="mail-clients"]')).toBeNull();
  expect(h.textContent).not.toContain('Otros programas de correo');
  // Lo demás sigue, y la fila de la autorespuesta dice su estado sin abrirla.
  expect(h.querySelector('[data-ajuste="vacation"]')?.textContent).toContain('Respondiendo ahora');
  expect(pedidas.filter((r) => r.startsWith('/api/vacation'))).toEqual([]);

  render(null, h);
  await act(async () => render(<Ajustes />, h));
  await asentar();
  expect(h.querySelector('[data-ajuste="mail-clients"]')).not.toBeNull();
});

test('con el buzón en la bóveda, «Adjuntar» no ofrece «Adjuntar de Drive»', async () => {
  const opciones: Record<string, string[]> = {};
  for (const enBoveda of [true, false]) {
    const h = host();
    await act(async () =>
      render(
        <I18nProvider locale="es">
          <ToastProvider>
            <CorreoEnBovedaContext.Provider value={enBoveda}>
              <ComposeModal
                locale="es"
                open
                ownerId="ana"
                initial={{ to: 'luis@example.com', subject: 'Hola', body: 'Qué tal' }}
                draftMailboxId="drafts"
                fromOptions={['ana@sytue.eu']}
                onClose={() => undefined}
              />
            </CorreoEnBovedaContext.Provider>
          </ToastProvider>
        </I18nProvider>,
        h,
      ),
    );
    await asentar();
    // El diálogo se pinta en una capa de `document.body`, fuera de `h`.
    const adjuntar = document.querySelector<HTMLButtonElement>('button[aria-label="Adjuntar"]');
    expect(adjuntar).not.toBeNull();
    await act(async () => adjuntar?.click());
    opciones[String(enBoveda)] = [...document.querySelectorAll('[role="menuitem"]')].map(
      (el) => el.textContent?.trim() ?? '',
    );
    render(null, h);
  }
  expect(opciones['true']).toEqual(['Adjuntar del equipo']);
  expect(opciones['false']).toEqual(['Adjuntar del equipo', 'Adjuntar de Drive']);
});
