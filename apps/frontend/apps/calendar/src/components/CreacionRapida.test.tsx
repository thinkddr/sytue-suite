/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * CREACIÓN RÁPIDA: título e Intro. Lo que se vigila es que lo escrito no se pierda —ni si
 * falla el guardado, ni al pulsar fuera, ni al pasar al formulario o a otro hueco— y que
 * vacía no guarde nada y se quite sola.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
// `useT` no es un hook: devuelve el traductor ya atado a un idioma.
import { useT as traductor } from '../i18n/index.js';
import { CreacionRapida, type Hueco } from './CreacionRapida.js';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register();
afterEach(() => render(null, document.body));
afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

const t = traductor('es');
const hueco = (h: number): Hueco => ({
  start: new Date(2026, 10, 11, h, 0),
  end: new Date(2026, 10, 11, h + 1, 0),
  anchor: new DOMRect(100, h * 48, 120, 48),
});

function montar(falla = false) {
  const hechos: string[] = [];
  const pintar = (h: Hueco): Promise<void> =>
    act(() =>
      render(
        <CreacionRapida
          t={t}
          locale="es"
          hueco={h}
          onGuardar={async (titulo) => {
            hechos.push(`guardar ${titulo}`);
            if (falla) throw new Error('503');
          }}
          onMas={(titulo) => hechos.push(`mas ${titulo}`)}
          onClose={() => hechos.push('cerrar')}
        />,
        document.body,
      ),
    ) as unknown as Promise<void>;
  return { hechos, pintar };
}
const campo = (): HTMLInputElement => document.querySelector('[role="dialog"] input')!;
async function escribir(texto: string): Promise<void> {
  await act(() => {
    campo().value = texto;
    campo().dispatchEvent(new Event('input', { bubbles: true }));
  });
}
const enviar = (): Promise<void> =>
  act(async () => {
    document
      .querySelector('form')!
      .dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    await new Promise((r) => setTimeout(r, 0));
  }) as Promise<void>;
const pulsarFuera = (): Promise<void> =>
  act(() => {
    document.body.dispatchEvent(new Event('pointerdown', { bubbles: true }));
  }) as unknown as Promise<void>;

test('dice cuándo, el foco va al título e Intro guarda', async () => {
  const { hechos, pintar } = montar();
  await pintar(hueco(9));
  expect(document.querySelector('[role="dialog"]')!.textContent).toContain('09:00');
  expect(document.activeElement).toBe(campo());
  await enviar();
  expect(hechos).toEqual([]); // sin título no hay evento
  await escribir('  Dentista ');
  await enviar();
  expect(hechos).toEqual(['guardar Dentista']);
});

test('si no se pudo guardar, lo escrito sigue ahí y se puede reintentar', async () => {
  const { hechos, pintar } = montar(true);
  await pintar(hueco(9));
  await escribir('Dentista');
  await enviar();
  expect(campo().value).toBe('Dentista');
  await enviar();
  expect(hechos).toEqual(['guardar Dentista', 'guardar Dentista']);
});

test('pulsar fuera cierra solo si está vacío, y otro hueco conserva el título', async () => {
  const { hechos, pintar } = montar();
  await pintar(hueco(9));
  await pulsarFuera();
  expect(hechos).toEqual(['cerrar']);
  await escribir('Dentista');
  await pulsarFuera();
  expect(hechos).toEqual(['cerrar']);
  await pintar(hueco(12));
  expect(campo().value).toBe('Dentista');
  expect(document.querySelector('[role="dialog"]')!.textContent).toContain('12:00');
});

test('«Más opciones» se lleva el título, y Escape cierra', async () => {
  const { hechos, pintar } = montar();
  await pintar(hueco(9));
  await escribir('Dentista');
  await act(() => {
    [...document.querySelectorAll('button')]
      .find((b) => b.textContent?.trim() === 'Más opciones')!
      .click();
    campo().dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
  });
  expect(hechos).toEqual(['mas Dentista', 'cerrar']);
});
