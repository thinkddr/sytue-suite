/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Tus organizaciones y el almacenamiento de la organización.
 */
import { beforeEach, describe, expect, test } from 'bun:test';
import { appDomains } from '@sytue/config';
import { useT as traductor } from '../i18n/index.js';
import { en } from '../i18n/messages/en.js';
import { banco, boton, esperar, montar, pulsar, texto } from '../../test/pruebas.js';

const b = banco();
const { OrganizacionesCard } = await import('./OrganizacionesCard.js');
const { AlmacenamientoCard } = await import('./AlmacenamientoCard.js');
const t = traductor('en');

describe('organizaciones', () => {
  const org = (slug: string, extra: object = {}) => ({
    org_id: `id-${slug}`,
    slug,
    name: slug.toUpperCase(),
    role: 'member',
    status: 'active',
    kind: 'org',
    ...extra,
  });
  beforeEach(() => {
    b.respuestas['GET /api/me'] = {
      estado: 200,
      cuerpo: {
        active_org: 'acme',
        memberships: [
          org('acme', { role: 'owner' }),
          org('taller', { role: 'toString' }),
          org('vieja', { status: 'suspended' }),
          org('ana', { kind: 'personal', role: 'owner' }),
        ],
      },
    };
  });
  const cambiar = (o: string): string => en['orgs.switch_named'].replace('{org}', o);

  test('dice el rol y el estado, y solo deja cambiar a las activas que no están en uso', async () => {
    await montar(<OrganizacionesCard t={t} />);
    await esperar(() => document.querySelectorAll('li').length === 4);
    const [acme, taller, vieja, ana] = [...document.querySelectorAll('li')] as HTMLElement[];
    expect(texto(acme)).toContain(en['orgs.role.owner']);
    expect(texto(acme)).toContain(en['orgs.in_use']);
    expect(acme!.querySelector('button')).toBeNull();
    // Un rol que no se conoce sale tal cual.
    expect(texto(taller)).toContain('toString');
    expect(boton(cambiar('TALLER'))).toBeDefined();
    expect(texto(vieja)).toContain(en['orgs.not_active']);
    expect(vieja!.querySelector('button')).toBeNull();
    expect(texto(ana)).toContain(en['orgs.personal']);
    expect(texto(ana)).not.toContain(en['orgs.role.owner']);
  });

  test('si el servicio no deja cambiar lo dice, y se puede volver a intentar', async () => {
    b.respuestas['PUT /auth/organizations'] = { estado: 403 };
    await montar(<OrganizacionesCard t={t} />);
    await esperar(() => boton(cambiar('TALLER')) !== undefined);
    await pulsar(cambiar('TALLER'));
    await esperar(() => texto().includes(en['orgs.switch_failed']));
    expect(b.pedidas.at(-1)).toEqual({
      clave: 'PUT /auth/organizations',
      cuerpo: '{"org_id":"id-taller"}',
    });
    expect((boton(cambiar('TALLER')) as HTMLButtonElement).disabled).toBe(false);
  });

  test('si no se pueden leer, lo dice con reintentar', async () => {
    b.respuestas['GET /api/me'] = { estado: 500 };
    await montar(<OrganizacionesCard t={t} />);
    await esperar(() => texto().includes(en['orgs.failed']));
    expect(boton(en['common.retry'])).toBeDefined();
  });
});

describe('almacenamiento', () => {
  const CUOTA = `GET ${appDomains.drive}/api/v1/quota`;
  test('enseña lo usado, dice que es de toda la organización y no ofrece comprar', async () => {
    const token = { accessToken: 'tk', expiresAt: Date.now() + 3_600_000 };
    for (const ruta of ['GET /auth/token', 'POST /auth/token'])
      b.respuestas[ruta] = { estado: 200, cuerpo: token };
    await montar(<AlmacenamientoCard t={t} locale="en" />);
    await esperar(() => texto().includes(en['storage.failed']));
    expect(b.pedidas.map((p) => p.clave)).toContain(CUOTA);
    b.respuestas[CUOTA] = { estado: 200, cuerpo: { used_bytes: 5e9, limit_bytes: 2e10 } };
    await pulsar(en['common.retry']);
    await esperar(() => texto().includes(en['storage.org_hint']));
    expect(document.querySelector('[role="meter"], meter, [role="progressbar"]')).not.toBeNull();
    expect(boton(en['plan.upgrade'])).toBeUndefined();
  });
});
