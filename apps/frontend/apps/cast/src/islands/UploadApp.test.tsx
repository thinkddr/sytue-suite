/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Una grabación sin subir solo está en la memoria de la pestaña: mientras espera en «Antes
 * de subir», salir se pregunta; y si su subida falla, vuelve ahí en vez de perderse. Un
 * fichero elegido sigue en el disco y no pregunta por nada.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';

if (typeof document === 'undefined') GlobalRegistrator.register();
const { SubirFicheros } = await import('./UploadApp.js');

const estimacion = {
  options: [{ quality: 720, available: true, hls_bytes: 1, webm_bytes: 1, bytes: 2 }],
  recommended: [720],
  original_bytes: 4,
  duration_ms: 1000,
  approximate: true,
};
let host: HTMLElement;
let creados = 0;
const fetchReal = globalThis.fetch;
const urlReal = URL.createObjectURL;
beforeEach(() => {
  creados = 0;
  // Sin medir el vídeo: happy-dom no lo abre y habría que esperar su plazo.
  URL.createObjectURL = undefined as never;
  globalThis.fetch = (async (que: RequestInfo | URL, o?: RequestInit) => {
    const url = String(que instanceof Request ? que.url : que);
    if (url.includes('estimate')) return Response.json(estimacion);
    if (url.includes('quota'))
      return Response.json({ limit_bytes: 9, used_bytes: 0, available_bytes: 9, cast_bytes: 0 });
    if (url.endsWith('/videos') && o?.method === 'POST') creados++;
    return Response.json({}, { status: 500 });
  }) as typeof fetch;
});
afterEach(async () => {
  await act(() => render(null, host));
  host.remove();
  globalThis.fetch = fetchReal;
  URL.createObjectURL = urlReal;
});

const esperar = (): Promise<void> =>
  act(async () => {
    for (let i = 0; i < 20; i++) await new Promise((r) => setTimeout(r, 0));
  });
async function montar(iniciales?: File[]): Promise<void> {
  host = document.createElement('div');
  document.body.appendChild(host);
  await act(() =>
    render(
      <SubirFicheros
        locale="es"
        user={null!}
        hubBaseUrl=""
        {...(iniciales ? { iniciales } : {})}
      />,
      host,
    ),
  );
  await esperar();
}
const pregunta = (): boolean => {
  const e = new Event('beforeunload', { cancelable: true });
  window.dispatchEvent(e);
  return e.defaultPrevented;
};
const boton = (nombre: string): HTMLButtonElement | undefined =>
  [...host.querySelectorAll('button')].find((b) => b.textContent.trim() === nombre);
const video = (nombre: string): File => new File(['webm'], nombre, { type: 'video/webm' });

test('una grabación en «Antes de subir» pregunta al salir, y si no sube vuelve ahí', async () => {
  await montar([video('Grabación 1.webm')]);
  expect(pregunta()).toBe(true);

  await act(() => boton('Empezar a subir')!.click());
  await esperar();
  expect(creados).toBe(1); // y no se reintenta sola
  expect(boton('Empezar a subir')).toBeDefined();
  expect(pregunta()).toBe(true);

  await act(() => boton('Descartar')!.click());
  await esperar();
  expect(pregunta()).toBe(false);
});

test('un fichero elegido que espera no pregunta: sigue en el disco', async () => {
  await montar();
  const selector = host.querySelector<HTMLInputElement>('input[type="file"]')!;
  Object.defineProperty(selector, 'files', { configurable: true, value: [video('Boda.webm')] });
  await act(() => {
    selector.dispatchEvent(new Event('change', { bubbles: true }));
  });
  await esperar();
  expect(boton('Empezar a subir')).toBeDefined();
  expect(pregunta()).toBe(false);
});
