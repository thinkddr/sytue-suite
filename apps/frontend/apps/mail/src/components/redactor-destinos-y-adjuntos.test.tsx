/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El redactor: pegar una lista reparte las direcciones y no repite ninguna, con muchas a
 * la vista se ofrece pasarlas a CCO sin enviar nada, los adjuntos entran soltándolos
 * encima y se nombra el que no cabe, la papelera pregunta, y guardar solo no apaga nada
 * ni deja dos borradores. Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { es } from '../i18n/messages/es.js';
import type { ComposeDraft } from './utils.js';

if (typeof document === 'undefined') GlobalRegistrator.register({ url: 'https://sytue.test/mail' });
else
  (window as unknown as { happyDOM?: { setURL: (url: string) => void } }).happyDOM?.setURL(
    'https://sytue.test/mail',
  );

const { ToastProvider } = await import('@sytue/ui');
const { ComposeModal } = await import('./ComposeModal.js');

interface Envio {
  to: { email: string }[];
  bcc?: { email: string }[];
}
let enviados: Envio[] = [];
/** Lo guardado en Borradores, y lo que tarda cada vez en contestar. */
let guardados: { id?: string }[] = [];
let tardaBorrador: Promise<void> = Promise.resolve();
let cerrado = 0;
const fetchOriginal = globalThis.fetch;

beforeEach(() => {
  enviados = [];
  guardados = [];
  tardaBorrador = Promise.resolve();
  cerrado = 0;
  localStorage.clear();
  globalThis.fetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = String(input instanceof Request ? input.url : input);
    if (url.endsWith('/api/send')) enviados.push(JSON.parse(String(init?.body)));
    if (url.endsWith('/api/drafts')) {
      const cuerpo = JSON.parse(String(init?.body));
      if (!cuerpo.delete) guardados.push(cuerpo);
      await tardaBorrador;
    }
    return Response.json({ id: 'd1', ok: true });
  }) as unknown as typeof fetch;
});
afterEach(() => {
  render(null, document.body);
  document.body.innerHTML = '';
  globalThis.fetch = fetchOriginal;
});

async function pausa(ms = 0): Promise<void> {
  await act(async () => {
    await new Promise((r) => setTimeout(r, ms));
  });
}
async function hasta(listo: () => boolean, que: string): Promise<void> {
  for (let i = 0; i < 300 && !listo(); i++) await pausa(10);
  if (!listo()) throw new Error(`no se cumplió a tiempo: ${que}`);
}

function boton(etiqueta: string): HTMLButtonElement | undefined {
  return [...document.querySelectorAll<HTMLButtonElement>('button')]
    .filter((b) => b.getAttribute('aria-label') === etiqueta || b.textContent?.trim() === etiqueta)
    .at(-1);
}
const dice = (texto: string): boolean => document.body.textContent?.includes(texto) ?? false;
const pulsar = async (etiqueta: string): Promise<void> => {
  await hasta(() => boton(etiqueta) !== undefined, `el botón «${etiqueta}»`);
  await act(async () => boton(etiqueta)!.click());
  await pausa();
};

async function redactar(initial: ComposeDraft): Promise<void> {
  await act(async () =>
    render(
      <ToastProvider>
        <ComposeModal
          locale="es"
          open
          ownerId="ana"
          initial={initial}
          fromOptions={['yo@acme.eu']}
          draftMailboxId="drafts"
          onClose={() => cerrado++}
        />
      </ToastProvider>,
      document.body,
    ),
  );
  await hasta(() => document.querySelector('[role="dialog"]') !== null, 'abrir');
  await pausa(20);
}

const campo = (id: string): HTMLInputElement => {
  const c = document.getElementById(id);
  if (!(c instanceof HTMLInputElement)) throw new Error(`no está ${id}`);
  return c;
};
/** Las fichas de un campo, por lo que dice su botón de quitar o su texto. */
const fichas = (id: string): string[] =>
  [...(campo(id).parentElement?.querySelectorAll<HTMLElement>('span[title]') ?? [])].map(
    (f) => f.querySelector('.truncate')?.textContent ?? '',
  );

async function pegar(id: string, texto: string): Promise<Event> {
  const e = new Event('paste', { bubbles: true, cancelable: true });
  Object.assign(e, { clipboardData: { getData: () => texto } });
  await act(async () => void campo(id).dispatchEvent(e));
  await pausa();
  return e;
}

