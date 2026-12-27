/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que el BFF lee de otros para la campana y para «Invitar», y lo que deja pasar al
 * guardar: la videollamada de un evento (solo si es una dirección web), las fichas de
 * Contactos y el CONFERENCE del formulario, que se perdía en cada guardado.
 */
import { afterEach, describe, expect, mock, test } from 'bun:test';
import type { APIContext } from 'astro';

mock.module('./session.js', () => ({
  getApiSession: () =>
    Promise.resolve({ accessToken: 't', user: { id: 'ana', email: 'ana@x.eu' } }),
}));

const conferencia = await import('../pages/api/conference.js');
const contactos = await import('../pages/api/contacts.js');
const evento = await import('../pages/api/event.js');
const notas = await import('../pages/api/notes.js');

const ENV_CLAVES = [
  'SYTUE_ROOMS_INTERNAL_URL',
  'SYTUE_ROOMS_API_URL',
  'SYTUE_ROOMS_PUBLIC_URL',
  'SYTUE_NOTES_INTERNAL_URL',
  'SYTUE_NOTES_API_URL',
  'PUBLIC_SYTUE_NOTES_BASE_URL',
] as const;

const fetchReal = globalThis.fetch;
const envOriginal = Object.fromEntries(ENV_CLAVES.map((k) => [k, process.env[k]]));

afterEach(() => {
  globalThis.fetch = fetchReal;
  for (const k of ENV_CLAVES) {
    if (envOriginal[k] === undefined) delete process.env[k];
    else process.env[k] = envOriginal[k];
  }
});

function servicio(estado: number, cuerpo: unknown): string[] {
  const pedidas: string[] = [];
  globalThis.fetch = (async (url: string | URL | Request, init?: RequestInit) => {
    pedidas.push(`${init?.method ?? 'GET'} ${String(url)} ${String(init?.body ?? '')}`.trim());
    return new Response(JSON.stringify(cuerpo), {
      status: estado,
      headers: { 'content-type': 'application/json' },
    });
  }) as typeof fetch;
  return pedidas;
}
const pedir = (ruta: { GET: unknown }, query: string): Promise<Response> =>
  (ruta.GET as (c: APIContext) => Promise<Response>)({
    url: new URL(`https://calendar.sytue.eu/api?${query}`),
  } as APIContext);

describe('GET /api/conference', () => {
  test('la dirección de la videollamada del evento', async () => {
    const pedidas = servicio(200, { conference_url: 'https://rooms.sytue.eu/?rooms=1' });
    const res = await pedir(conferencia, 'event=e%2F1');
    expect(await res.json()).toEqual({ url: 'https://rooms.sytue.eu/?rooms=1' });
    expect(pedidas[0]).toContain('/events/e%2F1');
  });

  test('sin videollamada, borrado o con algo que no es una web: nada que abrir', async () => {
    servicio(200, {});
    expect(await (await pedir(conferencia, 'event=e1')).json()).toEqual({ url: '' });
    servicio(404, {});
    expect(await (await pedir(conferencia, 'event=e1')).json()).toEqual({ url: '' });
    servicio(200, { conference_url: 'javascript:alert(1)' });
    expect(await (await pedir(conferencia, 'event=e1')).json()).toEqual({ url: '' });
    expect((await pedir(conferencia, '')).status).toBe(400);
  });
});

describe('POST /api/conference (URL interna de Rooms)', () => {
  const crearSala = (): Promise<Response> =>
    conferencia.POST({
      request: new Request('https://calendar.sytue.eu/api/conference', {
        method: 'POST',
        body: JSON.stringify({ uid: 'ev-1', title: 'Reunión' }),
      }),
    } as unknown as APIContext) as Promise<Response>;

  test('prefiere SYTUE_ROOMS_INTERNAL_URL para pedir la sala y devuelve el enlace público', async () => {
    process.env.SYTUE_ROOMS_INTERNAL_URL = 'http://sytue-rooms.sytue.svc.cluster.local/';
    process.env.SYTUE_ROOMS_API_URL = 'https://rooms.staging.sytue.eu';
    process.env.SYTUE_ROOMS_PUBLIC_URL = 'https://rooms.staging.sytue.eu';
    const pedidas = servicio(200, { id: 'r1', link_key: 'k1' });

    const res = await crearSala();
    expect(res.status).toBe(200);
    expect(pedidas[0]).toStartWith(
      'POST http://sytue-rooms.sytue.svc.cluster.local/api/v1/rooms/from-source ',
    );
    expect(await res.json()).toEqual({
      url: 'https://rooms.staging.sytue.eu/?rooms=r1&clave=k1',
    });
  });

  test('sin interna, cae a SYTUE_ROOMS_API_URL y después a https://rooms.sytue.eu', async () => {
    delete process.env.SYTUE_ROOMS_INTERNAL_URL;
    process.env.SYTUE_ROOMS_API_URL = 'https://rooms.staging.sytue.eu/';
    let pedidas = servicio(200, { id: 'r2', link_key: '' });
    await crearSala();
    expect(pedidas[0]).toStartWith('POST https://rooms.staging.sytue.eu/api/v1/rooms/from-source ');

    delete process.env.SYTUE_ROOMS_API_URL;
    pedidas = servicio(200, { id: 'r3', link_key: '' });
    await crearSala();
    expect(pedidas[0]).toStartWith('POST https://rooms.sytue.eu/api/v1/rooms/from-source ');
  });
});

