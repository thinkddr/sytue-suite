/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Escribir un texto encima de donde está pintado: con qué letra, dónde cae cada renglón y qué
 * letras del dibujo hay que esconder mientras tanto.
 *
 * El navegador no tiene la fuente del PDF, así que se escribe con una de su clase, y se separa
 * o se junta hasta que mide lo mismo: los renglones se parten entonces por donde los parte el
 * motor. Lo que mide se sabe por el texto que se selecciona, que el motor pone encima del
 * dibujo palabra a palabra (`pdfsvgseleccion.go`).
 */
import { rectEnSVG, type Pagina } from './api';
import {
  BAJO_LA_BASE,
  cuantos,
  letrasEn,
  SOBRE_LA_BASE,
  tramosDe,
  type Letra,
  type TextoDePagina,
} from './textosDePagina';

type Punto = readonly [number, number];
type Matriz = readonly [number, number, number, number, number, number];

/** El sitio de un bloque en el SVG de la página: su esquina de arriba a la izquierda y su rumbo. */
export interface Sitio {
  x: number;
  y: number;
  ancho: number;
  alto: number;
  cos: number;
  sen: number;
}

export function sitioDe(pagina: Pagina, b: TextoDePagina): Sitio {
  const c = rectEnSVG(pagina, b.rect);
  const g = ((b.giro ?? 0) * Math.PI) / 180;
  const [cos, sen] = [Math.cos(g), Math.sin(g)];
  const [w, h] = [b.ancho / 2, b.alto / 2];
  // La caja derecha tiene el mismo centro que la que ocupa en la hoja; la de un texto nuevo sin
  // anchura empieza donde se pulsó.
  return {
    x: c.x + c.ancho / 2 - w * cos + h * sen,
    y: c.y + c.alto / 2 - w * sen - h * cos,
    ancho: b.ancho,
    alto: b.alto,
    cos,
    sen,
  };
}

/** Un punto de la hoja, a lo largo del renglón y hacia abajo desde la esquina del bloque. */
const enElBloque = (s: Sitio, x: number, y: number): [number, number] => [
  (x - s.x) * s.cos + (y - s.y) * s.sen,
  (y - s.y) * s.cos - (x - s.x) * s.sen,
];

/** Y al revés. */
export const enLaHoja = (s: Sitio, a: number, b: number): [number, number] => [
  s.x + a * s.cos - b * s.sen,
  s.y + a * s.sen + b * s.cos,
];

/** Lo que queda de hoja a lo largo del renglón, como lo cuenta el motor (`hastaElBorde`). */
export function hastaElBorde(pagina: Pagina, s: Sitio, tamano: number): number {
  let queda = Infinity;
  for (const [rumbo, en, fin] of [
    [s.cos, s.x, pagina.ancho],
    [s.sen, s.y, pagina.alto],
  ] as const) {
    if (rumbo > 1e-9) queda = Math.min(queda, (fin - en) / rumbo);
    if (rumbo < -1e-9) queda = Math.min(queda, -en / rumbo);
  }
  queda -= tamano / 2;
  return queda < 4 * tamano ? Infinity : queda;
}

/** Lo que hay de más entre todos sus párrafos, en puntos. */
export const entreSusParrafos = (b: TextoDePagina): number =>
  (b.entre_parrafos ?? 0) * (b.texto.split('\n').length - 1);

/** Cuántos renglones tiene pintados. */
export const renglonesDe = (b: TextoDePagina): number =>
  Math.max(
    1,
    Math.round(
      (b.alto - (SOBRE_LA_BASE + BAJO_LA_BASE) * b.tamano - entreSusParrafos(b)) / b.interlineado,
    ) + 1,
  );

/**
 * Ningún renglón se parte solo: al escribir crece hasta el borde de la hoja, como en el motor,
 * en vez de repartirse en lo que ocupa.
 */
export const vaSuelto = (b: TextoDePagina): boolean =>
  b.alinear !== 'justificado' &&
  (b.id === ''
    ? b.ancho === 0 && b.alinear === 'izquierda'
    : renglonesDe(b) <= b.texto.split('\n').length);

/* --- La letra ----------------------------------------------------------------- */

/** La suya, por si el equipo la tiene, y las que miden como la de reserva del motor. */
export function familiaDe(l: Letra): string {
  const suya = (l.fuente ?? '').split(/[-,]/)[0]!.replace(/[^\w ]/g, '');
  const parecida = l.ancho_fijo
    ? '"Courier New", "Liberation Mono", monospace'
    : l.remate
      ? '"Times New Roman", "Liberation Serif", Times, serif'
      : 'Arial, "Liberation Sans", Helvetica, sans-serif';
  return suya ? `"${suya}", ${parecida}` : parecida;
}

