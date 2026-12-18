/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El código que lleva `MailHttpError` cuando un POST del correo no sale. Los BFF
 * contestan con dos formas: el 401 sin sesión es el sobre de la suite
 * (`respuestaSinSesion`, `{ error: { code } }`) y los rechazos del servicio son
 * `{ error: 'mail_error', code }` (`rechazoDelServicio`). `postJson` leía solo el
 * `code` de la raíz, así que del sobre no sacaba nada. Ejecutar: `bun test`.
 */
import { expect, test } from 'bun:test';
import { esSesionCaida, SIN_SESION } from '@sytue/auth';
import { respuestaSinSesion } from '@sytue/auth/server';

process.env.BASE_URL ??= '/mail/';

let respuesta: () => Response = () => new Response('{}');
globalThis.fetch = (async () => respuesta()) as unknown as typeof fetch;

const { MailHttpError, snoozeThread, motivoDePosponer } = await import('./mailApi.js');

async function fallo(): Promise<InstanceType<typeof MailHttpError>> {
  const err: unknown = await snoozeThread('hilo', new Date('2026-12-15T08:00:00Z')).then(
    () => null,
    (e: unknown) => e,
  );
  if (!(err instanceof MailHttpError)) throw new Error(`no salió un MailHttpError: ${String(err)}`);
  return err;
}

test('sin sesión, el error lleva el código del sobre y cuenta como sesión caída', async () => {
  // VISTO EN ROJO (2026-12-14): leyendo solo `cuerpo.code`, `code` sale undefined.
  respuesta = () => respuestaSinSesion();
  const err = await fallo();
  expect(err.status).toBe(401);
  expect(err.code).toBe(SIN_SESION);
  expect(esSesionCaida(err.status, err.code)).toBe(true);
});

test('el `code` de un rechazo del servicio manda sobre el `error` de texto', async () => {
  // VISTO EN ROJO (2026-12-14): tomando el `error` de texto antes que el `code`,
  // `code` sale 'mail_error' y posponer lo cuenta como 'other'.
  respuesta = () =>
    new Response(JSON.stringify({ error: 'mail_error', status: 409, code: 'nothing_to_snooze' }), {
      status: 409,
      headers: { 'content-type': 'application/json' },
    });
  const err = await fallo();
  expect(err.code).toBe('nothing_to_snooze');
  expect(motivoDePosponer(err)).toBe('nothing');
});
