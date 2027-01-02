/**
 * Utilidades de fecha para las vistas mes/semana/día. Sin dependencias externas.
 * También parsea DTSTART iCalendar a Date y convierte rangos a formato
 * iCalendar UTC para las consultas CalDAV.
 *
 * IDIOMA: todo lo que se ve lleva `locale` como primer parámetro y sale de
 * `Intl` (docs/CONVENTIONS.md §13.1). NO hay tablas de días ni de meses escritas
 * a mano: los nombres los da CLDR en los cinco idiomas y siempre con la
 * ortografía correcta («mié.» / «Mi.» / «mer.»).
 *
 * El primer día de la semana y el formato de 12 o 24 horas son ajustes de quien mira
 * (`ajustarFechas`). Las listas de días de aquí van siempre de lunes a domingo, que es
 * el orden de los BYDAY y de los índices; lo que se pinta como cabecera de una rejilla
 * pasa por `enOrdenDeSemana`.
 */

import { intlTag, type Locale } from '@sytue/i18n';
import type { Recurrence } from '../lib/ical.js';
import { instantFromZonedWallClock, tzidDe, zoneOffsetMinutes } from '@sytue/api-clients/zonas';
import {
  AJUSTES_POR_DEFECTO,
  type AjustesCalendario,
  type FormatoHora,
  type PrimerDia,
} from '../lib/preferencias.js';

export type ViewMode = 'month' | 'week' | 'days' | 'day' | 'agenda';

/** Nº de días que abarca la vista agenda/lista desde el cursor. */
export const AGENDA_DAYS = 30;

// Lo que la persona eligió en Ajustes y cambia TODAS las fechas y horas pintadas. Vive en
// el módulo y no en un parámetro porque `timeLabel` y `startOfWeek` se llaman desde
// cuarenta sitios de doce ficheros, y olvidarlo en uno mezclaría «15:00» con «3:00 p. m.»
// en la misma pantalla. Lo pone CalendarApp al pintar, antes que sus hijos.
let formatoHora: FormatoHora = AJUSTES_POR_DEFECTO.formatoHora;
let primerDia: PrimerDia = AJUSTES_POR_DEFECTO.primerDia;
let diasVista = AJUSTES_POR_DEFECTO.diasVista;

export function ajustarFechas(
  a: Pick<AjustesCalendario, 'formatoHora' | 'primerDia' | 'diasVista'>,
): void {
  formatoHora = a.formatoHora;
  primerDia = a.primerDia;
  diasVista = a.diasVista;
}

/** Los días de la vista de «varios días» puesta en Ajustes. */
export function diasDeVista(): number {
  return diasVista;
}

/** Una lista de siete, de lunes a domingo, en el orden en que se pinta la semana. */
export function enOrdenDeSemana<X>(deLunes: readonly X[]): X[] {
  const n = (primerDia + 6) % 7;
  return [...deLunes.slice(n), ...deLunes.slice(0, n)];
}

// Caché de formateadores por (idioma, forma): construir un Intl.DateTimeFormat
// no es gratis y la rejilla del mes pide 42 celdas en cada repintado.
const formatters = new Map<string, Intl.DateTimeFormat>();

function fmt(
  locale: Locale,
  shape: string,
  options: Intl.DateTimeFormatOptions,
): Intl.DateTimeFormat {
  const key = `${locale}|${shape}`;
  let f = formatters.get(key);
  if (f === undefined) {
    f = new Intl.DateTimeFormat(intlTag(locale), options);
    formatters.set(key, f);
  }
  return f;
}

const weekdayCache = new Map<string, string[]>();

/**
 * Los siete días (lun→dom) en el idioma del usuario y con el ancho pedido. Salen de
 * `Intl` sobre una semana conocida —el 5 de enero de 2026 fue lunes—, nunca de un array
 * escrito a mano.
 */
function weekdays(locale: Locale, width: 'long' | 'short' | 'narrow'): string[] {
  const key = `${locale}|${width}`;
  let labels = weekdayCache.get(key);
  if (labels === undefined) {
    const f = fmt(locale, `weekday-${width}`, { weekday: width });
    labels = Array.from({ length: 7 }, (_, i) => f.format(new Date(2026, 0, 5 + i)));
    weekdayCache.set(key, labels);
  }
  return labels;
}

