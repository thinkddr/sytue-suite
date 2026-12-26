/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Leer en una columna», sin pantalla: qué dice cada página, según lo lee el motor
 * (`pdfrefluido.go`), y las cuentas de la vista (`Refluido.tsx`).
 */
import { rectEnSVG, type Pagina } from './api';
import type { ZonaEncontrada } from './censurarBusqueda';

export type Caja = [number, number, number, number];

/** Texto seguido con la misma letra y el mismo enlace. */
export interface TrozoRefluido {
  texto: string;
  negrita?: boolean;
  cursiva?: boolean;
  ancho_fijo?: boolean;
  /** 1 en un superíndice y -1 en un subíndice. */
  sube?: number;
  /** Con `url`, fuera, ya filtrado por el motor; si no, a esa página, desde cero. */
  enlace?: { url?: string; destino: number };
}

/** Un párrafo, un título, una tabla o cualquier otra pieza de la página. */
export interface BloqueRefluido {
  /** El de su etiqueta: P, H1 a H6, L, LI, TOC, TOCI, Table, TR, TH, TD, Figure… */
  tipo: string;
  /** Dónde está en la página. Toda a cero, en ningún sitio. */
  caja: Caja;
  /** Lo que mide su letra respecto a la del texto corriente. */
  tam?: number;
  /** El signo o el número de un punto de una lista. */
  rotulo?: string;
  trozos?: TrozoRefluido[];
  bloques?: BloqueRefluido[];
  /** Lo que se dice en vez de la imagen. */
  alt?: string;
  filas?: number;
  columnas?: number;
}

export interface PaginaRefluida {
  /** Desde cero. */
  pagina: number;
  rtl?: boolean;
  bloques: BloqueRefluido[] | null;
  /** No la ha leído el motor: es la página dibujada en su lugar. */
  fallida?: boolean;
}

/** Entre qué tamaños va la letra; 1 es la de la interfaz. */
export const LETRA_MINIMA = 0.5;
export const LETRA_MAXIMA = 4;
export const PASO_DE_LETRA = 0.15;
export const acotarLetra = (n: number): number =>
  Math.min(LETRA_MAXIMA, Math.max(LETRA_MINIMA, Math.round(n * 100) / 100));

/** Un título muy grande no llena la columna, y una nota se sigue leyendo. */
export const tamDe = (b: Pick<BloqueRefluido, 'tam'>): number =>
  Math.min(2.2, Math.max(0.75, b.tam || 1));

/** Lo que mide un punto del PDF en la pantalla, con la letra al 100 %. */
export const PIXELES_POR_PUNTO = 96 / 72;

const area = (c: Caja): number => (c[2] - c[0]) * (c[3] - c[1]);
export const estaEnLaPagina = (b: Pick<BloqueRefluido, 'caja'>): boolean => area(b.caja) > 0;

const DIBUJOS = ['Figure', 'Form', 'Formula'];
/** Los que son texto o lo juntan. Lo demás, si no trae texto, se enseña dibujado. */
const DE_TEXTO =
  'P H H1 H2 H3 H4 H5 H6 L LI LBody Lbl TOC TOCI Table THead TBody TFoot TR TH TD Caption BlockQuote Code Note Div Sect Part Art Document Span'.split(
    ' ',
  );

const hayTrozos = (b: BloqueRefluido): boolean => (b.trozos?.length ?? 0) > 0;

export const seDibuja = (b: BloqueRefluido): boolean =>
  !hayTrozos(b) &&
  estaEnLaPagina(b) &&
  (DIBUJOS.includes(b.tipo) || ((b.bloques?.length ?? 0) === 0 && !DE_TEXTO.includes(b.tipo)));

/** Una pieza de las que se leen, y su sitio entre los bloques de la página: «3.0.1». */
export interface Pieza {
  ruta: string;
  bloque: BloqueRefluido;
}

