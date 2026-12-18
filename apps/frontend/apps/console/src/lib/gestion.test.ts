/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La lógica pura de las herramientas de gestión: el CSV del directorio (que se abre
 * en una hoja de cálculo), el tope de «seleccionar las visibles», los fallos de un
 * lote, el filtro de dispositivos y los rangos rápidos de la auditoría.
 */
import { expect, test } from 'bun:test';
import {
  conSegundoFactor,
  csvDirectorio,
  diasParaRestaurar,
  fallosDelLote,
  filtrarDispositivos,
  MAX_LOTE,
  peticionDeSoltar,
  personasConFuentes,
  rechazoDeSoltar,
  productosPorResultado,
  rangoRapido,
  resultadosDeSoltar,
  resumenDeSalida,
  seleccionarVisibles,
} from './gestion.js';
import type { Device } from './types.js';

// `csvCell` vive en audit-siem.ts, módulo de servidor que lee su configuración al
// importarse: el entorno mínimo antes, como en audit-siem.test.ts.
process.env.SYTUE_OIDC_ISSUER ??= 'https://id.ejemplo';
process.env.SYTUE_OIDC_CLIENT_ID ??= 'sytue-console';
process.env.SYTUE_OIDC_CLIENT_SECRET ??= 'secreto-de-prueba';
process.env.SYTUE_OIDC_REDIRECT_URI ??= 'https://admin.ejemplo/auth/callback';
process.env.SYTUE_OIDC_POST_LOGOUT_URI ??= 'https://www.ejemplo/';
process.env.SYTUE_SESSION_SECRET ??= 'x'.repeat(32);
const { csvCell } = await import('./audit-siem.js');

test('el CSV del directorio neutraliza fórmulas y entrecomilla lo que lo necesita', () => {
  const csv = csvDirectorio(
    [
      {
        email: 'ana@acme.test',
        name: '=HYPERLINK("http://malo")',
        role: 'admin',
        status: 'active',
        mfa_enabled: true,
        email_verified: false,
        department: 'Ventas, Norte',
        created_at: '2026-01-01T00:00:00Z',
      },
    ],
    csvCell,
  );
  const [cabecera, fila] = csv.trimEnd().split('\r\n');
  expect(cabecera).toBe(
    'email,name,role,status,mfa,email_verified,department,title,location,created_at',
  );
  // La celda que empieza por «=» sale como texto, nunca como fórmula.
  expect(fila).toContain(`"'=HYPERLINK(""http://malo"")"`);
  expect(fila).toContain('"Ventas, Norte"');
  expect(fila).toContain(',yes,no,');
});

test('seleccionar las visibles se queda en el tope del servicio y lo dice', () => {
  const ids = Array.from({ length: MAX_LOTE + 5 }, (_, i) => `u${i}`);
  const r = seleccionarVisibles(ids);
  expect(r.ids.size).toBe(MAX_LOTE);
  expect(r.recortado).toBe(true);
  expect(seleccionarVisibles(['a', 'b']).recortado).toBe(false);
});

test('los fallos de un lote son los que no salieron bien', () => {
  expect(
    fallosDelLote([
      { id: 'a', ok: true },
      { id: 'b', ok: false, code: 'last_owner' },
    ]),
  ).toEqual([{ id: 'b', ok: false, code: 'last_owner' }]);
  expect(fallosDelLote(undefined)).toEqual([]);
});

test('dispositivos: busca sin acentos en persona, equipo e IP, y filtra por confianza', () => {
  const d = (p: Partial<Device>): Device =>
    ({ id: p.id ?? 'x', name: '', trusted: false, userAgent: '', lastSeen: '', ...p }) as Device;
  const lista = [
    d({ id: '1', userName: 'Martín', name: 'Portátil', trusted: true }),
    d({ id: '2', userEmail: 'eva@acme.test', lastIp: '10.0.0.7' }),
  ];
  expect(filtrarDispositivos(lista, 'martin', '').map((x) => x.id)).toEqual(['1']);
  expect(filtrarDispositivos(lista, '10.0.0', '').map((x) => x.id)).toEqual(['2']);
  expect(filtrarDispositivos(lista, '', 'untrusted').map((x) => x.id)).toEqual(['2']);
  expect(filtrarDispositivos(lista, '', '')).toBe(lista);
});

