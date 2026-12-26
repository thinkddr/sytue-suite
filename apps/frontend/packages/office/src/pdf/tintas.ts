/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Una página separada en tintas (`pdftintas.go`): cuánta hay de cada una en cada punto. Con las
 * planchas aquí, quitar una, marcar lo que se pasa o preguntar por un punto no vuelve al motor.
 */
import { base64ABytes } from '../lib/base64';
import type { QueSeImprime } from './visor';

/** Qué página se separa y cómo; lo que falta lo pone el motor. */
export interface OpcionesDeTintas {
  /** Desde uno. */
  pagina: number;
  escala?: number | undefined;
  condicion?: string | undefined;
  /** Un ICC de cuatro tintas, en base64. */
  perfil?: string | undefined;
  anotaciones?: QueSeImprime | undefined;
  /** `0` pinta como si nada sobreimprimiera. */
  sobreimpresion?: '0' | undefined;
}

/** Como lo contesta el motor: lo binario, en base64. */
export interface TintasDeLaPagina {
  ancho: number;
  alto: number;
  lado: number;
  papel: string;
  /** La tinta que aguanta el papel, en tanto por ciento. */
  tope: number;
  tintas: { nombre: string; directa: boolean; pasos: string; plano: string }[];
}

export interface Plancha {
  nombre: string;
  /** Una de las que no salen de las cuatro de siempre. */
  directa: boolean;
  /** Su color en pantalla, tres por paso, de no haber a haberla toda. */
  pasos: Uint8Array;
  /** Cuánta hay en cada punto, de 0 a 255, fila a fila desde arriba. */
  puntos: Uint8Array;
}

export interface PaginaEnTintas {
  ancho: number;
  alto: number;
  tope: number;
  /** Cian, magenta, amarillo y negro, y detrás las directas. */
  planchas: Plancha[];
  /** El color de cada mezcla de las cuatro primeras: `lado`⁴ muestras de tres. */
  papel: Uint8Array;
  lado: number;
}

async function desinflar(datos: Uint8Array<ArrayBuffer>, cuantos: number): Promise<Uint8Array> {
  const flujo = new Blob([datos]).stream().pipeThrough(new DecompressionStream('deflate'));
  const salida = new Uint8Array(await new Response(flujo).arrayBuffer());
  if (salida.length !== cuantos) throw new Error('ink plate size mismatch');
  return salida;
}

export async function leerTintas(t: TintasDeLaPagina): Promise<PaginaEnTintas> {
  return {
    ancho: t.ancho,
    alto: t.alto,
    tope: t.tope,
    lado: t.lado,
    papel: base64ABytes(t.papel),
    planchas: await Promise.all(
      t.tintas.map(async ({ nombre, directa, pasos, plano }) => ({
        nombre,
        directa,
        pasos: base64ABytes(pasos),
        puntos: await desinflar(base64ABytes(plano), t.ancho * t.alto),
      })),
    ),
  };
}

/** Lo que hay de cada tinta en un punto, en tanto por ciento, o nada si cae fuera. */
export function tintasEn(p: PaginaEnTintas, x: number, y: number): number[] | undefined {
  const [c, f] = [Math.floor(x), Math.floor(y)];
  if (!(c >= 0 && f >= 0 && c < p.ancho && f < p.alto)) return undefined;
  return p.planchas.map((t) => (t.puntos[f * p.ancho + c]! * 100) / 255);
}

export interface VistaDeTintas {
  /** Las planchas que no se ven, por su orden. */
  quitadas: ReadonlySet<number>;
  /** Con él, los puntos en que las que se ven suman más, en tanto por ciento, van de `marca`. */
  tope?: number | undefined;
  marca?: readonly [number, number, number] | undefined;
}

/** Junta las planchas como se verían en el papel: `(*PaginaEnTintas).Componer`, en RGBA. */
export function componerTintas(
  p: PaginaEnTintas,
  v: VistaDeTintas,
): Uint8ClampedArray<ArrayBuffer> {
  const salida = new Uint8ClampedArray(p.ancho * p.alto * 4);
  const planchas = p.planchas.map((t, k) => (v.quitadas.has(k) ? undefined : t.puntos));
  const tope = v.tope === undefined ? Infinity : Math.round((v.tope * 255) / 100);
  const marca = v.marca ?? [255, 0, 0];
  const n = planchas.length;
  const color = colorDeTintas(p);
  // El último punto distinto: una hoja es casi toda papel, y lo demás, casi todo liso.
  const previo = new Uint8Array(n);
  let visto = color(previo);
  let suma = 0;
  for (let q = 0, i = 0; i < salida.length; q++, i += 4) {
    let igual = true;
    for (let k = 0; k < n; k++) {
      const x = planchas[k]?.[q] ?? 0;
      if (x !== previo[k]) {
        igual = false;
        suma += x - previo[k]!;
        previo[k] = x;
      }
    }
    if (!igual) visto = color(previo);
    const pasa = suma > tope;
    salida[i] = pasa ? marca[0] : visto[0]!;
    salida[i + 1] = pasa ? marca[1] : visto[1]!;
    salida[i + 2] = pasa ? marca[2] : visto[2]!;
    salida[i + 3] = 255;
  }
  return salida;
}

