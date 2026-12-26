/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { describe, expect, test } from 'bun:test';
import {
  contrasenaOlvidada,
  dispositivoDormido,
  primerosPasos,
  revisionDeCuenta,
  type DatosPrimerosPasos,
  type DatosRevision,
} from './revisionCuenta.js';
import vectores from './revisionCuenta.vectores.json';

const ahora = new Date('2026-11-10T12:00:00Z');
const hace = (dias: number): string => new Date(ahora.getTime() - dias * 86_400_000).toISOString();

const todoBien: DatosRevision = {
  me: { mfa_enabled: true, recovery_email: 'otra@example.eu' },
  passkeys: [],
  sesiones: [{ current: true }],
  dispositivos: [{ trusted: true, last_seen: hace(3) }],
  contrasenasApp: [{ created_at: hace(400), last_used_at: hace(10) }],
  ahora,
};

const estados = (d: DatosRevision) =>
  Object.fromEntries(revisionDeCuenta(d).map((p) => [p.clave, [p.estado, p.cuantos]]));

describe('revisionDeCuenta', () => {
  test('todo en orden: cinco puntos y ninguno en aviso', () => {
    const r = revisionDeCuenta(todoBien);
    expect(r.map((p) => p.clave)).toEqual([
      'dos_pasos',
      'recuperacion',
      'sesiones',
      'contrasenas_app',
      'dispositivos',
    ]);
    expect(r.every((p) => p.estado === 'ok')).toBe(true);
  });

  test('sin verificación ni llave: aviso que lleva a #seguridad; una passkey basta', () => {
    const sin = revisionDeCuenta({ ...todoBien, me: { ...todoBien.me, mfa_enabled: false } });
    expect(sin[0]).toEqual({
      clave: 'dos_pasos',
      estado: 'aviso',
      ancla: '#seguridad',
      cuantos: 1,
    });
    const conLlave = estados({
      ...todoBien,
      me: { ...todoBien.me, mfa_enabled: false },
      passkeys: [{ id: 'k' }],
    });
    expect(conLlave.dos_pasos).toEqual(['ok', 0]);
  });

  // VISTO EN ROJO (2026-12-07): con el criterio de antes (`recovery_email || phone`)
  // el móvil solo daba «bien», y Sytue ID diciendo que no hay forma de volver sin
  // entrar no cambiaba nada.
  test('sin correo de recuperación ni passkey: aviso; el móvil no recupera', () => {
    expect(
      estados({ ...todoBien, me: { mfa_enabled: true, recovery_email: ' ' } }).recuperacion,
    ).toEqual(['aviso', 1]);
    // Un /me de verdad trae el móvil, aunque el criterio ya no lo mire.
    const conMovil = { mfa_enabled: true, phone: '+34600000000' };
    expect(estados({ ...todoBien, me: conMovil }).recuperacion).toEqual(['aviso', 1]);
  });

  test('lo que dice Sytue ID manda; una passkey devuelve el acceso; sin saber de ellas, no sale', () => {
    const me = (recoverable_without_signin: boolean) => ({
      mfa_enabled: true,
      recoverable_without_signin,
    });
    expect(estados({ ...todoBien, me: me(true) }).recuperacion).toEqual(['ok', 0]);
    expect(estados({ ...todoBien, me: me(false) }).recuperacion).toEqual(['aviso', 1]);
    expect(estados({ ...todoBien, me: me(false), passkeys: [{ id: 'k' }] }).recuperacion).toEqual([
      'ok',
      0,
    ]);
    expect(estados({ ...todoBien, me: me(false), passkeys: null }).recuperacion).toBeUndefined();
  });

  test('cuenta las sesiones de otros equipos, las contraseñas sin uso y los dispositivos dormidos', () => {
    const e = estados({
      ...todoBien,
      sesiones: [{ current: true }, { current: false }, {}],
      contrasenasApp: [
        { created_at: hace(200), last_used_at: hace(91) },
        { created_at: hace(120), last_used_at: null },
        { created_at: hace(5), last_used_at: null },
      ],
      dispositivos: [
        { trusted: true, last_seen: hace(100) },
        { trusted: true, current: true, last_seen: hace(100) },
        { trusted: false, last_seen: hace(300) },
      ],
    });
    expect(e.sesiones).toEqual(['aviso', 2]);
    expect(e.contrasenas_app).toEqual(['aviso', 2]);
    expect(e.dispositivos).toEqual(['aviso', 1]);
  });

  test('lo que no ha llegado no sale: sin datos, sin avisos inventados', () => {
    expect(revisionDeCuenta({ ahora })).toEqual([]);
    expect(
      revisionDeCuenta({ ...todoBien, me: null, dispositivos: null }).map((p) => p.clave),
    ).toEqual(['sesiones', 'contrasenas_app']);
    // Sin verificación y sin saber de las passkeys: no se avisa (podría tener llave)…
    expect(
      estados({ ...todoBien, me: { ...todoBien.me, mfa_enabled: false }, passkeys: null })
        .dos_pasos,
    ).toBeUndefined();
    // …pero con la verificación encendida las passkeys dan igual.
    expect(estados({ ...todoBien, passkeys: null }).dos_pasos).toEqual(['ok', 0]);
  });
});

