/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La lógica sin pantalla de las herramientas nuevas de la consola.
 */
import { afterEach, describe, expect, test } from 'bun:test';
import { aCsv } from '@sytue/config/csv';
import { estadoSeguridad, type FuentesSeguridad } from './estado-seguridad.js';
import { sinUsoDesde } from './gestion.js';
import { leerAtributos, MAX_IMPORTADAS, planDeAtributos } from './importar-atributos.js';
import { usosDeGrupo } from './miembros.js';
import { personasPorCorreo } from './personas.js';
import { copiaDeRegla, PLANTILLAS, reglaDePlantilla } from './plantillas-acceso.js';
import { cambiosDesdeCuerpo, cambiosSamlSp, borradorDeSp, fallosSamlSp } from './saml-sp.js';
import { evaluarAcceso } from './simulador-acceso.js';
import type { AccessPolicy, Device, DirectoryUser, SamlSp } from './types.js';

const persona = (id: string, extra: Partial<DirectoryUser> = {}) =>
  ({
    id,
    email: `${id}@acme.test`,
    department: '',
    jobTitle: '',
    location: '',
    ...extra,
  }) as DirectoryUser;

const regla = (extra: Partial<AccessPolicy> = {}): AccessPolicy => ({
  ...reglaDePlantilla('mfa_dispositivo', 'r'),
  id: 'r1',
  enabled: true,
  requireTrustedDevice: false,
  ...extra,
});

test('el CSV entrecomilla y neutraliza las fórmulas', () => {
  const csv = aCsv([
    ['email', 'motivo'],
    ['a@b.c', 'dijo "no", y ya'],
    ['=1+1', ''],
  ]);
  expect(csv).toContain('"dijo ""no"", y ya"');
  expect(csv).toContain("'=1+1");
});

describe('importar atributos', () => {
  const nombres = {
    email: 'Correo',
    department: 'Departamento',
    title: 'Puesto',
    location: 'Ubicación',
  };

  test('reconoce las columnas de la exportación y las del idioma, sin tildes ni mayúsculas', () => {
    for (const cabecera of ['email,department,location', 'CORREO;departamento;ubicacion']) {
      const sep = cabecera.includes(';') ? ';' : ',';
      const l = leerAtributos(`${cabecera}\nana@acme.test${sep}Ventas${sep}Lugo\n`, nombres);
      expect(l).toEqual({
        ok: true,
        filas: [{ email: 'ana@acme.test', valores: { department: 'Ventas', location: 'Lugo' } }],
        sinCorreo: 0,
        repetidas: 0,
      });
    }
  });

  test('de un correo repetido vale la última fila, y las filas sin correo se cuentan', () => {
    const l = leerAtributos('email,title\nana@a.b,Uno\n,Dos\nANA@a.b,Tres\n', nombres);
    if (!l.ok) throw new Error(l.fallo);
    expect(l.filas).toEqual([{ email: 'ANA@a.b', valores: { title: 'Tres' } }]);
    expect([l.sinCorreo, l.repetidas]).toEqual([1, 1]);
  });

  test('cada fichero que no vale dice por qué', () => {
    const fallo = (t: string) => {
      const l = leerAtributos(t, nombres);
      return l.ok ? 'ok' : l.fallo;
    };
    expect(fallo('nombre,title\nAna,Uno')).toBe('sin_correo');
    expect(fallo('email,edad\nana@a.b,3')).toBe('sin_atributos');
    expect(fallo('email,title\n,Uno')).toBe('vacio');
    const filas = Array.from({ length: MAX_IMPORTADAS + 1 }, (_, i) => `p${i}@a.b,x`);
    expect(fallo(`email,title\n${filas.join('\n')}`)).toBe('demasiadas');
  });

  test('el plan conserva lo que el fichero no trae y aparta a quien no está', () => {
    const personas = new Map([
      [
        'ana@acme.test',
        persona('ana', { department: 'Ventas', jobTitle: 'Jefa', location: 'Lugo' }),
      ],
      ['luis@acme.test', persona('luis', { department: 'Ventas' })],
    ]);
    const plan = planDeAtributos(
      [
        { email: 'Ana@acme.test', valores: { department: 'Compras' } },
        { email: 'luis@acme.test', valores: { department: 'Ventas' } },
        { email: 'nadie@acme.test', valores: { department: 'Ventas' } },
        { email: 'luis@acme.test', valores: { title: 'ñ'.repeat(129) } },
      ],
      personas,
    );
    expect(plan.cambios.map((c) => c.despues)).toEqual([
      { department: 'Compras', title: 'Jefa', location: 'Lugo' },
    ]);
    expect(plan.iguales).toBe(1);
    expect(plan.desconocidos).toEqual(['nadie@acme.test']);
    // 129 eñes son 258 bytes: Sytue ID las cortaría sin avisar.
    expect(plan.largos).toEqual(['luis@acme.test']);
  });
});

