/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
 * calendar, drive y en mail»): «Escribir a las personas invitadas» en la vista rápida
 * abre el redactor de Mail con el organizador y los invitados —sin quien mira— y el
 * título de asunto, como Fyne (`calendario/escribirinvitados_test.go`). Para avisar de
 * que la reunión cambia de sala había que copiar las direcciones una a una.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, describe, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { useT as traductor } from '../i18n/index.js';
import { destinatariosDe, enlaceEscribir } from '../lib/escribirInvitados.js';
import { EventPopover } from './EventPopover.js';
import type { GridEvent } from './CalendarGrid.js';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register();
const fetchOriginal = globalThis.fetch;
const matchMediaOriginal = globalThis.matchMedia;
afterEach(() => {
  globalThis.fetch = fetchOriginal;
  globalThis.matchMedia = matchMediaOriginal;
  render(null, document.body);
});
afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

const t = traductor('es');

const ICS = [
  'BEGIN:VCALENDAR',
  'BEGIN:VEVENT',
  'UID:producto@calendar.sytue.eu',
  'SUMMARY:Reunión de producto',
  'DTSTART:20261118T090000Z',
  'DTEND:20261118T100000Z',
  'ORGANIZER;CN=Luis:mailto:luis@sytue.test',
  'ATTENDEE;CN=Ana;PARTSTAT=ACCEPTED:mailto:ana@sytue.test',
  'ATTENDEE;CN=Marta;PARTSTAT=TENTATIVE:mailto:marta@sytue.test',
  'ATTENDEE;CN=Luis;PARTSTAT=ACCEPTED:mailto:LUIS@sytue.test',
  'END:VEVENT',
  'END:VCALENDAR',
].join('\r\n');

const MAIL = 'https://mail.sytue.eu/acme';

describe('a quién y cómo', () => {
  test('el organizador y los invitados, cada uno una vez y sin mí', () => {
    expect(destinatariosDe(ICS, 'Ana@sytue.test')).toEqual(['luis@sytue.test', 'marta@sytue.test']);
    expect(destinatariosDe(ICS, undefined)).toEqual([
      'luis@sytue.test',
      'ana@sytue.test',
      'marta@sytue.test',
    ]);
    expect(destinatariosDe(undefined, 'ana@sytue.test')).toEqual([]);
    const soloYo = ICS.replace(/^(ORGANIZER|ATTENDEE).*\r\n/gm, '').replace(
      'END:VEVENT',
      'ORGANIZER:mailto:ana@sytue.test\r\nEND:VEVENT',
    );
    expect(destinatariosDe(soloYo, 'ana@sytue.test')).toEqual([]);
  });

  test('el redactor de Mail con ellos y el título de asunto', () => {
    const u = new URL(enlaceEscribir(MAIL, ['luis@sytue.test', 'marta@sytue.test'], ' Revisión '));
    expect(`${u.origin}${u.pathname}`).toBe(`${MAIL}/`);
    expect(u.searchParams.get('action')).toBe('compose');
    expect(u.searchParams.get('to')).toBe('luis@sytue.test, marta@sytue.test');
    expect(u.searchParams.get('subject')).toBe('Revisión');
    expect(new URL(enlaceEscribir(MAIL, ['a@b.c'], '')).searchParams.has('subject')).toBe(false);
  });
});

const evento = {
  uid: 'producto',
  summary: 'Reunión de producto',
  start: '20261118T090000Z',
  end: '20261118T100000Z',
  ical: ICS,
} as GridEvent;

async function pintar(escribir?: string): Promise<void> {
  globalThis.fetch = (() =>
    Promise.resolve(new Response('{}', { status: 404 }))) as unknown as typeof fetch;
  await act(async () => {
    render(
      <EventPopover
        t={t}
        locale="es"
        event={evento}
        anchor={new DOMRect(10, 10, 100, 20)}
        accentColor="var(--color-accent)"
        onClose={() => {}}
        onEdit={() => {}}
        onDelete={() => {}}
        escribir={escribir}
      />,
      document.body,
    );
  });
}

const enlace = (): HTMLAnchorElement | undefined =>
  [...document.querySelectorAll<HTMLAnchorElement>('a')].find(
    (a) => a.textContent?.trim() === 'Escribir a las personas invitadas',
  );

test('el panel enlaza al redactor bajo la lista de invitados, en otra pestaña', async () => {
  const href = enlaceEscribir(MAIL, destinatariosDe(ICS, 'ana@sytue.test'), evento.summary);
  await pintar(href);
  const a = enlace();
  expect(a?.getAttribute('href')).toBe(href);
  expect(a?.getAttribute('target')).toBe('_blank');
  await pintar(undefined);
  expect(enlace()).toBeUndefined();
});

test('en la hoja del teléfono, también', async () => {
  globalThis.matchMedia = ((q: string) => ({
    matches: q.includes('48rem'),
    media: q,
    addEventListener() {},
    removeEventListener() {},
  })) as unknown as typeof matchMedia;
  await pintar(`${MAIL}/?action=compose&to=luis%40sytue.test`);
  expect(document.querySelector('[role="dialog"]')).not.toBeNull();
  expect(enlace()?.getAttribute('href')).toBe(`${MAIL}/?action=compose&to=luis%40sytue.test`);
});
