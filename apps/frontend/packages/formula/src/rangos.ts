/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los rangos que leen las fórmulas de un motor: qué fórmulas hay que recalcular cuando cambia
 * una de sus celdas, y sus valores mientras no cambie ninguna. Apuntar cada celda de cada
 * rango costaba, con 3.000 BUSCARV sobre la misma tabla de 3.000 filas, 27 millones de
 * apuntes y 5,7 GB. Gemelo de `apps/nucleo/formula/rangos.go`.
 */
import type { RefRange } from './registry.js';
import type { Valor } from './values.js';

export interface Rango extends RefRange {
  readonly clave: string;
  /** Las fórmulas que lo leen. */
  readonly lectoras: Set<string>;
  /** Ninguna de ellas está calculada: ya se avisó de un cambio y no hace falta otra vez. */
  avisado: boolean;
  /** Veces que se han pedido sus valores desde que cambió algo. */
  lecturas: number;
  /** Sus valores, con las celdas vacías marcadas y sin marcar. */
  crudo: Valor[][] | undefined;
  limpio: Valor[][] | undefined;
}

/** Con más columnas, el rango se busca por la hoja y no por cada columna. */
const MAX_COLUMNAS = 64;
/** Tope de celdas con sus valores guardados entre todos los rangos. */
const MAX_GUARDADAS = 1_000_000;

const celdasDe = (r: Rango): number => (r.c2 - r.c1 + 1) * (r.r2 - r.r1 + 1);

export class Rangos {
  private readonly todos = new Map<string, Rango>();
  private readonly porSitio = new Map<string, Set<Rango>>();
  private guardadas = 0;

  /** ¿Hay valores guardados? */
  get conValores(): boolean {
    return this.guardadas > 0;
  }

  private static *sitios(r: Rango): Generator<string> {
    if (r.c2 - r.c1 >= MAX_COLUMNAS) yield r.sheet;
    else for (let c = r.c1; c <= r.c2; c++) yield `${c}!${r.sheet}`;
  }

  /** El rango, que se da de alta si no estaba. Un eje entero acaba en Infinity. */
  de(rr: RefRange): Rango {
    const clave = `${rr.c1}:${rr.r1}:${rr.c2}:${rr.r2}!${rr.sheet}`;
    let r = this.todos.get(clave);
    if (!r) {
      const { sheet, c1, r1, c2, r2 } = rr;
      const nada = { avisado: false, lecturas: 0, crudo: undefined, limpio: undefined };
      r = { clave, sheet, c1, r1, c2, r2, lectoras: new Set(), ...nada };
      this.todos.set(clave, r);
      for (const s of Rangos.sitios(r)) {
        const hay = this.porSitio.get(s);
        if (hay) hay.add(r);
        else this.porSitio.set(s, new Set([r]));
      }
    }
    return r;
  }

  /** Llama a `f` con cada rango que contiene la celda. */
  cada(sheet: string, col: number, row: number, f: (r: Rango) => void): void {
    if (this.todos.size === 0) return;
    for (const sitio of [`${col}!${sheet}`, sheet]) {
      for (const r of this.porSitio.get(sitio) ?? []) {
        if (row >= r.r1 && row <= r.r2 && col >= r.c1 && col <= r.c2) f(r);
      }
    }
  }

  /** Guarda los valores de un rango que se está leyendo más de una vez. */
  guardar(r: Rango, crudo: boolean, valores: Valor[][]): void {
    const n = celdasDe(r);
    if (r.lecturas < 2 || this.guardadas + n > MAX_GUARDADAS) return;
    this.guardadas += n;
    if (crudo) r.crudo = valores;
    else r.limpio = valores;
  }

  /** Ha cambiado algo del rango: se olvidan sus valores, y él si no lo lee ninguna fórmula. */
  olvidar(r: Rango): void {
    if (r.crudo) this.guardadas -= celdasDe(r);
    if (r.limpio) this.guardadas -= celdasDe(r);
    r.crudo = r.limpio = undefined;
    r.lecturas = 0;
    if (r.lectoras.size > 0) return;
    this.todos.delete(r.clave);
    for (const s of Rangos.sitios(r)) this.porSitio.get(s)?.delete(r);
  }

  /** La fórmula `k` ya no lee el rango. */
  soltar(r: Rango, k: string): void {
    r.lectoras.delete(k);
    if (r.lectoras.size === 0) this.olvidar(r);
  }

  olvidarTodos(): void {
    for (const r of this.todos.values()) this.olvidar(r);
  }
}
