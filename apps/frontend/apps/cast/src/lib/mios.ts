/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Ordenar y filtrar «Mis vídeos», sobre lo que ya se ha cargado (el servicio los da por
 * fecha y a páginas). La pareja nativa es `apps/fyne/apps/cast/mios.go`, con los mismos
 * casos (`testdata/mios.json`).
 */
import type { Estado, Video, Visibilidad } from './tipos.js';

export const ORDENES = ['recientes', 'antiguos', 'titulo', 'vistas', 'duracion'] as const;
export type OrdenDeVideos = (typeof ORDENES)[number];

export interface Filtro {
  orden: OrdenDeVideos;
  /** Vacío, todos. */
  estado: Estado | '';
  visibilidad: Visibilidad | '';
}

export const SIN_FILTRO: Filtro = { orden: 'recientes', estado: '', visibilidad: '' };

type Ordenable = Pick<
  Video,
  'title' | 'views' | 'duration_ms' | 'status' | 'visibility' | 'published_at' | 'created_at'
>;

const fecha = (v: Ordenable): number => Date.parse(v.published_at ?? v.created_at) || 0;

export function ordenarVideos<V extends Ordenable>(
  videos: readonly V[],
  f: Filtro,
  locale: string,
): V[] {
  const cotejo = new Intl.Collator(locale, { numeric: true, sensitivity: 'base' });
  const por: Record<OrdenDeVideos, (a: V, b: V) => number> = {
    recientes: (a, b) => fecha(b) - fecha(a),
    antiguos: (a, b) => fecha(a) - fecha(b),
    titulo: (a, b) => cotejo.compare(a.title, b.title),
    vistas: (a, b) => b.views - a.views,
    duracion: (a, b) => (b.duration_ms ?? 0) - (a.duration_ms ?? 0),
  };
  return videos
    .filter(
      (v) =>
        (!f.estado || v.status === f.estado) && (!f.visibilidad || v.visibility === f.visibilidad),
    )
    .sort(por[f.orden]);
}
