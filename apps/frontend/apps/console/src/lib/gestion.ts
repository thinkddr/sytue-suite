/**
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Tipos y lógica pura de las herramientas de gestión de personas de la consola:
 * acceso efectivo, bajas recuperables, historial de lotes, export del directorio,
 * dispositivos y rangos de la auditoría. Sin red ni DOM: lo usan a la vez el BFF
 * (`admin.ts`, solo servidor) y las islas, y se prueba en Bun.
 */
import { contiene } from '@sytue/i18n';
import type { Device } from './types.js';

// ---- Acceso efectivo (GET /admin/users/{id}/effective-access) ----

export interface Concesion {
  permission: string;
  /**
   * De dónde sale el permiso, que es lo que hay que tocar para quitarlo:
   * `rol_integrado`, `rol_personalizado` o `elevacion_temporal`. Texto abierto: una
   * fuente nueva en Sytue ID se enseña tal cual en vez de romper la ficha.
   */
  source: string;
  /** Nombre del rol personalizado, o el rol al que se elevó. */
  detail?: string;
  /** Hora de apagado de una elevación temporal. */
  expires_at?: string;
}

export interface AccesoEfectivo {
  role: string;
  permissions: Concesion[];
  custom_roles: { id: string; name: string; permissions: string[] }[];
  groups: string[];
  pending_elevations: { id: string; role: string; requested_at: string; justification?: string }[];
  as_of: string;
}

// ---- Sesiones de una persona (GET /admin/users/{id}/sessions) ----

export interface SesionAdmin {
  id: string;
  ip: string;
  user_agent: string;
  device: string;
  amr: string[];
  auth_time: string;
  expires_at: string;
}

/** ¿Entró con segundo factor? `amr` es el RFC 8176: otp, hwk, swk, mfa… */
export function conSegundoFactor(amr: readonly string[]): boolean {
  return amr.some((m) => m === 'mfa' || m === 'otp' || m === 'hwk' || m === 'swk' || m === 'sms');
}

// ---- Bajas recuperables (GET /admin/users/closed) ----

export interface CuentaCerrada {
  id: string;
  email: string;
  name: string;
  closed_at: string;
  closed_by?: string;
  reason?: string;
  restorable_until: string;
}

/** Días enteros que quedan para poder restaurar (0 si ya no se puede). */
export function diasParaRestaurar(hasta: string, ahora: number): number {
  const ms = Date.parse(hasta) - ahora;
  return Number.isFinite(ms) && ms > 0 ? Math.ceil(ms / 86_400_000) : 0;
}

// ---- Lotes (POST /admin/users/bulk y GET /admin/jobs) ----

export interface ResultadoLote {
  id: string;
  ok: boolean;
  code?: string;
  sessions_revoked?: number;
}

export interface TrabajoLote {
  id: string;
  /** suspend | reactivate | revoke_sessions | set_role */
  action: string;
  total: number;
  done: number;
  /** ejecutando | terminado | cancelado | interrumpido */
  status: string;
  cancel_requested?: boolean;
  created_at: string;
  finished_at?: string | null;
  results?: ResultadoLote[];
}

/** Los que NO se aplicaron, con su código estable (el texto lo pone la pantalla). */
export function fallosDelLote(results: readonly ResultadoLote[] | undefined): ResultadoLote[] {
  return (results ?? []).filter((r) => !r.ok);
}

/**
 * Lo que cabe seleccionar de una vez: el servicio acota un lote a 200 personas
 * (`bulkMax` en Sytue ID), así que «todas las visibles» se queda en esas y lo dice.
 */
export const MAX_LOTE = 200;

export function seleccionarVisibles(ids: readonly string[]): {
  ids: Set<string>;
  recortado: boolean;
} {
  return { ids: new Set(ids.slice(0, MAX_LOTE)), recortado: ids.length > MAX_LOTE };
}

// ---- Export del directorio ----

/** Fila del directorio tal y como la devuelve Sytue ID (GET /admin/users). */
export interface FilaDirectorio {
  email: string;
  name: string;
  role: string;
  status: string;
  mfa_enabled: boolean;
  email_verified: boolean;
  department?: string;
  title?: string;
  location?: string;
  created_at: string;
}

