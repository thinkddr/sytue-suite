/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * LOS ADJUNTOS DE UN PORTFOLIO (`/Collection`), POR CARPETAS Y CON SUS COLUMNAS.
 *
 * El motor los da ya en el orden que pide el documento, cada uno con su carpeta y lo
 * que dice de él cada columna en un formato neutro: la fecha y la hora como las
 * escribió el documento, sin zona («2025-03-01T12:00:00»), y los números con punto.
 * Aquí se agrupan por carpeta —en el orden del árbol, también las vacías— y cada
 * valor se escribe en el idioma de quien lo lee. El panel del escritorio
 * (`apps/fyne/apps/certipdf/portfolio.go`) sigue la misma regla.
 */
import { formatBytes } from '@sytue/ui';
import { formatDate, formatNumber, type Locale } from '@sytue/i18n';
import type { Adjunto, ColumnaPortfolio, Portfolio } from './api';

export interface GrupoDeCarpeta {
  /** La ruta («Facturas/2025»), vacía en la raíz. */
  carpeta: string;
  adjuntos: Adjunto[];
}

/**
 * Los adjuntos por carpeta, en el orden en que llegan. La raíz va la primera y, si
 * está vacía, no se da; una carpeta vacía sí, que el autor la puso. Un adjunto de
 * una carpeta que la lista no tiene va a la raíz. Sin Portfolio, un grupo.
 */
export function porCarpetas(
  adjuntos: Adjunto[],
  portfolio: Portfolio | null | undefined,
): GrupoDeCarpeta[] {
  const grupos = new Map<string, Adjunto[]>([['', []]]);
  for (const c of portfolio?.carpetas ?? []) grupos.set(c, []);
  for (const a of adjuntos) {
    (grupos.get(a.carpeta ?? '') ?? grupos.get(''))?.push(a);
  }
  return [...grupos]
    .filter(([carpeta, lista]) => carpeta !== '' || lista.length > 0)
    .map(([carpeta, lista]) => ({ carpeta, adjuntos: lista }));
}

/** La ficha ya enseña el nombre, la descripción y el tamaño. */
const EN_LA_FICHA = new Set(['nombre', 'descripcion', 'tamano']);

/** Las líneas «Columna: valor» de un adjunto, en el orden de las columnas. */
export function lineasDeColumnas(
  a: Adjunto,
  columnas: ColumnaPortfolio[] | null | undefined,
  locale: Locale,
): string[] {
  const out: string[] = [];
  for (const c of columnas ?? []) {
    const v = a.valores?.[c.clave];
    if (v && !EN_LA_FICHA.has(c.tipo)) out.push(`${c.nombre}: ${valorDeColumna(c, v, locale)}`);
  }
  return out;
}

/**
 * Un valor escrito en el idioma. Lo que no es del tipo de su columna —un texto en
 * una de números— se enseña como lo escribió el autor.
 */
export function valorDeColumna(c: ColumnaPortfolio, v: string, locale: Locale): string {
  switch (c.tipo) {
    case 'fecha':
    case 'modificado':
    case 'creado': {
      // Sin zona: `Date` la lee como hora local, que es el día que dice el documento.
      const d = /^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d$/.test(v) ? new Date(v) : null;
      return d && !Number.isNaN(d.getTime()) ? formatDate(locale, d) : v;
    }
    case 'numero':
    case 'tamano':
    case 'comprimido': {
      const n = /^-?\d+(\.\d+)?$/.test(v) ? Number(v) : Number.NaN;
      if (Number.isNaN(n)) return v;
      return c.tipo === 'numero' ? formatNumber(locale, n) : formatBytes(locale, n);
    }
    default:
      return v;
  }
}

/** Si un adjunto es un PDF que se puede abrir aquí. */
export function esPdf(a: Adjunto): boolean {
  return a.tipo === 'application/pdf' || /\.pdf$/i.test(a.nombre);
}

/** Un adjunto en la lista: su nombre no basta, que dos pueden llamarse igual. */
export function idDeAdjunto(a: Adjunto): string {
  return `${a.cual ?? 0}:${a.nombre}`;
}

/** Si es el documento que su cartera abre al empezar. */
export function esInicial(a: Adjunto, portfolio: Portfolio | null | undefined): boolean {
  return (
    !!portfolio?.inicial &&
    portfolio.inicial === a.nombre &&
    (portfolio.inicial_cual ?? 0) === (a.cual ?? 0)
  );
}

/** Lo que va en una cartera nueva, además del documento abierto. */
export interface FicherosDeCartera {
  /** Las rutas de Drive, en el orden escrito. */
  rutas: string[];
  /** La carpeta de la cartera de cada una, en paralelo; «» es la raíz. */
  carpetas: string[];
}

/**
 * Lee la lista de «Crear cartera»: una ruta de Drive por línea —empieza por «/»—, y una
 * línea sin «/» delante abre una carpeta de la cartera («Facturas/2025») para las rutas
 * que la siguen. Las de antes de la primera carpeta van en la raíz, con el documento
 * abierto. Una carpeta sin rutas detrás no aparece: no hay a quién ponerle.
 */
export function ficherosDeCartera(texto: string): FicherosDeCartera {
  const out: FicherosDeCartera = { rutas: [], carpetas: [] };
  let carpeta = '';
  for (const linea of texto.split('\n').map((l) => l.trim())) {
    if (linea === '') continue;
    if (linea.startsWith('/')) {
      out.rutas.push(linea);
      out.carpetas.push(carpeta);
    } else {
      carpeta = linea;
    }
  }
  return out;
}
