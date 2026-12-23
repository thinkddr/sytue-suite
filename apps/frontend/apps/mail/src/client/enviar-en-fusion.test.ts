/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Enviar con la bóveda durante una fusión de la organización. Enviar son dos pasos del
 * núcleo: `outbound.prepare` deja el correo, con su consentimiento, en el diario cifrado
 * del dispositivo (no escribe en la bóveda), y `outbound.commit` lo publica, que es lo
 * que la fusión no deja. Lo preparado lo confirma solo el trabajador del núcleo
 * (`RunOutbound`) cuando la fusión acaba: ya está pedido y saldrá. Si el redactor lo
 * decía como «inténtalo cuando termine», cada intento era otra operación que también
 * salía. Ejecutar: `bun test`.
 */
import { expect, test } from 'bun:test';

process.env.BASE_URL ??= '/mail/';

const { createPrivateMailApi, entregaParcial, envioNoPedido, envioYaSalido } =
  await import('./privateMailApi.js');
const { SEND_AFTER_MERGE, SEND_CANCELED, SEND_REJECTED, SEND_UNCONFIRMED } =
  await import('./mailApi.js');
type Cliente = Parameters<typeof createPrivateMailApi>[0];

/** Un rechazo del núcleo como lo da el puerto: `crypto_rejected` y su motivo aparte. */
function rechazo(motivo: string): Error {
  const e = new Error('crypto_rejected');
  Object.defineProperty(e, 'coreReason', { value: motivo });
  return e;
}
/** La valla de una fusión, como la deja el servicio en el motivo del núcleo. */
const FUSION = 'records.http_503.admission_closed';

function cliente(responder: (accion: string) => unknown): {
  cliente: Cliente;
  llamadas: string[];
} {
  const llamadas: string[] = [];
  return {
    llamadas,
    cliente: {
      compose: async () => ({
        from: 'ana@ejemplo.eu',
        recipients: ['luis@ejemplo.eu'],
        body: new Uint8Array([1, 2, 3]),
      }),
      releaseBody: () => {},
      call: async (accion: string) => {
        llamadas.push(accion);
        return responder(accion);
      },
    } as unknown as Cliente,
  };
}

const correo = {
  to: [{ email: 'luis@ejemplo.eu' }],
  subject: 'Presupuesto',
  textBody: 'Qué tal',
  draftMailboxId: 'borradores',
};

// VISTO EN ROJO (2026-12-14), relanzando el fallo de confirmar tal cual, como antes:
// «expect(received).toMatchObject(expected)» con `[Error: crypto_rejected]` donde se
// esperaba `MailHttpError` con el código `send_after_merge`.
test('preparado y sin confirmar por la fusión, el envío se dice pedido', async () => {
  const { cliente: c, llamadas } = cliente((accion) => {
    if (accion === 'outbound.prepare') return { operation: 'op', id: 'intento' };
    throw rechazo(FUSION);
  });
  await expect(createPrivateMailApi(c).sendEmail(correo)).rejects.toMatchObject({
    name: 'MailHttpError',
    code: SEND_AFTER_MERGE,
  });
  expect(llamadas).toEqual(['outbound.prepare', 'outbound.commit']);
});

// Si la fusión no deja ni prepararlo, no hay nada pedido: sigue siendo la fusión, y el
// redactor la dice como la puerta.
//
// VISTO EN ROJO (2026-12-14), dando también por pedida la fusión al preparar:
// `[MailHttpError: Error 202 (send_after_merge)]` donde se esperaba `crypto_rejected`.
test('sin preparar no se dice pedido', async () => {
  const sinPreparar = cliente(() => {
    throw rechazo(FUSION);
  });
  await expect(createPrivateMailApi(sinPreparar.cliente).sendEmail(correo)).rejects.toMatchObject({
    message: 'crypto_rejected',
  });
  expect(sinPreparar.llamadas).toEqual(['outbound.prepare']);
});

