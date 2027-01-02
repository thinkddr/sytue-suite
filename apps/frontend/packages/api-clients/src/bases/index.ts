/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Sytue Bases — SDK a la API Go de tablas relacionales colaborativas (puerto 8102,
 * ADR 0068). Bases, tablas, campos tipados, registros con enlaces, vistas guardadas,
 * permisos, auditoría e importar/exportar CSV. Autorización Bearer (client
 * `sytue-bases`, JWT de Sytue ID).
 *
 * `baseUrl` es la RAÍZ de la API, sin añadir nada: desde un servidor,
 * `http://bases:8102/api/v1`; desde el navegador, el proxy del BFF (`/bases/api`),
 * que antepone `/api/v1/` por dentro. El permiso lo decide SIEMPRE el servicio: el rol
 * que devuelve `Base.role` es para pintar la interfaz, no para autorizar.
 */
import { HttpClient, type AuthProvider } from '../core/http.js';

export interface BasesOptions {
  baseUrl: string;
  auth?: AuthProvider | undefined;
  fetchImpl?: typeof fetch | undefined;
}

export type BasesRole = 'owner' | 'editor' | 'commenter' | 'viewer';
export type BasesFieldKind =
  | 'text'
  | 'number'
  | 'date'
  | 'checkbox'
  | 'select'
  | 'multiselect'
  | 'link'
  | 'formula'
  | 'attachment'
  | 'url'
  | 'email'
  | 'phone'
  | 'currency'
  | 'rating';
export type BasesViewKind = 'grid' | 'kanban' | 'form' | 'gallery';

export interface BasesBase {
  id: string;
  name: string;
  description: string;
  owner_sub: string;
  /** Vacío = solo accede a alguna de sus tablas. */
  role: BasesRole | '';
  /** La organización que aloja una base compartida conmigo desde fuera; ausente en las propias. */
  host_org?: string;
  created_at: string;
  updated_at: string;
}

export interface BasesField {
  id: string;
  table_id: string;
  name: string;
  kind: BasesFieldKind;
  choices?: string[];
  link_table_id?: string;
  /** Solo en un campo de fórmula: la expresión (referencias por id) y el tipo de su resultado. */
  formula?: string;
  result?: 'number' | 'text';
  /** Solo en un campo de moneda: su código ISO 4217 (EUR, USD…). */
  currency?: string;
  /**
   * El valor con el que nace un registro que no trae este campo. En una fecha puede ser
   * `'today'`: el día de cada alta.
   */
  default?: BasesValue;
  position: number;
}

export interface BasesTable {
  id: string;
  base_id: string;
  name: string;
  position: number;
  role?: BasesRole;
  fields: BasesField[];
  /** Si viene, la tabla se llena de un origen externo y no se escribe a mano. */
  feed?: BasesFeed;
}

// --- Datos externos (ADR 0103) ---

/** Los orígenes que admite una base; `gateway` es una aplicación conectada de la suite. */
export const BASES_SOURCE_KINDS = ['rest', 'postgres', 'mysql', 'sqlserver', 'gateway'] as const;
export type BasesSourceKind = (typeof BASES_SOURCE_KINDS)[number];

/** Un origen de datos. La credencial no vuelve nunca: solo se dice si la hay. */
export interface BasesSource {
  id: string;
  base_id: string;
  name: string;
  kind: BasesSourceKind;
  config: Record<string, unknown>;
  has_credentials: boolean;
  created_at: string;
  updated_at: string;
}

export interface BasesNewSource {
  name: string;
  kind: BasesSourceKind;
  config: Record<string, unknown>;
  /** Ausente al editar = se queda la que había. */
  credentials?: { secret: string };
}

/** Por qué no salió la última actualización de una tabla. */
export type BasesFeedError =
  | ''
  | 'invalid'
  | 'blocked'
  | 'credentials'
  | 'not_allowed'
  | 'upstream'
  | 'timeout'
  | 'limit'
  | 'frozen'
  | 'internal';

/** De dónde se llena una tabla y cómo fue la última vez. */
export interface BasesFeed {
  table_id: string;
  source_id: string;
  source_name: string;
  source_kind: BasesSourceKind;
  /** La consulta; solo la ve quien administra la base (`getFeed`). */
  spec?: Record<string, unknown>;
  /** La columna por la que se reconoce cada fila; vacía = por la fila entera. */
  key_column: string;
  /** Cada cuántos minutos se actualiza sola; null = solo a mano. */
  refresh_minutes: number | null;
  last_run_at: string | null;
  last_ok_at: string | null;
  last_error: BasesFeedError;
  /** Valores que no cabían en su campo y han quedado vacíos. */
  rejected: number;
  /** El origen tenía más filas de las que se traen. */
  truncated: boolean;
  running: boolean;
}

