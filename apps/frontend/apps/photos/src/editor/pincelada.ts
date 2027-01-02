/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * De lo que hace el puntero a lo que se guarda: menos puntos para la misma línea, y de dónde
 * se copia al corregir.
 */
import { luminancia, type RGB } from './color.js';
import { EN_EL_MARCO } from './compuestas.js';
import { camino } from './pintura.js';
import type { Plano } from './plano.js';
import { esDeRetoque, esZona, type Mascara, type Paso, type Trazo } from './receta.js';

export type Punto = readonly [number, number];

/** Cuatro decimales: media décima de píxel en la previa. */
export const redondeado = (v: number): number => Math.round(v * 1e4) / 1e4;
/**
 * Seis, que son los que distinguen una receta de otra: en la foto más grande, una centésima de píxel. Es
 * para los sitios del marco: con menos, lo que se pega a una guía no se queda en ella.
 */
export const preciso = (v: number): number => Math.round(v * 1e6) / 1e6;

/**
 * La misma línea con los puntos que hacen falta (Ramer-Douglas-Peucker): una receta tiene un
 * tope, y un trazo largo llega con cientos. `tolerancia`, en las unidades de los puntos.
 */
export function simplificada(puntos: readonly Punto[], tolerancia: number): Punto[] {
  if (puntos.length < 3) return [...puntos];
  const [a, b] = [puntos[0]!, puntos.at(-1)!];
  const [dx, dy] = [b[0] - a[0], b[1] - a[1]];
  const largo = dx * dx + dy * dy;
  let lejos = 0;
  let donde = 0;
  for (let i = 1; i < puntos.length - 1; i += 1) {
    const [px, py] = [puntos[i]![0] - a[0], puntos[i]![1] - a[1]];
    const s = largo > 0 ? Math.min(1, Math.max(0, (px * dx + py * dy) / largo)) : 0;
    const [ex, ey] = [px - s * dx, py - s * dy];
    // La raíz y no `hypot`: es la que redondea igual aquí y en Go, y con dos puntos igual de
    // lejos el último bit decide cuál se queda.
    const d = Math.sqrt(ex * ex + ey * ey);
    if (d > lejos) [lejos, donde] = [d, i];
  }
  if (lejos <= tolerancia) return [a, b];
  return [
    ...simplificada(puntos.slice(0, donde + 1), tolerancia).slice(0, -1),
    ...simplificada(puntos.slice(donde), tolerancia),
  ];
}

/** Un punto como se guarda. Fuera de la foto también se puede pintar, si el lienzo es mayor. */
export const alAlcance = (v: number): number =>
  redondeado(Math.min(EN_EL_MARCO[1], Math.max(EN_EL_MARCO[0], v)));

/** Un trazo listo para guardar; se nota menos de una vigésima parte de su grosor. */
export function trazoDe(
  puntos: readonly Punto[],
  radio: number,
  dureza: number,
  borrar: boolean,
): Trazo {
  return {
    radio: redondeado(radio),
    dureza: redondeado(dureza),
    ...(borrar ? { borrar } : {}),
    puntos: simplificada(puntos, radio / 20).flatMap(([x, y]) => [alAlcance(x), alAlcance(y)]),
  };
}

/** Lo que se ha rodeado; `null` si no encierra nada. Sin `fino`, a ojo: un píxel de la pantalla. */
export function zonaDe(puntos: readonly Punto[], borrar: boolean, fino = 0.0015): Trazo | null {
  const linea = simplificada(puntos, fino);
  if (linea.length < 3) return null;
  return {
    radio: 0,
    dureza: 0,
    ...(borrar ? { borrar } : {}),
    puntos: linea.flatMap(([x, y]) => [alAlcance(x), alAlcance(y)]),
  };
}

/** Los puntos de un rectángulo o una elipse, dados por dos esquinas. */
export function figuraEntre([x0, y0]: Punto, [x1, y1]: Punto, elipse: boolean): Punto[] {
  if (!elipse) {
    return [
      [x0, y0],
      [x1, y0],
      [x1, y1],
      [x0, y1],
    ];
  }
  return Array.from({ length: 96 }, (_, i) => {
    const a = (i / 96) * 2 * Math.PI;
    return [
      (x0 + x1) / 2 + ((x1 - x0) / 2) * Math.cos(a),
      (y0 + y1) / 2 + ((y1 - y0) / 2) * Math.sin(a),
    ];
  });
}

/**
 * Añade un trazo a la máscara de un paso, que pasa a ser de pincel si no lo era. Al retoque
 * recortado por una selección, en su pincel, que es la primera parte.
 */
export function conTrazo(p: Paso, trazo: Trazo): Paso {
  const con = (k: Mascara | undefined): Mascara =>
    k?.tipo === 'pincel'
      ? { ...k, trazos: [...(k.trazos ?? []), trazo] }
      : { tipo: 'pincel', trazos: [trazo] };
  const { mascara } = p;
  const pincel = esDeRetoque(p) ? mascara?.partes?.[0] : undefined;
  return {
    ...p,
    mascara: pincel ? { ...mascara!, partes: mascara!.partes!.with(0, con(pincel)) } : con(mascara),
  };
}