/** Lo que tiene texto o se dibuja, en el orden en que se lee. */
export function piezasDe(bloques: readonly BloqueRefluido[] | null, delante = ''): Pieza[] {
  return (bloques ?? []).flatMap((bloque, i) => {
    const ruta = `${delante}${i}`;
    const suya = hayTrozos(bloque) || seDibuja(bloque) ? [{ ruta, bloque }] : [];
    return [...suya, ...piezasDe(bloque.bloques ?? null, `${ruta}.`)];
  });
}

/** Una foto de la hoja entera: no hay ni una letra que leer. */
export function esEscaneo(pagina: Pick<Pagina, 'caja'>, leida: PaginaRefluida): boolean {
  const [b, ...mas] = leida.bloques ?? [];
  if (leida.fallida || !b || mas.length > 0 || b.tipo !== 'Figure') return false;
  return area(b.caja) >= 0.7 * area(pagina.caja);
}

/** La que no se ha podido leer se enseña dibujada, entera. */
export const paginaDibujada = (p: Pick<Pagina, 'numero' | 'caja'>): PaginaRefluida => ({
  pagina: p.numero - 1,
  bloques: [{ tipo: 'Figure', caja: p.caja }],
});

/* ---- La palabra que parten dos páginas, como `pdfrefluidounir.go` ------------ */

const APARTE = ['Figure', 'Form', 'Formula', 'Caption', 'Note'];
const QUE_JUNTAN = ['L', 'BlockQuote', 'Div', 'Sect', 'Part', 'Art', 'Document'];

/** El párrafo con el que empieza, o acaba, el texto corriente de esos bloques: ni una nota, ni una
 *  imagen con su pie, ni letra pequeña. Es nulo si antes hay otra cosa, que no sigue la página. */
function parrafoCorriente(
  bloques: readonly BloqueRefluido[],
  delFinal: boolean,
): BloqueRefluido | null | undefined {
  for (const b of delFinal ? bloques.toReversed() : bloques) {
    if (APARTE.includes(b.tipo) || (b.tam && b.tam < 1)) continue;
    const deTexto =
      b.tipo === 'P' || b.tipo === 'LBody' || (b.tipo === 'LI' && (delFinal || !b.rotulo));
    if (deTexto && hayTrozos(b)) return b;
    if (!deTexto && !QUE_JUNTAN.includes(b.tipo)) return null;
    const suyo = parrafoCorriente(b.bloques ?? [], delFinal);
    if (suyo !== undefined) return suyo;
  }
  return undefined;
}

const acabaEnGuion = (antes: string, despues: string): boolean =>
  antes.endsWith('\u00ad') || (/\p{L}[-\u2010]$/u.test(antes) && /^\p{Ll}/u.test(despues));

/** Las dos páginas con el resto de la palabra que parte la primera pasado a ella, si la parte. */
export function juntarLaPalabra(
  una: PaginaRefluida,
  otra: PaginaRefluida,
): [PaginaRefluida, PaginaRefluida] | null {
  const [a, b] = structuredClone([una, otra]);
  const antes = parrafoCorriente(a!.bloques ?? [], true)?.trozos;
  const despues = parrafoCorriente(b!.bloques ?? [], false)?.trozos;
  const t = antes?.at(-1);
  if (!antes || !despues || !t || !acabaEnGuion(t.texto, despues[0]!.texto)) return null;
  t.texto = t.texto.slice(0, -1);
  while (despues[0]) {
    const [resto] = despues;
    const i = resto.texto.search(/\s/u);
    if (i < 0) {
      antes.push(resto);
      despues.shift();
      continue;
    }
    antes.push({ ...resto, texto: resto.texto.slice(0, i) });
    resto.texto = resto.texto.slice(i).trimStart();
    break;
  }
  return [a!, b!];
}

const DE_DERECHA =
  /[\p{Script=Hebrew}\p{Script=Arabic}\p{Script=Syriac}\p{Script=Thaana}\p{Script=Nko}]/u;

/** El sentido de un párrafo: en una página de derecha a izquierda solo cambia el que tiene letras
 *  y ninguna es de esas; en las demás manda su primera letra. */
