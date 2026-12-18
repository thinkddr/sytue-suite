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
 *
 * Y «Guardar en Drive» guarda en el Drive de la bóveda (PEDIDO 2026-12-05, «Guardar en
 * drive y adjuntar desde drive deben conseguirse hacer funcionar»): antes le pedía al
 * servidor un adjunto que el servidor no tiene, fallaba siempre y se escondía.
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
  if (/\/api\/(body|attachments|raw|attachment-to-drive)\b/.test(url)) {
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
const { DriveDeLaBovedaContext } = await import('../client/driveDeLaBoveda.js');
const { driveFalso, driveDeLaBovedaFalso } = await import('../client/drive-boveda-fixture.js');
const { PqVaultError } = await import('@sytue/offline/vault');
const { catalogs } = await import('@sytue/i18n');
type DriveDeLaBoveda = NonNullable<Parameters<typeof DriveDeLaBovedaContext.Provider>[0]['value']>;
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
    attachmentBlob: async (id: string, index: number, type: string) => {
      b.descargas.push(`${id}#${index}:blob`);
      return new Blob(['%PDF-factura'], { type });
    },
    downloadOriginal: async (id: string, asunto: string) => {
      b.descargas.push(`${id}.eml:${asunto}`);
    },
    getUnsubscribe: () => Promise.reject(new Error('no disponible')),
  } as unknown as PrivateMailApi;
  return b;
}

async function montar(
  boveda: Boveda,
  conAdjuntos = true,
  enBoveda = true,
  drive: DriveDeLaBoveda | null = null,
): Promise<HTMLElement> {
  const host = document.createElement('div');
  document.body.appendChild(host);
  await act(async () => {
    render(
      <ThemeProvider>
        <ToastProvider>
          <CorreoEnBovedaContext.Provider value={enBoveda}>
            <PrivateMailApiContext.Provider value={boveda.api}>
              <DriveDeLaBovedaContext.Provider value={drive}>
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
              </DriveDeLaBovedaContext.Provider>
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

// El «Guardar en Drive» de la fila de la factura (la `li` más interior que la nombra).
const guardarEnDrive = (host: HTMLElement): HTMLElement | undefined =>
  [
    ...([...host.querySelectorAll<HTMLElement>('li')]
      .filter((li) => li.textContent?.includes('factura.pdf'))
      .at(-1)
      ?.querySelectorAll<HTMLElement>('button') ?? []),
  ].find((b) => b.textContent?.trim() === 'Guardar en Drive');

async function hasta(listo: () => boolean): Promise<void> {
  for (let i = 0; i < 200 && !listo(); i++)
    await act(async () => {
      await new Promise((r) => setTimeout(r, 5));
    });
  if (!listo()) throw new Error('la condición no se cumplió a tiempo');
}

// Con el buzón en la bóveda, «Guardar en Drive» le pedía al servidor un adjunto que el
// servidor no tiene (y lo subía al Drive del servidor, congelado): fallaba siempre.
// Ahora el adjunto descifrado se cifra para el Drive de la bóveda y se sube ahí.
test('con el buzón en la bóveda, «Guardar en Drive» guarda en el Drive de la bóveda', async () => {
  const falso = driveFalso();
  const drive = driveDeLaBovedaFalso(falso);
  const boveda = bovedaFalsa();
  const host = await montar(boveda, true, true, drive);
  const boton = guardarEnDrive(host);
  expect(boton).toBeDefined();
  await act(async () => boton?.click());
  await hasta(() => document.body.textContent?.includes('como «factura.pdf»') ?? false);
  const carpeta = [...falso.nodos.values()].find((x) => x.name === 'Attachments');
  expect(carpeta).toBeDefined();
  expect(falso.en(carpeta!.id)).toEqual(['factura.pdf']);
  const guardado = [...falso.nodos.values()].find((x) => x.name === 'factura.pdf')!;
  expect(new TextDecoder().decode(guardado.data)).toBe('%PDF-factura');
  expect(boveda.descargas).toEqual(['pm1#1:blob']);
  expect(pedidasAlServidor).toEqual([]);

  // Otra vez: no pisa el primero, y dice con qué nombre quedó.
  await act(async () => guardarEnDrive(host)?.click());
  await hasta(() => falso.en(carpeta!.id).length === 2);
  expect(falso.en(carpeta!.id)).toEqual(['factura.pdf', 'factura (2).pdf']);
  await hasta(() => document.body.textContent?.includes('como «factura (2).pdf»') ?? false);
  // El Drive se abrió una sola vez para los dos.
  expect(drive.aperturas()).toBe(1);
});

test('si hay que volver a entrar para abrir el Drive de la bóveda, lo dice', async () => {
  const drive = driveDeLaBovedaFalso(driveFalso(), {
    abrir: () => Promise.reject(new PqVaultError('signin')),
  });
  const host = await montar(bovedaFalsa(), true, true, drive);
  await act(async () => guardarEnDrive(host)?.click());
  await hasta(() => document.body.textContent?.includes('Vuelve a entrar en Sytue ID') ?? false);
  expect(pedidasAlServidor).toEqual([]);
});

// Con el Drive ya abierto, una fusión de la organización cierra la escritura en la
// bóveda (503 `private_storage_admission_closed` → `PqVaultError('merging')`). No es un
// fallo de este adjunto: se dice como la puerta, sin rojo, y se puede volver a pulsar
// cuando acabe.
// VISTO EN ROJO (2026-12-14), sobre el lector anterior: «la condición no se cumplió a
// tiempo» esperando el texto de la puerta; en pantalla, un aviso `danger` «No se ha
// podido guardar en Drive. «factura.pdf» sigue en el mensaje. Inténtalo de nuevo en un
// momento.»
test('guardar en el Drive de la bóveda durante una fusión se avisa como la puerta, sin rojo', async () => {
  const falso = driveFalso();
  const fusion = () => Promise.reject(new PqVaultError('merging'));
  Object.assign(falso.repositorio, { createFolder: fusion, upload: fusion });
  const host = await montar(bovedaFalsa(), true, true, driveDeLaBovedaFalso(falso));
  await act(async () => guardarEnDrive(host)?.click());
  const aviso = catalogs.es['vault.releaseMerging'];
  await hasta(() => document.body.textContent?.includes(aviso) ?? false);
  expect(document.querySelector('[data-toast="danger"]')).toBeNull();
  expect(document.querySelector('[data-toast="info"]')?.textContent).toContain(aviso);
  // Y el botón vuelve a estar para cuando acabe.
  expect(guardarEnDrive(host)?.hasAttribute('disabled')).toBe(false);
  expect(pedidasAlServidor).toEqual([]);
});

test('sin el buzón en la bóveda, «Guardar en Drive» sigue yendo por el servidor', async () => {
  const sinBoveda = await montar(bovedaFalsa(), true, false);
  expect(guardarEnDrive(sinBoveda)).toBeDefined();
});
