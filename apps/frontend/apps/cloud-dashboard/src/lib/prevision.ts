/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cuánto se habrá gastado a final de mes si se sigue al ritmo de ahora.
 *
 * Es la cuenta de `domain.BuildInvoiceLines` —la cuota del plan más lo que pase de lo
 * incluido— sobre un consumo proyectado. Una estimación: la pantalla lo dice, con los días
 * que ha contado.
 */
import { METRICS, round2 } from './pricing.js';

const DIA_MS = 86_400_000;

export interface LineaPrevista {
  metric: string;
  /** Lo que se lleva consumido en el mes. */
  llevas: number;
  /** Lo que se prevé a final de mes. */
  previsto: number;
  /** Lo que el plan ya incluye. */
  incluido: number;
  /** Lo que costará el exceso. */
  coste: number;
}

export interface Prevision {
  total: number;
  baseEur: number;
  lineas: LineaPrevista[];
  /** Días ENTEROS del mes con los que se ha calculado. */
  dias: number;
  diasDelMes: number;
}

/**
 * La previsión del mes en curso, en UTC como lo cuenta la facturación. null el primer día:
 * multiplicar tres horas por doscientas cuarenta no es una previsión.
 */
export function preverMes(
  uso: readonly { metric: string; total: number }[],
  plan: { baseEur: number; included: Record<string, number> },
  precios: readonly { metric: string; priceEur: number }[],
  ahora: Date,
): Prevision | null {
  const [anio, mes] = [ahora.getUTCFullYear(), ahora.getUTCMonth()];
  const inicio = Date.UTC(anio, mes, 1);
  const pasado = (ahora.getTime() - inicio) / DIA_MS;
  const diasDelMes = (Date.UTC(anio, mes + 1, 1) - inicio) / DIA_MS;
  if (pasado < 1) return null;

  const lineas = uso.flatMap(({ metric, total }): LineaPrevista[] => {
    const precio =
      precios.find((p) => p.metric === metric)?.priceEur ?? METRICS[metric]?.pricePerUnit;
    // Sin tarifa no se factura (una métrica nueva), igual que en el servicio.
    if (precio === undefined) return [];
    const llevas = Math.max(0, total);
    const previsto = (llevas * diasDelMes) / pasado;
    const incluido = plan.included[metric] ?? 0;
    return [
      {
        metric,
        llevas,
        previsto,
        incluido,
        coste: round2(Math.max(0, previsto - incluido) * precio),
      },
    ];
  });
  return {
    total: round2(plan.baseEur + lineas.reduce((suma, l) => suma + l.coste, 0)),
    baseEur: plan.baseEur,
    lineas,
    dias: Math.floor(pasado),
    diasDelMes,
  };
}
