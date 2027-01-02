/* SPDX-License-Identifier: Apache-2.0 */
import { expect, test } from 'bun:test';
import { externalAccess, externalAccountsFor } from './externalAccess.js';

test('consent is separate from listing channels on each account', () => {
  const checks = new Map<string, boolean>();
  expect(externalAccess([], checks)).toBeNull();
  expect(externalAccess(['a'], checks)).toBe('linked');
  checks.set('a', false);
  checks.set('b', true);
  expect(externalAccess(['b'], checks)).toBe('ready');
  expect(externalAccess(['a', 'b'], checks)).toBe('review');
  expect(externalAccess(['c', 'b'], checks)).toBe('linked');
  checks.set('a', true);
  expect(externalAccess(['a', 'b'], checks)).toBe('ready');
});

test('un intento cancelado no aparece como cuenta, una autorización parcial sí', () => {
  const provider = 'microsoft-teams';
  const teams = { provider, available: true, connected: false, name: 'Teams' } as const;
  const linked = { ...teams, instance_id: 'chat' };
  const pending = { ...teams, instance_id: 'draft', pending_consent: true };
  expect(externalAccountsFor([teams, pending, linked], provider)).toEqual([linked]);
  const zoom = {
    provider: 'zoom',
    name: 'Zoom',
    instance_id: 'meeting',
    connected: false,
  } as const;
  expect(externalAccountsFor([pending, linked, zoom], 'zoom')).toEqual([zoom]);
  expect(externalAccountsFor([pending], provider)).toEqual([]);
});
