/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Deshacer envío» conserva el formato enriquecido (negrita, cursiva, enlaces, listas,
 * citas), el remitente y los adjuntos al reabrir el redactor sin duplicar la firma.
 * Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, describe, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { useState } from 'preact/hooks';
import { es } from '../i18n/messages/es.js';
import type { ComposeDraft } from './utils.js';

if (typeof document === 'undefined') GlobalRegistrator.register({ url: 'https://sytue.test/mail' });
else
  (window as unknown as { happyDOM?: { setURL: (url: string) => void } }).happyDOM?.setURL(
    'https://sytue.test/mail',
  );

const { ToastProvider } = await import('@sytue/ui');
const { ComposeModal, seedHtml } = await import('./ComposeModal.js');
const { bloqueDeFirma } = await import('../client/firmas.js');
const { cargarRichText } = await import('../client/richtext.js');
await cargarRichText();

interface EnvioCapturado {
  from?: string;
  to: { email: string }[];
  subject: string;
  htmlBody?: string;
  attachments?: { name: string; type: string; contentBase64: string; contentId?: string }[];
  undoSeconds?: number;
}

let enviados: EnvioCapturado[] = [];
const fetchOriginal = globalThis.fetch;

beforeEach(() => {
  enviados = [];
  localStorage.clear();
  globalThis.fetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = String(input instanceof Request ? input.url : input);
    if (url.endsWith('/api/send')) {
      enviados.push(JSON.parse(String(init?.body)) as EnvioCapturado);
      return Response.json({ ok: true, id: `out-${enviados.length}`, status: 'queued' });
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
  for (let i = 0; i < 150 && !listo(); i++) await pausa(10);
  if (!listo()) throw new Error(`no se cumplió a tiempo: ${que} (${document.body.textContent})`);
}

function boton(etiqueta: string): HTMLButtonElement | undefined {
  return [...document.querySelectorAll<HTMLButtonElement>('button')]
    .filter((b) => b.getAttribute('aria-label') === etiqueta || b.textContent?.trim() === etiqueta)
    .at(-1);
}

const pulsar = async (etiqueta: string): Promise<void> => {
  await hasta(() => boton(etiqueta) !== undefined, `el botón «${etiqueta}»`);
  await act(async () => boton(etiqueta)!.click());
  await pausa();
};

const ocurrencias = (texto: string, aguja: string): number => texto.split(aguja).length - 1;

describe('seedHtml', () => {
  const firma = 'Ana López\nSytue';

  test('redactar nuevo y responder en texto plano añaden la firma una vez', () => {
    expect(seedHtml(undefined, firma, false)).toBe(bloqueDeFirma(firma));
    expect(seedHtml({ body: 'Hola\n> cita' }, firma, false)).toBe(
      `Hola<br>&gt; cita${bloqueDeFirma(firma)}`,
    );
  });

  test('reabrir un envío deshecho (con htmlBody y sin draftId) conserva el HTML y no duplica la firma', () => {
    const html = `<p>Hola <b>mundo</b></p><ul><li>uno</li></ul>${bloqueDeFirma(firma)}`;
    expect(seedHtml({ body: 'Hola mundo', htmlBody: html }, firma, false)).toBe(html);
  });

  test('si la persona borró el cuerpo y la firma antes de enviar, deshacer no vuelve a ponerla', () => {
    expect(seedHtml({ body: '', htmlBody: '' }, firma, false)).toBe('');
  });

  test('un borrador de solo texto (sin htmlBody) no añade firma', () => {
    expect(seedHtml({ body: 'Borrador' }, firma, true)).toBe('Borrador');
  });
});

test('deshacer envío conserva formato HTML, adjuntos y remitente sin duplicar la firma', async () => {
  const firma = 'Ana López\nSytue';
  const fromOptions = ['yo@acme.eu', 'ventas@acme.eu'];
  let deshecho: { id: string; reopen: ComposeDraft } | null = null;

  function Banco() {
    const [estado, setEstado] = useState<{ open: boolean; initial?: ComposeDraft }>({
      open: true,
      initial: { to: 'luis@acme.eu', subject: 'Propuesta Q4' },
    });
    return (
      <ToastProvider>
        <ComposeModal
          locale="es"
          open={estado.open}
          ownerId="ana"
          initial={estado.initial}
          draftId={null}
          draftMailboxId="drafts"
          signature={firma}
          fromOptions={fromOptions}
          undoSeconds={10}
          onClose={() => setEstado({ open: false })}
          onUndoSend={(id, reopen) => {
            deshecho = { id, reopen };
            setEstado({ open: true, initial: reopen });
          }}
        />
      </ToastProvider>
    );
  }

  await act(async () => render(<Banco />, document.body));
  await hasta(() => document.getElementById('compose-body') !== null, 'abrir editor');
  await pausa(20);

  // El remitente elegido (alias), el formato enriquecido y un adjunto.
  const selectorDe = document.getElementById('compose-from') as HTMLSelectElement;
  await act(async () => {
    selectorDe.value = 'ventas@acme.eu';
    selectorDe.dispatchEvent(new Event('change', { bubbles: true }));
  });

  const editor = document.getElementById('compose-body')!;
  const htmlRico =
    '<p>Hola <b>equipo</b>, revisad <a href="https://sytue.eu/plan">el plan</a>:</p>' +
    '<ul><li>Punto <i>uno</i></li><li>Punto dos</li></ul>' +
    '<blockquote>Cita anterior</blockquote>' +
    bloqueDeFirma(firma);
  await act(async () => {
    editor.innerHTML = htmlRico;
    editor.dispatchEvent(new Event('input', { bubbles: true }));
  });

  const fichero = new File(['contenido del acta'], 'acta.txt', { type: 'text/plain' });
  const drop = new Event('drop', { bubbles: true, cancelable: true });
  Object.assign(drop, {
    dataTransfer: { types: ['Files'], files: [fichero] },
    relatedTarget: null,
  });
  await act(async () => void document.querySelector('[data-compose-campos]')!.dispatchEvent(drop));
  await hasta(() => document.body.textContent?.includes('acta.txt') ?? false, 'adjuntar fichero');

  // Primer envío con ventana de deshacer.
  await pulsar(es['compose.send']);
  await hasta(() => enviados.length === 1, 'primer envío');
  expect(enviados[0]?.undoSeconds).toBe(10);
  expect(enviados[0]?.from).toBe('ventas@acme.eu');

  // Pulsar «Deshacer» en el aviso.
  await pulsar(es['compose.undo']);
  await hasta(() => deshecho !== null, 'callback de deshacer');
  await hasta(() => document.getElementById('compose-body') !== null, 'reabrir editor');
  await pausa(20);

  const capturado = deshecho!.reopen;
  expect(capturado.from).toBe('ventas@acme.eu');
  expect(capturado.htmlBody).toContain('<b>equipo</b>');
  expect(capturado.htmlBody).toContain('https://sytue.eu/plan');
  expect(capturado.htmlBody).toContain('<ul>');
  expect(capturado.htmlBody).toContain('<i>uno</i>');
  expect(capturado.htmlBody).toContain('<blockquote>Cita anterior</blockquote>');
  expect(capturado.attachments?.map((a) => a.name)).toEqual(['acta.txt']);

  // El editor reabierto conserva el formato, el alias, el adjunto y UNA sola firma.
  const editorReabierto = document.getElementById('compose-body')!;
  expect(editorReabierto.querySelector('b')?.textContent).toBe('equipo');
  expect(editorReabierto.querySelector('i')?.textContent).toBe('uno');
  expect(editorReabierto.querySelector('a')?.getAttribute('href')).toBe('https://sytue.eu/plan');
  expect(editorReabierto.querySelectorAll('ul li')).toHaveLength(2);
  expect(editorReabierto.querySelector('blockquote')?.textContent).toBe('Cita anterior');
  expect(ocurrencias(editorReabierto.innerHTML, 'Ana López')).toBe(1);
  expect((document.getElementById('compose-from') as HTMLSelectElement).value).toBe(
    'ventas@acme.eu',
  );
  expect(document.body.textContent).toContain('acta.txt');

  // Volver a enviar manda el formato íntegro, el adjunto y una sola firma.
  await pulsar(es['compose.send']);
  await hasta(() => enviados.length === 2, 'segundo envío');
  expect(enviados[1]?.from).toBe('ventas@acme.eu');
  expect(enviados[1]?.htmlBody).toContain('<b>equipo</b>');
  expect(enviados[1]?.htmlBody).toContain('https://sytue.eu/plan');
  expect(enviados[1]?.htmlBody).toContain('<blockquote>Cita anterior</blockquote>');
  expect(ocurrencias(enviados[1]?.htmlBody ?? '', 'Ana López')).toBe(1);
  expect(enviados[1]?.attachments?.map((a) => a.name)).toEqual(['acta.txt']);
});
