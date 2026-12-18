/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * LO QUE IMPIDE FUSIONAR DOS ORGANIZACIONES, DICHO ANTES DE PEDIR NADA (decisión D2
 * del dueño, 2026-12-07).
 *
 * Es la forma de `GET /api/v1/platform/merges/preflight` y del `details` del 409
 * `merge_blocked` (services/id/internal/merge/bloqueos.go): por organización,
 * servicio, producto y tipo, cuántas personas hay detrás —sin nombres— y cuántas
 * ya no tienen cuenta, cuántas la tienen dada de baja pero aún restaurable y cuántas
 * no son cuentas. Vive aparte de `platform.ts` porque esa arrastra el wiring del BFF
 * y esto lo usa la isla del navegador.
 */
import type { ConsoleMessageKey, T } from '../i18n/index.js';
import type { OrgMerge, PlatformApproval } from './platform.js';
import { SIN_ROOMS, motivoSinRooms } from './sin-rooms.js';

/** Los tipos que manda Sytue ID. Uno que no se conozca se enseña como `otro`. */
export const TIPOS_DE_BLOQUEO = [
  'fuente',
  'copia',
  'en_las_dos',
  'boveda',
  'entrada',
  'matrix',
  'documentos',
  'choque',
  'rechazo',
  'retencion',
  'otro',
] as const;
export type TipoDeBloqueo = (typeof TIPOS_DE_BLOQUEO)[number];

export interface BloqueoDeFusion {
  org: 'source' | 'target';
  service: string;
  product: string;
  kind: string;
  people: number;
  /** Sin cuenta: purgada, baja propia, baja por solicitud RGPD o ventana vencida. */
  gone: number;
  /**
   * Dadas de baja por un administrador y aún dentro de su ventana: no son «idas»,
   * porque restaurarlas les devuelve la cuenta. Opcional: un Sytue ID anterior no
   * lo manda.
   */
  restorable?: number;
  /** `sub` que no son cuentas de Sytue ID (un destinatario por correo, un cliente). */
  external?: number;
  rows: number;
  /**
   * En un `rechazo`, el motivo con el que el servicio lo rechaza (el mensaje de su
   * gancho de fusión, en español). Es lo único que dice qué hay que cambiar.
   */
  detail?: string;
  /**
   * Fuente que, si sus personas la sueltan, deja de bloquear. Sytue ID lo dice solo
   * si es verdad para TODAS las de la línea: que sus copias se sepan retirar, y que
   * a ninguna le quede otra cosa que soltar no quite (historia de soltar en la otra
   * organización, la entrada privada…). En la duda no lo dice. Mail no suelta nunca.
   */
  releasable?: boolean;
  tables: string[];
}

/**
 * Lo que no se ha podido comprobar. Unos se pasan solos (`sin_conexion` y `error`,
 * que Sytue ID solo pone a un fallo de red, de bloqueo o de recursos) y los demás
 * salen igual cada vez: para esos, «vuelve a intentarlo» sería mandar a alguien a
 * dar vueltas. Cada línea dice cuál es.
 */
export type TipoDeProblema =
  | 'sin_conexion'
  | 'error'
  | 'error_persistente'
  | 'sin_politica'
  | 'clave_no_comprobable'
  /**
   * Claves repetidas en un servicio cuyo gancho se ha negado a fusionar (un
   * `rechazo`): no se sabe si las juntaría, porque se ha negado antes. Se ven al
   * volver a comprobar, una vez resuelto el rechazo.
   */
  | 'tras_rechazo';

export interface ProblemaDeFusion {
  service: string;
  /** Un Sytue ID más nuevo puede mandar uno que aquí no se conoce: ver `problemasDelInforme`. */
  kind: TipoDeProblema | (string & {});
  detail: string;
}

/**
 * Lo que no bloquea porque ya no sirve a nadie (D2, tanda 2): copias de una época
 * que dejó de ser la vigente, o la entrada privada de una época soltada. Se dice
 * para que quien fusiona sepa qué va a pasar antes de pedir la firma de nadie.
 */
export interface MuertaDeFusion {
  org: 'source' | 'target';
  service: string;
  product: string;
  /** `copia` o `entrada`. */
  kind: string;
  people: number;
  rows: number;
  /** La fusión las borra: solo las copias del origen. El resto se queda. */
  purge: boolean;
  tables: string[];
}