export const sentidoDe = (texto: string, rtl: boolean): 'rtl' | 'ltr' | 'auto' => {
  if (!rtl) return 'auto';
  return /\p{L}/u.test(texto) && !DE_DERECHA.test(texto) ? 'ltr' : 'rtl';
};

/** Lo que se cuenta que mide una página que no se ha visto: la media de las otras. */
export function altoEstimado(altos: Iterable<number>, ancho: number): number {
  const v = [...altos];
  return v.length === 0 ? 1.4 * ancho : v.reduce((a, b) => a + b, 0) / v.length;
}

/** Las que se leen por detrás y por delante de lo que se ve. */
const TRAS = 2;
const DELANTE = 5;
/** Con menos de estas leídas por delante se piden más. De una en una, cada una volvería a subir
 *  el documento al motor. */
const POCAS = 2;
export const TOPE_POR_TANDA = 50; // el del motor

/**
 * Las que hay que pedir mientras se ve de la página `a` a la `b`: lo primero, esas y la siguiente;
 * con ellas ya leídas, las de alrededor, cuando van quedando pocas.
 */
export function lasQueFaltan(
  a: number,
  b: number,
  total: number,
  sabida: (n: number) => boolean,
): number[] {
  const entre = (desde: number, hasta: number): number[] => {
    const out: number[] = [];
    for (let n = Math.max(1, desde); n <= Math.min(total, hasta); n++) if (!sabida(n)) out.push(n);
    return out.slice(0, TOPE_POR_TANDA);
  };
  if (entre(a, b).length > 0) return entre(a, b + 1);
  return entre(a - 1, b + POCAS).length > 0 ? entre(a - TRAS, b + DELANTE) : [];
}

/* ---- Entre la página y la columna -------------------------------------------- */

/** Un trozo de la página como se ve, desde arriba y en puntos. */
export interface Franja {
  desde: number;
  hasta: number;
}

/** Lo primero que se lee de lo que se veía de la página, y qué parte de ello queda por encima. */
export function piezaEnLaFranja(
  pagina: Pagina,
  piezas: readonly Pieza[],
  { desde, hasta }: Franja,
): { pieza: Pieza; parte: number } | null {
  for (const pieza of piezas) {
    if (!estaEnLaPagina(pieza.bloque)) continue;
    const c = rectEnSVG(pagina, pieza.bloque.caja);
    // Los renglones seguidos se pisan un poco: por asomar eso no es lo primero que se lee.
    if (c.y + c.alto <= desde + Math.min(4, c.alto / 3) || c.y >= hasta) continue;
    return { pieza, parte: Math.max(0, desde - c.y) / c.alto };
  }
  return null;
}

/** El sitio en la página de lo primero que se lee, o de lo que va detrás si no lo tiene. Sin él, lo
 *  que se ve es el principio de la página: `aire` son los píxeles que hay encima. */
export function sitioDe(
  piezas: readonly Pieza[],
  ruta: string,
  parte: number,
  aire: number,
): { caja: Caja; parte: number } | undefined {
  const i = piezas.findIndex((x) => x.ruta === ruta);
  if (i < 0 || (i === 0 && aire > 0)) return undefined;
  const k = piezas.findIndex((x, j) => j >= i && estaEnLaPagina(x.bloque));
  return k < 0 ? undefined : { caja: piezas[k]!.bloque.caja, parte: k === i ? parte : 0 };
}

/** Al revés: por dónde de la página iba lo que se leía. */
export function franjaDe(pagina: Pagina, caja: Caja, parte: number): Franja {
  const c = rectEnSVG(pagina, caja);
  const desde = c.y + parte * c.alto;
  return { desde, hasta: Math.max(c.y + c.alto, desde + 2) };
}

/* ---- Lo buscado -------------------------------------------------------------- */

/** Dónde está, en el texto de una pieza, algo de lo que se ha encontrado. */
export interface Marca {
  desde: number;
  hasta: number;
  actual: boolean;
}

export const textoDe = (b: Pick<BloqueRefluido, 'trozos'>): string =>
  (b.trozos ?? []).map((x) => x.texto).join('');

