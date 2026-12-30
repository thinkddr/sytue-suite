/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * De lo que hay guardado a una presentación con la que se puede trabajar: migra las animaciones
 * de antes y deja fuera lo mal formado, venga de un documento, de otra presentación que se
 * reutiliza o de un fichero convertido. El resto del editor solo ve lo que sale de aquí.
 */
import type { SlideSize, SlidesModel } from '../types';
import { migrateSlide } from './anim';
import { sanitizeConnectors } from './connector';
import { sanitizeLayouts } from './disenos';
import { sanitizePases } from './pases';
import { sanitizeSlidesProtection } from './proteger';
import { conSeccion, nombreDeSeccion } from './secciones';
import { con } from './estilo';
import { narracionDe } from './narracion';
import { sanitizeCustomThemes } from './temas';

/** Sanea el tamaño del lienzo (JSON ya parseado, frontera de confianza): preset
 *  válido y, en 'custom', ancho/alto finitos > 0 con unidad px/cm. Devuelve
 *  `undefined` para 16:9 y para lo inválido (por defecto 16:9; JSON limpio: «sin
 *  tamaño = 16:9»). Pura y exportada para bun test. */
export function sanitizeSlideSize(raw: unknown): SlideSize | undefined {
  if (!raw || typeof raw !== 'object') return undefined;
  const o = raw as Record<string, unknown>;
  if (o['preset'] === '4:3') return { preset: '4:3' };
  if (o['preset'] === 'custom') {
    const num = (v: unknown): number | null =>
      typeof v === 'number' && Number.isFinite(v) && v > 0 ? v : null;
    const w = num(o['w']);
    const h = num(o['h']);
    if (w === null || h === null) return undefined; // custom sin dimensiones = 16:9
    return { preset: 'custom', w, h, unit: o['unit'] === 'cm' ? 'cm' : 'px' };
  }
  return undefined; // '16:9' o desconocido = por defecto (sin campo)
}

/** La presentación de un JSON ya parseado; `null` si no lo es o no tiene diapositivas. */
export function sanearModelo(crudo: unknown): SlidesModel | null {
  const parsed = crudo as SlidesModel | null;
  if (
    !parsed ||
    !Array.isArray(parsed.slides) ||
    parsed.slides.length === 0 ||
    !parsed.slides.every((s) => s && Array.isArray(s.boxes))
  )
    return null;
  // Las animaciones (viejo `anim` único → secuencia `anims`, orden global renumerado) y los
  // conectores (tipo y anclas válidas).
  const next: SlidesModel = {
    ...parsed,
    slides: parsed.slides.map((s) => {
      const migrated = migrateSlide(s);
      const conns = sanitizeConnectors(s.connectors, new Set(migrated.boxes.map((b) => b.id)));
      const { connectors: _raw, ...rest } = migrated;
      const conVoz = con(rest, 'narration', narracionDe(rest));
      const lista = conSeccion(conVoz, nombreDeSeccion(rest.section));
      return conns.length > 0 ? { ...lista, connectors: conns } : lista;
    }),
  };
  const pases = sanitizePases(parsed.shows);
  if (pases.length > 0) next.shows = pases;
  else delete next.shows;
  const prot = sanitizeSlidesProtection(parsed.protect);
  if (prot) next.protect = prot;
  else delete next.protect;
  // Saneado del patrón: sin cajas válidas se descarta (doc viejo/corrupto).
  if (next.master && !Array.isArray(next.master.boxes)) delete next.master;
  // Temas propios y diseños: solo lo bien formado (frontera de confianza).
  const themes = sanitizeCustomThemes(next.themes);
  if (themes.length > 0) next.themes = themes;
  else delete next.themes;
  if (next.theme && next.theme.startsWith('custom-') && !themes.some((x) => x.id === next.theme))
    delete next.theme; // un tema propio que ya no existe
  if (next.master && next.master.layouts !== undefined)
    next.master = { ...next.master, layouts: sanitizeLayouts(next.master.layouts) };
  // Saneado del tamaño: preset válido o custom con dimensiones; si no, 16:9.
  const cleanSize = sanitizeSlideSize(next.size);
  if (cleanSize) next.size = cleanSize;
  else delete next.size;
  return next;
}
