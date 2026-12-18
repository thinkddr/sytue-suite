/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El 401 sin sesión del BFF llega a la interfaz con su código.
 *
 * El BFF contesta con `respuestaSinSesion()`, el sobre de httpx (`{ error: { code } }`),
 * y `pedir` leía `error` como texto: el código de la sesión caída llegaba como un
 * objeto. Se lee con `codigoDeError`, la pieza de toda la web (D25, ADR 0084).
 *
 * Ejecutar: `bun test`.
 */
import { afterEach, expect, test } from 'bun:test';
import { SIN_SESION, esSesionCaida } from '@sytue/auth';
import { respuestaSinSesion } from '@sytue/auth/server';
import { NotesApiError, listNotebooks } from './notesApi.js';

const fetchReal = globalThis.fetch;
afterEach(() => {
  globalThis.fetch = fetchReal;
});

// VISTO EN ROJO (2026-12-14): con `pedir` leyendo `body.error` como texto, el código
// llegaba como el objeto del sobre (`{ code, message }`) y no como `unauthenticated`.
test('el 401 sin sesión del BFF llega como sesión caída, con su código', async () => {
  globalThis.fetch = (async () => respuestaSinSesion()) as unknown as typeof fetch;
  const err = await listNotebooks().catch((e: unknown) => e);
  expect(err).toBeInstanceOf(NotesApiError);
  const { status, code } = err as NotesApiError;
  expect(code).toBe(SIN_SESION);
  expect(esSesionCaida(status, code)).toBe(true);
});

test('el código de texto de los errores propios del BFF se sigue leyendo', async () => {
  globalThis.fetch = (async () =>
    Response.json({ error: 'notebook_owner_only' }, { status: 403 })) as unknown as typeof fetch;
  const err = (await listNotebooks().catch((e: unknown) => e)) as NotesApiError;
  expect(err.code).toBe('notebook_owner_only');
});
