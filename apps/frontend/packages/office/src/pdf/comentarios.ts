/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Mover y estirar un comentario en la página: las cuentas, sin la pantalla. Van en las
 * coordenadas del SVG de la página y se pasan a las del PDF al guardar.
 */
import type { DocsKey } from '../i18n';
import { aPDF, type AnotacionLeida, type AspectoDeComentario, type Pagina } from './api';

/** Una caja en el SVG de la página. */
export interface Caja {
  x: number;
  y: number;
  ancho: number;
  alto: number;
}

/** Lo que cambia de un comentario, como lo espera el motor (`ComentarioCambiado`). */
export interface CambioDeComentario extends AspectoDeComentario {
  rect?: [number, number, number, number];
  puntos?: [number, number][];
  texto?: string;
  color?: [number, number, number];
  grosor?: number;
  opacidad?: number;
  tamano?: number;
  bloqueado?: boolean;
  /** El principal del grupo en el que entra; -1, sale del suyo. */
  grupo?: number;
}

/** Los seis de la barra: los de la casa primero, y todos con nombre. */
export const COLORES: { valor: string; clave: DocsKey }[] = [
  { valor: '#f9b923', clave: 'pdf.color.amber' },
  { valor: '#22c55e', clave: 'pdf.color.green' },
  { valor: '#3b82f6', clave: 'pdf.color.blue' },
  { valor: '#ef4444', clave: 'pdf.color.red' },
  { valor: '#a855f7', clave: 'pdf.color.violet' },
  { valor: '#111827', clave: 'pdf.color.ink' },
];

const SOBRE_TEXTO = new Set(['Highlight', 'Underline', 'StrikeOut', 'Squiggly']);
const CON_PUNTOS = new Set(['Line', 'PolyLine', 'Polygon']);
const SE_ESTIRA = new Set(['Square', 'Circle', 'FreeText', 'Stamp', 'Ink']);

/** Lo que marca un texto va con él: no se mueve, y dejarlo pulsar impediría seleccionarlo. */
export const vaConSuTexto = (a: AnotacionLeida): boolean => SOBRE_TEXTO.has(a.tipo);

/** Lo que contesta a otro no se pinta: está en la lista. */
export const esRespuesta = (a: AnotacionLeida): boolean =>
  a.respuesta_a !== undefined && a.grupo !== true;

/** Se elige en la página: una respuesta va en el sitio del comentario al que contesta. */
export const seEligeEnLaPagina = (a: AnotacionLeida): boolean =>
  !esRespuesta(a) && !vaConSuTexto(a);

/**
 * Con quién va cada uno, él incluido: elegir uno de un grupo es elegirlos todos. La otra mitad de
 * un reemplazo no se cuenta, que va siempre con su texto. A la lista le pueden faltar los que no
 * son de la página.
 */
export function gruposDe(anots: readonly AnotacionLeida[]): readonly (readonly number[])[] {
  const principal = (i: number): number => {
    const a = anots[i]!;
    const de = a.grupo ? anots[a.respuesta_a!] : undefined;
    return de?.pagina === a.pagina ? principal(a.respuesta_a!) : i;
  };
  const grupos: number[][] = [];
  anots.forEach((a, i) => {
    const suyo = (grupos[principal(i)] ??= []);
    if (!esOtraMitad(anots, a)) suyo.push(i);
  });
  return anots.map((_, i) => grupos[principal(i)]!);
}

/** El tachado de un texto que se reemplaza por el que dice el otro. */
const esOtraMitad = (anots: readonly AnotacionLeida[], a: AnotacionLeida): boolean =>
  a.grupo === true && a.tipo === 'StrikeOut' && anots[a.respuesta_a!]?.tipo === 'Caret';

type ConNumero = AnotacionLeida & { cual: number };

/**
 * Lo que hay que cambiar para que vayan todos juntos. Su principal es el primero que dice algo:
 * es el que sale en la lista.
 */
export function alAgrupar(
  elegidos: readonly ConNumero[],
): ({ indice: number } & CambioDeComentario)[] {
  const principal = (elegidos.find((a) => a.texto) ?? elegidos[0]!).cual;
  return elegidos.flatMap((a) => {
    const va = a.grupo ? a.respuesta_a : undefined;
    const ira = a.cual === principal ? undefined : principal;
    return va === ira ? [] : [{ indice: a.cual, grupo: ira ?? -1 }];
  });
}

/** Y para que cada uno vaya por su cuenta. */
export const alDesagrupar = (
  elegidos: readonly ConNumero[],
): ({ indice: number } & CambioDeComentario)[] =>
  elegidos.filter((a) => a.grupo).map((a) => ({ indice: a.cual, grupo: -1 }));