/** Cabeceras de los siete días (lun→dom): la abreviatura de `Intl`. */
export function weekdayLabels(locale: Locale): string[] {
  return weekdays(locale, 'short');
}

/**
 * Iniciales de los siete días (lun→dom): el mini-calendario de la barra lateral y las
 * cabeceras de columna estrecha. También de `Intl`: la tabla escrita a mano que había
 * aquí («L M X J V S D») solo era correcta en español.
 */
export function weekdayNarrowLabels(locale: Locale): string[] {
  return weekdays(locale, 'narrow');
}

/** Los siete días (lun→dom) con su nombre entero: lo que oye un lector de pantalla. */
export function weekdayLongLabels(locale: Locale): string[] {
  return weekdays(locale, 'long');
}

export function startOfDay(d: Date): Date {
  const x = new Date(d);
  x.setHours(0, 0, 0, 0);
  return x;
}

/** Primer día de la semana de la fecha dada: el lunes, o el elegido en Ajustes. */
export function startOfWeek(d: Date): Date {
  const x = startOfDay(d);
  const day = (x.getDay() - primerDia + 7) % 7;
  x.setDate(x.getDate() - day);
  return x;
}

export function addDays(d: Date, n: number): Date {
  const x = new Date(d);
  x.setDate(x.getDate() + n);
  return x;
}

export function addMonths(d: Date, n: number): Date {
  const x = new Date(d);
  x.setMonth(x.getMonth() + n);
  return x;
}

/**
 * El mismo día `n` meses después, RECORTADO al último día del mes de destino: del 31 de
 * enero, «mes siguiente» es el 28 (o 29) de febrero. `addMonths` deja que `Date` se
 * desborde y salta a MARZO, que es lo que hacían las flechas del mes y del mini-mes.
 * Conserva la hora. Pareja en Fyne: `calendario.MoverMes`.
 *
 * La pareja de NÚMERO DE SERIE es `shiftMonth` (el recorte de EDATE) en @sytue/formula;
 * aquí se trabaja con `Date` local, y depender del motor de fórmulas para esto sería
 * acoplar dos dominios.
 */
export function addMonthsClamped(d: Date, n: number): Date {
  const x = new Date(d);
  const dia = x.getDate();
  x.setDate(1);
  x.setMonth(x.getMonth() + n);
  const ultimo = new Date(x.getFullYear(), x.getMonth() + 1, 0).getDate();
  x.setDate(Math.min(dia, ultimo));
  return x;
}

export function isSameDay(a: Date, b: Date): boolean {
  return (
    a.getFullYear() === b.getFullYear() &&
    a.getMonth() === b.getMonth() &&
    a.getDate() === b.getDate()
  );
}

export function isToday(d: Date): boolean {
  return isSameDay(d, new Date());
}

/**
 * ¿El intervalo [start, end) de un evento solapa el día `day` (hora local)?
 * A diferencia de `isSameDay(start, day)`, pinta en un día también los eventos
 * que lo cruzan desde el día anterior (no solo los que empiezan ese día). `end`
 * es EXCLUSIVO: un evento que termina justo a medianoche no aparece en el día
 * siguiente. Sin fin (end=null) o de duración nula, pertenece solo al día de su
 * inicio. Comparación por instantes absolutos: sólida ante cambios de hora (DST).
 */
export function overlapsDay(start: Date, end: Date | null, day: Date): boolean {
  const dayStart = startOfDay(day).getTime();
  const dayEnd = startOfDay(addDays(day, 1)).getTime();
  const startMs = start.getTime();
  if (startMs >= dayEnd) return false; // empieza después del día
  const endMs = end ? end.getTime() : startMs;
  return endMs > startMs ? endMs > dayStart : startMs >= dayStart;
}

