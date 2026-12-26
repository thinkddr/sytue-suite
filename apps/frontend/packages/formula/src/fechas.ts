/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Fechas y horas como números, y los textos que se leen como una. Lo usan las funciones de
 * fecha, TEXT y la coacción a número («="2024-03-15"+1»).
 *
 * SISTEMA DE FECHA SERIE (ECMA-376 §18.17.4.1, «sistema 1900»):
 *   - El serial es un número: la parte entera cuenta días, la fraccional la hora.
 *   - Serial 1 = 1900-01-01 (el «cero», serial 0, es 1899-12-31, base del cálculo).
 *   - Se REPRODUCE el bug histórico de Lotus 1-2-3: 1900 se trata como bisiesto,
 *     así que existe el día fantasma 1900-02-29 = serial 60. Consecuencia: todo
 *     serial ≥ 61 (1900-03-01 en adelante) coincide EXACTAMENTE con Excel/Sheets.
 *   - Deviaciones deliberadas del bug (documentadas, sin valor práctico): DATE(1900,2,29)
 *     normaliza a 1900-03-01 (=61, no 60) y daysInMonth(1900,2)=28 (isLeap real).
 */

/* ---------- Conversión de fecha serie ↔ calendario ---------- */

export const MS_PER_DAY = 86_400_000;
export const SECS_PER_DAY = 86_400;
const MONTH_DAYS = [31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31];

/** Milisegundos UTC de la medianoche de (año, mes 1-based, día). Normaliza el
 *  desbordamiento de mes/día y evita la trampa de años de 2 cifras de Date.UTC. */
export function ymdToMs(y: number, m: number, d: number): number {
  const dt = new Date(0);
  dt.setUTCFullYear(y, m - 1, d);
  return dt.getTime();
}

/** Serial 0 = 1899-12-31. */
export const EPOCH_MS = ymdToMs(1899, 12, 31);

export function isLeap(y: number): boolean {
  return (y % 4 === 0 && y % 100 !== 0) || y % 400 === 0;
}

export function daysInMonth(y: number, m: number): number {
  if (m === 2) return isLeap(y) ? 29 : 28;
  return MONTH_DAYS[m - 1] ?? 30;
}

/** (año, mes, día) → serial entero, con el día fantasma 1900-02-29 = 60. */
export function serialFromYMD(y: number, m: number, d: number): number {
  let s = Math.round((ymdToMs(y, m, d) - EPOCH_MS) / MS_PER_DAY);
  if (s > 59) s += 1; // añade el inexistente 29-feb-1900 (bug 1900 bisiesto)
  return s;
}

/** Rango válido del sistema de fechas: [0, 2958465] = 1900-01-00 … 9999-12-31.
 *  Fuera de él, las funciones que PRODUCEN una fecha devuelven #NUM! (como Excel). */
export const MAX_SERIAL = serialFromYMD(9999, 12, 31);

/** Serial entero → {y, m, d} del calendario. Reproduce las quirks de Excel en
 *  los dos seriales especiales del sistema 1900. */
export function ymdFromSerial(day: number): { y: number; m: number; d: number } {
  if (day === 0) return { y: 1900, m: 1, d: 0 }; // «1900-01-00» de Excel (YEAR=1900)
  if (day === 60) return { y: 1900, m: 2, d: 29 }; // día fantasma
  const real = day > 60 ? day - 1 : day; // descuenta el 29-feb-1900 inexistente
  const dt = new Date(EPOCH_MS + real * MS_PER_DAY);
  return { y: dt.getUTCFullYear(), m: dt.getUTCMonth() + 1, d: dt.getUTCDate() };
}

/** Día de la semana 0=Domingo … 6=Sábado (serial 1 = 1900-01-01 = Domingo). */
export function dowSun(day: number): number {
  return (((day - 1) % 7) + 7) % 7;
}

/* ---------- Parseo de texto de fecha/hora (DATEVALUE / TIMEVALUE) ---------- */