describe('lo olvidado, uno a uno', () => {
  const ahora = new Date('2026-12-22T10:00:00Z');
  const hace = (dias: number): string =>
    new Date(ahora.getTime() - dias * 86_400_000).toISOString();

  test('una contraseña de aplicación: por el último uso, o por el alta si no se ha usado', () => {
    expect(contrasenaOlvidada({ created_at: hace(300), last_used_at: hace(89) }, ahora)).toBe(
      false,
    );
    expect(contrasenaOlvidada({ created_at: hace(300), last_used_at: hace(91) }, ahora)).toBe(true);
    expect(contrasenaOlvidada({ created_at: hace(91), last_used_at: null }, ahora)).toBe(true);
    expect(contrasenaOlvidada({ created_at: hace(5), last_used_at: null }, ahora)).toBe(false);
    // Sin fecha no se sabe: no se da por olvidada lo que se podría estar usando.
    expect(contrasenaOlvidada({}, ahora)).toBe(false);
  });

  test('un dispositivo dormido: de confianza, sin verse en 90 días y que no sea este', () => {
    const d = { trusted: true, last_seen: hace(91) };
    expect(dispositivoDormido(d, ahora)).toBe(true);
    expect(dispositivoDormido({ ...d, current: true }, ahora)).toBe(false);
    expect(dispositivoDormido({ ...d, trusted: false }, ahora)).toBe(false);
    expect(dispositivoDormido({ ...d, last_seen: hace(89) }, ahora)).toBe(false);
    expect(dispositivoDormido({ trusted: true, last_seen: 'ayer' }, ahora)).toBe(false);
  });
});

