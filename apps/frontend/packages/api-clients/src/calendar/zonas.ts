/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Zonas horarias: utilidades PURAS sobre `Intl` nativo, sin dependencias. Resuelven el
 * reloj de pared de un instante en una zona IANA y a la inversa: el selector de zona de
 * un evento y el instante real de un `DTSTART;TZID=…`.
 *
 * Eran de Calendar. Viven aquí desde que Mail resume en una tarjeta la invitación que
 * trae un correo: sin ellas pintaba las 10:00 de Londres como las 10:00 de quien lee.
 */
import ZONAS_WINDOWS from './zonasWindows.json';

// Un Map, no el objeto: «constructor» en un .ics ajeno no puede dar con el prototipo.
const IANA = new Map(Object.entries(ZONAS_WINDOWS));

/**
 * La zona IANA de un nombre de Windows; undefined si no lo es. Son las que escribe
 * Outlook en un .ics («DTSTART;TZID=Romance Standard Time») y que `Intl` no conoce:
 * lanza un RangeError. La tabla es la de `apps/nucleo/calendar/event/zonaswindows.go`
 * (CLDR, territorio 001); una prueba de Go compara las dos.
 */
export const zonaDeWindows = (nombre: string): string | undefined => IANA.get(nombre);

/**
 * El TZID de una propiedad con fecha (`DTSTART`, `DTEND`) de un iCalendar, o null si va en
 * UTC (…Z), flotante o de día completo. `parseVevent` descarta los parámetros, así que se
 * lee del texto. El de Windows de una invitación de Outlook sale con su nombre IANA.
 */
export function tzidDe(ical: string, propiedad: 'DTSTART' | 'DTEND'): string | null {
  const m = new RegExp(
    `^${propiedad};[^:\\r\\n]*\\bTZID=(?:"([^"\\r\\n]*)"|([^":;\\r\\n]+))`,
    'im',
  ).exec(ical);
  const tz = (m?.[1] ?? m?.[2])?.trim();
  return tz ? (zonaDeWindows(tz) ?? tz) : null;
}

/** Zona horaria del navegador (zona de visualización por defecto). */
export function browserZone(): string {
  return Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC';
}

/** Lista de zonas IANA para el selector (fallback mínimo si el runtime no la da). */
export function listTimeZones(): string[] {
  const anyIntl = Intl as { supportedValuesOf?: (key: string) => string[] };
  const zones = anyIntl.supportedValuesOf?.('timeZone');
  return zones && zones.length > 0 ? zones : ['UTC', browserZone()];
}

/** Partes del reloj-de-pared de un instante `at` en la zona `tz` (h23). */
interface WallParts {
  year: number;
  month: number;
  day: number;
  hour: number;
  minute: number;
  second: number;
}

function wallParts(at: Date, tz: string): WallParts {
  const dtf = new Intl.DateTimeFormat('en-US', {
    timeZone: tz,
    hourCycle: 'h23',
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
  });
  const parts = dtf.formatToParts(at);
  const num = (type: Intl.DateTimeFormatPartTypes): number =>
    Number(parts.find((p) => p.type === type)?.value ?? 0);
  // hour '2-digit' h23 devuelve 00..23, pero algunos motores dan «24» a
  // medianoche: se normaliza con % 24.
  return {
    year: num('year'),
    month: num('month'),
    day: num('day'),
    hour: num('hour') % 24,
    minute: num('minute'),
    second: num('second'),
  };
}

/**
 * Reloj-de-pared de `at` en la zona `tz` como DATE-TIME local de iCalendar
 * (`yyyymmddThhmmss`, sin Z), que es como el SDK CalDAV entrega un DTSTART con
 * TZID. Una zona que `Intl` no conoce lanza (RangeError): quien llama decide.
 */
export function wallClockIcal(at: Date, tz: string): string {
  const p = wallParts(at, tz);
  const n = (v: number, w = 2) => String(v).padStart(w, '0');
  return `${n(p.year, 4)}${n(p.month)}${n(p.day)}T${n(p.hour)}${n(p.minute)}${n(p.second)}`;
}

/**
 * Offset de `tz` en el instante `at`, en minutos al ESTE de UTC (Madrid verano
 * = +120; Nueva York invierno = −300). Compara el reloj-de-pared de la zona con
 * el mismo reloj leído como UTC.
 */
export function zoneOffsetMinutes(at: Date, tz: string): number {
  const p = wallParts(at, tz);
  const asUtc = Date.UTC(p.year, p.month - 1, p.day, p.hour, p.minute, p.second);
  const atSec = Math.floor(at.getTime() / 1000) * 1000; // formatToParts trunca a segundos
  return Math.round((asUtc - atSec) / 60_000);
}

/** Etiqueta legible con offset actual: «Europe/Madrid (GMT+02:00)». */
export function zoneLabel(tz: string, at: Date = new Date()): string {
  const off = zoneOffsetMinutes(at, tz);
  const sign = off < 0 ? '-' : '+';
  const abs = Math.abs(off);
  const hh = String(Math.floor(abs / 60)).padStart(2, '0');
  const mm = String(abs % 60).padStart(2, '0');
  return `${tz.replace(/_/g, ' ')} (GMT${sign}${hh}:${mm})`;
}

/**
 * Instante ABSOLUTO de un reloj-de-pared (y,mo,d,h,mi,s) situado en la zona `tz`.
 * Inverso de leer la hora local: corrige el offset de la zona en ese instante.
 * Doble pasada para converger si la corrección cruza un cambio de offset (borde
 * DST); en horas inexistentes/ambiguas devuelve un instante válido y determinista.
 */
export function instantFromZonedWallClock(
  y: number,
  mo: number,
  d: number,
  h: number,
  mi: number,
  s: number,
  tz: string,
): Date {
  const guess = Date.UTC(y, mo - 1, d, h, mi, s);
  const off1 = zoneOffsetMinutes(new Date(guess), tz);
  const off2 = zoneOffsetMinutes(new Date(guess - off1 * 60_000), tz);
  return new Date(guess - off2 * 60_000);
}
