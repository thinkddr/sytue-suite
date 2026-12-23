/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El perfil: copiar el correo y el @usuario, verificar el correo, no perder lo escrito sin
 * querer, la tarjeta de contacto y los fallos de la foto.
 */
import { beforeEach, describe, expect, test } from 'bun:test';
import { act } from 'preact/test-utils';
import { useT as traductor } from '../i18n/index.js';
import { en } from '../i18n/messages/en.js';
import { banco, boton, escribir, esperar, montar, pulsar, texto } from '../../test/pruebas.js';

const b = banco();
const { PerfilCard } = await import('./PerfilCard.js');
const t = traductor('en');

let yo: Record<string, unknown> = {};
beforeEach(() => {
  yo = {
    name: 'Ana Ruiz',
    given_name: 'Ana',
    family_name: 'Ruiz',
    title: 'Architect',
    username: 'ana',
    phone: '+34600000000',
    email_verified: true,
    locale: 'en',
  };
  b.respuestas['GET /api/me'] = () => ({ estado: 200, cuerpo: yo });
});
const abrir = async (): Promise<void> => {
  await montar(
    <PerfilCard t={t} nombreInicial="Ana" email="ana@example.eu" idBaseUrl="https://id" />,
  );
  await esperar(() => b.pedidas.length > 0);
  await esperar(
    () =>
      yo.name === undefined ||
      (document.getElementById('perfil-name') as HTMLInputElement).value === yo.name,
  );
};
/** ¿Preguntaría el navegador al irse? */
const preguntaAlSalir = (): boolean => {
  const e = new Event('beforeunload', { cancelable: true });
  window.dispatchEvent(e);
  return e.defaultPrevented;
};

test('el correo y el @usuario se copian con su botón', async () => {
  await abrir();
  await pulsar('Copy Email address');
  await pulsar('Copy Username');
  expect(b.copiado).toEqual(['ana@example.eu', '@ana']);
});

describe('correo sin verificar', () => {
  const ENVIAR = 'POST /api/email/verify';
  test('verificado lo dice; sin el dato no afirma nada, y en ninguno ofrece enviar', async () => {
    await abrir();
    expect(texto()).toContain(en['profile.email.hint']);
    expect(boton(en['verify.send'])).toBeUndefined();
  });
  test('sin el dato (un servicio de antes) no dice ni sí ni no', async () => {
    delete yo.email_verified;
    await abrir();
    expect(texto()).toContain(en['profile.email.hint_plain']);
    expect(texto()).not.toContain('Verified');
    expect(boton(en['verify.send'])).toBeUndefined();
  });
  test('sin verificar ofrece volver a enviar el enlace y dice que ha salido', async () => {
    yo.email_verified = false;
    b.respuestas[ENVIAR] = { estado: 200, cuerpo: { verified: false, sent: true } };
    await abrir();
    expect(texto()).not.toContain(en['profile.email.hint']);
    await pulsar(en['verify.send']);
    await esperar(() => texto().includes(en['verify.sent']));
  });
  test('si ya se verificó en otra pestaña, vuelve a leer la cuenta y lo dice', async () => {
    yo.email_verified = false;
    b.respuestas[ENVIAR] = () => {
      yo = { ...yo, email_verified: true };
      return { estado: 200, cuerpo: { verified: true, sent: false } };
    };
    await abrir();
    await pulsar(en['verify.send']);
    await esperar(() => texto().includes(en['profile.email.hint']));
    expect(texto()).not.toContain(en['verify.sent']);
  });
  test.each([
    [503, 'verify.failed'],
    [429, 'security.too_many'],
    [504, 'verify.unknown'],
    [401, 'security.session_expired'],
  ] as const)('un %d dice «%s»', async (estado, clave) => {
    yo.email_verified = false;
    b.respuestas[ENVIAR] = {
      estado,
      cuerpo: { error: { code: estado === 401 ? 'unauthorized' : 'x' } },
    };
    await abrir();
    await pulsar(en['verify.send']);
    await esperar(() => texto().includes(en[clave]));
  });
});

