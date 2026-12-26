/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los tipos TypeScript del esquema: ningún nombre de tabla o de columna puede salirse de su
 * sitio, y un tipo que no se conoce no se inventa.
 */
import { expect, test } from 'bun:test';
import { tiposDelEsquema } from '../src/lib/tiposDelEsquema.js';
import type { DbTable } from '../src/lib/types.js';

const tabla = (name: string, columnas: [string, string, boolean][], schema = 'public') =>
  ({
    schema,
    name,
    columns: columnas.map(([n, type, nullable]) => ({ name: n, type, nullable })),
  }) as unknown as DbTable;

test('una tabla corriente', () => {
  const salida = tiposDelEsquema([
    tabla('pedidos', [
      ['id', 'bigint', false],
      ['total', 'numeric(10,2)', true],
      ['etiquetas', 'text[]', false],
      ['creado', 'timestamp(3) with time zone', false],
      ['estado', 'estado_pedido', true],
    ]),
  ]);
  expect(salida).toBe(`export interface Database {
  public: {
    pedidos: {
      id: number;
      total: number | null;
      etiquetas: string[];
      creado: string;
      estado: unknown;
    };
  };
}
`);
});

test('un nombre hostil no cierra la declaración ni deja código', () => {
  const hostiles = [
    'x: string }; fetch("https://malo"); //',
    "it's",
    'con "comillas"',
    'barra\\',
    'salto\nde línea',
    '*/ alert(1) /*',
    '1empieza',
    '',
    '${process.env.SECRETO}',
    'línea\u2028rara',
  ];
  const salida = tiposDelEsquema(
    hostiles.map((n) => tabla(n, [[n, 'text', false]], n || 'public')),
  );
  // Una interfaz no deja nada en JavaScript: si algo se hubiera salido, aquí quedaría.
  expect(new Bun.Transpiler({ loader: 'ts' }).transformSync(salida).trim()).toBe('');
  for (const n of hostiles.filter(Boolean)) expect(salida).toContain(`${JSON.stringify(n)}: {`);
});