export interface BasesRefresh {
  rows: number;
  added: number;
  updated: number;
  removed: number;
  rejected: number;
  truncated: boolean;
}

/** Las primeras filas de una consulta, tal como las contesta el origen. */
export interface BasesPreview {
  columns: { name: string; type: string }[];
  rows: unknown[][];
}

export interface BasesFeedRequest {
  spec?: Record<string, unknown>;
  key_column: string;
  refresh_minutes: number | null;
}

// --- Informes (ADR 0103) ---

export const BASES_VISUALS = [
  'column',
  'bar',
  'line',
  'area',
  'pie',
  'donut',
  'scatter',
  'card',
  'table',
  'matrix',
  'slicer',
  'text',
] as const;
export type BasesVisualType = (typeof BASES_VISUALS)[number];

/** El campo por el que se agrupa; una fecha, además, por tramos (sin tramo, por días). */
export interface BasesDimension {
  field: string;
  bucket?: 'month' | 'quarter' | 'year';
}

export type BasesAggregate = 'count' | 'distinct' | 'sum' | 'avg' | 'min' | 'max';

/** Una cifra por grupo. Sin campo, cuenta registros. */
export interface BasesMeasure {
  field?: string;
  agg: BasesAggregate;
}

/** Un filtro de vista, o `in`: el valor del grupo está en la lista (null = sin valor). */
export interface BasesReportFilter {
  field: string;
  op: string;
  value?: BasesValue | (string | null)[];
  bucket?: BasesDimension['bucket'];
}

export interface BasesReportSort {
  by: 'category' | 'value';
  dir: 'asc' | 'desc';
}

export interface BasesVisualOptions {
  stack?: 'stacked' | 'percent';
  labels?: boolean;
  no_legend?: boolean;
  /** Color de la paleta, de 1 a 8. */
  color?: number;
  text?: string;
  size?: 'large' | 'title';
  align?: 'center' | 'end';
}

/** Un objeto del lienzo, colocado sobre una rejilla de 64 × 36. */
export interface BasesVisual {
  id: string;
  type: BasesVisualType;
  x: number;
  y: number;
  w: number;
  h: number;
  title?: string;
  table?: string;
  category?: BasesDimension;
  series?: BasesDimension;
  values?: BasesMeasure[];
  columns?: string[];
  filters?: BasesReportFilter[];
  sort?: BasesReportSort;
  limit?: number;
  options: BasesVisualOptions;
}

export interface BasesReportPage {
  id: string;
  name: string;
  filters?: (BasesReportFilter & { table: string })[];
  visuals: BasesVisual[];
}

export interface BasesReportContent {
  pages: BasesReportPage[];
}

export interface BasesReportInfo {
  id: string;
  base_id: string;
  name: string;
  rev: number;
  updated_by: string;
  updated_at: string;
}

export interface BasesReport extends BasesReportInfo {
  content: BasesReportContent;
}

/** Lo que un objeto le pide a una tabla: grupos con sus cifras, o registros con columnas. */
export interface BasesQuery {
  id: string;
  table: string;
  group?: BasesDimension[];
  values?: BasesMeasure[];
  columns?: string[];
  filters?: BasesReportFilter[];
  sort?: BasesReportSort;
  limit?: number;
}

/** La respuesta: en cada fila, primero los grupos y luego las cifras (o las columnas). */
export interface BasesQueryResult {
  id: string;
  rows: (string | number | boolean | null)[][];
  /** El nombre de los registros enlazados, cuando se agrupa por un enlace. */
  labels?: Record<string, string>;
  truncated?: boolean;
  error?: 'missing' | 'forbidden' | 'invalid';
}

/** Un valor de celda tal como viaja: texto, número, booleano, lista o null. */
export type BasesValue = string | number | boolean | string[] | null;

/** La ficha de un fichero adjunto. Los bytes se piden aparte (`attachmentPath`). */
export interface BasesAttachment {
  id: string;
  record_id: string;
  field_id: string;
  name: string;
  /** El tipo que dice el contenido del fichero, no quien lo subió. */
  mime: string;
  size: number;
  has_thumb: boolean;
  created_by: string;
  created_at: string;
}

export interface BasesRecord {
  id: string;
  table_id: string;
  data: Record<string, BasesValue>;
  /** Ids de registro enlazados, por campo de enlace. */
  links: Record<string, string[]>;
  /** Los ficheros de cada campo de adjuntos, por campo. */
  attachments?: Record<string, BasesAttachment[]>;
  rev: number;
  created_by: string;
  updated_by: string;
  created_at: string;
  updated_at: string;
}