describe('de correos a personas', () => {
  const real = globalThis.fetch;
  afterEach(() => {
    globalThis.fetch = real;
  });

  test('recorre las páginas hasta encontrarlas a todas', async () => {
    const pedidas: string[] = [];
    globalThis.fetch = (async (url: string) => {
      pedidas.push(url);
      return Response.json(
        url.includes('cursor=c2')
          ? { live: true, items: [persona('luis')], nextCursor: 'c3' }
          : { live: true, items: [persona('ana')], nextCursor: 'c2' },
      );
    }) as unknown as typeof fetch;
    const m = await personasPorCorreo(['ANA@acme.test', 'luis@acme.test']);
    expect([...m.keys()]).toEqual(['ana@acme.test', 'luis@acme.test']);
    // Con todas encontradas no se pide la tercera página.
    expect(pedidas).toHaveLength(2);
  });

  test('un directorio de ejemplo no se toma por el de verdad', async () => {
    globalThis.fetch = (async () =>
      Response.json({ live: false, items: [persona('ana')] })) as unknown as typeof fetch;
    await expect(personasPorCorreo(['ana@acme.test'])).rejects.toThrow();
  });
});

describe('reglas de acceso', () => {
  test('las plantillas y las copias nacen apagadas y sin identificador', () => {
    for (const p of PLANTILLAS) {
      expect(reglaDePlantilla(p, 'x')).toMatchObject({ id: '', enabled: false, name: 'x' });
    }
    const copia = copiaDeRegla(regla({ includeGroups: ['g'] }), 'r (copia)');
    expect(copia).toMatchObject({ id: '', enabled: false, includeGroups: ['g'] });
  });

  test('la de fin de semana bloquea sábado y domingo, y la de noche cruza la medianoche', () => {
    const accion = (p: (typeof PLANTILLAS)[number], cuando: string) =>
      evaluarAcceso([{ ...reglaDePlantilla(p, 'x'), enabled: true }], {
        userId: 'u',
        groupIds: [],
        ip: '',
        clientId: '',
        trustedDevice: false,
        now: new Date(cuando),
      }).accion;
    expect(accion('bloquear_fin_de_semana', '2026-12-19T12:00:00Z')).toBe('block');
    expect(accion('bloquear_fin_de_semana', '2026-12-20T12:00:00Z')).toBe('block');
    expect(accion('bloquear_fin_de_semana', '2026-12-21T12:00:00Z')).toBe('allow');
    expect(accion('bloquear_noche', '2026-12-21T23:00:00Z')).toBe('block');
    expect(accion('bloquear_noche', '2026-12-21T05:59:00Z')).toBe('block');
    expect(accion('bloquear_noche', '2026-12-21T06:00:00Z')).toBe('allow');
  });

  test('qué le pasa a cada regla si se borra el grupo que nombra', () => {
    const usos = usosDeGrupo(
      [
        regla({ id: 'solo', includeGroups: ['g'] }),
        regla({ id: 'con-mas', includeGroups: ['g'], includeUsers: ['u'] }),
        regla({ id: 'exime', includeGroups: ['g'], excludeGroups: ['g'] }),
        regla({ id: 'ajena', includeGroups: ['otro'] }),
      ],
      'g',
    );
    expect(usos.map((u) => [u.regla.id, u.alBorrar])).toEqual([
      ['solo', 'sin_nadie'],
      ['con-mas', 'menos_gente'],
      ['exime', 'sin_eximir'],
    ]);
  });
});

