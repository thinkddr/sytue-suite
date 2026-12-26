/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La copia con los cambios comentados: con qué palabras, qué se dice al acabar y qué se pregunta
 * si está firmado.
 */
import { DialogosDelEditor } from '@sytue/ui';
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { docsT } from '../i18n';
import { ErrorPDF } from './api';
import type { Comparador, CopiaComentada } from './fuente';
import { GuardarLosCambios } from './GuardarLosCambios';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
let host: HTMLElement;
let pedidas: CopiaComentada[];
let guarda: (o: CopiaComentada) => Promise<unknown>;

const espera = () => act(() => new Promise((r) => setTimeout(r)));
const dibujar = (x: { alReves?: boolean; conEnlace?: boolean } = {}) =>
  act(() =>
    render(
      <>
        <GuardarLosCambios
          con={
            {
              comentado: (o: CopiaComentada) => {
                pedidas.push(o);
                return guarda(o);
              },
            } as unknown as Comparador
          }
          alReves={false}
          conEnlace
          t={t}
          {...x}
        />
        <DialogosDelEditor />
      </>,
      host,
    ),
  );
const pulsar = async (rotulo: string) => {
  const suyo = [...document.querySelectorAll('button')].find((b) => b.textContent === rotulo)!;
  await act(() => suyo.click());
  await espera();
};
const GUARDAR = t('pdf.compare.saveCopy');
const dice = () => host.querySelector('[role="status"]')!.textContent;
const fallo = () => host.querySelector('[role="alert"]')?.textContent;

beforeEach(() => {
  document.documentElement.lang = 'es';
  pedidas = [];
  guarda = () => Promise.resolve({ path: '/Casos/b (x).pdf', copia: true, pdfa: 'perdido' });
  host = document.createElement('div');
  document.body.append(host);
});
afterEach(async () => {
  await act(() => render(null, host));
  host.remove();
});

test('se guarda, con las palabras de quien la pide, y se puede abrir', async () => {
  await dibujar({ alReves: true });
  await pulsar(GUARDAR);
  expect(pedidas).toMatchObject([
    { alReves: true, firmados: false, sufijo: t('pdf.suffix.compared') },
  ]);
  expect(JSON.parse(pedidas[0]!.rotulos)).toEqual({
    texto: 'Texto',
    imagen: 'Imagen',
    campo: 'Campo',
    comentario: 'Comentario',
    dibujo: t('pdf.compare.drawings'),
    quitado: 'Quitado',
    anadido: 'Añadido',
    cambiado: 'Cambiado',
    movido: 'Movido',
  });
  expect(dice()).toContain(t('pdf.saved.copy', { name: 'b (x).pdf' }));
  expect(dice()).toContain(t('pdf.saved.pdfa.lost'));
  expect(host.querySelector('a')!.getAttribute('href')).toContain(
    `/pdf?path=${encodeURIComponent('/Casos/b (x).pdf')}`,
  );
  await dibujar({ conEnlace: false });
  expect(host.querySelector('a')).toBeNull();
});

test('si está firmado se pregunta, y solo con un sí se pierden las firmas', async () => {
  const firmado = new ErrorPDF('x', 'pdf_invalidates_signatures', 409);
  const bien = guarda;
  guarda = (o) => (o.firmados ? bien(o) : Promise.reject(firmado));
  await dibujar();
  await pulsar(GUARDAR);
  expect(document.body.textContent).toContain(t('pdf.signatures.invalidate.confirm'));
  await pulsar(t('action.cancel'));
  expect(pedidas).toHaveLength(1);
  expect([dice(), fallo()]).toEqual(['', undefined]);
  await pulsar(GUARDAR);
  await pulsar(t('pdf.signatures.invalidate.apply'));
  expect(pedidas.map((p) => p.firmados)).toEqual([false, false, true]);
  expect(dice()).toContain('b (x).pdf');
});

test('mientras se guarda no se pide otra vez, y lo que falla se dice', async () => {
  let falla: (e: unknown) => void = () => undefined;
  guarda = () => new Promise((_, r) => (falla = r));
  await dibujar();
  await pulsar(GUARDAR);
  expect(dice()).toBe(t('pdf.working'));
  await pulsar(GUARDAR);
  expect(pedidas).toHaveLength(1);
  falla(new ErrorPDF('x', 'nada', 500));
  await espera();
  expect(fallo()).toBe(t('pdf.error.apply'));
  expect(dice()).toBe('');
});