/** Las 6 semanas (42 dias) que cubren el mes de la fecha. */
export function monthGrid(d: Date): Date[] {
  const first = new Date(d.getFullYear(), d.getMonth(), 1);
  const start = startOfWeek(first);
  return Array.from({ length: 42 }, (_, i) => addDays(start, i));
}

/** Los 7 dias de la semana de la fecha, desde el primero. */
export function weekGrid(d: Date): Date[] {
  const start = startOfWeek(d);
  return Array.from({ length: 7 }, (_, i) => addDays(start, i));
}

/** Los días de la vista de varios días: desde la fecha, no desde el lunes. */
export function daysGrid(d: Date): Date[] {
  const start = startOfDay(d);
  return Array.from({ length: diasVista }, (_, i) => addDays(start, i));
}

/**
 * Título de la vista. El rango de la semana lo compone `formatRange` de `Intl`,
 * no una concatenación: cada lengua une los extremos a su manera («6–12 de julio
 * de 2026», «6–12 July 2026», «29 juin – 5 juil. 2026») y pegar trozos con «de»
 * en medio solo funcionaría en español.
 *
 * El modo agenda devuelve solo la fecha; la frase que la envuelve es texto de
 * interfaz y vive en el catálogo de la app, no aquí.
 */
export function titleFor(mode: ViewMode, d: Date, locale: Locale): string {
  if (mode === 'month') return capitalize(monthYearLabel(locale, d));
  if (mode === 'day') return capitalize(fullDateLabel(locale, d));
  if (mode === 'agenda') return dayMonthLabel(locale, d);
  return periodLabel(locale, mode === 'days' ? daysGrid(d) : weekGrid(d));
}

/** «6–12 de julio de 2026»: del primer día al último, como lo une cada idioma. */
export function periodLabel(locale: Locale, days: readonly Date[]): string {
  return capitalize(
    fmt(locale, 'weekRange', { day: 'numeric', month: 'long', year: 'numeric' }).formatRange(
      days[0]!,
      days.at(-1)!,
    ),
  );
}

/**
 * «noviembre» — el mes suelto, en minúscula si el idioma lo escribe así. Es la parte
 * `month` de `{ month: 'long', year: 'numeric' }` y no `{ month: 'long' }` a secas: en
 * griego esa da el GENITIVO («Νοεμβρίου», «de noviembre») y con el año va en nominativo
 * («Νοέμβριος»), que es como lo escribe el mini-mes. En los otros 25 coinciden. Pareja en
 * Fyne: `i18n.FormatMonth`, que lee la misma parte (`meses_largos`).
 */
export function monthLabel(locale: Locale, d: Date): string {
  return (
    fmt(locale, 'monthYear', { month: 'long', year: 'numeric' })
      .formatToParts(d)
      .find((p) => p.type === 'month')?.value ?? monthYearLabel(locale, d)
  );
}

/** «noviembre de 2026», «November 2026» — sin capitalizar (`titleFor` lo capitaliza). */
export function monthYearLabel(locale: Locale, d: Date): string {
  return fmt(locale, 'monthYear', { month: 'long', year: 'numeric' }).format(d);
}

/** «viernes, 6 de noviembre de 2026» — la fecha entera, sin capitalizar. */
export function fullDateLabel(locale: Locale, d: Date): string {
  return fmt(locale, 'dayLong', {
    weekday: 'long',
    day: 'numeric',
    month: 'long',
    year: 'numeric',
  }).format(d);
}

/** «viernes, 6 de noviembre» — el nombre accesible de un día del mes compacto. */
export function weekdayDayMonthLabel(locale: Locale, d: Date): string {
  return fmt(locale, 'weekdayDayMonth', {
    weekday: 'long',
    day: 'numeric',
    month: 'long',
  }).format(d);
}

/**
 * El título del mes compacto del teléfono: el mes suelto si es el año de `hoy`
 * («noviembre», «November») y con el año si no («enero de 2027», «January 2027»). Sin
 * capitalizar, como lo escribe el idioma. Pareja en Fyne: `calendario.TituloCompacto`.
 */
