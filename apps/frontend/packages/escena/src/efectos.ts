/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los efectos de una forma o de una imagen, además de su sombra: el resplandor —`8 #2563EB`, su
 * radio en px y su color— y los bordes suaves, que son otro radio. El navegador los pinta con
 * `filter`: el primero son dos `drop-shadow` sin desplazar; el segundo, un filtro de SVG que
 * difumina la silueta y se queda con la mitad de dentro. El reflejo —`55 4`, la parte que se ve, en
 * %, y a cuántos px— es una copia del revés que se apaga hacia abajo. La sombra interior —`5 4 45`: su
 * difuminado, su distancia y su ángulo— y el bisel —`circle 6`— son lo que queda dentro del objeto y fuera
 * de su silueta corrida.
 *
 * Las reglas son las de `apps/nucleo/office/escena/efectos.go`.
 */

export interface Resplandor {
  /** De 1 a 60. */
  radio: number;
  /** `#RRGGBB`. */
  color: string;
}

export function leerResplandor(v: unknown): Resplandor | null {
  const m = typeof v === 'string' ? /^(\d{1,2}) (#[0-9a-fA-F]{6})$/.exec(v) : null;
  const radio = Number(m?.[1]);
  return m && radio >= 1 && radio <= 60 ? { radio, color: m[2]!.toUpperCase() } : null;
}

export const textoResplandor = (r: Resplandor): string => `${r.radio} ${r.color}`;

export function sanearResplandor(v: unknown): string | undefined {
  const r = leerResplandor(v);
  return r ? textoResplandor(r) : undefined;
}

/** Su `filter` de CSS; '' si no lleva. */
export function filtroResplandor(v: unknown): string {
  const r = leerResplandor(v);
  if (!r) return '';
  const uno = `drop-shadow(0 0 ${r.radio / 2}px ${r.color})`;
  return `${uno} ${uno}`;
}

/** El radio de los bordes suaves, de 1 a 50; `undefined` si no los lleva. */
export function bordesSuaves(v: unknown): number | undefined {
  const n = typeof v === 'number' && Number.isFinite(v) ? Math.round(v) : 0;
  return n >= 1 ? Math.min(50, n) : undefined;
}

/** El filtro de SVG de unos bordes suaves: se pone con `url(#suave-<radio>)`. Es el mismo para todas
 *  las figuras que lleven ese radio. */
export const idSuave = (radio: number): string => `suave-${radio}`;
export const filtroSuave = (radio: number): string =>
  `<filter id="${idSuave(radio)}" x="0" y="0" width="1" height="1" color-interpolation-filters="sRGB">` +
  `<feGaussianBlur in="SourceAlpha" stdDeviation="${radio / 2}"/>` +
  `<feComponentTransfer result="b"><feFuncA type="linear" slope="2" intercept="-1"/></feComponentTransfer>` +
  `<feComposite in="SourceGraphic" in2="b" operator="in"/></filter>`;

export interface Reflejo {
  /** Qué parte del objeto se ve, en %: de 1 a 100. */
  parte: number;
  /** A cuántos px empieza: de 0 a 99. */
  distancia: number;
}

/** La opacidad de un reflejo donde empieza. */
export const ALFA_REFLEJO = 0.5;

export function leerReflejo(v: unknown): Reflejo | null {
  const m = typeof v === 'string' ? /^(\d{1,3}) (\d{1,2})$/.exec(v) : null;
  const parte = Number(m?.[1]);
  return m && parte >= 1 && parte <= 100 ? { parte, distancia: Number(m[2]) } : null;
}

export function sanearReflejo(v: unknown): string | undefined {
  const r = leerReflejo(v);
  return r ? `${r.parte} ${r.distancia}` : undefined;
}

/** El estilo del hueco que ocupa la copia, debajo del objeto y de su mismo tamaño. */
export const estiloReflejo = (r: Reflejo): { top: string; scale: string; maskImage: string } => ({
  top: `calc(100% + ${r.distancia}px)`,
  scale: '1 -1',
  maskImage: `linear-gradient(to top, rgb(0 0 0 / ${ALFA_REFLEJO}), transparent ${r.parte}%)`,
});

export interface Interior {
  /** De 0 a 60, los dos, y uno de ellos más de 0. */
  difuminado: number;
  distancia: number;
  /** Hacia dónde va, desde la derecha y como las agujas del reloj: 45 oscurece arriba a la izquierda. */
  grados: number;
}

export function leerInterior(v: unknown): Interior | null {
  const m = typeof v === 'string' ? /^(\d{1,2}) (\d{1,2}) (\d{1,3})$/.exec(v) : null;
  if (!m) return null;
  const [difuminado, distancia, grados] = [Number(m[1]), Number(m[2]), Number(m[3])];
  return difuminado <= 60 && distancia <= 60 && difuminado + distancia > 0 && grados < 360
    ? { difuminado, distancia, grados }
    : null;
}

export function sanearInterior(v: unknown): string | undefined {
  const i = leerInterior(v);
  return i ? `${i.difuminado} ${i.distancia} ${i.grados}` : undefined;
}

export interface Bisel {
  clase: 'circle' | 'angle';
  /** De 1 a 40 px. */
  ancho: number;
}

export function leerBisel(v: unknown): Bisel | null {
  const m = typeof v === 'string' ? /^(circle|angle) (\d{1,2})$/.exec(v) : null;
  const ancho = Number(m?.[2]);
  return m && ancho >= 1 && ancho <= 40 ? { clase: m[1] as Bisel['clase'], ancho } : null;
}

export function sanearBisel(v: unknown): string | undefined {
  const b = leerBisel(v);
  return b ? `${b.clase} ${b.ancho}` : undefined;
}

/** La silueta corrida y difuminada: lo que queda fuera de ella se pinta sobre el objeto. En px. Con
 *  `canto`, solo lo que además queda dentro de la corrida al revés: el canto que da la espalda a la
 *  luz ni se aclara ni se oscurece donde se juntan. */
export interface SombraDentro {
  dx: number;
  dy: number;
  sigma: number;
  color: string;
  alfa: number;
  canto: boolean;
}

const centesimas = (v: number): number => Math.floor(v * 100 + 0.5) / 100;

/** Las de una sombra interior y un bisel, en el orden en que se pintan. La luz del bisel viene de
 *  arriba a la izquierda. */
export function sombrasDentro(interior: unknown, bisel: unknown): SombraDentro[] {
  const out: SombraDentro[] = [];
  const i = leerInterior(interior);
  if (i) {
    const a = (i.grados * Math.PI) / 180;
    out.push({
      dx: centesimas(i.distancia * Math.cos(a)),
      dy: centesimas(i.distancia * Math.sin(a)),
      sigma: i.difuminado / 2,
      color: '#000000',
      alfa: 0.5,
      canto: false,
    });
  }
  const b = leerBisel(bisel);
  if (b) {
    // El recto es una cara plana, con la arista marcada.
    const d = b.clase === 'angle' ? b.ancho : b.ancho / 2;
    const sigma = centesimas(b.clase === 'angle' ? b.ancho / 12 : b.ancho / 2);
    out.push({ dx: d, dy: d, sigma, color: '#FFFFFF', alfa: 0.6, canto: true });
    out.push({ dx: -d, dy: -d, sigma, color: '#000000', alfa: 0.45, canto: true });
  }
  return out;
}

/** El filtro de SVG que las pinta: se pone con `url(#<id>)`, y '' si no las hay. Lleva aire alrededor:
 *  lo difuminado se recorta al filtro antes de correrlo, y sin él se vería el corte. */
export function idDentro(interior: unknown, bisel: unknown): string {
  const partes = [sanearInterior(interior), sanearBisel(bisel)].filter((p) => p !== undefined);
  return partes.length === 0 ? '' : `dentro-${partes.join('-').replaceAll(' ', '-')}`;
}
export function filtroDentro(interior: unknown, bisel: unknown): string {
  const pasos = sombrasDentro(interior, bisel).map(
    (s, n) =>
      `<feGaussianBlur in="SourceAlpha" stdDeviation="${s.sigma}" result="b"/><feOffset dx="${s.dx}" dy="${s.dy}" result="s"/>` +
      (s.canto ? `<feOffset in="b" dx="${-s.dx}" dy="${-s.dy}" result="c"/>` : '') +
      `<feFlood flood-color="${s.color}" flood-opacity="${s.alfa}"/><feComposite in2="s" operator="out"/>` +
      (s.canto ? '<feComposite in2="c" operator="in"/>' : '') +
      `<feComposite in2="${n === 0 ? 'SourceGraphic' : 'o'}" operator="atop" result="o"/>`,
  );
  return pasos.length === 0
    ? ''
    : `<filter id="${idDentro(interior, bisel)}" x="-0.5" y="-0.5" width="2" height="2" color-interpolation-filters="sRGB">${pasos.join('')}</filter>`;
}