export interface BasesRecordPage {
  fields: BasesField[];
  records: BasesRecord[];
  role: BasesRole;
  /** Cursor opaco de la página siguiente; ausente = no hay más. */
  next_cursor?: string;
  /** Hay fórmulas de la tabla pendientes de recalcular: sus valores pueden ir por detrás. */
  recalculating?: boolean;
}

export interface BasesFilter {
  field: string;
  op: string;
  value?: BasesValue;
}

export interface BasesViewConfig {
  filters?: BasesFilter[];
  sort?: { field: string; dir: 'asc' | 'desc' }[];
  group_by?: string;
  fields?: string[];
  /** Formulario: los campos que hay que rellenar para enviarlo (de los de `fields`). */
  required?: string[];
}

/**
 * Lo que una lectura pide además de la vista, sin guardarlo en ella. Es un `type` y no
 * una `interface` a propósito: viaja como `query`, que es un registro de cadenas, y solo
 * los tipos literales se asignan a un registro sin declarar su firma de índice.
 */
export type BasesReading = {
  view?: string;
  /** Búsqueda libre en toda la tabla. */
  q?: string;
  /** `campo:asc|desc`, hasta 3 separados por comas: sustituye el orden de la vista. */
  sort?: string;
  /** El día de quien mira (AAAA-MM-DD), para los filtros relativos a hoy. */
  today?: string;
};

/** El resumen de una columna en el pie de la rejilla. */
export interface BasesFieldSummary {
  /** Registros con valor (en una casilla, los marcados; en un enlace, los enlazados). */
  filled: number;
  /** Solo en los numéricos con algún valor. */
  sum?: number;
  avg?: number;
  min?: number;
  max?: number;
}

/** El pie de la rejilla: lo que pasa la vista entera, no la ventana cargada. */
export interface BasesSummary {
  count: number;
  fields: Record<string, BasesFieldSummary>;
}

export interface BasesView {
  id: string;
  table_id: string;
  name: string;
  kind: BasesViewKind;
  config: BasesViewConfig;
  created_by: string;
}

export interface BasesPermission {
  id: string;
  table_id?: string;
  /** `external` es una persona de OTRA organización: la base sigue en la anfitriona. */
  principal_kind: 'user' | 'group' | 'tenant' | 'external';
  /** El `sub` de la persona, el nombre del grupo o el slug de la organización. */
  principal_id: string;
  /** Cómo se llama la persona (del directorio, al concederlo). */
  principal_label?: string;
  role: Exclude<BasesRole, 'owner'>;
  created_by: string;
  created_at: string;
}

export interface BasesAuditEntry {
  id: number;
  table_id?: string;
  record_id?: string;
  field_id?: string;
  actor: string;
  action: string;
  before?: unknown;
  after?: unknown;
  at: string;
}

/** Un enlace público a un formulario. El token solo viene al crearlo. */
export interface BasesFormLink {
  id: string;
  view_id: string;
  max_responses: number;
  responses: number;
  expires_at?: string;
  revoked_at?: string;
  created_by: string;
  created_at: string;
}

/** Los productos que pueden leer por una conexión. Todos menos Calcus exigen una vista. */
export const BASES_CONSUMERS = ['calcus', 'drive', 'erp', 'web'] as const;
export type BasesConsumer = (typeof BASES_CONSUMERS)[number];

/** Una conexión de solo lectura hacia UN consumidor. El token solo viene al crearla o rotarla. */
export interface BasesConnection {
  id: string;
  base_id: string;
  table_id: string;
  view_id?: string;
  name: string;
  consumer: string;
  version: number;
  expires_at: string;
  revoked_at?: string;
  reads: number;
  last_read_at?: string;
  created_by: string;
  created_at: string;
}

/** Un comentario de un registro. Los hilos tienen un nivel: `parent_id` es un comentario raíz. */
export interface BasesComment {
  id: string;
  record_id: string;
  parent_id?: string;
  /** Vacío en una lápida (`deleted`). */
  author_sub: string;
  author_name?: string;
  body: string;
  created_at: string;
  /** Para pintar el botón; el borrado lo vuelve a decidir el servicio. */
  can_delete: boolean;
  /** Se borró, pero tiene respuestas: sale sin texto ni autor. */
  deleted?: boolean;
}

/** Versión del contrato de tiempo real que habla este cliente (flujo de cambios y celdas). */
export const BASES_REALTIME_VERSION = 1;

