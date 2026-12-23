/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cerrar las demás sesiones, olvidar los dispositivos dormidos y revocar las contraseñas
 * olvidadas. Lo que se vigila en las tres: se confirma con la lista delante, lo que parece
 * ser de aquí no se toca, y el resultado lo dice la lista releída y no la petición.
 */
import { beforeEach, describe, expect, test } from 'bun:test';
import { act } from 'preact/test-utils';
import { catalogs } from '@sytue/i18n';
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
const { SesionesCard } = await import('./SesionesCard.js');
const { DispositivosCard } = await import('./DispositivosCard.js');
const { AppPasswordsCard } = await import('./AppPasswordsCard.js');
const t = traductor('en');

type Msj = keyof typeof en;
const con = (clave: Msj, datos: Record<string, string | number>): string =>
  Object.entries(datos).reduce((s, [k, v]) => s.replace(`{${k}}`, String(v)), en[clave] as string);
const ok = (cuerpo: unknown): Respuesta => ({ estado: 200, cuerpo });
const claves = (prefijo: string): string[] =>
  b.pedidas.map((p) => p.clave).filter((c) => c.startsWith(prefijo));

describe('cerrar las demás sesiones', () => {
  const sesion = (id: string, ua: string, dias: number) => ({
    id,
    ip: `10.0.0.${id.slice(1)}`,
    user_agent: ua,
    device: `Device ${id}`,
    amr: ['pwd', 'mfa'],
    auth_time: hace(dias),
    expires_at: hace(-0.2),
    current: false,
  });
  let abiertas: unknown[] = [];
  const RUTA = 'POST /account/sessions/revoke-others';
  beforeEach(() => {
    abiertas = [
      sesion('s1', navigator.userAgent, 0.1),
      sesion('s2', 'UA2', 0.2),
      sesion('s3', 'UA3', 0.3),
    ];
    b.respuestas['GET /api/sessions'] = () => ok({ sessions: abiertas });
  });
  async function confirmar(): Promise<void> {
    await montar(<SesionesCard t={t} locale="en" />);
    await esperar(() => texto().includes('Device s3'));
    await pulsar(en['sessions.close_rest']);
    await esperar(() => dialogo() !== undefined);
    await pulsar(en['sessions.close_rest'], dialogo()!);
  }

  test('confirma con cuántas y cuáles, y dice cuál parece ser esta', async () => {
    await montar(<SesionesCard t={t} locale="en" />);
    await esperar(() => texto().includes('Device s3'));
    await pulsar(en['sessions.close_rest']);
    await esperar(() => dialogo() !== undefined);
    expect(texto(dialogo())).toContain(con('sessions.close_rest_confirm', { total: 3 }));
    const filas = [...dialogo()!.querySelectorAll('li')].map((l) => l.textContent ?? '');
    expect(filas.length).toBe(3);
    expect(filas[0]).toContain(en['sessions.maybe_this']);
    expect(filas[1]).not.toContain(en['sessions.maybe_this']);
    expect(claves('POST')).toEqual([]);
  });

  test('hecho, cuando la lista releída solo trae una', async () => {
    b.respuestas[RUTA] = () => {
      abiertas = abiertas.slice(0, 1);
      return ok({});
    };
    await confirmar();
    await esperar(() => texto().includes(en['sessions.close_rest_done']));
    expect(claves('POST')).toEqual([RUTA]);
    expect(claves('DELETE')).toEqual([]);
    expect(texto()).toContain('Device s1');
    expect(boton(en['sessions.close_rest'])).toBeUndefined();
  });

  test('contesta que sí pero siguen abiertas: no se da por hecho', async () => {
    b.respuestas[RUTA] = ok({});
    await confirmar();
    await esperar(() => texto().includes(con('sessions.close_rest_failed', { count: 2 })));
    expect(texto()).not.toContain(en['sessions.close_rest_done']);
  });

  test('sin red ni lista no se sabe; volver a mirar lo aclara', async () => {
    b.respuestas[RUTA] = () => {
      abiertas = abiertas.slice(0, 1);
      b.respuestas['GET /api/sessions'] = () => 'sin red';
      return 'sin red';
    };
    await confirmar();
    await esperar(() => texto().includes(en['cleanup.unknown']));
    expect(texto()).not.toContain(en['sessions.close_rest_done']);
    b.respuestas['GET /api/sessions'] = () => ok({ sessions: abiertas });
    await pulsar(en['cleanup.check']);
    await esperar(() => texto().includes(en['sessions.close_rest_done']));
  });

  test('con una sola no se ofrece', async () => {
    abiertas = abiertas.slice(0, 1);
    await montar(<SesionesCard t={t} locale="en" />);
    await esperar(() => texto().includes('Device s1'));
    expect(boton(en['sessions.close_rest'])).toBeUndefined();
  });

  test('el detalle dice cómo se entró, cuándo caduca y con qué navegador', async () => {
    await montar(<SesionesCard t={t} locale="en" />);
    await esperar(() => texto().includes('Device s3'));
    const detalle = document.querySelectorAll('#sesiones details')[1]!;
    // Con el dispositivo en el nombre: «Details» a secas se repite en cada fila.
    expect(detalle.querySelector('summary')!.textContent).toBe('Details: Device s2');
    const pares = [...detalle.querySelectorAll('dt')].map((d) => [
      d.textContent,
      d.nextElementSibling?.textContent,
    ]);
    expect(pares).toContainEqual([
      en['sessions.how'],
      `${en['security.password.title']} + ${en['security.mfa.title']}`,
    ]);
    expect(pares).toContainEqual([en['sessions.browser'], 'UA2']);
    expect(pares.some(([k]) => k === en['sessions.expires'])).toBe(true);
  });
});