export interface InformeDeFusion {
  ok: boolean;
  blockers: BloqueoDeFusion[];
  problems: ProblemaDeFusion[];
  /** Opcional: un Sytue ID anterior a la tanda 2 no lo manda. */
  dead?: MuertaDeFusion[];
}

/** La ruta del informe bajo el BFF de plataforma (`/api/platform`). */
export function rutaDelInforme(source: string, target: string): string {
  const q = new URLSearchParams({ source_org_id: source, target_org_id: target });
  return `/merges/preflight?${q.toString()}`;
}

/** Una línea del informe ya en el idioma de quien mira. */
export interface LineaDeBloqueo {
  /** Organización, servicio (y producto si es otro) y tipo. */
  titulo: string;
  /** Personas o filas, y cuántas personas ya no tienen cuenta. */
  cuantos: string;
  /** Lo que puede hacer el operador. Nunca «pide que lo suelten»: ver bloqueos.go. */
  queHacer: string;
}

// Claves escritas enteras y no con plantilla: así el compilador comprueba que existen
// y el guardián de claves sin usar las ve. Los cuatro cifrados comparten qué hacer.
const ETIQUETA: Record<TipoDeBloqueo, ConsoleMessageKey> = {
  fuente: 'platform.merge.blocked.kind.fuente',
  copia: 'platform.merge.blocked.kind.copia',
  en_las_dos: 'platform.merge.blocked.kind.enLasDos',
  boveda: 'platform.merge.blocked.kind.boveda',
  entrada: 'platform.merge.blocked.kind.entrada',
  matrix: 'platform.merge.blocked.kind.matrix',
  documentos: 'platform.merge.blocked.kind.documentos',
  choque: 'platform.merge.blocked.kind.choque',
  rechazo: 'platform.merge.blocked.kind.rechazo',
  retencion: 'platform.merge.blocked.kind.retencion',
  otro: 'platform.merge.blocked.kind.otro',
};
const QUE_HACER: Record<TipoDeBloqueo, ConsoleMessageKey> = {
  fuente: 'platform.merge.blocked.help.fuente',
  copia: 'platform.merge.blocked.help.copia',
  en_las_dos: 'platform.merge.blocked.help.enLasDos',
  boveda: 'platform.merge.blocked.help.cifrado',
  entrada: 'platform.merge.blocked.help.cifrado',
  matrix: 'platform.merge.blocked.help.cifrado',
  documentos: 'platform.merge.blocked.help.cifrado',
  choque: 'platform.merge.blocked.help.choque',
  rechazo: 'platform.merge.blocked.help.rechazo',
  retencion: 'platform.merge.blocked.help.retencion',
  otro: 'platform.merge.blocked.help.otro',
};
const PROBLEMA: Record<TipoDeProblema, ConsoleMessageKey> = {
  sin_conexion: 'platform.merge.problem.sinConexion',
  error: 'platform.merge.problem.error',
  error_persistente: 'platform.merge.problem.errorPersistente',
  sin_politica: 'platform.merge.problem.sinPolitica',
  clave_no_comprobable: 'platform.merge.problem.claveNoComprobable',
  tras_rechazo: 'platform.merge.problem.trasRechazo',
};

function tipo(kind: string): TipoDeBloqueo {
  return (TIPOS_DE_BLOQUEO as readonly string[]).includes(kind) ? (kind as TipoDeBloqueo) : 'otro';
}

/**
 * Las líneas del informe. Quien ya no tiene cuenta no puede soltar ni vaciar nada:
 * su línea lo dice aparte, porque para él «qué hacer» no puede ser «liberarlo». Quien
 * tiene la baja aún restaurable y lo que no es una cuenta van cada uno aparte: no
 * son lo mismo que una cuenta que ya no vuelve.
 */
