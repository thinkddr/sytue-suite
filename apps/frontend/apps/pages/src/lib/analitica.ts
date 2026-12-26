/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los agregados de analítica de un sitio: leerlos, también de un servicio anterior que solo daba los
 * totales de 30 días, y agruparlos para la gráfica. Puro, sin DOM ni red.
 */

export const PERIODOS = [7, 30, 90, 365] as const;
export type Periodo = (typeof PERIODOS)[number];

export interface FilaAnalitica {
  value: string;
  pageviews: number;
}

export interface ResumenAnalitica {
  pageviews: number;
  visitors: number;
  /** Lo que se ha contado, día a día. `null`: contesta un servicio que solo da los totales. */
  detalle: {
    desde: string;
    hasta: string;
    puntos: { dia: string; pageviews: number }[];
    paginas: FilaAnalitica[];
    procedencia: FilaAnalitica[];
  } | null;
}

const objeto = (v: unknown): Record<string, unknown> =>
  v !== null && typeof v === 'object' ? (v as Record<string, unknown>) : {};
const numero = (v: unknown): number => (typeof v === 'number' && Number.isFinite(v) ? v : 0);
const texto = (v: unknown): string => (typeof v === 'string' ? v : '');
const lista = (v: unknown): Record<string, unknown>[] => (Array.isArray(v) ? v.map(objeto) : []);
const esDia = (v: unknown): v is string =>
  typeof v === 'string' && /^\d{4}-\d{2}-\d{2}$/.test(v) && !Number.isNaN(Date.parse(v));

export function leerResumen(json: unknown): ResumenAnalitica | null {
  if (json === null || typeof json !== 'object') return null;
  const r = objeto(json);
  const totales = objeto(r.totals);
  const filas = (v: unknown) =>
    lista(v).map((f) => ({ value: texto(f.value), pageviews: numero(f.pageviews) }));
  return {
    pageviews: numero(totales.pageviews),
    visitors: numero(totales.visitors),
    detalle:
      esDia(r.from) && esDia(r.to)
        ? {
            desde: r.from,
            hasta: r.to,
            puntos: lista(r.points).map((p) => ({
              dia: texto(p.at).slice(0, 10),
              pageviews: numero(p.pageviews),
            })),
            paginas: filas(r.pages),
            procedencia: filas(r.sources),
          }
        : null,
  };
}

export interface Barra {
  desde: string;
  hasta: string;
  pageviews: number;
}

const DIA_MS = 86_400_000;

/**
 * Las barras de la gráfica: por días hasta un mes, por semanas hasta un trimestre y por meses en
 * adelante. Un día sin visitas no viene del servicio, y aquí es un cero: saltárselo pintaría una
 * semana parada como si no hubiera existido.
 */
export function agrupar(detalle: NonNullable<ResumenAnalitica['detalle']>): Barra[] {
  const porDia = new Map(detalle.puntos.map((p) => [p.dia, p.pageviews]));
  const inicio = Date.parse(detalle.desde);
  const dias = Math.round((Date.parse(detalle.hasta) - inicio) / DIA_MS) + 1;
  const barras: Barra[] = [];
  for (let i = 0; i < dias; i++) {
    const dia = new Date(inicio + i * DIA_MS).toISOString().slice(0, 10);
    const ultima = barras.at(-1);
    const nueva =
      !ultima ||
      (dias <= 31 ? true : dias <= 92 ? i % 7 === 0 : ultima.hasta.slice(0, 7) !== dia.slice(0, 7));
    if (nueva) barras.push({ desde: dia, hasta: dia, pageviews: porDia.get(dia) ?? 0 });
    else {
      ultima.hasta = dia;
      ultima.pageviews += porDia.get(dia) ?? 0;
    }
  }
  return barras;
}
