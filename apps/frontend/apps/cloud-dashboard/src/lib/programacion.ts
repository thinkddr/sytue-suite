/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La programación de una tarea: las frecuencias que se ofrecen y si una expresión vale. La
 * usan el alta de una tarea y su edición.
 */

/**
 * Frecuencias ofrecidas. Cubren lo que pide casi todo el mundo; `custom` abre el
 * campo libre para quien sepa escribir cron, que no tiene por qué ser la mayoría.
 */
export const PRESETS = [
  { id: '@hourly', expr: '@hourly' },
  { id: '@daily', expr: '@daily' },
  { id: '@weekly', expr: '@weekly' },
  { id: '@monthly', expr: '@monthly' },
  { id: 'every15', expr: '*/15 * * * *' },
  { id: 'every5', expr: '*/5 * * * *' },
  { id: 'custom', expr: '' },
] as const;

export type PresetId = (typeof PRESETS)[number]['id'];

/**
 * Mismo criterio que `domain.ValidCronSchedule`: macro conocida, `@every <algo>`
 * o cinco campos. Es una comprobación superficial a propósito —el parser de
 * verdad es el API server de Kubernetes— y sirve para no mandar un formulario que
 * va a volver con un 400.
 */
const MACROS = ['@hourly', '@daily', '@midnight', '@weekly', '@monthly', '@yearly', '@annually'];
export function validSchedule(raw: string): boolean {
  const s = raw.trim();
  if (!s) return false;
  if (s.startsWith('@')) {
    if (MACROS.includes(s)) return true;
    return s.startsWith('@every ') && s.slice('@every '.length).trim() !== '';
  }
  return s.split(/\s+/).length === 5;
}
