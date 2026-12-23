/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que sale en papel: el periodo que se mira, por días y en una lista. La rejilla no se
 * imprime tal cual porque es una ventana que desplaza (de la semana saldrían las horas
 * que caben en pantalla) y en el mes cada título va recortado. Fyne escribe la misma
 * lista en un PDF (`apps/fyne/calendario/imprimir.go`).
 */
import type { GridEvent } from '../components/CalendarGrid.js';
import { AGENDA_DAYS, addDays, daysGrid, startOfDay, type ViewMode } from '../components/dates.js';
import { eventosDelDia, type FilaDia } from '../components/modeloMesCompacto.js';

export interface DiaImpreso {
  dia: Date;
  filas: FilaDia[];
}

/** Los días de la vista: en el mes, los del mes y no los 42 de la rejilla. */
export function diasDelPeriodo(mode: ViewMode, cursor: Date, semana: Date[]): Date[] {
  if (mode === 'week') return semana;
  if (mode === 'days') return daysGrid(cursor);
  if (mode === 'day') return [startOfDay(cursor)];
  const [desde, n] =
    mode === 'month'
      ? [
          new Date(cursor.getFullYear(), cursor.getMonth(), 1),
          new Date(cursor.getFullYear(), cursor.getMonth() + 1, 0).getDate(),
        ]
      : [startOfDay(cursor), AGENDA_DAYS];
  return Array.from({ length: n }, (_, i) => addDays(desde, i));
}

/** Los días que tienen algo, con sus eventos en el orden de la agenda. */
export function listaImpresa(dias: readonly Date[], events: GridEvent[]): DiaImpreso[] {
  return dias
    .map((dia) => ({ dia, filas: eventosDelDia(dia, events) }))
    .filter((d) => d.filas.length > 0);
}
