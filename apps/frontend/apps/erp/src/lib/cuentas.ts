/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las cuentas que hace la interfaz con dinero y fechas: el cambio, el arqueo, los tramos
 * de lo pendiente, la previsión y los resultados. Todo en CÉNTIMOS enteros y con fechas
 * `YYYY-MM-DD`, sin coma flotante ni husos. Espejo en `apps/fyne/apps/erp/cuentas.go`:
 * las dos versiones pasan los mismos casos (`apps/fyne/apps/erp/testdata/cuentas.json`).
 */
import type { SaldoCuenta, TramoAntiguedad } from '../components/tipos.js';

// --- Punto de venta ---------------------------------------------------------------

/** Los billetes que se ofrecen de un toque al cobrar en efectivo, en céntimos. */
export const BILLETES: readonly number[] = [1000, 2000, 5000];

/** Los billetes que cubren `total`: uno que no llega no es un cobro. El exacto va aparte. */
export function billetesPara(total: number): number[] {
  return total > 0 ? BILLETES.filter((b) => b > total) : [];
}

/** El cambio de una entrega en efectivo, o null si lo recibido no llega. */
export function cambioDe(recibido: number, total: number): number | null {
  return recibido < total ? null : recibido - total;
}

/** Lo contado menos lo que debería haber: positivo sobra, negativo falta. */
export function descuadreDe(contado: number, fondo: number, efectivo: number): number {
  return contado - (fondo + efectivo);
}

// --- Fechas -----------------------------------------------------------------------

const DIA = 86_400_000;

/** Los días de calendario de `desde` a `hasta`; UTC en los dos, así que no hay husos. */
export function diasEntre(desde: string, hasta: string): number {
  return Math.round((Date.parse(`${hasta}T00:00:00Z`) - Date.parse(`${desde}T00:00:00Z`)) / DIA);
}

export function sumarDias(dia: string, n: number): string {
  return new Date(Date.parse(`${dia}T00:00:00Z`) + n * DIA).toISOString().slice(0, 10);
}

/** ¿Es un día de verdad? «2026-02-30» no lo es, y `Date.parse` lo rechaza o lo mueve. */
export function esDia(texto: string): boolean {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(texto)) return false;
  const ms = Date.parse(`${texto}T00:00:00Z`);
  return !Number.isNaN(ms) && new Date(ms).toISOString().slice(0, 10) === texto;
}

// --- Lo pendiente -----------------------------------------------------------------

/** Una factura abierta, con lo justo para repartirla. */
export interface Abierta {
  vencimiento?: string | undefined;
  fecha?: string | undefined;
  total: number;
}

/**
 * El día en que toca cobrarla o pagarla: su vencimiento o, si no lo tiene, su fecha. Es la
 * regla de `Antiguedad` del servicio, y tiene que serlo: los tramos se abren con esto.
 */
export function diaDePago(f: Abierta, hoy: string): string {
  if (f.vencimiento && esDia(f.vencimiento)) return f.vencimiento;
  return f.fecha && esDia(f.fecha) ? f.fecha : hoy;
}

/** El tramo de antigüedad de una factura abierta, con los cortes del servicio. */
export function tramoDe(f: Abierta, hoy: string): TramoAntiguedad {
  const dias = diasEntre(diaDePago(f, hoy), hoy);
  if (dias <= 0) return 'al_dia';
  if (dias <= 30) return '1_30';
  if (dias <= 60) return '31_60';
  return dias <= 90 ? '61_90' : 'mas_90';
}

/** Cuántas semanas enseña la previsión, contando la que corre. */
export const SEMANAS_PREVISION = 8;

/** Una fila de la previsión. `acumulado` es el neto de esta fila y de las de antes. */
export interface FilaPrevision {
  tramo: 'vencido' | 'semana' | 'despues';
  /** El primer día de la semana (de la que corre, hoy); vacío en las otras dos. */
  desde: string;
  cobros: number;
  pagos: number;
  neto: number;
  acumulado: number;
}

/**
 * Cuándo entra y sale lo pendiente: lo ya vencido, las próximas semanas (de lunes a
 * domingo; la primera, desde hoy) y lo de después. No predice nada: reparte por su
 * vencimiento las facturas emitidas que siguen abiertas.
 */
export function prevision(
  cobros: readonly Abierta[],
  pagos: readonly Abierta[],
  hoy: string,
): FilaPrevision[] {
  // `getUTCDay` da 0 al domingo: el lunes de la semana que corre.
  const lunes = sumarDias(hoy, -((new Date(`${hoy}T00:00:00Z`).getUTCDay() + 6) % 7));
  const filas: FilaPrevision[] = [
    { tramo: 'vencido', desde: '', cobros: 0, pagos: 0, neto: 0, acumulado: 0 },
    ...Array.from({ length: SEMANAS_PREVISION }, (_, i) => ({
      tramo: 'semana' as const,
      desde: i === 0 ? hoy : sumarDias(lunes, 7 * i),
      cobros: 0,
      pagos: 0,
      neto: 0,
      acumulado: 0,
    })),
    { tramo: 'despues', desde: '', cobros: 0, pagos: 0, neto: 0, acumulado: 0 },
  ];
  const repartir = (de: readonly Abierta[], lado: 'cobros' | 'pagos'): void => {
    for (const f of de) {
      const dia = diaDePago(f, hoy);
      const semana = Math.floor(diasEntre(lunes, dia) / 7);
      const i = dia < hoy ? 0 : Math.min(semana, SEMANAS_PREVISION) + 1;
      filas[i]![lado] += f.total;
    }
  };
  repartir(cobros, 'cobros');
  repartir(pagos, 'pagos');
  let acumulado = 0;
  for (const f of filas) {
    f.neto = f.cobros - f.pagos;
    acumulado += f.neto;
    f.acumulado = acumulado;
  }
  return filas;
}

