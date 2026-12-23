/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los campos de contraseña de Mi cuenta: mostrar lo escrito, Bloq Mayús, y qué pasa cuando
 * no se sabe si el cambio ha llegado o no hay ninguna que cambiar.
 */
import { describe, expect, test } from 'bun:test';
import { act } from 'preact/test-utils';
import { useState } from 'preact/hooks';
import { useT as traductor } from '../i18n/index.js';
import { en } from '../i18n/messages/en.js';
import { banco, boton, escribir, esperar, montar, pulsar, texto } from '../../test/pruebas.js';

const b = banco();
const { CampoContrasena } = await import('./CampoContrasena.js');
const { SeguridadCard } = await import('./SeguridadCard.js');
const t = traductor('en');

const campo = (id: string): HTMLInputElement => document.getElementById(id) as HTMLInputElement;
const mostrar = (nombre: string): string => en['password.show'].replace('{field}', nombre);

function Uno({ sugerida = false }: { sugerida?: boolean }) {
  const [v, setV] = useState('');
  return (
    <CampoContrasena t={t} id="c" etiqueta="PIN" valor={v} onValor={setV} sugerida={sugerida} />
  );
}

/** Una tecla con Bloq Mayús encendido o no: happy-dom no lo simula. */
async function tecla(id: string, mayus: boolean, tipo = 'keydown'): Promise<void> {
  const e = new KeyboardEvent(tipo, { key: 'a', bubbles: true });
  Object.defineProperty(e, 'getModifierState', { value: (k: string) => k === 'CapsLock' && mayus });
  await act(async () => void campo(id).dispatchEvent(e));
}

describe('campo de contraseña', () => {
  test('el botón la enseña y la oculta, dice de qué campo es y si está puesto', async () => {
    await montar(<Uno />);
    await escribir('c', 'secreta');
    expect(campo('c').type).toBe('password');
    const ojo = boton(mostrar('PIN'))!;
    expect(ojo.getAttribute('aria-pressed')).toBe('false');
    // Dentro de un formulario no puede enviarlo.
    expect(ojo.getAttribute('type')).toBe('button');
    await pulsar(mostrar('PIN'));
    expect(campo('c').type).toBe('text');
    expect(boton(mostrar('PIN'))!.getAttribute('aria-pressed')).toBe('true');
    expect(campo('c').value).toBe('secreta');
    await pulsar(mostrar('PIN'));
    expect(campo('c').type).toBe('password');
  });

  test('al vaciarse se vuelve a ocultar: la siguiente no se escribe a la vista', async () => {
    await montar(<Uno />);
    await escribir('c', 'secreta');
    await pulsar(mostrar('PIN'));
    await escribir('c', '');
    expect(campo('c').type).toBe('password');
  });

  test('avisa de Bloq Mayús en una región que se anuncia, y deja de avisar al quitarlo', async () => {
    await montar(<Uno />);
    expect(document.querySelector('[role="status"]')).not.toBeNull();
    await tecla('c', true);
    expect(document.querySelector('[role="status"]')!.textContent).toBe(en['password.caps']);
    expect(campo('c').getAttribute('aria-describedby')).toBe('c-mayus');
    await tecla('c', false, 'keyup');
    expect(document.querySelector('[role="status"]')!.textContent).toBe('');
    expect(campo('c').hasAttribute('aria-describedby')).toBe(false);
  });
});

describe('cambiar la contraseña', () => {
  test('si la respuesta se pierde no dice ni que sí ni que no', async () => {
    b.respuestas['GET /api/me'] = { estado: 200, cuerpo: { id: 'u' } };
    b.respuestas['GET /api/passkeys'] = { estado: 200, cuerpo: { credentials: [] } };
    b.respuestas['POST /api/password'] = () => 'sin red';
    await montar(<SeguridadCard t={t} sobreDeSeguridad={async () => null} />);
    await escribir('pwd-actual', 'una');
    await escribir('pwd-nueva', 'otra');
    await pulsar(en['security.password.submit']);
    await esperar(() => texto().includes(en['password.unknown']));
    expect(texto()).not.toContain(en['security.password.done']);
    // Lo escrito sigue ahí.
    expect(campo('pwd-nueva').value).toBe('otra');
  });

  test('una cuenta sin contraseña lo dice y no ofrece cambiarla', async () => {
    b.respuestas['GET /api/me'] = { estado: 200, cuerpo: { id: 'u', has_password: false } };
    await montar(<SeguridadCard t={t} />);
    await esperar(() => texto().includes(en['password.unset']));
    expect(campo('pwd-actual')).toBeNull();
    expect(boton(en['security.password.submit'])).toBeUndefined();
  });
});

describe('códigos de recuperación que quedan', () => {
  const quedan = (n: number): string => en['security.codes.left'].replace('{count}', String(n));
  async function con(me: Record<string, unknown>): Promise<void> {
    b.respuestas['GET /api/me'] = { estado: 200, cuerpo: { id: 'u', mfa_enabled: true, ...me } };
    b.respuestas['GET /api/passkeys'] = { estado: 200, cuerpo: { credentials: [] } };
    await montar(<SeguridadCard t={t} />);
    await esperar(() => texto().includes(en['security.mfa.title']) && b.pedidas.length >= 2);
    await esperar(() => /On[. ]/.test(texto()));
  }

  test('con muchos, el número; con pocos o ninguno, además que pida otros', async () => {
    await con({ totp_enabled: true, recovery_codes_left: 8 });
    expect(texto()).toContain(quedan(8));
    expect(texto()).not.toContain(en['security.codes.low']);
  });
  test.each([3, 0])('con %d avisa', async (n) => {
    await con({ totp_enabled: true, recovery_codes_left: n });
    expect(texto()).toContain(quedan(n));
    expect(texto()).toContain(en['security.codes.low']);
  });
  test('un servicio sin actualizar no lo manda: ni un cero ni una alarma', async () => {
    await con({ totp_enabled: true });
    expect(document.getElementById('codigos-que-quedan')).toBeNull();
    expect(texto()).not.toContain(en['security.codes.low']);
  });
  test('con el segundo paso solo por passkeys y sin códigos no dice nada', async () => {
    await con({ totp_enabled: false, recovery_codes_left: 0 });
    expect(document.getElementById('codigos-que-quedan')).toBeNull();
  });
});
