/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que puede salir mal en una imprenta, como lo dice el motor (`pdfimprenta.go`), y cómo se
 * cuenta. La copia que se le manda sigue PDF/X-4, y nada la valida: no se promete.
 */
import type { DocsKey, DocsT } from '../i18n';
import type { Zona } from './censurarBusqueda';

/** Lo que se pide al comprobar; lo que falta lo pone el motor. */
export interface OpcionesDeImprenta {
  condicion?: string | undefined;
  ppp?: number | undefined;
  ppplinea?: number | undefined;
  /** En milímetros, como el margen. */
  sangre?: number | undefined;
  margen?: number | undefined;
  /** En tanto por ciento, sumadas todas. */
  tinta?: number | undefined;
}

export type Limite = Exclude<keyof OpcionesDeImprenta, 'condicion'>;

export interface SitioDeImprenta {
  /** Desde cero, o -1 si es de todo el documento. */
  pagina: number;
  rect?: Zona | undefined;
  detalle?: string | undefined;
  valor?: number | undefined;
}

export interface ProblemaDeImprenta {
  codigo: string;
  nivel: 'error' | 'aviso' | 'nota';
  /** Puede ser más que los sitios. */
  veces: number;
  sitios?: SitioDeImprenta[] | undefined;
}

export interface InformeDeImprenta {
  declara?: string | undefined;
  condicion?: string | undefined;
  paginas: number;
  limites: Record<Limite, number>;
  /** En milímetros. */
  ancho: number;
  alto: number;
  tintas: { nombre: string; plana?: boolean; color?: string; paginas: number }[] | null;
  problemas: ProblemaDeImprenta[] | null;
}

/** Para qué papel se prepara, en el orden en que se ofrece. */
export const CONDICIONES: readonly (readonly [id: string, clave: DocsKey])[] = [
  ['fogra39', 'pdf.press.paper.coated'],
  ['fogra47', 'pdf.press.paper.uncoated'],
  ['ifra26', 'pdf.press.paper.news'],
];

export const LIMITES: readonly {
  id: Limite;
  clave: DocsKey;
  min: number;
  max: number;
  paso: number;
}[] = [
  { id: 'ppp', clave: 'pdf.press.limit.photo', min: 1, max: 2400, paso: 1 },
  { id: 'ppplinea', clave: 'pdf.press.limit.line', min: 1, max: 2400, paso: 1 },
  { id: 'sangre', clave: 'pdf.press.bleed', min: 0.5, max: 50, paso: 0.5 },
  { id: 'margen', clave: 'pdf.press.limit.margin', min: 0.5, max: 50, paso: 0.5 },
  { id: 'tinta', clave: 'pdf.press.limit.ink', min: 1, max: 400, paso: 1 },
];

const PROBLEMAS: Readonly<Record<string, DocsKey>> = {
  cifrado: 'pdf.archive.encrypted',
  paginaIlegible: 'pdf.press.unreadable',
  fuenteSinIncrustar: 'pdf.archive.fontNotEmbedded',
  letraParecida: 'pdf.archive.fontLookalike',
  imagenBorrosa: 'pdf.press.blurry',
  imagenJusta: 'pdf.press.soft',
  colorDePantalla: 'pdf.press.screenColor',
  tintaExcesiva: 'pdf.press.tooMuchInk',
  rayaFina: 'pdf.press.thinLine',
  letraEnVariasTintas: 'pdf.press.smallText',
  blancoSobreimpreso: 'pdf.press.whiteOverprint',
  sinCorte: 'pdf.press.noTrim',
  sinSangre: 'pdf.press.noBleed',
  cercaDelCorte: 'pdf.press.nearTrim',
  otroTamano: 'pdf.press.otherSize',
  curvas: 'pdf.press.curves',
  transparencia: 'pdf.press.transparency',
  comentarios: 'pdf.press.hasComments',
  campos: 'pdf.press.hasFields',
  sinIntencion: 'pdf.press.noIntent',
};

/** Uno que esta versión no conoce no se enseña con su código. */
export const claveDeProblema = (codigo: string): DocsKey =>
  PROBLEMAS[codigo] ?? 'pdf.archive.other';

const QUE_ES: Readonly<Record<string, DocsKey>> = {
  texto: 'drawing.prop.text',
  imagen: 'group.image',
  forma: 'shape.generic',
  degradado: 'pdf.objects.shading',
};

/** Lo que se dice de un sitio detrás de su página: qué es y cuánto. */
export function detalleDe(codigo: string, s: SitioDeImprenta, t: DocsT, locale: string): string {
  const n = (max: number) =>
    new Intl.NumberFormat(locale, { maximumFractionDigits: max }).format(s.valor ?? 0);
  const cuanto = !s.valor
    ? ''
    : codigo.startsWith('imagen')
      ? t('pdf.press.dpi', { n: n(0) })
      : codigo === 'tintaExcesiva'
        ? new Intl.NumberFormat(locale, { style: 'percent' }).format(s.valor / 100)
        : codigo === 'rayaFina' || codigo === 'letraEnVariasTintas'
          ? `${n(2)} pt`
          : '';
  const que = QUE_ES[s.detalle ?? ''];
  return [que ? t(que) : s.detalle, cuanto].filter(Boolean).join(' · ');
}

/** Las cuatro de siempre, que el motor da sin color. */
export const DE_PROCESO: Readonly<Record<string, readonly [clave: DocsKey, color: string]>> = {
  Cyan: ['pdf.press.ink.cyan', '#00aeef'],
  Magenta: ['pdf.press.ink.magenta', '#ec008c'],
  Yellow: ['pdf.press.ink.yellow', '#fff200'],
  Black: ['pdf.press.ink.black', '#231f20'],
};
