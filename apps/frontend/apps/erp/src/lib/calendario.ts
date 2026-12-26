/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Un modelo con fechas, visto por meses. Espejo en `apps/fyne/apps/erp/calendario.go`, con
 * los mismos casos (`testdata/calendario.json`).
 */
import type { Modelo, Registro } from '../components/tipos.js';
import { esDia, sumarDias } from './cuentas.js';

/**
 * Los modelos que se miran por fechas. Es una lista y no «cualquiera con una fecha»: una
 * factura tiene fecha y nadie la busca en un calendario.
 */
export const MODELOS_CALENDARIO: readonly string[] = [
  'ausencia',
  'turno',
  'intervencion',
  'evento',
];

export function conCalendario(modelo: Modelo): boolean {
  return (
    MODELOS_CALENDARIO.includes(modelo.clave) &&
    modelo.campos.some((c) => c.clave === 'fecha_inicio')
  );
}

/** El día local de una fecha («2026-11-25») o de un instante RFC 3339; '' si no es ninguno. */
export function diaDe(valor: unknown): string {
  if (typeof valor !== 'string' || valor === '') return '';
  if (esDia(valor)) return valor;
  const d = new Date(valor);
  if (Number.isNaN(d.getTime()) || !/^\d{4}-\d{2}-\d{2}T/.test(valor)) return '';
  const dos = (n: number): string => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${dos(d.getMonth() + 1)}-${dos(d.getDate())}`;
}

/** «2026-11» y cuántos meses, a «2026-12». */
export function sumarMeses(mes: string, n: number): string {
  const total = Number(mes.slice(0, 4)) * 12 + Number(mes.slice(5, 7)) - 1 + n;
  return `${String(Math.floor(total / 12)).padStart(4, '0')}-${String((total % 12) + 1).padStart(2, '0')}`;
}

/** Las semanas enteras (de lunes a domingo) que tocan ese mes: 28, 35 o 42 días. */
export function diasDelMes(mes: string): string[] {
  const primero = `${mes}-01`;
  const lunes = sumarDias(primero, -((new Date(`${primero}T00:00:00Z`).getUTCDay() + 6) % 7));
  const siguiente = `${sumarMeses(mes, 1)}-01`;
  const dias: string[] = [];
  for (let d = lunes; d < siguiente || dias.length % 7 !== 0; d = sumarDias(d, 1)) dias.push(d);
  return dias;
}

/**
 * Lo de cada día: un registro sale en todos los días que ocupa. Si el fin falta o va antes
 * que el principio, ocupa solo el primero. Los que no tienen fecha van aparte: se cuentan,
 * no se pierden.
 */
export function repartirEnDias(
  registros: readonly Registro[],
  dias: readonly string[],
): { porDia: Map<string, Registro[]>; sinFecha: number } {
  const porDia = new Map<string, Registro[]>(dias.map((d) => [d, []]));
  let sinFecha = 0;
  const orden = (r: Registro): string => String(r.data['fecha_inicio'] ?? '');
  const ordenados = [...registros].sort((a, b) =>
    orden(a) === orden(b) ? (a.id < b.id ? -1 : 1) : orden(a) < orden(b) ? -1 : 1,
  );
  for (const r of ordenados) {
    const desde = diaDe(r.data['fecha_inicio']);
    if (!desde) {
      sinFecha++;
      continue;
    }
    const hasta = diaDe(r.data['fecha_fin']);
    for (const d of dias)
      if (d === desde || (d > desde && hasta !== '' && d <= hasta)) porDia.get(d)!.push(r);
  }
  return { porDia, sinFecha };
}
