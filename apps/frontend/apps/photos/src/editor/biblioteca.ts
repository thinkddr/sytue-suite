/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los pinceles de cada uno: lo mismo que `apps/nucleo/photos/puntas/clases.go`, donde se cuenta, con
 * los mismos casos (`testdata/biblioteca.json`). Nada de esto cambia lo que recibe: devuelve otra
 * biblioteca.
 */
import { plegar } from '@sytue/i18n';
import { MAX_NOMBRE } from './compuestas.js';
import type { Pincel } from './catalogo-pinceles.js';
import { validaPunta } from './pintura.js';
import { MEZCLAS, type Mezcla } from './receta.js';

/** Las herramientas que trabajan con un pincel de la biblioteca. */
export const CON_PINCEL = ['pintar', 'borrar', 'pincel'] as const;
export type ConPincel = (typeof CON_PINCEL)[number];

export interface PincelConNombre extends Pincel {
  nombre: string;
  /** Cómo se funde lo que pinta; sin ella, normal. */
  mezcla?: Mezcla | undefined;
  /** La herramienta con la que se coge; sin ella, la que esté puesta. */
  con?: ConPincel | undefined;
}
export interface PincelPropio extends PincelConNombre {
  id: string;
}
/** Los que van juntos. `creada` es cuándo se hizo, en milisegundos. */
export interface ClasePropia {
  id: string;
  nombre: string;
  creada: number;
  pinceles: readonly PincelPropio[];
}
export type Biblioteca = readonly ClasePropia[];
/** Una clase guardada en un fichero. */
export interface FicheroDePinceles {
  version: 1;
  nombre?: string;
  pinceles: readonly PincelConNombre[];
}

export const MAX_CLASES = 64;
export const MAX_PINCELES = 500;
const RADIOS = [0.0005, 0.5] as const;

const entre = (v: number, [min, max]: readonly [number, number]) => Math.min(max, Math.max(min, v));

/** Un nombre que se puede enseñar, venga de donde venga. */
export function recortado(s: unknown): string {
  if (typeof s !== 'string') return '';
  const limpio = s.replaceAll(/[\p{Cc}\p{Cs}\ufffd]/gu, ' ').trim();
  return Array.from(limpio).slice(0, MAX_NOMBRE).join('');
}

/** El mismo, sin nada que la app no pueda poner. */
export function saneado<P extends PincelConNombre>(p: P): P {
  const { mezcla, con, ...resto } = p;
  return {
    ...resto,
    nombre: recortado(p.nombre),
    radio: entre(p.radio, RADIOS),
    dureza: entre(p.dureza, [0, 1]),
    ...(mezcla && MEZCLAS.includes(mezcla) ? { mezcla } : {}),
    ...(con && CON_PINCEL.includes(con) ? { con } : {}),
  } as P;
}

const esObjeto = (v: unknown): v is Record<string, unknown> =>
  typeof v === 'object' && v !== null && !Array.isArray(v);

function pincelDe(v: unknown): PincelPropio | null {
  if (!esObjeto(v)) return null;
  const { id, radio = 0, dureza = 0, punta = {} } = v;
  const vale =
    typeof id === 'string' &&
    id !== '' &&
    Number.isFinite(radio) &&
    Number.isFinite(dureza) &&
    esObjeto(punta) &&
    validaPunta(punta, MEZCLAS) === null;
  return vale ? saneado({ ...v, radio, dureza, punta } as unknown as PincelPropio) : null;
}

/**
 * La guardada. Lo que no se entiende se deja fuera, pincel a pincel: uno estropeado no puede
 * llevarse a los demás.
 */
export function leerBiblioteca(v: unknown): Biblioteca {
  const b: ClasePropia[] = [];
  for (const c of Array.isArray(v) ? (v as unknown[]) : []) {
    if (!esObjeto(c) || typeof c.id !== 'string' || !c.id) continue;
    const { id } = c;
    const nombre = recortado(c.nombre);
    if (!nombre || b.length === MAX_CLASES || b.some((x) => x.id === id)) continue;
    const suyos = Array.isArray(c.pinceles) ? (c.pinceles as unknown[]) : [];
    const pinceles = suyos.map(pincelDe).filter((p) => p !== null);
    const creada = Number.isFinite(c.creada) ? (c.creada as number) : 0;
    b.push({ id, nombre, creada, pinceles: pinceles.slice(0, MAX_PINCELES) });
  }
  return b;
}

/** El pincel con ese id y la clase en la que está. */
export function busca(b: Biblioteca, id: string): { pincel: PincelPropio; clase: string } | null {
  for (const c of b) {
    const pincel = c.pinceles.find((p) => p.id === id);
    if (pincel) return { pincel, clase: c.id };
  }
  return null;
}

/** Ese nombre o, si ya hay una clase que se llama así, el mismo con un número. */
export function nombreLibre(b: Biblioteca, nombre: string): string {
  const suyo = recortado(nombre);
  let libre = suyo;
  for (let n = 2; b.some((c) => c.nombre === libre); n += 1) libre = `${suyo} ${n}`;
  return libre;
}

/** La añade, con un nombre que no tenga otra: detrás de `tras` o, si no está ahí, al final. */
export function conClase(b: Biblioteca, clase: ClasePropia, tras?: string): Biblioteca {
  const nombre = nombreLibre(b, clase.nombre);
  if (b.length >= MAX_CLASES || !nombre) return b;
  const i = b.findIndex((c) => c.id === tras);
  return b.toSpliced(i < 0 ? b.length : i + 1, 0, { ...clase, nombre });
}

