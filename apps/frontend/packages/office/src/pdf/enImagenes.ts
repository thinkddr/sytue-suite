/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las páginas en imágenes. Las hace el motor (`pdfenimagenes.go`), pero no todas de una vez: un
 * libro a 300 ppp tarda minutos. Se piden de tanda en tanda, se dice por cuál va y se juntan aquí
 * —un ZIP con una imagen por página, o un TIFF con todas—. Es `enimagenes.go` en el escritorio.
 */
import { type EntradaZip, zipAlmacenado } from '@sytue/ui/browser/zip';
import { abrirZip, extraer } from '@sytue/ui/browser/zip-lectura';
import type { OpcionesDeExportar } from './api';
import { nombreDePagina } from './imagenes';
import { comoRangos } from './visor';

export const FORMATOS_DE_IMAGEN = ['png', 'jpg', 'tiff'] as const;
export const RESOLUCIONES = [72, 96, 150, 200, 300, 600] as const;
export const PPP_DE_SIEMPRE = 150;
export const CALIDADES = [
  [95, 'pdf.optimize.quality.max'],
  [82, 'pdf.optimize.quality.high'],
  [70, 'pdf.optimize.quality.medium'],
  [50, 'pdf.optimize.quality.low'],
] as const;
export const CALIDAD_DE_SIEMPRE = 82;

export const esImagen = (formato: OpcionesDeExportar['formato']): boolean =>
  (FORMATOS_DE_IMAGEN as readonly string[]).includes(formato);

/** Una página, con lo que mide en puntos. */
export interface Hoja {
  numero: number;
  ancho: number;
  alto: number;
}

// Los topes de una imagen son los del motor (`maxLadoDeImagen` y `maxPixelesDeImagen`); una tanda
// son unos segundos.
const MAX_LADO = 65_000;
const MAX_PIXELES = 150 * 2 ** 20;
const PIXELES_DE_TANDA = 48 * 2 ** 20;

/** A cuántos ppp cabe una imagen con esas páginas, una debajo de otra: los que se quieren o menos. */
export function resolucionQueCabe(hojas: readonly Hoja[], quiere: number): number {
  if (hojas.length === 0) return quiere;
  const ancho = Math.max(...hojas.map((h) => h.ancho));
  const alto = hojas.reduce((suma, h) => suma + h.alto, 0);
  const lado = (72 * MAX_LADO) / Math.max(ancho, alto);
  return Math.min(quiere, lado, 72 * Math.sqrt(MAX_PIXELES / (ancho * alto)));
}

/** Los ppp a los que sale la imagen que menos admite; en `una` van todas juntas. */
export const resolucionDeSalida = (hojas: readonly Hoja[], ppp: number, una = false): number =>
  una
    ? resolucionQueCabe(hojas, ppp)
    : Math.min(ppp, ...hojas.map((h) => resolucionQueCabe([h], ppp)));

/** Las que van en cada petición. Las de una sola imagen no se pueden repartir. */
export function tandasDe<T extends Hoja>(hojas: readonly T[], ppp: number, una = false): T[][] {
  if (una) return [[...hojas]];
  const tandas: T[][] = [];
  let van = 0;
  for (const h of hojas) {
    const pixeles = h.ancho * h.alto * (resolucionQueCabe([h], ppp) / 72) ** 2;
    if (tandas.length === 0 || van + pixeles > PIXELES_DE_TANDA) {
      tandas.push([]);
      van = 0;
    }
    tandas.at(-1)!.push(h);
    van += pixeles;
  }
  return tandas;
}

/** Las saca, y dice con qué nombre se guardan. `null` si por el camino ya no se quieren. */
export async function exportarEnImagenes({
  pedir,
  hojas,
  opciones,
  nombre,
  total,
  onVa,
  sigue,
}: {
  pedir: (paginas: string, opciones: OpcionesDeExportar) => Promise<Blob>;
  hojas: readonly Hoja[];
  opciones: OpcionesDeExportar;
  /** El del documento, sin «.pdf». */
  nombre: string;
  /** Las páginas que tiene. */
  total: number;
  onVa: (hechas: number) => void;
  sigue: () => boolean;
}): Promise<{ fichero: Blob; name: string } | null> {
  const { formato, ppp = PPP_DE_SIEMPRE, una = false } = opciones;
  const deUna = (h: Hoja) => nombreDePagina(nombre, h.numero, total, formato);
  const enZip = formato !== 'tiff' && !una && hojas.length > 1;
  const tandas = tandasDe(hojas, ppp, una);
  const partes: Blob[] = [];
  const entradas: EntradaZip[] = [];
  let hechas = 0;
  let bytes = 0;
  for (const [i, tanda] of tandas.entries()) {
    onVa(hechas);
    // Las partes de un TIFF se ponen en fila: cada una sabe dónde empieza y si le sigue otra.
    const sitio = formato === 'tiff' ? { desde: bytes, sigue: i < tandas.length - 1 } : {};
    const parte = await pedir(comoRangos(tanda.map((h) => h.numero)), { ...opciones, ...sitio });
    if (!sigue()) return null;
    if (!enZip || tandas.length === 1) partes.push(parte);
    else if (tanda.length === 1) entradas.push({ ruta: deUna(tanda[0]!), datos: parte });
    else
      for (const [k, entrada] of (await abrirZip(parte)).entries())
        entradas.push({ ruta: deUna(tanda[k]!), datos: new Blob([await extraer(parte, entrada)]) });
    hechas += tanda.length;
    bytes += parte.size;
  }
  const fichero =
    entradas.length > 0
      ? await zipAlmacenado(entradas)
      : partes.length === 1
        ? partes[0]!
        : new Blob(partes, { type: 'image/tiff' });
  const suelta = hojas.length === 1 && total > 1;
  return {
    fichero,
    name: suelta ? deUna(hojas[0]!) : `${nombre}.${enZip ? 'zip' : formato}`,
  };
}
