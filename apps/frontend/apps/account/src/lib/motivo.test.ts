/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El motivo de una negativa de Sytue ID, en el idioma de la interfaz (D25).
 *
 * El `message` de httpx va SIEMPRE en inglés (`Content-Language: en`): es el respaldo
 * de quien no traduce, y quien traduce lo hace por `code`. «Mi cuenta» está en 26
 * idiomas, así que el motivo sale del catálogo por código, y si el código no tiene
 * texto, el genérico. Nunca el `message`.
 *
 * VISTO EN ROJO (2026-12-07): con el lector que enseñaba `message`, la negativa en
 * español decía «App verification is already on; turn it off before setting it up
 * again.», el 500 «Internal server error.» y el 429 «Too many requests.». Y buscando el
 * código en el mapa sin `Object.hasOwn`, el código `toString` devolvía
 * «[Function: toString]» en vez del genérico.
 */
import { describe, expect, test } from 'bun:test';
import { LOCALES } from '@sytue/i18n';
import { useT as traductor } from '../i18n/index.js';
import { en } from '../i18n/messages/en.js';
import { es } from '../i18n/messages/es.js';
import { motivoDelServicio, type TextosDelServicio } from './motivo.js';

const t = traductor('es');

/** Una negativa con el sobre de httpx.Fail, como la reenvía el BFF. */
const negativa = (status: number, code: string, message: string): Response =>
  Response.json({ error: { code, message, params: {} }, request_id: 'r-1' }, { status });

describe('el motivo de Sytue ID', () => {
  const enroll: TextosDelServicio = { totp_already_on: 'security.mfa.already_on' };

  test('se traduce por código, con el texto de ESA petición', async () => {
    const res = negativa(
      409,
      'totp_already_on',
      'App verification is already on; turn it off before setting it up again.',
    );
    expect(await motivoDelServicio(res, t, enroll)).toBe(es['security.mfa.already_on']);
  });

  test('el mismo código en otra petición dice lo suyo', async () => {
    const res = negativa(409, 'conflict', 'App verification is not on.');
    expect(await motivoDelServicio(res, t, { conflict: 'security.mfa.not_on' })).toBe(
      es['security.mfa.not_on'],
    );
  });

  test('demasiados intentos se dice en cualquier petición', async () => {
    const res = negativa(429, 'too_many_requests', 'Too many requests.');
    expect(await motivoDelServicio(res, t, enroll)).toBe(es['security.too_many']);
  });

  test('un código sin texto, un 5xx, otra forma o nada: el genérico, nunca el inglés', async () => {
    for (const res of [
      negativa(500, 'internal', 'Internal server error.'),
      negativa(503, 'unavailable', 'Service unavailable.'),
      negativa(403, 'forbidden', 'This token does not belong to a person.'),
      // Un código que coincide con algo del prototipo no es un texto del catálogo.
      negativa(400, 'toString', 'Odd.'),
      negativa(400, '__proto__', 'Odd.'),
      // La raíz con `message` también: es el respaldo en inglés.
      Response.json({ code: 'nuevo', message: 'Something new in English.' }, { status: 400 }),
      new Response('<html>Bad gateway</html>', { status: 502 }),
      new Response(null, { status: 401 }),
      null,
    ]) {
      expect(await motivoDelServicio(res, t, enroll)).toBe(es['security.failed']);
    }
  });

  test('los textos nuevos están en los 26 idiomas', () => {
    const nuevos = [
      'security.too_many',
      'security.password.not_valid',
      'security.mfa.not_verified',
      'security.mfa.already_on',
      'security.mfa.code_wrong',
      'security.mfa.no_setup',
      'security.mfa.not_on',
      'security.passkeys.only_way_in',
      'security.passkeys.remove_last_confirm',
      'security.mfa.passkeys_off_hint',
      'security.mfa.disable_app_title',
      'security.mfa.disable_warning_passkeys',
      'security.session_expired',
    ] as const;
    for (const locale of LOCALES) {
      const tl = traductor(locale);
      for (const clave of nuevos) {
        const texto = tl(clave);
        expect({ locale, clave, falta: texto === clave || texto === '' }).toEqual({
          locale,
          clave,
          falta: false,
        });
        if (locale !== 'en')
          expect({ locale, clave, enIngles: texto === en[clave] }).toEqual({
            locale,
            clave,
            enIngles: false,
          });
      }
    }
  });
});
