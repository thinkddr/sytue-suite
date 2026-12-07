/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Deshacer el envío» y «Lectura» con el correo EN LA BÓVEDA. El servicio de correo
 * contesta «congelado» a `/api/undo-send` y `/api/reading-prefs` de un buzón en la
 * bóveda (`guardLegacyPrivateMail`), así que esas filas de Ajustes se veían y no hacían
 * nada: el selector se quedaba deshabilitado, el envío usaba siempre 10 s y el
 * auto-avance era siempre el de por defecto. Ahora se guardan en este dispositivo
 * (`client/ajustesDelDispositivo.ts`, decidido el 2026-12-06) y las filas lo dicen.
 *
 * Y «Deshacer» con la bóveda reabre el borrador que el núcleo devuelve al cancelar, con
 * sus adjuntos, en vez de una copia de texto sin ellos. Ejecutar: `bun test`.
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
const legacyMailApi = await import('../client/mailApi.js');
const { CorreoEnBovedaContext, PrivateMailApiContext } =
  await import('../client/privateMailApi.js');
const { ajustesDelDispositivo } = await import('../client/ajustesDelDispositivo.js');
type PrivateMailApi = NonNullable<Parameters<typeof PrivateMailApiContext.Provider>[0]['value']>;
type SendInput = Parameters<PrivateMailApi['sendEmail']>[0];

