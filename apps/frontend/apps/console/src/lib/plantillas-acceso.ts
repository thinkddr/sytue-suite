/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Reglas de acceso ya empezadas: las cuatro que casi todo el mundo acaba creando y la
 * copia de una existente. Salen SIEMPRE desactivadas: una regla que bloquea se mira
 * antes de encenderla, y encenderla es un gesto aparte en la lista.
 */
import type { AccessPolicy } from './types.js';

export const PLANTILLAS = [
  'mfa_fuera_oficina',
  'mfa_dispositivo',
  'bloquear_noche',
  'bloquear_fin_de_semana',
] as const;

export type Plantilla = (typeof PLANTILLAS)[number];

/** El paso del asistente donde se abre: al que le falta un dato, en el suyo. */
export const PASO_DE_PLANTILLA: Record<Plantilla, number> = {
  mfa_fuera_oficina: 1,
  mfa_dispositivo: 3,
  bloquear_noche: 1,
  bloquear_fin_de_semana: 3,
};

const BASE: AccessPolicy = {
  id: '',
  name: '',
  enabled: false,
  priority: 0,
  action: 'require_mfa',
  includeUsers: [],
  includeGroups: [],
  excludeUsers: [],
  excludeGroups: [],
  ipRanges: [],
  ipNegate: true,
  clientIds: [],
  requireTrustedDevice: false,
  daysMask: 0,
  startMinute: -1,
  endMinute: -1,
  createdAt: '',
  updatedAt: '',
};

const DE_PLANTILLA: Record<Plantilla, Partial<AccessPolicy>> = {
  // Sin rangos vale para todas partes: el asistente pide la red de la oficina.
  mfa_fuera_oficina: {},
  mfa_dispositivo: { requireTrustedDevice: true },
  // 22:00–06:00 en UTC, que es la hora que mira Sytue ID.
  bloquear_noche: { action: 'block', startMinute: 22 * 60, endMinute: 6 * 60 },
  // Campo de bits con el domingo en el 0: domingo y sábado.
  bloquear_fin_de_semana: { action: 'block', daysMask: (1 << 0) | (1 << 6) },
};

export function reglaDePlantilla(p: Plantilla, nombre: string): AccessPolicy {
  return { ...BASE, ...DE_PLANTILLA[p], name: nombre };
}

/** La copia de una regla: mismo alcance y condiciones, otro nombre y apagada. */
export function copiaDeRegla(regla: AccessPolicy, nombre: string): AccessPolicy {
  return { ...regla, id: '', name: nombre, enabled: false };
}
