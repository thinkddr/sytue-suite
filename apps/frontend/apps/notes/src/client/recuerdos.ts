/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que este navegador recuerda de Notepads, por persona: lo último abierto (los
 * «Recientes» de «Ir a»), dónde están sus plantillas y qué cuadernos mira como tablero. Son
 * de quien mira y de este aparato; Fyne guarda lo mismo, con la misma forma, en su almacén
 * por persona (recuerdos.go).
 *
 * Solo lugares y títulos, y NUNCA de una nota cifrada: su título es parte de lo que la
 * clave protege, y esto se guarda en claro. De un cuaderno cifrado se recuerda el cuaderno.
 */

/** Lo último abierto: una nota, o un cuaderno (sin `nota`). */
export interface Reciente {
  cuaderno: string;
  nota?: string;
  titulo: string;
}

/** Cuántos se guardan, y cuántos se enseñan sin escribir nada. */
export const TOPE_RECIENTES = 20;
export const RECIENTES_EN_IR_A = 8;

function leer<X>(clave: string, vacio: X, vale: (v: unknown) => v is X): X {
  try {
    const v: unknown = JSON.parse(localStorage.getItem(clave) ?? 'null');
    return vale(v) ? v : vacio;
  } catch {
    return vacio;
  }
}

function guardar(clave: string, valor: unknown): void {
  try {
    localStorage.setItem(clave, JSON.stringify(valor));
  } catch {
    // Sin almacenamiento vale para esta sesión.
  }
}

const esLista = (v: unknown): v is Reciente[] =>
  Array.isArray(v) &&
  v.every(
    (x: Partial<Reciente> | null) =>
      !!x &&
      typeof x.cuaderno === 'string' &&
      typeof x.titulo === 'string' &&
      (x.nota === undefined || typeof x.nota === 'string'),
  );
const esMapa = (v: unknown): v is Record<string, string> =>
  !!v &&
  typeof v === 'object' &&
  !Array.isArray(v) &&
  Object.values(v).every((x) => typeof x === 'string');

const clave = (userId: string, que: 'recientes' | 'plantillas' | 'tableros') =>
  `sytue.notes.${userId}.${que}`;

const mismo = (a: Reciente, b: Reciente) => a.cuaderno === b.cuaderno && a.nota === b.nota;

export const leerRecientes = (userId: string) => leer(clave(userId, 'recientes'), [], esLista);

/** `lista` con `r` el primero, sin repetirlo y sin pasar del tope. */
export function conReciente(lista: readonly Reciente[], r: Reciente): Reciente[] {
  return [r, ...lista.filter((x) => !mismo(x, r))].slice(0, TOPE_RECIENTES);
}

export function anotarReciente(userId: string, r: Reciente): Reciente[] {
  const lista = conReciente(leerRecientes(userId), r);
  guardar(clave(userId, 'recientes'), lista);
  return lista;
}

export const leerPlantillas = (userId: string) => leer(clave(userId, 'plantillas'), [], esLista);

/**
 * Las plantillas propias que se conocen, puestas al día con las del cuaderno que se acaba de
 * leer: las suyas son las que tenga marcadas AHORA, y las de los demás se quedan.
 */
export function plantillasAlDia(
  sabidas: readonly Reciente[],
  cuaderno: string,
  suyas: readonly Reciente[],
): Reciente[] {
  return [...sabidas.filter((p) => p.cuaderno !== cuaderno), ...suyas];
}

export const guardarPlantillas = (userId: string, lista: readonly Reciente[]): void =>
  guardar(clave(userId, 'plantillas'), lista);

/** Qué etiqueta reparte en columnas cada cuaderno que se mira como tablero. */
export const leerTableros = (userId: string) =>
  leer<Record<string, string>>(clave(userId, 'tableros'), {}, esMapa);

export function anotarTablero(
  userId: string,
  cuaderno: string,
  etiqueta: string | null,
): Record<string, string> {
  const { [cuaderno]: _previa, ...resto } = leerTableros(userId);
  const mapa = etiqueta ? { ...resto, [cuaderno]: etiqueta } : resto;
  guardar(clave(userId, 'tableros'), mapa);
  return mapa;
}