const hosts: HTMLElement[] = [];
const fetchOriginal = globalThis.fetch;
let pedidas: Record<string, number> = {};
const escritas: { ruta: string; cuerpo: unknown }[] = [];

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
  pedidas = {};
  escritas.length = 0;
  localStorage.clear();
  globalThis.fetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = new URL(String(input), ORIGEN);
    const ruta = url.pathname;
    pedidas[ruta] = (pedidas[ruta] ?? 0) + 1;
    if (init?.method && init.method !== 'GET')
      escritas.push({ ruta, cuerpo: init.body ? JSON.parse(String(init.body)) : null });
    const cuerpo: Record<string, unknown> = {
      '/api/mailboxes': {
        mailboxes: [
          { id: 'in', name: 'Inbox', role: 'inbox', unread: 0, totalEmails: 3 },
          { id: 'dr', name: 'Drafts', role: 'drafts', unread: 0 },
          { id: 'ar', name: 'Archive', role: 'archive', unread: 0 },
        ],
      },
      // La lista llega de la más reciente a la más antigua.
      '/api/emails':
        url.searchParams.get('mailboxId') === 'in'
          ? { emails: [correo('a', 12), correo('b', 11), correo('c', 10)], nextCursor: '' }
          : { emails: [], nextCursor: '' },
      '/api/changes': { changed: [], destroyed: [], state: 's1', hasMore: false },
      '/api/batch': { moved: 1 },
      '/api/body': { text: 'Hola' },
      '/api/vacation': { enabled: false, subject: '', body: '' },
      '/api/signature': { signature: '' },
      '/api/undo-send': { seconds: 10 },
      '/api/reading-prefs': { autoAdvance: 'older', swipeRight: 'archive', swipeLeft: 'trash' },
      '/api/trusted-senders': { senders: [] },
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

// Sin `id`, MailApp se monta sin la puerta de la bóveda (que pediría una de verdad) y el
// API de la bóveda es el que da el contexto.
const usuario = { sub: 'u', email: 'yo@ejemplo.eu', name: 'Yo', roles: [] } as unknown as SytueUser;
/** Lo de este dispositivo para esa misma persona, como lo lee MailApp. */
const delDispositivo = () => ajustesDelDispositivo(localStorage, usuario.id, usuario.tenant);

interface Boveda {
  api: PrivateMailApi;
  enviados: SendInput[];
  canceladas: string[];
  leidos: string[];
  descartados: string[];
}

/**
 * La bóveda de mentira: lo que no se toca aquí va por el API de siempre (que en estas
 * pruebas contesta la lista), y lo que importa la cuenta cada test.
 */
function bovedaFalsa(): Boveda {
  const b: Boveda = {
    api: null as unknown as PrivateMailApi,
    enviados: [],
    canceladas: [],
    leidos: [],
    descartados: [],
  };
  b.api = {
    ...legacyMailApi,
    sendEmail: async (input: SendInput) => {
      b.enviados.push(input);
      return { ok: true, id: `op${b.enviados.length}`, status: 'queued' };
    },
    // Cancelar devuelve el mensaje a Borradores y dice cuál es, como el núcleo.
    cancelScheduled: async (id: string) => {
      b.canceladas.push(id);
      return { canceled: true, draftId: `outgoing_${id}` };
    },
    readDraft: async (id: string) => {
      b.leidos.push(id);
      return {
        to: 'luis@example.com',
        cc: '',
        subject: 'Hola',
        textBody: 'Te mando la factura',
        htmlBody: '<p>Te mando la <b>factura</b></p>',
        attachments: [{ name: 'factura.pdf', type: 'application/pdf', contentBase64: 'JVBERg==' }],
      };
    },
    deleteDraft: async (id: string) => {
      b.descartados.push(id);
      return { ok: true };
    },
  } as unknown as PrivateMailApi;
  return b;
}

function montar(boveda: Boveda | null): HTMLElement {
  const host = document.createElement('div');
  document.body.appendChild(host);
  hosts.push(host);
  const app = (
    <MailApp
      user={usuario}
      hubBaseUrl="https://hub.example.eu"
      idBaseUrl="https://id.example.eu"
      locale="es"
    />
  );
  render(
    <I18nProvider locale="es">
      <ToastProvider>
        <CorreoEnBovedaContext.Provider value={boveda !== null}>
          {boveda ? (
            <PrivateMailApiContext.Provider value={boveda.api}>
              {app}
            </PrivateMailApiContext.Provider>
          ) : (
            app
          )}
        </CorreoEnBovedaContext.Provider>
      </ToastProvider>
    </I18nProvider>,
    host,
  );
  return host;
}

function delLateral(host: HTMLElement, texto: string): HTMLElement | null {
  const nav = host.querySelector('nav');
  return (
    [...(nav?.querySelectorAll<HTMLElement>('button, a') ?? [])].find(
      (b) => b.textContent?.trim() === texto,
    ) ?? null
  );
}

const fila = (host: HTMLElement, ajuste: string): HTMLElement | null =>
  host.querySelector<HTMLElement>(`[data-ajuste="${ajuste}"]`);
const selector = (host: HTMLElement, ajuste: string): HTMLSelectElement | null =>
  fila(host, ajuste)?.querySelector('select') ?? null;

function elegir(sel: HTMLSelectElement, valor: string): void {
  sel.value = valor;
  sel.dispatchEvent(new Event('change', { bubbles: true }));
}

async function abrirAjustes(host: HTMLElement): Promise<void> {
  await hasta(() => delLateral(host, 'Ajustes') !== null);
  delLateral(host, 'Ajustes')?.click();
  await hasta(() => fila(host, 'undo-send') !== null);
}

const botonDelDialogo = (texto: string): HTMLButtonElement | undefined =>
  [...document.querySelectorAll<HTMLButtonElement>('[role="dialog"] button')].find(
    (b) => b.textContent?.trim() === texto,
  );
const botonDelAviso = (texto: string): HTMLButtonElement | undefined =>
  [...document.querySelectorAll<HTMLButtonElement>('button')].find(
    (b) => b.textContent?.trim() === texto && !b.closest('[role="dialog"]'),
  );

// VISTO EN ROJO (2026-12-06), con `ajustesDeEnvioYLectura` devolviendo las de la cuenta
// también con la bóveda: el selector no llegó a enseñar el 20 del dispositivo («la
// condición no se cumplió a tiempo»). Y con la insignia quitada en `MailSettings`
// (`enEsteDispositivo` siempre null): la fila decía «Deshacer el envíoCuánto tiempo…»,
// sin «En este dispositivo».
test('con la bóveda, la ventana de deshacer se lee y se guarda en este dispositivo y lo dice', async () => {
  await delDispositivo().saveUndoSend(20);
  const host = montar(bovedaFalsa());
  await abrirAjustes(host);
  await hasta(() => selector(host, 'undo-send')?.value === '20');
  expect(selector(host, 'undo-send')?.disabled).toBe(false);
  expect(fila(host, 'undo-send')?.textContent).toContain('En este dispositivo');

  elegir(selector(host, 'undo-send')!, '30');
  await hasta(() => document.body.textContent?.includes('Ventana de deshacer guardada') ?? false);
  expect(await delDispositivo().getUndoSend()).toBe(30);
  // Ni se lee ni se escribe en el servicio, que con la bóveda contesta «congelado».
  expect(pedidas['/api/undo-send']).toBeUndefined();
});

// VISTO EN ROJO (2026-12-06), con `enEsteDispositivo` puesto también sin la bóveda: la
// fila de la cuenta decía «Deshacer el envíoEn este dispositivo…».
test('sin la bóveda, la ventana de deshacer es de la cuenta y la fila no dice nada del dispositivo', async () => {
  const host = montar(null);
  await abrirAjustes(host);
  await hasta(() => selector(host, 'undo-send')?.value === '10');
  expect(pedidas['/api/undo-send']).toBeGreaterThan(0);
  expect(fila(host, 'undo-send')?.textContent).not.toContain('En este dispositivo');
  expect(fila(host, 'auto-advance')?.textContent).not.toContain('En este dispositivo');
});

// VISTO EN ROJO (2026-12-06), con `ajustesDeEnvioYLectura` devolviendo las de la cuenta
// también con la bóveda: el envío salió con `undoSeconds: 10` y no con los 30 elegidos
// en este dispositivo.
test('con la bóveda, «Enviar» programa la salida con la ventana de este dispositivo', async () => {
  await delDispositivo().saveUndoSend(30);
  const boveda = bovedaFalsa();
  window.history.replaceState(null, '', '/mail/?action=compose&to=luis%40example.com&subject=Hola');
  montar(boveda);
  await hasta(
    () => botonDelDialogo('Enviar') !== undefined && (pedidas['/api/mailboxes'] ?? 0) > 0,
  );
  await new Promise((r) => setTimeout(r, 50));
  botonDelDialogo('Enviar')?.click();
  await hasta(() => boveda.enviados.length === 1);
  expect(boveda.enviados[0]).toMatchObject({ undoSeconds: 30 });
  await hasta(() => document.body.textContent?.includes('Se enviará en 30 s.') ?? false);
});

// VISTO EN ROJO (2026-12-06), con `handleUndoSend` reabriendo siempre la instantánea de
// texto: nunca se leyó `outgoing_op1` («la condición no se cumplió a tiempo»). Y
// reabriendo ese borrador pero sin su `draftId`: al volver a enviar no se descartó
// `outgoing_op1`, que se habría quedado en Borradores junto al enviado.
test('con la bóveda, «Deshacer» reabre el borrador que devuelve el núcleo, con sus adjuntos', async () => {
  const boveda = bovedaFalsa();
  window.history.replaceState(null, '', '/mail/?action=compose&to=luis%40example.com&subject=Hola');
  montar(boveda);
  await hasta(
    () => botonDelDialogo('Enviar') !== undefined && (pedidas['/api/mailboxes'] ?? 0) > 0,
  );
  await new Promise((r) => setTimeout(r, 50));
  botonDelDialogo('Enviar')?.click();
  await hasta(() => botonDelAviso('Deshacer') !== undefined);
  botonDelAviso('Deshacer')?.click();

  await hasta(() => boveda.canceladas.length === 1);
  expect(boveda.canceladas).toEqual(['op1']);
  await hasta(() => boveda.leidos.includes('outgoing_op1'));
  await hasta(
    () => document.querySelector('[role="dialog"]')?.textContent?.includes('factura.pdf') ?? false,
  );

  // Volver a enviar lleva el adjunto y descarta ESE borrador: no se queda otro.
  await hasta(() => botonDelDialogo('Enviar') !== undefined);
  botonDelDialogo('Enviar')?.click();
  await hasta(() => boveda.enviados.length === 2);
  expect(boveda.enviados[1]?.attachments?.map((a) => a.name)).toEqual(['factura.pdf']);
  await hasta(() => boveda.descartados.includes('outgoing_op1'));
});

// VISTO EN ROJO (2026-12-06), con `ajustesDeEnvioYLectura` devolviendo las de la cuenta
// también con la bóveda: el auto-avance no llegó a enseñar «newer», el del dispositivo
// («la condición no se cumplió a tiempo»). Con la insignia quitada, la fila del
// auto-avance no decía «En este dispositivo».
test('con la bóveda, «Lectura» se lee y se guarda en este dispositivo y lo dice', async () => {
  await delDispositivo().saveReadingPrefs({
    autoAdvance: 'newer',
    swipeRight: 'read',
    swipeLeft: 'none',
  });
  const host = montar(bovedaFalsa());
  await abrirAjustes(host);
  await hasta(() => selector(host, 'auto-advance')?.value === 'newer');
  expect(selector(host, 'swipe-right')?.value).toBe('read');
  expect(selector(host, 'swipe-left')?.value).toBe('none');
  for (const ajuste of ['auto-advance', 'swipe-right', 'swipe-left'])
    expect(fila(host, ajuste)?.textContent).toContain('En este dispositivo');

  elegir(selector(host, 'swipe-left')!, 'trash');
  await hasta(() => document.body.textContent?.includes('Ajustes de lectura guardados') ?? false);
  expect(await delDispositivo().getReadingPrefs()).toEqual({
    autoAdvance: 'newer',
    swipeRight: 'read',
    swipeLeft: 'trash',
  });
  expect(pedidas['/api/reading-prefs']).toBeUndefined();
});

/** El asunto que enseña el lector (su encabezado). */
const abierta = (host: HTMLElement): string | undefined =>
  [...host.querySelectorAll('h2')].find((h) => h.textContent?.startsWith('Asunto '))?.textContent ??
  undefined;
const filaDeCorreo = (host: HTMLElement, id: string): HTMLElement | undefined =>
  [...host.querySelectorAll<HTMLElement>('[role="option"]')].find((li) =>
    li.textContent?.includes(`Asunto ${id}`),
  );
const archivarEnLector = (host: HTMLElement): HTMLButtonElement | undefined =>
  [...host.querySelectorAll<HTMLButtonElement>('button[aria-label="Archivar"]')].find(
    (b) => !b.closest('[role="option"]'),
  );

// VISTO EN ROJO (2026-12-06), con `ajustesDeEnvioYLectura` devolviendo las de la cuenta
// también con la bóveda: tras archivar «b» se abrió «Asunto c», la más antigua, y no
// «Asunto a», la que pide este dispositivo.
test('con la bóveda, archivar avanza como dice la «Lectura» de este dispositivo', async () => {
  await delDispositivo().saveReadingPrefs({
    autoAdvance: 'newer',
    swipeRight: 'archive',
    swipeLeft: 'trash',
  });
  const host = montar(bovedaFalsa());
  await hasta(() => filaDeCorreo(host, 'b') !== undefined);
  // Que la lectura del dispositivo ya esté aplicada antes de archivar.
  await new Promise((r) => setTimeout(r, 30));
  filaDeCorreo(host, 'b')?.click();
  await hasta(() => abierta(host) === 'Asunto b' && archivarEnLector(host) !== undefined);
  archivarEnLector(host)?.click();
  await hasta(() => escritas.some((e) => e.ruta === '/api/batch'));
  await hasta(() => abierta(host) !== 'Asunto b');
  expect(abierta(host)).toBe('Asunto a');
});