describe('cambios sin guardar', () => {
  test('se dicen, se pregunta al salir y descartar los quita', async () => {
    await abrir();
    expect(preguntaAlSalir()).toBe(false);
    expect(boton(en['profile.discard'])).toBeUndefined();
    await escribir('perfil-name', 'Otra');
    expect(texto()).toContain(en['profile.unsaved']);
    expect(preguntaAlSalir()).toBe(true);
    await pulsar(en['profile.discard']);
    const nombre = document.getElementById('perfil-name') as HTMLInputElement;
    expect(nombre.value).toBe('Ana Ruiz');
    expect(preguntaAlSalir()).toBe(false);
    // El botón se ha ido: el foco no se pierde con él.
    expect(document.activeElement).toBe(nombre);
  });

  test('volver a dejarlo como estaba no es un cambio', async () => {
    await abrir();
    await escribir('perfil-name', 'Otra');
    await escribir('perfil-name', 'Ana Ruiz');
    expect(preguntaAlSalir()).toBe(false);
  });

  test('guardado deja de preguntar; si falla, sigue preguntando', async () => {
    await abrir();
    await escribir('perfil-name', 'Otra');
    await pulsar(en['profile.save']);
    await esperar(() => texto().includes(en['profile.failed']));
    expect(preguntaAlSalir()).toBe(true);
    b.respuestas['PATCH /api/me'] = { estado: 200 };
    await act(async () => document.querySelector('form')!.requestSubmit());
    await esperar(() => texto().includes(en['profile.saved']));
    expect(preguntaAlSalir()).toBe(false);
    expect(b.pedidas.at(-1)!.cuerpo).toBe('{"name":"Otra"}');
  });

  test('si la cuenta no se pudo leer, guardar no borra lo que no se ve', async () => {
    b.respuestas['GET /api/me'] = { estado: 500 };
    yo = {};
    b.respuestas['PATCH /api/me'] = { estado: 200 };
    await abrir();
    await escribir('perfil-name', 'Otra');
    await act(async () => document.querySelector('form')!.requestSubmit());
    await esperar(() => texto().includes(en['profile.saved']));
    expect(b.pedidas.at(-1)!.cuerpo).toBe('{"name":"Otra"}');
  });
});

describe('tarjeta de contacto', () => {
  const bajar = async (): Promise<string> => {
    await pulsar(en['card.download']);
    return await b.descargas.at(-1)!.blob.text();
  };
  test('lleva lo guardado, sin el móvil hasta que se marca', async () => {
    await abrir();
    await escribir('perfil-title', 'Sin guardar');
    const v = await bajar();
    expect(b.descargas[0]!.nombre).toBe('Ana_Ruiz.vcf');
    expect(b.descargas[0]!.tipo).toStartWith('text/vcard');
    expect(v).toContain('TITLE:Architect');
    expect(v).not.toContain('TEL');
    const casilla = document.querySelector<HTMLInputElement>(
      '#perfil-tarjeta input[type=checkbox]',
    )!;
    expect(casilla.checked).toBe(false);
    await act(async () => casilla.click());
    expect(await bajar()).toContain('TEL;TYPE=CELL:+34600000000');
  });
  test('sin móvil no se ofrece incluirlo', async () => {
    delete yo.phone;
    await abrir();
    expect(document.querySelector('#perfil-tarjeta input')).toBeNull();
  });
});

test('si la foto no se puede quitar, lo dice', async () => {
  yo.has_avatar = true;
  b.respuestas['DELETE /api/avatar'] = { estado: 500 };
  await abrir();
  await pulsar(en['profile.avatarChange']);
  await esperar(() => boton(en['profile.avatarRemove']) !== undefined);
  await pulsar(en['profile.avatarRemove']);
  await esperar(() => document.querySelector('#perfil [role="alert"]') !== null);
  expect(texto(document.querySelector('#perfil [role="alert"]')!)).toBe(en['profile.failed']);
});