const comoCss = (l: Letra): string =>
  `${l.cursiva ? 'italic' : 'normal'} ${l.negrita ? 700 : 400} 100px ${familiaDe(l)}`;

let lienzo: CanvasRenderingContext2D | null | undefined;
const conLetra = (l: Letra): CanvasRenderingContext2D | null => {
  lienzo ??= document.createElement('canvas').getContext?.('2d') ?? null;
  if (lienzo) lienzo.font = comoCss(l);
  return lienzo;
};

/** Lo que mide un texto con esa letra, en cuerpos; sin dónde medir, nada. */
export type Medir = (texto: string, l: Letra) => number;
export const medirEnLienzo: Medir = (texto, l) =>
  (conLetra(l)?.measureText(texto).width ?? 0) / 100;

/** A qué altura de su renglón pone el navegador la línea base, en puntos. */
export function baseDelRenglon(l: Letra, interlineado: number): number {
  const m = conLetra(l)?.measureText('x');
  // Sin medirla, la de Arial.
  const sube = (m?.fontBoundingBoxAscent ?? 90.5) / 100;
  const baja = (m?.fontBoundingBoxDescent ?? 21.2) / 100;
  return (interlineado + (sube - baja) * l.tamano) / 2;
}

/* --- Lo pintado --------------------------------------------------------------- */

const IDENTIDAD: Matriz = [1, 0, 0, 1, 0, 0];

function matrizDe(e: Element): Matriz {
  const m = /matrix\(([^)]*)\)/.exec(e.getAttribute('transform') ?? '');
  const v = m?.[1]?.split(/[\s,]+/).map(Number) ?? [];
  return v.length === 6 && v.every(Number.isFinite) ? (v as unknown as Matriz) : IDENTIDAD;
}
const llevar = (m: Matriz, x: number, y: number): [number, number] => [
  m[0] * x + m[2] * y + m[4],
  m[1] * x + m[3] * y + m[5],
];
/** Va en el rumbo del bloque. */
const alRumbo = (s: Sitio, dx: number, dy: number): boolean =>
  dx * s.cos + dy * s.sen > 0.998 * Math.hypot(dx, dy);

/** Una palabra pintada: dónde empieza en su renglón, lo que ocupa y lo que dice. */
interface Palabra {
  en: number;
  ancho: number;
  texto: string;
}

/** Las palabras pintadas en el sitio de un bloque, renglón a renglón. */
function renglonesPintados(dibujo: Element, s: Sitio, b: TextoDePagina): Palabra[][] {
  const out: { base: number; palabras: Palabra[] }[] = [];
  for (const texto of dibujo.querySelectorAll('g[class$="-t"] > text')) {
    const [fuera, suya] = [matrizDe(texto.parentElement!), matrizDe(texto)];
    const enHoja = (x: number) => llevar(fuera, ...llevar(suya, x, 0));
    const [ox, oy] = enHoja(0);
    const [ux, uy] = enHoja(1);
    if (!alRumbo(s, ux - ox, uy - oy)) continue;
    const [en, base] = enElBloque(s, ox, oy);
    if (base < 0 || base > s.alto) continue;
    for (const t of texto.querySelectorAll('tspan')) {
      const a = en + Number(t.getAttribute('x'));
      const ancho = Number(t.getAttribute('textLength'));
      if (a < -b.tamano / 2 || a > s.ancho || !t.textContent?.trim()) continue;
      let renglon = out.find((r) => Math.abs(r.base - base) < b.interlineado / 2);
      if (!renglon) out.push((renglon = { base, palabras: [] }));
      renglon.palabras.push({ en: a, ancho, texto: t.textContent });
    }
  }
  return out
    .toSorted((x, y) => x.base - y.base)
    .map((r) => r.palabras.toSorted((x, y) => x.en - y.en));
}

/** Cómo hay que escribir para que caiga encima de lo pintado. */
export interface Medidas {
  /** Lo que entran el primer renglón de cada párrafo y los demás, en puntos. */
  primero: number;
  resto: number;
  /** Lo que hay que separar cada letra, en cuerpos. */
  separacion: (l: Letra) => number;
}

/** Las veces que va de ancha. */
const estirada = (l: Letra): number => (l.ancho_letra ?? 100) / 100;

