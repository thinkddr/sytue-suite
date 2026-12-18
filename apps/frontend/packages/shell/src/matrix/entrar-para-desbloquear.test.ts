/* SPDX-License-Identifier: Apache-2.0 */
import { expect, test } from 'bun:test';
import {
  bridgeHandoffKey,
  unlockBridgeVersion,
  unwrapVaultInBridge,
} from '@sytue/offline/matrix/unlock-bridge';
import { buildSignInUrl } from './entrar-para-desbloquear.js';

const idOrigin = 'https://id.sytue.eu';
const appOrigin = 'https://rooms.sytue.eu';

/**
 * Un puente de Sytue ID sin la clave de desbloqueo en este navegador: contesta
 * `signin` con la mitad pública de su clave de un solo uso (`handoff_key`), como hace
 * `bridge.js` cuando el almacenamiento del iframe está particionado (Safari).
 */
function puenteSinClave(clave: string) {
  type Escucha = (event: MessageEvent) => void;
  const escuchas = new Set<Escucha>();
  const win = {
    location: { origin: appOrigin },
    addEventListener: (_: string, fn: Escucha) => void escuchas.add(fn),
    removeEventListener: (_: string, fn: Escucha) => void escuchas.delete(fn),
  };
  const aLaApp = (data: unknown, source: unknown) => {
    for (const fn of escuchas) fn({ data, origin: idOrigin, source } as MessageEvent);
  };
  const doc = {
    createElement: () => {
      const frame = {
        hidden: false,
        tabIndex: 0,
        src: '',
        setAttribute: () => {},
        remove: () => {},
        contentWindow: {
          postMessage: (peticion: { id: string }) =>
            queueMicrotask(() =>
              aLaApp(
                {
                  type: 'sytue-e2e-result',
                  id: peticion.id,
                  ok: false,
                  error: 'signin',
                  handoff_key: clave,
                },
                frame.contentWindow,
              ),
            ),
        },
      };
      return frame;
    },
    body: {
      appendChild: (frame: { contentWindow: unknown }) =>
        queueMicrotask(() =>
          aLaApp({ type: 'sytue-e2e-ready', v: unlockBridgeVersion }, frame.contentWindow),
        ),
    },
  };
  return { win, doc } as unknown as {
    win: NonNullable<Parameters<typeof unwrapVaultInBridge>[0]['win']>;
    doc: NonNullable<Parameters<typeof unwrapVaultInBridge>[0]['doc']>;
  };
}

// «Entrar para desbloquear» lleva la clave de un solo uso del puente de ESTA app
// (`key`): con ella, Sytue ID devuelve la clave de desbloqueo sellada para ese puente.
// Sin ella, en Safari (almacenamiento particionado) el puente de la app nunca la ve y
// pide entrar para siempre (producción, v3.21.0). Antes lo vigilaba la URL de la
// custodia de Matrix (`signInURL`); ahora la arman las dos puertas con esta función.
//
// VISTO EN ROJO (2026-12-14), sin `clavePuente` en buildSignInUrl: «Expected: "KKKK…_qqqq…"
// Received: null» al leer `key`.
test('entrar para desbloquear lleva la clave del puente de esta app', async () => {
  const clave = 'K'.repeat(43) + '_' + 'q'.repeat(43);
  const { win, doc } = puenteSinClave(clave);
  const respuesta = await unwrapVaultInBridge(
    { idOrigin, subject: '0f3c', win, doc, timeoutMs: 1000 },
    { tenant: 'acme', product: 'drive', wrappers: [] },
  );
  expect(respuesta).toEqual({ ok: false, error: 'signin' });
  expect(bridgeHandoffKey()).toBe(clave);

  const url = new URL(buildSignInUrl('/rooms/', '/rooms/?id=1'), appOrigin);
  expect(url.pathname).toBe('/rooms/auth/login');
  expect(url.searchParams.get('unlock')).toBe('1');
  expect(url.searchParams.get('returnTo')).toBe('/rooms/?id=1');
  expect(url.searchParams.get('key')).toBe(clave);
  // También al identificarse otra vez y con los envoltorios viejos de la custodia.
  const otraVez = new URL(
    buildSignInUrl('/rooms', '/rooms/', { reauth: true, legado: 'L1' }),
    appOrigin,
  );
  expect(otraVez.searchParams.get('reauth')).toBe('1');
  expect(otraVez.searchParams.get('legacy')).toBe('L1');
  expect(otraVez.searchParams.get('key')).toBe(clave);
});