describe('GET /api/notes (URL interna de Notepads)', () => {
  const pedirNotas = (query = 'event=uid-1', org?: string): Promise<Response> =>
    notas.GET({
      request: new Request(`https://calendar.sytue.eu/api/notes?${query}`),
      locals: org ? { org } : {},
    } as unknown as APIContext) as Promise<Response>;

  test('prefiere SYTUE_NOTES_INTERNAL_URL y conserva PUBLIC_SYTUE_NOTES_BASE_URL para notesUrl', async () => {
    process.env.SYTUE_NOTES_INTERNAL_URL = 'http://sytue-notes.sytue.svc.cluster.local';
    process.env.SYTUE_NOTES_API_URL = 'https://notes.staging.sytue.eu';
    process.env.PUBLIC_SYTUE_NOTES_BASE_URL = 'https://notes.staging.sytue.eu';
    const pedidas = servicio(200, {
      notes: [{ id: 'n1', notebook_id: 'nb1', title: 'Acta', content_cipher: '' }],
    });

    const res = await pedirNotas('event=uid-1');
    expect(res.status).toBe(200);
    expect(pedidas[0]).toStartWith('GET http://sytue-notes.sytue.svc.cluster.local/api/v1/');
    expect(await res.json()).toEqual({
      notes: [{ id: 'n1', notebook_id: 'nb1', title: 'Acta', encrypted: false }],
      notesUrl: 'https://notes.staging.sytue.eu/notes/',
    });
  });

  test('sin interna, cae a SYTUE_NOTES_API_URL, luego a PUBLIC_SYTUE_NOTES_BASE_URL y sin ninguna degrada', async () => {
    delete process.env.SYTUE_NOTES_INTERNAL_URL;
    process.env.SYTUE_NOTES_API_URL = 'https://notes.api.example';
    process.env.PUBLIC_SYTUE_NOTES_BASE_URL = 'https://notes.pub.example';
    let pedidas = servicio(200, { notes: [] });
    await pedirNotas();
    expect(pedidas[0]).toStartWith('GET https://notes.api.example/api/v1/');

    delete process.env.SYTUE_NOTES_API_URL;
    pedidas = servicio(200, { notes: [] });
    await pedirNotas();
    expect(pedidas[0]).toStartWith('GET https://notes.pub.example/api/v1/');

    delete process.env.PUBLIC_SYTUE_NOTES_BASE_URL;
    pedidas = servicio(200, { notes: [] });
    const res = await pedirNotas();
    expect(pedidas).toHaveLength(0);
    expect(await res.json()).toEqual({ notes: [], notesUrl: null });
  });
});

describe('GET /api/contacts', () => {
  test('una entrada por correo, la principal delante y sin repetir', async () => {
    servicio(200, {
      contacts: [
        {
          formatted_name: 'Ana',
          emails: [{ email: 'a2@x.eu' }, { email: 'a@x.eu', is_primary: true }],
        },
        { formatted_name: 'Otra Ana', emails: [{ email: 'A@x.eu' }] },
      ],
    });
    expect(await (await pedir(contactos, 'q=an')).json()).toEqual({
      contacts: [
        { name: 'Ana', email: 'a@x.eu' },
        { name: 'Ana', email: 'a2@x.eu' },
      ],
    });
  });

  test('con una letra no pregunta, y si Contactos falla no hay sugerencias', async () => {
    const pedidas = servicio(500, {});
    expect(await (await pedir(contactos, 'q=a')).json()).toEqual({ contacts: [] });
    expect(pedidas).toHaveLength(0);
    expect(await (await pedir(contactos, 'q=an')).json()).toEqual({ contacts: [] });
  });
});

test('guardar escribe la videollamada, y admite un evento sin título', async () => {
  const pedidas = servicio(201, {});
  const guardar = (eventInput: object): Promise<Response> =>
    evento.POST({
      request: new Request('https://calendar.sytue.eu/api/event', {
        method: 'POST',
        body: JSON.stringify({ calendarUrl: '/dav/calendars/x/', eventInput }),
      }),
    } as unknown as APIContext) as Promise<Response>;
  const base = { start: '2026-11-11T09:00', end: '2026-11-11T10:00' };
  const res = await guardar({ ...base, summary: '', conferenceUrl: 'https://rooms.sytue.eu/a' });
  expect(res.status).toBe(200);
  expect(pedidas.at(-1)).toContain('CONFERENCE;');
  expect(pedidas.at(-1)).toContain('https://rooms.sytue.eu/a');
  expect((await guardar(base)).status).toBe(400);
});
