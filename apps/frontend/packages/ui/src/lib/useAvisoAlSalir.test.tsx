/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register();
const { useAvisoAlSalir } = await import('./useAvisoAlSalir.js');

// Caja propia: en la tanda completa el `body` trae restos de otras pruebas.
const caja = document.createElement('div');
document.body.append(caja);
afterEach(() => act(() => render(null, caja)));
afterAll(async () => {
  caja.remove();
  if (registrado) await GlobalRegistrator.unregister();
});

test('useAvisoAlSalir solo pregunta mientras hay algo que perder', () => {
  function Prueba({ activo }: { activo: boolean }): null {
    useAvisoAlSalir(activo);
    return null;
  }
  const pregunta = (): boolean => {
    const e = new Event('beforeunload', { cancelable: true });
    window.dispatchEvent(e);
    return e.defaultPrevented;
  };
  act(() => render(<Prueba activo={false} />, caja));
  expect(pregunta()).toBe(false);
  act(() => render(<Prueba activo />, caja));
  expect(pregunta()).toBe(true);
  act(() => render(<Prueba activo={false} />, caja));
  expect(pregunta()).toBe(false);
  act(() => render(<Prueba activo />, caja));
  act(() => render(null, caja));
  expect(pregunta()).toBe(false);
});
