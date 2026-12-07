/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Con el buzón en la bóveda, la web no ofrece lo que va por el servidor al lado del
 * correo y con la bóveda falla siempre (deuda `mail-privado-drive-importar-imap`,
 * `packages/config/src/paridad.ts`): «Clientes de correo». La app de Fyne tampoco.
 *
 * VISTO EN ROJO (2026-12-05): la web lo seguía ofreciendo con la bóveda. Un cliente
 * IMAP lee el buzón del servidor, al que ya no llega nada, y no puede abrir lo cifrado
 * sin un puente local. Y el distintivo de la respuesta automática en Ajustes se le
 * pedía al servidor: nunca salía.
 *
 * «Trae tus datos» se dejó fuera ese mismo día (importaba por el JMAP del buzón del
 * servidor, que contesta «congelado») y VUELVE el 2026-12-06: lo importado entra por la
 * cola cifrada de la cuenta, como el SMTP, y el receptor lo guarda en su carpeta.
 *
 * «Adjuntar de Drive», en cambio, FUNCIONA con la bóveda (PEDIDO 2026-12-05, «Guardar
 * en drive y adjuntar desde drive deben conseguirse hacer funcionar»): lista el Drive
 * de la bóveda, que la puerta del correo abre sola, y adjunta una copia descifrada
 * («Guardar en Drive», en `lector-boveda.test.tsx`). Antes listaba el Drive del
 * servidor, una copia congelada, y se escondió. Ejecutar: `bun test`.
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
const { DriveDeLaBovedaContext } = await import('../client/driveDeLaBoveda.js');
const { driveFalso, driveDeLaBovedaFalso } = await import('../client/drive-boveda-fixture.js');
const { PqVaultError } = await import('@sytue/offline/vault');
type DriveDeLaBoveda = NonNullable<Parameters<typeof DriveDeLaBovedaContext.Provider>[0]['value']>;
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
      '/api/drive-files': {
        items: [
          {
            name: 'del-servidor.pdf',
            isDirectory: false,
            path: '/del-servidor.pdf',
            link: 'https://drive.example/s/1',
          },
        ],
      },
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

