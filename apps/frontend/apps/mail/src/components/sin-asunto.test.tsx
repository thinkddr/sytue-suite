/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
 * calendar, drive y en mail»): «Enviar sin asunto». Un correo sin asunto casi siempre
 * es un olvido y llega al otro lado como «(Sin asunto)»; el redactor lo enviaba sin
 * más. Ahora pregunta una vez antes de enviar, como con el adjunto olvidado.
 *
 * Vigila: sin asunto se pregunta y no se envía hasta confirmar; con asunto no se
 * pregunta; y con las dos cosas (sin asunto y «te adjunto…» sin adjunto) se pregunta
 * primero por el asunto, luego por el adjunto, y sale UN envío. Fyne:
 * `TestEnviarSinAsuntoPregunta`. Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { en } from '../i18n/messages/en.js';

if (typeof document === 'undefined') GlobalRegistrator.register({ url: 'https://sytue.test/mail' });
else
  (window as unknown as { happyDOM?: { setURL: (url: string) => void } }).happyDOM?.setURL(
    'https://sytue.test/mail',
  );

const { ComposeModal } = await import('./ComposeModal.js');

const enviados: string[] = [];

beforeEach(() => {
  globalThis.fetch = (async (input: RequestInfo | URL) => {
    const url = String(input instanceof Request ? input.url : input);
    if (url.endsWith('/api/send')) enviados.push(url);
    return new Response(JSON.stringify({ id: 'd1' }), {
      headers: { 'content-type': 'application/json' },
    });
  }) as unknown as typeof fetch;
});
afterEach(() => {
  render(null, document.body);
  document.body.innerHTML = '';
  enviados.length = 0;
});

async function esperar(): Promise<void> {
  for (let i = 0; i < 8; i++)
    await act(async () => {
      await new Promise((r) => setTimeout(r, 0));
    });
}

function boton(etiqueta: string): HTMLButtonElement | undefined {
  return [...document.querySelectorAll<HTMLButtonElement>('button')].find(
    (b) => b.getAttribute('aria-label') === etiqueta || b.textContent?.trim() === etiqueta,
  );
}

const dice = (texto: string): boolean => document.body.textContent?.includes(texto) ?? false;

async function redactar(asunto: string): Promise<void> {
  await act(async () => {
    render(
      <ComposeModal
        locale="en"
        open
        ownerId="ana"
        initial={{ to: 'luis@example.com', subject: asunto, body: 'Hola' }}
        draftMailboxId="drafts"
        onClose={() => undefined}
      />,
      document.body,
    );
  });
  await esperar();
}

/**
 * Escribe el cuerpo en el editor como lo haría quien redacta (un `input`). happy-dom
 * no pinta el HTML inicial en el `contenteditable`, y el editor relee su DOM al perder
 * el foco: sin esto, el cuerpo se quedaba vacío en cuanto se abría un diálogo.
 */
async function escribirCuerpo(texto: string): Promise<void> {
  const editor = document.querySelector<HTMLElement>('[contenteditable]');
  expect(editor).not.toBeNull();
  await act(async () => {
    editor!.innerHTML = `<p>${texto}</p>`;
    editor!.dispatchEvent(new Event('input', { bubbles: true }));
  });
  await esperar();
}

async function pulsar(etiqueta: string): Promise<void> {
  const b = boton(etiqueta);
  expect(b).toBeDefined();
  await act(async () => b!.click());
  await esperar();
}

test('sin asunto pregunta antes de enviar, y envía al confirmar', async () => {
  await redactar('');
  await pulsar(en['compose.send']);
  expect(enviados).toHaveLength(0);
  expect(dice(en['compose.noSubjectBody'])).toBe(true);
  await pulsar(en['compose.noSubjectSend']);
  expect(enviados).toHaveLength(1);
});

test('con asunto no pregunta', async () => {
  await redactar('Presupuesto');
  await pulsar(en['compose.send']);
  expect(dice(en['compose.noSubjectBody'])).toBe(false);
  expect(enviados).toHaveLength(1);
});

test('sin asunto y sin el adjunto anunciado: primero el asunto, luego el adjunto, un envío', async () => {
  await redactar('  ');
  await escribirCuerpo('Te adjunto el presupuesto.');
  await pulsar(en['compose.send']);
  expect(dice(en['compose.noSubjectBody'])).toBe(true);
  expect(dice(en['compose.noAttachmentBody'])).toBe(false);
  await pulsar(en['compose.noSubjectSend']);
  expect(enviados).toHaveLength(0);
  expect(dice(en['compose.noAttachmentBody'])).toBe(true);
  await pulsar(en['compose.noAttachmentSend']);
  expect(enviados).toHaveLength(1);
  expect(dice(en['compose.noSubjectBody'])).toBe(false);
});
