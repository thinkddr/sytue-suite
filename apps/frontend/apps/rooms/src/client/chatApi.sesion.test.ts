/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La sesión caída en el cliente de Rooms (`chatApi.ts`) y en el de las llamadas
 * (`meetApi.ts`).
 *
 * Antes, CUALQUIER 401 mandaba esta pestaña al login sin preguntar: se perdía lo que
 * hubiera a medio escribir. Ahora la caída se apunta para toda la página (la dice su
 * aviso), no se manda nada hasta que la sesión vuelva, y si vuelve con otra cuenta u
 * otra organización tampoco. Un 401 que no es de sesión es un error como otro.
 * Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, expect, spyOn, test } from 'bun:test';
import { respuestaSinSesion } from '@sytue/auth/server';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register();
afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

const { answerInvitation, esErrorDeSesion, ChatHttpError } = await import('./chatApi.js');
const { getActiveCall, LlamadaError } = await import('./meetApi.js');
const { estadoDeLaSesion, olvidarSesionDeLaPagina, publicarIdentidad } =
  await import('@sytue/shell/sesion');

const fetchOriginal = globalThis.fetch;

/** Con quién está la sesión que contesta /auth/session; `null` = sin sesión. */
let sesionActual: { id: string; tenant: string } | null = null;
/** Lo que ha llegado a la BFF, sin contar /auth/session. */
let pedidos: string[] = [];

/** La BFF de Rooms: `respuesta` contesta a todo lo que no es /auth/session. */
function bff(respuesta: () => Response): void {
  pedidos = [];
  publicarIdentidad({ id: 'ana', tenant: 'acme' });
  sesionActual = { id: 'ana', tenant: 'acme' };
  globalThis.fetch = (async (url: RequestInfo | URL, init?: RequestInit) => {
    if (String(url).endsWith('/auth/session'))
      return sesionActual
        ? Response.json({ authenticated: true, user: sesionActual })
        : Response.json({ authenticated: false }, { status: 401 });
    pedidos.push(`${init?.method ?? 'GET'} ${String(url)}`);
    return respuesta();
  }) as unknown as typeof fetch;
}

afterEach(() => {
  globalThis.fetch = fetchOriginal;
  olvidarSesionDeLaPagina();
});

async function errorDe(p: Promise<unknown>): Promise<unknown> {
  try {
    await p;
  } catch (e) {
    return e;
  }
  throw new Error('no ha fallado');
}

// VISTO EN ROJO (2026-12-14): con `postJson` como estaba, se llamaba a
// `location.assign('/auth/login?returnTo=…')` y el error era un `Error` sin código.
test('un 401 sin sesión no manda la pestaña al login: lo apunta para la página', async () => {
  const navegar = spyOn(window.location, 'assign').mockImplementation(() => {});
  try {
    bff(() => respuestaSinSesion());
    const err = await errorDe(answerInvitation('c-1', true));

    expect(navegar).not.toHaveBeenCalled();
    expect(err).toBeInstanceOf(ChatHttpError);
    expect(esErrorDeSesion(err)).toBe(true);
    expect(estadoDeLaSesion()).toBe('caida');
  } finally {
    navegar.mockRestore();
  }
});

// VISTO EN ROJO (2026-12-14): con el cliente de antes, sin `antesDeMandar`, el segundo
// intento llegaba a la BFF con la sesión de la otra organización.
test('con la sesión vuelta en otra organización, no se manda nada', async () => {
  bff(() => respuestaSinSesion());
  await errorDe(answerInvitation('c-1', true));
  sesionActual = { id: 'ana', tenant: 'globex' };

  const err = await errorDe(answerInvitation('c-1', true));

  expect(pedidos).toHaveLength(1);
  expect(esErrorDeSesion(err)).toBe(true);
  expect(estadoDeLaSesion()).toBe('otra');
});

// VISTO EN ROJO (2026-12-14): con la comprobación de /auth/session contestando siempre
// `caida`, el segundo intento no salía y la página seguía sin sesión.
test('con la misma sesión de vuelta, lo siguiente se manda y la página vuelve a estar bien', async () => {
  let caida = true;
  bff(() => (caida ? respuestaSinSesion() : Response.json({ ok: true })));
  await errorDe(answerInvitation('c-1', true));
  caida = false;

  expect(await answerInvitation('c-1', true)).toEqual({ ok: true });
  expect(pedidos).toHaveLength(2);
  expect(estadoDeLaSesion()).toBe('bien');
});

// VISTO EN ROJO (2026-12-14): con el `if (res.status === 401)` de antes, un 401 con su
// propio código también echaba al login.
test('un 401 que no es de sesión es un error como otro y no toca la página', async () => {
  bff(() => Response.json({ error: { code: 'wrong_password' } }, { status: 401 }));
  const err = await errorDe(answerInvitation('c-1', true));

  expect(err).toBeInstanceOf(ChatHttpError);
  expect(esErrorDeSesion(err)).toBe(false);
  expect(estadoDeLaSesion()).toBe('bien');
});

// VISTO EN ROJO (2026-12-14): con `getJson` de meetApi como estaba, se navegaba al login
// y el error no era un `LlamadaError`.
test('meetApi: la sesión caída es un LlamadaError 401 y no navega', async () => {
  const navegar = spyOn(window.location, 'assign').mockImplementation(() => {});
  try {
    bff(() => respuestaSinSesion());
    const err = await errorDe(getActiveCall('c-1'));

    expect(navegar).not.toHaveBeenCalled();
    expect(err).toBeInstanceOf(LlamadaError);
    expect((err as InstanceType<typeof LlamadaError>).status).toBe(401);
    expect((err as InstanceType<typeof LlamadaError>).code).toBe('unauthenticated');
    expect(estadoDeLaSesion()).toBe('caida');
  } finally {
    navegar.mockRestore();
  }
});
