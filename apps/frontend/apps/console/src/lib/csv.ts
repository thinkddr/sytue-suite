/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los CSV que la consola compone en el navegador, con lo que ya tiene en pantalla.
 * Los que recorren el directorio entero los hace el servidor (`users/export.csv`).
 */
import { aCsv } from '@sytue/config/csv';
import { descargarTexto } from '@sytue/ui/browser/descargar';

/** Baja las filas como `<nombre>-AAAA-MM-DD.csv`. */
export function descargarCsv(nombre: string, filas: readonly (readonly string[])[]): void {
  descargarTexto(`${nombre}-${new Date().toISOString().slice(0, 10)}.csv`, aCsv(filas), 'text/csv');
}