// VISTO EN ROJO (2026-12-06), volviendo a esconderlo con `enBoveda ? null :` en
// MailApp: «Expected: true, Received: false».
test('«Trae tus datos» se ofrece con el buzón en la bóveda y sin ella', async () => {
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
    expect(pedidas.includes('/api/import')).toBe(true);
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

async function hastaQue(listo: () => boolean): Promise<void> {
  for (let i = 0; i < 200 && !listo(); i++)
    await act(async () => {
      await new Promise((r) => setTimeout(r, 5));
    });
  if (!listo()) throw new Error('la condición no se cumplió a tiempo');
}

async function redactor(enBoveda: boolean, drive: DriveDeLaBoveda | null): Promise<HTMLElement> {
  const h = host();
  await act(async () =>
    render(
      <I18nProvider locale="es">
        <ToastProvider>
          <CorreoEnBovedaContext.Provider value={enBoveda}>
            <DriveDeLaBovedaContext.Provider value={drive}>
              <ComposeModal
                locale="es"
                open
                ownerId="ana"
                initial={{ to: 'luis@example.com', subject: 'Hola', body: 'Qué tal' }}
                draftMailboxId="drafts"
                fromOptions={['ana@sytue.eu']}
                onClose={() => undefined}
              />
            </DriveDeLaBovedaContext.Provider>
          </CorreoEnBovedaContext.Provider>
        </ToastProvider>
      </I18nProvider>,
      h,
    ),
  );
  // El diálogo se pinta en una capa de `document.body` cuando ha cargado lo suyo.
  await hastaQue(() => document.querySelector('button[aria-label="Adjuntar"]') !== null);
  return h;
}

// El diálogo y el selector se pintan en capas de `document.body`, fuera del `host`.
const opcionesDeAdjuntar = async (): Promise<string[]> => {
  const adjuntar = document.querySelector<HTMLButtonElement>('button[aria-label="Adjuntar"]');
  expect(adjuntar).not.toBeNull();
  await act(async () => adjuntar?.click());
  return [...document.querySelectorAll('[role="menuitem"]')].map(
    (el) => el.textContent?.trim() ?? '',
  );
};

async function abrirSelectorDeDrive(): Promise<void> {
  const opcion = [...document.querySelectorAll<HTMLElement>('[role="menuitem"]')].find(
    (el) => el.textContent?.trim() === 'Adjuntar de Drive',
  );
  await act(async () => opcion?.click());
  await asentar();
}

const filaDelSelector = (nombre: string): HTMLButtonElement | undefined =>
  [...document.querySelectorAll<HTMLButtonElement>('[role="dialog"] li button')].find((b) =>
    b.textContent?.includes(nombre),
  );

test('con el buzón y el Drive en la bóveda, «Adjuntar de Drive» adjunta una copia del Drive de la bóveda', async () => {
  const falso = driveFalso();
  falso.carpeta('raiz', 'Contratos');
  falso.fichero('raiz', 'presupuesto.pdf', '%PDF-presupuesto', 'application/pdf');
  const drive = driveDeLaBovedaFalso(falso);
  await redactor(true, drive);
  expect(await opcionesDeAdjuntar()).toEqual(['Adjuntar del equipo', 'Adjuntar de Drive']);
  await abrirSelectorDeDrive();
  await hastaQue(() => filaDelSelector('presupuesto.pdf') !== undefined);
  expect(document.body.textContent).toContain('Contratos');
  expect(document.body.textContent).toContain('Se descifra en este dispositivo');

  await act(async () => filaDelSelector('presupuesto.pdf')?.click());
  // Entra como un adjunto más (con sus bytes), no como enlace, y el selector se cierra.
  await hastaQue(() => document.querySelector('[aria-label="Quitar presupuesto.pdf"]') !== null);
  await hastaQue(() => filaDelSelector('presupuesto.pdf') === undefined);
  expect(document.body.textContent).toContain('Adjunto de Drive añadido');
  expect(falso.pedidas.filter((p) => p.startsWith('download'))).toHaveLength(1);
  expect(drive.aperturas()).toBe(1);
  // Ni el Drive del servidor ni su enlace.
  expect(pedidas.filter((r) => r.includes('drive-files'))).toEqual([]);
  expect(document.body.textContent).not.toContain('del-servidor.pdf');
});

test('si el Drive de la bóveda pide volver a entrar, el selector lo dice', async () => {
  const drive = driveDeLaBovedaFalso(driveFalso(), {
    abrir: () => Promise.reject(new PqVaultError('signin')),
  });
  await redactor(true, drive);
  await opcionesDeAdjuntar();
  await abrirSelectorDeDrive();
  await hastaQue(() => document.body.textContent?.includes('Vuelve a entrar en Sytue ID') ?? false);
  expect(pedidas.filter((r) => r.includes('drive-files'))).toEqual([]);
});

test('con el Drive de la persona aún en el servidor, o sin bóveda, el selector de siempre', async () => {
  for (const [enBoveda, drive] of [
    [true, driveDeLaBovedaFalso(driveFalso(), { enBoveda: false })],
    [false, null],
  ] as const) {
    pedidas = [];
    const h = await redactor(enBoveda, drive);
    expect(await opcionesDeAdjuntar()).toEqual(['Adjuntar del equipo', 'Adjuntar de Drive']);
    await abrirSelectorDeDrive();
    await hastaQue(() => filaDelSelector('del-servidor.pdf') !== undefined);
    expect(pedidas.filter((r) => r.includes('drive-files'))).toHaveLength(1);
    expect(drive?.aperturas() ?? 0).toBe(0);
    render(null, h);
    document.body.innerHTML = '';
  }
});
