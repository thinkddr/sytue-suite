/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «No he sido yo»: el orden de los pasos (la contraseña, la última), que nada se hace sin
 * marcarlo y confirmarlo, y que se puede salir a otra sección y volver por donde se iba.
 * Y lo nuevo de la actividad de donde sale: el filtro, la IP no vista antes y el CSV.
 */
import { beforeEach, describe, expect, test } from 'bun:test';
import { act } from 'preact/test-utils';
import { useT as traductor } from '../i18n/index.js';
import { en } from '../i18n/messages/en.js';
import {
  banco,
  boton,
  dialogo,
  escribir,
  esperar,
  hace,
  montar,
  pulsar,
  texto,
  type Respuesta,
} from '../../test/pruebas.js';

const b = banco();
const { ActividadCard } = await import('./ActividadCard.js');
const t = traductor('en');
const ok = (cuerpo: unknown): Respuesta => ({ estado: 200, cuerpo });

let equipos: { id: string }[] = [];
let claves: { id: string }[] = [];
let yo: Record<string, unknown> = {};
const SUCESOS = [
  { id: 5, kind: 'signin', at: hace(0.1), ip: '203.0.113.9' },
  { id: 4, kind: 'password_changed', at: hace(1), ip: '198.51.100.2' },
  { id: 3, kind: 'signin', at: hace(2), ip: '198.51.100.2' },
  { id: 2, kind: 'mfa_enabled', at: hace(3), ip: '198.51.100.2' },
  { id: 1, kind: 'signin', at: hace(4), ip: '198.51.100.2' },
];
beforeEach(() => {
  equipos = ['d1', 'd2'].map((id) => ({
    id,
    name: `PC ${id}`,
    user_agent: id === 'd1' ? navigator.userAgent : 'otro',
    trusted: true,
    last_seen: hace(1),
    last_ip: '10.0.0.1',
  }));
  claves = [{ id: 'p1', label: 'Old phone', last_used_at: null } as { id: string }];
  yo = { id: 'u', email: 'ana@example.eu', mfa_enabled: true, totp_enabled: true };
  Object.assign(b.respuestas, {
    'GET /api/activity': ok({ days: 90, events: SUCESOS }),
    'GET /api/me': () => ok(yo),
    'GET /api/passkeys': ok({ credentials: [{ id: 'k', name: 'YubiKey' }] }),
    'GET /api/devices': () => ok({ devices: equipos }),
    'GET /api/app-passwords': () => ok({ app_passwords: claves }),
    'GET /api/sessions': ok({
      sessions: ['s1', 's2'].map((id) => ({ id, device: `Device ${id}`, ip: '10.0.0.1', user_agent: id, auth_time: hace(0.1), expires_at: '' })), // prettier-ignore
    }),
  });
});
async function abrir(): Promise<void> {
  await montar(<ActividadCard t={t} locale="en" />);
  await esperar(() => boton(en['notme.open']) !== undefined);
}
async function asistente(): Promise<HTMLElement> {
  await abrir();
  await pulsar(en['notme.open']);
  await esperar(() => texto(dialogo()).includes('Device s2'));
  return dialogo()!;
}
const paso = (): string => dialogo()!.querySelector('h2[tabindex="-1"]')?.textContent ?? '';
const seguir = (): Promise<void> => pulsar('Continue', dialogo()!);
const casillas = (): HTMLInputElement[] => [
  ...dialogo()!.querySelectorAll<HTMLInputElement>('input[type=checkbox]'),
];

