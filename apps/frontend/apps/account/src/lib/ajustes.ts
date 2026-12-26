/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que encuentra el buscador del índice de Mi cuenta: los ajustes de cada sección, con
 * el rótulo que tienen en la página, el `id` a donde llevar el foco y las siglas con las
 * que se buscan («2FA», «IMAP»). Las siglas no se traducen; las palabras de cada idioma ya
 * están en los rótulos.
 *
 * Que cada `id` exista en la página lo comprueba `ajustes.test.tsx`: un ajuste que se
 * renombra dejaría el buscador llevando a ningún sitio.
 */
import type { SettingsAjuste } from '@sytue/ui';
import type { AccountMessageKey, T } from '../i18n/index.js';

type Fila = readonly [AccountMessageKey, id?: string | undefined, palabras?: readonly string[]];

const AJUSTES: Readonly<Record<string, readonly Fila[]>> = {
  perfil: [
    ['profile.avatarChange', undefined, ['avatar', 'photo', 'foto']],
    ['profile.name', 'perfil-name'],
    ['profile.job_title', 'perfil-title'],
    ['profile.department', 'perfil-department'],
    ['profile.location', 'perfil-location'],
    ['profile.locale', 'perfil-locale', ['language']],
    ['profile.email', 'perfil-email', ['email', 'e-mail']],
    ['profile.username', 'perfil-username', ['@']],
    ['card.title', 'perfil-tarjeta', ['vCard', 'vcf']],
    ['profile.apple', 'perfil-apple', ['iPhone', 'iPad', 'Mac', 'iOS', 'mobileconfig']],
  ],
  seguridad: [
    ['security.password.title', 'pwd-actual', ['password']],
    ['security.mfa.title', 'dos-pasos', ['2FA', 'MFA', 'TOTP', 'OTP', 'authenticator']],
    ['security.codes.title', 'codigos-que-quedan', ['backup codes', 'recovery codes']],
    ['security.passkeys.title', 'claves-de-acceso', ['passkey', 'WebAuthn', 'FIDO2', 'YubiKey']],
  ],
  recuperacion: [
    ['recovery.username.new', 'rec-usuario-nuevo', ['username', '@']],
    ['recovery.phone', 'rec-movil-nuevo', ['SMS', 'phone']],
    ['recovery.email', 'rec-nuevo', ['email', 'e-mail']],
  ],
  sesiones: [['sessions.close_rest'], ['sessions.close_others', undefined, ['logout']]],
  dispositivos: [['devices.trusted']],
  actividad: [
    ['activity.export', 'actividad-exportar', ['CSV', 'Excel']],
    ['notme.open', 'actividad-no-he-sido-yo', ['hacked', 'phishing']],
  ],
  'contrasenas-app': [
    ['app_passwords.create', 'ap-etiqueta', ['IMAP', 'SMTP', 'Outlook', 'Thunderbird']],
    ['connect.title', 'ap-etiqueta', ['IMAP', 'SMTP', 'CalDAV', 'CardDAV', 'DAV']],
  ],
};

export function ajustesDe(t: T, seccion: string): SettingsAjuste[] {
  return (AJUSTES[seccion] ?? []).map(([clave, id, palabras]) => ({
    rotulo: t(clave),
    ...(id ? { id } : {}),
    ...(palabras ? { palabras } : {}),
  }));
}