/**
 * Un cambio del flujo en vivo de una base. Dice QUÉ ha cambiado, no trae datos: el
 * registro se vuelve a pedir con `getRecord`, que autoriza la lectura.
 */
export interface BasesChange {
  /** `record.create|update|link|delete`, `field.*`, `table.*`, `view.*`, `comment.*`, `base.update` o `access`. */
  action: string;
  table_id?: string;
  record_id?: string;
  field_id?: string;
  actor?: string;
  /** La operación de celda que lo causó: el cliente reconoce el eco de las suyas. */
  op_id?: string;
}

/** Una pestaña con la base abierta y, si lo dice, la celda en la que está. */
export interface BasesPresence {
  conn: string;
  sub: string;
  name?: string;
  table_id?: string;
  record_id?: string;
  field_id?: string;
}

/** Lo que contesta una operación de celda. */
export interface BasesCellResult {
  record: BasesRecord;
  /** Había un valor que quien escribe no había visto. */
  conflict: boolean;
  /**
   * No se ha escrito nada: `record` es lo que hay. Sin él, un `conflict` es de un servicio
   * anterior, que escribe igual y se queda con lo último.
   */
  rejected?: boolean;
  /** La operación ya se había aplicado: no se ha vuelto a escribir. */
  replayed: boolean;
}

/** Un script de usuario de una base (ADR 0069). El código corre aislado en el navegador. */
export type BasesScriptScope = 'private' | 'shared';
export type BasesScriptStatus = 'draft' | 'pending' | 'approved' | 'rejected';
export type BasesScriptOutcome = 'ok' | 'error' | 'denied' | 'timeout' | 'limit';

export interface BasesScript {
  id: string;
  base_id: string;
  name: string;
  scope: BasesScriptScope;
  author_sub: string;
  created_at: string;
  latest_version: number;
  /** 0 = ninguna versión aprobada. */
  approved_version: number;
}

/** Una versión inmutable: editar crea otra, en borrador. */
export interface BasesScriptVersion {
  script_id: string;
  version: number;
  code?: string;
  /** SHA-256 del código: lo que una aprobación avala. */
  code_hash: string;
  /** El manifiesto canónico, tal como lo guarda el servidor. Se valida antes de usarlo. */
  manifest: unknown;
  status: BasesScriptStatus;
  created_by: string;
  created_at: string;
  reviewed_by?: string;
  reviewed_at?: string;
}

/** Lo que el servidor autoriza a ejecutar: exactamente este código con este manifiesto. */
export interface BasesScriptGrant {
  run_id: number;
  code: string;
  code_hash: string;
  manifest: unknown;
}

/** Una línea del registro de ejecuciones. Sin contenido: quién, qué versión y cómo acabó. */
export interface BasesScriptRun {
  id: number;
  script_id: string;
  version: number;
  code_hash: string;
  sub: string;
  outcome: BasesScriptOutcome | 'running';
  error_code?: string;
  duration_ms?: number;
  ops: number;
  started_at: string;
}

export interface BasesScriptQuota {
  used: { user_runs: number; org_runs: number; user_ms: number };
  limits: { user_runs: number; org_runs: number; user_ms: number };
}

export interface BasesNewField {
  name: string;
  kind: BasesFieldKind;
  choices?: string[];
  link_table_id?: string;
  formula?: string;
  result?: 'number' | 'text';
  /** Solo en un campo de moneda; sin él, el servidor pone EUR. */
  currency?: string;
}

export class BasesClient {
  private readonly http: HttpClient;

  constructor(options: BasesOptions) {
    this.http = new HttpClient({
      baseUrl: options.baseUrl.replace(/\/$/, ''),
      auth: options.auth,
      fetchImpl: options.fetchImpl,
    });
  }

  private send<T>(method: string, path: string, body?: unknown): Promise<T> {
    return this.http.json<T>({
      method,
      path,
      ...(body === undefined
        ? {}
        : { body: JSON.stringify(body), headers: { 'content-type': 'application/json' } }),
    });
  }

  private async sendEmpty(method: string, path: string, body?: unknown): Promise<void> {
    await this.http.request({
      method,
      path,
      ...(body === undefined
        ? {}
        : { body: JSON.stringify(body), headers: { 'content-type': 'application/json' } }),
    });
  }

  listBases(): Promise<BasesBase[]> {
    return this.send('GET', '/bases');
  }
  createBase(name: string, description = ''): Promise<BasesBase> {
    return this.send('POST', '/bases', { name, description });
  }
  getBase(id: string): Promise<BasesBase> {
    return this.send('GET', `/bases/${id}`);
  }
  updateBase(id: string, name: string, description = ''): Promise<void> {
    return this.sendEmpty('PATCH', `/bases/${id}`, { name, description });
  }
  deleteBase(id: string): Promise<void> {
    return this.sendEmpty('DELETE', `/bases/${id}`);
  }