describe('asistente', () => {
  test('la contraseña es el último paso, y al cambiarla solo queda volver a entrar', async () => {
    // Sin `id` no se pide el sobre del desbloqueo al puente, que aquí no contesta.
    delete yo.id;
    await asistente();
    const pasos: string[] = [];
    for (let i = 0; i < 5; i++) {
      pasos.push(paso());
      // El foco va al título del paso nuevo: quien usa el teclado no se queda en el botón.
      if (i > 0) expect(document.activeElement?.textContent).toBe(paso());
      if (i < 4) await seguir();
    }
    expect(pasos).toEqual([
      en['sessions.title'],
      en['devices.title'],
      en['app_passwords.title'],
      en['security.mfa.title'],
      en['security.password.title'],
    ]);
    // Nada se ha hecho por recorrerlo.
    expect(b.pedidas.filter((p) => !p.clave.startsWith('GET'))).toEqual([]);
    expect(texto(dialogo())).toContain(en['notme.password']);

    b.respuestas['POST /api/password'] = ok({ sessions_revoked: 2 });
    await escribir('no-he-sido-yo-actual', 'vieja');
    await escribir('no-he-sido-yo-nueva', 'nueva-larga-1');
    await pulsar(en['security.password.submit'], dialogo()!);
    await esperar(() => texto(dialogo()).includes(en['security.password.done']));
    expect(boton(en['security.password.signin_again'], dialogo()!)).toBeDefined();
    // Ya no hay vuelta atrás que ofrecer: la sesión ha terminado.
    expect(boton('Back', dialogo()!)).toBeUndefined();
  });

  test('ningún dispositivo viene marcado; se quita el elegido, tras confirmarlo', async () => {
    b.respuestas['DELETE /api/devices/d2'] = () => {
      equipos = equipos.filter((e) => e.id !== 'd2');
      return { estado: 204 };
    };
    await asistente();
    await seguir();
    await esperar(() => casillas().length === 2);
    expect(casillas().some((c) => c.checked)).toBe(false);
    const quitar = (): HTMLButtonElement => boton(en['notme.remove']) as HTMLButtonElement;
    expect(quitar().disabled).toBe(true);
    // El de este navegador se señala.
    expect(texto(dialogo())).toContain(en['sessions.maybe_this']);
    await act(async () => casillas()[1]!.click());
    expect(quitar().disabled).toBe(false);
    await pulsar(en['notme.remove']);
    await esperar(() => document.querySelectorAll('[role="dialog"]').length === 2);
    expect(texto(dialogo())).toContain('PC d2');
    expect(texto(dialogo())).not.toContain('PC d1');
    expect(b.pedidas.some((p) => p.clave.startsWith('DELETE'))).toBe(false);
    await pulsar(en['notme.remove'], dialogo()!);
    await esperar(() => texto().includes(en['cleanup.done'].replace('{done}', '1')));
    expect(equipos.map((e) => e.id)).toEqual(['d1']);
  });

  test('quitar la última dice que está hecho aunque la lista quede vacía', async () => {
    b.respuestas['DELETE /api/app-passwords/p1'] = () => {
      claves = [];
      return { estado: 204 };
    };
    await asistente();
    await seguir();
    await seguir();
    await esperar(() => casillas().length === 1);
    await act(async () => casillas()[0]!.click());
    await pulsar(en['notme.remove']);
    await esperar(() => document.querySelectorAll('[role="dialog"]').length === 2);
    await pulsar(en['notme.remove'], dialogo()!);
    await esperar(() => texto().includes(en['app_passwords.empty']));
    expect(texto()).toContain(en['cleanup.done'].replace('{done}', '1'));
  });

  test('ir a otra sección cierra el asistente, y al volver sigue por el mismo paso', async () => {
    await asistente();
    for (let i = 0; i < 3; i++) await seguir();
    await esperar(() => texto(dialogo()).includes('YubiKey'));
    expect(boton(en['security.title'], dialogo()!)!.getAttribute('href')).toBe('#seguridad');
    await pulsar(en['security.title'], dialogo()!);
    await esperar(() => dialogo() === undefined);
    await pulsar(en['notme.open']);
    await esperar(() => dialogo() !== undefined);
    expect(paso()).toBe(en['security.mfa.title']);
  });

  test('sin segundo paso, se configura aquí mismo', async () => {
    yo = { ...yo, mfa_enabled: false, totp_enabled: false };
    await asistente();
    for (let i = 0; i < 3; i++) await seguir();
    await esperar(() => boton(en['security.mfa.enable'], dialogo()!) !== undefined);
    await pulsar(en['security.mfa.enable'], dialogo()!);
    await esperar(() => texto(dialogo()).includes(en['security.mfa.step.need.heading']));
  });

  test('una cuenta sin contraseña lo dice y no pide ninguna', async () => {
    yo = { ...yo, has_password: false };
    await asistente();
    for (let i = 0; i < 4; i++) await seguir();
    await esperar(() => texto(dialogo()).includes(en['password.unset']));
    expect(dialogo()!.querySelector('input')).toBeNull();
    await pulsar(en['security.mfa.close'], dialogo()!);
    await esperar(() => dialogo() === undefined);
  });

  test('Escape lo cierra y el foco vuelve al botón que lo abrió', async () => {
    await asistente();
    await act(async () => {
      document.activeElement!.dispatchEvent(
        new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }),
      );
    });
    await esperar(() => dialogo() === undefined);
    expect(document.activeElement).toBe(boton(en['notme.open'])!);
  });
});

describe('actividad', () => {
  const filas = (): string[] =>
    [...document.querySelectorAll('#actividad li')].map((l) => l.textContent ?? '');
  const filtro = (): HTMLSelectElement =>
    document.getElementById('actividad-filtro') as HTMLSelectElement;
  const elegir = (v: string): Promise<void> =>
    act(async () => {
      filtro().value = v;
      filtro().dispatchEvent(new Event('change', { bubbles: true }));
    }) as Promise<void>;

  test('señala la entrada desde una IP no vista antes, sin llamarla sospechosa', async () => {
    await abrir();
    const nuevas = filas().filter((f) => f.includes(en['activity.new_ip']));
    expect(nuevas.length).toBe(1);
    expect(nuevas[0]).toContain('203.0.113.9');
    expect(texto()).not.toMatch(/suspicious/i);
  });

  test('filtra por los tipos que hay, con cuántos, y el CSV respeta el filtro', async () => {
    await abrir();
    expect(document.querySelector('label[for="actividad-filtro"]')?.textContent).toContain(
      en['activity.filter'],
    );
    expect([...filtro().options].map((o) => o.textContent)).toEqual([
      'Everything (5)',
      'Signed in (3)',
      'Sign-in and recovery (1)',
      'Two-step verification (1)',
    ]);
    await elegir('entradas');
    expect(filas().length).toBe(3);
    expect(texto()).toContain(en['activity.export_hint'].replace('{count}', '3'));
    await pulsar(en['activity.export']);
    expect(b.descargas[0]!.nombre).toMatch(/^sytue-activity-\d{4}-\d\d-\d\d\.csv$/);
    const csv = await b.descargas[0]!.blob.text();
    expect(csv.trim().split('\r\n').length).toBe(4);
    expect(csv).toContain('Date,Event,IP');
    expect(csv).not.toContain('ana@example.eu');
    // La marca de la IP nueva no cambia por filtrar.
    await elegir('dos_pasos');
    expect(filas().length).toBe(1);
  });
});
