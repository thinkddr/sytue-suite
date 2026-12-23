/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los tipos TypeScript de las tablas del proyecto, para copiarlos a la aplicación.
 *
 * Los nombres los eligió quien creó la base: pueden llevar espacios, comillas o empezar por
 * un número. Todo nombre que no sea un identificador corriente sale como cadena de JSON, que
 * TypeScript lee igual, así que ninguno puede cerrar la declaración y escribir código detrás.
 */
import type { DbColumn, DbTable } from './types.js';

/** Una clave de interfaz: tal cual si es un identificador corriente; si no, entre comillas. */
const clave = (nombre: string): string =>
  /^[A-Za-z_$][A-Za-z0-9_$]*$/.test(nombre) ? nombre : JSON.stringify(nombre);

const NUMEROS = new Set([
  'smallint',
  'integer',
  'bigint',
  'real',
  'double precision',
  'numeric',
  'oid',
]);
const TEXTOS = new Set([
  'text',
  'character varying',
  'character',
  'citext',
  'name',
  'uuid',
  'date',
  'interval',
  'money',
  'bytea',
  'inet',
  'cidr',
  'macaddr',
  'xml',
  'tsvector',
]);

/**
 * El tipo con el que un valor llega por la API REST, que lo manda en JSON: un `bigint` es
 * un número y una fecha, un texto. Lo que no se conoce (un enumerado, una extensión) es
 * `unknown`: obliga a mirarlo, que es mejor que afirmar un tipo que no es.
 */
function tipoDe(pg: string): string {
  const limpio = pg.trim().toLowerCase();
  if (limpio.endsWith('[]')) {
    const base = tipoDe(limpio.replace(/(\[\])+$/, ''));
    return `${base}[]`;
  }
  // `numeric(10,2)`, `character varying(255)`, `timestamp(3) with time zone`.
  const sinPrecision = limpio
    .replace(/\([\d,\s]*\)/, '')
    .replace(/\s+/g, ' ')
    .trim();
  if (NUMEROS.has(sinPrecision)) return 'number';
  if (sinPrecision === 'boolean') return 'boolean';
  if (TEXTOS.has(sinPrecision) || /^time(stamp)?( with(out)? time zone)?$/.test(sinPrecision)) {
    return 'string';
  }
  return 'unknown';
}

function columna(c: DbColumn): string {
  const tipo = tipoDe(c.type);
  return `      ${clave(c.name)}: ${tipo}${c.nullable && tipo !== 'unknown' ? ' | null' : ''};`;
}

/** Una interfaz `Database` con los esquemas, sus tablas y sus columnas. */
export function tiposDelEsquema(tablas: readonly DbTable[]): string {
  const esquemas = new Map<string, DbTable[]>();
  for (const t of tablas) esquemas.set(t.schema, [...(esquemas.get(t.schema) ?? []), t]);
  const cuerpo = [...esquemas].flatMap(([esquema, suyas]) => [
    `  ${clave(esquema)}: {`,
    ...suyas.flatMap((t) => [`    ${clave(t.name)}: {`, ...t.columns.map(columna), '    };']),
    '  };',
  ]);
  return ['export interface Database {', ...cuerpo, '}', ''].join('\n');
}
