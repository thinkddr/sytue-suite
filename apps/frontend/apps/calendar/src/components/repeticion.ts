/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cómo se dicen una repetición y una duración: lo usan el formulario, los ajustes y la
 * vista rápida, que tienen que llamar igual a lo mismo. Pareja en Fyne: `calendario/repeticion.go`.
 */
import type { Locale } from '@sytue/i18n';
import { WEEKDAYS, WORKWEEK, type Recurrence, type Weekday } from '../lib/ical.js';
import type { CalendarMessageKey, T } from '../i18n/index.js';
import { weekdayLongLabels } from './dates.js';

const CADA: Record<Recurrence['freq'], CalendarMessageKey> = {
  DAILY: 'repeat.everyDays',
  WEEKLY: 'repeat.everyWeeks',
  MONTHLY: 'repeat.everyMonths',
  YEARLY: 'repeat.everyYears',
};

const SIEMPRE: Record<Recurrence['freq'], CalendarMessageKey> = {
  DAILY: 'event.repeatDaily',
  WEEKLY: 'event.repeatWeekly',
  MONTHLY: 'event.repeatMonthly',
  YEARLY: 'event.repeatYearly',
};

const ORDINALES: readonly CalendarMessageKey[] = [
  'repeat.pos1',
  'repeat.pos2',
  'repeat.pos3',
  'repeat.pos4',
];

/** «Cada 2 semanas»; con 1, «Cada semana». */
export function etiquetaIntervalo(t: T, freq: Recurrence['freq'], n: number): string {
  return t(CADA[freq], { count: n });
}

/** «2.º martes del mes», «Último día del mes»; con '', «Día 14 de cada mes». */
export function etiquetaPosicion(t: T, locale: Locale, posicion: string, dia: number): string {
  if (!posicion) return t('repeat.sameDay', { day: dia });
  if (posicion === '-1') return t('repeat.lastDay');
  const weekday = weekdayLongLabels(locale)[WEEKDAYS.indexOf(posicion.slice(-2) as Weekday)] ?? '';
  const clave = posicion.startsWith('-') ? 'repeat.posLast' : ORDINALES[Number(posicion[0]) - 1]!;
  const texto = t(clave, { weekday });
  // En los idiomas en que el día va delante («martes (2.ª vez en el mes)»), con mayúscula.
  return texto.charAt(0).toUpperCase() + texto.slice(1);
}

/**
 * La línea «se repite» de una regla que el formulario entiende: su opción
 * («Semanalmente», «Cada día laborable…»), «Cada 2 semanas» si salta, y la posición de
 * una mensual detrás.
 */
export function etiquetaRegla(t: T, locale: Locale, rec: Recurrence): string {
  const n = rec.interval ?? 1;
  if (n === 1 && rec.freq === 'WEEKLY' && (rec.byday ?? []).join() === WORKWEEK.join())
    return t('event.repeatWeekdays');
  const cada = n > 1 ? etiquetaIntervalo(t, rec.freq, n) : t(SIEMPRE[rec.freq]);
  return rec.posicion ? `${cada} · ${etiquetaPosicion(t, locale, rec.posicion, 0)}` : cada;
}

/** «1 hora», «30 min»: la duración en la unidad en la que se dice. */
export function etiquetaDuracion(t: T, minutos: number): string {
  return minutos % 60 === 0
    ? t('settings.durationHours', { count: minutos / 60 })
    : t('settings.durationMinutes', { count: minutos });
}