  listTables(baseId: string): Promise<BasesTable[]> {
    return this.send('GET', `/bases/${baseId}/tables`);
  }
  createTable(baseId: string, name: string): Promise<BasesTable> {
    return this.send('POST', `/bases/${baseId}/tables`, { name });
  }
  renameTable(tableId: string, name: string): Promise<void> {
    return this.sendEmpty('PATCH', `/tables/${tableId}`, { name });
  }
  deleteTable(tableId: string): Promise<void> {
    return this.sendEmpty('DELETE', `/tables/${tableId}`);
  }

  // --- Datos externos ---

  async listSources(baseId: string): Promise<BasesSource[]> {
    return (await this.send<{ sources: BasesSource[] }>('GET', `/bases/${baseId}/sources`)).sources;
  }
  createSource(baseId: string, source: BasesNewSource): Promise<BasesSource> {
    return this.send('POST', `/bases/${baseId}/sources`, source);
  }
  /** Cambia un origen (no su tipo). Si pasa a otro servidor sin credencial nueva, la pierde. */
  updateSource(sourceId: string, source: BasesNewSource): Promise<BasesSource> {
    return this.send('PATCH', `/sources/${sourceId}`, source);
  }
  /** Borra un origen; 409 `referenced` si alguna tabla se llena de él. */
  deleteSource(sourceId: string): Promise<void> {
    return this.sendEmpty('DELETE', `/sources/${sourceId}`);
  }
  previewSource(sourceId: string, spec: Record<string, unknown>): Promise<BasesPreview> {
    return this.send('POST', `/sources/${sourceId}/preview`, { spec });
  }
  /** Trae los datos y crea con ellos una tabla que se seguirá llenando de ahí. */
  createFedTable(
    sourceId: string,
    name: string,
    request: BasesFeedRequest,
  ): Promise<{ table: BasesTable; refresh: BasesRefresh }> {
    return this.send('POST', `/sources/${sourceId}/tables`, { name, ...request });
  }
  getFeed(tableId: string): Promise<BasesFeed> {
    return this.send('GET', `/tables/${tableId}/feed`);
  }
  updateFeed(tableId: string, request: BasesFeedRequest): Promise<BasesFeed> {
    return this.send('PATCH', `/tables/${tableId}/feed`, { name: '', ...request });
  }
  /** Deja de llenar la tabla desde fuera: se queda con lo que tiene y se puede editar. */
  detachFeed(tableId: string): Promise<void> {
    return this.sendEmpty('DELETE', `/tables/${tableId}/feed`);
  }
  refreshTable(tableId: string): Promise<BasesRefresh> {
    return this.send('POST', `/tables/${tableId}/refresh`);
  }

  // --- Informes ---

  async listReports(baseId: string): Promise<BasesReportInfo[]> {
    return (await this.send<{ reports: BasesReportInfo[] }>('GET', `/bases/${baseId}/reports`))
      .reports;
  }
  getReport(baseId: string, reportId: string): Promise<BasesReport> {
    return this.send('GET', `/bases/${baseId}/reports/${reportId}`);
  }
  createReport(baseId: string, name: string, content: BasesReportContent): Promise<BasesReport> {
    return this.send('POST', `/bases/${baseId}/reports`, { name, content });
  }
  /** Guarda sobre la versión `rev`; 409 `rev_conflict` si alguien guardó antes. */
  updateReport(
    baseId: string,
    reportId: string,
    change: { rev: number; name?: string; content?: BasesReportContent },
  ): Promise<BasesReportInfo> {
    return this.send('PATCH', `/bases/${baseId}/reports/${reportId}`, change);
  }
  deleteReport(baseId: string, reportId: string): Promise<void> {
    return this.sendEmpty('DELETE', `/bases/${baseId}/reports/${reportId}`);
  }
  async query(baseId: string, queries: BasesQuery[], today: string): Promise<BasesQueryResult[]> {
    return (
      await this.send<{ results: BasesQueryResult[] }>('POST', `/bases/${baseId}/query`, {
        queries,
        today,
      })
    ).results;
  }

