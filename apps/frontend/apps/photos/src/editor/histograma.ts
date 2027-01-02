/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cuánto hay de cada tono en la foto (el histograma) y qué exposición y contraste le irían bien.
 * Todo se calcula aquí, con los píxeles de la vista previa: no sale nada a ningún sitio,
 * así que vale también para una foto cifrada y sin conexión.
 *
 * Go hace la MISMA cuenta en `apps/nucleo/photos/visores/contar.go` y Fyne el ajuste en
 * `apps/fyne/apps/photos/histograma.go`, con los mismos casos en los `testdata` de los dos.
 */
import { luminancia } from './color.js';
import type { Cobertura } from './nucleo.js';
import type { Plano } from './plano.js';

/** Los canales, en el orden en que se cuentan: el rojo, el verde, el azul y la luz. */
export const LUZ = 3;
type Canales = readonly [number[], number[], number[], number[]];

/** Cuántos píxeles hay de cada tono en cada canal. */
export interface Cuenta {
  canales: Canales;
  pixeles: number;
}

/** Cuenta los de una foto, o los de lo que coja `coge`. Los que no se ven no cuentan. */
export function contar({ width: w, height: h, data }: Plano, coge?: Cobertura | null): Cuenta {
  const canales = [0, 1, 2, LUZ].map(() => new Array<number>(256).fill(0)) as unknown as Canales;
  let pixeles = 0;
  for (let y = 0; y < h; y += 1) {
    const suya = coge && Math.floor((y * coge.height) / h) * coge.width;
    for (let x = 0; x < w; x += 1) {
      const i = 4 * (y * w + x);
      if (data[i + 3] === 0) continue;
      if (coge && coge.data[suya! + Math.floor((x * coge.width) / w)]! < 128) continue;
      const [r, g, b] = [data[i]!, data[i + 1]!, data[i + 2]!];
      canales[0][r]! += 1;
      canales[1][g]! += 1;
      canales[2][b]! += 1;
      // El peso de cada canal suma 1 con el error del coma flotante: sin la holgura, un gris
      // de 60 exacto podría ser de 59.
      canales[LUZ][Math.min(255, Math.floor(luminancia([r, g, b]) + 1e-9))]! += 1;
      pixeles += 1;
    }
  }
  return { canales, pixeles };
}

export interface Medidas {
  media: number;
  desviacion: number;
  mediana: number;
  minimo: number;
  maximo: number;
}

/** Lo de un canal; de nada, ceros. */
export function medir({ canales, pixeles }: Cuenta, canal: number): Medidas {
  const tonos = canales[canal]!;
  if (pixeles === 0) return { media: 0, desviacion: 0, mediana: 0, minimo: 0, maximo: 0 };
  const sumar = (de: (v: number) => number) => tonos.reduce((s, n, v) => s + n * de(v), 0);
  const media = sumar((v) => v) / pixeles;
  let mediana = 0;
  for (let van = tonos[0]!; 2 * van < pixeles; van += tonos[mediana]!) mediana += 1;
  return {
    media,
    desviacion: Math.sqrt(Math.max(0, sumar((v) => v * v) / pixeles - media * media)),
    mediana,
    minimo: tonos.findIndex((n) => n > 0),
    maximo: tonos.findLastIndex((n) => n > 0),
  };
}

/** El tanto por ciento de los píxeles que llegan, como mucho, a ese tono. */
export const hastaElTono = ({ canales, pixeles }: Cuenta, canal: number, tono: number): number =>
  pixeles === 0
    ? 0
    : (100 * canales[canal]!.slice(0, tono + 1).reduce((a, b) => a + b, 0)) / pixeles;

export const BARRAS = 64;

/** Los tonos de cuatro en cuatro: así una foto pequeña no sale a dientes. */
export const enBarras = (tonos: readonly number[]): number[] =>
  Array.from({ length: BARRAS }, (_, i) =>
    tonos.slice(4 * i, 4 * i + 4).reduce((a, b) => a + b, 0),
  );

export interface Histograma {
  /** 64 barras, de lo más oscuro a lo más claro: cuántos píxeles caen en cada una. */
  barras: number[];
  /** El tanto por ciento de píxeles sin detalle en cada extremo. */
  sombras: number;
  luces: number;
}

/** El de la luz. */
export function histograma({ canales, pixeles }: Cuenta): Histograma {
  const barras = enBarras(canales[LUZ]);
  const pct = (n: number) => (pixeles === 0 ? 0 : Math.floor((n * 100) / pixeles + 0.5));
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