export function compactTitle(locale: Locale, cursor: Date, hoy: Date): string {
  return cursor.getFullYear() === hoy.getFullYear()
    ? monthLabel(locale, cursor)
    : monthYearLabel(locale, cursor);
}

/**
 * El mismo título por debajo de 360 px, donde los botones de la barra le dejan unos 70:
 * de otro año, en cifras («9/2027»), que el año es lo que no se puede perder y el mes
 * abreviado no cabe en todos los idiomas («červenec 2027», «mar. de 2027»).
 * En Fyne no hace falta: su barra lleva menos botones y el largo cabe.
 */
export function compactTitleNarrow(locale: Locale, cursor: Date, hoy: Date): string {
  return cursor.getFullYear() === hoy.getFullYear()
    ? monthLabel(locale, cursor)
    : fmt(locale, 'monthYearDigits', { month: '2-digit', year: 'numeric' }).format(cursor);
}

/**
 * Número de semana ISO 8601 de la fecha (hora local): la semana es la de su jueves, y la
 * 1 es la que contiene el 4 de enero. El 31-dic-2024 es la 1 de 2025 y el 1-ene-2027 la
 * 53 de 2026. Pareja en Fyne: `time.ISOWeek`.
 *
 * La pareja de NÚMERO DE SERIE es `ISOWEEKNUM` en @sytue/formula; aquí se trabaja con
 * `Date` local y depender del motor de fórmulas sería acoplar dos dominios.
 */
export function isoWeek(d: Date): number {
  const jueves = startOfDay(d);
  jueves.setDate(jueves.getDate() - ((jueves.getDay() + 6) % 7) + 3);
  const cuatroDeEnero = new Date(jueves.getFullYear(), 0, 4);
  const lunes1 = addDays(cuatroDeEnero, -((cuatroDeEnero.getDay() + 6) % 7));
  // Días enteros en hora local: `round` absorbe la hora de más o de menos de un cambio
  // de horario entre las dos fechas.
  const dias = Math.round((jueves.getTime() - lunes1.getTime()) / 86_400_000);
  return Math.floor(dias / 7) + 1;
}

/**
 * El número de la semana que enseñan `days`: el de su jueves, que es el que decide la ISO.
 * Con la semana en lunes es el de su primer día; si empieza en domingo o en sábado, ese
 * primer día es todavía de la semana ISO anterior y diría una menos.
 */
export function semanaDe(days: readonly Date[]): number {
  return isoWeek(days.find((d) => d.getDay() === 4) ?? days[0]!);
}

/** «3 de julio» — para nombres accesibles y títulos cortos. */
export function dayMonthLabel(locale: Locale, d: Date): string {
  return fmt(locale, 'dayMonth', { day: 'numeric', month: 'long' }).format(d);
}

/** «3 de julio de 2026» — nombre accesible de un día concreto. Lo compone `Intl`
 * entero: pegar el año con « de » solo funcionaría en español. */
export function dayMonthYearLabel(locale: Locale, d: Date): string {
  return fmt(locale, 'dayMonthYear', { day: 'numeric', month: 'long', year: 'numeric' }).format(d);
}

/** «jul» — mes abreviado (columna de fecha de la agenda). */
export function monthShortLabel(locale: Locale, d: Date): string {
  return fmt(locale, 'monthShort', { month: 'short' }).format(d);
}

/**
 * La hora, en la convención del idioma o en la que la persona eligió en Ajustes. Con 12
 * horas, «03:07 p. m.» y no «15:07», también a medianoche (12, no 0).
 */
export function timeLabel(locale: Locale, d: Date): string {
  const opciones: Intl.DateTimeFormatOptions = { hour: '2-digit', minute: '2-digit' };
  if (formatoHora !== 'auto') opciones.hourCycle = formatoHora === '12' ? 'h12' : 'h23';
  return fmt(locale, `time-${formatoHora}`, opciones).format(d);
}

/** La hora del eje de la rejilla («15:00», «3 PM»): en punto, y sin minutos con 12 h. */
export function hourLabel(locale: Locale, h: number): string {
  if (formatoHora !== '12') return `${String(h).padStart(2, '0')}:00`;
  return partible(
    fmt(locale, 'hour-12', { hour: 'numeric', hourCycle: 'h12' }).format(new Date(2026, 0, 5, h)),
  );
}

