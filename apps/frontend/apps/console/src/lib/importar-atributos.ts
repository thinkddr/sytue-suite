/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Departamento, puesto y ubicación desde un CSV: qué columnas se reconocen y qué
 * cambiaría en cada persona. No escribe nada: eso lo hace la pantalla tras enseñarlo.
 */
import { leerCsv } from '@sytue/config/csv';
import { plegar } from '@sytue/i18n';
import type { DirectoryUser } from './types.js';

export type Atributo = 'department' | 'title' | 'location';

export const ATRIBUTOS: readonly Atributo[] = ['department', 'title', 'location'];

/** Cada persona es una petición: más de esto, en varios ficheros. */
export const MAX_IMPORTADAS = 500;

/** Bytes que guarda Sytue ID de cada atributo; lo que pasa de ahí lo corta sin avisar. */
export const MAX_ATRIBUTO = 256;

export interface FilaAtributos {
  email: string;
  /** Solo lo que trae valor: una celda vacía no borra lo que hubiera. */
  valores: Partial<Record<Atributo, string>>;
}

export type LecturaAtributos =
  | { ok: true; filas: FilaAtributos[]; sinCorreo: number; repetidas: number }
  | { ok: false; fallo: 'ilegible' | 'sin_correo' | 'sin_atributos' | 'vacio' | 'demasiadas' };

/**
 * Lee el fichero. Los nombres de columna son los de la exportación del directorio
 * (`email`, `department`…) o los del idioma de la pantalla, que llegan en `nombres`.
 */
export function leerAtributos(
  texto: string,
  nombres: Record<'email' | Atributo, string>,
): LecturaAtributos {
  const csv = leerCsv(texto);
  if (!csv) return { ok: false, fallo: 'ilegible' };
  const columna = (clave: 'email' | Atributo): number =>
    csv.cabecera.findIndex((c) => [clave, plegar(nombres[clave])].includes(plegar(c)));
  const iCorreo = columna('email');
  if (iCorreo < 0) return { ok: false, fallo: 'sin_correo' };
  const columnas = ATRIBUTOS.map((a) => [a, columna(a)] as const).filter(([, i]) => i >= 0);
  if (columnas.length === 0) return { ok: false, fallo: 'sin_atributos' };

  const porCorreo = new Map<string, FilaAtributos>();
  let sinCorreo = 0;
  let repetidas = 0;
  for (const fila of csv.filas) {
    const email = celda(fila[iCorreo]);
    if (!email.includes('@')) {
      sinCorreo++;
      continue;
    }
    const valores: FilaAtributos['valores'] = {};
    for (const [a, i] of columnas) {
      const v = celda(fila[i]);
      if (v) valores[a] = v;
    }
    // La última fila de un correo repetido manda, como en cualquier hoja que se rellena.
    if (porCorreo.has(email.toLowerCase())) repetidas++;
    porCorreo.set(email.toLowerCase(), { email, valores });
  }
  const filas = [...porCorreo.values()];
  if (filas.length === 0) return { ok: false, fallo: 'vacio' };
  if (filas.length > MAX_IMPORTADAS) return { ok: false, fallo: 'demasiadas' };
  return { ok: true, filas, sinCorreo, repetidas };
}

/** Sin el apóstrofo con el que nuestras exportaciones neutralizan las fórmulas. */
const celda = (v: string | undefined): string => (v ?? '').trim().replace(/^'(?=[=+\-@])/, '');

export interface CambioDeAtributos {
  persona: DirectoryUser;
  antes: Record<Atributo, string>;
  despues: Record<Atributo, string>;
}

export interface PlanDeAtributos {
  cambios: CambioDeAtributos[];
  /** Ya estaban como dice el fichero. */
  iguales: number;
  /** Correos que no están en la organización. */
  desconocidos: string[];
  /** Correos con un valor más largo de lo que admite Sytue ID. */
  largos: string[];
}

/** Compara el fichero con el directorio. Las personas van por correo en minúsculas. */
export function planDeAtributos(
  filas: readonly FilaAtributos[],
  personas: ReadonlyMap<string, DirectoryUser>,
): PlanDeAtributos {
  const plan: PlanDeAtributos = { cambios: [], iguales: 0, desconocidos: [], largos: [] };
  for (const { email, valores } of filas) {
    const persona = personas.get(email.toLowerCase());
    if (!persona) {
      plan.desconocidos.push(email);
      continue;
    }
    if (Object.values(valores).some((v) => new TextEncoder().encode(v).length > MAX_ATRIBUTO)) {
      plan.largos.push(email);
      continue;
    }
    const antes = {
      department: persona.department,
      title: persona.jobTitle,
      location: persona.location,
    };
    // El servicio recibe siempre los tres: lo que el fichero no trae viaja como estaba.
    const despues = { ...antes, ...valores };
    if (ATRIBUTOS.every((a) => antes[a] === despues[a])) plan.iguales++;
    else plan.cambios.push({ persona, antes, despues });
  }
  return plan;
}
