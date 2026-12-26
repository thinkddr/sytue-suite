/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Eliminar definitivamente en la papelera, y qué se dice cuando no se puede (ADR 0097).
 *
 * Con el correo en la bóveda, eliminar borra de verdad y puede no hacerse: por una
 * retención legal (el servicio da su texto), por una fusión, o solo en parte. Lo que no se
 * eliminó tiene que seguir en la lista y decirse; antes se quitaba todo de la vista y el
 * aviso contaba lo pedido, no lo hecho. Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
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
const { catalogs } = await import('@sytue/i18n');
const { ToastProvider } = await import('@sytue/ui');
const { MailApp } = await import('./MailApp.js');
const { recordarCarpeta } = await import('./carpetaRecordada.js');
const { PrivateMailApiContext } = await import('../client/privateMailApi.js');
const legacy = await import('../client/mailApi.js');
const { PqVaultError } = await import('@sytue/offline/vault');
const { es } = await import('../i18n/messages/es.js');
type PrivateMailApi = NonNullable<Parameters<typeof PrivateMailApiContext.Provider>[0]['value']>;

const usuario = {
  // Sin id, `MailApp` no monta la puerta y usa el API que se le da.
  id: '',
  email: 'yo@ejemplo.eu',
  name: 'Yo',
  roles: [],
} as unknown as SytueUser;
const RETENCION = 'Hay una retención legal sobre esta cuenta.';
const fetchOriginal = globalThis.fetch;
const hosts: HTMLElement[] = [];
let enPapelera: string[] = [];

/** Lo que llega de un puerto del núcleo que dijo que no: sin motivo propio, con el del anfitrión. */
const rechazo = (error: Error): Error =>
  Object.defineProperty(new Error('crypto_rejected'), 'hostFailure', {
    value: { method: 'storage.erase.objects', error },
  });

const correo = (id: string) => ({
  id,
  threadId: `h-${id}`,
  subject: `Asunto ${id}`,
  from: [{ email: 'ana@ejemplo.eu' }],
  to: [{ email: 'yo@ejemplo.eu' }],
  cc: [],
  preview: '',
  receivedAt: '2026-11-05T10:00:00Z',
  keywords: { $seen: true },
  hasAttachment: false,
});

beforeEach(() => {
  enPapelera = ['a', 'b'];
  localStorage.clear();
  recordarCarpeta(localStorage, usuario.id, usuario.tenant, {
    tipo: 'buzon',
    id: 'tr',
    rol: 'trash',
  });
  globalThis.fetch = (async (input: RequestInfo | URL) => {
    const url = new URL(String(input), ORIGEN);
    const cuerpo: Record<string, unknown> = {
      '/api/mailboxes': {
        mailboxes: [
          { id: 'in', name: 'Inbox', role: 'inbox', unreadEmails: 0, totalEmails: 0 },
          { id: 'tr', name: 'Trash', role: 'trash', unreadEmails: 0, totalEmails: 2 },
        ],
      },
      '/api/emails': {
        emails: url.searchParams.get('mailboxId') === 'tr' ? enPapelera.map(correo) : [],
        nextCursor: '',
      },
      '/api/changes': { changed: [], destroyed: [], state: 's1', hasMore: false },
      '/api/trusted-senders': { senders: [] },
      '/api/body': { text: 'Hola' },
    };
    const vacio = { items: [], labels: [], aliases: [], sharedMailboxes: [], primary: '' };
    return Response.json(cuerpo[url.pathname] ?? vacio);
  }) as typeof fetch;
});

afterEach(() => {
  globalThis.fetch = fetchOriginal;
  for (const h of hosts.splice(0)) {
    render(null, h);
    h.remove();
  }
  document.body.innerHTML = '';
});

async function hasta(listo: () => boolean, que: string): Promise<void> {
  for (let i = 0; i < 300 && !listo(); i++) await new Promise((r) => setTimeout(r, 10));
  if (!listo()) throw new Error(`no llegó a tiempo: ${que}`);
}
const filas = (): string[] =>
  [...document.querySelectorAll('[role="option"]')].map(
    (li) => /Asunto (\w)/.exec(li.textContent ?? '')?.[1] ?? '',
  );
const boton = (texto: string, dentro: ParentNode = document): HTMLButtonElement | undefined =>
  [...dentro.querySelectorAll<HTMLButtonElement>('button')].find(
    (b) => (b.getAttribute('aria-label') ?? b.textContent ?? '').trim() === texto,
  );
const dialogo = (): HTMLElement | null => document.querySelector<HTMLElement>('[role="dialog"]');
const avisos = (tono: string): string[] =>
  [...document.querySelectorAll(`[data-toast="${tono}"]`)].map((x) => x.textContent ?? '');

