/* SPDX-License-Identifier: Apache-2.0 */
/* «Guardar en mi Drive» cifrado: a qué carpeta va, qué nombre queda, que la bóveda se cierra
 * siempre y que «entra otra vez» no se cuenta como un fallo cualquiera. */
import { expect, test } from 'bun:test';
import { PqVaultError } from '@sytue/offline/vault';
import { guardarEnDriveCifrado } from './driveCifrado.js';

const DUENA = { actor: 'u1', tenant: 'org' };

function boveda(conFichero: string[] = []): { abrir: never; subidos: string[]; cierres: number[] } {
  const subidos: string[] = [];
  const cierres: number[] = [];
  const nodos = [{ id: 'adj', name: 'Attachments' }];
  const repository = {
    root: async () => ({ id: 'raiz' }),
    children: async (id: string) => ({
      folders: id === 'adj' ? [] : nodos,
      files: id === 'adj' ? conFichero.map((name, i) => ({ id: `f${i}`, name })) : [],
      next_cursor: '',
    }),
    upload: async (carpeta: string, nombre: string, tipo: string, datos: Blob) => {
      subidos.push(`${carpeta}/${nombre} ${tipo} ${await datos.text()}`);
      return { name: nombre };
    },
  };
  const abrir = async (o: { actor: string; basePath: string }) => {
    expect(o.actor).toBe('u1');
    expect(o.basePath).toEndWith('/api/drive-cifrado');
    return {
      repository,
      signal: new AbortController().signal,
      close: async () => void cierres.push(1),
    };
  };
  return { abrir: abrir as never, subidos, cierres };
}

test('va a «Attachments», sin pisar el que ya se llama igual, y cierra la bóveda', async () => {
  const b = boveda(['acta.pdf']);
  const r = await guardarEnDriveCifrado(
    DUENA,
    new Blob(['x']),
    'acta.pdf',
    'application/pdf',
    b.abrir,
  );
  expect(r.motivo).toBeUndefined();
  expect(r).toEqual({ nombre: 'acta (2).pdf' });
  expect(b.subidos).toEqual(['adj/acta (2).pdf application/pdf x']);
  expect(b.cierres).toHaveLength(1);
});

test('una bóveda sin llave pide volver a entrar; otro fallo sigue siendo un fallo', async () => {
  const con = (error: unknown): never => (async () => Promise.reject(error)) as never;
  const guardar = (abrir: never) =>
    guardarEnDriveCifrado(DUENA, new Blob(['x']), 'a.txt', 'text/plain', abrir);
  expect(await guardar(con(new PqVaultError('signin')))).toEqual({ motivo: 'drive.vaultSignIn' });
  expect(await guardar(con(new PqVaultError('missing')))).toEqual({ motivo: 'drive.vaultPending' });
  await expect(guardar(con(new Error('red')))).rejects.toThrow('red');
});