export function lineasDelInforme(informe: InformeDeFusion, t: T): LineaDeBloqueo[] {
  return informe.blockers.map((b) => {
    const k = tipo(b.kind);
    const donde = b.product && b.product !== b.service ? `${b.service} (${b.product})` : b.service;
    const org =
      b.org === 'target'
        ? t('platform.merge.blocked.org.target')
        : t('platform.merge.blocked.org.source');
    let cuantos =
      b.people > 0
        ? t('platform.merge.blocked.people', { count: b.people })
        : t('platform.merge.blocked.rows', { count: b.rows });
    if (b.gone > 0) cuantos += ` — ${t('platform.merge.blocked.gone', { count: b.gone })}`;
    if ((b.restorable ?? 0) > 0)
      cuantos += ` — ${t('platform.merge.blocked.restorable', { count: b.restorable ?? 0 })}`;
    if ((b.external ?? 0) > 0)
      cuantos += ` — ${t('platform.merge.blocked.external', { count: b.external ?? 0 })}`;
    return {
      titulo: `${org} · ${donde} · ${t(ETIQUETA[k])}`,
      cuantos,
      queHacer: queHacer(b, k, t),
    };
  });
}

function queHacer(b: BloqueoDeFusion, k: TipoDeBloqueo, t: T): string {
  // Donde soltar desbloquea se dice, pero no se manda soltar: es decisión de cada
  // persona y le cuesta lo escrito después.
  if (k === 'fuente' && b.releasable) return t('platform.merge.blocked.help.fuenteSoltable');
  // Un rechazo sin su motivo no dice nada que se pueda hacer: es el servicio quien
  // sabe por qué no lo junta. Sin motivo (no debería pasar), lo genérico.
  if (k === 'rechazo') {
    return b.detail
      ? t('platform.merge.blocked.help.rechazo', { detail: b.detail })
      : t('platform.merge.blocked.help.otro');
  }
  return t(QUE_HACER[k]);
}

/**
 * Lo que no bloquea, una línea por organización, servicio, producto y tipo, con
 * qué le pasará al fusionar. Como en los bloqueos, nunca un nombre.
 */
export function muertasDelInforme(informe: InformeDeFusion, t: T): LineaDeBloqueo[] {
  return (informe.dead ?? []).map((m) => {
    const donde = m.product && m.product !== m.service ? `${m.service} (${m.product})` : m.service;
    const org =
      m.org === 'target'
        ? t('platform.merge.blocked.org.target')
        : t('platform.merge.blocked.org.source');
    const etiqueta =
      m.kind === 'entrada'
        ? t('platform.merge.blocked.kind.entrada')
        : t('platform.merge.blocked.kind.copia');
    return {
      titulo: `${org} · ${donde} · ${etiqueta}`,
      cuantos:
        m.people > 0
          ? t('platform.merge.blocked.people', { count: m.people })
          : t('platform.merge.blocked.rows', { count: m.rows }),
      queHacer: m.purge ? t('platform.merge.dead.purge') : t('platform.merge.dead.keep'),
    };
  });
}

/**
 * Lo que no se ha podido comprobar, una línea por servicio y cada una con su consejo:
 * volver a intentarlo solo donde puede servir. Un tipo que aquí no se conoce no se da
 * por pasajero ni por persistente: se dice que no se ha podido comprobar, sin más.
 */
export function problemasDelInforme(informe: InformeDeFusion, t: T): string[] {
  return informe.problems.map((p) => {
    const clave = Object.hasOwn(PROBLEMA, p.kind)
      ? PROBLEMA[p.kind as TipoDeProblema]
      : 'platform.merge.problem.otro';
    return t(clave, { service: p.service });
  });
}

/**
 * Qué enseña la ventana: `ok`, `blocked` (hay algo que esta versión no sabe mover)
 * o `unverified` (no hay bloqueos, pero algún servicio no se ha podido mirar). Los
 * dos últimos no dejan pedir la fusión, pero no son lo mismo: titular «no está
 * soportada» algo que nadie ha podido mirar diría lo que no se sabe.
 */
export function estadoDelInforme(informe: InformeDeFusion): 'ok' | 'blocked' | 'unverified' {
  if (informe.blockers.length > 0) return 'blocked';
  if (informe.problems.length > 0 || !informe.ok) return 'unverified';
  return 'ok';
}

/** El cuerpo de error de Sytue ID, lo que de él se lee aquí. */
export interface ErrorDeFusion {
  code?: string;
  message?: string;
  params?: { services?: string; approval?: string };
}

/**
 * El motivo de un «Aprobar» que no ha salido, en el idioma de quien mira: una fusión
 * que ahora no se puede (la solicitud sigue pendiente y la frase lo dice) o una
 * suspensión o eliminación que Rooms no confirmó (la frase dice si la solicitud
 * sigue pendiente o hay que pedirla de nuevo: `motivoSinRooms`). `undefined` si el
 * código es otro, para que el panel use el mensaje de siempre.
 */
