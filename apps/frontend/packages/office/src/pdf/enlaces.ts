/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Poner, cambiar y quitar enlaces. Se pregunta una sola cosa, adónde lleva: un número o cómo se
 * llama una página («iii») es esa página, con # delante es un destino con nombre, y lo demás, una
 * dirección, que comprueba y completa el motor («www.…», un correo).
 */
import type { DestinoConNombre, Enlace } from './api';
import { paginaQueSeLlama, rotuloConNumero } from './rotulos';

export interface DestinoDeEnlace {
  url?: string;
  /** Página, desde 0. */
  destino: number;
  /** El `id` de un destino con nombre, que manda sobre la página. */
  nombrado?: string;
}

export function destinoEscrito(
  texto: string,
  rotulos: readonly string[] | null,
  conNombre: readonly DestinoConNombre[] = [],
): DestinoDeEnlace {
  const s = texto.trim();
  const suya = paginaQueSeLlama(s, rotulos);
  if (suya !== null) return { destino: suya - 1 };
  // «iii (3)» y «(3)». Una dirección también puede acabar así: el nombre tiene que ser el suyo.
  const [, nombre, orden] = /^(.*)\((\d{1,6})\)$/.exec(s) ?? [];
  if (orden && (nombre!.trim() === '' || rotuloConNumero(rotulos, Number(orden)) === s))
    return { destino: Number(orden) - 1 };
  const suyo = conNombre.find((d) => `#${d.nombre}` === s);
  if (suyo) return { destino: suyo.pagina, nombrado: suyo.id };
  // Un número que no es de ninguna página lo dice el motor, como una dirección que no vale.
  return /^\d{1,6}$/.test(s) ? { destino: Number(s) - 1 } : { url: s, destino: -1 };
}

/** Como se escribe el destino de un enlace que ya está: lo que se edita y lo que se lee. */
export function comoSeEscribe(
  e: Pick<Enlace, 'url' | 'destino' | 'nombrado'>,
  rotulos: readonly string[] | null,
  conNombre: readonly DestinoConNombre[] = [],
): string {
  const suyo = e.nombrado && conNombre.find((d) => d.id === e.nombrado);
  if (suyo) return `#${suyo.nombre}`;
  return e.url ? e.url.replace(/^mailto:/i, '') : rotuloConNumero(rotulos, e.destino + 1);
}
