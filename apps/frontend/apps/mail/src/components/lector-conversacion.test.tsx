/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que el lector hace con la conversación entera: buscar dentro, copiarla, sus enlaces,
 * plegar lo de en medio, marcar a quien escribe, recordarla y avisar de la primera vez. Se
 * recorre con el buzón en la bóveda y en el servidor, y con la bóveda nada del contenido
 * sale de aquí. Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, beforeEach, describe, expect, test } from 'bun:test';
import { render } from 'preact';
import type { EmailSummary } from '../client/mailApi.js';

if (typeof document === 'undefined') GlobalRegistrator.register();
process.env.BASE_URL ??= '/mail/';

const { useT: textosDe } = await import('../i18n/index.js');
const { ThemeProvider, ToastProvider } = await import('@sytue/ui');
const { MessageReader } = await import('./MessageReader.js');
const { groupByThread } = await import('./utils.js');
const { CorreoEnBovedaContext, PrivateMailApiContext } =
  await import('../client/privateMailApi.js');
type PrivateMailApi = NonNullable<Parameters<typeof PrivateMailApiContext.Provider>[0]['value']>;
type Props = Parameters<typeof MessageReader>[0];

const t = textosDe('es');
const fetchOriginal = globalThis.fetch;
const portapapeles = Object.getOwnPropertyDescriptor(navigator, 'clipboard');
let copiado = '';
let alServidor: string[] = [];
let buscados: string[] = [];
/** Lo que hay en el buzón de quien escribe, para «primera vez». */
let anteriores: EmailSummary[] = [];

beforeEach(() => {
  copiado = '';
  alServidor = [];
  buscados = [];
  anteriores = [];
  Object.defineProperty(navigator, 'clipboard', {
    configurable: true,
    value: { writeText: async (v: string) => void (copiado = v) },
  });
  globalThis.fetch = (async (entrada: RequestInfo | URL, init?: RequestInit) => {
    alServidor.push(`${String(entrada)} ${String(init?.body ?? '')}`);
    return Response.json({ id: null });
  }) as unknown as typeof fetch;
});
afterEach(() => {
  for (const h of Array.from(document.body.children)) render(null, h as HTMLElement);
  document.body.innerHTML = '';
});
afterAll(() => {
  globalThis.fetch = fetchOriginal;
  if (portapapeles) Object.defineProperty(navigator, 'clipboard', portapapeles);
});

let serie = 0;
function correo(n: number, resto: Partial<EmailSummary> = {}): EmailSummary {
  return {
    id: `m${n}`,
    threadId: 'h1',
    subject: 'Contrato',
    from: [{ name: 'Ana', email: 'ana@acme.eu' }],
    to: [{ email: 'yo@acme.eu' }],
    cc: [],
    preview: `extracto ${n}`,
    receivedAt: new Date(Date.UTC(2026, 10, 5, n)).toISOString(),
    keywords: { $seen: true },
    hasAttachment: false,
    ...resto,
  };
}

async function hasta(listo: () => boolean, que: string): Promise<void> {
  for (let i = 0; i < 200 && !listo(); i++) await new Promise((r) => setTimeout(r, 10));
  if (!listo()) throw new Error(`${que}: ${document.body.textContent}`);
}
const dice = (texto: string): boolean => document.body.textContent?.includes(texto) ?? false;
const botones = (texto: string): HTMLElement[] =>
  [...document.querySelectorAll<HTMLElement>('button, [role="menuitem"]')].filter(
    (b) => b.getAttribute('aria-label') === texto || b.textContent?.trim() === texto,
  );
async function pulsar(texto: string): Promise<void> {
  await hasta(() => botones(texto).length > 0, `no hay «${texto}»`);
  botones(texto).at(-1)!.click();
  await new Promise((r) => setTimeout(r, 30));
}

