/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Mail montado se abre en la última carpeta elegida y no siempre en Recibidos: la que
 * se elige se guarda en este dispositivo, y la de una cuenta externa espera al resumen
 * de las cuentas en vez de pedir Recibidos para nada. Los casos de qué se abre con qué
 * guardado están en `carpeta-recordada.test.ts`. Ejecutar: `bun test`.
 *
 * VISTO EN ROJO (2026-12-21): con la carga inicial eligiendo siempre Recibidos, como
 * antes, la primera lista que se pedía era la de `in`, y «g t» no guardaba nada.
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
const { ToastProvider } = await import('@sytue/ui');
const { MailApp } = await import('./MailApp.js');
const { leerCarpetaRecordada, recordarCarpeta } = await import('./carpetaRecordada.js');

const usuario = {
  id: '',
  sub: 'u',
  email: 'yo@ejemplo.eu',
  name: 'Yo',
  roles: [],
} as unknown as SytueUser;

const hosts: HTMLElement[] = [];
const fetchOriginal = globalThis.fetch;
/** Cada GET, con su consulta, en el orden en que se pidió. */
let pedidas: string[] = [];
/** Lo que contesta el resumen de las cuentas externas: null, un 502. */
let resumen: unknown = { items: [] };

beforeEach(() => {
  localStorage.clear();
  pedidas = [];
  resumen = { items: [] };
  globalThis.fetch = (async (input: RequestInfo | URL) => {
    const url = new URL(String(input), ORIGEN);
    pedidas.push(`${url.pathname}${url.search}`);
    const json = (cuerpo: unknown, status = 200) =>
      new Response(JSON.stringify(cuerpo), {
        status,
        headers: { 'content-type': 'application/json' },
      });
    if (url.pathname === '/mail/api/external-mail/summary')
      return resumen === null ? json({ error: 'upstream' }, 502) : json(resumen);
    const cuerpo: Record<string, unknown> = {
      '/api/mailboxes': {
        mailboxes: [
          { id: 'in', name: 'Inbox', role: 'inbox', unreadEmails: 0, totalEmails: 0 },
          { id: 'sent', name: 'Sent', role: 'sent', unreadEmails: 0, totalEmails: 0 },
          { id: 'fact', name: 'Facturas', unreadEmails: 0, totalEmails: 0 },
        ],
      },
      '/api/emails': { emails: [], nextCursor: '' },
      '/api/changes': { changed: [], destroyed: [], state: 's1', hasMore: false },
      '/mail/api/external-mail/gmail/messages': { items: [], cursor: '' },
    };
    const vacio = { items: [], labels: [], aliases: [], sharedMailboxes: [], primary: '' };
    return json(cuerpo[url.pathname] ?? vacio);
  }) as typeof fetch;
});

afterEach(() => {
  globalThis.fetch = fetchOriginal;
  for (const h of hosts.splice(0)) {
    render(null, h);
    h.remove();
  }
});

async function hasta(listo: () => boolean): Promise<void> {
  for (let i = 0; i < 300 && !listo(); i++) await new Promise((r) => setTimeout(r, 10));
  if (!listo()) throw new Error(`la condición no se cumplió a tiempo: ${pedidas.join(' · ')}`);
}

function montar(): void {
  const host = document.createElement('div');
  document.body.appendChild(host);
  hosts.push(host);
  render(
    <I18nProvider locale="es">
      <ToastProvider>
        <MailApp
          user={usuario}
          hubBaseUrl="https://hub.example.eu"
          idBaseUrl="https://id.example.eu"
          locale="es"
        />
      </ToastProvider>
    </I18nProvider>,
    host,
  );
}

const listas = (): string[] => pedidas.filter((p) => p.startsWith('/api/emails?'));
const guardada = () => leerCarpetaRecordada(localStorage, usuario.id, usuario.tenant);
const tecla = (key: string) =>
  document.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true }));

test('se abre en la carpeta guardada y no pide Recibidos', async () => {
  recordarCarpeta(localStorage, usuario.id, usuario.tenant, { tipo: 'buzon', id: 'fact' });
  montar();
  await hasta(() => listas().length > 0);
  expect(listas()[0]).toContain('mailboxId=fact');
  expect(listas().some((p) => p.includes('mailboxId=in'))).toBe(false);
});

test('ir a otra carpeta la guarda para la próxima vez', async () => {
  montar();
  await hasta(() => listas().some((p) => p.includes('mailboxId=in')));
  tecla('g');
  tecla('t');
  await hasta(() => listas().some((p) => p.includes('mailboxId=sent')));
  expect(guardada()).toEqual({ tipo: 'buzon', id: 'sent', rol: 'sent' });
});

test('una carpeta de una cuenta externa espera al resumen y se abre sin pasar por Recibidos', async () => {
  resumen = {
    items: [
      {
        instance_id: 'gmail',
        provider: 'gmail',
        name: 'ana@gmail.com',
        address: 'ana@gmail.com',
        connected: true,
        services: ['mail'],
        state: 'ok',
        capabilities: { read: true, send: true, actions: true, attachments: true },
        folders: [
          { id: 'INBOX', name: 'INBOX', role: 'inbox' },
          { id: 'Label_1', name: 'Viajes' },
        ],
      },
    ],
  };
  const vista = { tipo: 'carpeta', cuenta: 'gmail', carpeta: 'Label_1' } as const;
  recordarCarpeta(localStorage, usuario.id, usuario.tenant, vista);
  montar();
  await hasta(() => pedidas.some((p) => p.startsWith('/mail/api/external-mail/gmail/messages')));
  expect(pedidas.find((p) => p.includes('/gmail/messages'))).toContain('folder=Label_1');
  expect(listas()).toEqual([]);
  expect(guardada()).toEqual(vista);
});

test('si el resumen no contesta, Recibidos, sin olvidar la carpeta guardada', async () => {
  resumen = null;
  const vista = { tipo: 'carpeta', cuenta: 'gmail', carpeta: 'Label_1' } as const;
  recordarCarpeta(localStorage, usuario.id, usuario.tenant, vista);
  montar();
  await hasta(() => listas().length > 0);
  expect(listas()[0]).toContain('mailboxId=in');
  expect(guardada()).toEqual(vista);
});
