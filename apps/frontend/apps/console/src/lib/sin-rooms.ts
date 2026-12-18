/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * LO QUE LA CONSOLA DICE CUANDO ROOMS NO CONFIRMA (decisión D1 del dueño,
 * 2026-12-07; ADR 0091).
 *
 * Suspender o eliminar una organización sigue esperando a que Rooms confirme que
 * sus miembros han perdido el acceso. Si no contesta, Sytue ID no cambia nada y
 * responde 503 `matrix_revocation_unconfirmed`, venga de la consola de plataforma
 * (directo o por aprobación) o de los ajustes de la propia organización. La consola
 * decía «No se pudo completar la operación» o «Reintenta en unos segundos», que manda
 * a repetir enseguida algo que falla igual mientras Rooms no vuelva, o enseñaba el
 * mensaje en inglés del servidor.
 *
 * Lo mismo pasa con una persona: bloquearla o darla de baja desde la plataforma,
 * y suspenderla o quitarla desde la consola de la organización, esperan a Rooms y
 * con Rooms caído contestan el mismo 503.
 *
 * Vive aparte de `platform.ts` por lo mismo que `fusion.ts`: esa arrastra el wiring
 * del BFF, y esto lo usan las islas del navegador.
 */
import type { ConsoleMessageKey, T } from '../i18n/index.js';

/** El código con el que Sytue ID dice que Rooms no lo confirmó (rooms_access.go). */
export const SIN_ROOMS = 'matrix_revocation_unconfirmed';

/** Lo que de un cuerpo de error de Sytue ID se lee aquí. */
export interface CuerpoSinRooms {
  code?: string | undefined;
  /**
   * Solo en la respuesta de aprobar: qué ha sido de la solicitud. `pending` si
   * volvió a pendiente (se aprueba otra vez) y `closed` si no se pudo reabrir (se
   * pide de nuevo). Lo mismo, pero en inglés, dice el mensaje.
   */
  params?: { approval?: string | undefined } | undefined;
}

/**
 * A quién se le retiraba el acceso a Rooms: a todas las personas de una
 * organización (suspenderla o eliminarla), a una persona en toda la suite
 * (suspenderla, bloquearla o darla de baja) o a una persona en una organización
 * (quitarla de ella). La frase dice de quién se habla y qué sigue igual.
 */
export type QuienSinRooms = 'organizacion' | 'persona' | 'membresia';

const SIN_CONFIRMAR: Record<QuienSinRooms, ConsoleMessageKey> = {
  organizacion: 'org.roomsUnconfirmed',
  persona: 'platform.members.error.roomsUnconfirmed',
  membresia: 'users.toast.removeRoomsUnconfirmed',
};

/**
 * El motivo, en el idioma de quien mira, de un cambio que no se ha hecho porque
 * Rooms no lo confirmó; `undefined` si el código es otro, para que quien llama diga
 * lo de siempre.
 *
 * Sin `params.approval` es la vía directa (un solo admin global, los ajustes de la
 * propia organización o la ficha de una persona): no se ha cambiado nada y basta
 * repetirlo cuando Rooms vuelva.
 */
export function motivoSinRooms(
  cuerpo: CuerpoSinRooms,
  t: T,
  quien: QuienSinRooms = 'organizacion',
): string | undefined {
  if (cuerpo.code !== SIN_ROOMS) return undefined;
  switch (cuerpo.params?.approval) {
    case 'pending':
      return t('platform.approval.roomsPending');
    case 'closed':
      return t('platform.approval.roomsClosed');
  }
  return t(SIN_CONFIRMAR[quien]);
}