/** «12:30 p. m.» no cabe en el eje: el primer espacio deja de ser fijo y ahí se parte. */
const partible = (s: string): string => s.replace(/[\u00A0\u202F]/, ' ');

/** La hora del eje en OTRA zona: lleva minutos si allí no cae en punto («18:30»). */
export function zoneHourLabel(locale: Locale, at: Date, zona: string): string {
  const doce = formatoHora === '12';
  const enPunto = (zoneOffsetMinutes(at, zona) + at.getTimezoneOffset()) % 60 === 0;
  return partible(
    fmt(locale, `zona-${zona}-${formatoHora}-${enPunto}`, {
      timeZone: zona,
      hour: doce ? 'numeric' : '2-digit',
      ...(doce && enPunto ? {} : { minute: '2-digit' }),
      hourCycle: doce ? 'h12' : 'h23',
    }).format(at),
  );
}

/** Parsea DTSTART/DTEND iCalendar (DATE o DATE-TIME, UTC o local) a Date. */
export function parseIcalDate(value: string): Date | null {
  if (!value) return null;
  // yyyymmdd (todo el dia)
  const dateOnly = value.match(/^(\d{4})(\d{2})(\d{2})$/);
  if (dateOnly) {
    return new Date(Number(dateOnly[1]), Number(dateOnly[2]) - 1, Number(dateOnly[3]));
  }
  // yyyymmddThhmmss(Z)
  const dt = value.match(/^(\d{4})(\d{2})(\d{2})T(\d{2})(\d{2})(\d{2})(Z)?$/);
  if (dt) {
    const [, y, mo, da, h, mi, s, z] = dt;
    if (z) return new Date(Date.UTC(+y!, +mo! - 1, +da!, +h!, +mi!, +s!));
    return new Date(+y!, +mo! - 1, +da!, +h!, +mi!, +s!);
  }
  const parsed = new Date(value);
  return Number.isNaN(parsed.getTime()) ? null : parsed;
}

/** TZID del DTSTART del iCal crudo (`ev.ical`); null si no lleva zona. */
export function parseTzid(ical: string): string | null {
  return tzidDe(ical, 'DTSTART');
}

/**
 * Instante ABSOLUTO de un DTSTART/DTEND, resuelto a la ZONA DE VISUALIZACIÓN (la
 * del navegador): honra `Z` (UTC), el TZID del evento (hora-de-pared en su zona)
 * o, en su defecto, la hora local. Los de día completo (yyyymmdd) son FLOTANTES:
 * medianoche local, el mismo día natural en cualquier zona. El resultado, leído
 * con los métodos locales de Date, ya está posicionado en la zona del navegador,
 * así que timeLayout/overlapsDay reciben instantes ya resueltos a esa zona.
 */
export function eventInstant(value: string, tzid: string | null): Date | null {
  if (!value) return null;
  // UTC, día completo o local-sin-zona: parseo directo (instante ya correcto).
  if (value.endsWith('Z') || /^\d{8}$/.test(value) || !tzid) return parseIcalDate(value);
  const m = value.match(/^(\d{4})(\d{2})(\d{2})T(\d{2})(\d{2})(\d{2})$/);
  if (!m) return parseIcalDate(value);
  return instantFromZonedWallClock(+m[1]!, +m[2]!, +m[3]!, +m[4]!, +m[5]!, +m[6]!, tzid);
}

/** Convierte una Date a formato iCalendar UTC para consultas CalDAV. */
export function toIcalUtc(d: Date): string {
  return d
    .toISOString()
    .replace(/[-:]/g, '')
    .replace(/\.\d{3}Z$/, 'Z');
}