// Preparado y con otro fallo al confirmar, también está pedido: el núcleo lo confirma
// por su cuenta (`RunOutbound`), así que puede que ya haya salido. Se dice así
// (`SEND_UNCONFIRMED`), y repetirlo con la misma operación solo vuelve a confirmar lo
// preparado: ni compone ni prepara otro. Antes salía el fallo tal cual, el redactor
// decía «No se pudo enviar» y el reintento era otra operación: dos correos.
//
// VISTO EN ROJO (2026-12-14), sobre el API anterior: `[Error: crypto_rejected]` donde
// se esperaba `MailHttpError` con el código `send_unconfirmed`.
test('preparado y sin confirmar por otro fallo, reintentar con el mismo intento solo confirma', async () => {
  let confirmar = 0;
  const { cliente: c, llamadas } = cliente((accion) => {
    if (accion === 'outbound.prepare') return { operation: 'op', id: 'intento' };
    if (++confirmar === 1) throw rechazo('no_listo');
    return { Attempt: { operation: 'op' }, ReleaseAt: '2026-12-14T10:00:00Z', Queued: false };
  });
  const api = createPrivateMailApi(c);
  const intento = { operation: 'op' };
  await expect(api.sendEmail(correo, intento)).rejects.toMatchObject({
    name: 'MailHttpError',
    code: SEND_UNCONFIRMED,
  });
  // Lo escrito después no cuenta: lo preparado ya no cambia.
  const despues = await api.sendEmail({ ...correo, subject: 'Otro asunto' }, intento);
  expect(despues).toMatchObject({ ok: true, id: 'op' });
  expect(llamadas).toEqual(['outbound.prepare', 'outbound.commit', 'outbound.commit']);
});

// Sin preparar por otro fallo que una fusión, el núcleo pudo dejar la intención escrita
// en su diario antes de fallar, y esa operación solo se completa con los MISMOS bytes y
// la MISMA hora de salida. Componer otra vez da otra fecha y otro Message-ID, y con la
// ventana de deshacer otra hora: el núcleo la rechazaba para siempre (`ErrConflict`) y
// ese redactor ya no podía enviar. Lo que se pida después con esa operación no cuenta:
// si cambia, el redactor usa otra (`mismoEnvio`) y suelta esta (`forgetSend`).
//
// VISTO EN ROJO (2026-12-14), sobre el API anterior: «expect(received).toEqual
// (expected)» con dos `compose` (`['Presupuesto', 'Presupuesto corregido']`) donde se
// esperaba uno.
test('sin preparar, reintentar con el mismo intento lleva los mismos bytes y la misma hora', async () => {
  let preparar = 0;
  const compuestos: string[] = [];
  const horas: unknown[] = [];
  const cuerpos: unknown[] = [];
  const { cliente: c, llamadas } = cliente((accion) => {
    if (accion === 'outbound.prepare') {
      if (++preparar === 1) throw rechazo('registro');
      return { operation: 'op', id: 'intento' };
    }
    return { Attempt: { operation: 'op' }, ReleaseAt: '2026-12-14T10:00:00Z', Queued: true };
  });
  const call = c.call.bind(c);
  (c as { call: unknown }).call = (
    accion: string,
    params: { release_at?: string },
    body?: unknown,
  ) => {
    if (accion === 'outbound.prepare') {
      horas.push(params.release_at);
      cuerpos.push(body);
    }
    return call(accion, params as never, body as never);
  };
  const compose = c.compose.bind(c);
  (c as { compose: unknown }).compose = (input: { subject: string }) => {
    compuestos.push(input.subject);
    return compose(input as never);
  };
  const api = createPrivateMailApi(c);
  const intento = { operation: 'op' };
  const conDeshacer = { ...correo, undoSeconds: 10 };
  await expect(api.sendEmail(conDeshacer, intento)).rejects.toMatchObject({
    message: 'crypto_rejected',
  });
  await new Promise((r) => setTimeout(r, 5));
  await api.sendEmail({ ...conDeshacer, subject: 'Presupuesto corregido' }, intento);
  expect(compuestos).toEqual(['Presupuesto']);
  expect(horas).toHaveLength(2);
  expect(horas[1]).toBe(horas[0]);
  expect(cuerpos[1]).toBe(cuerpos[0]);
  expect(llamadas).toEqual(['outbound.prepare', 'outbound.prepare', 'outbound.commit']);

  // Soltado (`forgetSend`), el siguiente intento con esa operación es otro: compone.
  api.forgetSend(intento);
  await api.sendEmail({ ...correo, subject: 'Otra vez' }, intento);
  expect(compuestos).toEqual(['Presupuesto', 'Otra vez']);
});