export function motivoDeAprobacion(cuerpo: ErrorDeFusion, t: T): string | undefined {
  const services = cuerpo.params?.services ?? '';
  switch (cuerpo.code) {
    case 'merge_blocked':
      return t('platform.approval.mergeBlocked', { services });
    case 'merge_unverified':
      return t('platform.approval.mergeUnverified', { services });
    case 'merge_check_failed':
      return t('platform.approval.mergeCheckFailed');
    case SIN_ROOMS:
      return motivoSinRooms(cuerpo, t);
  }
  return undefined;
}

/**
 * El estado que se enseña de una solicitud. Una aprobada cuya operación falló al
 * ejecutarse queda `executed` con `result` «error: …» (fallaAprobada en Sytue ID),
 * y enseñarla como «Hecha» decía que se suspendió algo que sigue activo. Es lo que
 * deja aprobar con Rooms caído cuando la solicitud no se pudo reabrir.
 */
export function estadoDeAprobacion(
  a: Pick<PlatformApproval, 'effective_status' | 'result'>,
): PlatformApproval['effective_status'] | 'failed' {
  if (a.effective_status === 'executed' && a.result?.startsWith('error:')) return 'failed';
  return a.effective_status;
}

/**
 * El código con el que Sytue ID dice que una fusión se ha parado porque Rooms no
 * confirmó el cierre de las llamadas cifradas (codigoDeFusionParada, platform.go).
 */
export const LLAMADAS_SIN_CONFIRMAR = 'call_revocation_unconfirmed';

/**
 * Por qué se ha parado una fusión, para la lista de fusiones. Sytue ID guarda el
 * error del runner como texto, en castellano o en inglés y técnico; cuando además
 * manda un código que aquí se conoce, se dice en el idioma de quien mira. Hoy son
 * dos, y los dos de Rooms:
 *
 * - Al mover la identidad, el último paso, Rooms no confirmó que los miembros del
 *   origen perdieran el acceso (suspendExternalOrg): siguen en el origen y los datos
 *   ya están en el destino.
 * - Con las llamadas de documentos encendidas, Rooms no confirmó el cierre de las
 *   llamadas afectadas, al mover un servicio o la identidad: lo movido hasta entonces
 *   está en el destino y las personas siguen en el origen.
 *
 * Las dos frases dicen que reanudar sirve cuando Rooms responda, no antes. Sin
 * código conocido, el texto guardado tal cual.
 */
export function motivoDeFusionParada(m: Pick<OrgMerge, 'error' | 'error_code'>, t: T): string {
  switch (m.error_code) {
    case SIN_ROOMS:
      return t('platform.merge.roomsUnconfirmed');
    case LLAMADAS_SIN_CONFIRMAR:
      return t('platform.merge.callsUnconfirmed');
  }
  return m.error;
}

/**
 * Lo que la lista de fusiones dice de una en su columna de progreso.
 *
 * Una cancelada (`aborted`, con `id cancel-merge` de Sytue ID, migración 0136) dice
 * que se canceló antes de mover ningún dato, por qué y cuándo. Sytue ID conserva en
 * `error` el texto de la parada, que pide reanudarla; enseñarlo junto a «Cancelada»
 * mandaba a reanudar una fusión que ya no se reanuda (el botón solo sale con
 * `failed` y la API contesta 409). El texto guardado sigue en el `title`, como
 * historia. Sin motivo o sin fecha (un Sytue ID anterior), se dice igual que se
 * canceló, sin inventarse ninguno. Cualquier otra, `motivoDeFusionParada`.
 */
export function motivoDeFusion(
  m: Pick<OrgMerge, 'status' | 'error' | 'error_code' | 'cancel_reason' | 'cancelled_at'>,
  t: T,
  locale: string,
): string {
  if (m.status !== 'aborted') return motivoDeFusionParada(m, t);
  if (!m.cancel_reason || !m.cancelled_at) return t('platform.merge.cancelledNoReason');
  return t('platform.merge.cancelled', {
    when: new Date(m.cancelled_at).toLocaleString(locale),
    reason: m.cancel_reason,
  });
}
