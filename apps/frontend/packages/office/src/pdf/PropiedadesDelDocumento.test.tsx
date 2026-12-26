/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { docsT } from '../i18n';
import type { Contenido } from './api';
import { PropiedadesDelDocumento } from './PropiedadesDelDocumento';
import { cambiosDePropias } from './propiedades';
import vectores from '../../test/vectores/certipdf-propiedades.json';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
let montado: HTMLElement | null = null;

afterEach(() => {
  if (montado) render(null, montado);
  montado = null;
  document.body.innerHTML = '';
});

/** Los mismos vectores que mira el escritorio (`propiedades_test.go`). */
test('de las personalizadas solo va lo que cambia', () => {
  for (const { dice, antes, filas, van } of vectores)
    expect([dice, cambiosDePropias(antes, filas)]).toEqual([dice, van]);
});

test('las personalizadas se ven, se cambian, se quitan y se añaden', async () => {
  const contenido = {
    huella: {
      Titulo: 'Acta',
      Asunto: 'uno\r\ndos',
      Propias: [
        { nombre: 'Company', valor: 'ACME' },
        { nombre: 'Copias', valor: '3' },
        { nombre: 'Revisado', valor: 'sí\nno' },
      ],
    },
  } as Contenido;
  const pedido: unknown[] = [];
  let cerrado = 0;
  montado = document.createElement('div');
  document.body.appendChild(montado);
  await act(() =>
    render(
      <PropiedadesDelDocumento
        t={t}
        contenido={contenido}
        trabajando={false}
        onCerrar={() => void cerrado++}
        onAplicar={async (cambio) => {
          pedido.push(cambio);
          return true;
        }}
      />,
      montado!,
    ),
  );
  const campos = () =>
    [...document.querySelectorAll<HTMLInputElement>('fieldset input')].map((x) => x.value);
  const campo = (n: number) => document.querySelectorAll<HTMLInputElement>('fieldset input')[n]!;
  const escribir = (n: number, v: string) =>
    act(() => {
      campo(n).value = v;
      campo(n).dispatchEvent(new Event('input', { bubbles: true }));
    });
  const guardar = () =>
    act(() => {
      document
        .querySelector('form')!
        .dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    });
  expect(campos()).toEqual(['Company', 'ACME', 'Copias', '3', 'Revisado', 'sí no']);

  // Sin tocarlas no van: en un campo no caben sus saltos de línea ni un texto muy largo.
  const deLaNorma = [...document.querySelectorAll<HTMLInputElement>('label input')];
  expect(deLaNorma.map((x) => x.value)).toEqual(['Acta', '', 'uno dos', '']);
  await guardar();
  expect([cerrado, pedido.length]).toEqual([1, 0]);
  deLaNorma[0]!.value = '';
  deLaNorma[3]!.value = 'acta, junta';

  await escribir(1, 'Otra');
  await act(() =>
    document
      .querySelector<HTMLElement>(`[aria-label="${t('pdf.meta.custom.remove', { v: 'Copias' })}"]`)!
      .click(),
  );
  const anadir = document.querySelector<HTMLElement>('[data-anadir]')!;
  expect(document.activeElement).toBe(anadir);
  expect(campos()).toEqual(['Company', 'Otra', 'Revisado', 'sí no']);
  await act(() => anadir.click());
  expect(document.activeElement).toBe(campo(4));
  await escribir(4, ' Expediente ');
  // Al seguir escribiendo, el teclado se queda donde está.
  campo(5).focus();
  await escribir(5, 'X-14');
  expect(document.activeElement).toBe(campo(5));
  // El valor se anuncia con el nombre de su propiedad.
  expect(campo(5).getAttribute('aria-label')).toBe('Expediente');
  await act(() => anadir.click());
  expect(campo(7).getAttribute('aria-label')).toBe(t('pdf.meta.custom.value'));
  await guardar();
  expect(pedido.pop()).toEqual({
    op: 'metadatos',
    datos: {
      titulo: '',
      palabras: 'acta, junta',
      propias: [
        { nombre: 'Copias', valor: '' },
        { nombre: 'Company', valor: 'Otra' },
        { nombre: 'Expediente', valor: 'X-14' },
      ],
    },
  });
});