/**
 * Lo que separa cada letra lo que dice el bloque, en cuerpos. El navegador no las estira: lo que
 * una letra es más ancha, que de media mide `media`, va detrás de ella.
 */
const separacionDicha = (l: Letra, media: number): number =>
  (l.entre_letras ?? 0) / l.tamano + (estirada(l) - 1) * media;

export const SIN_MEDIR: Medidas = {
  primero: 0,
  resto: 0,
  separacion: (l) => separacionDicha(l, 0.5),
};

const visibles = (s: string): string[] => letrasEn(s.replace(/\s/g, ''));
const claveDe = (l: Letra): string => [familiaDe(l), !!l.negrita, !!l.cursiva].join();

export function medidasDe(
  dibujo: Element,
  pagina: Pagina,
  b: TextoDePagina,
  medir: Medir = medirEnLienzo,
): Medidas {
  const renglones = renglonesPintados(dibujo, sitioDe(pagina, b), b);
  const letras = letrasEn(b.texto);
  const dichas = renglones.flat().reduce((n, p) => n + visibles(p.texto).length, 0);
  // El guion que parte una palabra se pinta y no se dice. Si aun así no casan, hay algo más
  // en ese sitio, y midiéndolo saldría cualquier cosa.
  if (Math.abs(dichas - visibles(b.texto).length) > renglones.length) return SIN_MEDIR;

  const tramos = tramosDe(b);
  const sumas = new Map<string, { sobra: number; suyo: number; dicha: number; letras: number }>();
  let i = 0;
  const saltarBlancos = () => {
    while (i < letras.length && !letras[i]!.trim()) i++;
  };
  let [primero, resto] = [0, 0];
  let sangrado = false;
  renglones.forEach((palabras, k) => {
    saltarBlancos();
    const [punto, detras] = palabras;
    const empieza = i === 0 || letras[i - 1] === '\n';
    // Mandan los primeros renglones de los que se sabe algo.
    if (k === 0) primero = resto = punto!.en;
    const esPunto = empieza && detras && letras[i + visibles(punto!.texto).length] === '\t';
    if (!sangrado && esPunto) [primero, resto, sangrado] = [punto!.en, detras.en, true];
    else if (!sangrado && !empieza) [resto, sangrado] = [punto!.en, true];
    const suyos: { p: Palabra; l: Letra }[] = [];
    for (const p of palabras) {
      saltarBlancos();
      suyos.push({ p, l: tramos.find((tr) => tr.hasta > i) ?? b });
      for (let faltan = visibles(p.texto).length; faltan > 0 && i < letras.length; i++)
        if (letras[i]!.trim()) faltan--;
    }
    // Los espacios de un renglón justificado miden lo que haga falta: se cuentan solo las
    // palabras que no lo llevan detrás, y las del último, que va a su aire.
    const alAire = b.alinear !== 'justificado' || i >= letras.length || letras[i] === '\n';
    for (const { p, l } of suyos) {
      if (!alAire && /\s$/.test(p.texto)) continue;
      const suma = sumas.get(claveDe(l)) ?? { sobra: 0, suyo: 0, dicha: 0, letras: 0 };
      const natural = medir(p.texto, l);
      const huecos = p.texto.split(/\s/).length - 1;
      suma.sobra += (p.ancho - huecos * (b.entre_palabras ?? 0)) / l.tamano - natural;
      suma.suyo += natural;
      suma.dicha +=
        cuantos(p.texto) * ((l.entre_letras ?? 0) / l.tamano) + (estirada(l) - 1) * natural;
      suma.letras += cuantos(p.texto);
      sumas.set(claveDe(l), suma);
    }
  });
  const alineado = b.alinear === 'izquierda' || b.alinear === 'justificado';
  return {
    primero: alineado ? primero : 0,
    resto: alineado ? resto : 0,
    separacion: (l) => {
      const s = sumas.get(claveDe(l));
      if (!s || s.suyo === 0) return SIN_MEDIR.separacion(l);
      // Más no es que mida distinto: es que no es la misma letra ni de lejos.
      const distinta = Math.min(0.12, Math.max(-0.12, (s.sobra - s.dicha) / s.letras));
      return separacionDicha(l, s.suyo / s.letras) + distinta;
    },
  };
}

/**
 * Esconde las letras pintadas en el sitio de un bloque. Devuelve cómo volver a enseñarlas y si
 * se han encontrado: las de una página que viene como imagen, o hechas de trazos, no están.
 */
