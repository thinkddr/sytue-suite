/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Firmar en el dispositivo escribe la copia firmada en el Drive de la bóveda (y
 * abrirlo en un dispositivo nuevo escribe su clave). Una fusión de la organización
 * cierra esas escrituras hasta que acaba (`PqVaultError('merging')`): no es un fallo
 * de la firma ni del certificado. Se dice con el texto de la puerta y sin tono de
 * error, y el diálogo sigue abierto con lo elegido. Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, expect, test } from 'bun:test';
import { render } from 'preact';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register();
afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

const { PqVaultError } = await import('@sytue/offline/vault');
const { catalogs } = await import('@sytue/i18n');
const { docsT } = await import('../i18n');
const { motivoFirmaLocal } = await import('./dispositivo/firmarEnBoveda');
const { FalloDeFirma, avisoDeFirma } = await import('./FirmarEnDispositivo');

// VISTO EN ROJO (2026-12-14), sobre el mapeo anterior: «Expected: "fusion"»,
// «Received: "fallo"».
test('una fusión en curso al firmar es `fusion`, con el texto de la puerta', () => {
  const t = docsT('es');
  expect(motivoFirmaLocal(new PqVaultError('merging'))).toBe('fusion');
  expect(avisoDeFirma(t, new PqVaultError('merging'))).toEqual({
    texto: catalogs.es['vault.releaseMerging'],
    fusion: true,
  });
  expect(avisoDeFirma(t, new Error('x')).fusion).toBe(false);
});

// VISTO EN ROJO (2026-12-14), con el mapeo anterior: «Expected: null», «Received:
// HTMLParagraphElement» (la pista de error, con `role="alert"`).
test('el aviso de la fusión no se anuncia como alerta; un fallo, sí', () => {
  const t = docsT('es');
  const host = document.body.appendChild(document.createElement('div'));
  render(<FalloDeFirma aviso={avisoDeFirma(t, new PqVaultError('merging'))} />, host);
  expect(host.querySelector('[role="alert"]')).toBeNull();
  expect(host.querySelector('[role="status"]')?.textContent).toBe(
    catalogs.es['vault.releaseMerging'],
  );
  render(<FalloDeFirma aviso={avisoDeFirma(t, new Error('x'))} />, host);
  expect(host.querySelector('[role="alert"]')).not.toBeNull();
  render(null, host);
  host.remove();
});
