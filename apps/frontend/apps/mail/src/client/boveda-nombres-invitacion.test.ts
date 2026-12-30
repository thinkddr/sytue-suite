/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Con el correo en la bóveda: lo enviado lleva los nombres, un borrador los conserva al
 * reabrirlo, y una invitación de fuera se ve y se contesta. Ejecutar: `bun test`.
 */
import { afterEach, expect, mock, test } from 'bun:test';
import type { APIContext } from 'astro';

mock.module('../lib/session.js', () => ({
  getApiSession: () =>
    Promise.resolve({ accessToken: 't', user: { id: 'ada', name: 'Ada', email: 'ada@sytue.eu' } }),
}));
process.env.BASE_URL ??= '/mail/';
const { createPrivateMailApi } = await import('./privateMailApi.js');
const { POST } = await import('../pages/api/invitacion.js');
type Cliente = Parameters<typeof createPrivateMailApi>[0];

const ICS = [
  'BEGIN:VCALENDAR',
  'METHOD:REQUEST',
  'BEGIN:VEVENT',
  'UID:g-1@google.com',
  'SUMMARY:Revisión',
  'DTSTART:20261112T090000Z',
  'ORGANIZER;CN=Luis:mailto:luis@otro.example',
  'END:VEVENT',
  'END:VCALENDAR',
].join('\r\n');

const fetchReal = globalThis.fetch;
afterEach(() => {
  globalThis.fetch = fetchReal;
});

/** Lo que se pide a la red, y lo que contesta. */
function red(respuesta: unknown): { ruta: string; cuerpo: unknown }[] {
  const pedidas: { ruta: string; cuerpo: unknown }[] = [];
  globalThis.fetch = (async (url: string | URL | Request, init?: RequestInit) => {
    pedidas.push({
      ruta: new URL(String(url), 'https://mail.sytue.eu').pathname,
      cuerpo: JSON.parse(String(init?.body)),
    });
    return new Response(JSON.stringify(respuesta), {
      headers: { 'content-type': 'application/json' },
    });
  }) as unknown as typeof fetch;
  return pedidas;
}

const vista = (de: object) =>
  ({
    call: async () => ({ text: '', html: '', subject: 'Obra', attachments: [], ...de }),
  }) as unknown as Cliente;

// VISTO EN ROJO: ni `from_name` ni el nombre de quien va en CCO.
test('lo compuesto lleva el nombre de quien escribe y los de los destinatarios', async () => {
  let compuesto: Record<string, unknown> = {};
  const api = createPrivateMailApi(
    {
      compose: async (v: Record<string, unknown>) => {
        compuesto = v;
        throw new Error('basta');
      },
      call: async () => ({}),
      releaseBody: () => {},
    } as unknown as Cliente,
    'Ada Lovelace',
  );
  await api
    .sendEmail({
      to: [{ name: 'Prado, Luis', email: 'luis@obra.example' }],
      bcc: [{ name: 'Zoë', email: 'zoe@obra.example' }],
      subject: 'Obra',
      draftMailboxId: '',
    })
    .catch(() => {});
  expect(compuesto).toMatchObject({
    from_name: 'Ada Lovelace',
    to: ['"Prado, Luis" <luis@obra.example>'],
    bcc: ['"Zoë" <zoe@obra.example>'],
  });
});

test('un borrador se reabre con los nombres', async () => {
  const d = await createPrivateMailApi(
    vista({
      to: ['Luis@obra.example', 'ana@obra.example'],
      names: { 'luis@obra.example': 'Prado, Luis' },
    }),
  ).readDraft('b1');
  expect(d.to).toBe('"Prado, Luis" <Luis@obra.example>, ana@obra.example');
});

// VISTO EN ROJO: el cuerpo no traía `calendar`, y el lector no pintaba la tarjeta.
test('la invitación sale del mensaje descifrado, y contestarla la manda leída', async () => {
  const api = createPrivateMailApi(vista({ calendar: ICS }));
  expect((await api.getMessageBody('m1')).calendar).toBe(ICS);
  const pedidas = red({ uid: 'g-1', partstat: 'ACCEPTED', replySent: true });
  await api.responderInvitacion('m1', 'ACCEPTED');
  expect(pedidas).toEqual([
    { ruta: '/api/invitacion', cuerpo: { ics: ICS, partstat: 'ACCEPTED' } },
  ]);
});

test('el BFF pasa a Calendar la invitación leída, y solo una invitación', async () => {
  const contestar = (cuerpo: unknown) =>
    POST({
      request: new Request('https://mail.sytue.eu/mail/api/invitacion', {
        method: 'POST',
        body: JSON.stringify(cuerpo),
      }),
    } as unknown as APIContext) as Promise<Response>;
  const pedidas = red({ uid: 'g-1', partstat: 'ACCEPTED', reply_sent: true });
  expect((await contestar({ ics: ICS, partstat: 'ACCEPTED' })).status).toBe(200);
  expect(pedidas).toEqual([
    { ruta: '/api/v1/invitations/import', cuerpo: { ics: ICS, partstat: 'ACCEPTED' } },
  ]);
  expect((await contestar({ ics: 'BEGIN:VCALENDAR', partstat: 'ACCEPTED' })).status).toBe(404);
  expect((await contestar({ ics: ICS, partstat: 'QUIZÁ' })).status).toBe(400);
  expect((await contestar({ ics: 'X'.repeat(300_000), partstat: 'ACCEPTED' })).status).toBe(400);
  expect((await contestar({ partstat: 'ACCEPTED' })).status).toBe(400);
  expect(pedidas).toHaveLength(1);
});
