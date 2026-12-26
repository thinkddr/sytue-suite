/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Reglas, cuadrícula y guías del visor: las cuentas. Son de cómo se mira el documento; nada
 * de esto va al PDF. Fyne: `reglas.go`; los casos de las dos, en `testdata/reglas.json`.
 */

export type Unidad = 'mm' | 'cm' | 'in' | 'pt';
export const UNIDADES: readonly Unidad[] = ['mm', 'cm', 'in', 'pt'];

/** Lo que mide cada unidad, en puntos. */
export const PUNTOS: Record<Unidad, number> = { mm: 72 / 25.4, cm: 72 / 2.54, in: 72, pt: 1 };

/** Cada cuántos puntos va una raya de la cuadrícula y cada cuántas, una más fuerte. */
export const CUADRICULA: Record<Unidad, { paso: number; fuertes: number }> = {
  mm: { paso: 5 * PUNTOS.mm, fuertes: 2 },
  cm: { paso: 5 * PUNTOS.mm, fuertes: 2 },
  in: { paso: 18, fuertes: 4 },
  pt: { paso: 10, fuertes: 5 },
};

/** Lo que mueve una guía una flecha, en puntos. */
export const PASO_DE_GUIA: Record<Unidad, number> = {
  mm: PUNTOS.mm,
  cm: PUNTOS.mm,
  in: 72 / 16,
  pt: 1,
};

/** Lo que se recuerda de quien mira. */
export interface VistaDeReglas {
  reglas: boolean;
  cuadricula: boolean;
  /** Las cajas de cada página: por dónde se corta, la sangre… */
  cajas: boolean;
  /** Los trazos de la página, a un píxel a cualquier zoom. */
  finas: boolean;
  /** Lo que se dibuja o se mueve cae en las guías y en la cuadrícula. */
  ajustar: boolean;
  unidad: Unidad;
}

/** `x`: vertical, a esa distancia del borde izquierdo de la página; `y`: horizontal. */
export type Eje = 'x' | 'y';

export interface Guia {
  id: number;
  /** Desde 1. */
  pagina: number;
  eje: Eje;
  /** En puntos, desde la esquina de arriba a la izquierda. */
  en: number;
  /** Se ha puesto con el teclado, que sigue en ella. */
  enfocar?: boolean;
}

export function vistaDeReglas(guardada: unknown): VistaDeReglas {
  const v = (guardada ?? {}) as Partial<VistaDeReglas>;
  return {
    reglas: v.reglas === true,
    cuadricula: v.cuadricula === true,
    cajas: v.cajas === true,
    finas: v.finas === true,
    ajustar: v.ajustar !== false,
    unidad: UNIDADES.find((u) => u === v.unidad) ?? 'cm',
  };
}

/** Lo que tiene que haber entre dos números de la regla, en píxeles. */
const ENTRE_NUMEROS = 40;

/** Cada cuántas unidades lleva número la regla a ese zoom, y en cuántas partes va lo de en medio. */
export function divisiones(unidad: Unidad, zoom: number): { cada: number; partes: number } {
  for (let diez = 1; ; diez *= 10)
    for (const [n, partes] of [
      [1, 10],
      [2, 4],
      [5, 5],
    ] as const) {
      const cada = n * diez;
      if (cada * PUNTOS[unidad] * zoom >= ENTRE_NUMEROS || cada >= 1e6)
        return { cada, partes: unidad === 'in' && cada === 1 ? 8 : partes };
    }
}

/**
 * Cuánto hay que correr esos valores para que el más cercano caiga en una guía o en la
 * cuadrícula (`paso` 0, sin ella); 0 si no hay ninguna a menos de `tolerancia`.
 */
export function iman(
  valores: readonly number[],
  guias: readonly number[],
  paso: number,
  tolerancia: number,
): number {
  let corre = 0;
  let cerca = tolerancia;
  for (const v of valores)
    for (const linea of paso > 0 ? [...guias, Math.round(v / paso) * paso] : guias)
      if (Math.abs(linea - v) < cerca) {
        corre = linea - v;
        cerca = Math.abs(corre);
      }
  return corre;
}

/** Una distancia en esa unidad, como se escribe: «5,25 cm». */
export function medidaEscrita(puntos: number, unidad: Unidad, locale: string): string {
  const decimales = unidad === 'pt' ? 0 : unidad === 'mm' ? 1 : 2;
  const n = (puntos / PUNTOS[unidad]).toLocaleString(locale, { maximumFractionDigits: decimales });
  return `${n} ${unidad}`;
}
