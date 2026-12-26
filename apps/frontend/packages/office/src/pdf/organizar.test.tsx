/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * REEMPLAZAR PÁGINAS, y elegir cuáles se insertan, desde «Organizar».
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { docsT } from '../i18n';
import type { Contenido } from './api';
import { Dialogos } from './Paneles';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
let host: HTMLDivElement;
let pedido: Record<string, unknown> | undefined;

beforeEach(() => {
  pedido = undefined;
  host = document.createElement('div');
  document.body.appendChild(host);
  const contenido = {
    paginas: [],
    total: 9,
    indice: null,
    enlaces: null,
    adjuntos: null,
    anotaciones: null,
    campos: null,
  } as unknown as Contenido;
  act(() => {
    render(
      <Dialogos
        dialogo="organizar"
        onCerrar={() => undefined}
        t={t}
        contenido={contenido}
        path="/PDF/Contrato.pdf"
        clave=""
        onAplicar={(c) => {
          pedido = c;
          return Promise.resolve(true);
        }}
        trabajando={false}
        svgs={{}}
        onRestaurada={() => undefined}
        paginaActual={3}
      />,
      host,
    );
  });
});
afterEach(() => {
  act(() => render(null, host));
  host.remove();
});

/** El control cuyo rótulo empieza por `texto`. */
function control<T extends HTMLElement>(texto: string): T {
  const rotulo = [...document.querySelectorAll('label')].find((l) =>
    (l.textContent ?? '').trim().startsWith(texto),
  );
  const c = rotulo?.querySelector('input,textarea,select');
  if (!c) throw new Error(`no hay «${texto}»`);
  return c as unknown as T;
}

async function escribir(texto: string, valor: string): Promise<void> {
  const c = control<HTMLInputElement>(texto);
  await act(async () => {
    c.value = valor;
    c.dispatchEvent(new Event(c.tagName === 'SELECT' ? 'change' : 'input', { bubbles: true }));
  });
}

async function marcar(texto: string): Promise<void> {
  const c = control<HTMLInputElement>(texto);
  await act(async () => {
    c.checked = true;
    c.dispatchEvent(new Event('change', { bubbles: true }));
  });
}

async function aplicar(): Promise<void> {
  const form = document.querySelector('form');
  await act(async () => {
    form?.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
  });
}

test('reemplazar manda las que se quitan, los ficheros, cuáles de sus páginas y si se conserva lo puesto', async () => {
  await marcar(t('pdf.op.reemplazar'));
  await escribir(t('pdf.insert.replaced'), '2-3');
  await escribir(t('pdf.insert.newList'), '/PDF/Anexo.pdf\n');
  await aplicar();
  expect(pedido).toEqual({
    op: 'paginas',
    campos: { op: 'reemplazar', paginas: '2-3' },
    rutas: ['/PDF/Anexo.pdf'],
    sufijo: 'con páginas nuevas',
  });
  await escribir(t('pdf.insert.from'), '1,4');
  await marcar(t('pdf.insert.keep'));
  await aplicar();
  expect(pedido?.campos).toEqual({
    op: 'reemplazar',
    paginas: '2-3',
    de: '1,4',
    conservar: '1',
  });
});

test('insertar de un fichero puede traer solo unas páginas; en blanco no lo pregunta', async () => {
  await marcar(t('pdf.op.insertar'));
  expect(() => control(t('pdf.insert.from'))).toThrow();
  await escribir(t('pdf.insert.what'), 'files');
  await escribir(t('pdf.insert.filesList'), '/PDF/Anexo.pdf');
  await escribir(t('pdf.insert.from'), '5');
  expect(() => control(t('pdf.insert.keep'))).toThrow();
  await aplicar();
  expect(pedido?.campos).toEqual({ op: 'insertar', tras: '3', de: '5' });
  expect(pedido?.rutas).toEqual(['/PDF/Anexo.pdf']);
});
