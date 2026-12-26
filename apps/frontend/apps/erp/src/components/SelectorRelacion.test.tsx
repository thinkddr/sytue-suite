/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * PEDIDO (2026-12-22, «Sigue refinando la UI y UX de todas las apps»): el «Quitar» de una
 * relación elegida era el carácter «×» en `text-sm`: unos 6 px de aspa, que el suavizado
 * dejaba en 2,5:1 sobre el campo oscuro. Ahora es el icono `close` de 16, el de quitar y
 * descartar en la suite (Toast, BulkActionBar). Fyne, igual (`relacion_test.go`).
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { SelectorRelacion } from './SelectorRelacion.js';
import { useT as traducir } from '../i18n/index.js';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register();
afterEach(() => {
  render(null, document.body);
});
afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

const t = traducir('es');

test('quitar la relación elegida es el icono de cerrar, no un «×» de letra', async () => {
  const cambios: [string, string][] = [];
  await act(() => {
    render(
      <SelectorRelacion
        modelo="contactos"
        valor="c1"
        etiqueta="Talleres Sur"
        id="cliente"
        onCambio={(v, e) => {
          cambios.push([v, e]);
        }}
        t={t}
      />,
      document.body,
    );
  });
  const quitar = document.querySelector<HTMLElement>(`[aria-label="${t('relation.clear')}"]`)!;
  expect(quitar).not.toBeNull();
  expect(quitar.textContent?.trim()).toBe('');
  const icono = quitar.querySelector('svg');
  expect(icono?.getAttribute('width')).toBe('16');
  await act(() => {
    quitar.click();
  });
  expect(cambios).toEqual([['', '']]);
});
