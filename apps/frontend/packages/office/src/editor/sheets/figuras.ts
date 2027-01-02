/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las figuras de una hoja: imágenes, formas y cuadros de texto (`SheetData.figures`). El
 * aspecto es el de una caja de Diapos y sale de las mismas reglas (slides/estilo.ts); aquí va
 * lo propio de la hoja, que mide en px. La app nativa tiene el gemelo en
 * `apps/fyne/calcus/figuras.go`, con los vectores de `calcus-funciones.json` (`figuras`).
 */
import {
  bordesSuaves,
  cajaDeForma,
  colorMedio,
  sanearCorreccion,
  sanearDegradado,
  sanearBisel,
  sanearInterior,
  sanearReflejo,
  sanearResplandor,
  soloLineas,
} from '@sytue/escena';
import { formaDe } from '../formas';
import { SHAPE_FILL } from '../slides/caja';
import { enlaceWeb, grosorDe, grosorDeSerie, recorteDe, trazoDe } from '../slides/estilo';
import { normalizarGiro } from '../slides/girar';
import { contrastRatio } from '../slides/temas';
import { altDe } from '../slides/textoAlt';
import type { SheetFigure, SlideShape } from '../types';
import { CHART_POS_MAX, isHexColor } from './format';

/** Topes del lado de una figura, en px de la hoja. */
export const FIGURA_MIN = 8;
export const FIGURA_MAX = 4000;
export const MAX_TEXTO_FIGURA = 4000;
/** Letra de serie del texto de una forma, y las que ofrece el panel. */
export const LETRA_FIGURA = 14;
export const LETRAS_FIGURA: readonly number[] = [10, 12, 14, 16, 18, 20, 24, 28, 36, 48, 72];
/** Aire entre el borde de la forma y su texto. */
export const AIRE_FIGURA = 6;
/** Lo que se mueve o crece con cada flecha. */
export const PASO_FIGURA = 10;

const acotar = (n: number, lo: number, hi: number): number => Math.min(hi, Math.max(lo, n));
const num = (v: unknown): v is number => typeof v === 'number' && Number.isFinite(v);
/** Solo imágenes metidas en el libro: una dirección avisaría a su servidor de quién la abre. */
const IMAGEN_PROPIA = /^data:image\/(?:png|jpe?g|gif|webp|svg\+xml|bmp)[;,]/i;

export const posicionFigura = (n: number): number => acotar(Math.round(n), 0, CHART_POS_MAX);
export const ladoFigura = (n: number): number => acotar(Math.round(n), FIGURA_MIN, FIGURA_MAX);

export const esLinea = (f: Pick<SheetFigure, 'shape'>): boolean =>
  f.shape === 'line' || f.shape === 'arrow';

