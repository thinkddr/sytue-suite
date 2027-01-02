/* SPDX-License-Identifier: Apache-2.0 */
import { describe, expect, test } from 'bun:test';
import type { SenderAuth } from '@sytue/api-clients';
import { detalleRemitente, resumenRemitente } from './autenticacionRemitente.js';
import { toEmailSummary } from './mailrest.js';

// Los casos que recorre también Fyne (`autenticacion_test.go`).
const casos = (await Bun.file(
  new URL('../../../../../fyne/apps/mail/testdata/remitente-verificado.json', import.meta.url),
).json()) as { nombre: string; auth: SenderAuth; resumen: string; detalle: string }[];

describe('casos compartidos con Fyne', () => {
  test('lo que se dice del remitente y su detalle', () => {
    expect(casos.length).toBeGreaterThan(2);
    for (const c of casos) {
      expect([c.nombre, resumenRemitente(c.auth) ?? '']).toEqual([c.nombre, c.resumen]);
      expect([c.nombre, detalleRemitente(c.auth)]).toEqual([c.nombre, c.detalle]);
    }
  });
  test('sin veredictos no dice nada', () => expect(resumenRemitente(undefined)).toBeNull());
});

describe('toEmailSummary', () => {
  test('lleva los auth_* del sobre a senderAuth', () => {
    const e = toEmailSummary({ id: 'm1', auth_spf: 'pass', auth_dmarc: 'pass' });
    expect(e.senderAuth).toEqual({ spf: 'pass', dmarc: 'pass' });
    expect(toEmailSummary({ id: 'm2' }).senderAuth).toBeUndefined();
  });
});
