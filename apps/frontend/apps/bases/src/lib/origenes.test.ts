/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import { buildConnectionBody } from '@sytue/api-clients/origenes';
import type { BasesSource } from '@sytue/api-clients/bases';
import {
  CLASES,
  conexionCompleta,
  consultaDe,
  especificacion,
  formularioDe,
  formularioVacio,
  textoDeMuestra,
} from './origenes.js';

const guardado = (kind: BasesSource['kind'], config: Record<string, unknown>): BasesSource => ({
  id: 's',
  base_id: 'b',
  name: 'Ventas',
  kind,
  config,
  has_credentials: true,
  created_at: '',
  updated_at: '',
});

test('un origen guardado vuelve al formulario tal cual, sin su secreto', () => {
  for (const [kind, config] of [
    ['postgres', { host: 'db.x', port: 5433, database: 'd', user: 'u', sslmode: 'verify-full' }],
    ['mysql', { host: 'db.x', port: 3306, database: 'd', user: 'u', sslmode: 'require' }],
    ['rest', { base_url: 'https://api.x', auth: { type: 'api_key', in: 'query', name: 'k' } }],
  ] as const) {
    const f = formularioDe(guardado(kind, config));
    expect(f.secret).toBe('');
    expect(buildConnectionBody(f)).toEqual({ name: 'Ventas', kind, config } as never);
  }
});

test('no se puede seguir sin lo que hace falta; con un secreto guardado, no se vuelve a pedir', () => {
  for (const c of CLASES) expect(conexionCompleta(formularioVacio(c), false)).toBe(false);
  const api = {
    ...formularioVacio('rest'),
    name: 'A',
    baseUrl: 'https://api.x',
    authType: 'bearer' as const,
  };
  expect(conexionCompleta(api, false)).toBe(false);
  expect(conexionCompleta(api, true)).toBe(true);
  expect(conexionCompleta({ ...api, secret: 'x' }, false)).toBe(true);
  expect(conexionCompleta({ ...api, authType: 'none', baseUrl: 'api.x' }, false)).toBe(false);
});

test('la consulta va y vuelve con la clave de su motor', () => {
  const sql = { sql: ' SELECT 1 ', path: '', rootPath: '', params: [] };
  expect(especificacion('sqlserver', sql)).toEqual({ sqlserver: { sql: 'SELECT 1' } });
  expect(especificacion('mysql', { ...sql, sql: ' ' })).toBeNull();
  const api = {
    sql: '',
    path: '/v1/x',
    rootPath: 'data.items',
    params: [
      { clave: 'desde', valor: '2026-01-01' },
      { clave: ' ', valor: 'sin nombre' },
    ],
  };
  const spec = especificacion('rest', api)!;
  expect(spec).toEqual({
    rest: { path: '/v1/x', query: { desde: '2026-01-01' }, root_path: 'data.items' },
  });
  expect(consultaDe('rest', spec)).toEqual({ ...api, params: api.params.slice(0, 1) });
  // Una API pública puede no necesitar nada más que su dirección.
  expect(especificacion('rest', { ...api, path: '', rootPath: '', params: [] })).toEqual({
    rest: {},
  });
});

test('la muestra enseña cada valor como texto', () => {
  expect([null, 'a', 1.5, true, { a: 1 }].map(textoDeMuestra)).toEqual([
    '',
    'a',
    '1.5',
    'true',
    '{"a":1}',
  ]);
});
