/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { docsT } from '../i18n';
import { guardarEntradas, leerEntradas } from './entradasDeFormulario';
import { EntradasRecordadas } from './EntradasRecordadas';

if (!GlobalRegistrator.isRegistered) GlobalRegistrator.register();
const t = docsT('es');
let host: HTMLDivElement;

const pintar = () => void act(() => render(<EntradasRecordadas t={t} />, host));
const casillas = () => [...host.querySelectorAll<HTMLInputElement>('input[type="checkbox"]')];
const pulsar = (el: HTMLElement): void => void act(() => el.click());
const quitar = () => [...host.querySelectorAll<HTMLButtonElement>('li button')];
const cuadro = () => act(() => new Promise<void>((ok) => requestAnimationFrame(() => ok())));

beforeEach(() => {
  host = document.createElement('div');
  document.body.appendChild(host);
});
afterEach(() => {
  act(() => render(null, host));
  host.remove();
  localStorage.clear();
});

test('se enciende sin nada, dice dónde se queda y al apagarlo se borra', () => {
  pintar();
  expect(casillas().map((c) => c.checked)).toEqual([false]);
  expect(host.querySelector('details')).toBeNull();
  const nota = host.querySelector(`[id="${casillas()[0]!.getAttribute('aria-describedby')}"]`)!;
  expect(nota.textContent).toBe(t('pdf.fields.remember.note'));
  pulsar(casillas()[0]!);
  expect(leerEntradas()).toEqual({ numeros: false, lista: [] });
  expect(casillas().map((c) => c.checked)).toEqual([true, false]);
  expect(host.querySelector('summary')!.textContent).toContain('0');
  pulsar(casillas()[0]!);
  expect(leerEntradas()).toBeNull();
  expect(localStorage.length).toBe(0);
});

test('con números y sin ellos', () => {
  const lista = [
    { texto: '12345678Z', campos: [] },
    { texto: 'Oviedo', campos: [] },
  ];
  guardarEntradas({ numeros: true, lista });
  pintar();
  expect(casillas()[1]!.checked).toBe(true);
  pulsar(casillas()[1]!);
  expect(leerEntradas()).toEqual({ numeros: false, lista: [lista[1]!] });
  pulsar(casillas()[1]!);
  expect(leerEntradas()!.numeros).toBe(true);
});

test('se quitan de una en una, y el teclado sigue en la de al lado', async () => {
  guardarEntradas({
    numeros: false,
    lista: ['Ana', 'Eva', 'Leo'].map((texto) => ({ texto, campos: [] })),
  });
  pintar();
  host.querySelector('details')!.open = true;
  expect(quitar().map((b) => b.getAttribute('aria-label'))).toEqual(
    ['Ana', 'Eva', 'Leo'].map((name) => t('pdf.stamp.forget', { name })),
  );
  const queda = async (cual: number) => {
    pulsar(quitar()[cual]!);
    await cuadro();
    return document.activeElement?.getAttribute('aria-label') ?? document.activeElement?.tagName;
  };
  expect(await queda(1)).toBe(t('pdf.stamp.forget', { name: 'Leo' }));
  expect(leerEntradas()!.lista.map((x) => x.texto)).toEqual(['Ana', 'Leo']);
  expect(await queda(1)).toBe(t('pdf.stamp.forget', { name: 'Ana' }));
  expect(await queda(0)).toBe('SUMMARY');
  expect(leerEntradas()!.lista).toEqual([]);
});
