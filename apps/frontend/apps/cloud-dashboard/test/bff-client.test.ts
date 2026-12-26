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
import { readFileSync } from 'node:fs';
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
  // Un 400 con un código del BFF: se dice en claro, no con el código entre paréntesis.
  expect(errorMessage(t, 400, 'invalid_hostname')).toBe(t('error.unprocessable'));
});

test('errorMessage: cada código que puede mandar el control-plane tiene su frase', () => {
  const t = appT('es');
  const contrato = readFileSync(
    new URL('../../../../../services/cloud/openapi.yaml', import.meta.url),
    'utf8',
  );
  const codigos = /\n {4}Error:\n[\s\S]*?\n {14}enum:\n((?: {16}- \w+\n)+)/.exec(contrato)![1]!;
  const sinFrase = [...codigos.matchAll(/- (\w+)/g)]
    .map(([, c]) => c!)
    .filter((c) => errorMessage(t, 409, c) === t('error.unknown', { status: 409, code: c }));
  // Un método que no existe es cosa del panel, no de quien lo usa.
  expect(sinFrase).toEqual(['method_not_allowed']);
});
