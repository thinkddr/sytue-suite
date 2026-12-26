/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * En qué orden salen los comentarios en su panel y cuáles, sin la pantalla. Se ordenan y se
 * filtran HILOS: una respuesta va donde su comentario. Fyne: `listacomentarios.go`, y los dos
 * recorren `test/vectores/certipdf-comentarios.json`.
 */
import { contiene, formatDate, plegar, type Locale } from '@sytue/i18n';
import type { DocsKey, DocsT } from '../i18n';
import { hilosDe, rgbAColor, type AnotacionLeida } from './api';
import { COLORES } from './comentarios';
import { claveDeTipo } from './tipos';

export type OrdenDeComentarios = 'pagina' | 'autor' | 'fecha' | 'tipo' | 'estado' | 'color';

/** Lo que se puede elegir en «Ordenar por», con su nombre. */
export const ORDENES: [OrdenDeComentarios, DocsKey][] = [
  ['pagina', 'pdf.outline.pageLabel'],
  ['autor', 'pdf.meta.field.author'],
  ['fecha', 'pdf.report.date'],
  ['tipo', 'pdf.field.type'],
  ['estado', 'pdf.comments.state.label'],
  ['color', 'palette.colorLabel'],
];

/** Los que tienen su lista en «Filtros». */
export const CON_FILTRO = ['autor', 'tipo', 'estado', 'color'] as const;

/** Las decisiones de una revisión, en el orden en que se ofrecen. */
export const ESTADOS = ['None', 'Accepted', 'Rejected', 'Cancelled', 'Completed'] as const;

/** Además del estado de todos, la marca de visto de quien mira. */
export const VISTOS = { visto: 'pdf.comments.seen', sinver: 'pdf.comments.unseen' } as const;

/** De un `filtro` cuenta lo que diga algo; de lo elegido, la clave de su grupo. */
export type FiltroDeComentarios = {
  texto?: string;
  soloAbiertos?: boolean;
} & Partial<Record<(typeof CON_FILTRO)[number], string>>;

export interface GrupoDeComentarios {
  clave: string;
  /** Vacío, no lleva: por páginas, cada comentario ya dice la suya. */
  titulo: string;
  de: number[];
}

/** El día de quien mira, desde 1970 y sin horas; sin fecha, detrás de todos. */
function dia(cuando: string | undefined): Date | undefined {
  const f = cuando ? new Date(cuando) : undefined;
  return f && !Number.isNaN(f.getTime())
    ? new Date(f.getFullYear(), f.getMonth(), f.getDate())
    : undefined;
}

/** A qué grupo va: su clave, su título y lo que va delante del título al ordenarlos. */
function grupoDe(
  a: AnotacionLeida,
  por: OrdenDeComentarios,
  t: DocsT,
  locale: Locale,
): [clave: string, titulo: string, orden: number] {
  switch (por) {
    case 'pagina':
      return ['', '', 0];
    case 'autor': {
      const autor = a.autor?.trim() ?? '';
      return [autor, autor || t('pdf.comments.anonymous'), autor ? 0 : 1];
    }
    case 'fecha': {
      const d = dia(a.cuando);
      return d
        ? [`${d.getTime()}`, formatDate(locale, d), -d.getTime()]
        : ['', t('pdf.report.noDate'), Infinity];
    }
    case 'tipo':
      return [claveDeTipo(a.tipo), t(claveDeTipo(a.tipo)), 0];
    case 'estado': {
      const e = a.estado ?? 'None';
      return [e, t(`pdf.comments.state.${e}`), ESTADOS.indexOf(e)];
    }
    case 'color': {
      const color = rgbAColor(a.color);
      const suyo = COLORES.findIndex((c) => c.valor === color);
      return suyo < 0 ? [color, color, COLORES.length] : [color, t(COLORES[suyo]!.clave), suyo];
    }
  }
}

/** Esos comentarios por grupos, y dentro de cada uno en el orden del documento; por fechas, de
 * lo último a lo primero. */
export function agruparComentarios(
  anots: readonly AnotacionLeida[],
  cuales: readonly number[],
  por: OrdenDeComentarios,
  t: DocsT,
  locale: Locale,
): GrupoDeComentarios[] {
  const hora = (i: number) => (por === 'fecha' ? -Date.parse(anots[i]!.cuando ?? '') || 0 : 0);
  const grupos = new Map<string, GrupoDeComentarios & { orden: number }>();
  for (const i of cuales) {
    const [clave, titulo, orden] = grupoDe(anots[i]!, por, t, locale);
    const suyo = grupos.get(clave) ?? { clave, titulo, orden, de: [] };
    grupos.set(clave, suyo);
    suyo.de.push(i);
  }
  const antes = (a: string, b: string) => (a < b ? -1 : a > b ? 1 : 0);
  return [...grupos.values()]
    .sort((a, b) => a.orden - b.orden || antes(plegar(a.titulo), plegar(b.titulo)))
    .map(({ clave, titulo, de }) => ({
      clave,
      titulo,
      de: de.sort((a, b) => hora(a) - hora(b)),
    }));
}

/** Los que abren un hilo. */
export const abrenHilo = (anots: readonly AnotacionLeida[]): number[] =>
  anots.flatMap((a, i) => (a.respuesta_a === undefined ? [i] : []));

/** Lo que se dice en cada hilo además de su comentario: las respuestas, y los agrupados con él que
 * dicen algo distinto. */
export function dichoEnElHilo(anots: readonly AnotacionLeida[]): Map<number, number[]> {
  const hilos = hilosDe(anots);
  const out = new Map<number, number[]>();
  for (const [i, a] of anots.entries()) {
    const de = hilos[i]!;
    if (de === i || (a.grupo && (!a.texto || a.texto === anots[de]!.texto))) continue;
    out.set(de, [...(out.get(de) ?? []), i]);
  }
  return out;
}

/**
 * Los hilos que se ven con ese filtro. El texto y la persona se buscan en todo el hilo —si no,
 * buscar una palabra escondería dónde se dijo—; lo demás es del comentario que lo abre: resuelto
 * lo está el hilo, no cada una de sus respuestas.
 */
export function hilosVisibles(
  anots: readonly AnotacionLeida[],
  filtro: FiltroDeComentarios,
  yo: string,
): number[] {
  const dicho = dichoEnElHilo(anots);
  const q = (filtro.texto ?? '').trim();
  return abrenHilo(anots).filter((i) => {
    const a = anots[i]!;
    const hilo = [a, ...(dicho.get(i) ?? []).map((j) => anots[j]!)];
    const estado = a.estado ?? 'None';
    const visto = a.visto_por?.includes(yo) ? 'visto' : 'sinver';
    return (
      !(filtro.soloAbiertos && (estado === 'Accepted' || estado === 'Completed')) &&
      hilo.some((x) => contiene(x.texto ?? '', q) || contiene(x.autor ?? '', q)) &&
      (filtro.autor === undefined || hilo.some((x) => (x.autor?.trim() ?? '') === filtro.autor)) &&
      (filtro.tipo === undefined || claveDeTipo(a.tipo) === filtro.tipo) &&
      (filtro.estado === undefined || filtro.estado === estado || filtro.estado === visto) &&
      (filtro.color === undefined || rgbAColor(a.color) === filtro.color)
    );
  });
}
