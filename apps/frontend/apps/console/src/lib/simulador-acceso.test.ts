/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El simulador decide lo mismo que Sytue ID. Los casos son los de la prueba de Go
 * (`TestEvaluate_CasosCompartidosConLaConsola`): un solo fichero para las dos.
 * Ejecutar: `bun test`.
 */
import { expect, test } from 'bun:test';
import casos from '../../../../../../services/id/internal/domain/testdata/evaluate_access.json';
import { evaluarAcceso, ipEnRango, leerIp, type ReglaEvaluable } from './simulador-acceso';

test('hay casos que comparar', () => {
  expect(casos.length).toBeGreaterThan(40);
});

for (const c of casos) {
  test(`como Sytue ID: ${c.nombre}`, () => {
    const r = evaluarAcceso(c.reglas as ReglaEvaluable[], {
      ...c.intento,
      now: new Date(c.intento.now),
    });
    expect([r.accion, r.decide?.id ?? '']).toEqual([c.accion, c.regla] as [
      typeof r.accion,
      string,
    ]);
  });
}

const regla = (extra: Partial<ReglaEvaluable> = {}): ReglaEvaluable => ({
  id: 'r',
  name: 'r',
  enabled: true,
  priority: 1,
  action: 'block',
  includeUsers: [],
  includeGroups: [],
  excludeUsers: [],
  excludeGroups: [],
  ipRanges: [],
  ipNegate: false,
  clientIds: [],
  requireTrustedDevice: false,
  daysMask: 0,
  startMinute: -1,
  endMinute: -1,
  ...extra,
});

test('de cada regla que no cuenta dice por qué', () => {
  const intento = {
    userId: 'u1',
    groupIds: ['g1'],
    ip: '203.0.113.7',
    clientId: 'mail',
    trustedDevice: true,
    now: new Date('2026-12-21T10:00:00Z'), // lunes
  };
  const motivo = (r: Partial<ReglaEvaluable>) =>
    evaluarAcceso([regla(r)], intento).pasos[0]?.motivo;
  expect(motivo({ enabled: false })).toBe('desactivada');
  expect(motivo({ excludeGroups: ['g1'] })).toBe('exenta');
  expect(motivo({ includeUsers: ['u2'] })).toBe('persona');
  expect(motivo({ ipRanges: ['10.0.0.0/8'] })).toBe('red');
  expect(motivo({ clientIds: ['drive'] })).toBe('app');
  expect(motivo({ requireTrustedDevice: true })).toBe('dispositivo');
  expect(motivo({ daysMask: 1 })).toBe('horario');
  expect(motivo({})).toBeUndefined();
});

test('lee las direcciones como `net/netip`', () => {
  for (const mala of ['', '10.0.0', '010.0.0.1', '256.0.0.1', '1:2:3', '::1::', 'fe80::1%en0']) {
    expect([mala, leerIp(mala)]).toEqual([mala, null]);
  }
  expect(leerIp('::1')).toEqual({ bits: 128, valor: 1n });
  expect(ipEnRango('::ffff:10.0.0.1', '10.0.0.0/8')).toBe(false);
  expect(ipEnRango('2001:db8::1', '2001:db8::/32')).toBe(true);
  expect(ipEnRango('10.1.2.3', '10.9.9.9/8')).toBe(true);
  expect(ipEnRango('10.1.2.3', '10.0.0.0/33')).toBe(false);
});
