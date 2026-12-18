/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que ya pasó, en tenue: un evento cuyo fin ya quedó atrás se pinta apagado en todas
 * las vistas (Google Calendar y Apple Calendar lo hacen así), para que lo que queda del
 * día se lea de un vistazo sin buscar la línea de la hora. Y lo que YO he rechazado,
 * tachado, cuando «Mostrar los eventos que he rechazado» lo deja a la vista: sin eso se
 * confundía con lo que sí tengo. Fyne hace lo mismo (`calendario/apagados.go`).
 */
import type { CSSProperties } from 'preact';
import type { CalendarEvent } from '../client/calendarApi.js';
import { addDays, eventInstant, parseTzid } from '../components/dates.js';
import { barTextColor } from '../components/multiDayLayout.js';

const DIA_COMPLETO = /^\d{8}$/;

/**
 * El instante en que termina un evento, resuelto como lo pinta la rejilla (honra el TZID).
 * El DTEND de un día completo es EXCLUSIVO (RFC 5545): «8–10 nov» acaba el 11 a las 00:00.
 * Sin fin, o con uno que no pasa del inicio, un día completo dura su día y uno con hora
 * acaba al empezar (RFC 5545 §3.6.1). Null si el inicio no se puede leer.
 */
export function finDelEvento(ev: Pick<CalendarEvent, 'start' | 'end' | 'ical'>): Date | null {
  const tz = parseTzid(ev.ical);
  const inicio = eventInstant(ev.start, tz);
  if (!inicio) return null;
  const fin = ev.end ? eventInstant(ev.end, tz) : null;
  if (fin && fin.getTime() > inicio.getTime()) return fin;
  return DIA_COMPLETO.test(ev.start) ? addDays(inicio, 1) : inicio;
}

/** Si el evento ya terminó en `ahora`: su fin no queda por delante. */
export function yaTermino(ev: Pick<CalendarEvent, 'start' | 'end' | 'ical'>, ahora: Date): boolean {
  const fin = finDelEvento(ev);
  return fin !== null && fin.getTime() <= ahora.getTime();
}

/**
 * Cuánto falta para que termine el próximo de `eventos`, en milisegundos, o null si
 * ninguno termina después de `ahora`. Es cuándo hay que volver a mirar: la vista se
 * repinta justo cuando algo pasa a tenue, no cada minuto.
 */
export function msHastaElProximoFin(
  eventos: readonly Pick<CalendarEvent, 'start' | 'end' | 'ical'>[],
  ahora: Date,
): number | null {
  let proximo: number | null = null;
  for (const ev of eventos) {
    const fin = finDelEvento(ev)?.getTime();
    if (fin === undefined || fin <= ahora.getTime()) continue;
    if (proximo === null || fin < proximo) proximo = fin;
  }
  return proximo === null ? null : proximo - ahora.getTime();
}

/**
 * Relleno y tinta de una barra (del mes o de la franja «todo el día»). La que ya pasó
 * mezcla su color con la superficie al 40 % y lleva el texto normal encima: un `opacity`
 * bajaba también el rótulo, y así el peor tono de la paleta queda a 9:1 en claro y en
 * oscuro. Fyne usa la misma mezcla (`rellenoBarra` en `calendario/apagados.go`).
 *
 * La mezcla va en una clase y el color en una variable: la superficie cambia con el tema
 * y el `color-mix()` la resuelve en el navegador.
 */
export function pinturaBarra(
  fill: string,
  pasado: boolean | undefined,
): { clase: string | undefined; estilo: CSSProperties } {
  if (!pasado)
    return { clase: undefined, estilo: { backgroundColor: fill, color: barTextColor(fill) } };
  return {
    clase: 'text-text bg-[color:color-mix(in_srgb,var(--relleno-barra)_40%,var(--color-surface))]',
    estilo: { '--relleno-barra': fill },
  };
}