  createField(tableId: string, field: BasesNewField): Promise<BasesField> {
    return this.send('POST', `/tables/${tableId}/fields`, field);
  }
  renameField(fieldId: string, name: string): Promise<void> {
    return this.sendEmpty('PATCH', `/fields/${fieldId}`, { name });
  }
  /**
   * Sustituye las opciones de un campo de selección, en ese orden (solo el propietario).
   * Una opción quitada no se borra de los registros: se queda como «retirada».
   */
  setFieldChoices(fieldId: string, choices: string[]): Promise<void> {
    return this.sendEmpty('PATCH', `/fields/${fieldId}`, { choices });
  }
  /** Fija el orden de TODOS los campos de una tabla. Si no coinciden con los de la tabla, 409. */
  reorderFields(tableId: string, fieldIds: string[]): Promise<void> {
    return this.sendEmpty('PUT', `/tables/${tableId}/field-order`, { fields: fieldIds });
  }
  /** Sube un fichero a un campo de adjuntos de un registro. El tipo lo decide el servicio. */
  uploadAttachment(recordId: string, fieldId: string, file: File): Promise<BasesAttachment> {
    return this.http.json<BasesAttachment>({
      method: 'POST',
      path: `/records/${recordId}/attachments`,
      query: { field: fieldId, name: file.name },
      body: file,
      headers: { 'content-type': 'application/octet-stream' },
    });
  }
  deleteAttachment(recordId: string, attachmentId: string): Promise<void> {
    return this.sendEmpty('DELETE', `/records/${recordId}/attachments/${attachmentId}`);
  }

  /** Cambia la expresión de un campo de fórmula (solo el propietario). */
  setFieldFormula(fieldId: string, formula: string): Promise<void> {
    return this.sendEmpty('PATCH', `/fields/${fieldId}`, { formula });
  }
  /** Fija el valor por defecto de un campo (solo el propietario); `null` lo quita. */
  setFieldDefault(fieldId: string, value: BasesValue): Promise<void> {
    return this.sendEmpty('PATCH', `/fields/${fieldId}`, { default: value });
  }
  deleteField(fieldId: string): Promise<void> {
    return this.sendEmpty('DELETE', `/fields/${fieldId}`);
  }

  listRecords(
    tableId: string,
    /** `q` busca en toda la tabla y `sort` (`campo:asc|desc`, hasta 3 separados por
     * comas) sustituye el orden de la vista; ninguno de los dos se guarda en ella. */
    opts: BasesReading & { limit?: number; cursor?: string } = {},
  ): Promise<BasesRecordPage> {
    return this.http.json<BasesRecordPage>({ path: `/tables/${tableId}/records`, query: opts });
  }
  /** El pie de la rejilla: cuántos registros pasan la lectura y las cifras de cada columna. */
  summary(tableId: string, reading: BasesReading = {}): Promise<BasesSummary> {
    return this.http.json<BasesSummary>({ path: `/tables/${tableId}/summary`, query: reading });
  }
  /**
   * `today` es el día de quien da el alta: el de un campo con defecto «hoy». Sin él vale
   * el del servidor, que en UTC va por detrás de Europa cada noche.
   */
  createRecord(
    tableId: string,
    data: Record<string, BasesValue>,
    links?: Record<string, string[]>,
    today?: string,
  ): Promise<BasesRecord> {
    return this.http.json<BasesRecord>({
      method: 'POST',
      path: `/tables/${tableId}/records`,
      ...(today ? { query: { today } } : {}),
      body: JSON.stringify({ data, links }),
      headers: { 'content-type': 'application/json' },
    });
  }
  /** Copia un registro (valores y enlaces; los adjuntos no) en uno nuevo de su tabla. */
  duplicateRecord(recordId: string): Promise<BasesRecord> {
    return this.send('POST', `/records/${recordId}/duplicate`);
  }
  /** `rev` es la versión que se vio: si otra persona escribió entretanto, 409 `rev_conflict`. */
  updateRecord(
    recordId: string,
    rev: number,
    data: Record<string, BasesValue>,
    links?: Record<string, string[]>,
  ): Promise<BasesRecord> {
    return this.send('PATCH', `/records/${recordId}`, { rev, data, links });
  }
  getRecord(recordId: string): Promise<BasesRecord> {
    return this.send('GET', `/records/${recordId}`);
  }
  /**
   * Operación de celda: escribe UN campo sin pedir la versión del registro (dos personas
   * en celdas distintas no se estorban).
   * `expected` es lo que se veía en la celda: si ya no es eso, no se escribe y la
   * respuesta lo dice (`rejected`). Sin `expected` se escribe siempre.
   * `opId` (UUID) hace la operación idempotente: repetirla no la aplica dos veces.
   */
  writeCell(
    recordId: string,
    fieldId: string,
    celda: { value?: BasesValue; links?: string[]; expected?: BasesValue },
    opId: string,
  ): Promise<BasesCellResult> {
    return this.http.json<BasesCellResult>({
      method: 'PUT',
      path: `/records/${recordId}/cells/${fieldId}`,
      query: {
        v: BASES_REALTIME_VERSION,
        on_conflict: celda.expected === undefined ? undefined : 'reject',
      },
      body: JSON.stringify(celda),
      headers: { 'content-type': 'application/json', 'idempotency-key': opId },
    });
  }
  /** Latido de presencia: quién es lo pone el servicio; aquí solo la pestaña y la celda. */
  heartbeat(
    baseId: string,
    p: { conn: string; table_id?: string; record_id?: string; field_id?: string },
  ): Promise<void> {
    return this.sendEmpty('PUT', `/bases/${baseId}/presence`, p);
  }

