/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El informe de D2 en la ventana de fusión. Lo que se vigila es lo que el dueño
 * pidió y lo que sería fácil perder sin que nada fallara: que no salga ningún
 * nombre, que quien ya no tiene cuenta salga aparte y que a nadie se le diga que
 * suelte su fuente para desbloquear algo que soltar no desbloquea.
 *
 * Ejecutar: `bun test`.
 */
import { expect, test } from 'bun:test';
import {
  estadoDelInforme,
  lineasDelInforme,
  motivoDeAprobacion,
  problemasDelInforme,
  rutaDelInforme,
} from './fusion.js';
import type { InformeDeFusion } from './fusion.js';

const { useT: traductor } = await import('../i18n/index.js');
const t = traductor('es');

const informe: InformeDeFusion = {
  ok: false,
  blockers: [
    {
      org: 'source',
      service: 'notes',
      product: 'notes',
      kind: 'copia',
      people: 3,
      gone: 1,
      rows: 7,
      tables: ['notes_private_storage_snapshot'],
    },
    {
      org: 'target',
      service: 'drive',
      product: 'mail',
      kind: 'boveda',
      people: 1,
      gone: 0,
      rows: 2,
      tables: ['pq_vaults'],
    },
    {
      org: 'source',
      service: 'docs',
      product: 'docs',
      kind: 'documentos',
      people: 0,
      gone: 0,
      rows: 4,
      tables: ['resource_e2e_keys'],
    },
    {
      org: 'source',
      service: 'cast',
      product: 'cast',
      kind: 'algo_nuevo',
      people: 2,
      gone: 0,
      rows: 2,
      tables: ['cast_x'],
    },
  ],
  problems: [{ service: 'hub', kind: 'sin_conexion', detail: 'dial tcp: refused' }],
};

// VISTO EN ROJO (2026-12-07): sin la línea aparte de quien no tiene cuenta, la de
// notes decía solo «3 personas»; y sin llevar el tipo desconocido a `otro`, la de
// cast acababa en «undefined».
test('cada línea dice organización, servicio, tipo y cuántos, y separa a quien ya no tiene cuenta', () => {
  const [notes, drive, docs, cast] = lineasDelInforme(informe, t);
  expect(notes?.titulo).toBe('Origen · notes · Copias retenidas de una fuente privada');
  expect(notes?.cuantos).toBe(
    '3 personas — 1 ya no tiene cuenta y no puede liberar nada, así que bloquea hasta que Sytue sepa retirarlo',
  );
  expect(drive?.titulo).toBe('Destino · drive (mail) · Bóveda cifrada');
  expect(drive?.cuantos).toBe('1 persona');
  expect(docs?.cuantos).toBe('4 registros');
  expect(cast?.titulo).toBe('Origen · cast · Datos ligados a la organización');
});

// VISTO EN ROJO (2026-12-07): con la ayuda de «fuente» diciendo «Pide a cada persona
// que la suelte.», el texto empujaba a soltar para nada.
test('ninguna ayuda manda soltar la fuente para desbloquear la fusión', () => {
  const fuente = lineasDelInforme(
    {
      ok: false,
      problems: [],
      blockers: [
        {
          org: 'source',
          service: 'mail',
          product: 'mail',
          kind: 'fuente',
          people: 1,
          gone: 0,
          rows: 1,
          tables: ['mail_private_storage_states'],
        },
      ],
    },
    t,
  )[0];
  expect(fuente?.queHacer).toContain('soltarla no desbloquea la fusión');
  expect(fuente?.queHacer.toLowerCase()).not.toContain('pide');
});

// VISTO EN ROJO (2026-12-07): interpolando el detalle en vez del servicio salía
// «dial tcp: refused: …»; y sin codificar la consulta, «a b» viajaba con el espacio.
test('lo que no se pudo comprobar sale por servicio y la ruta lleva las dos organizaciones', () => {
  expect(problemasDelInforme(informe, t)).toEqual([
    'hub: no se ha podido conectar para comprobarlo',
  ]);
  expect(rutaDelInforme('a b', 'c')).toBe('/merges/preflight?source_org_id=a+b&target_org_id=c');
});

// VISTO EN ROJO (2026-12-07): sin el tipo `choque`, la clave repetida salía como
// «Datos ligados a la organización»; contando toda baja como ida, la restaurable y
// el `sub` externo no salían aparte; y sin mirar `releasable`, la fuente del destino
// de Notes decía que soltarla no desbloquea, que ahí es falso.
test('el choque, las bajas restaurables, lo externo y la fuente que se puede soltar salen como son', () => {
  const [choque, fuente, origen] = lineasDelInforme(
    {
      ok: false,
      problems: [],
      blockers: [
        {
          org: 'source',
          service: 'syphotos',
          product: 'syphotos',
          kind: 'choque',
          people: 0,
          gone: 0,
          rows: 1,
          tables: ['org_settings (org_settings_pkey)'],
        },
        {
          org: 'target',
          service: 'notes',
          product: 'notes',
          kind: 'fuente',
          people: 3,
          gone: 0,
          restorable: 1,
          external: 1,
          releasable: true,
          rows: 3,
          tables: ['notes_private_storage_states'],
        },
        {
          org: 'source',
          service: 'notes',
          product: 'notes',
          kind: 'fuente',
          people: 1,
          gone: 0,
          releasable: false,
          rows: 1,
          tables: ['notes_private_storage_states'],
        },
      ],
    },
    t,
  );
  expect(choque?.titulo).toBe('Origen · syphotos · Clave repetida en las dos organizaciones');
  expect(choque?.queHacer).toContain('fallaría a mitad de la fusión');
  expect(fuente?.cuantos).toBe(
    '3 personas — 1 tiene la cuenta dada de baja pero aún restaurable: no puede actuar mientras siga de baja, pero quien administra su organización puede restaurarla dentro del plazo — 1 no es una cuenta de Sytue ID, así que nadie puede liberarlo desde una cuenta',
  );
  expect(fuente?.queHacer).toContain('esta línea deja de bloquear la fusión');
  expect(fuente?.queHacer.toLowerCase()).not.toContain('pide');
  expect(origen?.queHacer).toContain('soltarla no desbloquea la fusión');
});

// VISTO EN ROJO (2026-12-07): mirando solo `ok`, un informe sin bloqueos y con un
// servicio sin contestar se titulaba «no está soportada».
test('lo que no se pudo comprobar no se titula como no soportado', () => {
  expect(estadoDelInforme(informe)).toBe('blocked');
  expect(
    estadoDelInforme({
      ok: false,
      blockers: [],
      problems: [{ service: 'hub', kind: 'sin_conexion', detail: '' }],
    }),
  ).toBe('unverified');
  expect(estadoDelInforme({ ok: true, blockers: [], problems: [] })).toBe('ok');
});

// VISTO EN ROJO (2026-12-07): sin traducir los códigos de fusión, el panel de
// solicitudes enseñaba el respaldo en inglés de Sytue ID.
test('al aprobar, el motivo de una fusión que no se puede dice que la solicitud sigue', () => {
  expect(
    motivoDeAprobacion({ code: 'merge_blocked', params: { services: 'notes, drive' } }, t),
  ).toBe(
    'Esta fusión no se puede hacer ahora: notes, drive tienen datos que esta versión no sabe mover. La solicitud sigue pendiente: no se ha aprobado ni movido nada.',
  );
  expect(motivoDeAprobacion({ code: 'merge_check_failed' }, t)).toContain('sigue pendiente');
  expect(motivoDeAprobacion({ code: 'same_person', message: 'x' }, t)).toBeUndefined();
});
