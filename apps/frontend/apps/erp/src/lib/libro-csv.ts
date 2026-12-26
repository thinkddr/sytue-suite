/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El diario, el mayor y el sumas y saldos como CSV, con el mismo formato que la exportación
 * de las listas (`apps/nucleo/erp/exportar`): comas, punto decimal, importes en unidades
 * con dos decimales. Los textos pasan por `csvCell`, que neutraliza las fórmulas; los
 * importes los escribe el programa y van tal cual, para que un negativo se pueda sumar.
 * Espejo en `apps/fyne/apps/erp/libro_csv.go` (casos en `testdata/libro_csv.json`).
 */
import { csvCell } from '@sytue/config/csv';
import type { Asiento, Mayor, RespuestaBalance } from '../components/tipos.js';
import { deCentimos } from '../components/formato.js';
import { api, consulta } from './api.js';

/** Una celda: un texto de alguien o un importe en céntimos. */
type Celda = string | number;

function csv(cabecera: readonly string[], filas: readonly (readonly Celda[])[]): string {
  const linea = (f: readonly Celda[]): string =>
    f.map((c) => (typeof c === 'number' ? deCentimos(c) : csvCell(c))).join(',');
  return [cabecera, ...filas].map((f) => `${linea(f)}\n`).join('');
}

/** `YYYY-MM-DD` de una fecha del libro, que llega como día o como instante a medianoche. */
const dia = (f: string): string => f.slice(0, 10);

/** Una fila por apunte: fecha, diario, referencia, concepto, estado, cuenta, debe y haber. */
export function csvDelDiario(cabecera: readonly string[], asientos: readonly Asiento[]): string {
  return csv(
    cabecera,
    asientos.flatMap((a) =>
      (a.apuntes ?? []).map((p) => [
        dia(a.fecha),
        a.diario,
        a.ref,
        p.concepto || a.concepto,
        a.estado,
        p.cuenta,
        p.debe,
        p.haber,
      ]),
    ),
  );
}

export function csvDelBalance(cabecera: readonly string[], b: RespuestaBalance): string {
  return csv(
    cabecera,
    (b.cuentas ?? []).map((c) => [c.cuenta, c.debe, c.haber, c.saldo]),
  );
}

export function csvDelMayor(cabecera: readonly string[], m: Mayor): string {
  return csv(
    cabecera,
    m.apuntes.map((a) => [dia(a.fecha), a.ref, a.concepto, a.debe, a.haber, a.saldo]),
  );
}

/** Lo más que se baja del diario: 500 páginas de 200 asientos. */
const TOPE = 500;

/**
 * El diario ENTERO del período, de 200 en 200: cada página sigue al último asiento de la
 * anterior. Si uno se repite o las páginas no se acaban, falla: un libro con un hueco es
 * peor que no tenerlo.
 */
export async function diarioEntero(periodo: {
  desde?: string;
  hasta?: string;
}): Promise<Asiento[]> {
  const vistos = new Set<string>();
  const out: Asiento[] = [];
  let tras = '';
  for (let i = 0; i < TOPE; i++) {
    // oxlint-disable-next-line no-await-in-loop -- cada página sigue a la anterior
    const { asientos } = await api<{ asientos: Asiento[] | null }>(
      `libro${consulta({ limite: 200, ...periodo, tras })}`,
    );
    for (const a of asientos ?? []) {
      if (vistos.has(a.id)) throw new Error('asiento repetido');
      vistos.add(a.id);
      out.push(a);
    }
    // Hasta que venga una vacía: una página corta puede ser un tope del servicio.
    if (!asientos?.length) return out;
    tras = asientos[asientos.length - 1]!.id;
  }
  throw new Error('diario sin fin');
}

/** Entrega un CSV a la descarga del navegador. */
export function descargarCsv(nombre: string, contenido: string): void {
  const url = URL.createObjectURL(new Blob([contenido], { type: 'text/csv;charset=utf-8' }));
  const a = document.createElement('a');
  a.href = url;
  a.download = nombre;
  a.click();
  setTimeout(() => URL.revokeObjectURL(url), 10_000);
}