async function arrastrar(tipo: string, donde: Element, ficheros: File[]): Promise<Event> {
  const e = new Event(tipo, { bubbles: true, cancelable: true });
  Object.assign(e, {
    dataTransfer: { types: ficheros.length ? ['Files'] : ['text/plain'], files: ficheros },
    relatedTarget: null,
  });
  await act(async () => void donde.dispatchEvent(e));
  await pausa(20);
  return e;
}

test('pegar una columna la reparte en fichas, sin repetir y diciéndolo', async () => {
  await redactar({ to: 'ana@acme.eu, ' });
  const e = await pegar('compose-to', 'luis@otra.eu\r\nAna <ANA@acme.eu>\r\neva@otra.eu\n');
  expect(e.defaultPrevented).toBe(true);
  expect(fichas('compose-to')).toEqual(['ana@acme.eu', 'luis@otra.eu', 'eva@otra.eu']);
  expect(document.getElementById('compose-to-repetida')?.textContent).toBe(
    es['compose.duplicateAddress'],
  );
});

test('pegar una palabra es pegar una palabra', async () => {
  await redactar({ to: '' });
  expect((await pegar('compose-to', 'Contabilidad')).defaultPrevented).toBe(false);
  expect(fichas('compose-to')).toEqual([]);
});

test('la que está también en otro campo se marca y no impide enviar', async () => {
  await redactar({ to: 'ana@acme.eu, ', cc: 'Ana@ACME.eu, ', subject: 'Hola' });
  const marcada = campo('compose-to').parentElement?.querySelector('span[title]');
  expect(marcada?.textContent).toContain(es['compose.duplicateAddress']);
  await pulsar(es['compose.send']);
  await hasta(() => enviados.length === 1, 'enviar');
});

test('con más de diez a la vista pregunta, y pasarlas a CCO no envía', async () => {
  const muchas = Array.from({ length: 11 }, (_, i) => `p${i}@acme.eu`);
  await redactar({ to: muchas.join(', '), subject: 'Aviso' });
  await pulsar(es['compose.send']);
  expect(dice(es['compose.manyTitle'])).toBe(true);
  expect(enviados).toEqual([]);
  await pulsar(es['compose.manyMove']);
  await pausa(30);
  expect(enviados).toEqual([]);
  expect(fichas('compose-to')).toEqual(['yo@acme.eu']);
  expect(fichas('compose-bcc')).toEqual(muchas);
  await pulsar(es['compose.send']);
  await hasta(() => enviados.length === 1, 'enviar');
  expect(enviados[0]?.to.map((a) => a.email)).toEqual(['yo@acme.eu']);
  expect(enviados[0]?.bcc).toHaveLength(11);
});

test('«Enviar igual» envía a todas a la vista, y con diez no se pregunta', async () => {
  const de = (n: number): string => Array.from({ length: n }, (_, i) => `p${i}@acme.eu`).join(', ');
  await redactar({ to: de(11), subject: 'Aviso' });
  await pulsar(es['compose.send']);
  await pulsar(es['compose.noSubjectSend']);
  await hasta(() => enviados.length === 1, 'enviar igual');
  expect(enviados[0]?.to).toHaveLength(11);
  render(null, document.body);
  await redactar({ to: de(10), subject: 'Aviso' });
  await pulsar(es['compose.send']);
  await hasta(() => enviados.length === 2, 'enviar diez');
});

test('soltar ficheros encima los adjunta, y se nombra el que no cabe', async () => {
  await redactar({ to: 'ana@acme.eu', subject: 'Hola' });
  const dentro = document.querySelector('[data-compose-campos]')!;
  const chico = new File(['hola'], 'acta.txt', { type: 'text/plain' });
  const otro = new File(['hola'], 'notas.txt', { type: 'text/plain' });
  const enorme = new File(['x'], 'video.mov', { type: 'video/quicktime' });
  Object.defineProperty(enorme, 'size', { value: 3 * 1024 ** 3 });

  await arrastrar('dragover', dentro, [chico]);
  expect(dice(es['compose.dropHint'])).toBe(true);
  const e = await arrastrar('drop', dentro, [chico, enorme, otro]);
  expect(e.defaultPrevented).toBe(true);
  await hasta(() => dice('acta.txt') && dice('notas.txt'), 'adjuntar');
  expect(dice(es['compose.dropHint'])).toBe(false);
  const aviso = es['compose.attachSkipped'].replace('{names}', 'video.mov');
  await hasta(() => dice(aviso), 'nombrar el que no cabe');
  // Con dos, cuánto suman.
  expect(dice(es['compose.attachmentTotal'].replace('{size}', '8 B'))).toBe(true);
});

