/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La puerta del correo privado con la autoridad de Matrix retirada en Rooms (ADR
 * 0087, entrega 5): solo se ofrece pasar a la bóveda, sin «seguir con el correo
 * anterior», y la duda ya no abre Matrix sino un «Reintentar». La puerta lo sabe
 * solo por la respuesta de Rooms. Ante la duda nunca se ofrece vaciar, y el 403
 * `storage_access_denied` se explica en vez de reintentarse para siempre.
 * Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { useT } from '../i18n/index.js';
import { en } from '../i18n/messages/en.js';
import { PrivateMailGate } from './PrivateMailGate.js';

if (typeof document === 'undefined') GlobalRegistrator.register();

const fetchOriginal = globalThis.fetch;
let respuestas: Array<() => Response> = [];
let pedidos = 0;
let rutas: string[] = [];

beforeEach(() => {
  respuestas = [];
  pedidos = 0;
  rutas = [];
  globalThis.localStorage.clear();
  globalThis.sessionStorage.clear();
  globalThis.fetch = (async (input: RequestInfo | URL) => {
    pedidos++;
    rutas.push(String(input));
    const siguiente = respuestas.shift();
    if (!siguiente) throw new Error('sin red');
    return siguiente();
  }) as unknown as typeof fetch;
});

// Lo pintado se desmonta al acabar cada prueba: la puerta de Matrix sigue pidiendo
// su arranque después de pintarse, y sin desmontarla esa petición se come la
// respuesta preparada para la prueba siguiente.
const montados: HTMLElement[] = [];

afterEach(() => {
  for (const host of montados.splice(0)) render(null, host);
  globalThis.fetch = fetchOriginal;
  document.body.innerHTML = '';
});

const retirada = () =>
  Response.json({ error: { code: 'storage_matrix_retired' } }, { status: 409 });

async function pintar(vault = true) {
  const host = document.createElement('div');
  document.body.appendChild(host);
  montados.push(host);
  await act(async () => {
    render(
      <PrivateMailGate vault={vault} actor="user-1" tenant="acme" locale="en">
        {() => <p>buzón</p>}
      </PrivateMailGate>,
      host,
    );
  });
  // La lectura de la autoridad y su respuesta.
  await act(async () => {
    await new Promise((r) => setTimeout(r, 0));
  });
  return host;
}

const botones = (host: HTMLElement) =>
  [...host.querySelectorAll('button')].map((b) => b.textContent?.trim());

test('con Matrix retirada solo se ofrece pasar a la bóveda, y avisa antes de la casilla', async () => {
  respuestas.push(retirada);
  const host = await pintar();
  expect(host.querySelector('h1')?.textContent).toBe(en['privateMail.vaultMoveRetiredTitle']);
  const texto = host.querySelector('p')?.textContent;
  expect(texto).toBe(en['privateMail.vaultMoveRetiredBody']);
  expect(host.textContent).toContain(en['privateMail.vaultMoveUnderstood']);
  expect(botones(host)).toContain(en['privateMail.handoverConfirm']);
  expect(botones(host)).not.toContain(en['privateMail.vaultMoveKeep']);
  // El aviso va antes de la casilla.
  const casilla = host.querySelector('input[type="checkbox"]')!;
  expect(
    host.querySelector('p')!.compareDocumentPosition(casilla) & Node.DOCUMENT_POSITION_FOLLOWING,
  ).toBeTruthy();
  expect(pedidos).toBe(1);
});

test('ante la duda, con Matrix retirada, no se abre Matrix: «Reintentar»', async () => {
  // Rooms ya dijo una vez que Matrix está retirada.
  respuestas.push(retirada);
  await pintar();
  document.body.innerHTML = '';

  // Ahora la lectura falla (sin red): ni Matrix ni propuesta de vaciar.
  const host = await pintar();
  expect(host.textContent).toContain(en['privateMail.vaultMoveCheckFailed']);
  expect(host.textContent).not.toContain(en['privateMail.handoverOffer']);
  expect(botones(host)).toEqual([en['common.retry']]);

  // «Reintentar» vuelve a preguntar; si Rooms contesta, se sigue por ahí.
  respuestas.push(retirada);
  const reintentar = [...host.querySelectorAll('button')][0]!;
  await act(async () => {
    reintentar.click();
  });
  await act(async () => {
    await new Promise((r) => setTimeout(r, 0));
  });
  expect(pedidos).toBe(3);
  expect(host.querySelector('h1')?.textContent).toBe(en['privateMail.vaultMoveRetiredTitle']);
});

