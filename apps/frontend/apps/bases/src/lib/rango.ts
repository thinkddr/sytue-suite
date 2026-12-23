/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El rango de celdas marcado con Mayús+flechas (o Mayús+clic): qué abarca, el texto con
 * el que se copia —el mismo que `planDePegado` sabe pegar—, rellenar hacia abajo y vaciar.
 * Puro, para probarlo sin navegador. Fyne hace lo mismo (`apps/fyne/apps/bases/rango.go`).
 */
import type { BasesField, BasesRecord, BasesValue } from '@sytue/api-clients/bases';
import { admiteDefecto } from './defectos.js';
import type { Celda } from './rejilla.js';
import { textoDeValor } from './valores.js';

/** Un rectángulo de celdas, las dos esquinas incluidas. */
export interface Rango {
  desde: Celda;
  hasta: Celda;
}

/** Los cambios de una fila: el registro y sus valores nuevos. */
export interface CambioDeFila {
  registro: BasesRecord;
  datos: Record<string, BasesValue>;
}

/** El rectángulo entre dos celdas, da igual cuál sea cuál. */
export function rangoEntre(a: Celda, b: Celda): Rango {
  return {
    desde: { fila: Math.min(a.fila, b.fila), col: Math.min(a.col, b.col) },
    hasta: { fila: Math.max(a.fila, b.fila), col: Math.max(a.col, b.col) },
  };
}

export const enRango = (r: Rango, c: Celda): boolean =>
  c.fila >= r.desde.fila && c.fila <= r.hasta.fila && c.col >= r.desde.col && c.col <= r.hasta.col;

/** Cuántas celdas abarca. */
export const celdasDe = (r: Rango): number =>
  (r.hasta.fila - r.desde.fila + 1) * (r.hasta.col - r.desde.col + 1);

/**
 * El rango como lo copia una hoja de cálculo: tabuladores entre columnas y saltos entre
 * filas. Un salto o un tabulador DENTRO de una celda se cambia por un espacio: partiría el
 * bloque al pegarlo.
 */
export function textoDeRango(r: Rango, textoDe: (c: Celda) => string): string {
  const filas: string[] = [];
  for (let fila = r.desde.fila; fila <= r.hasta.fila; fila++) {
    const celdas: string[] = [];
    for (let col = r.desde.col; col <= r.hasta.col; col++)
      celdas.push(textoDe({ fila, col }).replace(/[\t\r\n]+/g, ' '));
    filas.push(celdas.join('\t'));
  }
  return filas.join('\n');
}

/**
 * Rellenar hacia abajo: la primera fila del rango se copia en las demás; con una sola
 * fila, se copia en ella la de encima (como Ctrl+D en una hoja). Los enlaces, las fórmulas
 * y los adjuntos no se rellenan, y una celda que ya vale eso no se vuelve a escribir.
 */
export function planDeRelleno(
  campos: readonly BasesField[],
  registros: readonly BasesRecord[],
  r: Rango,
): CambioDeFila[] {
  const unaFila = r.desde.fila === r.hasta.fila;
  const origen = registros[unaFila ? r.desde.fila - 1 : r.desde.fila];
  if (!origen) return [];
  return porFilas(
    campos,
    registros,
    { desde: { ...r.desde, fila: r.desde.fila + (unaFila ? 0 : 1) }, hasta: r.hasta },
    (c) => origen.data[c.id] ?? null,
  );
}

/** Vaciar las celdas del rango que se pueden escribir y tienen algo. */
export function planDeVaciado(
  campos: readonly BasesField[],
  registros: readonly BasesRecord[],
  r: Rango,
): CambioDeFila[] {
  return porFilas(campos, registros, r, () => null);
}

function porFilas(
  campos: readonly BasesField[],
  registros: readonly BasesRecord[],
  r: Rango,
  valor: (c: BasesField) => BasesValue,
): CambioDeFila[] {
  const out: CambioDeFila[] = [];
  const cols = campos.slice(r.desde.col, r.hasta.col + 1).filter(admiteDefecto);
  for (const registro of registros.slice(r.desde.fila, r.hasta.fila + 1)) {
    const datos: Record<string, BasesValue> = {};
    for (const c of cols) {
      const v = valor(c);
      if (textoDeValor(c, registro.data[c.id]) !== textoDeValor(c, v)) datos[c.id] = v;
    }
    if (Object.keys(datos).length > 0) out.push({ registro, datos });
  }
  return out;
}
