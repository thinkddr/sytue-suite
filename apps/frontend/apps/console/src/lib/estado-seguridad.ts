/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los seis ajustes de seguridad de la organización, juntos: cómo está cada uno, no
 * una nota. La portada ya avisa de lo que se ha torcido y la guía inicial de lo que
 * falta por hacer; esto contesta «¿cómo estamos?» también cuando no hay nada mal.
 *
 * Un ajuste solo sale «bien» si una fuente VIVA lo dice; si no contestó, «sin datos».
 * De `admin.js`, solo TIPOS: ver `primeros-pasos.ts`.
 */
import type { AuditSink, OrgInsights, OrgMailDomainsState, Sourced } from './admin.js';
import type { AccessPolicy, PasswordPolicy, SsoProvider } from './types.js';

export type AjusteSeguridad =
  'segundo_factor' | 'contrasenas' | 'sso' | 'reglas' | 'auditoria' | 'dominio';

/** `opcional` = sin poner, y no pasa nada por no tenerlo. */
export type EstadoAjuste = 'bien' | 'revisar' | 'opcional' | 'sin_datos';

export interface FilaSeguridad {
  id: AjusteSeguridad;
  estado: EstadoAjuste;
  /** El número que acompaña al estado: personas sin segundo factor, reglas activas… */
  cuenta: number;
}

export interface FuentesSeguridad {
  insights: Sourced<OrgInsights>;
  politica: Sourced<PasswordPolicy>;
  sso: Sourced<SsoProvider[]>;
  reglas: Sourced<AccessPolicy[]>;
  /** `data: null` con `live` = no hay envío configurado. */
  auditoria: Sourced<AuditSink | null>;
  dominios: Sourced<OrgMailDomainsState | null>;
}

/** Por debajo de esto, sin exigir complejidad, una contraseña se adivina. */
const LONGITUD_SUFICIENTE = 12;

export function estadoSeguridad(f: FuentesSeguridad): FilaSeguridad[] {
  const fila = (
    id: AjusteSeguridad,
    live: boolean,
    cuenta: number,
    estado: EstadoAjuste,
  ): FilaSeguridad => (live ? { id, estado, cuenta } : { id, estado: 'sin_datos', cuenta: 0 });

  const sinMfa = f.insights.data.without_mfa;
  const { min_length, require_complexity } = f.politica.data;
  const sso = f.sso.data.filter((p) => p.enabled).length;
  const reglas = f.reglas.data.filter((r) => r.enabled).length;
  const envio = f.auditoria.data;
  const dominios = f.dominios.data?.items.filter((d) => d.verified).length ?? 0;

  return [
    fila('segundo_factor', f.insights.live, sinMfa, sinMfa === 0 ? 'bien' : 'revisar'),
    fila(
      'contrasenas',
      f.politica.live,
      min_length,
      min_length >= LONGITUD_SUFICIENTE || require_complexity ? 'bien' : 'revisar',
    ),
    fila('sso', f.sso.live, sso, sso > 0 ? 'bien' : 'opcional'),
    fila('reglas', f.reglas.live, reglas, reglas > 0 ? 'bien' : 'revisar'),
    // Un envío que falla es peor que no tenerlo: parece que está y no llega nada.
    fila(
      'auditoria',
      f.auditoria.live,
      0,
      !envio?.enabled ? 'opcional' : envio.last_error ? 'revisar' : 'bien',
    ),
    fila(
      'dominio',
      f.dominios.live && f.dominios.data !== null,
      dominios,
      dominios > 0 ? 'bien' : 'revisar',
    ),
  ];
}
