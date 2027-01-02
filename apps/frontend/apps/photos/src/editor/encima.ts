/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se pone encima de la foto: formas y texto. La misma cuenta que `render/encima.go`.
 */
import { a8, clamp01, type RGB } from './color.js';
import type { Alfa } from './mascaras.js';
import { bilineal, desenfocar, planoDe } from './plano.js';
import type { Paso } from './receta.js';

/** El lado largo en el que se desenfoca una sombra, que es suave: a tamaño real no cabría. */
const LADO_SOMBRA = 1024;

const nada: Alfa = () => 0;

/**
 * Dónde se nota una forma o un texto, y su color si no es uno solo: el contorno y la sombra
 * van por debajo, y los tres se funden juntos con la foto.
 */
export function encimaDe(
  p: Paso,
  w: number,
  h: number,
): { donde: Alfa; pinta?: (c: RGB, b: RGB, x: number, y: number) => void } {
  const q = p.params!;
  const borde = q.borde ?? 0;
  const [dentro, contorno] = coberturaDe(p, w, h, borde * Math.max(w, h));
  if (borde === 0 && !q.sombra) return { donde: dentro };
  const capas = [
    { donde: q.sombra ? sombraDe(p, w, h) : nada, color: [q.rs ?? 0, q.gs ?? 0, q.bs ?? 0] },
    { donde: contorno, color: [q.rb ?? 0, q.gb ?? 0, q.bb ?? 0] },
    { donde: dentro, color: [q.r!, q.g!, q.b!] },
  ];
  return {
    donde: (c, x, y) => 1 - capas.reduce((deja, k) => deja * (1 - k.donde(c, x, y)), 1),
    pinta(c, _, x, y) {
      let r = 0;
      let g = 0;
      let b = 0;
      let total = 0;
      for (const k of capas) {
        const a = k.donde(c, x, y);
        r += (k.color[0]! - r) * a;
        g += (k.color[1]! - g) * a;
        b += (k.color[2]! - b) * a;
        total += (1 - total) * a;
      }
      const z = Math.max(total, 1e-6);
      c[0] = r / z;
      c[1] = g / z;
      c[2] = b / z;
    },
  };
}

function sombraDe(p: Paso, w: number, h: number): Alfa {
  const q = p.params!;
  const k = Math.min(1, LADO_SOMBRA / Math.max(w, h));
  const sw = Math.max(1, Math.round(w * k));
  const sh = Math.max(1, Math.round(h * k));
  const lado = Math.max(sw, sh);
  const [a, b] = coberturaDe(p, sw, sh, (q.borde ?? 0) * lado);
  const cero: RGB = [0, 0, 0];
  const nitida = planoDe(sw, sh);
  for (let y = 0; y < sh; y += 1)
    for (let x = 0; x < sw; x += 1)
      nitida.data[4 * (y * sw + x)] = a8(Math.max(a(cero, x, y), b(cero, x, y)));
  const plano = desenfocar(nitida, ((q.sombraradio ?? 0) / 2) * lado);
  const giro = ((q.sombraangulo ?? 0) * Math.PI) / 180;
  const dx = (q.sombradistancia ?? 0) * lado * Math.cos(giro);
  const dy = (q.sombradistancia ?? 0) * lado * Math.sin(giro);
  const m = [0, 0, 0, 0];
  return (_, x, y) => {
    const u = ((x + 0.5) * sw) / w - dx;
    const v = ((y + 0.5) * sh) / h - dy;
    if (u < 0 || v < 0 || u > sw || v > sh) return 0;
    bilineal(plano, u - 0.5, v - 0.5, m);
    return (m[0]! / 255) * q.sombra!;
  };
}

/** Lo que ocupa una forma o un texto y lo que ocupa con `borde` píxeles más por cada lado. */
function coberturaDe(p: Paso, w: number, h: number, borde: number): [Alfa, Alfa] {
  if (p.tipo === 'texto') return [textoDe(p, w, h, 0), borde > 0 ? textoDe(p, w, h, borde) : nada];
  const d = formaDe(p, w, h);
  return [
    (_, x, y) => clamp01(0.5 - d(x + 0.5, y + 0.5)),
    borde > 0 ? (_, x, y) => clamp01(0.5 + borde - d(x + 0.5, y + 0.5)) : nada,
  ];
}

/** A cuántos píxeles queda un punto del borde de una forma; dentro, negativos. */
function formaDe(p: Paso, w: number, h: number): (x: number, y: number) => number {
  const q = p.params!;
  const x0 = q.x! * w;
  const y0 = q.y! * h;
  const dx = q.ancho! * w;
  const dy = q.alto! * h;
  const medio = (q.grosor! * Math.max(w, h)) / 2;
  if (q.figura! >= 2) {
    const m = Math.max(medio, 0.5);
    const largo = Math.max(Math.hypot(dx, dy), 1e-6);
    const [ux, uy] = [dx / largo, dy / largo];
    const punta = Math.min(largo, 8 * m);
    const [x1, y1] = [x0 + dx, y0 + dy];
    const [bx, by] = [x1 - ux * punta, y1 - uy * punta];
    return (x, y) => {
      let d = aSegmento(x, y, x0, y0, x1, y1);
      if (q.figura === 3) {
        d = Math.min(
          d,
          aSegmento(x, y, x1, y1, bx - uy * punta * 0.6, by + ux * punta * 0.6),
          aSegmento(x, y, x1, y1, bx + uy * punta * 0.6, by - ux * punta * 0.6),
        );
      }
      return d - m;
    };
  }
  const [cx, cy] = [x0 + dx / 2, y0 + dy / 2];
  const ax = Math.max(Math.abs(dx) / 2, 0.5);
  const ay = Math.max(Math.abs(dy) / 2, 0.5);
  const distancia =
    q.figura === 0
      ? (x: number, y: number) => {
          const ex = Math.abs(x - cx) - ax;
          const ey = Math.abs(y - cy) - ay;
          return Math.hypot(Math.max(ex, 0), Math.max(ey, 0)) + Math.min(Math.max(ex, ey), 0);
        }
      : (x: number, y: number) => {
          const ex = (x - cx) / ax;
          const ey = (y - cy) / ay;
          const k0 = Math.hypot(ex, ey);
          const k1 = Math.hypot(ex / ax, ey / ay);
          return k1 < 1e-9 ? -Math.min(ax, ay) : (k0 * (k0 - 1)) / k1;
        };
  // Con grosor es hueca, por dentro.
  return medio > 0 ? (x, y) => Math.abs(distancia(x, y) + medio) - medio : distancia;
}