// Una fusión, en cambio, no deja ni empezar a preparar: no hay nada escrito, y lo
// compuesto se suelta. El siguiente intento compone lo que diga el redactor entonces.
//
// VISTO EN ROJO (2026-12-14), quedándose también con lo compuesto tras la fusión:
// «expect(received).toEqual(expected)» con un solo `compose` (`['Presupuesto']`) donde
// se esperaban dos.
test('una fusión al preparar suelta lo compuesto', async () => {
  let preparar = 0;
  const compuestos: string[] = [];
  const { cliente: c } = cliente((accion) => {
    if (accion === 'outbound.prepare') {
      if (++preparar === 1) throw rechazo(FUSION);
      return { operation: 'op', id: 'intento' };
    }
    return { Attempt: { operation: 'op' }, ReleaseAt: '2026-12-14T10:00:00Z', Queued: false };
  });
  const compose = c.compose.bind(c);
  (c as { compose: unknown }).compose = (input: { subject: string }) => {
    compuestos.push(input.subject);
    return compose(input as never);
  };
  const api = createPrivateMailApi(c);
  const intento = { operation: 'op' };
  await expect(api.sendEmail(correo, intento)).rejects.toMatchObject({
    message: 'crypto_rejected',
  });
  await api.sendEmail({ ...correo, subject: 'Presupuesto corregido' }, intento);
  expect(compuestos).toEqual(['Presupuesto', 'Presupuesto corregido']);
});

// Un servidor que rechaza lo preparado tal cual (el «De» que ya no vale: 403) no es «sin
// confirmar»: repetirlo no lo arregla, y el aviso «puede que ya haya salido» era falso y
// no dejaba corregir el remitente. Se dice con su estado, para el porqué, y lo preparado
// se queda para que el redactor lo cancele.
//
// VISTO EN ROJO (2026-12-14), sobre el API anterior: `[MailHttpError: Error 202
// (send_unconfirmed)]` donde se esperaba el estado 403 y el código `send_rejected`.
test('un rechazo del servidor al confirmar se dice rechazo, con su estado', async () => {
  const { cliente: c } = cliente((accion) => {
    if (accion === 'outbound.prepare') return { operation: 'op', id: 'intento' };
    throw rechazo('records.http_403');
  });
  await expect(createPrivateMailApi(c).sendEmail(correo)).rejects.toMatchObject({
    name: 'MailHttpError',
    status: 403,
    code: SEND_REJECTED,
  });
});

// Confirmar lo preparado cuando ya se canceló (desde «Programados» o desde otro
// dispositivo) devuelve el recibo cancelado sin fallar: el núcleo lo devolvió a
// Borradores. Decir «Enviado» era falso. Y si todos los destinos lo rechazaron, no
// salió: es un rechazo, que el redactor cancela antes de dejar corregirlo.
//
// VISTO EN ROJO (2026-12-14), sobre el API anterior: «expect(received).rejects…» con la
// promesa resuelta (`{ ok: true, id: 'op', … }`) donde se esperaba `send_canceled`.
test('un recibo cancelado o rechazado por todos no se dice enviado', async () => {
  const conRecibo = (recibo: unknown) =>
    cliente((accion) =>
      accion === 'outbound.prepare'
        ? { operation: 'op', id: 'intento' }
        : {
            Attempt: { operation: 'op' },
            ReleaseAt: '2026-12-14T10:00:00Z',
            Queued: false,
            Receipt: recibo,
          },
    ).cliente;
  await expect(
    createPrivateMailApi(conRecibo({ canceled: true, states: ['ready'] })).sendEmail(correo),
  ).rejects.toMatchObject({ name: 'MailHttpError', code: SEND_CANCELED });
  await expect(
    createPrivateMailApi(conRecibo({ states: ['failed', 'failed'] })).sendEmail(correo),
  ).rejects.toMatchObject({ name: 'MailHttpError', status: 422, code: SEND_REJECTED });
  // Con alguno aceptado, salió.
  expect(
    await createPrivateMailApi(conRecibo({ states: ['accepted', 'failed'] })).sendEmail(correo),
  ).toMatchObject({ ok: true });
});

