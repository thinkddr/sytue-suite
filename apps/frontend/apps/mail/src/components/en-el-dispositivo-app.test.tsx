/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que Mail recuerda en este dispositivo, usado de verdad en la app: fijar arriba, la
 * densidad, avisar de lo que nadie contestó, preguntar antes de escribir fuera de la
 * organización, las búsquedas de antes y seguir leyendo con un correo a medias.
 * Ejecutar: `bun test`.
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

const hosts: HTMLElement[] = [];
const fetchOriginal = globalThis.fetch;
let enviados: { to: { email: string }[] }[] = [];

function correo(id: string, hora: number, de = 'ana@ejemplo.eu', mailboxId = 'in') {
  return {
    id,
    threadId: `h-${id}`,
    mailboxId,
    subject: `Asunto ${id}`,
    from: [{ email: de }],
    to: [{ email: de === 'yo@ejemplo.eu' ? 'ana@ejemplo.eu' : 'yo@ejemplo.eu' }],
    cc: [],
    preview: `Extracto ${id}`,
    receivedAt: `2026-11-05T${String(hora).padStart(2, '0')}:00:00Z`,
    keywords: { $seen: true },
    hasAttachment: false,
  };
}
const HILOS: Record<string, ReturnType<typeof correo>[]> = {
  'h-vieja': [correo('vieja', 1)],
  'h-callada': [correo('callada', 2, 'yo@ejemplo.eu', 'se')],
};

