/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Elegir una sugerencia pone UNA ficha, aunque el nombre lleve coma.
 * Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';

if (typeof document === 'undefined') GlobalRegistrator.register();

const { AddressField } = await import('./AddressField.js');

// VISTO EN ROJO: «Prado, Luis» quedaba en dos fichas, y «Prado» no es una dirección.
test('un nombre con coma elegido de las sugerencias es una sola dirección', async () => {
  const deAntes = globalThis.fetch;
  globalThis.fetch = (async () =>
    new Response(
      JSON.stringify({ contacts: [{ name: 'Prado, Luis', email: 'luis@obra.example' }] }),
      { status: 200, headers: { 'content-type': 'application/json' } },
    )) as unknown as typeof fetch;
  const host = document.body.appendChild(document.createElement('div'));
  let valor = 'pra';
  const pintar = () =>
    render(
      <AddressField
        id="para"
        value={valor}
        onChange={(v) => {
          valor = v;
          pintar();
        }}
        etiquetaQuitar={(n) => `Quitar ${n}`}
        avisoNoValida="No es una dirección"
        avisoRepetida="Ya está"
      />,
      host,
    );
  try {
    await act(async () => pintar());
    const campo = host.querySelector('input')!;
    await act(async () => campo.focus());
    await act(async () => void (await new Promise((r) => setTimeout(r, 260))));
    const opcion = document.querySelector<HTMLElement>('[role="option"]')!;
    await act(async () => {
      opcion.dispatchEvent(new MouseEvent('mousedown', { bubbles: true, cancelable: true }));
      opcion.click();
    });
    expect(valor).toBe('"Prado, Luis" <luis@obra.example>, ');
    expect(host.querySelectorAll('[aria-label^="Quitar"]')).toHaveLength(1);
  } finally {
    globalThis.fetch = deAntes;
    act(() => render(null, host));
    host.remove();
  }
});
