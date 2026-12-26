/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las consultas SQL de cada persona: las últimas que ejecutó y las que guardó con nombre.
 *
 * Viven en este navegador, por persona y proyecto, y no viajan a ningún servidor. Un `where
 * email = '…'` ya es un dato personal, así que se borran al cerrar sesión, como las búsquedas
 * del portal. Los RESULTADOS no se guardan nunca.
 */
const RAIZ = 'sytue-cloud:sql:';

export const MAX_HISTORIAL = 30;
export const MAX_GUARDADAS = 50;
/** Una consulta más larga que esto es un volcado, no algo que se vuelva a escribir. */
const MAX_LARGO = 10_000;

/** De quién son: la persona de la sesión y el proyecto que tiene abierto. */
export interface Dueno {
  sujeto: string;
  proyecto: string;
}

export interface ConsultaGuardada {
  nombre: string;
  sql: string;
}

type Cajon = 'historial' | 'guardadas';
const claveDe = (cajon: Cajon, de: Dueno): string => `${RAIZ}${de.sujeto}:${de.proyecto}:${cajon}`;

/** Lo guardado, si es una lista. Lo pudo escribir otra versión: quien lee descarta lo ajeno. */
function leer(cajon: Cajon, de: Dueno): unknown[] {
  try {
    const v: unknown = JSON.parse(localStorage.getItem(claveDe(cajon, de)) ?? 'null');
    return Array.isArray(v) ? v : [];
  } catch {
    return [];
  }
}

function guardar(cajon: Cajon, de: Dueno, valor: readonly unknown[]): void {
  try {
    if (valor.length === 0) localStorage.removeItem(claveDe(cajon, de));
    else localStorage.setItem(claveDe(cajon, de), JSON.stringify(valor));
  } catch {
    // Sin almacenamiento, la lista vale lo que dure la página.
  }
}

/**
 * Si la consulta lleva una contraseña o una cadena de conexión. Esas no se guardan: un
 * secreto no puede acabar en el almacenamiento del navegador por haberlo escrito una vez.
 */
export function llevaSecreto(sql: string): boolean {
  return /\bpassword\b|\bidentified\s+by\b|:\/\/[^\s/'"]*:[^\s/'"]*@/i.test(sql);
}

const guardable = (sql: string): boolean =>
  sql !== '' && sql.length <= MAX_LARGO && !llevaSecreto(sql);

export const leerHistorial = (de: Dueno): string[] =>
  leer('historial', de)
    .filter((x): x is string => typeof x === 'string' && x !== '')
    .slice(0, MAX_HISTORIAL);

/** Añade la que se acaba de ejecutar, la primera; repetirla la sube, no la duplica. */
export function anotar(de: Dueno, escrita: string): string[] {
  const sql = escrita.trim();
  const antes = leerHistorial(de);
  if (!guardable(sql)) return antes;
  const lista = [sql, ...antes.filter((x) => x !== sql)].slice(0, MAX_HISTORIAL);
  guardar('historial', de, lista);
  return lista;
}

export function leerGuardadas(de: Dueno): ConsultaGuardada[] {
  return leer('guardadas', de)
    .flatMap((x) => {
      const { nombre, sql } = (x ?? {}) as Partial<Record<keyof ConsultaGuardada, unknown>>;
      return typeof nombre === 'string' && typeof sql === 'string' ? [{ nombre, sql }] : [];
    })
    .slice(0, MAX_GUARDADAS);
}

/**
 * Guarda una consulta con nombre; con uno que ya existe la sustituye. null si no se puede:
 * lleva un secreto, es demasiado larga o ya no caben más.
 */
export function guardarConsulta(de: Dueno, nueva: ConsultaGuardada): ConsultaGuardada[] | null {
  const nombre = nueva.nombre.trim();
  const sql = nueva.sql.trim();
  const resto = leerGuardadas(de).filter((g) => g.nombre !== nombre);
  if (!nombre || !guardable(sql) || resto.length >= MAX_GUARDADAS) return null;
  const lista = [{ nombre, sql }, ...resto];
  guardar('guardadas', de, lista);
  return lista;
}

export function quitarGuardada(de: Dueno, nombre: string): ConsultaGuardada[] {
  const lista = leerGuardadas(de).filter((g) => g.nombre !== nombre);
  guardar('guardadas', de, lista);
  return lista;
}

/** «Vaciar»: el historial y las guardadas de esta persona en este proyecto. */
export function vaciar(de: Dueno): void {
  guardar('historial', de, []);
  guardar('guardadas', de, []);
}

/**
 * Al cerrar sesión se borra lo de todos (`sujeto` null); al entrar, lo de cualquiera que no
 * sea quien entra, por si el otro cerró el navegador sin salir.
 */
export function olvidarConsultas(sujeto: string | null): void {
  try {
    const mias = sujeto === null ? null : `${RAIZ}${sujeto}:`;
    for (const k of Object.keys(localStorage)) {
      if (k.startsWith(RAIZ) && !(mias && k.startsWith(mias))) localStorage.removeItem(k);
    }
  } catch {
    // Nada que borrar sin almacenamiento.
  }
}