function aSegmento(x: number, y: number, x0: number, y0: number, x1: number, y1: number): number {
  const dx = x1 - x0;
  const dy = y1 - y0;
  const l = dx * dx + dy * dy;
  const s = l > 0 ? clamp01(((x - x0) * dx + (y - y0) * dy) / l) : 0;
  return Math.hypot(x - x0 - s * dx, y - y0 - s * dy);
}

/**
 * Las letras del texto, en el orden del parámetro `fuente`: las tres de la suite, que son
 * las que el servicio lleva dentro. Con las del sistema de cada uno, lo exportado no
 * ocuparía lo que se vio.
 */
export const LETRAS = [
  { nombre: 'IBM Plex Sans', css: (px: number) => `600 ${px}px "IBM Plex Sans Variable"` },
  { nombre: 'Figtree', css: (px: number) => `700 ${px}px "Figtree Variable"` },
  { nombre: 'JetBrains Mono', css: (px: number) => `400 ${px}px "JetBrains Mono Variable"` },
] as const;

/** Trae la letra de un texto antes de pintarlo: el lienzo no la espera. */
export async function cargarLetra(p: Paso): Promise<void> {
  if (p.tipo !== 'texto' || typeof document === 'undefined' || !('fonts' in document)) return;
  await document.fonts.load(LETRAS[p.params?.fuente ?? 0]!.css(40), p.texto ?? '');
}

const INTERLINEA = 1.2;
const SUBIDA = 0.95;

/** Las líneas de un texto, letra a letra con su ancho, con un cuerpo de `cuerpo` píxeles. */
function lineasDe(ctx: CanvasRenderingContext2D, p: Paso, cuerpo: number) {
  // Los anchos, medidos grandes: a tamaño pequeño el navegador los redondea a píxeles.
  ctx.font = (LETRAS[p.params!.fuente!] ?? LETRAS[0]).css(1000);
  return (p.texto ?? '')
    .split('\n')
    .map((l) => Array.from(l, (x) => ({ x, ancho: (ctx.measureText(x).width / 1000) * cuerpo })));
}
const anchoDe = (l: readonly { ancho: number }[]): number => l.reduce((s, x) => s + x.ancho, 0);

/** Lo que ocupa el texto en un marco de `h` píxeles de alto. */
export function medidaDelTexto(p: Paso, h: number): { ancho: number; alto: number } {
  const cuerpo = p.params!.tamanyo! * h;
  const ctx = document.createElement('canvas').getContext('2d');
  const lineas = ctx ? lineasDe(ctx, p, cuerpo) : [];
  return {
    ancho: Math.max(cuerpo / 2, ...lineas.map(anchoDe)),
    alto: Math.max(1, lineas.length) * INTERLINEA * cuerpo,
  };
}

/**
 * El texto, centrado en (x, y). Letra a letra y sin ajuste entre parejas: el servicio las
 * coloca sumando sus anchos, y así aquí caen en el mismo sitio. Con `borde`, su contorno:
 * repasadas con un lápiz redondo de esos píxeles por cada lado.
 */
function textoDe(p: Paso, w: number, h: number, borde: number): Alfa {
  const q = p.params!;
  const c = document.createElement('canvas');
  c.width = w;
  c.height = h;
  const ctx = c.getContext('2d', { willReadFrequently: true })!;
  const cuerpo = q.tamanyo! * h;
  const lineas = lineasDe(ctx, p, cuerpo);
  ctx.font = (LETRAS[q.fuente!] ?? LETRAS[0]).css(cuerpo);
  ctx.lineJoin = 'round';
  ctx.lineCap = 'round';
  ctx.lineWidth = 2 * borde;
  ctx.translate(q.x! * w, q.y! * h);
  ctx.rotate((q.angulo! * Math.PI) / 180);
  for (const [i, l] of lineas.entries()) {
    let x = -anchoDe(l) / 2;
    const y = (i * INTERLINEA + SUBIDA - (lineas.length * INTERLINEA) / 2) * cuerpo;
    for (const g of l) {
      if (borde > 0) ctx.strokeText(g.x, x, y);
      else ctx.fillText(g.x, x, y);
      x += g.ancho;
    }
  }
  const { data } = ctx.getImageData(0, 0, w, h);
  return (_, x, y) => data[4 * (y * w + x) + 3]! / 255;
}
