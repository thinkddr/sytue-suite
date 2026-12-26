/* SPDX-License-Identifier: Apache-2.0 */
import { describe, expect, test } from 'bun:test';
import {
  aprenderRetirada,
  correoSobreBoveda,
  destinoCorreo,
  destinoSinConmutador,
  elegirAlmacenCorreo,
  olvidarTraspaso,
  pedirTraspaso,
  quiereSeguirConMatrix,
  seguirConMatrix,
  traspasoPedido,
} from './almacenCorreo.js';

function con(res: Response | Error) {
  const pedidos: Request[] = [];
  const fetchImpl = (async (input: RequestInfo | URL, init?: RequestInit) => {
    pedidos.push(new Request(new URL(String(input), 'https://mail.sytue.eu'), init));
    if (res instanceof Error) throw res;
    return res.clone();
  }) as typeof fetch;
  return { fetchImpl, pedidos };
}

const elegir = (fetchImpl: typeof fetch, tenant: string | null = 'acme') =>
  elegirAlmacenCorreo({
    basePath: '/mail',
    actor: 'user-1',
    tenant: tenant ?? undefined,
    fetchImpl,
  });

describe('dónde vive el correo privado (ADR 0087)', () => {
  test('el conmutador solo se enciende con «activado»', () => {
    expect(correoSobreBoveda('activado')).toBe(true);
    for (const v of [undefined, '', '1', 'true', 'ACTIVADO'])
      expect(correoSobreBoveda(v)).toBe(false);
  });

  test('autoridad de la bóveda → bóveda; de Matrix → Matrix; ninguna → cuenta nueva', async () => {
    const boveda = con(Response.json({ user_id: '@sytue_storage_mail_acme_user-1:sytue-vault' }));
    expect(await elegir(boveda.fetchImpl)).toBe('boveda');
    expect(boveda.pedidos[0]!.url).toBe('https://mail.sytue.eu/mail/api/matrix/storage/authority/');
    expect(boveda.pedidos[0]!.headers.get('x-sytue-storage-scope') ?? '').not.toBe('');
    expect(
      await elegir(
        con(Response.json({ user_id: '@sytue_storage_mail_acme_user-1:matrix.sytue.eu' }))
          .fetchImpl,
      ),
    ).toBe('matrix');
    expect(
      await elegir(
        con(Response.json({ code: 'storage_root_enrollment_required' }, { status: 409 })).fetchImpl,
      ),
    ).toBe('nueva');
  });

  // Apagar el conmutador es la vuelta atrás del guion de prueba: decide quién entra
  // en la bóveda, no quién la abre. Quien ya tiene el correo ahí la sigue abriendo.
  //
  // VISTO EN ROJO (2026-12-06), en la puerta (PrivateMailGate.test.tsx): con el
  // conmutador apagado y la autoridad de la bóveda, «expect(received).not.toBeNull()
  // Received: null» (se montaba la puerta de Matrix).
  test('con el conmutador apagado solo la bóveda confirmada abre la bóveda', () => {
    expect(destinoSinConmutador('boveda')).toBe('boveda');
    for (const elegido of ['nueva', 'matrix', 'retirada', 'dudoso', 'sinAcceso'] as const)
      expect(destinoSinConmutador(elegido)).toBe('matrix');
    // Con el conmutador, la cuenta nueva se da de alta en la bóveda.
    for (const traspaso of [false, true])
      for (const seguir of [false, true])
        for (const retirada of [false, true])
          expect(destinoCorreo('nueva', traspaso, seguir, retirada)).toBe('boveda');
  });

  test('Matrix retirada en Rooms (entrega 5) → «retirada», distinta de cuenta nueva', async () => {
    for (const body of [
      { code: 'storage_matrix_retired' },
      { error: { code: 'storage_matrix_retired' } },
      { error: 'Conflict', code: 'storage_matrix_retired' },
    ])
      expect(await elegir(con(Response.json(body, { status: 409 })).fetchImpl)).toBe('retirada');
    // El código con otro estado no es la retirada.
    expect(
      await elegir(
        con(Response.json({ code: 'storage_matrix_retired' }, { status: 503 })).fetchImpl,
      ),
    ).toBe('dudoso');
  });

  // VISTO EN ROJO (2026-12-06), antes de leer el 403: «Expected: "sinAcceso"
  // Received: "dudoso"».
  test('sin acceso (el 403 `storage_access_denied`) → «sinAcceso», no la duda', async () => {
    for (const body of [
      { code: 'storage_access_denied' },
      { error: { code: 'storage_access_denied' } },
    ])
      expect(await elegir(con(Response.json(body, { status: 403 })).fetchImpl)).toBe('sinAcceso');
    // Otro 403 (el del BFF, `cross_site`, o uno sin código) sigue siendo la duda.
    for (const body of [{ code: 'cross_site' }, { error: { code: 'forbidden' } }, {}])
      expect(await elegir(con(Response.json(body, { status: 403 })).fetchImpl)).toBe('dudoso');
    // Y el código con otro estado, también.
    expect(
      await elegir(
        con(Response.json({ code: 'storage_access_denied' }, { status: 409 })).fetchImpl,
      ),
    ).toBe('dudoso');
  });

  // El código se lee con `codigoDeError` (D25, ADR 0084), pero el `error` escrito como
  // texto en la raíz no cuenta, como en el nativo (`api.Error.Code()`, que solo lee el
  // sobre y el `code` de la raíz). Rooms contesta siempre con el sobre de httpx; una forma
  // que no es la suya no puede abrir `retirada`, la rama que solo ofrece vaciar.
  //
  // VISTO EN ROJO (2026-12-14) con `codigoDeError(body)` a secas: «Expected: "dudoso"
  // Received: "retirada"» con `{ error: 'storage_matrix_retired' }`.
  test('el código como texto en la raíz es la duda, como en el nativo', async () => {
    const casos: [number, string][] = [
      [409, 'storage_matrix_retired'],
      [409, 'storage_root_enrollment_required'],
      [403, 'storage_access_denied'],
    ];
    for (const [status, error] of casos)
      expect(await elegir(con(Response.json({ error }, { status })).fetchImpl)).toBe('dudoso');
  });

  test('ante la duda, «dudoso»: ni bóveda ni propuesta de vaciar', async () => {
    expect(await elegir(con(Response.json({ code: 'otra' }, { status: 409 })).fetchImpl)).toBe(
      'dudoso',
    );
    expect(await elegir(con(new Response('x', { status: 503 })).fetchImpl)).toBe('dudoso');
    expect(await elegir(con(new Error('red')).fetchImpl)).toBe('dudoso');
    expect(await elegir(con(Response.json({})).fetchImpl)).toBe('dudoso');
    expect(await elegir(con(Response.json({ user_id: '' })).fetchImpl)).toBe('dudoso');
    const sinOrg = con(Response.json({ user_id: 'x:sytue-vault' }));
    expect(await elegir(sinOrg.fetchImpl, null)).toBe('dudoso');
    expect(sinOrg.pedidos).toHaveLength(0);
  });
});