// --- Resultados y balance -----------------------------------------------------------

/** Las cuentas de un grupo del plan (su primera cifra) con lo que suman. */
export interface GrupoCuentas {
  /** «1»…«9», u «otros» si la cuenta no empieza por una cifra del plan. */
  grupo: string;
  importe: number;
  cuentas: { cuenta: string; importe: number }[];
}

export interface Resultados {
  /** Grupo 7, con el haber en positivo. */
  ingresos: GrupoCuentas | null;
  /** Grupo 6, con el debe en positivo. */
  gastos: GrupoCuentas | null;
  resultado: number;
  /**
   * Hay movimiento en la 129: un asiento de regularización lleva allí el resultado y deja
   * los grupos 6 y 7 a cero, así que estas cifras ya no dicen lo que se ganó.
   */
  regularizado: boolean;
}

export interface Situacion {
  activo: GrupoCuentas[];
  pasivo: GrupoCuentas[];
  total_activo: number;
  /** Con el resultado dentro: lo ganado y aún sin repartir es de los socios. */
  total_pasivo: number;
  resultado: number;
}

function agrupar(filas: readonly { cuenta: string; importe: number }[]): GrupoCuentas[] {
  const grupos = new Map<string, GrupoCuentas>();
  for (const f of filas) {
    if (f.importe === 0) continue;
    const grupo = /^[1-9]/.test(f.cuenta) ? f.cuenta.charAt(0) : 'otros';
    const g = grupos.get(grupo) ?? { grupo, importe: 0, cuentas: [] };
    g.importe += f.importe;
    g.cuentas.push(f);
    grupos.set(grupo, g);
  }
  // «otros» va detrás de las cifras: 'o' > '9'.
  return [...grupos.values()].sort((a, b) => (a.grupo < b.grupo ? -1 : 1));
}

/** Los resultados del período: `saldos` es el sumas y saldos de ESE período. */
export function resultadosDe(saldos: readonly SaldoCuenta[]): Resultados {
  const de = (cifra: string, signo: 1 | -1): GrupoCuentas | null =>
    agrupar(
      saldos
        .filter((s) => s.cuenta.startsWith(cifra))
        .map((s) => ({ cuenta: s.cuenta, importe: signo * (s.debe - s.haber) || 0 })),
    )[0] ?? null;
  const ingresos = de('7', -1);
  const gastos = de('6', 1);
  return {
    ingresos,
    gastos,
    resultado: (ingresos?.importe ?? 0) - (gastos?.importe ?? 0),
    regularizado: saldos.some((s) => s.cuenta.startsWith('129') && (s.debe !== 0 || s.haber !== 0)),
  };
}

/**
 * La situación a una fecha: `saldos` es el sumas y saldos DESDE EL PRINCIPIO hasta ella.
 * Los grupos 2 y 3 son activo aunque alguna cuenta reste (la amortización, el deterioro);
 * el 1 es patrimonio o deuda; en el 4 y el 5 manda el signo de cada cuenta (un cliente que
 * debe es activo, un proveedor sin pagar es pasivo). Lo que no encaja se enseña igual, por
 * su signo: nada se calla. Con el libro cuadrado, los dos totales salen iguales.
 */
export function situacionDe(saldos: readonly SaldoCuenta[]): Situacion {
  const activo: { cuenta: string; importe: number }[] = [];
  const pasivo: { cuenta: string; importe: number }[] = [];
  let resultado = 0;
  for (const s of saldos) {
    const saldo = s.debe - s.haber;
    const grupo = s.cuenta.charAt(0);
    if (grupo === '6' || grupo === '7') resultado -= saldo;
    else if (grupo === '2' || grupo === '3' || (grupo !== '1' && saldo > 0))
      activo.push({ cuenta: s.cuenta, importe: saldo });
    else pasivo.push({ cuenta: s.cuenta, importe: -saldo || 0 });
  }
  const suma = (de: readonly { importe: number }[]): number =>
    de.reduce((t, f) => t + f.importe, 0);
  return {
    activo: agrupar(activo),
    pasivo: agrupar(pasivo),
    total_activo: suma(activo),
    total_pasivo: suma(pasivo) + resultado,
    resultado: resultado || 0,
  };
}

// --- Contactos repetidos --------------------------------------------------------------

/**
 * Las formas con las que un NIF o un correo puede estar guardado. El servicio los guarda
 * como se escribieron y busca por igualdad exacta, así que se pregunta por lo escrito y
 * por sus formas normales: el NIF en mayúsculas, sin separadores, con y sin el prefijo del
 * país (`dominio.VariantesNIF`); el correo, en minúsculas.
 */
export function formasDe(campo: 'nif' | 'correo', escrito: string, pais = ''): string[] {
  const texto = escrito.trim();
  if (texto === '') return [];
  if (campo === 'correo')
    return /^[^\s@]+@[^\s@]+$/.test(texto) ? unicas([texto, texto.toLowerCase()]) : [];
  const n = texto.toUpperCase().replace(/[^A-Z0-9]/g, '');
  // Con menos no es un NIF de ningún país: se está escribiendo.
  if (n.length < 7) return [];
  if (/^[A-Z]{2}/.test(n)) return unicas([texto, n, n.slice(2)]);
  const prefijo = pais === 'GR' ? 'EL' : pais;
  return unicas([texto, n, ...(prefijo ? [prefijo + n] : [])]);
}

function unicas(de: string[]): string[] {
  return [...new Set(de)];
}
