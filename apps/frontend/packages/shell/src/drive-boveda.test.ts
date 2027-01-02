/* SPDX-License-Identifier: Apache-2.0 */
/**
 * EL DRIVE CIFRADO, IGUAL EN TODAS LAS APPS (ADR 0105): cuándo se va sola a por la clave,
 * con qué URL se vuelve y qué se contesta cuando no se sabe si el Drive está en la bóveda.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, beforeEach, expect, test } from 'bun:test';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register({ url: 'https://photos.sytue.test/photos/org?v=1' });
afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});
const { abrirRepositorioCifrado, baseDelBffDrive, driveEnBoveda, entrarSolo, urlDeDesbloqueo } =
  await import('./drive-boveda.js');
const { forgetAutoSignIn, holdAutoSignIn } = await import('./matrix/auto-sign-in.js');

beforeEach(() => forgetAutoSignIn('drive'));

test('va sola una vez, y a la segunda deja que la app enseñe su botón', () => {
  const idas: string[] = [];
  expect(entrarSolo((url) => idas.push(url))).toBe(true);
  expect(entrarSolo((url) => idas.push(url))).toBe(false);
  expect(idas).toEqual([urlDeDesbloqueo()]);
});

test('tras «Seguir sin desbloquear» no se va sola', () => {
  holdAutoSignIn('drive');
  const idas: string[] = [];
  expect(entrarSolo((url) => idas.push(url))).toBe(false);
  expect(idas).toEqual([]);
});

test('la vuelta es a la misma página, y pide la clave de desbloqueo', () => {
  const url = new URL(urlDeDesbloqueo(), window.location.origin);
  const vuelta = window.location.pathname + window.location.search;
  expect(url.pathname).toEndWith('/auth/login');
  expect([...url.searchParams.values()]).toContain(vuelta);
});

test('las rutas son las del BFF de la propia app', () => {
  expect(baseDelBffDrive()).toEndWith('/api/drive-cifrado');
});

test('ante la duda, el Drive no está en la bóveda', async () => {
  const estado = (mode: string) => () => ({ privateStorageState: async () => ({ mode }) }) as never;
  const roto = () => ({ privateStorageState: () => Promise.reject(new Error('red')) }) as never;
  expect(await driveEnBoveda('ana', 'org', estado('private'))).toBe(true);
  expect(await driveEnBoveda('ana', 'org', estado('frozen'))).toBe(true);
  expect(await driveEnBoveda('ana', 'org', estado('legacy'))).toBe(false);
  expect(await driveEnBoveda('ana', undefined, estado('private'))).toBe(false);
  expect(await driveEnBoveda('', 'org', estado('private'))).toBe(false);
  expect(await driveEnBoveda('ana', 'org', roto)).toBe(false);
});

test('una apertura que se cancela mientras baja el motor no llega a abrir la bóveda', async () => {
  const vida = new AbortController();
  let abiertas = 0;
  const abriendo = abrirRepositorioCifrado({
    actor: 'ana',
    tenant: 'org',
    signal: vida.signal,
    abrir: () => {
      abiertas++;
      return Promise.reject(new Error('no debería abrirse'));
    },
  });
  vida.abort();
  await expect(abriendo).rejects.toThrow();
  expect(abiertas).toBe(0);
});