describe('primerosPasos', () => {
  const lista: DatosPrimerosPasos = {
    me: { mfa_enabled: true, recovery_email: 'otra@example.eu', has_avatar: true },
    passkeys: [],
    contrasenasApp: [{ id: 'thunderbird' }],
    instalada: true,
  };
  const claves = (d: DatosPrimerosPasos) => primerosPasos(d).map((p) => p.clave);

  test('con verificación, recuperación, foto, un dispositivo e instalada: no queda nada', () => {
    expect(primerosPasos(lista)).toEqual([]);
  });

  test('cuenta recién creada: los cinco, en orden y cada uno con dónde se arregla', () => {
    expect(
      primerosPasos({
        me: { mfa_enabled: false, has_avatar: false },
        passkeys: [],
        contrasenasApp: [],
        instalada: false,
      }),
    ).toEqual([
      { clave: 'dos_pasos', destino: 'cuenta', ruta: '#seguridad' },
      { clave: 'recuperacion', destino: 'cuenta', ruta: '#recuperacion' },
      { clave: 'foto', destino: 'cuenta', ruta: '#perfil' },
      { clave: 'dispositivos', destino: 'portal', ruta: '/dispositivos' },
      { clave: 'instalar', destino: 'portal', ruta: '/descargas' },
    ]);
  });

  test('el criterio de la verificación es el de la revisión: una passkey la cumple', () => {
    const sinCodigo = { ...lista, me: { ...lista.me, mfa_enabled: false } };
    expect(claves(sinCodigo)).toEqual(['dos_pasos']);
    expect(claves({ ...sinCodigo, passkeys: [{ id: 'k' }] })).toEqual([]);
  });

  // VISTO EN ROJO (2026-12-07): con el criterio de antes el móvil cumplía el paso y la
  // cuenta recién creada por @usuario no veía nada.
  test('el móvil no cumple la recuperación; una passkey o Sytue ID sí', () => {
    const conMovil = { mfa_enabled: true, phone: '+34600000000', has_avatar: true };
    expect(claves({ ...lista, me: conMovil })).toEqual(['recuperacion']);
    const sinSalida = { mfa_enabled: true, recoverable_without_signin: false, has_avatar: true };
    expect(claves({ ...lista, me: sinSalida })).toEqual(['recuperacion']);
    expect(claves({ ...lista, me: sinSalida, passkeys: [{ id: 'k' }] })).toEqual([]);
    expect(claves({ ...lista, me: { ...sinSalida, recoverable_without_signin: true } })).toEqual(
      [],
    );
  });

  test('lo que no ha llegado no pide nada: ni /me, ni passkeys, ni contraseñas', () => {
    expect(claves({ me: null, passkeys: null, contrasenasApp: null, instalada: true })).toEqual([]);
    // Sin saber de las passkeys no se pide la verificación (podría tener llave).
    expect(claves({ ...lista, me: { ...lista.me, mfa_enabled: false }, passkeys: null })).toEqual(
      [],
    );
    // Un /me sin `has_avatar` no es «sin foto».
    expect(claves({ ...lista, me: { mfa_enabled: true, recovery_email: 'a@b.eu' } })).toEqual([]);
  });

  test('foto, dispositivos e instalar desaparecen cada uno al cumplirse', () => {
    const pendiente: DatosPrimerosPasos = {
      ...lista,
      me: { ...lista.me, has_avatar: false },
      contrasenasApp: [],
      instalada: false,
    };
    expect(claves(pendiente)).toEqual(['foto', 'dispositivos', 'instalar']);
    expect(claves({ ...pendiente, contrasenasApp: [{ id: 'x' }] })).toEqual(['foto', 'instalar']);
    expect(claves({ ...pendiente, instalada: true })).toEqual(['foto', 'dispositivos']);
  });

  test('con verificación, recuperación y foto no hay tarjeta, aunque falte conectar o instalar', () => {
    expect(claves({ ...lista, contrasenasApp: [], instalada: false })).toEqual([]);
    expect(claves({ ...lista, me: null, contrasenasApp: [], instalada: false })).toEqual([]);
  });
});

/*
 * Los vectores compartidos con el espejo Go del Hub nativo
 * (apps/nucleo/api/revision_cuenta_test.go): la misma entrada tiene que dar la misma
 * salida en los dos lados, o la tarjeta de la portada y la del Hub dirían cosas
 * distintas a la misma persona.
 */
describe('vectores compartidos con el Hub nativo', () => {
  test.each(vectores.revision.map((c) => [c.nombre, c] as const))('revisión: %s', (_, c) => {
    const { ahora, ...datos } = c.datos;
    expect(
      revisionDeCuenta({ ...(datos as Omit<DatosRevision, 'ahora'>), ahora: new Date(ahora) }),
    ).toEqual(c.esperado as ReturnType<typeof revisionDeCuenta>);
  });

  test.each(vectores.primerosPasos.map((c) => [c.nombre, c] as const))(
    'primeros pasos: %s',
    (_, c) => {
      expect(primerosPasos(c.datos as DatosPrimerosPasos)).toEqual(
        c.esperado as ReturnType<typeof primerosPasos>,
      );
    },
  );
});