async function montar(
  mensajes: EmailSummary[],
  enBoveda: boolean,
  props: Partial<Props> = {},
): Promise<void> {
  const host = document.createElement('div');
  document.body.appendChild(host);
  const api = {
    getMessageBody: async (id: string) => ({
      text: `Texto secreto ${id}. La cláusula ${id === 'm1' ? 'séptima' : 'octava'}.`,
      html: `<p>Texto secreto ${id}. La cláusula ${id === 'm1' ? 'séptima' : 'octava'}.
        <a href="https://acme.eu/${id}?utm_source=boletin&n=1">Ver ${id}</a></p>`,
      attachments: [],
      release: () => undefined,
    }),
    listAttachments: async () => [],
    getUnsubscribe: () => Promise.reject(new Error('no')),
    searchEmails: async (q: string) => {
      buscados.push(q);
      return { emails: anteriores, total: anteriores.length };
    },
  } as unknown as PrivateMailApi;
  const nada = (): void => undefined;
  const conversacion = groupByThread(mensajes)[0] ?? null;
  render(
    <ThemeProvider>
      <ToastProvider>
        <CorreoEnBovedaContext.Provider value={enBoveda}>
          <PrivateMailApiContext.Provider value={api}>
            <MessageReader
              locale="es"
              conversation={conversacion}
              threadMessages={[...mensajes].reverse()}
              propias={['yo@acme.eu']}
              onReply={nada}
              onCompose={nada}
              onToggleFlag={nada}
              onMarkUnread={nada}
              onArchive={null}
              onTrash={null}
              onSpam={null}
              onNotSpam={null}
              onPurge={null}
              onMove={nada}
              moveTargets={[]}
              labels={[]}
              onToggleLabel={nada}
              {...props}
            />
          </PrivateMailApiContext.Provider>
        </CorreoEnBovedaContext.Provider>
      </ToastProvider>
    </ThemeProvider>,
    host,
  );
  await hasta(() => dice('Contrato'), 'abrir');
  await new Promise((r) => setTimeout(r, 40));
}

for (const enBoveda of [true, false])
  describe(enBoveda ? 'con la bóveda' : 'en el servidor', () => {
    test('buscar mira también los mensajes plegados, y despliega el que lo tiene', async () => {
      await montar([correo(1), correo(2), correo(3)], enBoveda);
      expect(document.querySelectorAll('iframe')).toHaveLength(1);
      await pulsar(t('reader.moreActions'));
      await pulsar(t('find.action'));
      const campo = document.querySelector<HTMLInputElement>(
        `input[aria-label="${t('find.action')}"]`,
      )!;
      campo.value = 'septima';
      campo.dispatchEvent(new Event('input', { bubbles: true }));
      await hasta(() => dice(t('find.matches', { count: 1 })), 'contar');
      await hasta(() => document.querySelectorAll('iframe').length === 2, 'desplegarlo');
      campo.value = 'nohayesto';
      campo.dispatchEvent(new Event('input', { bubbles: true }));
      await hasta(() => dice(t('find.none')), 'decir que no está');
    });

    test('copiar la conversación lleva todos los mensajes, el antiguo primero', async () => {
      await montar([correo(1), correo(2)], enBoveda);
      await pulsar(t('reader.moreActions'));
      await pulsar(t('reader.copyConversation'));
      await hasta(() => copiado !== '', 'copiar');
      expect(copiado.startsWith('Contrato\n')).toBe(true);
      expect(copiado.indexOf('secreto m1')).toBeGreaterThan(0);
      expect(copiado.indexOf('secreto m1')).toBeLessThan(copiado.indexOf('secreto m2'));
    });

    test('los enlaces del mensaje, y copiarlos sin el rastreo', async () => {
      await montar([correo(1)], enBoveda);
      await pulsar(t('reader.messageActions'));
      await pulsar(t('links.action'));
      await hasta(() => dice('Ver m1'), 'listarlos');
      await pulsar(t('links.copyClean'));
      await hasta(() => copiado !== '', 'copiar');
      expect(copiado).toBe('https://acme.eu/m1?n=1');
    });

    test('la primera vez que alguien escribe se avisa; si ya escribió, no', async () => {
      const quien = `nueva${++serie}@otra.eu`;
      const suyo = correo(1, { from: [{ email: quien }] });
      anteriores = [suyo];
      await montar([suyo], enBoveda);
      const aviso = t('firstTime.banner', { address: quien });
      await hasta(() => dice(aviso), 'avisar');
      render(null, document.body.firstElementChild as HTMLElement);
      document.body.innerHTML = '';

      const otra = `conocida${++serie}@otra.eu`;
      const de = { from: [{ email: otra }] };
      anteriores = [correo(1, de), correo(9, { ...de, threadId: 'h9' })];
      await montar([correo(1, de)], enBoveda);
      await hasta(() => buscados.some((q) => q.includes(otra)), 'preguntarlo');
      await new Promise((r) => setTimeout(r, 40));
      expect(dice(t('firstTime.banner', { address: otra }))).toBe(false);
    });
  });

