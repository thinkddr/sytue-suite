/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que este navegador recuerda de la libreta, por persona: las últimas fichas abiertas
 * y los grupos de duplicados que alguien ya miró y no lo son. Son de quien mira, como el
 * orden de la lista (`orden.ts`); Fyne guarda lo mismo en su almacén por persona.
 */
import type { Contact } from '@sytue/api-clients';

/** Cuántas fichas se recuerdan: las que caben en el menú sin desplazarlo. */
export const TOPE_VISTOS = 8;

function leer(clave: string): string[] {
  try {
    const v: unknown = JSON.parse(localStorage.getItem(clave) ?? '[]');
    return Array.isArray(v) ? v.filter((x): x is string => typeof x === 'string') : [];
  } catch {
    return [];
  }
}

function guardar(clave: string, valores: readonly string[]): void {
  try {
    if (valores.length) localStorage.setItem(clave, JSON.stringify(valores));
    else localStorage.removeItem(clave);
  } catch {
    // Sin almacenamiento vale para esta sesión.
  }
}

const claveVistos = (userId: string): string => `sytue.contacts.${userId}.vistos`;
const claveDistintos = (userId: string): string => `sytue.contacts.${userId}.distintos`;

export const leerVistos = (userId: string): string[] => leer(claveVistos(userId));

/** Pone `uid` el primero, sin repetirlo, y devuelve la lista que queda guardada. */
export function anotarVisto(userId: string, vistos: readonly string[], uid: string): string[] {
  const lista = [uid, ...vistos.filter((v) => v !== uid)].slice(0, TOPE_VISTOS);
  guardar(claveVistos(userId), lista);
  return lista;
}

/**
 * La clave de un grupo de duplicados: sus UID en orden. Si entra una ficha nueva en el
 * grupo la clave cambia y se vuelve a preguntar, que es lo que se quiere.
 */
export const claveDeGrupo = (grupo: readonly Contact[]): string =>
  grupo
    .map((c) => c.uid)
    .sort()
    .join('|');

export const leerDistintos = (userId: string): string[] => leer(claveDistintos(userId));

export function anotarDistintos(
  userId: string,
  distintos: readonly string[],
  grupo: readonly Contact[],
): string[] {
  const lista = [...new Set([...distintos, claveDeGrupo(grupo)])];
  guardar(claveDistintos(userId), lista);
  return lista;
}