test('confirmar el traspaso con Matrix retirada pide el traspaso en la pestaña', async () => {
  respuestas.push(retirada);
  const host = await pintar();
  const casilla = host.querySelector<HTMLInputElement>('input[type="checkbox"]')!;
  await act(async () => casilla.click());
  const vaciar = [...host.querySelectorAll('button')].find(
    (b) => b.textContent?.trim() === en['privateMail.handoverConfirm'],
  )!;
  expect(vaciar.disabled).toBe(false);
  // Al confirmar la puerta pasa a la de la bóveda del traspaso; aquí solo importa
  // que la marca quede en la pestaña (la puerta de la bóveda no se prueba aquí).
  await act(async () => {
    try {
      vaciar.click();
    } catch {
      /* la puerta de la bóveda necesita el núcleo; no es lo que se prueba */
    }
  });
  expect(globalThis.sessionStorage.getItem('sytue.mail.traspaso:acme:user-1')).toBe('1');
});

test('ante la duda, sin Matrix retirada, se abre Matrix sin la oferta de vaciar', async () => {
  // VISTO EN ROJO (2026-12-06), con la regla de antes: «Expected to not contain:
  // "Can't open your mail? Empty it and move it to the vault"».
  // La lectura falla (sin red) y en este navegador Rooms nunca dijo «retirada»: el
  // correo puede tener datos en la bóveda, así que vaciar no se ofrece.
  const host = await pintar();
  // El marco de la puerta de Matrix (`MatrixSourceGate`), no el armazón vacío.
  expect(host.querySelector('main')).not.toBeNull();
  expect(host.textContent).not.toContain(en['privateMail.handoverOffer']);
  expect(host.textContent).not.toContain(en['privateMail.vaultMoveCheckFailed']);
  expect(pedidos).toBe(1);
});

async function hasta(check: () => boolean): Promise<void> {
  const fin = Date.now() + 4000;
  while (!check()) {
    if (Date.now() > fin) throw new Error('la puerta no llegó al estado esperado');
    await act(async () => {
      await new Promise((r) => setTimeout(r, 20));
    });
  }
}

// La duda pudo ser solo la red, y con el correo ya en la bóveda Matrix no abre nunca:
// si Matrix no abre, «Reintentar» vuelve a preguntar a Rooms sin recargar la página,
// como la app nativa (`correoMatrixDudoso`), en vez del de Matrix, que solo insiste
// con Matrix. Ni ahí ni después se ofrece vaciar.
//
// VISTO EN ROJO (2026-12-06), sin avisar a mano del fallo de Matrix: «error: la puerta
// no llegó al estado esperado» (se quedaba en el «Reintentar» de Matrix).
test('ante la duda, si Matrix no abre, «Reintentar» vuelve a preguntar a Rooms', async () => {
  // Sin red: ni Rooms contesta ni el arranque de Matrix llega.
  const host = await pintar();
  await hasta(() => host.textContent?.includes(en['privateMail.vaultMoveCheckFailed']) ?? false);
  expect(host.textContent).not.toContain(en['privateMail.handoverOffer']);
  expect(botones(host)).toEqual([en['common.retry']]);
  const antes = pedidos;
  expect(rutas.filter((r) => r.endsWith('/api/matrix/storage/authority/'))).toHaveLength(1);

  // Rooms contesta ahora: se sigue por ahí, sin haber recargado nada.
  respuestas.push(retirada);
  await act(async () => {
    [...host.querySelectorAll('button')][0]!.click();
  });
  await hasta(
    () => host.querySelector('h1')?.textContent === en['privateMail.vaultMoveRetiredTitle'],
  );
  expect(pedidos).toBe(antes + 1);
  expect(rutas.filter((r) => r.endsWith('/api/matrix/storage/authority/'))).toHaveLength(2);
});