describe('vaciar y pasar a la bóveda (ADR 0087)', () => {
  function memoria() {
    const m = new Map<string, string>();
    return {
      getItem: (k: string) => m.get(k) ?? null,
      setItem: (k: string, v: string) => void m.set(k, v),
      removeItem: (k: string) => void m.delete(k),
    };
  }

  test('con la bóveda ya elegida nunca se vuelve a vaciar', () => {
    for (const seguir of [false, true]) {
      expect(destinoCorreo('boveda', true, seguir)).toBe('boveda');
      expect(destinoCorreo('boveda', false, seguir)).toBe('boveda');
    }
    expect(destinoCorreo('matrix', true)).toBe('traspaso');
  });

  // La duda puede ocultar una bóveda que ya es la autoridad y tiene correo (un
  // traspaso ya registrado que un fallo de red no dejó leer): con ella no se abre
  // nada que vacíe, ni con un traspaso pedido a medias. `matrix` tampoco vale: lleva
  // debajo la salida de vaciar.
  //
  // VISTO EN ROJO (2026-12-06), con la regla de antes: «Expected to contain:
  // "matrix" Received: [ "dudoso", "reintentar" ]».
  test('una respuesta dudosa nunca lleva a vaciar', () => {
    for (const traspaso of [false, true])
      for (const seguir of [false, true])
        for (const retirada of [false, true])
          expect(['dudoso', 'reintentar']).toContain(
            destinoCorreo('dudoso', traspaso, seguir, retirada),
          );
    expect(destinoCorreo('dudoso', false)).toBe('dudoso');
    expect(destinoCorreo('dudoso', false, true)).toBe('dudoso');
    // Un traspaso pedido a medias: «Reintentar», que vuelve a preguntar a Rooms.
    expect(destinoCorreo('dudoso', true)).toBe('reintentar');
    expect(destinoCorreo('dudoso', true, false, true)).toBe('reintentar');
  });

  // VISTO EN ROJO (2026-12-06): «Expected: "sinAcceso" Received: "matrix"».
  test('sin acceso se explica, pase lo que pase en esta pestaña', () => {
    for (const traspaso of [false, true])
      for (const seguir of [false, true])
        for (const retirada of [false, true])
          expect(destinoCorreo('sinAcceso', traspaso, seguir, retirada)).toBe('sinAcceso');
  });

  test('con correo de Matrix se propone pasar a la bóveda, aunque Matrix abra', () => {
    expect(destinoCorreo('matrix', false)).toBe('elegir');
    // «Seguir con el correo anterior por ahora» en esta pestaña: Matrix, sin volver a proponer.
    expect(destinoCorreo('matrix', false, true)).toBe('matrix');
  });

  test('con Matrix retirada solo queda pasar, y la duda no abre Matrix', () => {
    // Retirada: la pantalla sin «seguir», aunque en esta pestaña se eligiera seguir.
    expect(destinoCorreo('retirada', false)).toBe('pasar');
    expect(destinoCorreo('retirada', false, true)).toBe('pasar');
    expect(destinoCorreo('retirada', false, true, true)).toBe('pasar');
    // Un traspaso ya pedido sigue; la bóveda gana siempre.
    expect(destinoCorreo('retirada', true)).toBe('traspaso');
    expect(destinoCorreo('boveda', false, false, true)).toBe('boveda');
    // La duda, sabiendo que Matrix está retirada: «Reintentar», nunca Matrix.
    expect(destinoCorreo('dudoso', false, false, true)).toBe('reintentar');
    expect(destinoCorreo('dudoso', false, true, true)).toBe('reintentar');
    // Sin la retirada, la duda va por Matrix sin la salida de vaciar.
    expect(destinoCorreo('dudoso', false, false, false)).toBe('dudoso');
    expect(destinoCorreo('matrix', false, false, false)).toBe('elegir');
    expect(destinoCorreo('matrix', false, true, false)).toBe('matrix');
  });

  test('la retirada se aprende de Rooms: «retirada» la recuerda, «matrix» la olvida', () => {
    const s = memoria();
    expect(aprenderRetirada(s, 'user-1', 'acme', 'dudoso')).toBe(false);
    expect(aprenderRetirada(s, 'user-1', 'acme', 'retirada')).toBe(true);
    // La duda y la bóveda no la cambian.
    expect(aprenderRetirada(s, 'user-1', 'acme', 'dudoso')).toBe(true);
    expect(aprenderRetirada(s, 'user-1', 'acme', 'boveda')).toBe(true);
    // Es de esta persona y organización.
    expect(aprenderRetirada(s, 'user-2', 'acme', 'dudoso')).toBe(false);
    expect(aprenderRetirada(s, 'user-1', 'otra', 'dudoso')).toBe(false);
    // Una respuesta de Matrix (el conmutador de Rooms apagado) la olvida.
    expect(aprenderRetirada(s, 'user-1', 'acme', 'matrix')).toBe(false);
    expect(aprenderRetirada(s, 'user-1', 'acme', 'dudoso')).toBe(false);
    // Sin almacén, o con uno roto, vale la respuesta de ahora.
    const bloqueado = () => {
      throw new Error('bloqueado');
    };
    const roto = { getItem: bloqueado, setItem: bloqueado, removeItem: bloqueado };
    expect(aprenderRetirada(roto, 'user-1', 'acme', 'retirada')).toBe(true);
    expect(aprenderRetirada(roto, 'user-1', 'acme', 'dudoso')).toBe(false);
    expect(aprenderRetirada(undefined, 'user-1', 'acme', 'retirada')).toBe(true);
    expect(aprenderRetirada(undefined, 'user-1', 'acme', 'dudoso')).toBe(false);
  });

  test('«seguir con el anterior» vale para esta persona y organización', () => {
    const m = new Map<string, string>();
    const s = {
      getItem: (k: string) => m.get(k) ?? null,
      setItem: (k: string, v: string) => void m.set(k, v),
      removeItem: (k: string) => void m.delete(k),
    };
    expect(quiereSeguirConMatrix(s, 'user-1', 'acme')).toBe(false);
    seguirConMatrix(s, 'user-1', 'acme');
    expect(quiereSeguirConMatrix(s, 'user-1', 'acme')).toBe(true);
    expect(quiereSeguirConMatrix(s, 'user-2', 'acme')).toBe(false);
    expect(quiereSeguirConMatrix(s, 'user-1', 'otra')).toBe(false);
    expect(traspasoPedido(s, 'user-1', 'acme')).toBe(false);
    const bloqueado = () => {
      throw new Error('bloqueado');
    };
    const roto = { getItem: bloqueado, setItem: bloqueado, removeItem: bloqueado };
    seguirConMatrix(roto, 'user-1', 'acme');
    expect(quiereSeguirConMatrix(roto, 'user-1', 'acme')).toBe(false);
    expect(quiereSeguirConMatrix(undefined, 'user-1', 'acme')).toBe(false);
  });

  test('la marca es de esta persona y organización, y sin almacén no rompe', () => {
    const s = memoria();
    expect(traspasoPedido(s, 'user-1', 'acme')).toBe(false);
    pedirTraspaso(s, 'user-1', 'acme');
    expect(traspasoPedido(s, 'user-1', 'acme')).toBe(true);
    expect(traspasoPedido(s, 'user-2', 'acme')).toBe(false);
    expect(traspasoPedido(s, 'user-1', 'otra')).toBe(false);
    olvidarTraspaso(s, 'user-1', 'acme');
    expect(traspasoPedido(s, 'user-1', 'acme')).toBe(false);
    const bloqueado = () => {
      throw new Error('bloqueado');
    };
    const roto = { getItem: bloqueado, setItem: bloqueado, removeItem: bloqueado };
    expect(traspasoPedido(roto, 'user-1', 'acme')).toBe(false);
    pedirTraspaso(roto, 'user-1', 'acme');
    olvidarTraspaso(roto, 'user-1', 'acme');
    expect(traspasoPedido(undefined, 'user-1', 'acme')).toBe(false);
  });
});
