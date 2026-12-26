/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Dos versiones de un texto, línea a línea: qué se quitó, qué se añadió y qué sigue. La
 * nativa compara igual (`apps/fyne/apps/drive/comparar.go`), con los casos de su
 * `testdata/mejoras.json`.
 */
export interface LineaComparada {
  tipo: 'igual' | 'quitada' | 'anadida';
  texto: string;
}

/** Celdas de la tabla de comparación que se admiten: unas 2.000 líneas por lado. */
const TOPE = 4_000_000;

export function compararTextos(antes: string, despues: string): LineaComparada[] {
  const partir = (s: string): string[] => (s === '' ? [] : s.replace(/\r\n?/g, '\n').split('\n'));
  const a = partir(antes),
    b = partir(despues);
  let ini = 0;
  while (ini < a.length && ini < b.length && a[ini] === b[ini]) ini++;
  let finA = a.length,
    finB = b.length;
  while (finA > ini && finB > ini && a[finA - 1] === b[finB - 1]) {
    finA--;
    finB--;
  }
  const igual = (texto: string): LineaComparada => ({ tipo: 'igual', texto }),
    quitada = (texto: string): LineaComparada => ({ tipo: 'quitada', texto }),
    anadida = (texto: string): LineaComparada => ({ tipo: 'anadida', texto });
  const n = finA - ini,
    m = finB - ini,
    medio: LineaComparada[] = [];
  if (n * m > TOPE) {
    // Demasiado distinto para emparejar línea a línea: un bloque por otro.
    medio.push(...a.slice(ini, finA).map(quitada), ...b.slice(ini, finB).map(anadida));
  } else {
    // La subsecuencia común más larga, de atrás hacia delante.
    const ancho = m + 1,
      largo = new Uint32Array((n + 1) * ancho);
    for (let i = n - 1; i >= 0; i--)
      for (let j = m - 1; j >= 0; j--)
        largo[i * ancho + j] =
          a[ini + i] === b[ini + j]
            ? largo[(i + 1) * ancho + j + 1]! + 1
            : Math.max(largo[(i + 1) * ancho + j]!, largo[i * ancho + j + 1]!);
    let i = 0,
      j = 0;
    while (i < n || j < m) {
      if (i < n && j < m && a[ini + i] === b[ini + j]) {
        medio.push(igual(a[ini + i]!));
        i++;
        j++;
      } else if (j >= m || (i < n && largo[(i + 1) * ancho + j]! >= largo[i * ancho + j + 1]!))
        medio.push(quitada(a[ini + i++]!));
      else medio.push(anadida(b[ini + j++]!));
    }
  }
  return [...a.slice(0, ini).map(igual), ...medio, ...a.slice(finA).map(igual)];
}
