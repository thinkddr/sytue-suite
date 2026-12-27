/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Preguntar por una foto de la bóveda (ADR 0098): el visor avisa de que la foto sale del
 * cifrado, no manda nada hasta que se pregunta, y entonces manda la foto REDUCIDA y no su
 * id, que el servidor no puede abrir.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, beforeAll, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { useT as traductor } from '../i18n/index.js';
import type { Foto } from '../client/photosApi.js';
import { Visor, type FuentePrivada } from './Visor.js';

const JPEG = new Uint8Array([0xff, 0xd8, 0xff, 0xe0, 1, 2, 3, 4, 5]);
const t = traductor('es');
const g = globalThis as unknown as Record<string, unknown>;
const pedidas: { url: string; cuerpo: string }[] = [];
const lienzos: [number, number][] = [];
let registrado = false;
let antes: { fetch: unknown; bitmap: unknown };
let host: HTMLElement;

beforeAll(() => {
  if (typeof document === 'undefined') {
    GlobalRegistrator.register();
    registrado = true;
  }
  antes = { fetch: g.fetch, bitmap: g.createImageBitmap };
  g.fetch = (url: string, init?: RequestInit) => {
    if (!String(url).endsWith('/api/preguntar')) return new Promise<Response>(() => {});
    pedidas.push({ url: String(url), cuerpo: String(init?.body) });
    return Promise.resolve(Response.json({ texto: 'Una playa.', respuesta: 'Una playa.' }));
  };
  // happy-dom no pinta: basta con saber a qué tamaño se reduce.
  g.createImageBitmap = async () => ({ width: 4000, height: 3000, close: () => {} });
  const lienzo = HTMLCanvasElement.prototype as unknown as Record<string, unknown>;
  lienzo.getContext = () => ({ drawImage: () => {} });
  lienzo.toBlob = function (this: HTMLCanvasElement, ok: (b: Blob) => void) {
    lienzos.push([this.width, this.height]);
    ok(new Blob([JPEG], { type: 'image/jpeg' }));
  };
});
afterEach(() => {
  act(() => render(null, host));
  host.remove();
});
afterAll(async () => {
  g.fetch = antes.fetch;
  g.createImageBitmap = antes.bitmap;
  if (registrado) await GlobalRegistrator.unregister();
});

const foto = {
  id: 'secreta-1',
  name: 'playa.jpg',
  width: 4000,
  height: 3000,
  sizeBytes: 1000,
  favorite: false,
  takenAt: '2026-09-10T12:00:00Z',
  takenAtFromExif: true,
} as unknown as Foto;

function montar(original: Blob | undefined): HTMLDialogElement {
  const privada: FuentePrivada = {
    url: 'blob:foto',
    original,
    onEditar: () => {},
    albumes: [],
    onAlbum: () => {},
    onNuevoAlbum: () => {},
  };
  host = document.createElement('div');
  document.body.appendChild(host);
  act(() =>
    render(
      <Visor persona="u1" foto={foto} privada={privada} t={t} locale="es" onClose={() => {}} />,
      host,
    ),
  );
  const d = host.querySelector('dialog')!;
  act(() => {
    d.dispatchEvent(new KeyboardEvent('keydown', { key: 'i', bubbles: true, cancelable: true }));
  });
  return d;
}

test('sin la foto descifrada no se ofrece preguntar', () => {
  const d = montar(undefined);
  expect(d.textContent).toContain(t('viewer.encryptedNote'));
  expect(d.querySelector('[data-ia-cifrada]')).toBeNull();
});

test('avisa, espera a la pregunta y manda la foto reducida sin su id', async () => {
  const d = montar(new Blob([JPEG], { type: 'image/jpeg' }));
  expect(d.querySelector('[data-ia-cifrada]')).not.toBeNull();
  expect(pedidas).toEqual([]);
  const campo = d.querySelector<HTMLInputElement>(`[placeholder="${t('viewer.askPlaceholder')}"]`)!;
  act(() => {
    campo.value = '¿Dónde es?';
    campo.dispatchEvent(new Event('input', { bubbles: true }));
  });
  await act(async () => {
    campo.closest('form')!.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    for (let i = 0; i < 20 && pedidas.length === 0; i++) await new Promise((r) => setTimeout(r, 5));
  });
  expect(lienzos).toEqual([[512, 384]]);
  expect(pedidas.map((p) => JSON.parse(p.cuerpo))).toEqual([
    { imagen: Buffer.from(JPEG).toString('base64'), pregunta: '¿Dónde es?' },
  ]);
  expect(pedidas[0]!.cuerpo).not.toContain('secreta-1');
});