/**
 * Lo que suman las que se ven donde más hay, y en qué parte de la página pasan del tope: las dos,
 * en tanto por ciento.
 */
export function cargaDeTinta(
  p: PaginaEnTintas,
  quitadas: ReadonlySet<number>,
  tope: number,
): { maxima: number; pasa: number } {
  const suma = new Uint16Array(p.ancho * p.alto);
  p.planchas.forEach(({ puntos }, k) => {
    if (!quitadas.has(k)) for (let q = 0; q < suma.length; q++) suma[q]! += puntos[q]!;
  });
  const limite = Math.round((tope * 255) / 100);
  let [maxima, pasan] = [0, 0];
  for (const x of suma) {
    if (x > maxima) maxima = x;
    if (x > limite) pasan++;
  }
  return { maxima: (maxima * 100) / 255, pasa: (pasan * 100) / Math.max(1, suma.length) };
}

/** De qué color se ve un punto con esas tintas. El resultado se reescribe en cada llamada. */
function colorDeTintas(p: PaginaEnTintas): (tintas: Uint8Array) => Float64Array {
  const { lado, papel, planchas } = p;
  // Con cada cantidad: en qué casilla de la muestra cae, y cuánto pasa de ella.
  const casillas = new Int32Array(256);
  const restos = new Float64Array(256);
  for (let x = 0; x < 256; x++) {
    const en = (x / 255) * (lado - 1);
    casillas[x] = Math.min(Math.floor(en), lado - 2);
    restos[x] = en - casillas[x]!;
  }
  const [saltoC, saltoM, saltoY, saltoK] = [3 * lado ** 3, 3 * lado ** 2, 3 * lado, 3];
  const c = new Float64Array(3);
  return (tintas) => {
    const cian = tintas[0]!;
    const magenta = tintas[1]!;
    const amarillo = tintas[2]!;
    const negro = tintas[3]!;
    const fc = restos[cian]!;
    const fm = restos[magenta]!;
    const fy = restos[amarillo]!;
    const fk = restos[negro]!;
    const primera =
      casillas[cian]! * saltoC +
      casillas[magenta]! * saltoM +
      casillas[amarillo]! * saltoY +
      casillas[negro]! * saltoK;
    let r = 0;
    let g = 0;
    let b = 0;
    // Las dieciséis esquinas de la casilla, cada una con lo que pesa.
    for (let esquina = 0; esquina < 16; esquina++) {
      const peso =
        ((esquina & 1) === 0 ? 1 - fc : fc) *
        ((esquina & 2) === 0 ? 1 - fm : fm) *
        ((esquina & 4) === 0 ? 1 - fy : fy) *
        ((esquina & 8) === 0 ? 1 - fk : fk);
      if (peso === 0) continue;
      const sitio =
        primera +
        (esquina & 1) * saltoC +
        ((esquina >> 1) & 1) * saltoM +
        ((esquina >> 2) & 1) * saltoY +
        (esquina >> 3) * saltoK;
      r += peso * papel[sitio]!;
      g += peso * papel[sitio + 1]!;
      b += peso * papel[sitio + 2]!;
    }
    c[0] = r;
    c[1] = g;
    c[2] = b;
    for (let k = 4; k < tintas.length; k++) {
      if (tintas[k] === 0) continue;
      const { pasos } = planchas[k]!;
      const ultimo = pasos.length / 3 - 1;
      const x = (tintas[k]! / 255) * ultimo;
      const paso = Math.min(Math.floor(x), ultimo - 1);
      for (let j = 0; j < 3; j++) {
        const de = pasos[3 * paso + j]!;
        c[j]! *= (de + (x - paso) * (pasos[3 * paso + 3 + j]! - de)) / 255;
      }
    }
    return c;
  };
}
