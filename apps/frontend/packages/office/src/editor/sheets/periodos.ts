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

const DIA_MS = 86_400_000;

/** Año, mes (0 a 11) y día de un número de serie. Hasta el 60 falta el día fantasma de 1900. */
export function fechaDeSerial(serial: number): { a: number; m: number; d: number } {
  const n = Math.floor(serial);
  const f = new Date(Date.UTC(1899, 11, n < 61 ? 31 : 30) + n * DIA_MS);
  return { a: f.getUTCFullYear(), m: f.getUTCMonth(), d: f.getUTCDate() };
}

/** Número de serie de un día; el mes puede pasarse de 0 a 11 y arrastra el año. */
export function serialDeFecha(a: number, m: number, d: number): number {
  const n = Math.round((Date.UTC(a, m, d) - Date.UTC(1899, 11, 30)) / DIA_MS);
  return n < 61 ? n - 1 : n;
}

/** Día de la semana de un número de serie: 0 el lunes, 6 el domingo. */
export const diaDeSemana = (serial: number): number => (((Math.floor(serial) + 5) % 7) + 7) % 7;

/** Primer y último número de serie de un periodo, contado desde `hoy`. */
export function tramoDePeriodo(p: Periodo, hoy: number): [number, number] {
  const lunes = hoy - diaDeSemana(hoy);
  const { a, m } = fechaDeSerial(hoy);
  const mes = (i: number): [number, number] => [
    serialDeFecha(a, m + i, 1),
    serialDeFecha(a, m + i + 1, 0),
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
  }
}