/** DTSTART de la i-esima ocurrencia, calculado desde el maestro (sin acumular). */
export function occurrenceStart(
  base: Date,
  i: number,
  freq: Recurrence['freq'],
  interval: number,
): Date {
  if (i === 0) return new Date(base);
  if (freq === 'DAILY') return addDays(base, i * interval);
  if (freq === 'WEEKLY') return addDays(base, i * interval * 7);
  if (freq === 'YEARLY') return addMonths(base, i * interval * 12);
  return addMonths(base, i * interval); // MONTHLY (día del mes vía JS Date; Feb 30 → Mar)
}

/** Convierte una Date a value para <input type="datetime-local">. */
export function toDatetimeLocal(d: Date): string {
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

/**
 * Lee el valor de un `<input type="date">` ('AAAA-MM-DD') como medianoche LOCAL. No
 * vale `new Date('2026-11-11')`: el estándar la lee en UTC y al oeste de Greenwich
 * caería en el día anterior. Null si no es una fecha de verdad (vacío, 31 de febrero).
 */
export function parseDateInput(value: string): Date | null {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(value.trim());
  if (!m) return null;
  const [y, mo, d] = [Number(m[1]), Number(m[2]), Number(m[3])];
  const fecha = new Date(y, mo - 1, d);
  // `Date` desborda en silencio (31 feb → 3 mar): si no vuelve igual, no existía.
  if (fecha.getFullYear() !== y || fecha.getMonth() !== mo - 1 || fecha.getDate() !== d) {
    return null;
  }
  return fecha;
}

/**
 * Cambia SOLO la fecha de un valor de datetime-local, conservando su hora. Es lo
 * que hace falta cuando el evento está en «todo el día»: el control es un
 * `<input type="date">` y solo emite 'YYYY-MM-DD', pero el formulario guarda
 * siempre la forma completa, porque un valor sin hora deja en BLANCO al
 * `<input type="datetime-local">` en cuanto se desactiva «todo el día».
 */
export function withLocalDate(prev: string, date: string): string {
  if (!date) return prev;
  return `${date}T${prev.slice(11, 16) || '00:00'}`;
}

/**
 * Fin que conserva la duración cuando el inicio se mueve de `from` a `to` (lo que
 * hacen Apple Calendar y Google Calendar al reprogramar). Devuelve el fin tal cual
 * si alguno de los tres valores no es una fecha-hora legible.
 */
export function shiftEnd(from: string, to: string, end: string): string {
  const before = Date.parse(from);
  const after = Date.parse(to);
  const finish = Date.parse(end);
  if (!Number.isFinite(before) || !Number.isFinite(after) || !Number.isFinite(finish)) return end;
  return toDatetimeLocal(new Date(finish + (after - before)));
}

/**
 * Último día de un evento de día completo a partir de su DTEND, que es EXCLUSIVO
 * (RFC 5545 §3.6.1: «8–10 nov» se guarda con DTEND=20261111). Es lo que enseña el
 * formulario al abrirlo: las vistas ya pintan así el evento y el campo «Fin» tiene
 * que decir lo mismo que la rejilla. Sin fin, o con un fin que no pasa del inicio
 * (datos de otros clientes, o los guardados antes con el fin inclusivo), el último
 * día es el del inicio: nunca un fin anterior al inicio.
 */
export function finInclusivo(start: Date, end: Date | undefined): Date {
  if (!end) return start;
  const last = addDays(end, -1);
  return last.getTime() < start.getTime() ? start : last;
}

/**
 * DTEND exclusivo que se guarda para un día completo cuyo último día es el de `end`
 * (valores de datetime-local; la hora se conserva para no dejar en blanco el campo
 * si luego se quita «todo el día»). Un fin vacío o anterior al inicio cuenta como un
 * día suelto: su DTEND es el día siguiente al inicio, nunca igual (inválido).
 */
export function finExclusivo(start: string, end: string): string {
  const last = end && Date.parse(end) >= Date.parse(start) ? end : start;
  const [y, m, d] = last.slice(0, 10).split('-').map(Number);
  if (!y || !m || !d) return end;
  return withLocalDate(last, toDatetimeLocal(new Date(y, m - 1, d + 1)).slice(0, 10));
}

function capitalize(s: string): string {
  return s.charAt(0).toUpperCase() + s.slice(1);
}