async function abrirPapelera(api: Partial<PrivateMailApi>): Promise<void> {
  const host = document.body.appendChild(document.createElement('div'));
  hosts.push(host);
  render(
    <I18nProvider locale="es">
      <ToastProvider>
        <PrivateMailApiContext.Provider value={{ ...legacy, ...api } as unknown as PrivateMailApi}>
          <MailApp
            user={usuario}
            hubBaseUrl="https://hub.example.eu"
            idBaseUrl="https://id.example.eu"
            locale="es"
          />
        </PrivateMailApiContext.Provider>
      </ToastProvider>
    </I18nProvider>,
    host,
  );
  await hasta(() => filas().length === 2, 'la papelera');
}

/** Pulsa «Vaciar carpeta» y confirma. */
async function vaciar(): Promise<void> {
  await hasta(() => boton(es['purge.emptyFolder']) !== undefined, 'el botón de vaciar');
  boton(es['purge.emptyFolder'])!.click();
  await hasta(() => dialogo() !== null, 'la confirmación');
  boton(es['purge.emptyFolder'], dialogo()!)!.click();
}

/** Marca todo lo de la lista, pulsa «Eliminar definitivamente» y confirma. */
async function eliminarLaSeleccion(): Promise<void> {
  const casillas = () =>
    ['a', 'b'].map((id) =>
      document.querySelector<HTMLElement>(
        `[aria-label="${es['list.selectConversation'].replace('{subject}', `Asunto ${id}`)}"]`,
      ),
    );
  await hasta(() => casillas().every(Boolean), 'las casillas');
  for (const casilla of casillas()) casilla!.click();
  await hasta(() => boton(es['action.purge']) !== undefined, 'el botón de eliminar');
  boton(es['action.purge'])!.click();
  await hasta(() => dialogo() !== null, 'la confirmación');
  boton(es['purge.confirm'], dialogo()!)!.click();
}

test('vaciar la papelera la vacía de una vez y cuenta lo eliminado', async () => {
  const pedidas: string[] = [];
  await abrirPapelera({
    emptyMailbox: async (id) => {
      pedidas.push(id);
      enPapelera = [];
      return { deleted: 2, failed: 0 };
    },
  });
  await vaciar();
  await hasta(() => avisos('success').length > 0, 'el aviso');
  expect(pedidas).toEqual(['tr']);
  expect(avisos('success')[0]).toContain('Carpeta vaciada: 2 mensajes borrados');
  await hasta(() => filas().length === 0, 'la lista vacía');
});

test('si parte no se pudo eliminar, sigue en la lista y se dice cuántos sí', async () => {
  await abrirPapelera({
    emptyMailbox: async () => {
      enPapelera = ['b'];
      return { deleted: 1, failed: 1 };
    },
  });
  await vaciar();
  await hasta(() => avisos('danger').length > 0, 'el aviso');
  expect(avisos('danger')[0]).toContain(es['purge.emptyFailed']);
  expect(avisos('danger')[0]).toContain('Mensaje eliminado');
  expect(avisos('success')).toEqual([]);
  await hasta(() => filas().join() === 'b', 'lo que queda');
});

test('con una retención legal no se quita nada y se lee el motivo del servicio', async () => {
  const pedidas: string[][] = [];
  const negar = () => Promise.reject(rechazo(new PqVaultError('held', RETENCION)));
  await abrirPapelera({
    emptyMailbox: negar,
    purgeEmails: (ids) => {
      pedidas.push(ids);
      return negar();
    },
  });
  await vaciar();
  await hasta(() => avisos('danger').some((x) => x.includes(RETENCION)), 'el motivo al vaciar');
  expect(avisos('danger')[0]).toContain(es['purge.emptyFailed']);
  expect(filas()).toEqual(['a', 'b']);
  boton(es['common.cancel'], dialogo() ?? document)?.click();
  await hasta(() => dialogo() === null, 'cerrar la confirmación');

  await eliminarLaSeleccion();
  await hasta(() => avisos('danger').some((x) => x.includes(es['purge.failed'])), 'el aviso');
  expect(avisos('danger').find((x) => x.includes(es['purge.failed']))).toContain(RETENCION);
  expect(pedidas).toEqual([['a', 'b']]);
  expect(filas()).toEqual(['a', 'b']);
});

test('una selección que se elimina a medias no se da por hecha: lo que queda sigue en la lista', async () => {
  await abrirPapelera({
    purgeEmails: async () => {
      enPapelera = ['b'];
      return { deleted: 1, failed: 1 };
    },
  });
  await eliminarLaSeleccion();
  await hasta(() => avisos('danger').some((x) => x.includes(es['purge.failed'])), 'el aviso');
  expect(avisos('danger')[0]).toContain('Mensaje eliminado');
  expect(avisos('success')).toEqual([]);
  await hasta(() => filas().join() === 'b', 'lo que queda');
});

test('durante una fusión se avisa como la puerta, sin rojo', async () => {
  await abrirPapelera({ emptyMailbox: () => Promise.reject(rechazo(new PqVaultError('merging'))) });
  await vaciar();
  await hasta(
    () => avisos('info').some((x) => x.includes(catalogs.es['vault.releaseMerging'])),
    'el aviso',
  );
  expect(avisos('danger')).toEqual([]);
  expect(filas()).toEqual(['a', 'b']);
});
