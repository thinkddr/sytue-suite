/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * UN CAMPO DE FIRMA EN EL PANEL DE CAMPOS.
 *
 * No se escribe: se firma, como en Foxit al pulsarlo. Vacío, ofrece «Firmar aquí»;
 * firmado, lo dice; y donde no se puede firmar en él (la bóveda, de momento) el
 * botón está, pero apagado.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { docsT } from '../i18n';
import type { Campo } from './api';
import { CampoEditable } from './Paneles';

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

const campo = (firmado: boolean): Campo => ({
  nombre: 'Cliente',
  tipo: 'firma',
  pagina: 0,
  rect: [20, 250, 220, 310],
  obligatorio: false,
  solo_lectura: false,
  firma: { firmado },
});

function montar(c: Campo, onFirmar?: () => void): void {
  act(() => {
    render(
      <CampoEditable
        campo={c}
        valor=""
        onValor={() => undefined}
        onIrA={() => undefined}
        onFirmar={onFirmar}
        t={t}
      />,
      host,
    );
  });
}

test('vacío, se ofrece firmar en él', () => {
  let pulsado = 0;
  montar(campo(false), () => pulsado++);
  const boton = host.querySelector<HTMLButtonElement>('[data-firmar-campo="Cliente"]')!;
  expect(boton.textContent).toBe(t('pdf.fields.signHere'));
  expect(boton.disabled).toBe(false);
  act(() => boton.click());
  expect(pulsado).toBe(1);
  // Y no hay caja de texto en la que escribir una firma.
  expect(host.querySelector('input[type="text"]')).toBeNull();
});

test('firmado, se dice y no se ofrece nada', () => {
  montar(campo(true), () => undefined);
  expect(host.querySelector('[data-firmar-campo]')).toBeNull();
  expect(host.textContent).toContain(t('pdf.fields.signed'));
});

test('donde no se puede firmar en él, el botón sale apagado', () => {
  montar(campo(false));
  expect(host.querySelector<HTMLButtonElement>('[data-firmar-campo]')!.disabled).toBe(true);
});
