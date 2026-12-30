/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que este navegador recuerda de Docus, por persona: el objetivo de palabras de cada
 * documento y la autocorrección; y de Calcus, cómo mira la hoja. Son de quien escribe, no del documento: dos personas que
 * coeditan no comparten meta ni manías. Y, si se pide, el remite de los sobres. Fyne guarda lo mismo en su almacén por persona.
 */
import { AUTOCORRECCION, normalizarAutocorreccion, type Autocorreccion } from './autocorreccion';

let persona = 'anon';

/** Quién escribe (EditorApp lo fija con la sesión). */
export function fijarPersona(userId: string): void {
  persona = userId || 'anon';
  autocorreccion = null;
}

const clave = (que: string): string => `sytue.docs.${persona}.${que}`;

export function leer(que: string): unknown {
  try {
    return JSON.parse(localStorage.getItem(clave(que)) ?? 'null');
  } catch {
    return null;
  }
}

export function guardar(que: string, valor: unknown): void {
  try {
    if (valor === null) localStorage.removeItem(clave(que));
    else localStorage.setItem(clave(que), JSON.stringify(valor));
  } catch {
    // Sin almacenamiento vale para esta sesión.
  }
}

/* ---------- Objetivo de palabras ---------- */

export const OBJETIVO_MAXIMO = 1_000_000;
/** Los documentos con objetivo que se recuerdan: los últimos, para que no crezca sin fin. */
const TOPE_DE_OBJETIVOS = 50;

const objetivos = (): [string, number][] => {
  const v = leer('objetivos');
  return Array.isArray(v)
    ? v.filter(
        (p): p is [string, number] =>
          Array.isArray(p) && typeof p[0] === 'string' && Number.isInteger(p[1]) && p[1] > 0,
      )
    : [];
};

/** El objetivo de un documento; 0 si no tiene. */
export const leerObjetivo = (documento: string): number =>
  objetivos().find(([d]) => d === documento)?.[1] ?? 0;

/** Fija el objetivo; 0 lo quita. */
export function fijarObjetivo(documento: string, palabras: number): void {
  const n = Math.min(OBJETIVO_MAXIMO, Math.max(0, Math.floor(palabras) || 0));
  const resto = objetivos().filter(([d]) => d !== documento);
  const lista = n > 0 ? [[documento, n] as [string, number], ...resto] : resto;
  guardar('objetivos', lista.length ? lista.slice(0, TOPE_DE_OBJETIVOS) : null);
}

/* ---------- Autocorrección ---------- */

let autocorreccion: Autocorreccion | null = null;

/** La preferencia, en memoria tras la primera lectura: se consulta en cada tecla. */
export function leerAutocorreccion(): Autocorreccion {
  autocorreccion ??= normalizarAutocorreccion(leer('autocorreccion') ?? AUTOCORRECCION);
  return autocorreccion;
}

export function guardarAutocorreccion(v: Autocorreccion): void {
  autocorreccion = v;
  guardar('autocorreccion', v);
}

/* ---------- El remite de los sobres ---------- */

/** El remite con el que empieza un sobre; '' si no se ha pedido que se recuerde. */
export function leerRemite(): string {
  const v = leer('remite');
  return typeof v === 'string' ? v : '';
}

/** '' lo olvida. */
export const guardarRemite = (v: string): void => guardar('remite', v.trim() ? v : null);

/* ---------- Los últimos colores de fuera de la paleta ---------- */

const TOPE_DE_COLORES = 6; // una fila

export function leerColores(): string[] {
  const v = leer('colores');
  return Array.isArray(v)
    ? v
        .filter((c): c is string => typeof c === 'string' && /^#[0-9A-F]{6}$/.test(c))
        .slice(0, TOPE_DE_COLORES)
    : [];
}

/** El último, delante. */
export const recordarColor = (hex: string): void =>
  guardar('colores', [hex, ...leerColores().filter((c) => c !== hex)].slice(0, TOPE_DE_COLORES));

/* ---------- Cómo mira la hoja ---------- */

/** Ver las fórmulas en lugar de sus resultados, resaltar la fila y la columna activas, y ver dónde
 *  corta cada página al imprimir. */
export interface VistaHoja {
  formulas: boolean;
  cruz: boolean;
  saltos: boolean;
}

export function leerVistaHoja(): VistaHoja {
  const v = leer('vistaHoja') as Partial<VistaHoja> | null;
  return { formulas: v?.formulas === true, cruz: v?.cruz === true, saltos: v?.saltos === true };
}

export const guardarVistaHoja = (v: VistaHoja): void =>
  guardar('vistaHoja', v.formulas || v.cruz || v.saltos ? v : null);