/** Con qué se estira: sus puntos, las esquinas de su caja, o nada (un icono solo se mueve). */
export function tiradoresDe(a: AnotacionLeida): 'puntos' | 'esquinas' | 'nada' {
  if (a.bloqueado || vaConSuTexto(a)) return 'nada';
  // Más de cincuenta tiradores no se pueden coger: se mueve entero.
  if (CON_PUNTOS.has(a.tipo) && a.puntos) return a.puntos.length <= 50 ? 'puntos' : 'nada';
  return SE_ESTIRA.has(a.tipo) ? 'esquinas' : 'nada';
}

const entre = (v: number, min: number, max: number): number => Math.max(min, Math.min(max, v));

/** Mueve la caja sin sacarla de la página. */
export function mover(p: Pick<Pagina, 'ancho' | 'alto'>, c: Caja, dx: number, dy: number): Caja {
  return {
    ...c,
    // Una que ya se sale puede volver, y no se la obliga a caber.
    x: entre(c.x + dx, Math.min(0, c.x), Math.max(p.ancho - c.ancho, c.x)),
    y: entre(c.y + dy, Math.min(0, c.y), Math.max(p.alto - c.alto, c.y)),
  };
}

/** Lo que queda de un recorte que se mueve o se estira: no pasa de lo que hay que ver. */
export function recortar(
  entera: Caja,
  c: Caja,
  x: { tirador: number; dx: number; dy: number },
): Caja {
  if (x.tirador < 0)
    return {
      ...c,
      x: entre(c.x + x.dx, entera.x, entera.x + entera.ancho - c.ancho),
      y: entre(c.y + x.dy, entera.y, entera.y + entera.alto - c.alto),
    };
  const q = estirar(c, x.tirador, x.dx, x.dy);
  const [izquierda, arriba] = [Math.max(q.x, entera.x), Math.max(q.y, entera.y)];
  return {
    x: izquierda,
    y: arriba,
    ancho: Math.min(q.x + q.ancho, entera.x + entera.ancho) - izquierda,
    alto: Math.min(q.y + q.alto, entera.y + entera.alto) - arriba,
  };
}

/** La caja que las abarca a todas. */
export function cajaComun(cajas: readonly Caja[]): Caja {
  const x = Math.min(...cajas.map((c) => c.x));
  const y = Math.min(...cajas.map((c) => c.y));
  return {
    x,
    y,
    ancho: Math.max(...cajas.map((c) => c.x + c.ancho)) - x,
    alto: Math.max(...cajas.map((c) => c.y + c.alto)) - y,
  };
}

/** Lado más corto al que se deja encoger: menos no se puede volver a coger. */
const LADO_MINIMO = 8;

/**
 * Lleva una esquina (0 arriba izquierda, 1 arriba derecha, 2 abajo derecha, 3 abajo izquierda)
 * o un lado (4 arriba, 5 derecha, 6 abajo, 7 izquierda), que nunca guarda la proporción.
 */
export function estirar(
  c: Caja,
  esquina: number,
  dx: number,
  dy: number,
  conProporcion = false,
): Caja {
  const izquierda = esquina === 0 || esquina === 3 || esquina === 7;
  const arriba = esquina < 2 || esquina === 4;
  const aloAncho = esquina !== 4 && esquina !== 6;
  const aloAlto = esquina !== 5 && esquina !== 7;
  let ancho = aloAncho
    ? Math.max(Math.min(LADO_MINIMO, c.ancho), c.ancho + (izquierda ? -dx : dx))
    : c.ancho;
  let alto = aloAlto
    ? Math.max(Math.min(LADO_MINIMO, c.alto), c.alto + (arriba ? -dy : dy))
    : c.alto;
  if (conProporcion && esquina < 4 && c.ancho > 0 && c.alto > 0) {
    // Un sello o una firma estirados de un lado ya no son los mismos. Manda el lado que más
    // cambia, a más o a menos; si uno crece y el otro encoge, lo que quede de los dos.
    const [a, b] = [ancho / c.ancho - 1, alto / c.alto - 1];
    const crece = a * b <= 0 ? a + b : a > 0 ? Math.max(a, b) : Math.min(a, b);
    const minimo = Math.min(1, LADO_MINIMO / Math.min(c.ancho, c.alto));
    const escala = Math.max(minimo, 1 + crece);
    ancho = c.ancho * escala;
    alto = c.alto * escala;
  }
  return {
    x: izquierda ? c.x + c.ancho - ancho : c.x,
    y: arriba ? c.y + c.alto - alto : c.y,
    ancho,
    alto,
  };
}

/** La caja en coordenadas del PDF, como `/Rect`. Es la inversa de `rectEnSVG`. */
export function rectEnPDF(p: Pagina, c: Caja): [number, number, number, number] {
  const [ax, ay] = aPDF(p, c.x, c.y);
  const [bx, by] = aPDF(p, c.x + c.ancho, c.y + c.alto);
  return [Math.min(ax, bx), Math.min(ay, by), Math.max(ax, bx), Math.max(ay, by)];
}
