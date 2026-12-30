/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los periodos de una regla de formato condicional por fechas («hoy», «la semana pasada»…)
 * y las cuentas de calendario sobre números de serie que piden. Los nombres son los de
 * Excel (`timePeriod`), así que la regla va y vuelve al .xlsx sin traducirla. La semana
 * empieza en lunes. La app nativa hace lo mismo (`apps/fyne/calcus/periodos.go`), con los
 * mismos vectores (`test/vectores/calcus-funciones.json`).
 */

export const PERIODOS = [
  'today',
  'yesterday',
  'tomorrow',
  'last7Days',
  'lastWeek',
  'thisWeek',
  'nextWeek',
  'lastMonth',
  'thisMonth',
  'nextMonth',
] as const;
export type Periodo = (typeof PERIODOS)[number];

export function esPeriodo(v: unknown): v is Periodo {
  return (PERIODOS as readonly unknown[]).includes(v);
}

/** Los periodos con los que filtra un campo de fechas de una tabla dinámica: los de los
 *  filtros dinámicos de Excel (`dynamicFilter`), que además de los de arriba tienen
 *  trimestres y años. */
export const PERIODOS_FILTRO = [
  'today',
  'yesterday',
  'tomorrow',
  'thisWeek',
  'lastWeek',
  'nextWeek',
  'thisMonth',
  'lastMonth',
  'nextMonth',
  'thisQuarter',
  'lastQuarter',
  'nextQuarter',
  'thisYear',
  'lastYear',
  'nextYear',
  'yearToDate',
] as const;
export type PeriodoFiltro = (typeof PERIODOS_FILTRO)[number];

const DIA_MS = 86_400_000;

/** El día de un número de serie, en milisegundos UTC. Hasta el 60 falta el fantasma de 1900. */
const utcDeSerial = (serial: number): number => {
  const n = Math.floor(serial);
  return Date.UTC(1899, 11, n < 61 ? 31 : 30) + n * DIA_MS;
};

/** Año, mes (0 a 11) y día de un número de serie. */
export function fechaDeSerial(serial: number): { a: number; m: number; d: number } {
  const f = new Date(utcDeSerial(serial));
  return { a: f.getUTCFullYear(), m: f.getUTCMonth(), d: f.getUTCDate() };
}

/** Número de serie de un día; el mes puede pasarse de 0 a 11 y arrastra el año. */
export function serialDeFecha(a: number, m: number, d: number): number {
  const n = Math.round((Date.UTC(a, m, d) - Date.UTC(1899, 11, 30)) / DIA_MS);
  return n < 61 ? n - 1 : n;
}

/** Un número de serie como lo escribe un `<input type="date">`, y al revés: null si no es un día. */
export const isoDeSerial = (serial: number): string =>
  new Date(utcDeSerial(serial)).toISOString().slice(0, 10);
export function serialDeIso(iso: string): number | null {
  const [, a, m, d] = /^(\d{4})-(\d\d)-(\d\d)$/.exec(iso) ?? [];
  return d === undefined ? null : serialDeFecha(Number(a), Number(m) - 1, Number(d));
}

/** Día de la semana de un número de serie: 0 el lunes, 6 el domingo. */
export const diaDeSemana = (serial: number): number => (((Math.floor(serial) + 5) % 7) + 7) % 7;

/** Primer y último número de serie de un periodo, contado desde `hoy`. */
export function tramoDePeriodo(p: Periodo | PeriodoFiltro, hoy: number): [number, number] {
  const lunes = hoy - diaDeSemana(hoy);
  const { a, m } = fechaDeSerial(hoy);
  const mes = (i: number): [number, number] => [
    serialDeFecha(a, m + i, 1),
    serialDeFecha(a, m + i + 1, 0),
  ];
  const trimestre = (i: number): [number, number] => {
    const primero = m - (m % 3) + i * 3;
    return [serialDeFecha(a, primero, 1), serialDeFecha(a, primero + 3, 0)];
  };
  const año = (i: number): [number, number] => [
    serialDeFecha(a + i, 0, 1),
    serialDeFecha(a + i, 11, 31),
  ];
  switch (p) {
    case 'today':
      return [hoy, hoy];
    case 'yesterday':
      return [hoy - 1, hoy - 1];
    case 'tomorrow':
      return [hoy + 1, hoy + 1];
    case 'last7Days':
      return [hoy - 6, hoy];
    case 'lastWeek':
      return [lunes - 7, lunes - 1];
    case 'thisWeek':
      return [lunes, lunes + 6];
    case 'nextWeek':
      return [lunes + 7, lunes + 13];
    case 'lastMonth':
      return mes(-1);
    case 'thisMonth':
      return mes(0);
    case 'nextMonth':
      return mes(1);
    case 'lastQuarter':
      return trimestre(-1);
    case 'thisQuarter':
      return trimestre(0);
    case 'nextQuarter':
      return trimestre(1);
    case 'lastYear':
      return año(-1);
    case 'thisYear':
      return año(0);
    case 'nextYear':
      return año(1);
    case 'yearToDate':
      return [serialDeFecha(a, 0, 1), hoy];
  }
}
