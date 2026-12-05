/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El lector de un buzón EN LA BÓVEDA lee el mensaje de la bóveda: su cuerpo con
 * formato, sus imágenes incrustadas, sus adjuntos y el .eml original.
 *
 * VISTO EN ROJO (2026-12-05, «En web tampoco se renderiza»): el lector pedía el
 * cuerpo a `/api/body` aunque el buzón estuviera en la bóveda. El servicio de correo
 * ya no lee un buzón privado (`private_storage_migration_required`), la petición
 * fallaba y el lector caía, sin decir nada, al extracto del sobre: ningún correo con
 * HTML se veía con su formato. Lo mismo con los adjuntos y el .eml. La bóveda ya
 * sabía leerlo todo (`mime.view`), pero nadie se lo pedía. Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import type { EmailSummary } from '@sytue/api-clients';

if (typeof document === 'undefined') GlobalRegistrator.register();
process.env.BASE_URL ??= '/mail/';

// Lo que llega al servidor, para comprobar que el lector no le pide el mensaje: un
// buzón en la bóveda le contesta 409 a todo lo que sea leerlo.
const pedidasAlServidor: string[] = [];
globalThis.fetch = (async (entrada: RequestInfo | URL) => {
  const url = String(entrada instanceof Request ? entrada.url : entrada);
  if (/\/api\/(body|attachments|raw)\b/.test(url)) {
    pedidasAlServidor.push(url);
    return Response.json({ error: 'jmap_error' }, { status: 502 });
  }
  return Response.json({ id: null });
}) as unknown as typeof fetch;

const { ThemeProvider, ToastProvider } = await import('@sytue/ui');
const { MessageReader } = await import('./MessageReader.js');
const { groupByThread } = await import('./utils.js');
const { CorreoEnBovedaContext, PrivateMailApiContext } =
  await import('../client/privateMailApi.js');
type PrivateMailApi = NonNullable<Parameters<typeof PrivateMailApiContext.Provider>[0]['value']>;

afterEach(() => {
  document.body.innerHTML = '';
  pedidasAlServidor.length = 0;
});

function correo(hasAttachment: boolean): EmailSummary {
  return {
    id: 'pm1',
    threadId: 'h1',
    subject: 'Boletín',
    from: [{ name: 'Tienda', email: 'hola@tienda.example' }],
    to: [{ email: 'yo@sytue.eu' }],
    cc: [],
    preview: 'Hola Ana',
    receivedAt: '2026-12-05T10:00:00Z',
    keywords: { $seen: true },
    hasAttachment,
  };
}

const nada = (): void => {};

interface Boveda {
  api: PrivateMailApi;
  descargas: string[];
  /** Cuerpos descifrados y cuántos se han soltado ya. */
  leidos: number;
  soltadas: number;
}

function bovedaFalsa(): Boveda {
  const b: Boveda = {
    api: null as unknown as PrivateMailApi,
    descargas: [],
    leidos: 0,
    soltadas: 0,
  };
  b.api = {
    getMessageBody: async () => {
      b.leidos++;
      return {
        text: 'Hola Ana',
        html: '<p>Hola <b>Ana</b></p><img src="cid:logo@tienda">',
        attachments: [
          { name: 'logo.png', type: 'image/png', size: 3, cid: 'logo@tienda', url: 'blob:x/logo' },
          { name: 'factura.pdf', type: 'application/pdf', size: 2048 },
        ],
        release: () => {
          b.soltadas++;
        },
      };
    },
    listAttachments: async () => {
      throw new Error(
        'el cuerpo de la bóveda ya trae sus partes: pedirlas aparte lo descifra dos veces',
      );
    },
    downloadAttachment: async (id: string, index: number, name: string) => {
      b.descargas.push(`${id}#${index}:${name}`);
    },
    downloadOriginal: async (id: string, asunto: string) => {
      b.descargas.push(`${id}.eml:${asunto}`);
    },
    getUnsubscribe: () => Promise.reject(new Error('no disponible')),
  } as unknown as PrivateMailApi;
  return b;
}