export function esconder(
  dibujo: Element,
  pagina: Pagina,
  b: TextoDePagina,
): { bien: boolean; volver: () => void } {
  const s = sitioDe(pagina, b);
  const dentro = ([x, y]: Punto) => {
    const [a, base] = enElBloque(s, x, y);
    return a > -0.1 * b.tamano && a < s.ancho && base > 0 && base < s.alto;
  };
  const deshacer: (() => void)[] = [];
  let n = 0;
  const ocultar = (e: SVGElement) => {
    e.style.visibility = 'hidden';
    deshacer.push(() => e.style.removeProperty('visibility'));
  };
  for (const e of dibujo.querySelectorAll<SVGTextElement>('text[aria-hidden]')) {
    const m = matrizDe(e);
    if (!alRumbo(s, m[0], m[1])) continue;
    const letras = letrasEn(e.textContent ?? '');
    const suyas = sitiosDeLetras(e, letras).map((p) => dentro(llevar(m, ...p)));
    n += suyas.filter(Boolean).length;
    if (suyas.every(Boolean)) ocultar(e);
    else if (suyas.some(Boolean)) {
      // Una cadena que hace varias celdas: solo las letras de la suya.
      const entero = e.textContent;
      e.replaceChildren(
        ...letras.map((l, i) => {
          const t = document.createElementNS('http://www.w3.org/2000/svg', 'tspan');
          t.textContent = l;
          if (suyas[i]) t.style.visibility = 'hidden';
          return t;
        }),
      );
      deshacer.push(() => {
        e.textContent = entero;
      });
    }
  }
  // Sus rayas: las que van a lo largo de un renglón y dentro de él.
  if (tramosDe(b).some((l) => l.subrayado || l.tachado))
    for (const e of dibujo.querySelectorAll<SVGPathElement>('path[d]')) {
      const puntos = puntosDeRaya(e.getAttribute('d')!).map((q) => enElBloque(s, ...q));
      const bajan = puntos.map((q) => q[1]);
      if (
        puntos.length > 1 &&
        Math.max(...bajan) - Math.min(...bajan) < 0.2 * b.tamano &&
        puntos.every(
          ([a, y]) => a > -0.1 * b.tamano && a < s.ancho + 0.1 * b.tamano && y > 0 && y < s.alto,
        )
      )
        ocultar(e);
    }
  for (const e of dibujo.querySelectorAll<SVGUseElement>('g[aria-hidden] > use')) {
    const m = matrizDe(e);
    if (!alRumbo(s, m[0], m[1]) || !dentro([m[4], m[5]])) continue;
    n++;
    ocultar(e);
  }
  return {
    bien: n >= visibles(b.texto).length / 2,
    volver: () => deshacer.forEach((f) => f()),
  };
}

/** Las esquinas de un trazado recto del motor (`M50 101H83V102Z`); nada si tiene curvas. */
function puntosDeRaya(d: string): Punto[] {
  if (/[^MLHVZ\d\s.,-]/.test(d)) return [];
  const puntos: Punto[] = [];
  for (const [, orden, cifras] of d.matchAll(/([MLHV])([^MLHVZ]*)/g)) {
    const [a = 0, b = 0] = (cifras!.match(/-?[\d.]+/g) ?? []).map(Number);
    const [x, y] = puntos.at(-1) ?? [0, 0];
    puntos.push(orden === 'H' ? [a, y] : orden === 'V' ? [x, a] : [a, b]);
  }
  return puntos;
}

/** Dónde empieza cada letra: lo dice el motor o, si van seguidas, el navegador. */
function sitiosDeLetras(e: SVGTextElement, letras: readonly string[]): Punto[] {
  const lista = (k: string) => e.getAttribute(k)?.trim().split(/\s+/).map(Number);
  const [xs, ys] = [lista('x'), lista('y')];
  let i = 0;
  return letras.map((l, k) => {
    if (xs) return [xs[k] ?? xs.at(-1)!, ys?.[k] ?? ys?.at(-1) ?? 0];
    const p = e.getStartPositionOfChar?.(i);
    i += l.length;
    return p ? [p.x, p.y] : [0, 0];
  });
}

/** Lo que tapa el dibujo cuando no se puede esconder: claro, salvo que se escriba en claro. */
export function fondoPara(color: string | undefined): string {
  const [r, g, b] = [1, 3, 5].map((i) => Number.parseInt((color ?? '#000000').slice(i, i + 2), 16));
  return 0.299 * r! + 0.587 * g! + 0.114 * b! > 160 ? '#404040' : '#ffffff';
}
