/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La puerta del consentimiento OAuth del almacenamiento externo (`rechazoDeLaPuerta`):
 * lo que contesta la ruta según lo que dijo Drive. Lo lee el asistente de
 * `ExternalStorage.tsx` con `esSesionCaida(status, codigoDeError(cuerpo))`, la misma
 * lectura que se comprueba aquí. Ejecutar: `bun test`.
 */
import { expect, test } from 'bun:test';
import { codigoDeError } from '@sytue/api-clients/codigo-de-error';
import { SIN_SESION, esSesionCaida } from '@sytue/auth';
import { rechazoDeLaPuerta } from './puerta-almacenamiento-externo';

/** Lo que el asistente decide con la respuesta: ¿manda a volver a entrar? */
async function pideEntrar(res: Response): Promise<boolean> {
  return esSesionCaida(res.status, codigoDeError(await res.json()));
}

const drive = (status: number) => new Response('{}', { status });

// VISTO EN ROJO (2026-12-14): con `{ error: 'forbidden' }` y 401 —o 403 cuando
// `driveFetch` da `null`—, como contestaba la ruta, el asistente no lo leía como sesión
// caída y decía «No se ha podido guardar».
test('sin sesión, o con el token rechazado por Drive, el 401 de la suite', async () => {
  for (const acceso of [null, drive(401)]) {
    const res = rechazoDeLaPuerta(acceso);
    expect(res?.status).toBe(401);
    expect(await pideEntrar(res!.clone())).toBe(true);
    expect(codigoDeError(await res!.json())).toBe(SIN_SESION);
  }
});

// VISTO EN ROJO (2026-12-14): con el mismo cambio que el de arriba pero también para el
// 403, quien no tiene permiso salía mandado a volver a entrar, que no lo arregla.
test('sin permiso, el 403 forbidden, que no es una sesión caída', async () => {
  const res = rechazoDeLaPuerta(drive(403));
  expect(res?.status).toBe(403);
  expect(await res!.clone().json()).toEqual({ error: 'forbidden' });
  expect(await pideEntrar(res!)).toBe(false);
});

// VISTO EN ROJO (2026-12-14): con la lógica anterior, Drive caído salía como un 403
// «forbidden»: falta de permiso de algo que no se había podido preguntar.
test('con Drive caído, un 502 y no una falta de permiso', async () => {
  const res = rechazoDeLaPuerta(drive(502));
  expect(res?.status).toBe(502);
  expect(codigoDeError(await res!.json())).not.toBe('forbidden');
});

test('con permiso, la puerta deja pasar', () => {
  expect(rechazoDeLaPuerta(drive(200))).toBeNull();
});