// Con unos destinos que lo aceptan y otros que no, salió, pero no a todas las
// direcciones. Antes se decía «Correo enviado» sin más y nadie sabía que a parte de
// ellas no había llegado. Ahora el resultado dice cuáles rechazó el servidor de destino
// y de cuáles no consta la entrega, también al reintentar lo preparado, cuando lo
// compuesto (con sus direcciones) ya se soltó: el recibo trae un estado por dirección,
// en el orden en que se prepararon.
//
// VISTO EN ROJO (2026-12-14), sin poner `parcial` en el resultado: «expect(received)
// .toMatchObject(expected)» con `{ ok: true, id: 'op', … }` y sin `parcial`; y sacando
// las direcciones de lo compuesto en vez de guardarlas al preparar, `rechazados: []` y
// `sinConfirmar: []` en el reintento.
test('un recibo con unos destinos sí y otros no dice a cuáles no llegó', async () => {
  let confirmar = 0;
  const { cliente: base } = cliente((accion) => {
    if (accion === 'outbound.prepare') return { operation: 'op', id: 'intento' };
    if (++confirmar === 1) throw rechazo('no_listo');
    return {
      Attempt: { operation: 'op' },
      ReleaseAt: '2026-12-14T10:00:00Z',
      Queued: false,
      Receipt: { states: ['accepted', 'failed', 'uncertain'] },
    };
  });
  const c = Object.assign(base, {
    compose: async () => ({
      from: 'ana@ejemplo.eu',
      recipients: ['luis@ejemplo.eu', 'marta@ejemplo.eu', 'sol@ejemplo.eu'],
      body: new Uint8Array([1, 2, 3]),
    }),
  });
  const api = createPrivateMailApi(c);
  const intento = { operation: 'op' };
  await expect(api.sendEmail(correo, intento)).rejects.toMatchObject({ code: SEND_UNCONFIRMED });
  expect(await api.sendEmail(correo, intento)).toMatchObject({
    ok: true,
    parcial: {
      rechazados: ['marta@ejemplo.eu'],
      sinConfirmar: ['sol@ejemplo.eu'],
      algunaSalio: true,
    },
  });
});

// Ninguna aceptada y alguna sin confirmar: no consta que haya salido a nadie. No es un
// rechazo (puede que llegue), pero tampoco se puede decir «enviado».
//
// VISTO EN ROJO (2026-12-14), contando como salida también la `uncertain`:
// «expect(received).toEqual(expected)» con `algunaSalio: true` donde se esperaba `false`.
test('sin ninguna dirección aceptada no consta como enviado', () => {
  expect(entregaParcial(['a@x.eu', 'b@x.eu'], ['failed', 'uncertain'])).toEqual({
    rechazados: ['a@x.eu'],
    sinConfirmar: ['b@x.eu'],
    algunaSalio: false,
  });
  // Sin un estado por dirección no se nombra ninguna: mejor que nombrar la que no es.
  expect(entregaParcial(['a@x.eu'], ['accepted', 'failed'])).toEqual({
    rechazados: [],
    sinConfirmar: [],
    algunaSalio: true,
  });
});

