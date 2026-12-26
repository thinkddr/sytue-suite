/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { describe, expect, test } from 'bun:test';
import {
  csvDeActividad,
  entradasDesdeIpNueva,
  grupoDe,
  gruposPresentes,
  redDe,
  type Suceso,
} from './actividad.js';

/** De más nuevo a más antiguo, como llegan. */
const lista = (...filas: [kind: string, ip?: string][]): Suceso[] =>
  filas.map(([kind, ip], i) => ({
    id: filas.length - i,
    kind,
    at: new Date(Date.UTC(2026, 11, 22, 12) - i * 3_600_000).toISOString(),
    ...(ip ? { ip } : {}),
  }));

describe('dirección no vista antes en la lista', () => {
  test('marca la entrada desde una IP que no sale en nada más antiguo', () => {
    const s = lista(['signin', '9.9.9.9'], ['signin', '1.1.1.1'], ['signin', '1.1.1.1']);
    expect([...entradasDesdeIpNueva(s)]).toEqual([3]);
  });

  test('la más antigua no se marca: no hay con qué comparar', () => {
    expect(entradasDesdeIpNueva(lista(['signin', '1.1.1.1'])).size).toBe(0);
    expect(entradasDesdeIpNueva(lista(['signin', '1.1.1.1'], ['mfa_enabled'])).size).toBe(0);
  });

  test('una IP vista antes en otro suceso ya no es nueva, y solo se marcan entradas', () => {
    const s = lista(['password_changed', '7.7.7.7'], ['signin', '2.2.2.2'], ['mfa_enabled', '2.2.2.2'], ['signin', '1.1.1.1']); // prettier-ignore
    expect(entradasDesdeIpNueva(s).size).toBe(0);
  });

  test('manda la fecha, no el orden en que llegan', () => {
    const s = lista(['signin', '9.9.9.9'], ['signin', '1.1.1.1'], ['signin', '1.1.1.1']).reverse();
    expect([...entradasDesdeIpNueva(s)]).toEqual([3]);
  });

  test('en IPv6 se compara la red: el resto cambia solo', () => {
    expect(redDe('2001:db8:1:2:aaaa:bbbb:cccc:dddd')).toBe(redDe('2001:0db8:1:2::9'));
    expect(redDe('2001:db8:1:3::9')).not.toBe(redDe('2001:db8:1:2::9'));
    expect(redDe('2001:db8::1')).toBe('2001:db8:0:0');
    expect(redDe('::ffff:1.2.3.4')).toBe('1.2.3.4');
  });
});

test('una clase que no se conoce va a «otros», también si se llama como algo del prototipo', () => {
  expect(grupoDe('algo_nuevo')).toBe('otros');
  expect(grupoDe('toString')).toBe('otros');
  expect(gruposPresentes(lista(['signin'], ['signin_locked'], ['algo_nuevo']))).toEqual([
    { grupo: 'entradas', cuantos: 2 },
    { grupo: 'otros', cuantos: 1 },
  ]);
});

test('el CSV lleva fecha, suceso e IP, y no deja pasar una fórmula', () => {
  const csv = csvDeActividad(
    ['Date', 'Event', 'IP'],
    lista(['signin', '1.1.1.1'], ['raro', '=1+1']),
    (k) => (k === 'signin' ? 'Signed in' : 'Other, "quoted"'),
  );
  const [cabecera, primera, segunda, fin] = csv.split('\r\n');
  expect(cabecera).toBe('\uFEFFDate,Event,IP');
  expect(primera).toBe('2026-12-22T12:00:00.000Z,Signed in,1.1.1.1');
  expect(segunda).toContain('"Other, ""quoted"""');
  expect(segunda).not.toMatch(/,=1\+1$/);
  expect(fin).toBe('');
});
