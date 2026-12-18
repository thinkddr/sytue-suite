/* SPDX-License-Identifier: Apache-2.0 */
/**
 * La bóveda lee el código de un error con la pieza de `@sytue/api-clients`
 * (`codigoDeError`), no con una copia suya. La copia que tenía (`errorCode`) tomaba el
 * `error` de texto ANTES que el `code` de la raíz, al revés que `codigoDeError` y que
 * `cuerpoDeError`: con un cuerpo que lleve los dos, cada pieza contestaba una cosa.
 *
 * Ejecutar: `bun test`.
 */
import { expect, test } from 'bun:test';
import { codigoDeError } from '@sytue/api-clients/codigo-de-error';
import { PqVaultError, fetchPqVaultBootstrap } from './pq-vault.js';

async function comprobacion(cuerpo: unknown, estado: number): Promise<string | undefined> {
  try {
    await fetchPqVaultBootstrap({
      product: 'drive',
      actor: 'u1',
      fetchImpl: (async () => Response.json(cuerpo, { status: estado })) as unknown as typeof fetch,
    });
  } catch (e) {
    if (e instanceof PqVaultError) return e.check;
    throw e;
  }
  throw new Error('no falló');
}

// VISTO EN ROJO (2026-12-14): con el `errorCode` propio de pq-vault.ts, el cuerpo con
// `error` de texto y `code` en la raíz daba «bootstrap_409_otra_cosa» y no
// «bootstrap_409_organisation_required».
test('el código del rechazo es el de codigoDeError, en todas sus formas', async () => {
  const formas: unknown[] = [
    { error: { code: 'pq_vault_not_found', message: 'x' } },
    { error: 'organisation_required' },
    { code: 'organisation_required', error: 'otra cosa' },
    { message: 'sin código' },
  ];
  for (const cuerpo of formas) {
    const codigo = codigoDeError(cuerpo);
    expect(await comprobacion(cuerpo, 409)).toBe(
      codigo ? `bootstrap_409_${codigo}` : 'bootstrap_409',
    );
  }
});