// Apagar el conmutador (la vuelta atrás) no quita esa salida a la duda.
//
// VISTO EN ROJO (2026-12-06), llevando a mano la duda a `destinoSinConmutador`: «error:
// la puerta no llegó al estado esperado».
test('con el conmutador apagado, la duda también vuelve a preguntar si Matrix no abre', async () => {
  const host = await pintar(false);
  await hasta(() => host.textContent?.includes(en['privateMail.vaultMoveCheckFailed']) ?? false);
  expect(botones(host)).toEqual([en['common.retry']]);
  expect(host.textContent).not.toContain(en['privateMail.handoverOffer']);
});

test('sin acceso (el 403 `storage_access_denied`) se explica, no se reintenta a ciegas', async () => {
  // VISTO EN ROJO (2026-12-06), antes de leer el 403: «Expected to contain: "Your
  // account doesn’t have access to its encrypted data in this organization right
  // now. If you think this is a mistake, contact whoever manages your
  // organization." Received: "Loading…Can't open your mail? Empty it and move it
  // to the vault"».
  respuestas.push(() =>
    Response.json({ error: { code: 'storage_access_denied' } }, { status: 403 }),
  );
  const host = await pintar();
  expect(host.textContent).toContain(useT('en')('vault.accessDenied'));
  expect(host.textContent).not.toContain(en['privateMail.handoverOffer']);
  expect(host.textContent).not.toContain(en['privateMail.vaultMoveCheckFailed']);
  expect(botones(host)).toEqual([en['common.retry']]);

  // «Reintentar» vuelve a preguntar: si Sytue ID devolvió el acceso, se sigue.
  respuestas.push(retirada);
  await act(async () => {
    [...host.querySelectorAll('button')][0]!.click();
  });
  await act(async () => {
    await new Promise((r) => setTimeout(r, 0));
  });
  expect(pedidos).toBe(2);
  expect(host.querySelector('h1')?.textContent).toBe(en['privateMail.vaultMoveRetiredTitle']);
});

// VISTO EN ROJO (2026-12-06): «expect(received).not.toBeNull() Received: null» (se
// montaba la puerta de Matrix sin preguntar a Rooms).
test('con el conmutador apagado, quien ya tiene el correo en la bóveda la sigue abriendo', async () => {
  // Apagar `SYTUE_MAIL_BOVEDA` es la vuelta atrás del guion de prueba; una cuenta
  // cuyo correo ya vive en la bóveda no tiene nada en Matrix que abrir.
  respuestas.push(() => Response.json({ user_id: '@sytue_storage_mail_acme_user-1:sytue-vault' }));
  const host = await pintar(false);
  expect(rutas[0]).toEndWith('/api/matrix/storage/authority/');
  // La puerta de la bóveda (`PqVaultGate`), no la de Matrix.
  expect(host.querySelector('[data-sytue-boveda]')).not.toBeNull();
  expect(host.textContent).not.toContain(en['privateMail.handoverOffer']);
});

// VISTO EN ROJO (2026-12-06), invirtiendo a mano lo que vigila (la cuenta nueva a la
// bóveda sin conmutador): «expect(received).toBeNull() Received: HTMLElement».
test('con el conmutador apagado, una cuenta sin correo todavía sigue yendo por Matrix', async () => {
  // El conmutador decide las altas y el traspaso: sin él, nadie entra nuevo en la bóveda.
  respuestas.push(() =>
    Response.json({ code: 'storage_root_enrollment_required' }, { status: 409 }),
  );
  const host = await pintar(false);
  expect(rutas[0]).toEndWith('/api/matrix/storage/authority/');
  expect(host.querySelector('main')).not.toBeNull();
  expect(host.querySelector('[data-sytue-boveda]')).toBeNull();
  expect(host.textContent).not.toContain(en['privateMail.handoverOffer']);
});
