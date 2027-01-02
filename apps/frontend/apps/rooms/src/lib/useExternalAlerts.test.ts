/* SPDX-License-Identifier: Apache-2.0 */
import { expect, test } from 'bun:test';
import { updateCounters, externalAlertService, externalAlertTarget } from './useExternalAlerts.js';

test('la primera foto de Slack no avisa, el incremento de un directo sí', () => {
  const counters = new Map<string, number>();
  const update = (unread: Record<string, number>) =>
    updateCounters(counters, { at: 1, incoming: false, unread });
  expect(update({ D123: 7 })).toBe(false);
  expect(update({ D456: 10 })).toBe(false);
  expect(update({ D123: 8 })).toBe(true);
  expect(update({ D123: 8 })).toBe(false);
  expect(update({ D123: 0 })).toBe(false);
  expect(updateCounters(counters, { at: 2, incoming: true })).toBe(true);
});

test('un clic de notificación solo abre un servicio conocido', () => {
  const message = { type: 'rooms:open-external', service: 'microsoft-teams' };
  expect(externalAlertService(message)).toBe('microsoft-teams');
  expect(externalAlertService({ ...message, org: 'acme' }, 'acme')).toBe('microsoft-teams');
  expect(externalAlertService({ ...message, org: 'acme' }, 'acme-2')).toBeUndefined();
  expect(externalAlertService({ ...message, org: 'acme' })).toBeUndefined();
  expect(externalAlertTarget('slack', 'acme-2', '/rooms/')).toEqual({
    tag: 'rooms-external-slack-acme-2',
    url: '/rooms/acme-2/?connect-external=1&service=slack',
  });
  for (const service of [
    undefined,
    null,
    12,
    '__proto__',
    'constructor',
    'https://example.com',
    'slack?instance=id',
  ]) {
    expect(externalAlertService({ ...message, service })).toBeUndefined();
  }
  expect(externalAlertService({ ...message, type: 'other' })).toBeUndefined();
});
