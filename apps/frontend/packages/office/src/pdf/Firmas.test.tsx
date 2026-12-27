/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Ver qué ha cambiado» en el panel «Firmas»: en cada firma con cambios posteriores, comparar lo
 * que se firmó con lo que hay.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { docsT } from '../i18n';
import { ErrorPDF, type Contenido } from './api';
import { FuenteContext, fuenteDelServidor, type Comparador } from './fuente';
import { Firmas } from './Paneles';
import type { Comparado } from './VistaComparada';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
const firma = (alcance: string) => ({
  nombre: 'Ana',
  veredicto: 'valida',
  confianza: 'sin_anclas',
  cambios: { alcance },
});
const SALE = { otro: { paginas: [] }, resultado: { cambios: [] } };
let host: HTMLElement;
let pedidas: unknown[];
let sale: Comparado[];
let compara: () => Promise<unknown>;

let guardarAntes: (() => Promise<boolean>) | undefined;

const espera = () => act(() => new Promise((r) => setTimeout(r)));
const pintar = (contenido = { firmas: [{ nombre: 'Ana' }] } as unknown as Contenido) =>
  act(() =>
    render(
      <FuenteContext.Provider
        value={{
          ...fuenteDelServidor('/a.pdf'),
          verificar: () =>
            Promise.resolve({
              firmas: ['otros', 'ninguno', 'formulario'].map(firma),
              anclas: true,
            } as never),
          compararCon: (que, clave) => {
            pedidas.push([que, clave]);
            return { comparar: compara } as unknown as Comparador;
          },
        }}
      >
        <Firmas
          contenido={contenido}
          t={t}
          path="/a.pdf"
          clave="mía"
          onAplicar={() => Promise.resolve(true)}
          trabajando={false}
          onComparado={(c) => sale.push(c)}
          onGuardarAntes={guardarAntes}
        />
      </FuenteContext.Provider>,
      host,
    ),
  );
const botones = (rotulo: string) =>
  [...host.querySelectorAll('button')].filter((b) => b.textContent!.trim() === rotulo);
const verificar = async () => {
  await act(() => botones(t('pdf.verify.run'))[0]!.click());
  await espera();
};
const ver = () => botones(t('pdf.compare.sinceSigned'));

beforeEach(() => {
  pedidas = [];
  sale = [];
  guardarAntes = undefined;
  compara = () => Promise.resolve(SALE);
  host = document.createElement('div');
  document.body.append(host);
});
afterEach(async () => {
  await act(() => render(null, host));
  host.remove();
});

test('solo en las que tienen cambios, y con la suya', async () => {
  await pintar();
  await verificar();
  expect(ver()).toHaveLength(2);
  await act(() => ver()[1]!.click());
  await espera();
  // Contadas desde uno, y la segunda no tiene botón.
  expect(pedidas).toEqual([[{ firma: 3 }, 'mía']]);
  expect(sale.map((c) => [c.nombre, c.firmado])).toEqual([[t('pdf.compare.signed'), true]]);
});

test('si no se puede leer lo que se firmó, se dice ahí', async () => {
  compara = () => Promise.reject(new ErrorPDF('x', 'pdf_signed_version', 422));
  await pintar();
  await verificar();
  await act(() => ver()[0]!.click());
  await espera();
  expect(host.querySelector('[role="alert"]')!.textContent).toBe(t('pdf.error.signedVersion'));
  expect(ver()[0]!.disabled).toBe(false);
  expect(sale).toEqual([]);
});

test('lo que llega cuando ya se mira otro documento no se abre', async () => {
  let llega: (x: unknown) => void = () => undefined;
  compara = () => new Promise((r) => (llega = r));
  await pintar();
  await verificar();
  await act(() => ver()[0]!.click());
  expect(ver()[0]!.disabled).toBe(true);
  await pintar({ firmas: [{ nombre: 'Ana' }] } as unknown as Contenido);
  llega(SALE);
  await espera();
  expect(sale).toEqual([]);
});

test('antes de comparar guarda lo que se estaba rellenando aunque relea el documento', async () => {
  const orden: string[] = [];
  guardarAntes = async () => {
    orden.push('guardar');
    await pintar({ firmas: [{ nombre: 'Ana' }] } as unknown as Contenido);
    return true;
  };
  compara = () => {
    orden.push('comparar');
    return Promise.resolve(SALE);
  };
  await pintar();
  await verificar();
  await act(() => ver()[0]!.click());
  await espera();
  expect(orden).toEqual(['guardar', 'comparar']);
  expect(pedidas).toEqual([[{ firma: 1 }, 'mía']]);
  expect(sale).toHaveLength(1);
});

test('si falla el guardado previo no compara ni abre nada', async () => {
  guardarAntes = () => Promise.resolve(false);
  await pintar();
  await verificar();
  await act(() => ver()[0]!.click());
  await espera();
  expect(pedidas).toEqual([]);
  expect(sale).toEqual([]);
  expect(ver()[0]!.disabled).toBe(false);
});
