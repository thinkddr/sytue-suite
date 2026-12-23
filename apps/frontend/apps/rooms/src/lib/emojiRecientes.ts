/* SPDX-License-Identifier: Apache-2.0 */
/**
 * Los emoji usados hace poco, de este navegador y de quien ha entrado: la primera fila del
 * selector y los de la barra rápida de un mensaje.
 *
 * Gemelo en Fyne: `AnadirReciente` y `Rapidas` (recientes.go), con los mismos casos
 * (testdata/compartido.json).
 */
import { leerLocal, ponerLocal } from './local.js';

/** Dos filas del selector. */
export const TOPE_RECIENTES = 16;
/** Los de la barra de un mensaje mientras no hay cuatro usados. */
export const RAPIDAS = ['👍', '❤️', '😄', '🎉'] as const;

export const CLAVE_RECIENTES = 'emoji-recientes';
export const SIN_RECIENTES: string[] = [];

/** Lo pone el primero, sin repetirlo. Los de la organización (`:nombre:`) no entran: son
 *  una imagen que puede dejar de existir. */
export function anadirReciente(lista: readonly string[], emoji: string): string[] {
  if (!emoji || emoji.startsWith(':')) return [...lista];
  return [emoji, ...lista.filter((e) => e !== emoji)].slice(0, TOPE_RECIENTES);
}

/** Los cuatro de la barra: los últimos usados y, si faltan, los de siempre. */
export function rapidas(recientes: readonly string[]): string[] {
  return [...new Set([...recientes, ...RAPIDAS])].slice(0, RAPIDAS.length);
}

export function leerRecientes(): string[] {
  return leerLocal(CLAVE_RECIENTES, SIN_RECIENTES);
}

/** Apunta un emoji usado. */
export function anotarEmoji(emoji: string): void {
  ponerLocal(CLAVE_RECIENTES, anadirReciente(leerRecientes(), emoji));
}
