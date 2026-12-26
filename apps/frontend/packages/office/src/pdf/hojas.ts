/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los datos de unos formularios y una hoja de cálculo: lo que se pide y el informe de lo que
 * entró y lo que no (`InformeDeDatos` del motor). Lo comparten la pantalla, el puente
 * (`/api/pdf-datos`) y la bóveda.
 */
export interface PeticionDeDatos {
  /** `op` (`reunir`, `repartir` o `mirar-hoja`) y lo que lee el motor (`FormSheetFields`). */
  campos: Record<string, string>;
  /** Al reunir: rutas de Drive; una acabada en «/» es una carpeta, con todos sus PDF. */
  rutas?: string[];
  /** Al reunir: los que están en el equipo. */
  ficheros?: readonly File[];
  /** Al repartir: el CSV, en base64. */
  hoja?: string;
}

export interface DatosDeFormularios {
  datos: Blob;
  informe: InformeDeDatos;
}

/** Los de una carpeta, en el orden en que se leen: «acta 2» va antes que «acta 10». */
export const porNombre = new Intl.Collator('und', { numeric: true }).compare;

export interface DocumentoOmitido {
  nombre: string;
  /** Un código de error de los de abrir un PDF. */
  motivo: string;
}

interface DatoRechazado {
  campo: string;
  /** Las filas de la hoja: «2-5,9». */
  filas: string;
  motivo: string;
  /** Lo que dice el propio formulario. */
  aviso?: string;
}

export interface InformeDeDatos {
  documentos: number;
  campos: number;
  filas: number;
  omitidos: DocumentoOmitido[];
  rechazados: DatoRechazado[];
  sobrantes: string[];
  /** Cuántas entradas no cupieron. */
  mas: number;
}

/** Lo que trae una hoja, antes de repartirla. */
export interface HojaMirada {
  columnas: string[];
  filas: number;
  sobrantes: string[] | null;
}

/** El informe en JSON, completo; sin informe, uno vacío. */
export function informeDeDatos(json: string | null | undefined): InformeDeDatos {
  const vacio = { documentos: 0, campos: 0, filas: 0, omitidos: [], rechazados: [], sobrantes: [] };
  return { ...vacio, mas: 0, ...(json ? (JSON.parse(json) as Partial<InformeDeDatos>) : {}) };
}

/** Cuántos se reúnen de una vez (`pdf.MaxFormulariosReunidos`). */
export const MAX_DOCUMENTOS = 500;

/** Las carpetas acaban en «/». */
export const esCarpeta = (ruta: string): boolean => ruta.endsWith('/');