test('con la bóveda, nada del contenido llega al servidor', async () => {
  await montar([correo(1), correo(2)], true, { onImportante: () => undefined });
  await pulsar(t('reader.moreActions'));
  await pulsar(t('reader.copyConversation'));
  await hasta(() => copiado !== '', 'copiar');
  await pulsar(t('reader.moreActions'));
  await pulsar(t('find.action'));
  const campo = document.querySelector<HTMLInputElement>(
    `input[aria-label="${t('find.action')}"]`,
  )!;
  campo.value = 'septima';
  campo.dispatchEvent(new Event('input', { bubbles: true }));
  await hasta(() => dice(t('find.matches', { count: 1 })), 'contar');
  const dicho = decodeURIComponent(alServidor.join('\n'));
  for (const secreto of ['secreto', 'septima', 'séptima', 'Contrato', 'extracto'])
    expect(dicho).not.toContain(secreto);
  expect(alServidor.filter((u) => /\/api\/(body|raw|attachments|search|thread)/.test(u))).toEqual(
    [],
  );
});

test('un hilo largo pliega lo de en medio, y un botón lo enseña', async () => {
  await montar(
    Array.from({ length: 8 }, (_, i) => correo(i + 1)),
    true,
  );
  const vistos = (): number => document.querySelectorAll('[data-mensaje]').length;
  expect(vistos()).toBe(3);
  const boton = [...document.querySelectorAll<HTMLElement>('button')].find((b) =>
    /^\D*5\D*$/.test(b.textContent?.trim() ?? ''),
  );
  expect(boton).toBeDefined();
  boton!.click();
  await hasta(() => vistos() === 8, 'enseñarlos');
});

test('marcar a quien escribe y recordar la conversación salen del menú', async () => {
  const marcados: string[] = [];
  let recordado: Date | null | undefined;
  await montar([correo(1)], true, {
    onImportante: (d) => marcados.push(d),
    recordatorio: { cuando: null, poner: (c) => (recordado = c) },
  });
  await pulsar(t('reader.moreActions'));
  await pulsar(t('vip.add'));
  expect(marcados).toEqual(['ana@acme.eu']);
  await pulsar(t('reader.moreActions'));
  await pulsar(t('remind.action'));
  // Cada opción dice también su día y su hora; el diálogo las calcula en un efecto al abrirse.
  const manana = (): HTMLElement | undefined =>
    [...document.querySelectorAll<HTMLElement>('[role="dialog"] button')].find((b) =>
      b.textContent?.startsWith(t('snooze.tomorrow')),
    );
  await hasta(() => dice(t('remind.body')) && Boolean(manana()), 'preguntar cuándo');
  manana()!.click();
  await hasta(() => recordado instanceof Date, 'recordarlo');
  expect(recordado!.getTime()).toBeGreaterThan(Date.now());
});

test('lo propio no se marca como importante ni se avisa de primera vez', async () => {
  await montar([correo(1, { from: [{ email: 'yo@acme.eu' }] })], true, {
    onImportante: () => undefined,
  });
  await pulsar(t('reader.moreActions'));
  expect(botones(t('vip.add'))).toEqual([]);
  expect(buscados).toEqual([]);
});
