/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo nuevo de la lista, el lote y el lateral, usado en la app entera: mover y deshacer una
 * selección, saltar con «g l», buscar solo en la carpeta, lo guardado con nombre, los
 * remitentes importantes, los recordatorios, limpiar una búsqueda vacía, el cartel de sin
 * conexión y el recuento de Programados. Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import type { SytueUser } from '@sytue/auth';
import { es } from '../i18n/messages/es.js';

const ORIGEN = 'https://sytue.test/mail/';
if (typeof document === 'undefined') GlobalRegistrator.register({ url: ORIGEN });
else (window as unknown as { happyDOM?: { setURL: (u: string) => void } }).happyDOM?.setURL(ORIGEN);
process.env.BASE_URL ??= '/mail/';
(globalThis as { IntersectionObserver?: unknown }).IntersectionObserver ??= class {
  observe(): void {}
  disconnect(): void {}
};

const { catalogs } = await import('@sytue/i18n');
const { I18nProvider } = await import('@sytue/i18n/preact');
const { ToastProvider } = await import('@sytue/ui');
const { MailApp } = await import('./MailApp.js');

const hosts: HTMLElement[] = [];
const fetchOriginal = globalThis.fetch;
let peticiones: { ruta: string; consulta: URLSearchParams; cuerpo: Record<string, unknown> }[] = [];
let programados = 2;
/** La red se fue: todo lo que se pide falla. */
let sinRed = false;

function correo(id: string, hora: number, de = 'ana@ejemplo.eu', mailboxId = 'in') {
  return {
    id,
    threadId: `h-${id}`,
    mailboxId,
    subject: `Asunto ${id}`,
    from: [{ email: de }],
    to: [{ email: 'yo@ejemplo.eu' }],
    cc: [],
    preview: `Extracto ${id}`,
    receivedAt: `2026-11-05T${String(hora).padStart(2, '0')}:00:00Z`,
    keywords: { $seen: true },
    hasAttachment: false,
  };
}
const RECIBIDOS = [correo('a', 12), correo('b', 11, 'luis@ejemplo.eu'), correo('c', 10)];
const ARCHIVADO = correo('viejo', 1, 'ana@ejemplo.eu', 'ar');

beforeEach(() => {
  peticiones = [];
  programados = 2;
  sinRed = false;
  localStorage.clear();
  globalThis.fetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = new URL(String(input), ORIGEN);
    const ruta = url.pathname.replace(/^\/mail(?=\/)/, '');
    if (sinRed && ruta.startsWith('/api/')) throw new TypeError('Failed to fetch');
    const cuerpo = init?.body ? JSON.parse(String(init.body)) : {};
    peticiones.push({ ruta, consulta: url.searchParams, cuerpo });
    const buscado = url.searchParams.get('q') ?? '';
    const respuestas: Record<string, unknown> = {
      '/api/mailboxes': {
        mailboxes: [
          { id: 'in', name: 'Inbox', role: 'inbox', unreadEmails: 0, totalEmails: 3 },
          { id: 'dr', name: 'Drafts', role: 'drafts', unread: 0 },
          { id: 'se', name: 'Sent', role: 'sent', unread: 0 },
          { id: 'ar', name: 'Archive', role: 'archive', unread: 0 },
          { id: 'cl', name: 'Clientes', unread: 0 },
        ],
      },
      '/api/emails': {
        emails: url.searchParams.get('mailboxId') === 'in' ? RECIBIDOS : [],
        nextCursor: '',
      },
      '/api/search': {
        emails: buscado.includes('nada') ? [] : [RECIBIDOS[0], ARCHIVADO],
        total: buscado.includes('nada') ? 0 : 2,
      },
      '/api/thread': {
        emails: [...RECIBIDOS, ARCHIVADO].filter(
          (e) => e.threadId === url.searchParams.get('threadId'),
        ),
      },
      '/api/scheduled': {
        scheduled: Array.from({ length: programados }, (_, i) => ({
          id: `p${i}`,
          from: 'yo@ejemplo.eu',
          recipients: ['ana@ejemplo.eu'],
          subject: `Programado ${i}`,
          releaseAt: '2027-01-02T08:00:00Z',
          createdAt: '2026-12-01T08:00:00Z',
        })),
        nextCursor: '',
      },
      '/api/batch': { ok: true, moved: 2, updated: 2, trashed: 2 },
      '/api/changes': { changed: [], destroyed: [], state: 's1', hasMore: false },
      '/api/body': { text: 'Hola' },
      '/api/signature': { signature: '' },
      '/api/undo-send': { seconds: 10 },
      '/api/reading-prefs': { autoAdvance: 'older', swipeRight: 'archive', swipeLeft: 'trash' },
      '/api/trusted-senders': { senders: [] },
      '/api/labels': { labels: [{ id: 'l1', name: 'Facturas', color: 'blue' }] },
    };
    const vacio = { items: [], aliases: [], sharedMailboxes: [], primary: '' };
    return Response.json(respuestas[ruta] ?? vacio);
  }) as typeof fetch;
});

