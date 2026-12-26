/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que un PDF haría solo o al pulsarlo, como lo dice el motor (`pdfacciones.go`), y cómo se
 * cuenta. Fyne: `accionesdoc.go`.
 */
import type { DocsKey, DocsT } from '../i18n';
import type { AccionDelDocumento } from './api';

const GUIONES = ['JavaScript', 'FormCalc'];

/** En el orden en que se enseñan: primero, lo que ocurre sin tocar nada. */
const GRUPOS: readonly (readonly [clave: DocsKey, es: (a: AccionDelDocumento) => boolean])[] = [
  ['pdf.actions.doc.group.auto', (a) => a.sola === true],
  ['pdf.actions.doc.group.scripts', (a) => GUIONES.includes(a.tipo)],
  ['pdf.actions.doc.group.web', (a) => a.tipo === 'URI'],
  ['pdf.actions.doc.group.forms', (a) => a.tipo === 'SubmitForm'],
  [
    'pdf.actions.doc.group.files',
    (a) => ['Launch', 'ImportData', 'GoToR', 'GoToE', 'Thread'].includes(a.tipo),
  ],
  ['pdf.actions.doc.group.other', () => true],
];

export interface GrupoDeAcciones {
  clave: DocsKey;
  acciones: AccionDelDocumento[];
}

/** Cada una, en el primero que le toca; los vacíos no están. */
export function enGrupos(acciones: readonly AccionDelDocumento[]): GrupoDeAcciones[] {
  const grupos = GRUPOS.map(([clave]) => ({ clave, acciones: [] as AccionDelDocumento[] }));
  for (const a of acciones) grupos[GRUPOS.findIndex(([, es]) => es(a))]!.acciones.push(a);
  return grupos.filter((g) => g.acciones.length > 0);
}

const TIPOS: Readonly<Record<string, DocsKey>> = {
  URI: 'pdf.field.action.web',
  Launch: 'pdf.actions.doc.type.launch',
  SubmitForm: 'pdf.actions.doc.type.submit',
  ImportData: 'pdf.actions.doc.type.import',
  GoToR: 'pdf.actions.doc.type.document',
  GoToE: 'pdf.actions.doc.type.document',
  Thread: 'pdf.actions.doc.type.document',
  Named: 'pdf.actions.doc.type.command',
  Hide: 'pdf.actions.doc.type.hide',
  ResetForm: 'pdf.actions.doc.type.reset',
  SetOCGState: 'pdf.actions.doc.type.layers',
  Rendition: 'pdf.actions.doc.type.media',
  Movie: 'pdf.actions.doc.type.media',
  Sound: 'pdf.actions.doc.type.media',
  RichMediaExecute: 'pdf.actions.doc.type.media',
  Trans: 'pdf.trans.title',
};

const SITIOS: Readonly<Record<string, DocsKey>> = {
  documento: 'pdf.ribbon.group.document',
  campo: 'common.field',
  enlace: 'group.link',
  comentario: 'pdf.kind.Text',
  marcador: 'pdf.actions.doc.bookmark',
};

const CUANDO: Readonly<Record<string, DocsKey>> = {
  abrir: 'pdf.actions.doc.when.open',
  'antes-de-cerrar': 'pdf.actions.doc.when.close',
  'antes-de-guardar': 'pdf.actions.doc.when.save',
  'despues-de-guardar': 'pdf.actions.doc.when.saved',
  'antes-de-imprimir': 'pdf.actions.doc.when.print',
  'despues-de-imprimir': 'pdf.actions.doc.when.printed',
  'abrir-pagina': 'pdf.actions.doc.when.page',
  'ver-pagina': 'pdf.actions.doc.when.page',
  'cerrar-pagina': 'pdf.actions.doc.when.leavePage',
  'dejar-de-ver': 'pdf.actions.doc.when.leavePage',
  pulsar: 'pdf.field.action',
  apretar: 'pdf.field.action',
  soltar: 'pdf.field.action',
  entrar: 'pdf.actions.doc.when.over',
  salir: 'pdf.actions.doc.when.out',
  foco: 'pdf.actions.doc.when.focus',
  'sin-foco': 'pdf.actions.doc.when.blur',
  escribir: 'pdf.actions.doc.when.type',
  mostrar: 'pdf.actions.doc.when.format',
  validar: 'pdf.actions.doc.when.validate',
  calcular: 'pdf.actions.doc.when.calculate',
  activar: 'pdf.actions.doc.when.scene',
};

/** Lo que pide, y si es de lo que conviene mirar dos veces. */
export const HACE: Readonly<Record<string, readonly [clave: DocsKey, ojo?: true]>> = {
  fuera: ['pdf.actions.doc.does.web', true],
  ficheros: ['pdf.actions.doc.does.files', true],
  programa: ['pdf.actions.doc.does.run', true],
  cambia: ['pdf.actions.doc.does.change'],
  imprime: ['pdf.actions.doc.does.print'],
  avisa: ['pdf.actions.doc.does.windows'],
  escondido: ['pdf.actions.doc.does.hidden', true],
};

/** Qué es. Los guiones, y lo que no se conoce, con su nombre de la norma. */
export function queEs({ tipo }: Pick<AccionDelDocumento, 'tipo'>, t: DocsT): string {
  const clave = TIPOS[tipo];
  return clave ? t(clave) : tipo || t('pdf.field.action.other');
}

/** Dónde está y cuándo ocurre: «Campo · total · Página 3 · Al calcular». */
export function dondeYCuando(
  a: AccionDelDocumento,
  t: DocsT,
  nombreDePagina: (n: number) => string,
): string {
  const sitio = SITIOS[a.donde];
  const cuando = CUANDO[a.evento];
  return [
    a.donde === 'xfa' ? 'XFA' : sitio && t(sitio),
    a.nombre,
    a.pagina >= 0 && t('pdf.page.n', { n: nombreDePagina(a.pagina + 1) }),
    t(cuando ?? 'pdf.actions.doc.when.other'),
  ]
    .filter(Boolean)
    .join(' · ');
}