/** Los puntos de un trazo en píxeles; los de una zona, seguidos a lo largo de su línea. */
function enSuLinea(t: Trazo, w: number, h: number): [number[], number[]] {
  const puntos = camino(t);
  const xs = puntos.filter((_, i) => i % 2 === 0).map((x) => x * w);
  const ys = puntos.filter((_, i) => i % 2 === 1).map((y) => y * h);
  if (!esZona(t)) return [xs, ys];
  const [us, vs]: [number[], number[]] = [[], []];
  for (const [i, x] of xs.entries()) {
    const j = (i + 1) % xs.length;
    const n = Math.max(1, Math.ceil(Math.hypot(xs[j]! - x, ys[j]! - ys[i]!) / 6));
    for (let k = 0; k < n; k += 1) {
      us.push(x + ((xs[j]! - x) * k) / n);
      vs.push(ys[i]! + ((ys[j]! - ys[i]!) * k) / n);
    }
  }
  return [us, vs];
}

/** ¿Queda (x, y) dentro de la línea que cierran esos puntos? */
function encierra(xs: readonly number[], ys: readonly number[], x: number, y: number): boolean {
  let dentro = false;
  for (const [i, x0] of xs.entries()) {
    const j = (i + 1) % xs.length;
    const [y0, y1] = [ys[i]!, ys[j]!];
    if (y0 <= y !== y1 <= y && x < x0 + ((y - y0) * (xs[j]! - x0)) / (y1 - y0)) dentro = !dentro;
  }
  return dentro;
}

/** ¿Se ha pulsado dentro de lo que rodea una zona? Los dos, en fracciones de la foto. */
export const enLaZona = ({ puntos = [] }: Trazo, [x, y]: Punto): boolean =>
  encierra(
    puntos.filter((_, i) => i % 2 === 0),
    puntos.filter((_, i) => i % 2 === 1),
    x,
    y,
  );

/** Un trazo llevado `d` a otro sitio. */
export const trazoMovido = (t: Trazo, d: Punto): Trazo => ({
  ...t,
  puntos: camino(t).map((v, i) => alAlcance(v + d[i % 2]!)),
});

/** El centro de lo que ocupan unos trazos. */
export function centroDe(trazos: readonly Trazo[]): Punto {
  const en = (eje: number): number => {
    const v = trazos.flatMap((t) => camino(t).filter((_, i) => i % 2 === eje));
    return v.length > 0 ? (Math.min(...v) + Math.max(...v)) / 2 : 0.5;
  };
  return [en(0), en(1)];
}

const DIRECCIONES = 16;

/**
 * De dónde copiar para tapar un trazo, de mejor a peor: los trozos de alrededor cuyo borde se
 * parece más al de la zona, y a igual parecido, los más cercanos. `foto` es la de partida,
 * reducida; lo que devuelve, en fracciones de ella.
 */
export function origenesPara(foto: Plano, t: Trazo): Punto[] {
  const { width: w, height: h, data } = foto;
  const largo = Math.max(w, h);
  const zona = esZona(t);
  const r = Math.max(2, (zona ? 0.008 : t.radio) * largo);
  const [xs, ys] = enSuLinea(t, w, h);
  const [x0, x1] = [Math.min(...xs) - r, Math.max(...xs) + r];
  const [y0, y1] = [Math.min(...ys) - r, Math.max(...ys) + r];
  // El borde de la zona: lo que rodea a cada punto del trazo y no tapa ningún otro.
  const borde: Punto[] = [];
  for (const [i, x] of xs.entries()) {
    for (let k = 0; k < 24; k += 1) {
      const a = (k / 24) * 2 * Math.PI;
      const [px, py] = [x + Math.cos(a) * r * 1.25, ys[i]! + Math.sin(a) * r * 1.25];
      if (px < 0 || py < 0 || px >= w || py >= h) continue;
      if (xs.some((qx, j) => Math.hypot(px - qx, py - ys[j]!) < r * 1.1)) continue;
      if (zona && encierra(xs, ys, px, py)) continue;
      borde.push([px, py]);
    }
  }
  const en = (x: number, y: number): RGB => {
    const o = 4 * (Math.floor(y) * w + Math.floor(x));
    return [data[o]! / 255, data[o + 1]! / 255, data[o + 2]! / 255];
  };
  const candidatos: { d: Punto; coste: number }[] = [];
  for (const lejos of [1.15, 1.6, 2.4]) {
    for (let k = 0; k < DIRECCIONES; k += 1) {
      const a = (k / DIRECCIONES) * 2 * Math.PI;
      // Lo justo para que el trozo copiado no pise la zona, en cada dirección.
      const salto =
        Math.min(
          (x1 - x0) / Math.max(1e-6, Math.abs(Math.cos(a))),
          (y1 - y0) / Math.max(1e-6, Math.abs(Math.sin(a))),
        ) * lejos;
      const [dx, dy] = [Math.cos(a) * salto, Math.sin(a) * salto];
      if (x0 + dx < 0 || y0 + dy < 0 || x1 + dx > w || y1 + dy > h) continue;
      let coste = 0;
      for (const [x, y] of borde) {
        const [aqui, alli] = [en(x, y), en(x + dx, y + dy)];
        // La luz la iguala corregir; lo que no arregla es otro color u otra textura.
        coste +=
          Math.abs(luminancia(aqui) - luminancia(alli)) +
          2 * Math.abs(aqui[0] - aqui[2] - (alli[0] - alli[2]));
      }
      candidatos.push({
        d: [redondeado(dx / w), redondeado(dy / h)],
        coste: coste / Math.max(1, borde.length) + 0.01 * lejos,
      });
    }
  }
  return candidatos.sort((a, b) => a.coste - b.coste).map((c) => c.d);
}