test('soltarlos fuera no los adjunta ni deja que el navegador los abra; un texto, sí pasa', async () => {
  await redactar({ to: 'ana@acme.eu' });
  const fichero = new File(['hola'], 'acta.txt', { type: 'text/plain' });
  const fuera = await arrastrar('drop', document.body, [fichero]);
  expect(fuera.defaultPrevented).toBe(true);
  expect(dice('acta.txt')).toBe(false);
  const texto = await arrastrar('drop', document.querySelector('[data-compose-campos]')!, []);
  expect(texto.defaultPrevented).toBe(false);
});

test('una foto grande pregunta antes, y dejarla como está la adjunta tal cual', async () => {
  await redactar({ to: 'ana@acme.eu' });
  const foto = new File([new Uint8Array(1_500_000)], 'playa.jpg', { type: 'image/jpeg' });
  await arrastrar('drop', document.querySelector('[data-compose-campos]')!, [foto]);
  expect(dice(es['compose.photoTitle'])).toBe(true);
  expect(dice('playa.jpg')).toBe(false);
  await pulsar(es['compose.photoKeep']);
  await hasta(() => dice('playa.jpg'), 'adjuntar la foto');
  expect(dice(es['compose.photoTitle'])).toBe(false);
});

test('la papelera pregunta si hay algo, y vacío cierra sin preguntar', async () => {
  await redactar({ subject: 'Presupuesto' });
  await pulsar(es['compose.discard']);
  expect(cerrado).toBe(0);
  expect(dice(es['compose.discardTitle'])).toBe(true);
  render(null, document.body);
  document.body.innerHTML = '';
  // La copia para uno mismo la puso la app: no es nada escrito.
  await redactar({ cc: 'yo@acme.eu', copiaPropia: 'yo@acme.eu' });
  await pulsar(es['compose.discard']);
  await hasta(() => cerrado === 1, 'cerrar');
  expect(guardados).toEqual([]);
});

test('guardar solo no apaga «Enviar», y enviar mientras guarda no deja dos borradores', async () => {
  let soltar = (): void => undefined;
  tardaBorrador = new Promise((r) => (soltar = r));
  await redactar({ to: 'ana@acme.eu', subject: 'Hola' });
  await hasta(() => guardados.length === 1, 'autoguardar');
  expect(boton(es['compose.send'])?.disabled).toBe(false);
  expect(dice(es['compose.saving'])).toBe(true);
  await act(async () => boton(es['compose.send'])!.click());
  await pausa(30);
  // Espera al que está en marcha: si no, volvería a Borradores después de enviado.
  expect(enviados).toEqual([]);
  soltar();
  await hasta(() => enviados.length === 1, 'enviar');
  expect(guardados).toHaveLength(1);
});

test('al guardarse solo, dice a qué hora', async () => {
  await redactar({ to: 'ana@acme.eu', subject: 'Hola' });
  await hasta(() => document.querySelector('[data-autoguardado]') !== null, 'guardar');
  await hasta(
    () => /\d{1,2}:\d{2}/.test(document.querySelector('[data-autoguardado]')?.textContent ?? ''),
    'la hora',
  );
});

test('en el teléfono el redactor se abre a toda la altura y el mensaje se queda el hueco', async () => {
  await redactar({ to: 'ana@acme.eu' });
  // Las clases las resuelve el CSS; aquí se fija la cadena entera, porque basta con que un
  // eslabón deje de crecer para que el editor vuelva a sus cuatro líneas.
  const editor = document.querySelector('#compose-body') as HTMLElement;
  const dialogo = editor.closest('[role="dialog"]') as HTMLElement;
  expect(dialogo.classList.contains('max-md:h-full')).toBe(true);
  expect(editor.classList.contains('max-md:max-h-none')).toBe(true);
  expect(editor.classList.contains('max-md:flex-[1_0_0]')).toBe(true);
  for (let n = editor.parentElement!; !n.matches('[data-sytue-dialog-body]'); n = n.parentElement!)
    expect(n.className).toMatch(/max-md:grow|flex-1/);
});