/** Valida (año, mes, día) reales y devuelve el serial; undefined si no existe. */
export function checkedDate(y: number, m: number, d: number): number | undefined {
  if (m < 1 || m > 12) return undefined;
  if (d < 1 || d > daysInMonth(y, m)) return undefined;
  const s = serialFromYMD(y, m, d);
  return s < 0 ? undefined : s;
}

/** Expande un año de 2 cifras a la ventana de Excel (0-29 → 2000+, 30-99 → 1900+). */
export function expandYear(y: number): number {
  return y < 100 ? y + (y < 30 ? 2000 : 1900) : y;
}

const MESES =
  'january february march april may june july august september october november december'.split(
    ' ',
  );
const CON_MES_RE =
  /^(?:(\d{1,2})[\s-]+([a-z]{3,9})\.?|([a-z]{3,9})\.?\s+(\d{1,2}))(?:,\s*|[\s-]+)(\d{4}|\d{2})$/i;

/** El número de un mes en inglés, entero o en tres letras; 0 si no es uno. */
function mesDe(s: string): number {
  const t = s.toLowerCase();
  return MESES.findIndex((m) => m === t || m.slice(0, 3) === t) + 1;
}

/** Formatos de fecha aceptados: ISO «AAAA-M-D», «AAAA/M/D», US «M/D/AAAA» y con el mes en
 *  inglés, «5 Jan 2024» y «January 5, 2024», que es como los escribe una fórmula. */
export function parseDate(s: string): number | undefined {
  let m = /^(\d{4})-(\d{1,2})-(\d{1,2})$/.exec(s);
  if (m) return checkedDate(+m[1]!, +m[2]!, +m[3]!);
  m = /^(\d{1,4})\/(\d{1,2})\/(\d{1,4})$/.exec(s);
  if (m) {
    const a = +m[1]!;
    const b = +m[2]!;
    const c = +m[3]!;
    if (m[1]!.length === 4 || a > 31) return checkedDate(expandYear(a), b, c); // año primero
    let mo = a;
    let d = b;
    if (mo > 12 && d <= 12) [mo, d] = [d, mo]; // «D/M/AAAA» si el primero no es mes
    return checkedDate(expandYear(c), mo, d);
  }
  m = CON_MES_RE.exec(s);
  if (m) return checkedDate(expandYear(+m[5]!), mesDe(m[2] ?? m[3]!), +(m[1] ?? m[4]!));
  return undefined;
}

/** «H:M», «H:M:S», «H:M:S,mmm», con AM/PM opcional → fracción de día, que pasa de 1 si son
 *  más de 24 horas («36:30», una duración); undefined si no es una hora. */
export function parseTime(s: string): number | undefined {
  const m = /^(\d{1,4}):(\d{1,2})(?::(\d{1,2})(?:[.,](\d{1,3}))?)?\s*([APap][Mm])?$/.exec(s.trim());
  if (!m) return undefined;
  let h = +m[1]!;
  const mi = +m[2]!;
  const se = m[3] ? +m[3] + Number(`0.${m[4] ?? 0}`) : 0;
  if (mi > 59 || se >= 60) return undefined;
  const ap = m[5]?.toUpperCase();
  if (ap) {
    if (h < 1 || h > 12) return undefined;
    if (ap === 'PM' && h !== 12) h += 12;
    if (ap === 'AM' && h === 12) h = 0;
  }
  return (h * 3600 + mi * 60 + se) / SECS_PER_DAY;
}

/** Fecha con hora opcional (o solo hora) → serial; undefined si no parsea. Entre las dos vale
 *  un espacio o la «T» de ISO. */
export function parseDateTimeText(raw: string): number | undefined {
  const s = raw.trim();
  const tOnly = parseTime(s);
  if (tOnly !== undefined) return tOnly;
  const m = /^(\S.*?)([Tt]|\s)(\d{1,2}:.*)$/.exec(s);
  // Entre la fecha y la hora puede haber varios espacios, pero no antes de una «T».
  const d = parseDate(!m ? s : /t/i.test(m[2]!) ? m[1]! : m[1]!.trimEnd());
  if (d === undefined || !m) return d;
  const t = parseTime(m[3]!);
  return t === undefined || t >= 1 ? undefined : d + t;
}