describe('olvidar los dispositivos dormidos', () => {
  const equipo = (id: string, dias: number, extra: object = {}) => ({
    id,
    name: `PC ${id}`,
    user_agent: 'otro',
    trusted: true,
    first_seen: hace(300),
    last_seen: hace(dias),
    last_ip: '10.0.0.9',
    current: false,
    ...extra,
  });
  let equipos: { id: string }[] = [];
  beforeEach(() => {
    equipos = [
      equipo('nuevo', 2),
      equipo('viejo1', 120),
      equipo('viejo2', 200),
      equipo('sinfiar', 200, { trusted: false }),
      equipo('parecido', 100, { user_agent: navigator.userAgent }),
    ];
    b.respuestas['GET /api/devices'] = () => ok({ devices: equipos });
    for (const { id } of equipos)
      b.respuestas[`DELETE /api/devices/${id}`] = () => {
        equipos = equipos.filter((e) => e.id !== id);
        return { estado: 204 };
      };
  });
  async function confirmar(): Promise<void> {
    await montar(<DispositivosCard t={t} locale="en" />);
    await esperar(() => boton(en['devices.forget_old']) !== undefined);
    await pulsar(en['devices.forget_old']);
    await esperar(() => dialogo() !== undefined);
  }

  test('nombra los que olvida, deja fuera el que parece este y lo dice', async () => {
    await confirmar();
    const filas = [...dialogo()!.querySelectorAll('li')].map((l) => l.textContent ?? '');
    expect(filas.map((f) => f.slice(0, 9))).toEqual(['PC viejo1', 'PC viejo2']);
    expect(texto(dialogo())).toContain(con('devices.forget_old_kept', { device: 'PC parecido' }));
    await pulsar(en['devices.forget_old'], dialogo()!);
    await esperar(() => texto().includes(con('cleanup.done', { done: 2 })));
    expect(claves('DELETE')).toEqual(['DELETE /api/devices/viejo1', 'DELETE /api/devices/viejo2']);
    expect(texto()).toContain('PC nuevo');
    expect(texto()).toContain('PC parecido');
  });

  test('sin ninguno dormido no se ofrece', async () => {
    equipos = equipos.slice(0, 1);
    await montar(<DispositivosCard t={t} locale="en" />);
    await esperar(() => texto().includes('PC nuevo'));
    expect(boton(en['devices.forget_old'])).toBeUndefined();
  });
});

