/* SPDX-License-Identifier: Apache-2.0 */
import { expect, test } from 'bun:test';
import { catalogs } from '@sytue/i18n';
import { PqVaultError, pqVaultUnavailable } from '@sytue/offline/vault';
import { avisoDeFallo } from './aviso-de-fusion.js';

const propio = { tone: 'danger' as const, title: 'No se ha podido subir' };

// Con la app abierta, la valla de una fusión se dice como la puerta: su texto
// (`vault.releaseMerging`), sin tono de error. Llega como `merging` de la bóveda o
// dentro del rechazo del núcleo de Mail (un puerto del anfitrión que la bóveda no dejó
// escribir). Cualquier otro fallo sigue siendo el aviso propio de quien llama.
//
// VISTO EN ROJO (2026-12-14), devolviendo siempre `propio`: «"tone": "danger"» y «No se
// ha podido subir» donde se esperaba «"tone": "info"» con el texto de la puerta.
test('una fusión en curso se avisa con el texto de la puerta y sin rojo; lo demás, como era', () => {
  const fusion: unknown[] = [
    new PqVaultError('merging'),
    Object.defineProperty(new Error('crypto_rejected'), 'hostFailure', {
      value: { method: 'records.post', error: new PqVaultError('merging') },
    }),
  ];
  for (const error of fusion)
    expect(avisoDeFallo(error, 'es', propio)).toEqual({
      tone: 'info',
      title: catalogs.es['vault.releaseMerging'] as string,
    });
  const otros: unknown[] = [
    new PqVaultError('unavailable'),
    pqVaultUnavailable('records_post', 503, ''),
    new TypeError('Failed to fetch'),
    null,
  ];
  for (const error of otros) expect(avisoDeFallo(error, 'es', propio)).toBe(propio);
});

// Lo que quedó a medias se cuenta debajo del aviso de la fusión; sin fusión, el detalle
// no cambia nada: el aviso propio ya lo dice a su manera.
//
// VISTO EN ROJO (2026-12-14), sin pasar `detalle`: «expect(received).toEqual(expected)»
// con el aviso de la fusión sin `description`.
test('el detalle de lo que quedó a medias va debajo del aviso de la fusión', () => {
  const detalle = 'No se pudo restaurar 1 elemento; sigue en la papelera.';
  expect(avisoDeFallo(new PqVaultError('merging'), 'es', propio, detalle)).toEqual({
    tone: 'info',
    title: catalogs.es['vault.releaseMerging'] as string,
    description: detalle,
  });
  expect(avisoDeFallo(new TypeError('Failed to fetch'), 'es', propio, detalle)).toBe(propio);
});
