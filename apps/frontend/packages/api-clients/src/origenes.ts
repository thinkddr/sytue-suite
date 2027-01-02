/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cómo se describe un origen de datos externo (`platform/pkg/connectors`): lo que se
 * pregunta en un formulario y el cuerpo que espera el servicio. Lo comparten el asistente
 * «Traer datos de fuera» de Calcus y «Obtener datos» de Sytue Dashboards. Puro: sin DOM.
 *
 * El secreto viaja del navegador al servicio SOLO al crear o editar, allí se guarda cifrado
 * y no vuelve nunca.
 */

/**
 * Tipo de origen externo. `gateway` es una aplicación YA CONECTADA de la
 * organización (Sytue Integration Gateway): no lleva credencial propia —la guarda
 * la pasarela— y se identifica por la instancia elegida de una lista.
 */
export type ConnKind = 'rest' | SqlKind | 'gateway' | 'bases';

/** Bases de datos a las que se les manda un SELECT. Comparten formulario y consulta; la
 *  clave de la consulta es la del tipo. */
export const SQL_KINDS = ['postgres', 'mysql', 'sqlserver'] as const;
export type SqlKind = (typeof SQL_KINDS)[number];

export function esSql(kind: unknown): kind is SqlKind {
  return (SQL_KINDS as readonly unknown[]).includes(kind);
}

/** Esquema de autenticación de una API REST. */
export type RestAuthType = 'none' | 'api_key' | 'bearer' | 'basic' | 'oauth2_client_credentials';

/** Config de auth REST (sin el secreto; el secreto va en `credentials`). */
export interface RestAuthCfg {
  type: RestAuthType;
  /** Solo api_key: dónde va la clave. */
  in?: 'header' | 'query';
  /** Solo api_key: nombre de la cabecera/parámetro. */
  name?: string;
  /** Solo basic: usuario (público; la contraseña va cifrada). */
  username?: string;
  /* --- Solo oauth2_client_credentials (el client_secret va cifrado en `credentials`) --- */
  /** Token endpoint (URL externa; el backend la valida contra SSRF al pedir el token). */
  token_url?: string;
  /** Identificador público del cliente. */
  client_id?: string;
  /** Ámbitos solicitados (separados por espacios); opcional. */
  scope?: string;
  /** Audiencia del token (p. ej. Auth0); opcional. */
  audience?: string;
}

/** Config pública de una conexión REST. */
export interface RestConnConfig {
  base_url: string;
  auth: RestAuthCfg;
  headers?: Record<string, string>;
}

/** Config pública de una conexión a una base de datos (la contraseña va cifrada aparte). */
export interface PgConnConfig {
  host: string;
  port?: number;
  database: string;
  user: string;
  sslmode?: string;
}

/** Config pública de una conexión por pasarela: SOLO la instancia de la app conectada
 *  (la raíz del gateway es config de SERVICIO del backend, nunca del usuario). */
export interface GatewayConnConfig {
  instance_id: string;
}

/** Cuerpo de crear/editar conexión (POST/PATCH /api/connections). */
export interface ConnectionBody {
  name: string;
  kind: ConnKind;
  config: RestConnConfig | PgConnConfig | GatewayConnConfig | Record<string, never>;
  /** Secreto en claro (solo de navegador→backend por HTTPS; nunca se guarda en el cliente). */
  credentials?: { secret: string };
}

/** Lo escrito en el formulario de una conexión. */
export interface ConnectionForm {
  name: string;
  kind: ConnKind;
  /* Pasarela: id de la instancia elegida de la lista de apps conectadas. */
  instanceId: string;
  /* REST */
  baseUrl: string;
  authType: RestAuthType;
  apiKeyIn: 'header' | 'query';
  apiKeyName: string;
  username: string;
  /* REST OAuth2 client_credentials (el client_secret va en `secret`) */
  tokenUrl: string;
  clientId: string;
  scope: string;
  audience: string;
  /* PostgreSQL */
  host: string;
  port: string;
  database: string;
  user: string;
  sslmode: string;
  /* Secreto (api-key / token / contraseña / client_secret), según auth/kind. */
  secret: string;
}

export function sslModes(kind: ConnKind): readonly string[] {
  // MySQL y SQL Server no saben cifrar «si se puede»: o cifran o no.
  return kind === 'mysql' || kind === 'sqlserver'
    ? ['require', 'verify-full', 'disable']
    : ['prefer', 'require', 'verify-full', 'verify-ca', 'allow', 'disable'];
}

/** Puerto de costumbre de cada base de datos. */
export const PUERTO_SQL: Record<SqlKind, string> = {
  postgres: '5432',
  mysql: '3306',
  sqlserver: '1433',
};

/** Cuerpo de crear/editar conexión desde el formulario. El backend revalida y
 *  canoniza; aquí solo se ensambla la forma esperada (sin campos vacíos superfluos). */
export function buildConnectionBody(form: ConnectionForm): ConnectionBody {
  const name = form.name.trim();
  // Sytue Bases: sin config (la raíz es del servicio); la credencial es el token de la
  // conexión, que concede y revoca quien es propietario de la base.
  if (form.kind === 'bases') {
    return { name, kind: 'bases', config: {}, credentials: { secret: form.secret.trim() } };
  }
  // Pasarela: no lleva credencial (la guarda el gateway); solo la instancia elegida.
  if (form.kind === 'gateway') {
    return { name, kind: 'gateway', config: { instance_id: form.instanceId.trim() } };
  }
  if (form.kind === 'rest') {
    const auth: RestAuthCfg = { type: form.authType };
    if (form.authType === 'api_key') {
      auth.in = form.apiKeyIn;
      auth.name = form.apiKeyName.trim();
    }
    if (form.authType === 'basic') auth.username = form.username.trim();
    if (form.authType === 'oauth2_client_credentials') {
      auth.token_url = form.tokenUrl.trim();
      auth.client_id = form.clientId.trim();
      const scope = form.scope.trim();
      if (scope !== '') auth.scope = scope;
      const audience = form.audience.trim();
      if (audience !== '') auth.audience = audience;
    }
    const body: ConnectionBody = {
      name,
      kind: 'rest',
      config: { base_url: form.baseUrl.trim(), auth },
    };
    // La api-key/token/contraseña solo se envía si hay auth y secreto tecleado.
    if (form.authType !== 'none' && form.secret !== '') body.credentials = { secret: form.secret };
    return body;
  }
  const config: PgConnConfig = {
    host: form.host.trim(),
    database: form.database.trim(),
    user: form.user.trim(),
  };
  const port = parseInt(form.port, 10);
  if (Number.isFinite(port) && port > 0) config.port = port;
  if (form.sslmode) config.sslmode = form.sslmode;
  const kind = esSql(form.kind) ? form.kind : 'postgres';
  const body: ConnectionBody = { name, kind, config };
  if (form.secret !== '') body.credentials = { secret: form.secret };
  return body;
}