beforeEach(() => {
  enviados = [];
  localStorage.clear();
  globalThis.fetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = new URL(String(input), ORIGEN);
    const ruta = url.pathname;
    if (ruta === '/api/send') enviados.push(JSON.parse(String(init?.body)));
    const cuerpo: Record<string, unknown> = {
      '/api/mailboxes': {
        mailboxes: [
          { id: 'in', name: 'Inbox', role: 'inbox', unreadEmails: 2, totalEmails: 3 },
          { id: 'dr', name: 'Drafts', role: 'drafts', unread: 0 },
          { id: 'se', name: 'Sent', role: 'sent', unread: 0 },
          { id: 'ar', name: 'Archive', role: 'archive', unread: 0 },
        ],
      },
      '/api/emails':
        url.searchParams.get('mailboxId') === 'in'
          ? { emails: [correo('a', 12), correo('b', 11), correo('c', 10)], nextCursor: '' }
          : { emails: [], nextCursor: '' },
      '/api/thread': { emails: HILOS[url.searchParams.get('threadId') ?? ''] ?? [] },
      '/api/changes': { changed: [], destroyed: [], state: 's1', hasMore: false },
      '/api/body': { text: 'Hola' },
      '/api/signature': { signature: '' },
      '/api/undo-send': { seconds: 10 },
      '/api/reading-prefs': { autoAdvance: 'older', swipeRight: 'archive', swipeLeft: 'trash' },
      '/api/trusted-senders': { senders: [] },
      '/api/send': { ok: true, id: 'op1', status: 'queued' },
      '/api/drafts': { ok: true, id: 'borrador1' },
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

async function hasta(listo: () => boolean, que = 'la condición'): Promise<void> {
  for (let i = 0; i < 300 && !listo(); i++) await new Promise((r) => setTimeout(r, 10));
  if (!listo()) throw new Error(`${que} no se cumplió a tiempo: ${document.body.textContent}`);
}

const usuario = { sub: 'u', email: 'yo@ejemplo.eu', name: 'Yo', roles: [] } as unknown as SytueUser;
/** La clave de esta persona en el almacén (`useEnElDispositivo`). */
const clave = (base: string): string => `sytue.mail.${base}:${usuario.tenant ?? ''}:${usuario.id}`;
const guardado = (base: string): unknown => JSON.parse(localStorage.getItem(clave(base)) ?? 'null');

function montar(): HTMLElement {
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
  return host;
}

const boton = (texto: string, dentro: ParentNode = document): HTMLElement | undefined =>
  [...dentro.querySelectorAll<HTMLElement>('button, [role="menuitem"]')]
    .filter((b) => b.getAttribute('aria-label') === texto || b.textContent?.trim() === texto)
    .at(-1);
const dialogo = (): Element | undefined => [...document.querySelectorAll('[role="dialog"]')].at(-1);
const orden = (): string[] =>
  [...(document.body.textContent ?? '').matchAll(/Asunto (\w+?)(?=Extracto)/g)].map((m) => m[1]!);
const lista = (host: HTMLElement): string => host.textContent ?? '';

test('una conversación fijada va la primera aunque no estuviera en la primera página', async () => {
  localStorage.setItem(clave('fijadas'), JSON.stringify(['h-vieja', 'h-c', 'h-se-fue']));
  const host = montar();
  await hasta(() => lista(host).includes('Asunto vieja'), 'leer la fijada');
  const texto = lista(host);
  expect(texto).toContain('Fijadas');
  const puestos = ['vieja', 'c', 'a', 'b'].map((id) => texto.indexOf(`Asunto ${id}`));
  expect(puestos.every((p) => p > 0)).toBe(true);
  // Las dos fijadas (por fecha entre ellas) delante de las demás.
  expect(Math.max(puestos[0]!, puestos[1]!)).toBeLessThan(Math.min(puestos[2]!, puestos[3]!));
  // La que ya no está en Recibidos se suelta sola.
  await hasta(() => JSON.stringify(guardado('fijadas')) === '["h-vieja","h-c"]', 'soltar');
});

test('la lista compacta no enseña el extracto', async () => {
  localStorage.setItem(clave('densidad'), JSON.stringify('compacta'));
  const host = montar();
  await hasta(() => lista(host).includes('Asunto a'));
  expect(orden()).toEqual([]);
  expect(lista(host)).not.toContain('Extracto a');
});

test('avisa de lo que se envió y nadie contestó, sin guardar el asunto', async () => {
  localStorage.setItem(
    clave('seguimiento'),
    JSON.stringify([{ hilo: 'h-callada', desde: '2026-11-05T02:00:00Z', dias: 3 }]),
  );
  const host = montar();
  await hasta(() => lista(host).includes('Asunto callada'), 'avisar');
  expect(lista(host)).toContain('Sin respuesta');
  expect(localStorage.getItem(clave('seguimiento'))).not.toContain('Asunto');
  boton('Quitar el aviso de «Asunto callada»')?.click();
  await hasta(() => !lista(host).includes('Asunto callada'), 'quitar el aviso');
  expect(guardado('seguimiento')).toEqual([]);
});

test('escribir fuera de la organización pregunta la primera vez, y cancelar no envía', async () => {
  window.history.replaceState(null, '', '/mail/?action=compose&to=eva%40otra.example&subject=Hola');
  montar();
  await hasta(() => boton('Enviar') !== undefined);
  await new Promise((r) => setTimeout(r, 50));
  boton('Enviar')?.click();
  await hasta(() => Boolean(dialogo()?.textContent?.includes('otra.example')), 'preguntar');
  expect(dialogo()?.textContent).toContain('¿Enviar fuera de tu organización?');
  boton('Cancelar', dialogo())?.click();
  await new Promise((r) => setTimeout(r, 50));
  expect(enviados).toEqual([]);
  expect(guardado('dominios')).toBeNull();
  // El correo sigue escrito y se puede enviar.
  await hasta(() => boton('Enviar') !== undefined);
  boton('Enviar')?.click();
  await hasta(() => boton('Enviar igual') !== undefined);
  boton('Enviar igual')?.click();
  await hasta(() => enviados.length === 1, 'enviar');
  expect(enviados[0]?.to.map((a) => a.email)).toEqual(['eva@otra.example']);
  expect(guardado('dominios')).toEqual(['otra.example']);
});

test('minimizar el redactor deja leer y conserva lo escrito', async () => {
  window.history.replaceState(
    null,
    '',
    '/mail/?action=compose&to=eva%40ejemplo.eu&subject=Presupuesto',
  );
  const host = montar();
  await hasta(() => boton('Minimizar') !== undefined);
  await new Promise((r) => setTimeout(r, 50));
  boton('Minimizar')?.click();
  await hasta(() => boton('Seguir escribiendo «Presupuesto»') !== undefined, 'minimizar');
  expect(document.querySelector('[role="dialog"]')).toBeNull();
  const fila = [...host.querySelectorAll<HTMLElement>('button, a, [role="option"], li')].find((f) =>
    f.textContent?.includes('Asunto b'),
  );
  fila?.click();
  boton('Seguir escribiendo «Presupuesto»')?.click();
  await hasta(() => boton('Enviar') !== undefined, 'restaurar');
  const asunto = [...document.querySelectorAll('input')].find((i) => i.value === 'Presupuesto');
  expect(asunto).toBeDefined();
  boton('Enviar')?.click();
  await hasta(() => enviados.length === 1, 'enviar');
  expect(enviados[0]?.to.map((a) => a.email)).toEqual(['eva@ejemplo.eu']);
});

test('el título de la pestaña dice los no leídos de Recibidos', async () => {
  montar();
  await hasta(() => document.title.startsWith('(2)'), 'el título');
});
