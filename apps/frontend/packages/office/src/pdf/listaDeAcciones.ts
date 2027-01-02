/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Acciones: varias operaciones seguidas, con un nombre, para pasarlas de una vez por muchos
 * documentos. Son de la persona, en este navegador (`editor/recuerdos`). Fyne: `acciones.go`.
 */
import type { DocsKey, DocsT } from '../i18n';
import { guardar, leer } from '../editor/recuerdos';
import type { OpcionesDeExportar } from './api';
import type { Paso } from './encadenar';
import { nombreDeFormato } from './ExportarA';

export interface PasoDeAccion extends Paso {
  /** Su diálogo se abre cada vez que se ejecuta la acción, con lo guardado ya puesto. */
  preguntar?: boolean;
}

export interface Accion {
  nombre: string;
  pasos: PasoDeAccion[];
}

export interface TipoDePaso {
  rotulo: DocsKey;
  /** El de la operación suelta. Sin él, no tiene nada que elegir. */
  dialogo?:
    | 'herramientas'
    | 'organizar'
    | 'capas'
    | 'proteger'
    | 'imprenta'
    | 'exportar'
    | 'exportar-formulario'
    | 'proteger-certificado';
  paso: Paso;
  /** Necesita un servicio: con la bóveda no está. */
  soloServidor?: boolean;
}

const dePaginas = (op: string, campos = {}): Paso => ({ op: 'paginas', campos: { op, ...campos } });

/** Las operaciones que tienen sentido sobre documentos que no se están viendo. */
export const TIPOS: readonly TipoDePaso[] = [
  { rotulo: 'pdf.tools.compress', dialogo: 'herramientas', paso: { op: 'comprimir' } },
  { rotulo: 'pdf.op.rotar', dialogo: 'organizar', paso: dePaginas('rotar') },
  { rotulo: 'pdf.op.invertir', dialogo: 'organizar', paso: dePaginas('invertir') },
  { rotulo: 'pdf.tools.crop', dialogo: 'herramientas', paso: { op: 'recortar' } },
  { rotulo: 'pdf.tools.size', dialogo: 'herramientas', paso: { op: 'tamano' } },
  { rotulo: 'pdf.op.watermark', dialogo: 'capas', paso: dePaginas('marca-agua') },
  { rotulo: 'pdf.op.background', dialogo: 'capas', paso: dePaginas('fondo') },
  { rotulo: 'pdf.op.header', dialogo: 'capas', paso: dePaginas('encabezado') },
  { rotulo: 'pdf.op.footer', dialogo: 'capas', paso: dePaginas('pie') },
  { rotulo: 'pdf.op.number', dialogo: 'capas', paso: dePaginas('numerar') },
  { rotulo: 'pdf.op.bates', dialogo: 'capas', paso: dePaginas('bates') },
  { rotulo: 'pdf.actions.step.unstamp', paso: dePaginas('quitar-capas', { capas: 'todas' }) },
  { rotulo: 'pdf.tools.gray.run', paso: { op: 'grises' } },
  { rotulo: 'pdf.tools.scans', dialogo: 'herramientas', paso: { op: 'escaneos' } },
  {
    rotulo: 'pdf.tools.ocr.run',
    dialogo: 'herramientas',
    paso: { op: 'reconocer-texto' },
    soloServidor: true,
  },
  { rotulo: 'pdf.fields.flatten.title', paso: { op: 'aplanar-formulario' } },
  { rotulo: 'pdf.comments.flatten', paso: { op: 'aplanar-anotaciones' } },
  { rotulo: 'pdf.dialog.proteger.clean', paso: { op: 'sanear' } },
  {
    rotulo: 'pdf.actions.doc.removeJs',
    paso: { op: 'quitar-acciones', datos: { tipos: ['JavaScript'] } },
  },
  { rotulo: 'pdf.meta.editTitle', dialogo: 'proteger', paso: { op: 'metadatos' } },
  { rotulo: 'pdf.tools.archive.run', dialogo: 'herramientas', paso: { op: 'archivo' } },
  { rotulo: 'pdf.press.copy.title', dialogo: 'imprenta', paso: { op: 'imprenta' } },
  { rotulo: 'pdf.dialog.proteger.title', dialogo: 'proteger', paso: { op: 'proteger' } },
  {
    rotulo: 'pdf.batch.protectCert',
    dialogo: 'proteger-certificado',
    paso: { op: 'proteger-certificado' },
  },
  { rotulo: 'pdf.dialog.proteger.remove', paso: { op: 'desproteger' } },
  {
    rotulo: 'pdf.batch.exportForm',
    dialogo: 'exportar-formulario',
    paso: { op: 'exportar-formulario' },
  },
  { rotulo: 'pdf.export.title', dialogo: 'exportar', paso: { op: 'exportar' } },
];

