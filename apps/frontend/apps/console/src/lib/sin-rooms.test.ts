/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que la consola dice cuando suspender, eliminar o fusionar no se hace porque
 * Rooms no lo confirmó (D1). Lo que se vigila es que diga la causa y lo que de
 * verdad ha pasado —no cambió nada; si era una solicitud, si sigue pendiente; si
 * era una fusión, dónde se ha quedado— y no «No se pudo» o «inténtalo en unos
 * segundos», que mandan a repetir algo que falla igual mientras Rooms no vuelva.
 *
 * Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { expect, test } from 'bun:test';
import { estadoDeAprobacion, motivoDeAprobacion, motivoDeFusionParada } from './fusion.js';
import { SIN_ROOMS, motivoSinRooms } from './sin-rooms.js';

const { useT: traductor } = await import('../i18n/index.js');
const t = traductor('es');

// Sin texto propio, el panel caía al mensaje en inglés de Sytue ID.
//
// VISTO EN ROJO (2026-12-13): sin el caso de SIN_ROOMS en motivoDeAprobacion daba
// `undefined`; y con `closed` leído como `pending`, la solicitud cerrada decía
// «La solicitud sigue pendiente: apruébala otra vez cuando Rooms responda».
test('aprobar con Rooms caído dice si la solicitud sigue pendiente o hay que pedirla', () => {
  const pendiente = motivoDeAprobacion({ code: SIN_ROOMS, params: { approval: 'pending' } }, t);
  expect(pendiente).toBe(t('platform.approval.roomsPending'));
  expect(pendiente).toContain('Rooms');
  expect(pendiente).toContain('sigue pendiente');

  const cerrada = motivoDeAprobacion({ code: SIN_ROOMS, params: { approval: 'closed' } }, t);
  expect(cerrada).toBe(t('platform.approval.roomsClosed'));
  expect(cerrada).not.toContain('sigue pendiente');
  expect(cerrada).toContain('pídela de nuevo');
});

// Sin texto propio, el aviso era solo «No se pudo completar la operación».
//
// VISTO EN ROJO (2026-12-13): con motivoSinRooms devolviendo siempre `undefined`,
// el motivo de la vía directa salía `undefined`.
test('suspender sin aprobación con Rooms caído dice que no cambió nada', () => {
  const directo = motivoSinRooms({ code: SIN_ROOMS }, t);
  expect(directo).toBe(t('org.roomsUnconfirmed'));
  expect(directo).toContain('no se ha cambiado nada');
  expect(directo).not.toContain('solicitud');
  // Otro código no es cosa de Rooms: quien llama dice lo de siempre.
  expect(motivoSinRooms({ code: 'forbidden' }, t)).toBeUndefined();
  expect(motivoSinRooms({}, t)).toBeUndefined();
});

// El texto guardado está en castellano técnico sea cual sea el idioma de quien
// mira, y no dice que reanudar no sirve hasta que Rooms vuelva.
//
// VISTO EN ROJO (2026-12-13): con motivoDeFusionParada devolviendo `m.error`, salía
// el texto guardado, «store: MergeIdentity: rooms no confirmó…».
test('una fusión parada por Rooms dice dónde se ha quedado y cuándo reanudarla', () => {
  const guardado =
    'store: MergeIdentity: rooms no confirmó la revocación de Matrix: sin respuesta\nla fusión ya ha movido datos y queda detenida';
  const motivo = motivoDeFusionParada({ error: guardado, error_code: SIN_ROOMS }, t);
  expect(motivo).toBe(t('platform.merge.roomsUnconfirmed'));
  expect(motivo).toContain('siguen en el origen');
  expect(motivo).toContain('reanúdala cuando Rooms responda');
  // Sin código conocido (o de un Sytue ID anterior), el texto guardado tal cual.
  expect(motivoDeFusionParada({ error: guardado }, t)).toBe(guardado);
  expect(motivoDeFusionParada({ error: 'merge: verify', error_code: 'otro' }, t)).toBe(
    'merge: verify',
  );
});