export const COLUMNAS_DIRECTORIO = [
  'email',
  'name',
  'role',
  'status',
  'mfa',
  'email_verified',
  'department',
  'title',
  'location',
  'created_at',
] as const;

/**
 * El directorio en CSV. `celda` es la que neutraliza fórmulas y entrecomilla (la
 * misma del export de auditoría): los nombres y los departamentos los escribe
 * gente, y quien abre el fichero lo hace en una hoja de cálculo.
 */
export function csvDirectorio(
  filas: readonly FilaDirectorio[],
  celda: (s: string) => string,
): string {
  const lineas = [COLUMNAS_DIRECTORIO.join(',')];
  for (const f of filas) {
    lineas.push(
      [
        f.email,
        f.name,
        f.role,
        f.status,
        f.mfa_enabled ? 'yes' : 'no',
        f.email_verified ? 'yes' : 'no',
        f.department ?? '',
        f.title ?? '',
        f.location ?? '',
        f.created_at,
      ]
        .map(celda)
        .join(','),
    );
  }
  return lineas.join('\r\n') + '\r\n';
}

// ---- Dispositivos de la organización ----

export type FiltroConfianza = '' | 'trusted' | 'untrusted';

/** Busca por persona, dispositivo o IP (sin acentos) y filtra por confianza. */
export function filtrarDispositivos(
  lista: Device[],
  q: string,
  confianza: FiltroConfianza,
): Device[] {
  const texto = q.trim();
  if (!texto && !confianza) return lista;
  return lista.filter((d) => {
    if (confianza === 'trusted' && !d.trusted) return false;
    if (confianza === 'untrusted' && d.trusted) return false;
    if (!texto) return true;
    return [d.userEmail, d.userName, d.name, d.lastIp].some(
      (v) => Boolean(v) && contiene(v ?? '', texto),
    );
  });
}

/** Los que llevan `dias` sin usarse. Sin fecha no se afirma que lleven tiempo parados. */
export function sinUsoDesde(lista: Device[], dias: number, ahora: number): Device[] {
  return dias === 0
    ? lista
    : lista.filter((d) => Date.parse(d.lastSeen) <= ahora - dias * 86_400_000);
}

// ---- Auditoría ----

/**
 * Rango «desde hace N días hasta hoy» en el formato de los campos de fecha
 * (YYYY-MM-DD, hora LOCAL de quien mira: «hoy» es el suyo, no el de UTC). Con
 * N = 0 es solo hoy.
 */