afterEach(() => {
  globalThis.fetch = fetchOriginal;
  Object.defineProperty(navigator, 'onLine', { value: true, configurable: true });
  for (const h of hosts.splice(0)) {
    render(null, h);
    h.remove();
  }
  document.body.innerHTML = '';
  window.history.replaceState(null, '', '/mail/');
});

async function hasta(listo: () => boolean, que: string): Promise<void> {
  for (let i = 0; i < 300 && !listo(); i++) await new Promise((r) => setTimeout(r, 10));
  if (!listo()) throw new Error(`${que} no se cumplió a tiempo: ${document.body.textContent}`);
}
const pausa = (ms = 30): Promise<void> => new Promise((r) => setTimeout(r, ms));

const usuario = { sub: 'u', email: 'yo@ejemplo.eu', name: 'Yo', roles: [] } as unknown as SytueUser;
const clave = (base: string): string => `sytue.mail.${base}:${usuario.tenant ?? ''}:${usuario.id}`;
const guardado = (base: string): unknown => JSON.parse(localStorage.getItem(clave(base)) ?? 'null');

async function montar(espera = 'Asunto a'): Promise<HTMLElement> {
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
  await hasta(() => dice(espera), 'cargar la lista');
  await pausa();
  return host;
}

const dice = (texto: string): boolean => document.body.textContent?.includes(texto) ?? false;
const botones = (texto: string): HTMLElement[] =>
  [...document.querySelectorAll<HTMLElement>('button, [role="menuitem"], [role="option"]')].filter(
    (b) => b.getAttribute('aria-label') === texto || b.textContent?.trim() === texto,
  );
async function pulsar(texto: string): Promise<void> {
  await hasta(() => botones(texto).length > 0, `el botón «${texto}»`);
  botones(texto).at(-1)!.click();
  await pausa();
}
async function tecla(key: string): Promise<void> {
  document.body.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true }));
  await pausa(10);
}
async function marcar(id: string): Promise<void> {
  const nombre = es['list.selectConversation'].replace('{subject}', `Asunto ${id}`);
  await hasta(
    () => document.querySelector(`[aria-label="${nombre}"]`) !== null,
    `la casilla de ${id}`,
  );
  document.querySelector<HTMLElement>(`[aria-label="${nombre}"]`)!.click();
  await pausa(10);
}
async function buscar(texto: string): Promise<void> {
  const campo = document.querySelector<HTMLInputElement>(
    `input[aria-label="${es['list.searchLabel']}"]`,
  )!;
  campo.value = texto;
  campo.dispatchEvent(new Event('input', { bubbles: true }));
  await hasta(() => peticiones.some((p) => p.ruta === '/api/search'), 'buscar');
  await pausa(60);
}
const lotes = (): Record<string, unknown>[] =>
  peticiones.filter((p) => p.ruta === '/api/batch').map((p) => p.cuerpo);

test('mover la selección a una carpeta, y deshacerlo desde el aviso', async () => {
  await montar();
  await marcar('a');
  await marcar('b');
  await pulsar(es['batch.moveSelection']);
  await pulsar('Clientes');
  await hasta(() => lotes().length === 1, 'mover');
  expect(lotes()[0]).toMatchObject({ ids: ['a', 'b'], moveTo: 'cl' });
  expect(dice(es['triage.moved'].replace('{folder}', 'Clientes'))).toBe(true);
  await pulsar(es['compose.undo']);
  await hasta(() => lotes().length === 2, 'devolver');
  expect(lotes()[1]).toMatchObject({ ids: ['a', 'b'], moveTo: 'in' });
});

test('«g» y «l» abren «Ir a…», y Intro va a lo que se escribe', async () => {
  await montar();
  await tecla('g');
  await tecla('l');
  await hasta(
    () => dice(es['goTo.title']) || document.querySelector('[role="dialog"]') !== null,
    'abrir',
  );
  const campo = document.querySelector<HTMLInputElement>(
    `input[aria-label="${es['goTo.placeholder']}"]`,
  )!;
  campo.value = 'clie';
  campo.dispatchEvent(new Event('input', { bubbles: true }));
  await pausa();
  campo.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }));
  await hasta(
    () => peticiones.some((p) => p.ruta === '/api/emails' && p.consulta.get('mailboxId') === 'cl'),
    'abrir Clientes',
  );
});