// VISTO EN ROJO (2026-12-13): devolviendo `effective_status` sin más, la aprobada
// con `result` «error: …» salía `executed` (la etiqueta «Hecha»).
test('una solicitud aprobada que no se llegó a hacer no sale como «Hecha»', () => {
  const fallida = { effective_status: 'executed' as const, result: 'error: rooms no confirmó' };
  expect(estadoDeAprobacion(fallida)).toBe('failed');
  expect(estadoDeAprobacion({ effective_status: 'executed', result: 'merge:m-1' })).toBe(
    'executed',
  );
  expect(estadoDeAprobacion({ effective_status: 'executed' })).toBe('executed');
  expect(estadoDeAprobacion({ effective_status: 'pending' })).toBe('pending');
  expect(t('platform.approval.state.failed')).not.toBe(t('platform.approval.state.executed'));
});

// Bloquear o dar de baja a una persona desde la plataforma también espera a Rooms.
// Sin texto propio, el aviso era el mensaje en inglés de Sytue ID.
//
// VISTO EN ROJO (2026-12-13): sin el caso de SIN_ROOMS en motivoDelRechazo salía el
// mensaje en inglés, «Rooms did not confirm that this person's access…».
test('bloquear a una persona con Rooms caído lo dice en el idioma de quien mira', async () => {
  if (typeof document === 'undefined') GlobalRegistrator.register();
  const { motivoDelRechazo } = await import('../components/PlatformMiembros.js');
  const respuesta = new Response(
    JSON.stringify({
      error: 'upstream',
      code: SIN_ROOMS,
      message:
        "Rooms did not confirm that this person's access to Rooms was withdrawn, so nothing was changed. Try again when Rooms is back.",
    }),
    { status: 503, headers: { 'content-type': 'application/json' } },
  );
  const motivo = await motivoDelRechazo(respuesta, t);
  expect(motivo).toBe(t('platform.members.error.roomsUnconfirmed'));
  expect(motivo).toContain('no se ha cambiado nada');
});

// En la consola de la organización, suspender a una persona o quitarla de la
// organización también espera a Rooms. El aviso decía «Reintenta en unos segundos»,
// y el de la organización entera («las personas de esta organización») no es el que
// toca: aquí se habla de una persona, y al quitarla, de su paso por esta organización.
//
// VISTO EN ROJO (2026-12-13): sin el tercer argumento de motivoSinRooms, las dos
// salían con el texto de la organización, «Rooms no confirmó que las personas de
// esta organización perdieran el acceso…».
test('suspender o quitar a una persona con Rooms caído habla de esa persona', () => {
  const suspender = motivoSinRooms({ code: SIN_ROOMS }, t, 'persona');
  expect(suspender).toBe(t('platform.members.error.roomsUnconfirmed'));
  expect(suspender).toContain('esta persona');
  expect(suspender).toContain('no se ha cambiado nada');

  const quitar = motivoSinRooms({ code: SIN_ROOMS }, t, 'membresia');
  expect(quitar).toBe(t('users.toast.removeRoomsUnconfirmed'));
  expect(quitar).toContain('esta persona');
  expect(quitar).toContain('sigue en ella');

  expect(motivoSinRooms({ code: 'last_admin' }, t, 'membresia')).toBeUndefined();
});

// Una fusión parada porque Rooms no confirmó el cierre de las llamadas (con las de
// documentos encendidas) enseñaba el texto guardado, en inglés y técnico.
//
// VISTO EN ROJO (2026-12-13): sin el caso de LLAMADAS_SIN_CONFIRMAR en
// motivoDeFusionParada salía «callaccess: synchronous document call revocation is
// unavailable…».
test('una fusión parada por las llamadas de Rooms dice dónde se ha quedado', () => {
  const guardado =
    'callaccess: synchronous document call revocation is unavailable\nla fusión ya ha movido datos y queda detenida';
  const motivo = motivoDeFusionParada(
    { error: guardado, error_code: 'call_revocation_unconfirmed' },
    t,
  );
  expect(motivo).toBe(t('platform.merge.callsUnconfirmed'));
  expect(motivo).toContain('llamadas');
  expect(motivo).toContain('siguen en ella');
  expect(motivo).toContain('Reanúdala cuando Rooms responda');
});
