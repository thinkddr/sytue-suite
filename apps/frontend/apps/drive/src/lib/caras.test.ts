/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La cara de un share, la misma en las dos listas que la enseñan (/api/shares y
 * /api/server-items). Ejecutar: `bun test`.
 */
import { expect, test } from 'bun:test';
import type { ShareLink } from '@sytue/api-clients';
import { conCara, subsDePersonas } from './caras';

const base = { url: '', path: '/Proyecto', hasPassword: false, permission: 'view' } as const;
const persona: ShareLink = { ...base, id: 's1', kind: 'user', subject: 'sub-ana' };
const grupo: ShareLink = { ...base, id: 's2', kind: 'group', subject: 'diseno' };
const enlace: ShareLink = { ...base, id: 's3', kind: 'link', subject: '' };

test('solo se resuelven las personas: un grupo ya es su nombre y un enlace no tiene a nadie', () => {
  // VISTO EN ROJO (2026-12-07): con el filtro por `kind` quitado, al directorio se le
  // pedían también 'diseno' y la cadena vacía del enlace.
  expect(subsDePersonas([persona, grupo, enlace])).toEqual(['sub-ana']);
});

test('cada share lleva su cara, y el que no la tiene se queda como estaba', () => {
  const personas = new Map([['sub-ana', { userId: 'sub-ana', email: 'ana@acme.eu', name: 'Ana' }]]);
  expect(conCara(persona, personas)).toEqual({ ...persona, email: 'ana@acme.eu', name: 'Ana' });
  expect(conCara(grupo, personas)).toEqual({ ...grupo, name: 'diseno' });
  expect(conCara(enlace, personas)).toEqual(enlace);
  // Una persona que el directorio no conoce (de fuera, o ya dada de baja): sin inventar.
  expect(conCara({ ...persona, subject: 'sub-x' }, personas)).toEqual({
    ...persona,
    subject: 'sub-x',
  });
});