const conUna = (b: Biblioteca, clase: string, hacer: (c: ClasePropia) => ClasePropia): Biblioteca =>
  b.map((c) => (c.id === clase ? hacer(c) : c));
const conLosDe = (
  b: Biblioteca,
  clase: string | undefined,
  hacer: (p: readonly PincelPropio[]) => readonly PincelPropio[],
): Biblioteca =>
  clase === undefined ? b : conUna(b, clase, (c) => ({ ...c, pinceles: hacer(c.pinceles) }));

/** Le cambia el nombre a una clase. */
export function renombrada(b: Biblioteca, clase: string, nombre: string): Biblioteca {
  const suyo = recortado(nombre);
  if (!suyo) return b;
  return conUna(b, clase, (c) => (c.nombre === suyo ? c : { ...c, nombre: nombreLibre(b, suyo) }));
}

/** La quita, con sus pinceles. */
export const sinClase = (b: Biblioteca, clase: string): Biblioteca =>
  b.filter((c) => c.id !== clase);

/** Las clases por su nombre, o por cuándo se hicieron. */
export const enOrden = (b: Biblioteca, por: 'nombre' | 'fecha'): Biblioteca =>
  b.toSorted((x, y) => {
    if (por === 'fecha') return x.creada - y.creada;
    const [a, c] = [plegar(x.nombre), plegar(y.nombre)];
    return a < c ? -1 : a > c ? 1 : 0;
  });

/** Los pone en una clase: detrás de `tras` o, si no está ahí, al final. */
export const conPinceles = (
  b: Biblioteca,
  clase: string,
  nuevos: readonly PincelPropio[],
  tras?: string,
): Biblioteca =>
  conLosDe(b, clase, (suyos) => {
    const i = suyos.findIndex((p) => p.id === tras);
    const caben = nuevos.slice(0, Math.max(0, MAX_PINCELES - suyos.length));
    return suyos.toSpliced(i < 0 ? suyos.length : i + 1, 0, ...caben);
  });

/**
 * Pone uno nuevo en esa clase, detrás de `tras`; si no es de las suyas, en la primera que tenga, y si
 * no tiene ninguna, en `nueva`, que se estrena con él.
 */
export function conPincel(
  b: Biblioteca,
  p: PincelPropio,
  clase: string,
  nueva: ClasePropia,
  tras?: string,
): Biblioteca {
  const suya = b.find((c) => c.id === clase) ?? b[0];
  return suya ? conPinceles(b, suya.id, [p], tras) : conClase(b, { ...nueva, pinceles: [p] });
}

/** Le cambia algo a un pincel. */
export const cambiado = (b: Biblioteca, id: string, como: Partial<PincelConNombre>): Biblioteca =>
  conLosDe(b, busca(b, id)?.clase, (suyos) =>
    suyos.map((p) => (p.id === id ? saneado({ ...p, ...como }) : p)),
  );

export const sinPincel = (b: Biblioteca, id: string): Biblioteca =>
  conLosDe(b, busca(b, id)?.clase, (suyos) => suyos.filter((p) => p.id !== id));

/** Lo pasa a otra clase, al final; con `copia`, deja el que había y pone otro con ese id. */
export function llevado(b: Biblioteca, id: string, clase: string, copia?: string): Biblioteca {
  const suyo = busca(b, id);
  const destino = b.find((c) => c.id === clase);
  if (!suyo || !destino || destino.pinceles.length >= MAX_PINCELES) return b;
  if (copia === undefined && suyo.clase === clase) return b;
  return copia === undefined
    ? conPinceles(sinPincel(b, id), clase, [suyo.pincel])
    : conPinceles(b, clase, [{ ...suyo.pincel, id: copia }]);
}

/** Lo que se le ha quitado a `antes`, otra vez en su sitio; lo cambiado después, se queda. */
export function devuelta(b: Biblioteca, antes: Biblioteca): Biblioteca {
  let queda = b;
  for (const [i, c] of antes.entries()) {
    if (!queda.some((x) => x.id === c.id)) {
      queda = queda.toSpliced(i, 0, { ...c, nombre: nombreLibre(queda, c.nombre) });
      continue;
    }
    for (const [n, p] of c.pinceles.entries()) {
      if (busca(queda, p.id)) continue;
      queda = conLosDe(queda, c.id, (suyos) => suyos.toSpliced(n, 0, p));
    }
  }
  return queda;
}

/** Los de un fichero, cada uno con su id; al que no trae nombre se le pone el que se diga. */
export const deFichero = (
  f: FicheroDePinceles,
  sinNombre: string,
  id: () => string,
): PincelPropio[] =>
  f.pinceles.map((p, i) => ({ ...p, id: id(), nombre: p.nombre || `${sinNombre} ${i + 1}` }));

/** Una clase para llevársela. */
export const enFichero = ({ nombre, pinceles }: ClasePropia): string =>
  JSON.stringify(
    {
      version: 1,
      nombre,
      pinceles: pinceles.map(({ id: _, ...p }) => p),
    } satisfies FicheroDePinceles,
    null,
    1,
  );

/** Con los que se empieza uno desde cero; el de una imagen, a falta de ponérsela. */
export const NUEVOS = {
  redondo: { radio: 0.03, dureza: 0, punta: {} },
  cuadrado: { radio: 0.03, dureza: 1, punta: { params: { cuadrada: 1 } } },
  imagen: { radio: 0.05, dureza: 1, punta: { params: { separa: 0.25 } } },
} as const satisfies Record<string, Pincel>;
