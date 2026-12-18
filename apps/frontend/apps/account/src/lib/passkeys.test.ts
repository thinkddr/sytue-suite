/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La passkey nueva desbloquea desde ya (ADR 0085): si el autenticador admite PRF,
 * tras el alta se va a la página de Sytue ID que le hace su sobre y vuelve aquí. La
 * salida de la PRF nunca se pide aquí (solo si la admite), y una passkey sin PRF no
 * viaja a ninguna parte.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, expect, spyOn, test } from 'bun:test';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register({ url: 'https://id.sytue.eu/account/seguridad' });
const { altaPasskey } = await import('./passkeys.js');
const { appDomains } = await import('@sytue/config');

const fetchOriginal = globalThis.fetch;
afterEach(() => {
  globalThis.fetch = fetchOriginal;
});
afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

/** Sytue ID de mentira; `codigos`, los de la primera passkey de una cuenta SSO (D4). */
function servidor(codigos?: string[]) {
  globalThis.fetch = (async (input: RequestInfo | URL) => {
    if (String(input) === '/api/passkeys/begin')
      return Response.json({
        challenge: 'AAAA',
        rp: { id: 'sytue.eu', name: 'Sytue' },
        user: { id: 'AAAA', name: 'ana', displayName: 'Ana' },
        pubKeyCredParams: [{ type: 'public-key', alg: -7 }],
      });
    return Response.json(
      {
        credential_id: 'oKGio6Sl',
        name: 'Portátil',
        ...(codigos ? { recovery_codes: codigos } : {}),
      },
      { status: 201 },
    );
  }) as unknown as typeof fetch;
}

function autenticador(prf: { enabled?: boolean } | undefined) {
  const pedidos: CredentialCreationOptions[] = [];
  const create = async (opciones: CredentialCreationOptions) => {
    pedidos.push(opciones);
    return {
      id: 'oKGio6Sl',
      rawId: new Uint8Array([0xa0, 0xa1, 0xa2, 0xa3, 0xa4, 0xa5]).buffer,
      type: 'public-key',
      response: { attestationObject: new ArrayBuffer(4), clientDataJSON: new ArrayBuffer(4) },
      getClientExtensionResults: () => (prf ? { prf } : {}),
    };
  };
  Object.defineProperty(navigator, 'credentials', {
    configurable: true,
    value: { create },
  });
  (window as unknown as { PublicKeyCredential: unknown }).PublicKeyCredential = function () {};
  return pedidos;
}

test('con PRF, tras el alta va a Sytue ID a hacerle el sobre y vuelve aquí', async () => {
  servidor();
  const pedidos = autenticador({ enabled: true });
  const ir = spyOn(window.location, 'assign').mockImplementation(() => undefined);
  try {
    expect(await altaPasskey('Portátil')).toBeNull();
    // Solo se pregunta si admite PRF: ninguna salida de la PRF se pide aquí.
    expect(pedidos[0]!.publicKey!.extensions).toEqual({ prf: {} });
    expect(ir).toHaveBeenCalledTimes(1);
    const destino = new URL(String(ir.mock.calls[0]![0]));
    expect(destino.origin).toBe(new URL(appDomains.id).origin);
    expect(destino.pathname).toBe('/e2e/passkey');
    expect(destino.searchParams.get('cred')).toBe('oKGio6Sl');
    expect(destino.searchParams.get('return_to')).toBe(window.location.href);
  } finally {
    ir.mockRestore();
  }
});

// D4: una passkey sin PRF sirve para entrar, pero no abrirá los datos cifrados ni en
// su primer uso. El alta sale bien y lo dice (`sin_prf`), para que la tarjeta avise
// en vez de darla por buena sin más.
// VISTO EN ROJO (2026-12-07): el alta de antes devolvía `null` («Expected: "sin_prf",
// Received: null»).
test('sin PRF no va a ninguna parte y lo dice: no abrirá los datos cifrados', async () => {
  for (const prf of [{ enabled: false }, undefined]) {
    servidor();
    autenticador(prf);
    const ir = spyOn(window.location, 'assign').mockImplementation(() => undefined);
    try {
      expect(await altaPasskey('Llave')).toBe('sin_prf');
      expect(ir).not.toHaveBeenCalled();
    } finally {
      ir.mockRestore();
    }
  }
});

