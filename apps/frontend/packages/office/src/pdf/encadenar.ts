/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Pasar un documento por varias operaciones seguidas: los pasos de una acción (`listaDeAcciones.ts`).
 * Se encadenan donde está el fichero, para no subirlo y bajarlo en cada una: en el puente
 * (`/api/pdf-aplicar`) o, con la bóveda, en el dispositivo (`fuenteLocal.ts`). Fyne:
 * `PDF.Encadenar`.
 */
import { ErrorPDF } from './api';
import type { ResultadoAplicar } from './fuente';

/** Lo que manda el diálogo de la operación: el cuerpo de `/api/pdf-aplicar`. */
export interface Paso {
  op: string;
  campos?: Record<string, unknown>;
  datos?: unknown;
  /** En base64. */
  fichero?: string;
}

/** Por qué número va cada numeración Bates, según el sitio de su paso. */
export type Numeros = Record<number, string>;

/** Lo que la pantalla avisa después, como tras una operación suelta. */
export type Avisos = Omit<ResultadoAplicar, 'path' | 'copia'>;

/** Un documento que pasa por los pasos. */
export interface Encargo {
  /** Dónde está. Uno del equipo (`fichero`) no está: es donde estaría, junto al abierto. */
  ruta: string;
  fichero?: File | undefined;
  pasos: readonly Paso[];
  /** La de los que la pidan. */
  clave?: string | undefined;
  /** Lo que dice el nombre de la copia. */
  sufijo: string;
  numeros?: Numeros | undefined;
  /** También los firmados, que pierden sus firmas. */
  firmados?: boolean | undefined;
}

/** Sin `copia` es que ningún paso tenía nada que hacer. */
export type ResultadoDeEncargo = Avisos & { path: string; copia: boolean; numeros: Numeros };

export interface Hecho<D> {
  datos: D;
  avisos?: Avisos;
  /** Tras una numeración Bates, el número que sigue. */
  siguiente?: string | undefined;
}

export interface Encadenado<D> {
  datos: D;
  /** Cuántos pasos han hecho algo; con 0 no hay nada que guardar. */
  hechos: number;
  numeros: Numeros;
  avisos: Avisos;
}

/** El paso no tiene nada que hacer en este documento: se sigue con el siguiente. */
const NADA_QUE_HACER = [
  'pdf_already_has_text',
  'pdf_ocr_empty',
  'pdf_scans_none',
  'pdf_scans_fine',
  'pdf_size_same',
  'pdf_layers_none',
  'pdf_not_protected',
];
/** Las que reconoce el servicio en una petición (`maxPaginasPorOCR`). */
export const PAGINAS_POR_OCR = 25;
const PIDEN_CLAVE = ['pdf_password_required', 'pdf_certificate_required'];

const codigoDe = (e: unknown): string => (e instanceof ErrorPDF && e.codigo) || '';
const texto = (v: unknown): string => (typeof v === 'string' ? v : '');

/** Falla con el `ErrorPDF` del paso que no se ha podido hacer y, en `detalles.paso`, cuál es. */
export async function encadenar<D>(o: {
  datos: D;
  pasos: readonly Paso[];
  /** A los que no la piden no se les pone. */
  clave: string;
  numeros?: Numeros | undefined;
  firmados?: boolean | undefined;
  aplicar: (datos: D, paso: Paso, clave: string) => Promise<Hecho<D>>;
  /** Donde se reconoce texto: las páginas que no tienen, por su número. */
  sinTexto?: (datos: D, clave: string) => Promise<number[]>;
}): Promise<Encadenado<D>> {
  const { datos, sinTexto } = o;
  const hasta: Encadenado<D> = { datos, hechos: 0, numeros: { ...o.numeros }, avisos: {} };
  let clave = '';
  const conClave = async <T>(pedir: () => Promise<T>): Promise<T> => {
    try {
      return await pedir();
    } catch (e) {
      if (clave !== '' || o.clave === '' || !PIDEN_CLAVE.includes(codigoDe(e))) throw e;
      clave = o.clave;
      return pedir();
    }
  };
  // Se reconocen unas cuantas páginas de una vez. Con los números puestos: las que se quedan
  // en blanco siguen sin texto, y pidiendo «las que falten» volverían siempre las mismas.
  const enTandas = async (campos: Record<string, unknown>) => {
    if (!sinTexto || texto(campos.paginas) !== '') return [campos];
    const faltan = await conClave(() => sinTexto(hasta.datos, clave));
    const tandas = [];
    for (let i = 0; i < faltan.length; i += PAGINAS_POR_OCR)
      tandas.push({ ...campos, paginas: faltan.slice(i, i + PAGINAS_POR_OCR).join() });
    return tandas;
  };
  const dar = async (paso: Paso, i: number): Promise<boolean> => {
    const { op, campos = {} } = paso;
    let hecho = false;
    for (const suyos of op === 'reconocer-texto' ? await enTandas(campos) : [campos]) {
      let r: Hecho<D>;
      try {
        r = await conClave(() => o.aplicar(hasta.datos, { ...paso, campos: suyos }, clave));
      } catch (e) {
        if (NADA_QUE_HACER.includes(codigoDe(e))) continue;
        throw e;
      }
      hecho = true;
      hasta.datos = r.datos;
      if (r.siguiente) hasta.numeros[i] = r.siguiente;
      if (op === 'archivo') delete hasta.avisos.pdfa;
      Object.assign(hasta.avisos, r.avisos);
    }
    return hecho;
  };
  for (const [i, paso] of o.pasos.entries()) {
    // Unas propiedades en las que no se ha escrito nada.
    if (paso.op === 'metadatos' && Object.keys(paso.datos ?? {}).length === 0) continue;
    const desde = paso.campos?.op === 'bates' && hasta.numeros[i];
    const campos: Record<string, unknown> = {
      ...paso.campos,
      ...(desde ? { desde } : {}),
      ...(o.firmados ? { invalidar_firmas: '1' } : {}),
    };
    try {
      if (await dar({ ...paso, campos }, i)) hasta.hechos++;
    } catch (e) {
      if (!(e instanceof ErrorPDF)) throw e;
      throw new ErrorPDF(e.message, e.codigo, e.estado, { ...e.detalles, paso: String(i) });
    }
    if (paso.op === 'proteger') clave = texto(campos.usuario) || texto(campos.dueno);
    if (paso.op === 'desproteger') clave = '';
  }
  return hasta;
}
