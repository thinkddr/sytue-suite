/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cuánta luz hay en la foto (el histograma) y qué exposición y contraste le irían bien.
 * Todo se calcula aquí, con los píxeles de la vista previa: no sale nada a ningún sitio,
 * así que vale también para una foto cifrada y sin conexión.
 *
 * Fyne hace la MISMA cuenta en `apps/fyne/apps/photos/histograma.go`, con los mismos casos
 * en `testdata/histograma.json` y `testdata/ajuste-automatico.json`.
 */
import { luminancia } from './motor.js';

export const BARRAS = 64;

export interface Histograma {
  /** 64 barras, de lo más oscuro a lo más claro: cuántos píxeles caen en cada una. */
  barras: number[];
  /** El tanto por ciento de píxeles sin detalle en cada extremo. */
  sombras: number;
  luces: number;
}

export function histograma(rgba: ArrayLike<number>): Histograma {
  const barras = new Array<number>(BARRAS).fill(0);
  for (let i = 0; i + 3 < rgba.length; i += 4) {
    const L = luminancia([rgba[i]!, rgba[i + 1]!, rgba[i + 2]!]);
    // El peso de cada canal suma 1 con el error del coma flotante: sin la holgura, un gris
    // de 60 exacto podría caer en la barra de al lado.
    barras[Math.min(BARRAS - 1, Math.floor((L + 1e-9) / 4))]! += 1;
  }
  const total = barras.reduce((a, b) => a + b, 0);
  const pct = (n: number) => (total === 0 ? 0 : Math.floor((n * 100) / total + 0.5));
  return { barras, sombras: pct(barras[0]!), luces: pct(barras[BARRAS - 1]!) };
}

const entre = (v: number, min: number, max: number) => Math.max(min, Math.min(max, v));
const dosDecimales = (v: number) => {
  const r = Math.floor(v * 100 + 0.5) / 100;
  return Math.abs(r) < 0.05 ? 0 : r;
};

/**
 * La exposición y el contraste que acercan la foto al gris medio sin quemar las luces, o
 * `null` si ya está bien (o es de un solo tono, donde no hay nada que estirar).
 */
export function ajusteAutomatico(
  barras: readonly number[],
): { exposicion: number; contraste: number } | null {
  const total = barras.reduce((a, b) => a + b, 0);
  if (total === 0) return null;
  /** El tono por debajo del cual queda la fracción `q` de la foto. */
  const percentil = (q: number): number => {
    let suma = 0;
    for (let i = 0; i < barras.length; i++) {
      suma += barras[i]!;
      if (suma >= q * total) return (i + 0.5) / BARRAS;
    }
    return 1;
  };
  const bajo = percentil(0.005);
  const medio = percentil(0.5);
  const techo = percentil(0.95);
  const alto = percentil(0.995);
  if (alto - bajo < 2 / BARRAS) return null;
  let e = entre(0.5 * Math.log2(0.46 / medio), -1, 1);
  if (e > 0) e = Math.max(0, Math.min(e, Math.log2(1.05 / techo)));
  const c = entre(0.6 * (0.92 / Math.max((alto - bajo) * 2 ** e, 0.1) - 1), 0, 0.4);
  const exposicion = dosDecimales(e);
  const contraste = dosDecimales(c);
  return exposicion === 0 && contraste === 0 ? null : { exposicion, contraste };
}
