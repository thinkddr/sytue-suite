/**
 * El código con que falla una llamada al BFF, en las formas en que contesta.
 *
 * Los errores del control-plane llegan con el código como texto
 * (`{ error: 'conflict' }`) y la sesión caída con `respuestaSinSesion()`, el sobre de
 * httpx (`{ error: { code } }`). `postBff` leía solo la primera, y con el sobre el
 * código se perdía (`backend_error`). Se lee con `codigoDeError`, la pieza de toda la
 * web (D25, ADR 0084).
 *
 * Y lo que se enseña: `errorMessage` solo contaba como sesión caducada el código
 * `unauthorized`, así que el alta de proyecto y el asistente de plantillas decían «El
 * control-plane respondió con un error (401: unauthenticated)» —antes del sobre
 * también, con el código de texto—. Ahora la reconoce con `esSesionCaida`, como toda
 * la web. Ejecutar: `bun test`.
 */
import { afterEach, expect, test } from 'bun:test';
import { SIN_SESION } from '@sytue/auth';
import { respuestaSinSesion } from '@sytue/auth/server';
import { appT, errorMessage } from '../src/i18n/index.js';
import { BffError, codigoDelBff, postBff } from '../src/lib/bff-client.js';

const fetchReal = globalThis.fetch;
afterEach(() => {
  globalThis.fetch = fetchReal;
});

function contesta(res: () => Response): void {
  globalThis.fetch = (async () => res()) as unknown as typeof fetch;
}

async function falloDe(): Promise<BffError> {
  const err = await postBff('/api/restart', { project: 'p' }).catch((e: unknown) => e);
  expect(err).toBeInstanceOf(BffError);
  return err as BffError;
}

// VISTO EN ROJO (2026-12-14): leyendo `error` solo como texto, el 401 de
// `respuestaSinSesion()` salía con el código `backend_error`.
test('postBff: el 401 sin sesión llega con su código', async () => {
  contesta(() => respuestaSinSesion());
  const err = await falloDe();
  expect(err.status).toBe(401);
  expect(err.code).toBe(SIN_SESION);
});

test('postBff: el código de texto del control-plane se sigue leyendo', async () => {
  contesta(() => Response.json({ error: 'conflict' }, { status: 409 }));
  expect((await falloDe()).code).toBe('conflict');
});

test('postBff: sin un cuerpo con código queda `backend_error`', async () => {
  contesta(() => new Response('<html>502</html>', { status: 502 }));
  expect((await falloDe()).code).toBe('backend_error');
  contesta(() => Response.json({ error: '' }, { status: 500 }));
  expect((await falloDe()).code).toBe('backend_error');
});

test('codigoDelBff lee las dos formas de un cuerpo ya leído', () => {
  expect(codigoDelBff({ error: { code: SIN_SESION, message: 'Sign in again.' } })).toBe(SIN_SESION);
  expect(codigoDelBff({ error: 'forbidden' })).toBe('forbidden');
  expect(codigoDelBff(null)).toBe('backend_error');
});

// VISTO EN ROJO (2026-12-14): con solo `case 'unauthorized'`, el 401 sin sesión salía como
// «The control plane returned an error (401: unauthenticated)».
test('errorMessage: el 401 sin sesión del BFF dice que la sesión ha caducado', async () => {
  const t = appT('en');
  contesta(() => respuestaSinSesion());
  const err = await falloDe();
  expect(errorMessage(t, err.status, err.code)).toBe(t('error.unauthorized'));
  // Un 401 sin código (el de un proxy) también; el código desconocido con otro estado, no.
  expect(errorMessage(t, 401, '')).toBe(t('error.unauthorized'));
  expect(errorMessage(t, 500, 'raro')).toBe(t('error.unknown', { status: 500, code: 'raro' }));
});
