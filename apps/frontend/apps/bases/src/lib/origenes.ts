/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Obtener datos»: de los formularios del asistente a lo que espera el servicio, y al
 * revés para cambiar una tabla que ya se llena de fuera. Puro: sin DOM ni red.
 */
import {
  PUERTO_SQL,
  esSql,
  type ConnectionForm,
  type PgConnConfig,
  type RestConnConfig,
  type SqlKind,
} from '@sytue/api-clients/origenes';
import type { BasesFeedError, BasesSource } from '@sytue/api-clients/bases';
import type { BasesMessageKey } from '../i18n/index.js';

/** Lo que se puede conectar desde aquí, en el orden en que se ofrece. */
export const CLASES = ['rest', 'postgres', 'mysql', 'sqlserver'] as const;
export type Clase = (typeof CLASES)[number];

/** Cada cuántos minutos se puede actualizar sola una tabla; null, solo a mano. */
export const CADENCIAS = [null, 15, 60, 1440, 10080] as const;

/** Los nombres de los motores son marca: no se traducen. */
export const MOTOR: Record<SqlKind, string> = {
  postgres: 'PostgreSQL',
  mysql: 'MySQL / MariaDB',
  sqlserver: 'SQL Server / Azure SQL',
};

export function formularioVacio(kind: Clase): ConnectionForm {
  return {
    name: '',
    kind,
    instanceId: '',
    baseUrl: '',
    authType: 'none',
    apiKeyIn: 'header',
    apiKeyName: '',
    username: '',
    tokenUrl: '',
    clientId: '',
    scope: '',
    audience: '',
    host: '',
    port: esSql(kind) ? PUERTO_SQL[kind] : '',
    database: '',
    user: '',
    sslmode: kind === 'postgres' ? 'prefer' : 'require',
    secret: '',
  };
}

/** El formulario de un origen guardado. El secreto no vuelve nunca del servicio. */
export function formularioDe(o: BasesSource): ConnectionForm {
  const clase = CLASES.find((c) => c === o.kind) ?? 'rest';
  const f = { ...formularioVacio(clase), name: o.name };
  if (clase === 'rest') {
    const c = o.config as unknown as RestConnConfig;
    return {
      ...f,
      baseUrl: c.base_url ?? '',
      authType: c.auth?.type ?? 'none',
      apiKeyIn: c.auth?.in ?? 'header',
      apiKeyName: c.auth?.name ?? '',
      username: c.auth?.username ?? '',
      tokenUrl: c.auth?.token_url ?? '',
      clientId: c.auth?.client_id ?? '',
      scope: c.auth?.scope ?? '',
      audience: c.auth?.audience ?? '',
    };
  }
  const c = o.config as unknown as PgConnConfig;
  return {
    ...f,
    host: c.host ?? '',
    port: c.port ? String(c.port) : f.port,
    database: c.database ?? '',
    user: c.user ?? '',
    sslmode: c.sslmode ?? f.sslmode,
  };
}

/** Si ya está todo lo que hace falta para conectar. `conSecreto`: ya hay uno guardado. */
export function conexionCompleta(f: ConnectionForm, conSecreto: boolean): boolean {
  if (!f.name.trim()) return false;
  const secreto = f.secret !== '' || conSecreto;
  if (f.kind !== 'rest') return Boolean(f.host.trim() && f.database.trim() && f.user.trim());
  if (!/^https?:\/\/\S+$/i.test(f.baseUrl.trim())) return false;
  switch (f.authType) {
    case 'none':
      return true;
    case 'api_key':
      return secreto && f.apiKeyName.trim() !== '';
    case 'basic':
      return secreto && f.username.trim() !== '';
    case 'oauth2_client_credentials':
      return secreto && /^https:\/\/\S+$/i.test(f.tokenUrl.trim()) && f.clientId.trim() !== '';
    case 'bearer':
      return secreto;
  }
}

/** Lo que se pregunta al origen. */
export interface Consulta {
  sql: string;
  path: string;
  rootPath: string;
  params: { clave: string; valor: string }[];
}

export const CONSULTA_VACIA: Consulta = { sql: '', path: '', rootPath: '', params: [] };

/** La consulta como la espera el servicio; null si todavía le falta algo. */
export function especificacion(kind: string, c: Consulta): Record<string, unknown> | null {
  if (esSql(kind)) return c.sql.trim() ? { [kind]: { sql: c.sql.trim() } } : null;
  const query = Object.fromEntries(
    c.params.flatMap((x) => (x.clave.trim() ? [[x.clave.trim(), x.valor] as const] : [])),
  );
  return {
    rest: {
      ...(c.path.trim() ? { path: c.path.trim() } : {}),
      ...(Object.keys(query).length > 0 ? { query } : {}),
      ...(c.rootPath.trim() ? { root_path: c.rootPath.trim() } : {}),
    },
  };
}

/** La consulta guardada de una tabla, para volver a escribirla. */
export function consultaDe(kind: string, spec: Record<string, unknown> | undefined): Consulta {
  const parte = (spec?.[kind] ?? {}) as {
    sql?: string;
    path?: string;
    root_path?: string;
    query?: Record<string, string>;
  };
  return {
    sql: parte.sql ?? '',
    path: parte.path ?? '',
    rootPath: parte.root_path ?? '',
    params: Object.entries(parte.query ?? {}).map(([clave, valor]) => ({ clave, valor })),
  };
}

/** Un valor de la muestra, como texto. */
export function textoDeMuestra(v: unknown): string {
  if (v === null || v === undefined) return '';
  return typeof v === 'string' ? v : JSON.stringify(v);
}

/** Por qué no salió la última actualización, en palabras de quien usa la base. */
export const FALLO_DE_DATOS: Record<Exclude<BasesFeedError, ''>, BasesMessageKey> = {
  invalid: 'data.error.upstream',
  blocked: 'data.field.host.help',
  credentials: 'data.error.credentials',
  not_allowed: 'err.forbidden',
  upstream: 'data.error.upstream',
  timeout: 'data.error.timeout',
  limit: 'err.limit',
  frozen: 'err.forbidden',
  internal: 'err.generic',
};
