/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * CREAR UNA CARTERA.
 *
 * Como «Crear → Portfolio PDF» de Foxit: el documento abierto y los ficheros de Drive
 * que se escriben van tal cual, cada uno en su carpeta, con la portada y las columnas
 * en el idioma de quien la crea.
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

beforeEach(() => {
  host = document.createElement('div');
  document.body.appendChild(host);
});
afterEach(() => {
  act(() => render(null, host));
  host.remove();
});

const contenido = {
  paginas: [],
  total: 3,
  indice: null,
  enlaces: null,
  adjuntos: null,
  anotaciones: null,
  campos: null,
} as unknown as Contenido;

test('la cartera lleva cada ruta con su carpeta, y la portada en el idioma de quien la crea', () => {
  let pedido: Record<string, unknown> | undefined;
  act(() => {
    render(
      <Dialogos
        dialogo="cartera"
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
        paginaActual={1}
      />,
      host,
    );
  });
  // El Modal se pinta en un portal, fuera de `host`.
  expect(document.body.textContent).toContain(t('pdf.dialog.cartera.title'));
  const lista = document.querySelector('textarea')!;
  expect(lista.required).toBe(false); // el documento abierto solo ya es una cartera
  act(() => {
    lista.value = '/Documentos/anexo.pdf\nFacturas/2025\n/Drive/marzo.pdf\n/Fotos/recibo.jpg';
    lista.dispatchEvent(new Event('input', { bubbles: true }));
  });
  expect(document.body.textContent).toContain(t('pdf.dialog.cartera.hint', { n: 3 }));
  act(() => {
    document.querySelector('form')!.dispatchEvent(new Event('submit', { cancelable: true }));
  });
  expect(pedido).toEqual({
    op: 'cartera',
    rutas: ['/Documentos/anexo.pdf', '/Drive/marzo.pdf', '/Fotos/recibo.jpg'],
    carpetas: ['', 'Facturas/2025', 'Facturas/2025'],
    campos: {
      inicial: 1,
      titulo: t('pdf.portfolio.new.title'),
      aviso: t('pdf.portfolio.new.notice'),
      columnas: JSON.stringify(['Nombre', 'Descripción', 'Modificado', 'Tamaño']),
    },
    sufijo: t('pdf.suffix.cartera'),
  });
});
