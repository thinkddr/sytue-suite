/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El diálogo «Comparar»: con qué documento, su contraseña si la pide, y qué pasa si no se puede.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { docsT } from '../i18n';
import { ErrorPDF } from './api';
import { Comparar } from './Comparar';
import { FuenteContext, fuenteDelServidor, type Comparador, type OtroPdf } from './fuente';
import type { Comparado } from './VistaComparada';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
const SALE = { otro: { paginas: [] }, resultado: { cambios: [] } };
let host: HTMLElement;
let pedidos: [OtroPdf, string | undefined][];
let sueltos: number;
let sale: Comparado[];
/** Lo que pasa al abrir el otro. */
let abre: (o: OtroPdf) => Promise<unknown>;

const dibujar = (local = false) =>
  act(() =>
    render(
      <FuenteContext.Provider
        value={{
          ...fuenteDelServidor('/a.pdf'),
          local,
          compararCon: (otro, clave) => {
            if ('firma' in otro) throw new Error('no va de firmas');
            pedidos.push([otro, clave]);
            return {
              comparar: () => abre(otro),
              soltar: () => sueltos++,
            } as unknown as Comparador;
          },
        }}
      >
        <Comparar t={t} path="/a.pdf" clave="mía" onComparado={(c) => sale.push(c)} />
      </FuenteContext.Provider>,
      host,
    ),
  );
const escribir = (sel: string, valor: string) =>
  act(() => {
    const c = host.querySelector<HTMLInputElement>(sel)!;
    c.value = valor;
    c.dispatchEvent(new Event('input', { bubbles: true }));
  });
const comparar = () =>
  act(async () => {
    host.querySelector('form')!.requestSubmit();
    await new Promise((r) => setTimeout(r));
  });
const fallo = () => host.querySelector('[role="alert"]')?.textContent;
const RUTA = 'input:not([type])';
const CLAVE = 'input[type="password"]';

beforeEach(() => {
  pedidos = [];
  sueltos = 0;
  sale = [];
  abre = () => Promise.resolve(SALE);
  host = document.createElement('div');
  document.body.append(host);
});
afterEach(async () => {
  await act(() => render(null, host));
  host.remove();
});

test('con una ruta: lo que sale se entrega, sin soltar el otro', async () => {
  await dibujar();
  // En el servidor no se elige uno del equipo.
  expect(host.querySelector('input[type="file"]')).toBeNull();
  await escribir(RUTA, ' /b.pdf ');
  await comparar();
  expect(pedidos).toEqual([[{ de: '/b.pdf', clave: '' }, 'mía']]);
  expect(sale.map((c) => [c.nombre, c.otro.paginas])).toEqual([['/b.pdf', []]]);
  expect(sueltos).toBe(0);
  expect(fallo()).toBeUndefined();
});

test('pide la contraseña del otro cuando hace falta, y dice si no es', async () => {
  abre = ({ clave }) =>
    clave === 'abre'
      ? Promise.resolve(SALE)
      : Promise.reject(new ErrorPDF('x', 'pdf_password_required'));
  await dibujar();
  await escribir(RUTA, '/b.pdf');
  expect(host.querySelector(CLAVE)).toBeNull();
  await comparar();
  expect(document.activeElement === host.querySelector(CLAVE)).toBe(true);
  expect(fallo()).toBeUndefined();
  await escribir(CLAVE, 'no es');
  await comparar();
  expect(fallo()).toBe(t('sheet.msg.wrongPassword'));
  await escribir(CLAVE, 'abre');
  await comparar();
  expect(sale).toHaveLength(1);
  expect(sueltos).toBe(2);
  // Es de ese documento: con otro se empieza de nuevo.
  await escribir(RUTA, '/c.pdf');
  expect(host.querySelector(CLAVE)).toBeNull();
});

test('lo que no se puede se dice ahí, y se puede corregir', async () => {
  await dibujar();
  await escribir(RUTA, '/b.pdf');
  abre = () => Promise.reject(new ErrorPDF('x', 'download_failed', 404));
  await comparar();
  expect(fallo()).toBe(t('pdf.dialog.comparar.error'));
  abre = () => Promise.reject(new ErrorPDF('x', 'nada', 500));
  await comparar();
  expect(fallo()).toBe(t('pdf.compare.failed'));
  expect(sale).toEqual([]);
  expect(sueltos).toBe(2);
});

test('en el dispositivo, también uno del equipo', async () => {
  await dibujar(true);
  await escribir(RUTA, '/b.pdf');
  const f = new File(['%PDF'], 'v2.pdf');
  const campo = host.querySelector<HTMLInputElement>('input[type="file"]')!;
  Object.defineProperty(campo, 'files', { configurable: true, value: [f] });
  await act(() => {
    campo.dispatchEvent(new Event('change', { bubbles: true }));
  });
  expect(host.querySelector<HTMLInputElement>(RUTA)!.value).toBe('');
  await comparar();
  expect(pedidos[0]![0].de === f).toBe(true);
  expect(sale[0]!.nombre).toBe('v2.pdf');
});

test('si se cierra a medias, el otro no se queda abierto', async () => {
  let abierto: (x: unknown) => void = () => undefined;
  abre = () => new Promise((r) => (abierto = r));
  await dibujar();
  await escribir(RUTA, '/b.pdf');
  await comparar();
  await act(() => render(null, host));
  abierto(SALE);
  await new Promise((r) => setTimeout(r));
  expect(sale).toEqual([]);
  expect(sueltos).toBe(1);
});