test('rangos rápidos en hora local y días para restaurar', () => {
  const ahora = new Date(2026, 10, 25, 9, 30);
  expect(rangoRapido(0, ahora)).toEqual({ since: '2026-11-25', until: '2026-11-25' });
  expect(rangoRapido(7, ahora)).toEqual({ since: '2026-11-18', until: '2026-11-25' });
  // Cruza el cambio de mes.
  expect(rangoRapido(30, ahora).since).toBe('2026-10-26');

  const t = Date.parse('2026-11-25T00:00:00Z');
  expect(diasParaRestaurar('2026-11-27T00:00:00Z', t)).toBe(2);
  expect(diasParaRestaurar('2026-11-24T00:00:00Z', t)).toBe(0);
  expect(conSegundoFactor(['pwd', 'otp'])).toBe(true);
  expect(conSegundoFactor(['pwd'])).toBe(false);
});

// VISTO EN ROJO (2026-12-13): con `releasable: Boolean(f.releasable)`, Drive con
// «'true'» salía como casilla.
test('fuentes retenidas: solo se ofrece lo que Sytue ID dice que se puede soltar', () => {
  const personas = personasConFuentes([
    {
      subject: 'u1',
      name: 'Ana',
      situation: 'restorable',
      sources: [
        { product: 'calendar', epoch: 'e1', mode: 'frozen', releasable: true },
        // `releasable` que no es `true` no es una casilla: luego saldría `not_releasable`.
        { product: 'drive', epoch: 'e2', mode: 'private', releasable: 'true' },
        { product: 'notes', mode: 'frozen', releasable: true },
      ],
    },
    { subject: '', sources: [{ product: 'docs', epoch: 'e3', releasable: true }] },
    { subject: 'u2', sources: [] },
    'basura',
  ]);
  expect(personas).toHaveLength(1);
  const [ana] = personas;
  expect(ana?.situation).toBe('restorable');
  expect(ana?.sources.map((f) => [f.product, f.releasable])).toEqual([
    ['calendar', true],
    ['drive', false],
  ]);
  expect(personasConFuentes({ people: [] })).toEqual([]);
  expect(
    personasConFuentes([{ subject: 'u3', sources: [{ product: 'x', epoch: 'e' }] }])[0]?.situation,
  ).toBe('unknown');
});

// VISTO EN ROJO (2026-12-13): sin mirar `releasable`, el Hub marcado entraba en la
// petición.
test('soltar: la petición lleva lo marcado que se puede soltar, con su época y la casilla', () => {
  const persona = personasConFuentes([
    {
      subject: 'u1',
      situation: 'closed',
      sources: [
        { product: 'calendar', epoch: 'e1', releasable: true },
        { product: 'hub', epoch: 'e2', releasable: false },
        { product: 'calendar', epoch: 'e9', releasable: true },
      ],
    },
  ])[0];
  if (!persona) throw new Error('sin persona');
  expect(peticionDeSoltar(persona, new Set(['calendar', 'hub']))).toEqual({
    subject: 'u1',
    items: [{ product: 'calendar', epoch: 'e1' }],
    discard_private_writes: true,
  });
  // Lo que no se puede soltar no se pide aunque llegue marcado, y sin nada, nada.
  expect(peticionDeSoltar(persona, new Set(['hub']))).toBeNull();
  expect(peticionDeSoltar(persona, new Set())).toBeNull();
});

// VISTO EN ROJO (2026-12-13): pasando el resultado tal cual, «liberado» no salía como
// `error`.
test('soltar: un resultado que no se reconoce no se da por soltado', () => {
  const r = resultadosDeSoltar([
    { product: 'calendar', result: 'released', epoch: 'e1' },
    { product: 'notes', result: 'stale', epoch: 'e2' },
    { product: 'drive', result: 'liberado' },
    { product: 'docs' },
    { result: 'released' },
  ]);
  expect(r).toEqual([
    { product: 'calendar', result: 'released', epoch: 'e1' },
    { product: 'notes', result: 'stale' },
    { product: 'drive', result: 'error' },
    { product: 'docs', result: 'error' },
  ]);
  expect(productosPorResultado(r)).toEqual({
    released: ['calendar'],
    stale: ['notes'],
    not_releasable: [],
    merging: [],
    error: ['drive', 'docs'],
  });
  expect(resultadosDeSoltar(null)).toEqual([]);
});