async function montar(boveda: Boveda, conAdjuntos = true, enBoveda = true): Promise<HTMLElement> {
  const host = document.createElement('div');
  document.body.appendChild(host);
  await act(async () => {
    render(
      <ThemeProvider>
        <ToastProvider>
          <CorreoEnBovedaContext.Provider value={enBoveda}>
            <PrivateMailApiContext.Provider value={boveda.api}>
              <MessageReader
                locale="es"
                readOnly={false}
                conversation={groupByThread([correo(conAdjuntos)])[0] ?? null}
                onReply={nada}
                onCompose={nada}
                onToggleFlag={nada}
                onMarkUnread={nada}
                onBlock={nada}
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
                propias={['yo@sytue.eu']}
              />
            </PrivateMailApiContext.Provider>
          </CorreoEnBovedaContext.Provider>
        </ToastProvider>
      </ThemeProvider>,
      host,
    );
  });
  // El cuerpo y las partes llegan por promesas: se deja que se asienten.
  for (let i = 0; i < 5; i++) await act(async () => {});
  return host;
}

function documentoDelCuerpo(host: HTMLElement): string {
  const marco = host.querySelector('iframe');
  return marco?.getAttribute('srcdoc') ?? (marco as HTMLIFrameElement | null)?.srcdoc ?? '';
}

test('el HTML del mensaje se pinta con su formato, leído de la bóveda', async () => {
  const host = await montar(bovedaFalsa());
  const doc = documentoDelCuerpo(host);
  expect(doc).toContain('Hola <b>Ana</b>');
  expect(pedidasAlServidor).toEqual([]);
});

test('la imagen incrustada se ve: el cid apunta a la parte descifrada', async () => {
  const host = await montar(bovedaFalsa());
  const doc = documentoDelCuerpo(host);
  expect(doc).toContain('src="blob:x/logo"');
  // Y la CSP del documento aislado la deja cargar.
  expect(doc).toMatch(/img-src[^;"]*\bblob:/);
});

test('los adjuntos se listan y se bajan de la bóveda, y el .eml también', async () => {
  const boveda = bovedaFalsa();
  const host = await montar(boveda);
  const factura = [...host.querySelectorAll<HTMLElement>('a, button')].find((el) =>
    el.textContent?.includes('factura.pdf'),
  );
  expect(factura).toBeDefined();
  await act(async () => factura?.click());
  const original = [...host.querySelectorAll<HTMLElement>('a, button')].find((el) =>
    el.textContent?.includes('Original (.eml)'),
  );
  await act(async () => original?.click());
  expect(boveda.descargas).toEqual(['pm1#1:factura.pdf', 'pm1.eml:Boletín']);
  expect(pedidasAlServidor).toEqual([]);
});

test('al cerrar el mensaje se sueltan las imágenes descifradas', async () => {
  const boveda = bovedaFalsa();
  const host = await montar(boveda);
  // La que se ve sigue viva (el lector y el mensaje pueden haber pedido una cada
  // uno: la que sobra se suelta al momento).
  expect(boveda.leidos).toBeGreaterThan(0);
  expect(boveda.soltadas).toBe(boveda.leidos - 1);
  expect(documentoDelCuerpo(host)).toContain('src="blob:x/logo"');
  await act(async () => render(null, host));
  expect(boveda.soltadas).toBe(boveda.leidos);
});

// Con el buzón en la bóveda, «Guardar en Drive» le pedía al servidor un adjunto que el
// servidor no tiene (y lo subiría al Drive del servidor, congelado): fallaba siempre.
// No se ofrece, como en la app de Fyne. Sin la bóveda, sigue.
test('con el buzón en la bóveda no se ofrece «Guardar en Drive»', async () => {
  const guardarEnDrive = (host: HTMLElement): HTMLElement | undefined =>
    [...host.querySelectorAll<HTMLElement>('button')].find(
      (b) => b.textContent?.trim() === 'Guardar en Drive',
    );
  const enBoveda = await montar(bovedaFalsa());
  expect(enBoveda.textContent).toContain('factura.pdf');
  expect(guardarEnDrive(enBoveda)).toBeUndefined();
  render(null, enBoveda);
  const sinBoveda = await montar(bovedaFalsa(), true, false);
  expect(guardarEnDrive(sinBoveda)).toBeDefined();
});