/** Al leer se junta lo que la página parte en dos renglones: ni los blancos ni los guiones
 *  cuentan, y tampoco las mayúsculas. `donde` dice de qué letra sale cada una. */
function enLimpio(s: string): { limpio: string; donde: number[] } {
  const donde: number[] = [];
  let limpio = '';
  let i = 0;
  for (const letra of s) {
    if (!/[\s\u00ad\u2010-]/u.test(letra)) {
      const l = letra.toLowerCase();
      limpio += l;
      for (let k = 0; k < l.length; k++) donde.push(i);
    }
    i += letra.length;
  }
  return { limpio, donde };
}

/** La vez número `cual`, desde cero, que un texto dice otro; si no son tantas, la última. */
export function aparicion(en: string, que: string, cual: number): [number, number] | null {
  const { limpio, donde } = enLimpio(en);
  const buscado = enLimpio(que).limpio;
  if (buscado === '') return null;
  let aqui = -1;
  for (let i = limpio.indexOf(buscado); i >= 0; i = limpio.indexOf(buscado, i + buscado.length)) {
    aqui = i;
    if (cual-- === 0) break;
  }
  if (aqui < 0) return null;
  const ultima = donde[aqui + buscado.length - 1]!;
  return [donde[aqui]!, ultima + String.fromCodePoint(en.codePointAt(ultima)!).length];
}

/** La pieza más pequeña de las que contienen el centro de lo encontrado. */
export function piezaDeLaZona(piezas: readonly Pieza[], h: ZonaEncontrada): Pieza | null {
  const z = h.zonas[0];
  if (!z) return null;
  const [x, y] = [(z[0] + z[2]) / 2, (z[1] + z[3]) / 2];
  let mejor: Pieza | null = null;
  for (const p of piezas) {
    const c = p.bloque.caja;
    if (!estaEnLaPagina(p.bloque) || x < c[0] || x > c[2] || y < c[1] || y > c[3]) continue;
    if (!mejor || area(c) < area(mejor.bloque.caja)) mejor = p;
  }
  return mejor;
}

/** Lo encontrado en una página, por piezas. El buscador da su sitio en la hoja; en la pieza es la
 *  vez que toque de las que lo dice. */
export function marcasDe(
  leida: PaginaRefluida,
  { lista, cual }: { lista: readonly ZonaEncontrada[]; cual: number },
): Map<string, Marca[]> {
  const out = new Map<string, Marca[]>();
  // Lo que dice un comentario no está en el texto de la página.
  const suyos = lista.filter((h) => h.pagina === leida.pagina && h.comentario === undefined);
  if (suyos.length === 0) return out;
  const piezas = piezasDe(leida.bloques);
  for (const h of suyos) {
    const p = piezaDeLaZona(piezas, h);
    if (!p) continue;
    const hechas = out.get(p.ruta) ?? [];
    const a = aparicion(textoDe(p.bloque), h.texto, hechas.length);
    if (a && a[0] >= (hechas.at(-1)?.hasta ?? 0)) {
      out.set(p.ruta, [...hechas, { desde: a[0], hasta: a[1], actual: h === lista[cual] }]);
    }
  }
  return out;
}

/** Un texto entero marcado o sin marcar. */
export interface Pedazo {
  texto: string;
  marca?: Marca;
}

/** El texto que empieza en la letra `inicio` de su pieza, partido por lo buscado. */
export function pedazosDe(texto: string, inicio: number, marcas: readonly Marca[]): Pedazo[] {
  const out: Pedazo[] = [];
  let i = 0;
  const hasta = (fin: number, marca?: Marca) => {
    const f = Math.min(Math.max(fin, i), texto.length);
    if (f > i) out.push({ texto: texto.slice(i, f), ...(marca ? { marca } : {}) });
    i = f;
  };
  for (const m of marcas) {
    hasta(m.desde - inicio);
    hasta(m.hasta - inicio, m);
  }
  hasta(texto.length);
  return out;
}
