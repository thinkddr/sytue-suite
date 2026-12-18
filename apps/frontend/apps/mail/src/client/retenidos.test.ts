/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Del servidor, sin enviar» por el API del correo. Con la bóveda, la lista y enviar
 * uno son del núcleo (`retained.outbound`, `retained.outbound.prepare` y después
 * `outbound.commit`, como cualquier envío). Sin ella, el API es el módulo `mailApi`
 * entero: la lista es vacía y enviar no pide nada al servidor. Ejecutar: `bun test`.
 */
import { describe, expect, test } from 'bun:test';

process.env.BASE_URL ??= '/mail/';

let peticiones = 0;
globalThis.fetch = (async () => {
  peticiones++;
  return new Response('{}', { status: 200, headers: { 'content-type': 'application/json' } });
}) as unknown as typeof fetch;

const { createPrivateMailApi } = await import('./privateMailApi.js');
const mailApi = await import('./mailApi.js');
type Cliente = Parameters<typeof createPrivateMailApi>[0];

const intento = { operation: 'op-retenida', id: 'intento' };

function cliente(responder: (accion: string, params: unknown) => unknown): {
  cliente: Cliente;
  llamadas: [string, unknown][];
} {
  const llamadas: [string, unknown][] = [];
  return {
    llamadas,
    cliente: {
      call: async (accion: string, params: unknown) => {
        llamadas.push([accion, params]);
        return responder(accion, params);
      },
    } as unknown as Cliente,
  };
}

/** Un rechazo del núcleo como lo da el puerto: `crypto_rejected` y su motivo aparte. */
function rechazo(motivo: string): Error {
  const e = new Error('crypto_rejected');
  Object.defineProperty(e, 'coreReason', { value: motivo });
  return e;
}

