/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que el lector ofrece sobre un mensaje, con el correo en la bóveda: avisar de un enlace
 * engañoso, copiar el código, ver un adjunto sin ejecutarlo, bajarlos todos, ver el
 * original, reenviarlo adjunto y darse de baja. Ninguna de ellas puede pedir nada a nadie
 * por su cuenta. Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import type { EmailSummary } from '@sytue/api-clients';

if (typeof document === 'undefined') GlobalRegistrator.register();
process.env.BASE_URL ??= '/mail/';

const { ThemeProvider, ToastProvider } = await import('@sytue/ui');
const { I18nProvider } = await import('@sytue/i18n/preact');
const { MessageReader } = await import('./MessageReader.js');
const { groupByThread } = await import('./utils.js');
const { CorreoEnBovedaContext, PrivateMailApiContext } =
  await import('../client/privateMailApi.js');
type PrivateMailApi = NonNullable<Parameters<typeof PrivateMailApiContext.Provider>[0]['value']>;
type Props = Parameters<typeof MessageReader>[0];

const pedidas: string[] = [];
const abiertas: string[] = [];
const bajados: { nombre: string; datos: Blob }[] = [];
const originales = {
  fetch: globalThis.fetch,
  open: window.open,
  crear: URL.createObjectURL,
  click: HTMLAnchorElement.prototype.click,
};
const blobs = new Map<string, Blob>();
let host: HTMLElement;

beforeEach(() => {
  pedidas.length = abiertas.length = bajados.length = 0;
  globalThis.fetch = (async (entrada: RequestInfo | URL) => {
    pedidas.push(String(entrada instanceof Request ? entrada.url : entrada));
    return Response.json({ id: null });
  }) as unknown as typeof fetch;
  window.open = ((url: string) => {
    abiertas.push(url);
    return null;
  }) as typeof window.open;
  URL.createObjectURL = (b: Blob) => {
    const url = `blob:prueba/${blobs.size}`;
    blobs.set(url, b);
    return url;
  };
  HTMLAnchorElement.prototype.click = function (this: HTMLAnchorElement) {
    bajados.push({ nombre: this.download, datos: blobs.get(this.href)! });
  };
  host = document.createElement('div');
  document.body.appendChild(host);
});
afterEach(() => {
  render(null, host);
  document.body.innerHTML = '';
  globalThis.fetch = originales.fetch;
  window.open = originales.open;
  URL.createObjectURL = originales.crear;
  HTMLAnchorElement.prototype.click = originales.click;
});

const EML = 'Subject: Tu acceso\r\nReceived: de otro sitio\r\n\r\n<b>Hola</b>';
const ADJUNTOS = [
  { name: 'pagina.html', type: 'text/html', size: 40, contenido: '<script>alert(1)</script>' },
  { name: 'programa.exe', type: 'application/octet-stream', size: 4, contenido: 'MZ..' },
];

const correo: EmailSummary = {
  id: 'pm1',
  threadId: 'h1',
  subject: 'Tu código de verificación',
  from: [{ name: 'Tienda', email: 'hola@tienda.example' }],
  to: [{ email: 'yo@acme.eu' }],
  cc: [],
  preview: 'Hola',
  receivedAt: '2026-12-05T10:00:00Z',
  keywords: { $seen: true },
  hasAttachment: true,
};

async function montar(
  cuerpo: Record<string, unknown> = {},
  props: Partial<Props> = {},
): Promise<void> {
  const api = {
    getMessageBody: async () => ({
      text: 'Tu código de verificación es 482913.',
      html:
        '<p>Tu código de verificación es <b>482913</b>.</p>' +
        '<a href="https://robo.example/x">https://banco.example/entrar</a>' +
        '<img src="https://pixel.example/a.gif" width="1" height="1">',
      attachments: ADJUNTOS.map(({ contenido: _, ...a }) => a),
      ...cuerpo,
    }),
    attachmentBlob: async (_id: string, i: number, type: string) =>
      new Blob([ADJUNTOS[i]!.contenido], { type }),
    originalBytes: async () => new TextEncoder().encode(EML),
    getUnsubscribe: () => Promise.reject(new Error('con la bóveda no se pregunta')),
  } as unknown as PrivateMailApi;
  const nada = (): void => {};
  await act(async () => {
    render(
      <I18nProvider locale="es">
        <ThemeProvider>
          <ToastProvider>
            <CorreoEnBovedaContext.Provider value={true}>
              <PrivateMailApiContext.Provider value={api}>
                <MessageReader
                  locale="es"
                  readOnly={false}
                  conversation={groupByThread([correo])[0] ?? null}
                  onReply={nada}
                  onCompose={nada}
                  onToggleFlag={nada}
                  onMarkUnread={nada}
                  onArchive={null}
                  onTrash={null}
                  onSpam={null}
                  onNotSpam={null}
                  enSpam={false}
                  onPurge={null}
                  onMove={nada}
                  moveTargets={[]}
                  labels={[]}
                  onToggleLabel={nada}
                  propias={['yo@acme.eu']}
                  {...props}
                />
              </PrivateMailApiContext.Provider>
            </CorreoEnBovedaContext.Provider>
          </ToastProvider>
        </ThemeProvider>
      </I18nProvider>,
      host,
    );
  });
  await asentar();
}