/** Lo exportado ya no es un PDF y lo cifrado con certificado no se vuelve a abrir con clave. */
export const esElUltimo = (paso: Paso | undefined): boolean =>
  paso?.op === 'exportar' ||
  paso?.op === 'exportar-formulario' ||
  paso?.op === 'proteger-certificado';

export const tipoDe = (paso: Paso): TipoDePaso | undefined =>
  TIPOS.find(
    (x) =>
      x.paso.op === paso.op && (paso.op !== 'paginas' || x.paso.campos?.op === paso.campos?.op),
  );

/** Cómo se llama un paso en la lista y en el informe. */
export const nombreDePaso = (paso: Paso, t: DocsT): string => {
  const { formato } = (paso.datos ?? {}) as Partial<OpcionesDeExportar>;
  if (paso.op === 'exportar' && formato)
    return `${t('pdf.export.run')}: ${nombreDeFormato(formato, t)}`;
  if (paso.op === 'exportar-formulario') {
    const f = typeof paso.campos?.formato === 'string' ? paso.campos.formato.trim() : '';
    return f ? `${t('pdf.batch.exportForm')}: ${f.toUpperCase()}` : t('pdf.batch.exportForm');
  }
  const texto = paso.campos?.texto;
  const nombre = t(tipoDe(paso)?.rotulo ?? 'pdf.menu.tools');
  return typeof texto === 'string' && texto !== '' ? `${nombre}: ${texto}` : nombre;
};

/** Una contraseña no se guarda: proteger la pide siempre. */
export const pregunta = (paso: PasoDeAccion): boolean =>
  paso.op === 'proteger' ||
  (paso.op === 'proteger-certificado' &&
    (typeof paso.campos?.certificados !== 'string' || paso.campos.certificados.trim() === '')) ||
  paso.preguntar === true;

/** Los pasos que admite el puente (`MAX_PASOS`). */
export const TOPE_DE_PASOS = 30;

/** Las que hay sin haber guardado ninguna. */
const deSiempre = (t: DocsT): Accion[] => [
  {
    nombre: t('pdf.actions.preset.publish'),
    pasos: [
      { op: 'sanear' },
      { op: 'metadatos', preguntar: true },
      { op: 'comprimir', campos: { nivel: 'equilibrada' } },
    ],
  },
  {
    nombre: t('pdf.actions.preset.bates'),
    pasos: [{ ...dePaginas('bates', { digitos: '6' }), preguntar: true }],
  },
  { nombre: t('pdf.actions.preset.protect'), pasos: [{ op: 'proteger' }] },
];

const esAccion = (v: Partial<Accion> | null): v is Accion =>
  typeof v?.nombre === 'string' &&
  Array.isArray(v.pasos) &&
  v.pasos.every((p) => p !== null && typeof p === 'object' && tipoDe(p) !== undefined);

export function leerAcciones(t: DocsT): Accion[] {
  const v = leer('pdfAcciones');
  return Array.isArray(v) ? v.filter(esAccion) : deSiempre(t);
}

/** `false` si no caben: una marca de agua con imagen puede pasar de lo que deja el navegador. */
export function guardarAcciones(acciones: readonly Accion[]): boolean {
  guardar('pdfAcciones', acciones);
  return JSON.stringify(leer('pdfAcciones')) === JSON.stringify(acciones);
}

/** Lo que pide un diálogo, como paso; al guardarlo, sin sus contraseñas. */
export function pasoDe(cuerpo: Record<string, unknown>, paraGuardar: boolean): Paso {
  const { op, campos, datos, fichero } = cuerpo as unknown as Paso;
  const { usuario: _u, dueno: _d, ...resto } = campos ?? {};
  return {
    op,
    ...(campos ? { campos: paraGuardar ? resto : campos } : {}),
    ...(datos !== undefined ? { datos } : {}),
    ...(fichero ? { fichero } : {}),
  };
}
