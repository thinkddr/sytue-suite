/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { docsT, type DocsKey } from '../i18n';
import { ErrorPDF, type Pagina } from './api';
import { mensajeDeError } from './errores';
import { TamanoDePaginas } from './TamanoDePaginas';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
let host: HTMLDivElement;
let pedidos: Record<string, unknown>[];

beforeEach(() => {
  pedidos = [];
  host = document.createElement('div');
  document.body.appendChild(host);
  act(() =>
    render(
      <TamanoDePaginas
        t={t}
        paginas={[{ ancho: 300, alto: 200 } as Pagina, { ancho: 612, alto: 792 } as Pagina]}
        onAplicar={(cuerpo) => {
          pedidos.push(cuerpo);
          return Promise.resolve(true);
        }}
        trabajando={false}
      />,
      host,
    ),
  );
});
afterEach(() => {
  act(() => render(null, host));
  host.remove();
});

const campo = <E extends HTMLInputElement | HTMLSelectElement>(clave: DocsKey): E => {
  const rotulo = [...host.querySelectorAll('label')].find((l) =>
    l.textContent?.startsWith(t(clave)),
  );
  if (!rotulo) throw new Error(`no hay «${t(clave)}»`);
  return rotulo.querySelector<E>('input, select')!;
};
const poner = (clave: DocsKey, valor: string): Promise<void> =>
  act(async () => {
    const c = campo(clave);
    c.value = valor;
    c.dispatchEvent(new Event(c.tagName === 'SELECT' ? 'change' : 'input', { bubbles: true }));
  });
const mandar = async (): Promise<unknown> => {
  await act(async () => {
    host
      .querySelector('form')!
      .dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
  });
  return pedidos.at(-1);
};

test('de serie pasa todo a A4, cada página como está, y a una copia con su nombre', async () => {
  expect(await mandar()).toEqual({
    op: 'tamano',
    campos: { papel: '595.28,841.89', contenido: 'ajustar' },
    sufijo: 'otro tamaño',
  });
});

test('a medida va en milímetros, y lo elegido se manda como lo pide el motor', async () => {
  await poner('pdf.poster.paper', 'medida');
  await poner('pdf.tools.size.width', '254');
  await poner('pdf.tools.size.height', '50.8');
  await poner('layout.orientation', 'vertical');
  await poner('pdf.tools.size.content', 'igual');
  await poner('pdf.dialog.firmar.posicion', 'superior-izquierda');
  await poner('pdf.tools.size.margin', '12.7');
  await poner('pdf.dialog.organizar.pages', ' 1 ');
  expect(await mandar()).toMatchObject({
    campos: {
      papel: '720,144',
      orientacion: 'vertical',
      contenido: 'igual',
      posicion: 'superior-izquierda',
      margen: '36',
      paginas: '1',
    },
  });
  // Entre los dos márgenes ha de quedar hoja.
  expect(campo<HTMLInputElement>('pdf.tools.size.margin').max).toBe('24');
});

test('el de la primera página iguala a ella las demás', async () => {
  expect(() => campo('pdf.tools.size.width')).toThrow();
  await poner('pdf.poster.paper', 'primera');
  expect(await mandar()).toMatchObject({ campos: { papel: '300,200' } });
});

test('si ya medían eso, se dice', () => {
  expect(mensajeDeError(new ErrorPDF('no', 'pdf_size_same', 422), t, 'pdf.error.apply')).toBe(
    t('pdf.error.sizeSame'),
  );
});
