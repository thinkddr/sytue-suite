/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que este dispositivo recuerda de Bases, por persona: la última tabla y vista de cada
 * base, las bases favoritas y su orden, el ancho y el cálculo de cada columna, el color de
 * las filas y lo plegado. Es de quien mira y de este navegador: lo que comparte todo el
 * mundo (columnas de una vista, filtros, agrupación) va en la vista, y el servicio
 * descarta las claves de `ConfigVista` que no conoce.
 *
 * Fyne guarda lo mismo, con la misma forma, en su almacén por persona
 * (`apps/fyne/apps/bases/recuerdos.go`), y las dos leen los casos de
 * `testdata/mejoras.json`. Sin almacenamiento, vale para esta sesión.
 */
import type { Calculo } from './resumen.js';
import { CALCULOS, CLAVE_PIE } from './resumen.js';

/** El orden de «Mis bases»: lo último cambiado primero (como llega) o por nombre. */
export type OrdenBases = 'fecha' | 'nombre';

export interface RecuerdosGenerales {
  favoritas: string[];
  orden: OrdenBases;
  /** Si el pie con los totales está a la vista. */
  pie: boolean;
}

export interface RecuerdosBase {
  /** La última tabla abierta. */
  tabla: string;
  /** La última vista de cada tabla; sin ella, todos los registros. */
  vistas: Record<string, string>;
}

export interface RecuerdosTabla {
  /** Ancho en px de las columnas que alguien ha ajustado, por campo. */
  anchos: Record<string, number>;
  /** Lo que se calcula al pie de cada columna, por campo. */
  pie: Record<string, Calculo>;
  /** El campo de selección que da color a las filas; vacío, ninguno. */
  color: string;
  /** El campo numérico que suma cada columna del tablero, por vista. */
  suma: Record<string, string>;
  /** Los valores plegados (columnas del tablero, grupos de la rejilla), por vista. */
  plegadas: Record<string, string[]>;
}

/** Los topes del ancho de una columna: que se lea algo y que quepa otra al lado. */
export const ANCHO_MIN = 80;
export const ANCHO_MAX = 640;

export const acotarAncho = (px: number): number =>
  Math.round(Math.min(ANCHO_MAX, Math.max(ANCHO_MIN, px)));

const texto = (x: unknown): string => (typeof x === 'string' ? x : '');
const textos = (x: unknown): string[] =>
  Array.isArray(x) ? x.filter((y): y is string => typeof y === 'string') : [];

/** Un mapa guardado, sin las entradas que `leer` no reconoce (`undefined`). */
function mapa<V>(x: unknown, leer: (v: unknown) => V | undefined): Record<string, V> {
  const out: Record<string, V> = {};
  if (!x || typeof x !== 'object' || Array.isArray(x)) return out;
  for (const [k, v] of Object.entries(x)) {
    const leido = leer(v);
    if (leido !== undefined) out[k] = leido;
  }
  return out;
}

function objeto(crudo: string | null): Record<string, unknown> {
  try {
    const x: unknown = JSON.parse(crudo ?? '{}');
    return x && typeof x === 'object' && !Array.isArray(x) ? (x as Record<string, unknown>) : {};
  } catch {
    return {};
  }
}

export function generalesDe(crudo: string | null): RecuerdosGenerales {
  const x = objeto(crudo);
  return {
    favoritas: textos(x.favoritas),
    orden: x.orden === 'nombre' ? 'nombre' : 'fecha',
    pie: x.pie === true,
  };
}

export function baseDe(crudo: string | null): RecuerdosBase {
  const x = objeto(crudo);
  return { tabla: texto(x.tabla), vistas: mapa(x.vistas, (v) => texto(v) || undefined) };
}

export function tablaDe(crudo: string | null): RecuerdosTabla {
  const x = objeto(crudo);
  return {
    anchos: mapa(x.anchos, (v) => (typeof v === 'number' && v > 0 ? acotarAncho(v) : undefined)),
    pie: mapa(x.pie, (v) => CALCULOS.find((c) => c === v)),
    color: texto(x.color),
    suma: mapa(x.suma, (v) => texto(v) || undefined),
    plegadas: mapa(x.plegadas, (v) => {
      const l = textos(v);
      return l.length > 0 ? l : undefined;
    }),
  };
}

const clave = (sub: string, resto: string): string => `sytue.bases.${sub}.${resto}`;

function leer(k: string): string | null {
  try {
    return localStorage.getItem(k);
  } catch {
    return null;
  }
}

function poner(k: string, x: object): void {
  try {
    localStorage.setItem(k, JSON.stringify(x));
  } catch {
    // Sin almacenamiento (ventana privada) vale para esta sesión.
  }
}

export function leerGenerales(sub: string): RecuerdosGenerales {
  const crudo = leer(clave(sub, 'general'));
  // El pie se guardaba antes en una clave suya, sin la persona: quien lo tenía encendido
  // lo sigue viendo.
  if (crudo === null) return { ...generalesDe(null), pie: leer(CLAVE_PIE) === '1' };
  return generalesDe(crudo);
}
export const guardarGenerales = (sub: string, x: RecuerdosGenerales): void =>
  poner(clave(sub, 'general'), x);

export const leerBase = (sub: string, id: string): RecuerdosBase =>
  baseDe(leer(clave(sub, `base.${id}`)));
export const guardarBase = (sub: string, id: string, x: RecuerdosBase): void =>
  poner(clave(sub, `base.${id}`), x);

export const leerTabla = (sub: string, id: string): RecuerdosTabla =>
  tablaDe(leer(clave(sub, `tabla.${id}`)));
export const guardarTabla = (sub: string, id: string, x: RecuerdosTabla): void =>
  poner(clave(sub, `tabla.${id}`), x);

/** Pone `valor` en `lista` si no estaba y lo quita si estaba. */
export const alternarEn = (lista: readonly string[], valor: string): string[] =>
  lista.includes(valor) ? lista.filter((x) => x !== valor) : [...lista, valor];

/** `mapa` con `k` a `v`, o sin `k` si `v` es `undefined`: así no se acumulan vacíos. */
export function conEntrada<V>(
  mapa: Readonly<Record<string, V>>,
  k: string,
  v: V | undefined,
): Record<string, V> {
  const out = { ...mapa };
  if (v === undefined) delete out[k];
  else out[k] = v;
  return out;
}
