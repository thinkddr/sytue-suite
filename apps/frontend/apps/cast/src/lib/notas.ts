/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Notas privadas de un vídeo, cada una con su minuto. No salen de este dispositivo ni
 * las ve nadie más, tampoco quien subió el vídeo; por eso existe exportarlas a un .txt.
 * La pareja nativa es `apps/fyne/apps/cast/notas.go`, con los mismos casos
 * (`testdata/notas.json`).
 */
import { almacenPorDefecto, guardarEn, leerDe } from './almacen.js';
import { duracion } from './formato.js';

export interface Nota {
  id: string;
  /** El segundo del vídeo. */
  s: number;
  texto: string;
}

export const MAX_NOTAS = 200;
export const MAX_NOTA = 1000;

function esNota(n: unknown): n is Nota {
  if (!n || typeof n !== 'object') return false;
  const { id, s, texto } = n as Record<string, unknown>;
  return (
    typeof id === 'string' &&
    id !== '' &&
    typeof s === 'number' &&
    Number.isFinite(s) &&
    s >= 0 &&
    typeof texto === 'string' &&
    texto.trim() !== ''
  );
}

/** Las notas que valen, por su minuto y, en el mismo, en el orden en que se escribieron. */
export function validarNotas(crudo: unknown): Nota[] {
  if (!Array.isArray(crudo)) return [];
  return crudo
    .filter(esNota)
    .map(({ id, s, texto }) => ({ id, s: Math.floor(s), texto }))
    .sort((a, b) => a.s - b.s);
}

/** La lista con esa nota nueva o cambiada (mismo id). Vacía, la quita. */
export function ponerNota(notas: readonly Nota[], n: Nota): Nota[] {
  const texto = n.texto.trim().slice(0, MAX_NOTA);
  const resto = notas.filter((x) => x.id !== n.id);
  return texto ? validarNotas([...resto, { ...n, texto }]) : resto;
}

/** Las notas como texto: el título, y una línea «1:23 …» por nota. */
export function aTexto(titulo: string, notas: readonly Nota[]): string {
  const lineas = notas.map((n) => `${duracion(n.s * 1000)} ${n.texto.replace(/\n/g, '\n    ')}`);
  return `${titulo}\n\n${lineas.join('\n')}\n`;
}

/** Las de cada vídeo de esa persona, por id. */
function todas(persona: string | null | undefined, almacen = almacenPorDefecto()) {
  const datos = leerDe('notas', persona, almacen);
  return datos && typeof datos === 'object' && !Array.isArray(datos)
    ? (datos as Record<string, unknown>)
    : {};
}

export const leerNotas = (
  persona: string | null | undefined,
  video: string,
  almacen = almacenPorDefecto(),
): Nota[] => validarNotas(todas(persona, almacen)[video]);

/** Dice si pudo: una nota sí es un dato, y quien la escribió tiene que saberlo. */
export function guardarNotas(
  persona: string | null | undefined,
  video: string,
  notas: readonly Nota[],
  almacen = almacenPorDefecto(),
): boolean {
  const { [video]: _antes, ...otras } = todas(persona, almacen);
  return guardarEn('notas', persona, notas.length ? { ...otras, [video]: notas } : otras, almacen);
}