  /** `force` quita los enlaces que apuntan al registro; solo el propietario. */
  deleteRecord(recordId: string, force = false): Promise<void> {
    return this.sendEmpty('DELETE', `/records/${recordId}${force ? '?force=true' : ''}`);
  }

  listComments(recordId: string): Promise<BasesComment[]> {
    return this.send('GET', `/records/${recordId}/comments`);
  }
  /** Comentar exige rol comentarista o superior. `parentId` responde a un comentario raíz. */
  createComment(recordId: string, body: string, parentId?: string): Promise<BasesComment> {
    return this.send('POST', `/records/${recordId}/comments`, {
      body,
      ...(parentId ? { parent_id: parentId } : {}),
    });
  }
  /** Lo borra quien lo escribió o quien modera (editor o propietario). */
  deleteComment(commentId: string): Promise<void> {
    return this.sendEmpty('DELETE', `/comments/${commentId}`);
  }

  listViews(tableId: string): Promise<BasesView[]> {
    return this.send('GET', `/tables/${tableId}/views`);
  }
  createView(
    tableId: string,
    view: { name: string; kind: BasesViewKind; config: BasesViewConfig },
  ): Promise<BasesView> {
    return this.send('POST', `/tables/${tableId}/views`, view);
  }
  /** Cambia el nombre y/o la configuración de una vista; el tipo no se cambia. */
  updateView(
    viewId: string,
    cambio: { name?: string; config?: BasesViewConfig },
  ): Promise<BasesView> {
    return this.send('PATCH', `/views/${viewId}`, cambio);
  }
  deleteView(viewId: string): Promise<void> {
    return this.sendEmpty('DELETE', `/views/${viewId}`);
  }

  listFormLinks(viewId: string): Promise<BasesFormLink[]> {
    return this.send('GET', `/views/${viewId}/form-links`);
  }
  /** Crea un enlace público (solo el propietario). `token` no se puede volver a leer. */
  createFormLink(
    viewId: string,
    opts: { max_responses?: number; expires_at?: string } = {},
  ): Promise<BasesFormLink & { token: string }> {
    return this.send('POST', `/views/${viewId}/form-links`, opts);
  }
  revokeFormLink(linkId: string): Promise<void> {
    return this.sendEmpty('DELETE', `/form-links/${linkId}`);
  }

  listConnections(baseId: string): Promise<BasesConnection[]> {
    return this.send('GET', `/bases/${baseId}/connections`);
  }
  /** Concede la lectura de una tabla (o de una vista) a un consumidor; solo el propietario. */
  createConnection(
    tableId: string,
    opts: { name: string; view_id?: string; days?: number; consumer?: BasesConsumer },
  ): Promise<BasesConnection & { token: string }> {
    return this.send('POST', `/tables/${tableId}/connections`, opts);
  }
  revokeConnection(connectionId: string): Promise<void> {
    return this.sendEmpty('DELETE', `/connections/${connectionId}`);
  }
  /** Cambia el token: el anterior deja de valer en el acto y la versión sube. */
  rotateConnection(connectionId: string): Promise<{ version: number; token: string }> {
    return this.send('POST', `/connections/${connectionId}/rotate`);
  }

  listPermissions(baseId: string): Promise<BasesPermission[]> {
    return this.send('GET', `/bases/${baseId}/permissions`);
  }
  /**
   * Concede a toda la organización, a un grupo (por su nombre) o a una persona. A una
   * persona se le concede por su `email`: el servicio la resuelve en el directorio y
   * contesta 422 `not_a_member` si no es de la organización. A alguien de OTRA
   * organización (`external`), por `query`: su @usuario o su dirección (422 `is_member`
   * si resulta ser de la propia).
   */
  grantPermission(
    baseId: string,
    p: Pick<BasesPermission, 'principal_kind' | 'role'> & {
      principal_id?: string;
      email?: string;
      query?: string;
      table_id?: string;
    },
  ): Promise<BasesPermission> {
    return this.send('POST', `/bases/${baseId}/permissions`, p);
  }
  revokePermission(baseId: string, permissionId: string): Promise<void> {
    return this.sendEmpty('DELETE', `/bases/${baseId}/permissions/${permissionId}`);
  }