// Cancelado mientras tanto, el núcleo dice a qué borrador volvió el mensaje entero
// (`draft`, su `OutboundMessageID`): el redactor lo adopta como suyo en vez de dejar dos
// copias de lo mismo en Borradores.
//
// VISTO EN ROJO (2026-12-14), con el `MailHttpError(409, SEND_CANCELED)` de antes:
// «expect(received).toMatchObject(expected)» con `[MailHttpError: Error 409
// (send_canceled)]`, sin `draftId`.
test('un envío cancelado mientras tanto dice a qué borrador volvió', async () => {
  const { cliente: c } = cliente((accion) =>
    accion === 'outbound.prepare'
      ? { operation: 'op', id: 'intento' }
      : {
          Attempt: { operation: 'op' },
          ReleaseAt: '2026-12-14T10:00:00Z',
          Queued: false,
          Receipt: { canceled: true, states: ['canceled'] },
          draft: 'outgoing_op',
        },
  );
  await expect(createPrivateMailApi(c).sendEmail(correo)).rejects.toMatchObject({
    code: SEND_CANCELED,
    draftId: 'outgoing_op',
  });
});

// Cancelar dice con motivos fijos del núcleo si ya salió (`demasiado_tarde`) o si nunca
// llegó a prepararse (`no_encontrado`): el redactor decide con eso si puede enviar una
// versión corregida sin que salgan las dos.
//
// VISTO EN ROJO (2026-12-14), mirando `envio_empezado` en vez de `demasiado_tarde`:
// «expect(received).toBe(expected)», `false` donde se esperaba `true`.
test('cancelar distingue lo que ya salió de lo que nunca se preparó', () => {
  expect(envioYaSalido(rechazo('mail.demasiado_tarde'))).toBe(true);
  expect(envioYaSalido(rechazo('mail.no_encontrado'))).toBe(false);
  expect(envioNoPedido(rechazo('no_encontrado'))).toBe(true);
  expect(envioNoPedido(new Error('crypto_rejected'))).toBe(false);
});

// Tras entregar, un destino en «ready» es un fallo temporal del servidor de destino
// (buzón lleno, MX caído) que aún no ha llegado, y uno en «sending» lo está entregando
// otro: ninguno consta como entregado. Antes contaban como salidos, y un envío que volvía
// con `["accepted", "ready"]` se decía «Correo enviado» en verde; con `["failed",
// "ready"]`, el aviso nombraba solo la rechazada y daba a entender que la otra lo
// recibió. Lo que espera su hora (`Queued`, la ventana de deshacer o programado) aún no
// se ha intentado: todo en «ready» y no es ningún fallo.
//
// VISTO EN ROJO (2026-12-14), contando «ready» y «sending» como salidos: «expect(received)
// .toEqual(expected)» con `undefined` donde se esperaba `sinConfirmar: ['b@x.eu']`.
test('un destino en «ready» o «sending» no consta como entregado', async () => {
  expect(entregaParcial(['a@x.eu', 'b@x.eu'], ['accepted', 'ready'])).toEqual({
    rechazados: [],
    sinConfirmar: ['b@x.eu'],
    algunaSalio: true,
  });
  expect(entregaParcial(['a@x.eu', 'b@x.eu'], ['failed', 'ready'])).toEqual({
    rechazados: ['a@x.eu'],
    sinConfirmar: ['b@x.eu'],
    algunaSalio: false,
  });
  expect(entregaParcial(['a@x.eu', 'b@x.eu'], ['accepted', 'sending'])).toEqual({
    rechazados: [],
    sinConfirmar: ['b@x.eu'],
    algunaSalio: true,
  });
  expect(entregaParcial(['a@x.eu', 'b@x.eu'], ['accepted', 'accepted'])).toBeUndefined();

  const recibo = (Queued: boolean) =>
    cliente((accion) =>
      accion === 'outbound.prepare'
        ? { operation: 'op', id: 'intento' }
        : {
            Attempt: { operation: 'op' },
            ReleaseAt: '2026-12-14T10:00:30Z',
            Queued,
            Receipt: { states: ['ready'] },
          },
    ).cliente;
  const enVentana = await createPrivateMailApi(recibo(true)).sendEmail(correo);
  expect(enVentana).toMatchObject({ ok: true, status: 'queued' });
  expect('parcial' in enVentana).toBe(false);
  expect(await createPrivateMailApi(recibo(false)).sendEmail(correo)).toMatchObject({
    ok: true,
    parcial: { rechazados: [], sinConfirmar: ['luis@ejemplo.eu'], algunaSalio: false },
  });
});
