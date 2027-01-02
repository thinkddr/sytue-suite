/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El relleno degradado de una forma, que se guarda donde iría su color:
 * `linear:45:#2563EB@0,#7C3AED@100` o `radial:#FFFFFF@0,#2563EB@100`. El giro es el de Office
 * (0 = de izquierda a derecha, 90 = de arriba abajo, en el sentido del reloj) y el de un radial
 * empieza en el centro. Va relativo a la caja de la forma: a 45°, de esquina a esquina.
 *
 * Es el mismo código que `apps/nucleo/office/escena/degradado.go`, con los vectores de
 * `testdata/degradados.json`.
 */

export interface Parada {
  /** `#RRGGBB`. */
  color: string;
  /** Dónde cae, de 0 a 100. */
  en: number;
}

export interface Degradado {
  radial: boolean;
  /** Grados, 0..359; en un radial no cuenta. */
  giro: number;
  /** De 2 a 10, en orden. */
  paradas: Parada[];
}

/** Las que admite Office. */
export const MAX_PARADAS = 10;

const FORMATO = /^(?:linear:(\d{1,3})|radial):([#@,0-9a-fA-F]{1,130})$/;
const PARADA = /^(#[0-9a-fA-F]{6})@(\d{1,3})$/;

export function leerDegradado(v: unknown): Degradado | null {
  const m = typeof v === 'string' ? FORMATO.exec(v) : null;
  if (!m) return null;
  const giro = Number(m[1] ?? 0);
  const paradas: Parada[] = [];
  for (const trozo of m[2]!.split(',')) {
    const p = PARADA.exec(trozo);
    if (!p || Number(p[2]) > 100) return null;
    paradas.push({ color: p[1]!.toUpperCase(), en: Number(p[2]) });
  }
  if (giro > 359 || paradas.length < 2 || paradas.length > MAX_PARADAS) return null;
  return { radial: m[1] === undefined, giro, paradas: paradas.sort((a, b) => a.en - b.en) };
}

export const textoDegradado = (d: Degradado): string =>
  `${d.radial ? 'radial' : `linear:${d.giro}`}:${d.paradas.map((p) => `${p.color}@${p.en}`).join(',')}`;

/** El texto de un degradado tal como se guarda, o `undefined` si no lo es. */
export function sanearDegradado(v: unknown): string | undefined {
  const d = leerDegradado(v);
  return d ? textoDegradado(d) : undefined;
}

const canales = (hex: string): number[] =>
  [1, 3, 5].map((i) => Number.parseInt(hex.slice(i, i + 2), 16));

/** El color de siempre que hace de un relleno: el suyo, o el medio si es un degradado. Con él se
 *  mide el contraste y se pinta donde no cabe un degradado. */
export function colorMedio(relleno: string): string {
  const d = leerDegradado(relleno);
  if (!d) return relleno;
  const ps = [{ ...d.paradas[0]!, en: 0 }, ...d.paradas, { ...d.paradas.at(-1)!, en: 100 }];
  const suma = [0, 0, 0];
  for (let i = 1; i < ps.length; i++) {
    const a = canales(ps[i - 1]!.color);
    const b = canales(ps[i]!.color);
    for (let k = 0; k < 3; k++) suma[k]! += (a[k]! + b[k]!) * (ps[i]!.en - ps[i - 1]!.en);
  }
  // Enteros hasta aquí: 200 es dos veces el ancho entero.
  const hex = suma.map((s) => hex2(Math.floor((s + 100) / 200)));
  return `#${hex.join('').toUpperCase()}`;
}

const hex2 = (n: number): string => n.toString(16).padStart(2, '0');

/** El degradado que sale de un relleno al decirle hacia dónde va: el mismo, girado, o de su color a
 *  uno más claro (más oscuro, si ya es claro). De lo que no es un color, desde el gris de serie. */
export function orientarDegradado(relleno: string, hacia: number | 'radial'): string {
  const radial = hacia === 'radial';
  const giro = hacia === 'radial' ? 0 : ((Math.round(hacia) % 360) + 360) % 360;
  const d = leerDegradado(relleno);
  if (d) return textoDegradado({ radial, giro, paradas: d.paradas });
  const color = /^#[0-9a-f]{6}$/i.test(relleno) ? relleno.toUpperCase() : '#475569';
  const c = canales(color);
  const claro = c[0]! + c[1]! + c[2]! > 510;
  const otro = c.map((v) => hex2(Math.floor((claro ? v * 6 + 5 : v * 4 + 1535) / 10))).join('');
  const paradas = [
    { color, en: 0 },
    { color: `#${otro.toUpperCase()}`, en: 100 },
  ];
  return textoDegradado({ radial, giro, paradas });
}

/** El mismo con otro color en su primera parada (`0`) o en la última (`1`). */
export function conExtremo(relleno: string, cual: 0 | 1, color: string): string {
  const d = leerDegradado(relleno);
  if (!d) return relleno;
  d.paradas[cual === 0 ? 0 : d.paradas.length - 1]!.color = color.toUpperCase();
  return textoDegradado(d);
}

const n4 = (n: number): number => {
  const r = Math.round(n * 10000) / 10000;
  return Object.is(r, -0) ? 0 : r;
};

/** Los extremos de uno lineal en la caja de 1×1: de borde a borde. */
export function extremosDegradado(giro: number): [number, number, number, number] {
  const a = (giro * Math.PI) / 180;
  const [c, s] = [Math.cos(a), Math.sin(a)];
  const l = (Math.abs(c) + Math.abs(s)) / 2;
  return [n4(0.5 - c * l), n4(0.5 - s * l), n4(0.5 + c * l), n4(0.5 + s * l)];
}

/** Lo que va del centro a la esquina: el radio de uno radial. */
export const RADIO_DEGRADADO = 0.7071;

/** El mismo degradado tiene siempre el mismo id: dos dibujos de una página que lo repiten se
 *  definen igual y da lo mismo cuál coja el navegador. */
export function idDegradado(relleno: string): string {
  let h = 0x811c9dc5; // FNV-1a
  for (const ch of relleno.toLowerCase()) h = Math.imul(h ^ ch.charCodeAt(0), 0x01000193) >>> 0;
  return `dg${h.toString(16).padStart(8, '0')}`;
}

/** Lo que se pone en `fill`: el color, o la referencia a su `<defs>`. */
export const pinturaDe = (relleno: string): string =>
  leerDegradado(relleno) ? `url(#${idDegradado(relleno)})` : relleno;

/** Su `<defs>`; '' si no es un degradado. */
export function defsDegradado(relleno: string | undefined): string {
  const d = leerDegradado(relleno);
  if (!d) return '';
  const id = idDegradado(relleno!);
  const paradas = d.paradas
    .map((p) => `<stop offset="${p.en}%" stop-color="${p.color}"/>`)
    .join('');
  if (d.radial)
    return `<defs><radialGradient id="${id}" cx="0.5" cy="0.5" r="${RADIO_DEGRADADO}">${paradas}</radialGradient></defs>`;
  const [x1, y1, x2, y2] = extremosDegradado(d.giro);
  return `<defs><linearGradient id="${id}" x1="${x1}" y1="${y1}" x2="${x2}" y2="${y2}">${paradas}</linearGradient></defs>`;
}

/** El mismo, como diccionario de sombreado de PDF, para una caja de 1×1. */
export function sombreadoPdf(d: Degradado): string {
  const f = (n: number): string => String(Math.round(n * 1000) / 1000);
  const rgb = (hex: string): string => canales(hex).map((v) => f(v / 255)).join(' '); // prettier-ignore
  const ps = [{ ...d.paradas[0]!, en: 0 }, ...d.paradas, { ...d.paradas.at(-1)!, en: 100 }];
  const tramos: string[] = [];
  const cortes: string[] = [];
  for (let i = 1; i < ps.length; i++) {
    const [a, b] = [ps[i - 1]!, ps[i]!];
    if (a.en === b.en) continue;
    if (tramos.length > 0) cortes.push(f(a.en / 100));
    tramos.push(
      `<< /FunctionType 2 /Domain [0 1] /C0 [${rgb(a.color)}] /C1 [${rgb(b.color)}] /N 1 >>`,
    );
  }
  const forma = d.radial
    ? `/ShadingType 3 /Coords [0.5 0.5 0 0.5 0.5 ${RADIO_DEGRADADO}]`
    : `/ShadingType 2 /Coords [${extremosDegradado(d.giro).join(' ')}]`;
  return (
    `<< ${forma} /ColorSpace /DeviceRGB /Extend [true true] /Function ` +
    `<< /FunctionType 3 /Domain [0 1] /Functions [${tramos.join(' ')}] /Bounds [${cortes.join(' ')}] ` +
    `/Encode [${tramos.map(() => '0 1').join(' ')}] >> >>`
  );
}