async function asentar(): Promise<void> {
  for (let i = 0; i < 6; i++)
    await act(async () => {
      await new Promise((r) => setTimeout(r, 0));
    });
}

const boton = (texto: string): HTMLElement | undefined =>
  [...document.querySelectorAll<HTMLElement>('button, [role="menuitem"]')]
    .filter((b) => b.getAttribute('aria-label') === texto || b.textContent?.trim() === texto)
    .at(-1);
async function pulsar(texto: string): Promise<void> {
  const b = boton(texto);
  if (!b) throw new Error(`no hay «${texto}»: ${document.body.textContent}`);
  await act(async () => b.click());
  await asentar();
}

test('avisa del enlace que lleva a otro sitio y cuenta los rastreadores', async () => {
  await montar();
  const texto = document.body.textContent ?? '';
  expect(texto).toContain('Hay enlaces que no llevan a donde dicen');
  expect(texto).toContain('Dice banco.example y lleva a robo.example');
  expect(texto).toContain('Incluyen 1 rastreador.');
});

test('el código de verificación se ofrece para copiar', async () => {
  let copiado = '';
  Object.defineProperty(navigator, 'clipboard', {
    configurable: true,
    value: { writeText: async (v: string) => void (copiado = v) },
  });
  await montar();
  await pulsar('Copiar el código 482913');
  expect(copiado).toBe('482913');
});

test('un HTML adjunto se ve ESCRITO, y lo que no se puede ver no ofrece «Ver»', async () => {
  await montar();
  expect(boton('Ver programa.exe')).toBeUndefined();
  await pulsar('Ver pagina.html');
  const cuadro = document.querySelector('[role="dialog"] pre');
  expect(cuadro?.textContent).toBe('<script>alert(1)</script>');
  expect(document.querySelector('[role="dialog"] script, [role="dialog"] iframe')).toBeNull();
});

test('«Descargar todo» arma un ZIP aquí con todos los adjuntos', async () => {
  await montar();
  await pulsar('Descargar todo');
  expect(bajados.map((b) => b.nombre)).toEqual(['Tu código de verificación.zip']);
  const zip = await bajados[0]!.datos.text();
  expect(zip.startsWith('PK')).toBe(true);
  for (const a of ADJUNTOS) {
    expect(zip).toContain(a.name);
    expect(zip).toContain(a.contenido);
  }
});

test('el original se enseña como texto, con sus cabeceras aparte', async () => {
  await montar();
  await pulsar('Más acciones de este mensaje');
  await pulsar('Ver original y cabeceras');
  const cuadros = [...document.querySelectorAll('[role="dialog"] pre')].map((p) => p.textContent);
  expect(cuadros[0]).toContain('Subject: Tu acceso');
  expect(cuadros[1]).toBe('<b>Hola</b>');
});

test('reenviar como adjunto da el mensaje entero', async () => {
  let eml = '';
  await montar(
    {},
    {
      onReenviarAdjunto: (_e, bytes) => {
        eml = new TextDecoder().decode(bytes);
      },
    },
  );
  await pulsar('Más acciones de este mensaje');
  await pulsar('Reenviar como adjunto');
  expect(eml).toBe(EML);
});

test('darse de baja por correo no escribe hasta que se confirma, y dice a quién', async () => {
  const escritas: [string | undefined, string][] = [];
  const bajas = {
    desde: () => 'yo@acme.eu',
    escribir: async (b: { mailto?: string }, desde: string) => {
      escritas.push([b.mailto, desde]);
    },
  };
  await montar({ baja: { mailto: 'baja@tienda.example' } }, { bajas });
  await pulsar('Darse de baja');
  expect(escritas).toEqual([]);
  expect(document.querySelector('[role="dialog"]')?.textContent).toContain(
    'Se enviará un correo a baja@tienda.example desde yo@acme.eu',
  );
  await pulsar('Enviar la solicitud');
  expect(escritas).toEqual([['baja@tienda.example', 'yo@acme.eu']]);
});

test('con una página, se abre en el navegador al confirmar y aquí no se pide nada', async () => {
  await montar({ baja: { url: 'https://tienda.example/baja?u=1', mailto: 'baja@tienda.example' } });
  await pulsar('Darse de baja');
  expect(document.querySelector('[role="dialog"]')?.textContent).toContain('tienda.example');
  expect(abiertas).toEqual([]);
  await pulsar('Abrir la página');
  expect(abiertas).toEqual(['https://tienda.example/baja?u=1']);
  // Ni la baja «en un clic» ni preguntar por ella: solo lo de siempre, ¿está en Contactos?
  expect(pedidas.filter((u) => !u.startsWith('/api/contacts?'))).toEqual([]);
});

test('en Spam no se ofrece: sería decirle que la dirección existe', async () => {
  await montar({ baja: { url: 'https://tienda.example/baja' } }, { enSpam: true });
  expect(boton('Darse de baja')).toBeUndefined();
});