test('un dispositivo sin fecha de uso no se da por abandonado', () => {
  const ahora = Date.parse('2026-12-22T00:00:00Z');
  const d = (id: string, lastSeen: string) => ({ id, lastSeen }) as Device;
  const lista = [
    d('ayer', '2026-12-21T00:00:00Z'),
    d('viejo', '2026-10-01T00:00:00Z'),
    d('sin', ''),
  ];
  expect(sinUsoDesde(lista, 30, ahora).map((x) => x.id)).toEqual(['viejo']);
  expect(sinUsoDesde(lista, 90, ahora)).toEqual([]);
  expect(sinUsoDesde(lista, 0, ahora)).toHaveLength(3);
});

describe('editar una app SAML', () => {
  const sp = {
    id: 's',
    name: 'Gastos',
    entityId: 'urn:gastos viejo',
    acsUrl: 'https://gastos.test/acs',
    certPem: 'no es un certificado',
    nameIdFormat: 'urn:raro',
    attrs: { email: 'mail' },
    idpInitiated: false,
    relayState: '',
  } as SamlSp;

  test('solo se manda lo tocado, aunque lo demás hoy no se admitiera', () => {
    const b = { ...borradorDeSp(sp), name: 'Gastos 2' };
    expect(cambiosSamlSp(sp, b)).toEqual({ name: 'Gastos 2' });
    expect(cambiosSamlSp(sp, borradorDeSp(sp))).toEqual({});
    // Los fallos existen, pero son de campos que no se mandan.
    expect(Object.keys(fallosSamlSp(b)).sort()).toEqual(['certPem', 'entityId', 'nameIdFormat']);
  });

  test('vaciar el certificado es un cambio, y quitar un atributo también', () => {
    const b = { ...borradorDeSp(sp), certPem: '', attrs: {} };
    expect(cambiosSamlSp(sp, b)).toEqual({ cert_pem: '', attribute_mapping: {} });
  });

  test('la BFF no rellena lo que no ha llegado', () => {
    expect(cambiosDesdeCuerpo({ cert_pem: '' })).toEqual({ ok: true, input: { cert_pem: '' } });
    expect(cambiosDesdeCuerpo({ entity_id: 'con espacios' })).toEqual({
      ok: false,
      fallo: 'entityIdSpaces',
    });
    expect(cambiosDesdeCuerpo(null)).toEqual({ ok: true, input: {} });
  });
});

describe('estado de seguridad', () => {
  const vivas = {
    insights: { live: true, data: { without_mfa: 0 } },
    politica: { live: true, data: { min_length: 12, require_complexity: false } },
    sso: { live: true, data: [{ enabled: true }, { enabled: false }] },
    reglas: { live: true, data: [regla(), regla({ enabled: false })] },
    auditoria: { live: true, data: null },
    dominios: { live: true, data: { items: [{ verified: true }, { verified: false }] } },
  } as unknown as FuentesSeguridad;
  const estados = (f: Partial<FuentesSeguridad>) =>
    Object.fromEntries(
      estadoSeguridad({ ...vivas, ...f }).map((x) => [x.id, [x.estado, x.cuenta]]),
    );

  test('lo activo cuenta y lo apagado no', () => {
    expect(estados({})).toEqual({
      segundo_factor: ['bien', 0],
      contrasenas: ['bien', 12],
      sso: ['bien', 1],
      reglas: ['bien', 1],
      auditoria: ['opcional', 0],
      dominio: ['bien', 1],
    });
  });

  test('una fuente que no contesta es «sin datos», nunca «bien»', () => {
    const muda = { live: false, data: [] };
    const e = estados({
      insights: {
        live: false,
        data: { without_mfa: 0 },
      } as unknown as FuentesSeguridad['insights'],
      sso: muda,
      reglas: muda,
      dominios: { live: true, data: null },
    });
    expect(e.segundo_factor).toEqual(['sin_datos', 0]);
    expect(e.sso).toEqual(['sin_datos', 0]);
    expect(e.reglas).toEqual(['sin_datos', 0]);
    expect(e.dominio).toEqual(['sin_datos', 0]);
  });

  test('un envío de auditoría que falla se marca aunque esté encendido', () => {
    const auditoria = {
      live: true,
      data: { enabled: true, last_error: 'timeout' },
    } as unknown as FuentesSeguridad['auditoria'];
    expect(estados({ auditoria }).auditoria?.[0]).toBe('revisar');
  });
});
