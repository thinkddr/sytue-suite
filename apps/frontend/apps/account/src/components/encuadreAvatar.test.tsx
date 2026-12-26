/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Encuadrar la foto de perfil: nada se entrega hasta «Usar», y sale el recorte que se
 * eligió con los deslizadores o arrastrando; «Cancelar» no entrega nada.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { I18nProvider } from '@sytue/i18n/preact';
import { useT as traductor } from '../i18n/index.js';
import { es } from '../i18n/messages/es.js';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register({ url: 'https://id.sytue.test/account' });
const { AvatarPicker } = await import('@sytue/ui');
const { EncuadreAvatar } = await import('./EncuadreAvatar.js');
const t = traductor('es');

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

async function subir(tipo = 'image/png'): Promise<void> {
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
          encuadrar={(foto) => <EncuadreAvatar t={t} {...foto} />}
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

async function fotoAbierta(): Promise<void> {
  const img = dialogo()!.querySelector('img')!;
  Object.defineProperty(img, 'naturalWidth', { value: 400 });
  Object.defineProperty(img, 'naturalHeight', { value: 800 });
  await act(async () => void img.dispatchEvent(new Event('load')));
}

const deslizador = (rotulo: string): HTMLInputElement => {
  const et = [...dialogo()!.querySelectorAll('label')].find((l) => l.textContent === rotulo)!;
  return document.getElementById(et.htmlFor) as HTMLInputElement;
};

function mover(rotulo: string, valor: number): void {
  act(() => {
    const d = deslizador(rotulo);
    d.value = String(valor);
    d.dispatchEvent(new Event('input', { bubbles: true }));
  });
}

async function pulsar(texto: string): Promise<void> {
  const b = [...dialogo()!.querySelectorAll('button')].find((x) => x.textContent?.trim() === texto);
  await act(async () => {
    b!.click();
    await new Promise((r) => setTimeout(r, 5));
  });
}

test('con encuadre no sale nada hasta «Usar», y sale lo que se eligió', async () => {
  await subir();
  expect(dialogo()?.textContent).toContain(es['crop.title']);
  await fotoAbierta();
  expect(entregadas).toEqual([]);
  // La foto es vertical: de ancho no hay por dónde moverla hasta ampliarla.
  expect(deslizador(es['crop.x']).disabled).toBe(true);
  mover(es['crop.y'], 0);
  await pulsar(es['crop.use']);
  expect(recortes).toEqual([[0, 0, 400, 400]]);
  expect(entregadas).toHaveLength(1);
  expect(dialogo()).toBeNull();
});

test('ampliar no mueve el centro', async () => {
  await subir();
  await fotoAbierta();
  mover(es['crop.y'], 0); // el cuadrado va de 0 a 400: su centro está en 200
  mover(es['crop.zoom'], 2);
  expect(deslizador(es['crop.x']).disabled).toBe(false);
  await pulsar(es['crop.use']);
  expect(recortes).toEqual([[100, 100, 200, 200]]);
});

test('arrastrar la foto hacia abajo enseña lo de arriba', async () => {
  await subir();
  await fotoAbierta();
  const zona = dialogo()!.querySelector<HTMLElement>('[data-encuadre]')!;
  const puntero = (tipo: string, y: number): void => {
    act(
      () =>
        void zona.dispatchEvent(
          new PointerEvent(tipo, {
            pointerId: 1,
            button: 0,
            clientX: 0,
            clientY: y,
            bubbles: true,
          }),
        ),
    );
  };
  puntero('pointerdown', 0);
  puntero('pointermove', 56); // un cuarto de los 224 px del círculo: 100 px de la foto
  puntero('pointerup', 56);
  await pulsar(es['crop.use']);
  expect(recortes).toEqual([[0, 100, 400, 400]]);
});

test('«Cancelar» no entrega nada', async () => {
  await subir();
  await fotoAbierta();
  await pulsar('Cancelar');
  expect(dialogo()).toBeNull();
  expect(entregadas).toEqual([]);
});

test('un tipo que no se admite se dice, sin abrir el diálogo', async () => {
  await subir('image/svg+xml');
  expect(dialogo()).toBeNull();
  expect(errores).toEqual(['format']);
});