  /** Los grupos de quien llama (los de su token), para ofrecerlos al compartir. */
  async myGroups(): Promise<string[]> {
    return (await this.send<{ groups: string[] }>('GET', '/groups')).groups;
  }
  /**
   * Da la propiedad a otra persona de la organización, por su dirección. Quien llama
   * queda como editor. Solo el propietario.
   */
  transferBase(baseId: string, email: string): Promise<void> {
    return this.sendEmpty('POST', `/bases/${baseId}/transfer`, { email });
  }

  listAudit(
    baseId: string,
    opts: { before?: number; limit?: number } = {},
  ): Promise<BasesAuditEntry[]> {
    return this.http.json<BasesAuditEntry[]>({ path: `/bases/${baseId}/audit`, query: opts });
  }

  // --- Scripts de usuario (ADR 0069): cuelgan de la base ---
  listScripts(baseId: string): Promise<{ scripts: BasesScript[]; can_review: boolean }> {
    return this.send('GET', `/bases/${baseId}/scripts`);
  }
  getScript(
    baseId: string,
    scriptId: string,
  ): Promise<{ script: BasesScript; versions: BasesScriptVersion[]; can_review: boolean }> {
    return this.send('GET', `/bases/${baseId}/scripts/${scriptId}`);
  }
  createScript(
    baseId: string,
    s: { name: string; scope: BasesScriptScope; code: string; manifest: unknown },
  ): Promise<{ script: BasesScript; version: BasesScriptVersion }> {
    return this.send('POST', `/bases/${baseId}/scripts`, s);
  }
  addScriptVersion(
    baseId: string,
    scriptId: string,
    v: { code: string; manifest: unknown },
  ): Promise<{ version: BasesScriptVersion }> {
    return this.send('POST', `/bases/${baseId}/scripts/${scriptId}/versions`, v);
  }
  setScriptScope(baseId: string, scriptId: string, scope: BasesScriptScope): Promise<void> {
    return this.sendEmpty('PUT', `/bases/${baseId}/scripts/${scriptId}/scope`, { scope });
  }
  deleteScript(baseId: string, scriptId: string): Promise<void> {
    return this.sendEmpty('DELETE', `/bases/${baseId}/scripts/${scriptId}`);
  }
  proposeScriptVersion(baseId: string, scriptId: string, version: number): Promise<void> {
    return this.sendEmpty(
      'POST',
      `/bases/${baseId}/scripts/${scriptId}/versions/${version}/propose`,
    );
  }
  /** `codeHash` es el del código que se ha revisado: si no es el de la versión, 409. */
  reviewScriptVersion(
    baseId: string,
    scriptId: string,
    version: number,
    decision: 'approve' | 'reject',
    codeHash: string,
  ): Promise<void> {
    return this.sendEmpty(
      'POST',
      `/bases/${baseId}/scripts/${scriptId}/versions/${version}/review`,
      { decision, code_hash: codeHash },
    );
  }
  /** Autoriza una ejecución y reserva la cuota. 403 sin aprobar o sin permiso; 429 sin cuota. */
  authorizeScriptRun(baseId: string, scriptId: string, version: number): Promise<BasesScriptGrant> {
    return this.send('POST', `/bases/${baseId}/scripts/${scriptId}/versions/${version}/runs`);
  }
  closeScriptRun(
    baseId: string,
    runId: number,
    r: { outcome: BasesScriptOutcome; error_code: string; duration_ms: number; ops: number },
  ): Promise<void> {
    return this.sendEmpty('PUT', `/bases/${baseId}/script-runs/${runId}`, r);
  }
  listScriptRuns(
    baseId: string,
    opts: { before?: number; limit?: number } = {},
  ): Promise<{ runs: BasesScriptRun[]; next_before: number }> {
    return this.http.json({ path: `/bases/${baseId}/script-runs`, query: opts });
  }
  scriptQuota(): Promise<BasesScriptQuota> {
    return this.send('GET', '/script-quota');
  }

  /** Crea una tabla nueva a partir de un CSV (solo el propietario). */
  async importCsv(baseId: string, name: string, csv: string): Promise<BasesTable> {
    return this.http.json<BasesTable>({
      method: 'POST',
      path: `/bases/${baseId}/import`,
      query: { name },
      body: csv,
      headers: { 'content-type': 'text/csv' },
    });
  }
}
