/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Con el buzón en la bóveda, archivar, marcar o etiquetar escriben en ella, y una
 * fusión de la organización cierra esas escrituras hasta que acaba (503
 * `private_storage_admission_closed` → `PqVaultError('merging')`). No es un fallo del
 * cambio: la lista vuelve a como estaba y se dice como la puerta, sin rojo, para
 * repetirlo cuando acabe. Ejecutar: `bun test`.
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
const { PrivateMailApiContext } = await import('../client/privateMailApi.js');
const legacy = await import('../client/mailApi.js');
const { PqVaultError } = await import('@sytue/offline/vault');
const { es } = await import('../i18n/messages/es.js');
type PrivateMailApi = NonNullable<Parameters<typeof PrivateMailApiContext.Provider>[0]['value']>;

const FUSION = catalogs.es['vault.releaseMerging'];
const hosts: HTMLElement[] = [];
const fetchOriginal = globalThis.fetch;

function correo(id: string, hora: number) {
  return {
    id,
    threadId: `h-${id}`,
    subject: `Asunto ${id}`,
    from: [{ email: 'ana@ejemplo.eu' }],
    to: [{ email: 'yo@ejemplo.eu' }],
    cc: [],
    preview: `Texto ${id}`,
    receivedAt: `2026-11-05T${String(hora).padStart(2, '0')}:00:00Z`,
    keywords: { $seen: true },
    hasAttachment: false,
  };
}

