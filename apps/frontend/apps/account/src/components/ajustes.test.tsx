/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El buscador del índice: se encuentra un ajuste por su nombre o por sus siglas, y lleva el
 * foco a él. Y que cada `id` que nombra `lib/ajustes.ts` está en la página de verdad.
 */
import { beforeEach, describe, expect, test } from 'bun:test';
import { act } from 'preact/test-utils';
import type { SytueUser } from '@sytue/auth';
import { buscarAjustes } from '@sytue/ui';
import { useT as traductor } from '../i18n/index.js';
import { en } from '../i18n/messages/en.js';
import { banco, esperar, hace, montar, texto, type Respuesta } from '../../test/pruebas.js';

const b = banco();
const { AccountApp, indiceDeCuenta } = await import('./AccountApp.js');
const t = traductor('en');
const ok = (cuerpo: unknown): Respuesta => ({ estado: 200, cuerpo });

const USUARIO: SytueUser = {
  id: 'u1',
  email: 'ana@example.eu',
  emailVerified: true,
  name: 'Ana',
  preferredUsername: 'ana',
  roles: [],
  groups: [],
  tenant: 'acme',
};

beforeEach(async () => {
  // Una cuenta con de todo, para que salgan todos los controles.
  Object.assign(b.respuestas, {
    'GET /auth/token': ok({ accessToken: 'tk', expiresAt: Date.now() + 3_600_000 }),
    'POST /auth/token': ok({ accessToken: 'tk', expiresAt: Date.now() + 3_600_000 }),
    'GET /api/me': ok({
      id: 'u1',
      username: 'ana',
      mfa_enabled: true,
      totp_enabled: true,
      has_password: true,
      recovery_codes_left: 8,
    }),
    'GET /api/passkeys': ok({ credentials: [] }),
    'GET /api/activity': ok({ days: 90, events: [{ id: 1, kind: 'signin', at: hace(1) }] }),
  });
  await montar(
    <AccountApp
      user={USUARIO}
      hubBaseUrl="https://hub.sytue.test"
      idBaseUrl="https://id.sytue.test"
      locale="en"
      nombreInicial="Ana"
      email="ana@example.eu"
    />,
  );
  await esperar(() => document.getElementById('actividad-exportar') !== null);
  await esperar(() => document.getElementById('codigos-que-quedan') !== null);
});

const caja = (): HTMLInputElement => document.querySelector('main nav input')!;
async function buscar(v: string): Promise<string[]> {
  await act(async () => {
    caja().value = v;
    caja().dispatchEvent(new Event('input', { bubbles: true }));
  });
  return [...document.querySelectorAll('main nav a')].map((a) => a.textContent ?? '');
}

describe('buscar un ajuste', () => {
  test('cada `id` existe y está dentro de su sección', () => {
    let vistos = 0;
    for (const { id, ajustes = [] } of indiceDeCuenta(t, false))
      for (const a of ajustes) {
        if (!a.id) continue;
        vistos++;
        const control = document.getElementById(a.id);
        expect(control, `${id} → ${a.id}`).not.toBeNull();
        expect(control!.closest(`#${id}`), `${id} → ${a.id}`).not.toBeNull();
      }
    expect(vistos).toBeGreaterThan(15);
  });

  test('por sus siglas, y lleva el foco al control', async () => {
    const enlaces = await buscar('totp');
    expect(enlaces.join()).toContain(en['security.mfa.title']);
    const enlace = [...document.querySelectorAll<HTMLAnchorElement>('main nav a')].find((a) =>
      a.textContent?.includes(en['security.mfa.title']),
    )!;
    await act(async () => enlace.click());
    await esperar(() => document.activeElement?.id === 'dos-pasos');
  });

  test('sin coincidencias lo dice', async () => {
    await buscar('zzzz');
    expect(texto()).toContain(en['search.empty']);
  });

  test('en español se encuentra sin tildes', () => {
    const indice = indiceDeCuenta(traductor('es'), false);
    expect(buscarAjustes(indice, 'contrasena de aplicacion').length).toBeGreaterThan(0);
    expect(buscarAjustes(indice, 'imap')[0]!.id).toBe('contrasenas-app');
  });
});
