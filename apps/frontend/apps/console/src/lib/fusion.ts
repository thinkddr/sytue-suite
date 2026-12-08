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
   * Fuente del destino que, si la persona la suelta, deja de bloquear (Notes,
   * Contacts, Calendar y Drive, cuyas capturas no están ligadas a la organización).
   */
  releasable?: boolean;
  tables: string[];
}

export interface ProblemaDeFusion {
  service: string;
  kind: 'sin_conexion' | 'sin_politica' | 'error';
  detail: string;
}

export interface InformeDeFusion {
  ok: boolean;
  blockers: BloqueoDeFusion[];
  problems: ProblemaDeFusion[];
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
  otro: 'platform.merge.blocked.help.otro',
};
const PROBLEMA: Record<ProblemaDeFusion['kind'], ConsoleMessageKey> = {
  sin_conexion: 'platform.merge.problem.sinConexion',
  sin_politica: 'platform.merge.problem.sinPolitica',
  error: 'platform.merge.problem.error',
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
    // Soltar solo desbloquea una fuente del destino sin capturas ligadas, y aun así
    // no se manda soltar: es decisión de cada persona y le cuesta lo escrito después.
    const queHacer =
      k === 'fuente' && b.releasable
        ? t('platform.merge.blocked.help.fuenteSoltable')
        : t(QUE_HACER[k]);
    return { titulo: `${org} · ${donde} · ${t(ETIQUETA[k])}`, cuantos, queHacer };
  });
}

/** Lo que no se ha podido comprobar, una línea por servicio. */
export function problemasDelInforme(informe: InformeDeFusion, t: T): string[] {
  return informe.problems.map((p) =>
    t(PROBLEMA[p.kind] ?? 'platform.merge.problem.error', { service: p.service }),
  );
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
  params?: { services?: string };
}

/**
 * El motivo de un «Aprobar» de fusión que no ha salido, en el idioma de quien mira.
 * En esa vía la solicitud sigue pendiente y la frase lo dice; `undefined` si el
 * código no es de fusión, para que el panel use el mensaje de siempre.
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
  }
  return undefined;
}
