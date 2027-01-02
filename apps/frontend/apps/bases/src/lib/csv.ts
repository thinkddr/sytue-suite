/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Añadir las filas de un CSV a una tabla que ya existe: leerlo, emparejar sus columnas con
 * los campos y convertir cada valor como si se pegara (`valorPegado`). Crear una tabla
 * nueva desde un CSV lo hace el servicio; esto no, porque no tiene esa operación: cada
 * fila es un alta. Fyne: `apps/fyne/apps/bases/csv.go`.
 */
import { plegar } from '@sytue/i18n';
import type { BasesField, BasesValue } from '@sytue/api-clients/bases';
import { admiteDefecto } from './defectos.js';
import { valorPegado } from './pegar.js';

export { leerCsv, type Csv } from '@sytue/config/csv';

/** Cuántas filas se añaden como mucho de una vez: cada una es una petición. */
export const MAX_FILAS_ANADIDAS = 2000;

/** Los campos que se pueden rellenar desde un CSV: ni enlaces, ni fórmulas, ni adjuntos. */
export const camposDeCsv = (campos: readonly BasesField[]): BasesField[] =>
  campos.filter(admiteDefecto);

/** La columna que va a cada campo (por id), emparejadas por nombre sin mirar tildes ni mayúsculas. */
export function emparejar(
  campos: readonly BasesField[],
  cabecera: readonly string[],
): Record<string, number> {
  const out: Record<string, number> = {};
  const indices = new Map<string, number[]>();
  cabecera.forEach((titulo, i) => {
    const clave = plegar(titulo.trim());
    const grupo = indices.get(clave) ?? [];
    grupo.push(i);
    indices.set(clave, grupo);
  });
  for (const c of camposDeCsv(campos)) {
    const i = indices.get(plegar(c.name.trim()))?.shift();
    if (i !== undefined) out[c.id] = i;
  }
  return out;
}

/**
 * Los registros que salen del CSV con esas parejas. Un valor que no encaja en su campo se
 * deja vacío y se cuenta; una fila que se queda sin ningún valor no se añade.
 */
export function registrosDeCsv(
  campos: readonly BasesField[],
  parejas: Readonly<Record<string, number>>,
  filas: readonly (readonly string[])[],
): { nuevos: Record<string, BasesValue>[]; saltados: number } {
  const nuevos: Record<string, BasesValue>[] = [];
  const activos = camposDeCsv(campos);
  let saltados = 0;
  for (const fila of filas) {
    const datos: Record<string, BasesValue> = {};
    for (const c of activos) {
      const crudo = fila[parejas[c.id] ?? -1];
      if (crudo === undefined || crudo.trim() === '') continue;
      const v = valorPegado(c, crudo);
      if (v === undefined) saltados++;
      else if (v !== null) datos[c.id] = v;
    }
    if (Object.keys(datos).length > 0) nuevos.push(datos);
  }
  return { nuevos, saltados };
}
