/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cómo pide abrirse un documento (`pdfvistainicial.go`) y lo que hace el estudio con ello.
 * Lo que no sabe hacer —una sola página cada vez, esconder el panel— se queda como estaba.
 * Fyne: `apertura.go`.
 */
import type { PanelActivo } from './Paneles';
import { acotarZoom, zoomDe, type Ajuste } from './visor';

export interface VistaInicial {
  /** 0-based. */
  pagina: number;
  /** «pagina», «ancho» o un tanto por ciento. */
  zoom?: string;
  disposicion?: string;
  panel?: string;
  /** La ventana enseña el título del documento, no el nombre del fichero. */
  titulo?: boolean;
  /** Al abrirse hace algo que no es ir a una página. No se dice qué, ni se hace. */
  otra_accion?: boolean;
}

export interface ComoSeAbre {
  ajuste?: Ajuste;
  zoom?: number;
  dosPaginas?: boolean;
  panel?: PanelActivo;
}

const PANELES: Record<string, PanelActivo> = {
  marcadores: 'indice',
  miniaturas: 'miniaturas',
  adjuntos: 'adjuntos',
  capas: 'editar',
};

/** `recordado`: ya se había leído, y el zoom es el que se dejó. */
export function comoSeAbre(v: VistaInicial | undefined, recordado: boolean): ComoSeAbre {
  if (!v) return {};
  const out: ComoSeAbre = {};
  const panel = PANELES[v.panel ?? ''];
  if (panel) out.panel = panel;
  if (v.disposicion?.startsWith('dos')) out.dosPaginas = true;
  if (recordado || !v.zoom) return out;
  if (v.zoom === 'pagina' || v.zoom === 'ancho') return { ...out, ajuste: v.zoom };
  return { ...out, ajuste: 'libre', zoom: acotarZoom(zoomDe(Number(v.zoom))) };
}