// Sytue ID pide haberse identificado hace menos de cinco minutos para añadir una
// passkey (`passkey_reauth`), en begin y otra vez en finish. Eso no es «no se ha
// podido, inténtalo otra vez»: repetirlo da lo mismo para siempre; lo que lo arregla
// es volver a entrar, y la tarjeta tiene que poder decirlo.
// VISTO EN ROJO (2026-12-06): los dos casos devolvían 'error'.
test('si Sytue ID pide volver a entrar, el alta lo dice en vez de «no se pudo»', async () => {
  const reauth = Response.json(
    {
      error: {
        code: 'passkey_reauth',
        message: 'Adding or removing a passkey needs a fresh sign-in.',
      },
    },
    { status: 403 },
  );
  for (const paso of ['/api/passkeys/begin', '/api/passkeys/finish']) {
    servidor();
    const simulado = globalThis.fetch;
    globalThis.fetch = (async (input: RequestInfo | URL, init?: RequestInit) =>
      String(input) === paso ? reauth.clone() : simulado(input, init)) as unknown as typeof fetch;
    autenticador(undefined);
    expect(await altaPasskey('Llave'), paso).toBe('reautenticar');
  }
});

// Una sesión caída al añadir una passkey (el 401 del BFF sin sesión) tampoco es «no se
// ha podido»: la tarjeta manda a volver a entrar, como en lo demás (D25).
// VISTO EN ROJO (2026-12-13): con el alta de antes, los dos pasos devolvían 'error'
// («Expected: "sesion" Received: "error"»).
test('si la sesión se ha caído, el alta lo dice en vez de «no se pudo»', async () => {
  const sinSesion = Response.json(
    { error: { code: 'unauthenticated', message: 'Sign in again.' } },
    { status: 401 },
  );
  for (const paso of ['/api/passkeys/begin', '/api/passkeys/finish']) {
    servidor();
    const simulado = globalThis.fetch;
    globalThis.fetch = (async (input: RequestInfo | URL, init?: RequestInit) =>
      String(input) === paso
        ? sinSesion.clone()
        : simulado(input, init)) as unknown as typeof fetch;
    autenticador(undefined);
    expect(await altaPasskey('Llave'), paso).toBe('sesion');
  }
});

// D4: la primera passkey de una cuenta SSO trae códigos de recuperación en la
// respuesta del alta, y no se vuelven a ver (Sytue ID solo guarda su hash). El alta no
// se va a Sytue ID con ellos en el aire: los devuelve con a dónde seguir, y la tarjeta
// los enseña antes de ir.
// VISTO EN ROJO (2026-12-14): con el alta de antes, la passkey con PRF navegaba a
// /e2e/passkey y devolvía `null`, y la que no tenía PRF devolvía «sin_prf»: los
// códigos no salían de altaPasskey.
test('con códigos, el alta no navega: los devuelve con a dónde seguir', async () => {
  const codigos = ['AAAAA-BBBBB', 'CCCCC-DDDDD'];
  for (const prf of [{ enabled: true }, { enabled: false }]) {
    servidor(codigos);
    autenticador(prf);
    const ir = spyOn(window.location, 'assign').mockImplementation(() => undefined);
    try {
      const r = await altaPasskey('Portátil');
      expect(ir).not.toHaveBeenCalled();
      expect(r).toMatchObject({ codigos, aviso: prf.enabled ? null : 'sin_prf' });
      const destino = (r as { destino: string | null }).destino;
      if (prf.enabled) {
        expect(new URL(destino!).pathname).toBe('/e2e/passkey');
        expect(new URL(destino!).searchParams.get('return_to')).toBe(window.location.href);
      } else {
        expect(destino).toBeNull();
      }
    } finally {
      ir.mockRestore();
    }
  }
});

// Una respuesta sin códigos, o con la lista vacía, es el alta de siempre.
test('sin códigos, o con la lista vacía, el alta va a Sytue ID como siempre', async () => {
  for (const codigos of [undefined, []]) {
    servidor(codigos);
    autenticador({ enabled: true });
    const ir = spyOn(window.location, 'assign').mockImplementation(() => undefined);
    try {
      expect(await altaPasskey('Portátil')).toBeNull();
      expect(ir).toHaveBeenCalledTimes(1);
    } finally {
      ir.mockRestore();
    }
  }
});
