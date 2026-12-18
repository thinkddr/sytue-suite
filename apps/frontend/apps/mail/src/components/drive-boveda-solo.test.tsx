/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Con el correo en la bóveda, el Drive de la bóveda se abre SOLO en cuanto el correo
 * está abierto: «Guardar en Drive» y «Adjuntar de Drive» lo encuentran abierto, sin
 * que la persona desbloquee nada (PEDIDO 2026-12-05, «Debe desbloquearse la bóveda de
 * Drive automáticamente … Y también en Mail, automáticamente»). Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';

if (typeof document === 'undefined') GlobalRegistrator.register();
process.env.BASE_URL ??= '/mail/';

const { CalentarDrive } = await import('./PrivateMailGate.js');
const { driveFalso, driveDeLaBovedaFalso } = await import('../client/drive-boveda-fixture.js');

const hosts: HTMLElement[] = [];
afterEach(() => {
  for (const h of hosts.splice(0)) {
    render(null, h);
    h.remove();
  }
});

function montar(drive: Parameters<typeof CalentarDrive>[0]['drive']): void {
  const h = document.createElement('div');
  document.body.appendChild(h);
  hosts.push(h);
  render(<CalentarDrive drive={drive} />, h);
}

async function esperar(ms: number): Promise<void> {
  await act(async () => {
    await new Promise((r) => setTimeout(r, ms));
  });
}

test('con el correo abierto, el Drive de la bóveda se abre solo, una vez', async () => {
  const drive = driveDeLaBovedaFalso(driveFalso());
  montar(drive);
  for (let i = 0; i < 60 && drive.aperturas() === 0; i++) await esperar(50);
  expect(drive.aperturas()).toBe(1);
  // Quien lo use después lo encuentra abierto: no se abre otra vez.
  await drive.usar();
  expect(drive.aperturas()).toBe(1);
});

test('con el Drive de la persona en el servidor, no se abre nada', async () => {
  const drive = driveDeLaBovedaFalso(driveFalso(), { enBoveda: false });
  montar(drive);
  await esperar(2600);
  expect(drive.aperturas()).toBe(0);
});