describe('«Del servidor, sin enviar»', () => {
  // VISTO EN ROJO (2026-12-07), tomando la operación por id: «expect(received).toEqual
  // (expected)» en la lista, con la operación donde va el id de la fila, que es lo que
  // pide `retained.outbound.prepare`; y sin confirmar después de preparar, lo mismo en
  // la lista de llamadas. Sin leer `unconfirmed`, «expect(received).toEqual(expected)»
  // con `unconfirmed` de menos.
  test('con la bóveda se le pide al núcleo, y enviar prepara y confirma', async () => {
    const { cliente: c, llamadas } = cliente((accion) => {
      if (accion === 'retained.outbound')
        return [
          {
            source: { kind: 'outbound', id: 'fila-1', size: 10, sha256: 'x' },
            operation: 'op-retenida',
            from: 'yo@ejemplo.eu',
            recipients: null,
            subject: 'Del servidor',
            state: 'queued',
            hold: 'scheduled',
            release_at: '2026-12-08T09:00:00Z',
            eligible: true,
            situation: 'enviar',
            prepared: false,
            unconfirmed: true,
          },
        ];
      if (accion === 'retained.outbound.prepare') return intento;
      return { Attempt: intento, ReleaseAt: '2026-12-08T09:00:00Z', Queued: true };
    });
    const api = createPrivateMailApi(c);
    const retenidos = await api.listRetainedOutbound();
    expect(retenidos).toEqual([
      {
        id: 'fila-1',
        from: 'yo@ejemplo.eu',
        recipients: [],
        subject: 'Del servidor',
        state: 'queued',
        releaseAt: '2026-12-08T09:00:00Z',
        eligible: true,
        situation: 'enviar',
        prepared: false,
        unconfirmed: true,
      },
    ]);
    expect(await api.sendRetained('fila-1')).toEqual({ releaseAt: '2026-12-08T09:00:00Z' });
    expect(llamadas).toEqual([
      ['retained.outbound', {}],
      ['retained.outbound.prepare', { id: 'fila-1', consent: 'smtp-transit-v1' }],
      ['outbound.commit', { attempt: intento }],
    ]);
  });

  // VISTO EN ROJO (2026-12-07), sin mirar el motivo del rechazo: «expect(received).
  // toMatchObject(expected)» con `crypto_rejected` donde se esperaba el código
  // `retained_already_requested`.
  test('lo que otro dispositivo ya pidió se dice aparte, y lo demás tal cual', async () => {
    let motivo = 'envio_empezado';
    const { cliente: c, llamadas } = cliente((accion) => {
      if (accion === 'retained.outbound.prepare') throw rechazo(motivo);
      return {};
    });
    const api = createPrivateMailApi(c);
    await expect(api.sendRetained('fila-1')).rejects.toMatchObject({
      status: 409,
      code: mailApi.RETAINED_ALREADY,
    });
    motivo = 'no_listo';
    await expect(api.sendRetained('fila-1')).rejects.toMatchObject({
      message: 'crypto_rejected',
    });
    expect(llamadas.map(([accion]) => accion)).toEqual([
      'retained.outbound.prepare',
      'retained.outbound.prepare',
    ]);
  });

  // Lo que le pasó a cada retenido llega del núcleo; una situación que esta versión no
  // conoce se dice como la que no se sabe, nunca como «se puede enviar».
  //
  // VISTO EN ROJO (2026-12-13), sin leer `situation`: «expect(received).toEqual
  // (expected)» con `situation` de menos en las tres filas.
  test('cada retenido dice qué le pasó', async () => {
    const fila = (id: string, eligible: boolean, situation?: string) => ({
      source: { id },
      from: 'yo@ejemplo.eu',
      recipients: ['ana@ejemplo.eu'],
      state: 'deferred',
      release_at: '2026-12-08T09:00:00Z',
      eligible,
      ...(situation ? { situation } : {}),
    });
    const { cliente: c } = cliente(() => [
      fila('a', false, 'no_llego'),
      fila('b', false, 'otra'),
      fila('c', true),
    ]);
    const situaciones = (await createPrivateMailApi(c).listRetainedOutbound()).map((r) => [
      r.id,
      r.situation,
    ]);
    expect(situaciones).toEqual([
      ['a', 'no_llego'],
      ['b', 'dudoso'],
      ['c', 'enviar'],
    ]);
  });

  // Si se preparó y la confirmación falla, ya está pedido: el núcleo lo sigue intentando.
  // No es «no se pudo enviar».
  //
  // VISTO EN ROJO (2026-12-13), dejando pasar el error de la confirmación: «expect
  // (received).toMatchObject(expected)» con `se cortó` donde se esperaba el código
  // `retained_pending_confirmation`.
  test('lo preparado que no se pudo confirmar se dice pedido', async () => {
    const { cliente: c } = cliente((accion) => {
      if (accion === 'retained.outbound.prepare') return intento;
      throw new Error('se cortó');
    });
    await expect(createPrivateMailApi(c).sendRetained('fila-1')).rejects.toMatchObject({
      code: mailApi.RETAINED_PENDING,
    });
  });

  // Lo que otro dispositivo quitó o canceló no «ya se pidió»: no salió ni saldrá. Si se
  // llegó a preparar aquí, el núcleo lo da por cancelado al confirmar y lo devuelve a
  // Borradores, y decir «saldrá a su hora» era falso.
  //
  // VISTO EN ROJO (2026-12-13), sin mirar `envio_quitado`: «expect(received).
  // toMatchObject(expected)» con `crypto_rejected` donde se esperaba
  // `retained_removed_elsewhere`; y sin mirar el recibo de la confirmación, «Expected
  // promise that rejects» porque se resolvió con su hora.
  test('lo quitado en otro dispositivo se dice quitado, no pedido', async () => {
    const { cliente: quitado } = cliente((accion) => {
      if (accion === 'retained.outbound.prepare') throw rechazo('envio_quitado');
      return {};
    });
    await expect(createPrivateMailApi(quitado).sendRetained('fila-1')).rejects.toMatchObject({
      status: 409,
      code: mailApi.RETAINED_REMOVED,
    });
    const { cliente: cancelado } = cliente((accion) => {
      if (accion === 'retained.outbound.prepare') return intento;
      return {
        Attempt: intento,
        ReleaseAt: '2026-12-08T09:00:00Z',
        Queued: false,
        Receipt: { operation: 'op-retenida', states: ['canceled'], canceled: true },
      };
    });
    await expect(createPrivateMailApi(cancelado).sendRetained('fila-1')).rejects.toMatchObject({
      status: 409,
      code: mailApi.RETAINED_REMOVED_DRAFT,
    });
  });

  // «Quitar» lo que ya se pidió enviar no lo quita: el núcleo dice `envio_empezado`, y la
  // pantalla lo dice aparte.
  //
  // VISTO EN ROJO (2026-12-13), sin mirar el motivo: «expect(received).toMatchObject
  // (expected)» con `crypto_rejected` donde se esperaba `retained_already_requested`.
  test('quitar lo que ya se pidió enviar se dice aparte', async () => {
    const { cliente: c } = cliente(() => {
      throw rechazo('envio_empezado');
    });
    await expect(createPrivateMailApi(c).discardRetained('fila-1')).rejects.toMatchObject({
      status: 409,
      code: mailApi.RETAINED_ALREADY,
    });
  });

  // Quitar uno de la lista es del núcleo, y sin la bóveda no pide nada.
  //
  // VISTO EN ROJO (2026-12-07), sin `discardRetained`: «TypeError:
  // createPrivateMailApi(c).discardRetained is not a function»; y sin el de `mailApi`,
  // «TypeError: mailApi.discardRetained is not a function».
  test('quitar uno se le pide al núcleo, y sin la bóveda no pide nada', async () => {
    const { cliente: c, llamadas } = cliente(() => null);
    await createPrivateMailApi(c).discardRetained('fila-1');
    expect(llamadas).toEqual([['retained.outbound.discard', { id: 'fila-1' }]]);
    peticiones = 0;
    await mailApi.discardRetained('fila-1');
    expect(peticiones).toBe(0);
  });

  // VISTO EN ROJO (2026-12-07), sin `listRetainedOutbound` en `mailApi`: «TypeError:
  // mailApi.listRetainedOutbound is not a function».
  test('sin la bóveda la lista está vacía, y enviar no pide nada', async () => {
    peticiones = 0;
    expect(await mailApi.listRetainedOutbound()).toEqual([]);
    await expect(mailApi.sendRetained('fila-1')).rejects.toMatchObject({
      status: 409,
      code: 'private_mail_operation_unavailable',
    });
    expect(peticiones).toBe(0);
  });
});