beforeEach(() => {
  globalThis.fetch = (async (input: RequestInfo | URL) => {
    const url = new URL(String(input), ORIGEN);
    const cuerpo: Record<string, unknown> = {
      '/api/mailboxes': {
        mailboxes: [
          { id: 'in', name: 'Inbox', role: 'inbox', unread: 0, totalEmails: 2 },
          { id: 'ar', name: 'Archive', role: 'archive', unread: 0 },
        ],
      },
      '/api/emails':
        url.searchParams.get('mailboxId') === 'in'
          ? { emails: [correo('a', 12), correo('b', 11)], nextCursor: '' }
          : { emails: [], nextCursor: '' },
      '/api/changes': { changed: [], destroyed: [], state: 's1', hasMore: false },
      '/api/reading-prefs': { autoAdvance: 'list', swipeRight: 'archive', swipeLeft: 'trash' },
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

async function hasta(listo: () => boolean): Promise<void> {
  for (let i = 0; i < 300 && !listo(); i++) await new Promise((r) => setTimeout(r, 10));
  if (!listo()) throw new Error('la condición no se cumplió a tiempo');
}

const usuario = { sub: 'u', email: 'yo@ejemplo.eu', name: 'Yo', roles: [] } as unknown as SytueUser;

const fila = (host: HTMLElement, id: string): HTMLElement | undefined =>
  [...host.querySelectorAll<HTMLElement>('[role="option"]')].find((li) =>
    li.textContent?.includes(`Asunto ${id}`),
  );
const archivarEnLector = (host: HTMLElement): HTMLButtonElement | undefined =>
  [...host.querySelectorAll<HTMLButtonElement>('button[aria-label="Archivar"]')].find(
    (b) => !b.closest('[role="option"]'),
  );
const avisos = (tono: string): string[] =>
  [...document.querySelectorAll(`[data-toast="${tono}"]`)].map((x) => x.textContent ?? '');

// VISTO EN ROJO (2026-12-14), sobre la app anterior: «la condición no se cumplió a
// tiempo» esperando el texto de la puerta; en pantalla, un aviso `danger` «No se pudo
// mover a Archivo».
test('archivar durante una fusión devuelve la fila y se avisa como la puerta, sin rojo', async () => {
  const pedidas: string[][] = [];
  const api = {
    ...legacy,
    batchMove: (ids: string[]) => {
      pedidas.push(ids);
      return Promise.reject(new PqVaultError('merging'));
    },
  } as unknown as PrivateMailApi;
  const host = document.body.appendChild(document.createElement('div'));
  hosts.push(host);
  render(
    <I18nProvider locale="es">
      <ToastProvider>
        <PrivateMailApiContext.Provider value={api}>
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
  await hasta(() => fila(host, 'b') !== undefined);
  fila(host, 'b')?.click();
  await hasta(() => archivarEnLector(host) !== undefined);
  archivarEnLector(host)?.click();
  await hasta(() => avisos('info').some((x) => x.includes(FUSION)));
  expect(pedidas).toEqual([['b']]);
  expect(avisos('danger')).toEqual([]);
  await hasta(() => fila(host, 'b') !== undefined);
});

// Archivar sale bien y la fusión empieza antes del «Deshacer»: devolverlo no puede
// escribir en la bóveda. Se dice como la puerta, sin rojo, con debajo lo que sigue
// igual (no se devolvió). Antes `deshacerMovimiento` se tragaba el porqué y el aviso
// era «No se pudo devolver a donde estaba» en rojo.
//
// VISTO EN ROJO (2026-12-14), sobre la app anterior: «la condición no se cumplió a
// tiempo» esperando el texto de la puerta; en pantalla, un aviso `danger` «No se pudo
// devolver a donde estaba».
test('deshacer un archivado cuando ya ha empezado una fusión se avisa como la puerta, sin rojo', async () => {
  const pedidas: [string[], string][] = [];
  const api = {
    ...legacy,
    batchMove: (ids: string[], carpeta: string) => {
      pedidas.push([ids, carpeta]);
      // El archivado llega; el «Deshacer», ya con la organización cerrada, no.
      return pedidas.length === 1
        ? Promise.resolve({ ok: true })
        : Promise.reject(new PqVaultError('merging'));
    },
  } as unknown as PrivateMailApi;
  const host = document.body.appendChild(document.createElement('div'));
  hosts.push(host);
  render(
    <I18nProvider locale="es">
      <ToastProvider>
        <PrivateMailApiContext.Provider value={api}>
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
  await hasta(() => fila(host, 'b') !== undefined);
  fila(host, 'b')?.click();
  await hasta(() => archivarEnLector(host) !== undefined);
  archivarEnLector(host)?.click();
  const deshacer = (): HTMLButtonElement | undefined =>
    [...document.querySelectorAll<HTMLButtonElement>('[data-toast="success"] button')].find(
      (b) => b.textContent?.trim() === es['compose.undo'],
    );
  await hasta(() => deshacer() !== undefined);
  deshacer()?.click();
  await hasta(() => avisos('info').some((x) => x.includes(FUSION)));
  expect(pedidas).toEqual([
    [['b'], 'ar'],
    [['b'], 'in'],
  ]);
  expect(avisos('info').find((x) => x.includes(FUSION))).toContain(es['error.undoMove']);
  expect(avisos('danger')).toEqual([]);
});

// El otro lado de la misma puerta: si el «Deshacer» falla por otra cosa que una
// fusión, sí es un fallo, y el mensaje sigue donde se archivó. Eso se dice en rojo;
// decirlo como la puerta haría creer que basta con esperar.
//
// VISTO EN ROJO (2026-12-14), cambiando a mano el tono de `avisarDeshecho` a `info`:
// «la condición no se cumplió a tiempo» esperando el aviso `danger`.
test('deshacer un archivado que falla por otra cosa se dice en rojo', async () => {
  const pedidas: [string[], string][] = [];
  const api = {
    ...legacy,
    batchMove: (ids: string[], carpeta: string) => {
      pedidas.push([ids, carpeta]);
      return pedidas.length === 1
        ? Promise.resolve({ ok: true })
        : Promise.reject(new Error('sin red'));
    },
  } as unknown as PrivateMailApi;
  const host = document.body.appendChild(document.createElement('div'));
  hosts.push(host);
  render(
    <I18nProvider locale="es">
      <ToastProvider>
        <PrivateMailApiContext.Provider value={api}>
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
  await hasta(() => fila(host, 'b') !== undefined);
  fila(host, 'b')?.click();
  await hasta(() => archivarEnLector(host) !== undefined);
  archivarEnLector(host)?.click();
  const deshacer = (): HTMLButtonElement | undefined =>
    [...document.querySelectorAll<HTMLButtonElement>('[data-toast="success"] button')].find(
      (b) => b.textContent?.trim() === es['compose.undo'],
    );
  await hasta(() => deshacer() !== undefined);
  deshacer()?.click();
  await hasta(() => avisos('danger').some((x) => x.includes(es['error.undoMove'])));
  expect(pedidas).toEqual([
    [['b'], 'ar'],
    [['b'], 'in'],
  ]);
  expect(avisos('info').some((x) => x.includes(FUSION))).toBe(false);
});