test('buscar solo en la carpeta deja fuera lo de las demás', async () => {
  await montar();
  await buscar('asunto');
  await hasta(() => dice('Asunto viejo'), 'los resultados');
  await pulsar(es['list.scopeFolder'].replace('{folder}', 'Recibidos'));
  await hasta(() => !dice('Asunto viejo'), 'acotar');
  expect(dice('Asunto a')).toBe(true);
  await pulsar(es['list.scopeAll']);
  await hasta(() => dice('Asunto viejo'), 'volver a todo');
});

test('sin resultados, un botón limpia la búsqueda y vuelve a la carpeta', async () => {
  await montar();
  await buscar('nada');
  await hasta(() => dice('Sin resultados'), 'quedarse sin resultados');
  expect(dice('Asunto a')).toBe(false);
  await pulsar(es['list.clearSearch']);
  await hasta(() => dice('Asunto a'), 'volver');
});

test('una búsqueda guardada se llama como se quiera, y quitarla se deshace', async () => {
  localStorage.setItem(
    clave('busquedas'),
    JSON.stringify({ recientes: [], guardadas: ['from:ana is:unread'] }),
  );
  await montar();
  expect(botones('from:ana is:unread').length).toBeGreaterThan(0);
  await pulsar(es['savedSearch.actions'].replace('{name}', 'from:ana is:unread'));
  await pulsar(es['savedSearch.rename']);
  const campo = [...document.querySelectorAll<HTMLInputElement>('[role="dialog"] input')].at(-1)!;
  campo.value = 'Pendiente de Ana';
  campo.dispatchEvent(new Event('input', { bubbles: true }));
  await pausa(10);
  document
    .getElementById('nombre-de-busqueda')!
    .dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
  await hasta(() => botones('Pendiente de Ana').length > 0, 'renombrar');
  expect(guardado('nombresDeBusqueda')).toEqual({ 'from:ana is:unread': 'Pendiente de Ana' });
  await pulsar(es['savedSearch.actions'].replace('{name}', 'Pendiente de Ana'));
  await pulsar(es['list.removeSearch'].replace('{query}', 'Pendiente de Ana'));
  await hasta(() => botones('Pendiente de Ana').length === 0, 'quitarla');
  await pulsar(es['compose.undo']);
  await hasta(() => botones('Pendiente de Ana').length > 0, 'deshacerlo');
});

test('los importantes tienen su filtro, y solo si hay alguno', async () => {
  await montar();
  expect(botones(es['vip.filter'])).toEqual([]);
  render(null, hosts[0]!);
  localStorage.setItem(clave('importantes'), JSON.stringify(['luis@ejemplo.eu']));
  await montar();
  await pulsar(es['vip.filter']);
  await hasta(() => !dice('Asunto a'), 'filtrar');
  expect(dice('Asunto b')).toBe(true);
});

test('un recordatorio que ya toca se enseña, y quitarlo lo olvida', async () => {
  localStorage.setItem(
    clave('recordatorios'),
    JSON.stringify([
      { hilo: 'h-viejo', cuando: '2026-11-06T08:00:00.000Z' },
      { hilo: 'h-c', cuando: '2999-01-01T08:00:00.000Z' },
    ]),
  );
  await montar();
  await hasta(() => dice(es['remind.groupTitle']) && dice('Asunto viejo'), 'recordar');
  await pulsar(es['remind.removeNamed'].replace('{subject}', 'Asunto viejo'));
  await hasta(() => !dice('Asunto viejo'), 'quitarlo');
  expect(guardado('recordatorios')).toEqual([{ hilo: 'h-c', cuando: '2999-01-01T08:00:00.000Z' }]);
});

test('si la lista no carga porque no hay red, se dice eso y no «inténtalo de nuevo»', async () => {
  sinRed = true;
  Object.defineProperty(navigator, 'onLine', { value: false, configurable: true });
  await montar(catalogs.es['offline.status']);
  expect(dice(catalogs.es['offline.description'])).toBe(true);
  expect(dice(es['list.errorTitle'])).toBe(false);
  // Al volver la red se carga sola.
  sinRed = false;
  Object.defineProperty(navigator, 'onLine', { value: true, configurable: true });
  window.dispatchEvent(new Event('online'));
  await hasta(() => dice('Asunto a'), 'cargar al volver');
});

test('el lateral cuenta los programados', async () => {
  await montar();
  const programadosDelLateral = (): string =>
    [...document.querySelectorAll('nav button, nav a, aside button, aside a')]
      .map((b) => b.textContent ?? '')
      .find((x) => x.includes('Programados')) ?? '';
  await hasta(() => programadosDelLateral().includes('2'), 'contarlos');
});