export function rangoRapido(dias: number, ahora: Date): { since: string; until: string } {
  const dia = (d: Date) =>
    `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
  const desde = new Date(ahora.getFullYear(), ahora.getMonth(), ahora.getDate() - dias);
  return { since: dia(desde), until: dia(ahora) };
}

// ---- Fuentes retenidas de quien se va (GET/POST /admin/retained-sources) ----

/**
 * Una app de alguien que ya no es miembro, con su copia del servidor congelada
 * desde que la pasó a su bóveda. `epoch` identifica ESA congelación: el «soltar»
 * la devuelve, y si entretanto cambió, Sytue ID contesta `stale` en vez de soltar
 * otra cosa que quien confirmó no vio.
 */
export interface FuenteRetenida {
  product: string;
  epoch: string;
  mode: string;
  started_at: string;
  /** Se puede soltar desde la consola con la situación de la cuenta. */
  releasable: boolean;
}

/**
 * Cuándo salió de la organización un ex miembro con la cuenta viva (D6). Lo suyo
 * no se suelta solo hasta `grace_until`: si quitarle fue un error y vuelve antes,
 * lo encuentra como lo dejó. El «soltar» de la consola NO espera, y no se deshace.
 */
export interface SalidaDeMiembro {
  /** Cuándo se le quitó. Falta si se fue antes de que Sytue ID lo anotara. */
  at?: string;
  /** Sin `at`: se fue antes de esto. */
  before?: string;
  grace_until: string;
}

/**
 * Una persona con fuentes retenidas en la organización. `situation` es el caso de
 * `merge.DecidirSueltaDeAdministracion` (former_member, deleted, erasing, closed,
 * restorable o unknown); los miembros activos o suspendidos no salen nunca.
 */
export interface PersonaConFuentes {
  subject: string;
  name?: string;
  email?: string;
  situation: string;
  sources: FuenteRetenida[];
  /** Solo de un ex miembro con la cuenta viva. */
  departure?: SalidaDeMiembro;
}

/**
 * Qué pasó con cada producto al soltar. `merging`: una fusión tiene cerrada la
 * organización y no se soltó nada; se repite cuando acabe, no es un fallo.
 */
export type ResultadoSoltar = 'released' | 'stale' | 'not_releasable' | 'merging' | 'error';

export interface ResultadoSoltarFuente {
  product: string;
  result: ResultadoSoltar;
  epoch?: string;
}

/** El cuerpo de POST /admin/retained-sources/release. */
export interface PeticionSoltarFuentes {
  subject: string;
  items: { product: string; epoch: string }[];
  /**
   * La casilla de «entiendo que se pierde lo escrito solo en la bóveda». La
   * pantalla siempre manda `true`; el BFF reenvía lo que llegue y Sytue ID
   * rechaza lo demás con `discard_private_writes_required`.
   */
  discard_private_writes: boolean;
}

const texto = (v: unknown): string => (typeof v === 'string' ? v : '');

/** Un instante que se puede leer, o '' si no lo es. */
const instante = (v: unknown): string => (Number.isNaN(Date.parse(texto(v))) ? '' : texto(v));

/**
 * La salida de un ex miembro, sin confiar en su forma: sin `grace_until` o sin
 * saber ni `at` ni `before`, no se dice nada (mejor callar que afirmar una fecha
 * que no es).
 */
function salidaDe(raw: unknown): SalidaDeMiembro | undefined {
  if (!raw || typeof raw !== 'object') return undefined;
  const d = raw as Record<string, unknown>;
  const at = instante(d.at);
  const before = instante(d.before);
  const grace = instante(d.grace_until);
  if (!grace || (!at && !before)) return undefined;
  return at ? { at, grace_until: grace } : { before, grace_until: grace };
}

/** Lo que la pantalla dice de una salida en un momento dado. */
export interface ResumenDeSalida {
  /** Hace cuántos días enteros se le quitó o, si no se sabe, antes de qué fecha se fue. */
  salio: { dias: number } | { antesDe: string };
  /** Hasta cuándo recuperaría lo suyo si vuelve; falta si la gracia ya pasó. */
  graciaHasta?: string;
}

const DIA = 86_400_000;

/**
 * Hace cuántos días salió (o antes de qué fecha) y, si la gracia no ha pasado,
 * hasta cuándo puede volver sin perder nada. La gracia termina en `grace_until`
 * justo: en ese instante ya no se promete nada.
 */
export function resumenDeSalida(s: SalidaDeMiembro, ahora: number): ResumenDeSalida {
  const salio = s.at
    ? { dias: Math.max(0, Math.floor((ahora - Date.parse(s.at)) / DIA)) }
    : { antesDe: s.before ?? '' };
  return Date.parse(s.grace_until) > ahora ? { salio, graciaHasta: s.grace_until } : { salio };
}

/**
 * El listado de Sytue ID, sin confiar en su forma: una persona sin `subject` o sin
 * fuentes no se pinta, y `releasable` solo es verdad si viene `true` (una casilla
 * que se ofrece y luego sale `not_releasable` dice algo que no era).
 */
export function personasConFuentes(raw: unknown): PersonaConFuentes[] {
  if (!Array.isArray(raw)) return [];
  const out: PersonaConFuentes[] = [];
  for (const p of raw as Record<string, unknown>[]) {
    if (!p || typeof p !== 'object' || !texto(p.subject)) continue;
    const sources = (Array.isArray(p.sources) ? (p.sources as Record<string, unknown>[]) : [])
      .filter((f) => f && typeof f === 'object' && texto(f.product) && texto(f.epoch))
      .map((f) => ({
        product: texto(f.product),
        epoch: texto(f.epoch),
        mode: texto(f.mode),
        started_at: texto(f.started_at),
        releasable: f.releasable === true,
      }));
    if (sources.length === 0) continue;
    const departure = salidaDe(p.departure);
    out.push({
      subject: texto(p.subject),
      ...(texto(p.name) ? { name: texto(p.name) } : {}),
      ...(texto(p.email) ? { email: texto(p.email) } : {}),
      situation: texto(p.situation) || 'unknown',
      sources,
      ...(departure ? { departure } : {}),
    });
  }
  return out;
}

const RESULTADOS: ReadonlySet<string> = new Set([
  'released',
  'stale',
  'not_releasable',
  'merging',
  'error',
]);

/**
 * Los resultados del «soltar». Un resultado que no se reconoce cuenta como `error`:
 * decir «soltado» de algo que el servidor no confirmó es justo lo que no puede pasar.
 */
export function resultadosDeSoltar(raw: unknown): ResultadoSoltarFuente[] {
  if (!Array.isArray(raw)) return [];
  return (raw as Record<string, unknown>[])
    .filter((r) => r && typeof r === 'object' && texto(r.product))
    .map((r) => {
      const result = RESULTADOS.has(texto(r.result))
        ? (texto(r.result) as ResultadoSoltar)
        : 'error';
      return {
        product: texto(r.product),
        result,
        ...(result === 'released' && texto(r.epoch) ? { epoch: texto(r.epoch) } : {}),
      };
    });
}

/**
 * La petición con lo marcado: solo lo que se puede soltar, cada producto una vez y
 * con la época que se enseñó. `null` si no queda nada que pedir.
 */
export function peticionDeSoltar(
  persona: PersonaConFuentes,
  marcados: ReadonlySet<string>,
): PeticionSoltarFuentes | null {
  const items: PeticionSoltarFuentes['items'] = [];
  for (const f of persona.sources) {
    if (!f.releasable || !marcados.has(f.product)) continue;
    if (items.some((i) => i.product === f.product)) continue;
    items.push({ product: f.product, epoch: f.epoch });
  }
  return items.length === 0
    ? null
    : { subject: persona.subject, items, discard_private_writes: true };
}

/** Los productos de cada resultado, en el orden en que vinieron. */
export function productosPorResultado(
  resultados: readonly ResultadoSoltarFuente[],
): Record<ResultadoSoltar, string[]> {
  const out: Record<ResultadoSoltar, string[]> = {
    released: [],
    stale: [],
    not_releasable: [],
    merging: [],
    error: [],
  };
  for (const r of resultados) out[r.result].push(r.product);
  return out;
}

/** Qué decir cuando Sytue ID rechaza el «soltar» entero. */
export type RechazoDeSoltar = 'nada' | 'esMiembro' | 'noSoltable' | 'fallo';

/**
 * El rechazo de un «soltar» entero, a lo que la pantalla puede afirmar:
 *
 * - `nada`: 404, ya no tiene nada retenido aquí.
 * - `esMiembro`: vuelve a ser miembro activo; solo esa persona suelta lo suyo.
 * - `noSoltable`: no se ha tocado nada y desde aquí no se puede: lo de un owner
 *   dado de baja solo lo suelta otro owner (`retained_source_owner_only`), o el
 *   despliegue aún no suelta fuentes (`retained_source_release_disabled`).
 * - `fallo`: cualquier otra cosa; la pantalla no sabe qué quedó y manda a la lista.
 */
export function rechazoDeSoltar(status: number, code: string | undefined): RechazoDeSoltar {
  if (status === 404) return 'nada';
  if (code === 'retained_source_not_releasable') return 'esMiembro';
  if (code === 'retained_source_owner_only' || code === 'retained_source_release_disabled') {
    return 'noSoltable';
  }
  return 'fallo';
}

// ---- Direcciones de correo de la organización (GET /admin/mailboxes) ----

export interface DireccionDeCorreo {
  address: string;
  /** false = es un alias. */
  primary: boolean;
  userId: string;
  name: string;
  /** Correo con el que entra la persona. */
  email: string;
}

/** Tope del motivo de una baja, el mismo que aplica Sytue ID. */
export const MAX_MOTIVO_BAJA = 500;