describe('revocar las contraseñas de aplicación olvidadas', () => {
  let lista: { id: string }[] = [];
  beforeEach(() => {
    lista = [
      { id: 'a', label: 'Laptop', created_at: hace(300), last_used_at: hace(1) },
      { id: 'b', label: 'Old phone', created_at: hace(300), last_used_at: hace(100) },
      { id: 'c', label: 'Never', created_at: hace(300), last_used_at: null },
      { id: 'd', label: 'New', created_at: hace(1), last_used_at: null },
    ].map((x) => ({ ...x }));
    b.respuestas['GET /api/app-passwords'] = () => ok({ app_passwords: lista });
    for (const { id } of lista)
      b.respuestas[`DELETE /api/app-passwords/${id}`] = () => {
        lista = lista.filter((e) => e.id !== id);
        return { estado: 204 };
      };
  });
  async function revocar(): Promise<void> {
    await montar(<AppPasswordsCard t={t} locale="en" />);
    await esperar(() => boton(en['app_passwords.revoke_old']) !== undefined);
    await pulsar(en['app_passwords.revoke_old']);
    await esperar(() => dialogo() !== undefined);
    const filas = [...dialogo()!.querySelectorAll('li')].map((l) => l.textContent ?? '');
    expect(filas.length).toBe(2);
    expect(filas[0]).toContain('Old phone');
    expect(filas[1]).toContain('Never');
    await pulsar(en['app_passwords.revoke_old'], dialogo()!);
  }

  test('revoca las dos viejas y ninguna más', async () => {
    await revocar();
    await esperar(() => texto().includes(con('cleanup.done', { done: 2 })));
    expect(lista.map((x) => x.id)).toEqual(['a', 'd']);
  });

  test('un 429 para, cuenta lo que quedó y no deja insistir hasta que pase', async () => {
    b.respuestas['DELETE /api/app-passwords/c'] = {
      estado: 429,
      cabeceras: { 'retry-after': '30' },
    };
    await revocar();
    await esperar(() => texto().includes(con('cleanup.partial', { done: 1, left: 1 })));
    expect(texto()).toContain(con('cleanup.wait', { seconds: 30 }));
    expect((boton(en['app_passwords.revoke_old']) as HTMLButtonElement).disabled).toBe(true);
  });

  test('un 5xx no se cuenta como hecho ni como no hecho: manda la lista', async () => {
    // Contesta mal, pero la ha revocado.
    b.respuestas['DELETE /api/app-passwords/b'] = () => {
      lista = lista.filter((e) => e.id !== 'b');
      return { estado: 503 };
    };
    await revocar();
    await esperar(() => texto().includes(con('cleanup.partial', { done: 1, left: 1 })));
    expect(claves('DELETE')).toEqual(['DELETE /api/app-passwords/b']);
  });

  test('con la sesión caída manda a volver a entrar', async () => {
    b.respuestas['DELETE /api/app-passwords/b'] = {
      estado: 401,
      cuerpo: { error: { code: 'unauthorized' } },
    };
    await revocar();
    await esperar(() => texto().includes(en['security.session_expired']));
  });
});

describe('datos de conexión junto a la contraseña recién creada', () => {
  const PUBLICADOS = 'GET /.well-known/sytue-clients.json';
  async function crear(): Promise<void> {
    b.respuestas['GET /api/app-passwords'] = ok({ app_passwords: [] });
    b.respuestas['POST /api/app-passwords'] = ok({ id: 'n', password: 'abcd-efgh' });
    await montar(<AppPasswordsCard t={t} locale="en" email="ana@example.eu" />);
    await esperar(() => texto().includes(en['app_passwords.empty']));
    expect(claves(PUBLICADOS)).toEqual([]);
    await escribir('ap-etiqueta', 'Phone');
    await act(async () => void document.querySelector('form')!.requestSubmit());
    await esperar(() => texto().includes('abcd-efgh'));
  }

  test('servidor, puerto y usuario, cada uno con su botón de copiar', async () => {
    b.respuestas[PUBLICADOS] = ok({
      imap: { host: 'imap.sytue.test', port: 993, tls: 'implicit' },
      smtp: { host: 'smtp.sytue.test', port: 465, tls: 'implicit' },
      caldav_url: 'https://dav.sytue.test/cal',
      carddav_url: 'https://dav.sytue.test/card',
    });
    await crear();
    await esperar(() => texto().includes('imap.sytue.test'));
    for (const x of [
      'ana@example.eu',
      '993',
      'smtp.sytue.test',
      '465',
      'https://dav.sytue.test/cal',
    ])
      expect(texto()).toContain(x);
  });

  test('si no llegan lo dice y se puede reintentar; la contraseña sigue a la vista', async () => {
    await crear();
    await esperar(() => texto().includes(en['connect.failed']));
    expect(texto()).toContain('abcd-efgh');
    b.respuestas[PUBLICADOS] = ok({ imap: { host: 'imap.sytue.test', port: 993 } });
    await pulsar(en['common.retry']);
    await esperar(() => texto().includes('imap.sytue.test'));
  });

  // Con el correo en la bóveda el servidor rechaza IMAP y SMTP: dar sus servidores manda a
  // configurar un programa que no va a entrar. La contraseña sigue sirviendo para lo demás.
  test('con el correo en la bóveda dice que los clientes de correo no están disponibles', async () => {
    b.respuestas[PUBLICADOS] = ok({
      imap: { host: 'imap.sytue.test', port: 993 },
      smtp: { host: 'smtp.sytue.test', port: 465 },
      caldav_url: 'https://dav.sytue.test/cal',
    });
    b.respuestas['GET /api/mail-clients'] = ok({ cortados: true });
    await crear();
    await esperar(() => texto().includes(catalogs.en['vault.mailClientsUnavailable']));
    expect(texto()).toContain('https://dav.sytue.test/cal');
    expect(texto()).not.toContain('imap.sytue.test');
    expect(texto()).not.toContain('smtp.sytue.test');
  });
});