/** Figura saneada desde datos no confiables (persistencia u orden); null si no vale. */
export function sanitizeFigure(raw: unknown): SheetFigure | null {
  if (!raw || typeof raw !== 'object') return null;
  const f = raw as Partial<SheetFigure>;
  const imagen = f.kind === 'image';
  if (imagen ? typeof f.src !== 'string' || !IMAGEN_PROPIA.test(f.src) : f.kind !== 'shape')
    return null;
  if (!imagen && !formaDe(f.shape)) return null;
  if (!num(f.w) || !num(f.h)) return null;
  const out: SheetFigure = {
    id: typeof f.id === 'string' && f.id !== '' ? f.id : crypto.randomUUID(),
    kind: imagen ? 'image' : 'shape',
    x: num(f.x) ? posicionFigura(f.x) : 0,
    y: num(f.y) ? posicionFigura(f.y) : 0,
    w: ladoFigura(f.w),
    h: ladoFigura(f.h),
  };
  const alt = altDe({ alt: f.alt } as { alt: string });
  if (alt !== '') out.alt = alt;
  const rot = normalizarGiro(f.rot);
  if (rot !== undefined) out.rot = rot;
  if (f.flipH === true) out.flipH = true;
  if (f.flipV === true) out.flipV = true;
  if (num(f.opacity) && f.opacity < 1) out.opacity = acotar(f.opacity, 0, 1);
  if (f.shadow === true) out.shadow = true;
  const glow = sanearResplandor(f.glow);
  if (glow) out.glow = glow;
  const soft = bordesSuaves(f.soft);
  if (soft !== undefined) out.soft = soft;
  const reflect = sanearReflejo(f.reflect);
  if (reflect) out.reflect = reflect;
  const inner = sanearInterior(f.inner);
  if (inner) out.inner = inner;
  const bevel = sanearBisel(f.bevel);
  if (bevel) out.bevel = bevel;
  const link = enlaceWeb(f.link);
  if (link !== undefined) out.link = link;
  if (imagen) {
    out.src = f.src!;
    const crop = recorteDe({ crop: f.crop! });
    if (crop) out.crop = crop;
    const tone = sanearCorreccion(f.tone);
    if (tone) out.tone = tone;
    return out;
  }
  out.shape = f.shape!;
  if (f.fill === 'transparent' || (typeof f.fill === 'string' && isHexColor(f.fill)))
    out.fill = f.fill;
  const degradado = sanearDegradado(f.fill);
  if (degradado) out.fill = degradado;
  if (f.stroke === 'transparent' || (typeof f.stroke === 'string' && isHexColor(f.stroke)))
    out.stroke = f.stroke;
  const serie = grosorDeSerie(f.shape);
  const grosor = grosorDe(f.strokeWidth, serie);
  if (grosor !== serie) out.strokeWidth = grosor;
  const dash = trazoDe(f.dash);
  if (dash) out.dash = dash;
  if (esLinea(out)) return out; // una línea no lleva texto
  const texto =
    typeof f.text === 'string'
      ? Array.from(f.text.replace(/\r\n?/g, '\n')).slice(0, MAX_TEXTO_FIGURA).join('')
      : '';
  if (texto.trim() !== '') out.text = texto;
  if (num(f.size) && Math.round(f.size) !== LETRA_FIGURA)
    out.size = acotar(Math.round(f.size), 6, 96);
  if (f.bold === true) out.bold = true;
  if (typeof f.color === 'string' && isHexColor(f.color)) out.color = f.color;
  if (f.align === 'left' || f.align === 'right') out.align = f.align;
  if (f.valign === 'top' || f.valign === 'bottom') out.valign = f.valign;
  return out;
}

/** Lo más abajo que llega, girada como esté. */
export function pieDeFigura(f: Pick<SheetFigure, 'y' | 'w' | 'h' | 'rot'>): number {
  const a = ((f.rot ?? 0) * Math.PI) / 180;
  return f.y + (f.h + f.w * Math.abs(Math.sin(a)) + f.h * Math.abs(Math.cos(a))) / 2;
}

/** Tinta del texto de una forma: la suya o, de blanco y negro, la que más se lee. */
export function tintaDe(f: Pick<SheetFigure, 'fill' | 'color'>): string {
  if (f.color) return f.color;
  const fondo = colorMedio(f.fill ?? SHAPE_FILL);
  if (fondo === 'transparent') return '#0A0A0A';
  return contrastRatio('#FFFFFF', fondo) >= contrastRatio('#0A0A0A', fondo) ? '#FFFFFF' : '#0A0A0A';
}

/** Lo que mide una imagen al insertarla: su tamaño, reducida si no cabe en 480 × 360. */
export function medidasImagen(nw: number, nh: number): { w: number; h: number } {
  const k = Math.min(1, 480 / Math.max(1, nw), 360 / Math.max(1, nh));
  return { w: ladoFigura(nw * k), h: ladoFigura(nh * k) };
}

/** Una forma recién puesta en (x, y); `text` es el cuadro de texto: blanco, con borde fino. */
export function nuevaForma(que: SlideShape | 'text', x: number, y: number): SheetFigure {
  const id = crypto.randomUUID();
  if (que === 'text')
    return {
      id,
      kind: 'shape',
      shape: 'rect',
      x,
      y,
      w: 200,
      h: 80,
      fill: '#FFFFFF',
      stroke: '#94A3B8',
      strokeWidth: 1,
      align: 'left',
      valign: 'top',
    };
  const linea = que === 'line' || que === 'arrow';
  const { w, h } = cajaDeForma(que, 160, linea ? 24 : 96);
  return {
    id,
    kind: 'shape',
    shape: que,
    x,
    y,
    w: ladoFigura(w),
    h: ladoFigura(h),
    ...(soloLineas(que) && { fill: 'transparent' }),
  };
}

/** Un cambio de una figura: las claves con `undefined` se quitan. */
export type CambioFigura = { [K in keyof SheetFigure]?: SheetFigure[K] | undefined };

/** La lista con la figura `id` cambiada por `cambio` y saneada; si no vale, como estaba. */
export function conFigura(
  lista: readonly SheetFigure[],
  id: string,
  cambio: CambioFigura,
): SheetFigure[] {
  return lista.map((f) => (f.id === id ? (sanitizeFigure({ ...f, ...cambio }) ?? f) : f));
}
