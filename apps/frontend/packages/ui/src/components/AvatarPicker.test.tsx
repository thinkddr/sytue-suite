/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * LA FOTO DEL AVATAR, CON Y SIN ENCUADRE.
 *
 * - sin `encuadrar` (Contactos) la foto se recorta al centro y se entrega en el acto;
 * - con él, no se entrega hasta que lo que pinta la app dice con qué recorte, y cancelar
 *   no entrega nada. El diálogo de verdad es de Mi cuenta y se prueba allí;
 * - un tipo que no se admite se dice sin llegar a pedir el recorte.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { I18nProvider } from '@sytue/i18n/preact';
import type { FotoPorEncuadrar } from './AvatarPicker.js';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register({ url: 'https://id.sytue.test/account' });
const { AvatarPicker } = await import('./AvatarPicker.js');
const { encuadreEn, recorteDe } = await import('../lib/avatarImage.js');

const originales = {
  bitmap: globalThis.createImageBitmap,
  getContext: HTMLCanvasElement.prototype.getContext,
  toDataURL: HTMLCanvasElement.prototype.toDataURL,
};
let recortes: number[][] = [];
let entregadas: string[] = [];
let errores: string[] = [];

beforeEach(() => {
  recortes = [];
  entregadas = [];
  errores = [];
  // Una foto vertical de 400×800.
  globalThis.createImageBitmap = (async () => ({
    width: 400,
    height: 800,
    close: () => {},
  })) as unknown as typeof createImageBitmap;
  HTMLCanvasElement.prototype.getContext = (() => ({
    drawImage: (_: unknown, ...n: number[]) => recortes.push(n.slice(0, 4)),
  })) as unknown as typeof HTMLCanvasElement.prototype.getContext;
  HTMLCanvasElement.prototype.toDataURL = () => 'data:image/jpeg;base64,AAAA';
});

afterEach(() => {
  act(() => render(null, document.body));
  document.body.innerHTML = '';
  globalThis.createImageBitmap = originales.bitmap;
  HTMLCanvasElement.prototype.getContext = originales.getContext;
  HTMLCanvasElement.prototype.toDataURL = originales.toDataURL;
});

afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

/** Un diálogo mínimo: aquí se prueba la costura, no el de Mi cuenta. */
const encuadrar = (f: FotoPorEncuadrar) => (
  <div role="dialog">
    <button onClick={() => f.onUsar({ x: 0, y: 0, zoom: 1 })}>usar</button>
    <button onClick={f.onCancelar}>cancelar</button>
    <button onClick={f.onFallo}>fallo</button>
  </div>
);

async function subir(conEncuadre: boolean, tipo = 'image/png'): Promise<void> {
  act(() =>
    render(
      <I18nProvider locale="es">
        <AvatarPicker
          name="Ana"
          hasPhoto={false}
          labels={{
            change: 'Cambiar',
            add: 'Añadir',
            presets: 'Colores',
            upload: 'Subir',
            remove: 'Quitar',
            error: (c) => c,
          }}
          onPick={(uri) => void entregadas.push(uri)}
          onError={(m) => void errores.push(m)}
          encuadrar={conEncuadre ? encuadrar : undefined}
        />
      </I18nProvider>,
      document.body,
    ),
  );
  act(() => document.querySelector<HTMLButtonElement>('button[aria-label="Añadir"]')!.click());
  const campo = document.querySelector<HTMLInputElement>('input[type="file"]')!;
  Object.defineProperty(campo, 'files', { value: [new File(['x'], 'foto', { type: tipo })] });
  await act(async () => {
    campo.dispatchEvent(new Event('change', { bubbles: true }));
    await new Promise((r) => setTimeout(r, 5));
  });
}

const dialogo = (): HTMLElement | null => document.querySelector('[role="dialog"]');

async function pulsar(texto: string): Promise<void> {
  const b = [...dialogo()!.querySelectorAll('button')].find((x) => x.textContent?.trim() === texto);
  await act(async () => {
    b!.click();
    await new Promise((r) => setTimeout(r, 5));
  });
}

test('recorteDe: centrado por defecto, y nunca fuera de la foto', () => {
  expect(recorteDe(400, 800)).toEqual({ sx: 0, sy: 200, lado: 400 });
  expect(recorteDe(400, 800, { x: 5, y: -3, zoom: 2 })).toEqual({ sx: 200, sy: 0, lado: 200 });
  // Ida y vuelta, y el eje sin recorrido se queda centrado.
  expect(encuadreEn(400, 800, 1, 50, 100)).toEqual({ x: 0.5, y: 0.25, zoom: 1 });
});

test('sin encuadre se entrega en el acto, recortada al centro', async () => {
  await subir(false);
  expect(dialogo()).toBeNull();
  expect(recortes).toEqual([[0, 200, 400, 400]]);
  expect(entregadas).toHaveLength(1);
});

test('con `encuadrar` no sale nada hasta que se dice cómo, y sale así', async () => {
  await subir(true);
  expect(entregadas).toEqual([]);
  await pulsar('usar');
  expect(recortes).toEqual([[0, 0, 400, 400]]);
  expect(entregadas).toHaveLength(1);
  expect(dialogo()).toBeNull();
});

test('cancelar, o no poder abrirla, la quita sin entregar nada', async () => {
  await subir(true);
  await pulsar('cancelar');
  expect(dialogo()).toBeNull();
  await subir(true);
  await pulsar('fallo');
  expect(dialogo()).toBeNull();
  expect(errores).toEqual(['read']);
  expect(entregadas).toEqual([]);
});

test('un tipo que no se admite se dice, sin abrir el diálogo', async () => {
  await subir(true, 'image/svg+xml');
  expect(dialogo()).toBeNull();
  expect(errores).toEqual(['format']);
});
