/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se guarda con la foto y no es cómo se ve: las capturas, que son ediciones enteras a
 * las que se quiere poder volver, y, si se pide, todo lo que se fue haciendo. No cuenta para la
 * huella. Son los tipos y los topes de `apps/nucleo/photos/model/archivo.go`.
 */
import type { Paso, Receta } from './receta.js';
import { MAX_NOMBRE } from './compuestas.js';

export interface Captura {
  /** Sin nombre se la llama por la fecha. */
  nombre?: string;
  /** Cuándo se hizo, en milisegundos, que es también lo que distingue a una de otra. */
  cuando: number;
  pasos: Paso[];
}

/** Cada paso distinto está una vez en `pasos`, y los momentos los nombran por su sitio. */
export interface Historia {
  pasos?: Paso[];
  /** Lo de la receta que no son pasos: estados, selecciones guardadas y ayudas. */
  restos?: Receta[];
  momentos: MomentoGuardado[];
  /** En cuál se estaba al guardar. */
  ahora?: number;
}

/** El primero es el principio; de los demás, `antes` es el que se cambió, y va delante. */
export interface MomentoGuardado {
  antes?: number;
  /** El que se rehace desde él; sin poner, ninguno. */
  sigue?: number;
  pasos?: number[];
  resto?: number;
  cuando?: number;
  /** El nombre de la captura que se restauró, si fue eso lo que se hizo. */
  captura?: string;
}

export const MAX_CAPTURAS = 16;
export const MAX_MOMENTOS = 500;
/** Los pasos distintos que caben en una historia. */
export const MAX_PASOS_DE_HISTORIA = 4096;
/** El último instante que sabe decir un navegador. */
const MAX_CUANDO = 8_640_000_000_000_000;

const instante = (v = 0): boolean => Number.isInteger(v) && v >= 0 && v <= MAX_CUANDO;
const nombrable = (s = ''): boolean =>
  // oxlint-disable-next-line no-control-regex -- es justo lo que se busca
  Array.from(s).length <= MAX_NOMBRE && !/[\u0000-\u001f]/.test(s);

/** Lo que tenga de malo el archivo de una receta, o `null`. */
export function validaArchivo(
  { version, capturas = [], historia }: Receta,
  receta: (r: Receta) => string | null,
  paso: (p: Paso) => string | null,
): string | null {
  if (capturas.length > MAX_CAPTURAS) return `${capturas.length} capturas`;
  for (const c of capturas) {
    if (!instante(c.cuando) || !nombrable(c.nombre))
      return 'una captura con un nombre o una fecha que no valen';
    const mal = receta({ version, pasos: c.pasos });
    if (mal) return mal;
  }
  if (!historia) return null;
  const { momentos, pasos = [], restos = [], ahora = 0 } = historia;
  const n = momentos.length;
  const cabe =
    n > 0 && n <= MAX_MOMENTOS && restos.length <= n && pasos.length <= MAX_PASOS_DE_HISTORIA;
  if (!cabe || ahora < 0 || ahora >= n)
    return 'un historial que no cabe o que no está en ningún momento';
  for (const p of pasos) {
    const mal = paso(p);
    if (mal) return mal;
  }
  for (const r of restos) {
    const mal =
      r.pasos.length > 0 || r.capturas?.length || r.historia
        ? 'los pasos de un historial van aparte'
        : receta(r);
    if (mal) return mal;
  }
  const mal = momentos.findIndex((m, i) => !valeMomento(historia, m, i));
  return mal < 0 ? null : `el momento ${mal} no encaja con los demás`;
}

function valeMomento(
  { momentos, pasos = [], restos = [] }: Historia,
  m: MomentoGuardado,
  i: number,
) {
  const { antes = 0, sigue = 0, resto = 0, pasos: suyos = [] } = m;
  return (
    antes >= 0 &&
    (i === 0 ? antes === 0 : antes < i) &&
    (sigue === 0 ||
      (sigue > i && (momentos[sigue]?.antes ?? 0) === i && sigue < momentos.length)) &&
    (resto === 0 || (resto > 0 && resto < restos.length)) &&
    suyos.length <= 256 &&
    suyos.every((k) => k >= 0 && k < pasos.length) &&
    instante(m.cuando) &&
    nombrable(m.captura)
  );
}

/** La receta del momento `i`. */
export function recetaDeMomento(
  { momentos, pasos = [], restos = [] }: Historia,
  i: number,
): Receta {
  const { pasos: suyos = [], resto = 0 } = momentos[i]!;
  return { version: 1, ...restos[resto], pasos: suyos.map((k) => pasos[k]!) };
}
