/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los casos de `testdata/cuentas.json`, que también pasa la app nativa
 * (`apps/fyne/apps/erp/cuentas_test.go`): un céntimo de diferencia entre las dos se ve aquí.
 */
import { describe, expect, test } from 'bun:test';
import type { SaldoCuenta, TramoAntiguedad } from '../components/tipos.js';
import {
  billetesPara,
  cambioDe,
  descuadreDe,
  esDia,
  formasDe,
  prevision,
  resultadosDe,
  situacionDe,
  tramoDe,
  type Abierta,
  type FilaPrevision,
  type Resultados,
  type Situacion,
} from './cuentas.js';

interface Casos {
  billetes: { total: number; billetes: number[] }[];
  cambios: { recibido: number; total: number; cambio: number | null }[];
  descuadres: { contado: number; fondo: number; efectivo: number; descuadre: number }[];
  tramos: { hoy: string; vencimiento: string; fecha: string; tramo: TramoAntiguedad }[];
  prevision: {
    nombre: string;
    hoy: string;
    cobros: Abierta[];
    pagos: Abierta[];
    filas: FilaPrevision[];
  }[];
  grupos: {
    nombre: string;
    saldos: SaldoCuenta[];
    resultados: Resultados;
    situacion: Situacion;
  }[];
  formas: { campo: 'nif' | 'correo'; escrito: string; pais: string; formas: string[] }[];
}

const casos = (await Bun.file(
  new URL('../../../../../fyne/apps/erp/testdata/cuentas.json', import.meta.url),
).json()) as Casos;

describe('las cuentas del ERP', () => {
  test('billetes, cambio y arqueo', () => {
    for (const c of casos.billetes) expect(billetesPara(c.total)).toEqual(c.billetes);
    for (const c of casos.cambios) expect(cambioDe(c.recibido, c.total)).toBe(c.cambio);
    for (const c of casos.descuadres)
      expect(descuadreDe(c.contado, c.fondo, c.efectivo)).toBe(c.descuadre);
  });

  test('tramos de antigüedad, con los cortes del servicio', () => {
    for (const c of casos.tramos) expect(tramoDe({ ...c, total: 1 }, c.hoy)).toBe(c.tramo);
  });

  for (const c of casos.prevision)
    test(`previsión: ${c.nombre}`, () => {
      expect(prevision(c.cobros, c.pagos, c.hoy)).toEqual(c.filas);
    });

  for (const c of casos.grupos)
    test(`resultados y balance: ${c.nombre}`, () => {
      expect(resultadosDe(c.saldos)).toEqual(c.resultados);
      expect(situacionDe(c.saldos)).toEqual(c.situacion);
    });

  test('las formas de un NIF y de un correo', () => {
    for (const c of casos.formas) expect(formasDe(c.campo, c.escrito, c.pais)).toEqual(c.formas);
  });

  test('un día que no existe no es un día', () => {
    expect(['2026-02-28', '2026-02-30', '2026-2-3', ''].map(esDia)).toEqual([
      true,
      false,
      false,
      false,
    ]);
  });
});
