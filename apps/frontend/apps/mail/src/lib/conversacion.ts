/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Decisiones sobre una conversación entera: por qué mensaje se abre, cuáles se pliegan,
 * cómo queda copiada como texto, si es la primera vez que alguien escribe y qué mensajes
 * de un remitente se limpian. Puro: quien llama lee el buzón.
 *
 * Gemelos en `apps/fyne/apps/mail`; los casos, en `testdata/` (`mensajes-intermedios`,
 * `conversacion-como-texto`, `primera-vez` y `limpiar-remitente`).
 */

/** Por dónde se abre un hilo (antiguo a reciente): lo primero sin leer, o lo último. */
export function dondeAbrir(leidos: readonly boolean[]): number {
  const i = leidos.indexOf(false);
  return i >= 0 ? i : Math.max(0, leidos.length - 1);
}

/** Con menos de estos mensajes, el hilo se enseña entero. */
const HILO_LARGO = 6;
const MINIMO_PLEGADO = 3;

/**
 * El primer tramo de tres o más leídos seguidos entre el primer mensaje y los dos últimos,
 * que son los que dicen de qué va y cómo quedó. `[desde, hasta]`, los dos incluidos.
 */
export function intermedios(leidos: readonly boolean[]): [number, number] | null {
  if (leidos.length < HILO_LARGO) return null;
  const fin = leidos.length - 3;
  let desde = 1;
  for (let i = 1; i <= fin + 1; i++) {
    if (i <= fin && leidos[i]) continue;
    if (i - desde >= MINIMO_PLEGADO) return [desde, i - 1];
    desde = i + 1;
  }
  return null;
}

export interface MensajeComoTexto {
  cabeceras: string[];
  texto: string;
}

/** La conversación para pegarla en otro sitio: el asunto y los mensajes, el antiguo primero. */
export function conversacionComoTexto(
  asunto: string,
  mensajes: readonly MensajeComoTexto[],
): string {
  const raya = `\n\n${'-'.repeat(40)}\n\n`;
  const bloques = mensajes.map((m) => `${m.cabeceras.join('\n')}\n\n${m.texto}`.trimEnd());
  return `${asunto}\n\n${bloques.join(raya)}`.trimEnd();
}

/** Cuántos mensajes se piden para saber si alguien ya había escrito. */
export const TOPE_PRIMERA_VEZ = 50;

/**
 * Si nadie con esa dirección había escrito ni recibido nada fuera de este hilo. Con la
 * página llena de este mismo hilo no se puede saber, y en la duda se calla: un aviso de
 * más enseña a no leerlo.
 */
export function esPrimeraVez(
  encontrados: readonly { hilo: string; de: string; para: readonly string[] }[],
  hilo: string,
  direccion: string,
): boolean {
  const quien = direccion.trim().toLowerCase();
  const es = (d: string): boolean => d.trim().toLowerCase() === quien;
  const otros = encontrados.filter((e) => e.hilo !== hilo);
  if (otros.some((e) => es(e.de) || e.para.some(es))) return false;
  return otros.length > 0 || encontrados.length < TOPE_PRIMERA_VEZ;
}

/**
 * Los mensajes de esa dirección exacta que están en Recibidos, del más reciente al más
 * antiguo. Solo los suyos: en un hilo con más gente, lo de los demás se queda.
 */
export function idsDelRemitente(
  mensajes: readonly { id: string; de: string; buzon: string; fecha: string }[],
  direccion: string,
  entrada: string,
  conservar: boolean,
): string[] {
  const quien = direccion.trim().toLowerCase();
  const ids = mensajes
    .filter((m) => m.buzon === entrada && m.de.trim().toLowerCase() === quien)
    .sort((a, b) => Date.parse(b.fecha) - Date.parse(a.fecha))
    .map((m) => m.id);
  return conservar ? ids.slice(1) : ids;
}
