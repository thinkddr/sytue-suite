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
  muertasDelInforme,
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
// VISTO EN ROJO (2026-12-13): con la ayuda anterior, que lo achacaba solo al
// producto y callaba que a la persona le puede quedar otra cosa que bloquea (su
// estado en la otra organización), que es por lo que Sytue ID deja de prometerlo.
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
  expect(fuente?.queHacer).toContain('no se puede asegurar que soltarla desbloquee la fusión');
  expect(fuente?.queHacer).toContain('su estado en la otra organización');
  expect(fuente?.queHacer.toLowerCase()).not.toContain('pide');
});

// VISTO EN ROJO (2026-12-07): interpolando el detalle en vez del servicio salía
// «dial tcp: refused: …»; y sin codificar la consulta, «a b» viajaba con el espacio.
test('lo que no se pudo comprobar sale por servicio y la ruta lleva las dos organizaciones', () => {
  expect(problemasDelInforme(informe, t)).toEqual([
    'hub: no se ha podido conectar para comprobarlo. Suele ser pasajero: vuelve a intentarlo en un momento.',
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
  expect(choque?.queHacer).toContain('pararía la fusión a mitad');
  expect(choque?.queHacer).toContain('se arregla en ese servicio');
  expect(fuente?.cuantos).toBe(
    '3 personas — 1 tiene la cuenta dada de baja pero aún restaurable: no puede actuar mientras siga de baja, pero quien administra su organización puede restaurarla dentro del plazo — 1 no es una cuenta de Sytue ID, así que nadie puede liberarlo desde una cuenta',
  );
  expect(fuente?.queHacer).toContain('esta línea deja de bloquear la fusión');
  expect(fuente?.queHacer.toLowerCase()).not.toContain('pide');
  expect(origen?.queHacer).toContain('no se puede asegurar que soltarla desbloquee la fusión');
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

// Segunda revisión de D2 (2026-12-07). VISTO EN ROJO (2026-12-13): sin el tipo
// `rechazo`, lo que el gancho de un servicio rechaza salía como «Datos ligados a la
// organización» y sin su motivo; y los problemas que no se pasan solos
// (`error_persistente`, `clave_no_comprobable`, `sin_politica`) caían en «la
// comprobación ha fallado», bajo una cabecera que mandaba a todos volver a intentarlo.
test('el rechazo de un servicio dice su motivo, y cada problema dice si reintentar sirve', () => {
  const [rechazo] = lineasDelInforme(
    {
      ok: false,
      problems: [],
      blockers: [
        {
          org: 'source',
          service: 'cloud',
          product: 'cloud',
          kind: 'rechazo',
          people: 0,
          gone: 0,
          rows: 1,
          detail: 'las dos organizaciones tienen facturación propia',
          tables: ['billing_accounts'],
        },
      ],
    },
    t,
  );
  expect(rechazo?.titulo).toBe('Origen · cloud · El servicio no sabe juntarlo así');
  expect(rechazo?.queHacer).toContain('«las dos organizaciones tienen facturación propia»');
  expect(rechazo?.queHacer).toContain('en ese servicio');

  const lineas = problemasDelInforme(
    {
      ok: false,
      blockers: [],
      problems: [
        { service: 'hub', kind: 'error', detail: 'timeout' },
        { service: 'mail', kind: 'error_persistente', detail: 'relation x does not exist' },
        { service: 'drive', kind: 'sin_politica', detail: 'quotas' },
        { service: 'rooms', kind: 'clave_no_comprobable', detail: 'ix (lower(tenant))' },
      ],
    },
    t,
  );
  const [pasajero, persistente, sinPolitica, clave] = lineas;
  expect(pasajero).toContain('vuelve a intentarlo');
  for (const l of [persistente, sinPolitica, clave]) {
    expect(l).toContain('reintentar no lo cambia');
    expect(l).not.toContain('vuelve a intentarlo');
  }
  expect(clave).toStartWith('rooms: ');
  expect(new Set(lineas).size).toBe(4);
  expect(t('platform.merge.unverified.hint')).not.toContain('vuelve a intentarlo');
});

// VISTO EN ROJO (2026-12-13): decía «Se vuelve a comprobar antes de mover nada», y una
// fila que nace mientras se mueve no la ve ninguna comprobación previa; lo que la
// cubre es que la fusión se pare sin perder nada y se pueda reanudar.
//
// Tercera revisión de D2. VISTO EN ROJO (2026-12-13): prometía que la fusión parada
// siempre se puede reanudar, y una clave repetida que nace durante la fusión y que
// ningún gancho sabe juntar vuelve a chocar en cada reanudación.
test('lo que se dice de una fusión soportada no promete más de lo que se hace', () => {
  const s = t('platform.merge.supported');
  expect(s).not.toContain('antes de mover nada');
  expect(s).toContain('se para');
  expect(s).toContain('reanudar');
  expect(s).toContain('reanudar no lo arregla');
  expect(s).toContain('en la base de ese servicio');
});

// Tercera revisión de D2. VISTO EN ROJO (2026-12-13): sin el tipo `tras_rechazo`,
// las claves repetidas de un servicio que se ha negado salían como «no se ha podido
// comprobar», sin decir que se verán una vez resuelto el rechazo.
test('las claves que chocaban antes de un rechazo se dicen aparte', () => {
  const [linea] = problemasDelInforme(
    {
      ok: false,
      blockers: [],
      problems: [
        {
          service: 'cloud',
          kind: 'tras_rechazo',
          detail: 'organizations (organizations_tenant_key)',
        },
      ],
    },
    t,
  );
  expect(linea).toStartWith('cloud: ');
  expect(linea).toContain('se ha negado antes');
  expect(linea).toContain('resuelto su rechazo');
});

// VISTO EN ROJO (2026-12-13): con `queHacer` mirando solo el tipo, la copia del
// destino decía que la fusión la borra, que es justo lo que no hace; y sin `?? []`,
// el informe de un Sytue ID anterior a la tanda 2 rompía la ventana.
test('lo que no bloquea dice de quién es y qué le pasará, y un informe sin ello no falla', () => {
  const [origen, destino, entrada] = muertasDelInforme(
    {
      ok: true,
      blockers: [],
      problems: [],
      dead: [
        {
          org: 'source',
          service: 'notes',
          product: 'notes',
          kind: 'copia',
          people: 2,
          rows: 5,
          purge: true,
          tables: ['notes_private_storage_snapshot'],
        },
        {
          org: 'target',
          service: 'docs',
          product: 'sheets',
          kind: 'copia',
          people: 1,
          rows: 1,
          purge: false,
          tables: ['sheets_private_storage_snapshot'],
        },
        {
          org: 'source',
          service: 'hub',
          product: 'hub',
          kind: 'entrada',
          people: 0,
          rows: 3,
          purge: false,
          tables: ['private_ingress_key_plans'],
        },
      ],
    },
    t,
  );
  expect(origen?.titulo).toBe('Origen · notes · Copias retenidas de una fuente privada');
  expect(origen?.cuantos).toBe('2 personas');
  expect(origen?.queHacer).toContain('La fusión las borra');
  expect(destino?.titulo).toBe('Destino · docs (sheets) · Copias retenidas de una fuente privada');
  expect(destino?.queHacer).toContain('se quedan donde están');
  expect(destino?.queHacer).not.toContain('borra');
  expect(entrada?.titulo).toBe('Origen · hub · Entrada privada cifrada');
  expect(entrada?.cuantos).toBe('3 registros');
  expect(entrada?.queHacer).toContain('se quedan donde están');
  expect(muertasDelInforme({ ok: true, blockers: [], problems: [] }, t)).toEqual([]);
});

// VISTO EN ROJO (2026-12-14): sin el tipo `retencion`, lo muerto que conserva una
// retención legal salía como «Datos ligados a la organización» y con el qué hacer de
// lo que el motor no sabe mover, que no dice que hay que esperar a que se levante.
test('lo que conserva una retención legal sale con su tipo y qué hacer', () => {
  const [retenida] = lineasDelInforme(
    {
      ok: false,
      problems: [],
      blockers: [
        {
          org: 'source',
          service: 'notes',
          product: 'notes',
          kind: 'retencion',
          people: 1,
          gone: 1,
          rows: 2,
          tables: ['notes_private_storage_snapshot'],
        },
      ],
    },
    t,
  );
  expect(retenida?.titulo).toBe(
    'Origen · notes · Copias que ya no lee nadie, conservadas por una retención legal',
  );
  expect(retenida?.queHacer).toContain('hasta que quien la puso la levante');
});