// Con la organización en plena fusión, Sytue ID contesta `merging` por producto: no se
// soltó nada y basta con repetirlo cuando acabe. No es `error` («no se pudo soltar»).
//
// VISTO EN ROJO (2026-12-14): sin `merging` entre los resultados, salía `error`
// («Expected: "merging", Received: "error"»).
test('soltar: durante una fusión no es un fallo, es esperar', () => {
  const r = resultadosDeSoltar([
    { product: 'docs', result: 'merging', epoch: 'e1' },
    { product: 'calendar', result: 'released', epoch: 'e2' },
  ]);
  expect(r[0]?.result).toBe('merging');
  expect(r[0]?.epoch).toBeUndefined();
  expect(productosPorResultado(r)).toEqual({
    released: ['calendar'],
    stale: [],
    not_releasable: [],
    merging: ['docs'],
    error: [],
  });
});

// VISTO EN ROJO (2026-12-13): sin un caso para `retained_source_owner_only`, el 403 de
// un admin con lo de un owner salía como el fallo genérico («no terminó de soltarse»),
// que da a entender que algo pudo soltarse.
test('soltar: cada rechazo de Sytue ID dice lo que pasó', () => {
  expect(rechazoDeSoltar(404, undefined)).toBe('nada');
  expect(rechazoDeSoltar(409, 'retained_source_not_releasable')).toBe('esMiembro');
  expect(rechazoDeSoltar(403, 'retained_source_owner_only')).toBe('noSoltable');
  expect(rechazoDeSoltar(409, 'retained_source_release_disabled')).toBe('noSoltable');
  expect(rechazoDeSoltar(500, undefined)).toBe('fallo');
  expect(rechazoDeSoltar(403, 'forbidden')).toBe('fallo');
});

// La salida de un ex miembro (D6): se lee solo si dice algo cierto, y la pantalla
// cuenta los días enteros desde que se le quitó y promete la vuelta sin pérdidas
// solo mientras dura la gracia (en el instante en que acaba, ya no).
//
// VISTO EN ROJO (2026-12-13): sin leer `departure`, la salida no llegaba a la
// pantalla; y comparando la gracia con >=, en el instante en que acaba se seguía
// prometiendo la vuelta.
test('soltar: la salida de un ex miembro y lo que dura su gracia', () => {
  const [ana, bea, sinFecha, rota] = personasConFuentes([
    {
      subject: 'u1',
      situation: 'former_member',
      sources: [{ product: 'calendar', epoch: 'e1', releasable: true }],
      departure: { at: '2026-12-10T12:00:00Z', grace_until: '2027-01-09T12:00:00Z' },
    },
    {
      subject: 'u2',
      situation: 'former_member',
      sources: [{ product: 'calendar', epoch: 'e2', releasable: true }],
      departure: { before: '2026-12-01T00:00:00Z', grace_until: '2026-12-31T00:00:00Z' },
    },
    {
      subject: 'u3',
      situation: 'former_member',
      sources: [{ product: 'calendar', epoch: 'e3', releasable: true }],
      departure: { grace_until: '2026-12-31T00:00:00Z' },
    },
    {
      subject: 'u4',
      situation: 'former_member',
      sources: [{ product: 'calendar', epoch: 'e4', releasable: true }],
      departure: { at: 'ayer', grace_until: 'mañana' },
    },
  ]);
  expect(ana?.departure).toEqual({
    at: '2026-12-10T12:00:00Z',
    grace_until: '2027-01-09T12:00:00Z',
  });
  expect(bea?.departure).toEqual({
    before: '2026-12-01T00:00:00Z',
    grace_until: '2026-12-31T00:00:00Z',
  });
  expect(sinFecha?.departure).toBeUndefined();
  expect(rota?.departure).toBeUndefined();

  const ahora = Date.parse('2026-12-13T11:00:00Z');
  expect(resumenDeSalida(ana!.departure!, ahora)).toEqual({
    salio: { dias: 2 },
    graciaHasta: '2027-01-09T12:00:00Z',
  });
  expect(resumenDeSalida(bea!.departure!, ahora)).toEqual({
    salio: { antesDe: '2026-12-01T00:00:00Z' },
    graciaHasta: '2026-12-31T00:00:00Z',
  });
  // Justo al acabar la gracia ya no se promete nada.
  expect(resumenDeSalida(ana!.departure!, Date.parse('2027-01-09T12:00:00Z'))).toEqual({
    salio: { dias: 30 },
  });
});
