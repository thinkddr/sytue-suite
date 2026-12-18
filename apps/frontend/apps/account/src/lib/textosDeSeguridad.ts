/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Qué texto dice cada negativa de Sytue ID en cada petición de la tarjeta de seguridad
 * y de su asistente (D25), sacado de sus handlers (services/id/internal/http/
 * me_security.go y me_passkeys.go).
 *
 * Antes Sytue ID contestaba con los genéricos de httpx, y el mismo `conflict` era «ya
 * está activa» al empezar, «no está activa» al apagar y «es tu único factor» al quitar
 * una passkey: la web adivinaba por la petición. Ahora cada negativa tiene su código, y
 * `codigosDeSytueId.test.ts` lee los .go y para el build si el servicio manda uno que
 * aquí no tiene texto, o si aquí se traduce uno que ya no manda.
 *
 * Siguen siendo un mapa por petición, y no uno para todas: así cada petición solo dice
 * lo que puede contestar, y la contraseña que no vale al cambiarla no se confunde con
 * la prueba que no vale al apagar los dos pasos.
 *
 * `unauthorized` no tiene texto propio: es lo que contesta Sytue ID a un token que ya
 * no vale, y el BFF dice `unauthenticated` sin sesión. Eso no es «no se ha podido» ni
 * «la contraseña no es correcta»: es volver a entrar (`sesionCaida` de @sytue/auth).
 */
import type { TextosDelServicio } from './motivo.js';

/** POST /api/v1/me/password. */
export const AL_CAMBIAR_CONTRASENA: TextosDelServicio = {
  wrong_password: 'recovery.wrong_password',
  password_complexity: 'security.password.not_valid',
  password_weak: 'security.password.not_valid',
};

/**
 * POST /api/v1/me/mfa/totp/disable: la prueba que no vale, no hay TOTP que apagar, o
 * apagarlo dejaría sin segundo paso a quien su organización se lo exige.
 */
export const AL_APAGAR: TextosDelServicio = {
  mfa_not_verified: 'security.mfa.not_verified',
  totp_not_on: 'security.mfa.not_on',
  mfa_required_by_org: 'security.mfa.required_by_org',
};

/**
 * DELETE /api/v1/me/passkeys/{id}: sin contraseña ni SSO, la última es la única forma de
 * entrar; y la última sin aplicación no se quita si la organización exige el segundo paso.
 */
export const AL_QUITAR_PASSKEY: TextosDelServicio = {
  passkey_only_way_in: 'security.passkeys.only_way_in',
  mfa_required_by_org: 'security.mfa.required_by_org',
};

/** POST /api/v1/me/mfa/recovery-codes: sin TOTP no hay códigos que rehacer. */
export const AL_PEDIR_CODIGOS: TextosDelServicio = { totp_not_on: 'security.mfa.not_on' };

/** POST /api/v1/me/mfa/totp/enroll. */
export const AL_EMPEZAR: TextosDelServicio = { totp_already_on: 'security.mfa.already_on' };

/** POST /api/v1/me/mfa/totp/confirm. */
export const AL_CONFIRMAR: TextosDelServicio = {
  totp_code_wrong: 'security.mfa.code_wrong',
  totp_no_setup: 'security.mfa.no_setup',
};

/**
 * Los códigos que la web dice con el genérico a propósito, y por qué. La guarda los
 * compara por igualdad: uno que deje de mandarse, o que pase a tener texto, se borra.
 */
export const CON_EL_GENERICO: Readonly<Record<string, string>> = {
  passkey_name_invalid:
    'el campo de renombrar ya no deja guardar un nombre vacío ni de más de 60 caracteres',
};
