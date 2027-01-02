/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las reglas, la cuadrícula, los márgenes y las columnas que se dibujan encima de una foto. La misma
 * cuenta que `apps/nucleo/photos/ayudas`, y los dos pasan los casos de su `testdata/casos.json`: es
 * para cada movimiento del puntero, y no puede esperar a que conteste el núcleo. Todo va en píxeles
 * del marco.
 */
import { REJILLA } from './ayudas.js';
import type { Punto } from './pincelada.js';

export type Tramo = readonly [Punto, Punto];
/** Izquierda, arriba, derecha y abajo. */
export type Rect = readonly [number, number, number, number];
type Params = Record<string, number>;

/** Cada cuánto va una marca, y en cuántas partes se divide lo que hay entre dos. */
export interface Compas {
  cada: number;
  partes: number;
}

/** Lo menos que hay entre dos marcas con número, en píxeles de la pantalla. */
const ANCHO_DE_MARCA = 64;

/** Quita el ruido de un seno que tenía que ser cero. */
export const limpio = (v: number): number =>
  Math.abs(v - Math.round(v)) < 1e-12 ? Math.round(v) + 0 : v;
const redondo = (v: number): number => Math.round(v * 1e6) / 1e6 + 0;
const enRadianes = (grados: number): number => (grados * Math.PI) / 180;

/**
 * El de una regla: `unidad` son los píxeles del marco que hay en una de las suyas, y `escala`, los de
 * la pantalla que ocupa cada uno. Las marcas con número van de 1, 2 o 5 en 1, 2 o 5, y en píxeles
 * nunca hay menos de uno.
 */
export function compasDe(unidad: number, escala: number, enteras: boolean): Compas {
  const cabe = ANCHO_DE_MARCA / (unidad * escala);
  const diez = 10 ** Math.floor(Math.log10(cabe));
  const [n, partes] = (
    [
      [1, 10],
      [2, 4],
      [5, 5],
    ] as const
  ).find(([k]) => k * diez >= cabe * (1 - 1e-9)) ?? [10, 10];
  const cada = n * diez;
  if (!enteras || cada >= partes) return { cada, partes };
  const entera = Math.max(1, Math.round(cada));
  return { cada: entera, partes: entera };
}

/** Unas líneas paralelas: hacia dónde van, en radianes, por dónde pasa una y lo que hay entre dos. */
export interface Familia extends Compas {
  rumbo: number;
  origen: Punto;
}

/** Hacia dónde se separan. */
export const normalDe = (f: Familia): Punto => [
  limpio(-Math.sin(f.rumbo)),
  limpio(Math.cos(f.rumbo)),
];

/** A cuánto queda un punto de la que pasa por el origen. */
export function lejosDe(f: Familia, [x, y]: Punto): number {
  const [nx, ny] = normalDe(f);
  return (x - f.origen[0]) * nx + (y - f.origen[1]) * ny;
}

/** La familia con las que se ven: `minimo` es lo menos que puede haber entre dos. */
export function fina(f: Familia, minimo: number): Familia {
  let { cada } = f;
  while (cada < minimo) cada *= 2;
  return { ...f, cada, partes: f.cada / f.partes < minimo ? 1 : f.partes };
}

/** Lo que mide una casilla, y en cuántas partes se divide, mientras no se diga otra cosa. */
export const CADA_DE_OFICIO = 0.05;
export const PARTES_DE_OFICIO = 4;
/** La elevación con la que las tres aristas de un cubo se ven iguales. */
export const ISOMETRICA = 35.264389682754654;
/** Hacia dónde va cada eje, mientras no se diga otra cosa: los de una isométrica. */
export const EJES_DE_OFICIO = [30, 150, -90] as const;

type Ejes = readonly [Punto, Punto, Punto];

/** Los de una cuadrícula de dos o de tres ejes, en píxeles: hacia dónde va cada uno y cuánto. */
export function ejesDe(q: Params, [w, h]: Punto): Ejes {
  const largo = Math.max(w, h);
  const cada = (q.cada1 ?? CADA_DE_OFICIO) * largo;
  if (q.rejilla === REJILLA.cubo) return deCubo(q, cada);
  return EJES_DE_OFICIO.map((si, i) => {
    const a = enRadianes(q[`angulo${i + 1}`] ?? si);
    const suya = q[`cada${i + 1}`];
    const k = suya === undefined ? cada : suya * largo;
    return [limpio(Math.cos(a)) * k, limpio(Math.sin(a)) * k];
  }) as unknown as Ejes;
}

/** Las tres aristas de un cubo de ese lado, como se ve girado. */
function deCubo(q: Params, lado: number): Ejes {
  const [e, o, a] = [q.elevacion ?? ISOMETRICA, q.orientacion ?? 45, q.alabeo ?? 0].map(enRadianes);
  const [se, so, co] = [Math.sin(e!), Math.sin(o!), Math.cos(o!)];
  const [sa, ca] = [Math.sin(a!), Math.cos(a!)];
  return [
    [co, so * se],
    [-so, co * se],
    [0, -Math.cos(e!)],
  ].map(([x, y]) => [lado * (x! * ca - y! * sa), lado * (x! * sa + y! * ca)]) as unknown as Ejes;
}

/** De tres ejes, por plano: la que va con el primero de cada pareja se repite siguiendo el segundo. */
const PAREJAS = [
  [
    [0, 1],
    [1, 0],
    [2, 0],
  ],
  [
    [0, 1],
    [1, 0],
  ],
  [
    [0, 2],
    [2, 0],
  ],
  [
    [1, 2],
    [2, 1],
  ],
] as const;

/** Las líneas de la cuadrícula; `reglas` son los compases de las dos, en píxeles, para la automática. */
export function familiasDe(
  q: Params,
  hoja: Punto,
  reglas: readonly [Compas, Compas],
): readonly Familia[] {
  const largo = Math.max(...hoja);
  const en = (x = 0, y = 0): Punto => [x * hoja[0], y * hoja[1]];
  const centro = en(q.centrox, q.centroy);
  const partes = (n: number): number => q[`partes${n}`] ?? q.partes1 ?? PARTES_DE_OFICIO;
  const clase = q.rejilla ?? REJILLA.automatica;
  if (clase < REJILLA.dosEjes) {
    const derechas = (origen: Punto, x: Compas, y: Compas): readonly Familia[] => [
      { rumbo: Math.PI / 2, origen, ...x },
      { rumbo: 0, origen, ...y },
    ];
    if (clase === REJILLA.automatica) return derechas(en(q.origenx, q.origeny), ...reglas);
    const cada = q.cada1 ?? CADA_DE_OFICIO;
    const x = { cada: cada * largo, partes: partes(1) };
    return clase === REJILLA.cuadrada
      ? derechas(centro, x, x)
      : derechas(centro, x, { cada: (q.cada2 ?? cada) * largo, partes: partes(2) });
  }
  const ejes = ejesDe(q, hoja);
  const parejas = PAREJAS[clase === REJILLA.dosEjes ? 1 : (q.plano ?? 0)]!;
  return parejas
    .map(([de, por]) => {
      const rumbo = Math.atan2(ejes[de][1], ejes[de][0]);
      const f = { rumbo, origen: centro, cada: 0, partes: partes(por + 1) };
      const [nx, ny] = normalDe(f);
      return { ...f, cada: Math.abs(nx * ejes[por][0] + ny * ejes[por][1]) };
    })
    .filter((f) => f.cada > 1e-6 * largo);
}

/** Las de una familia que cruzan la hoja: las que van entre casillas y las que las dividen. */
export function lineasDeFamilia(f: Familia, hoja: Punto): { gruesas: Tramo[]; finas: Tramo[] } {
  const [w, h] = hoja;
  const n = normalDe(f);
  const lejos = [
    [0, 0],
    [w, 0],
    [0, h],
    [w, h],
  ].map((p) => lejosDe(f, p as unknown as Punto));
  const [desde, hasta] = [Math.min(...lejos), Math.max(...lejos)];
  const cada = f.cada / f.partes;
  const sale = { gruesas: [] as Tramo[], finas: [] as Tramo[] };
  for (let i = Math.ceil(desde / cada - 1e-6); i * cada <= hasta + 1e-6; i++) {
    const d = i * cada;
    const t = cruzando([f.origen[0] + n[0] * d, f.origen[1] + n[1] * d], [n[1], -n[0]], hoja);
    (i % f.partes === 0 ? sale.gruesas : sale.finas).push(t);
  }
  return sale;
}

/** Lo que se ve en la hoja de la recta que pasa por `p` hacia `d`. */
function cruzando(p: Punto, d: Punto, hoja: Punto): Tramo {
  let [desde, hasta] = [-Infinity, Infinity];
  for (const eje of [0, 1] as const) {
    if (d[eje] === 0) continue; // va por dentro de la hoja: solo se piden las suyas
    const [a, b] = [-p[eje] / d[eje], (hoja[eje] - p[eje]) / d[eje]];
    desde = Math.max(desde, Math.min(a, b));
    hasta = Math.min(hasta, Math.max(a, b));
  }
  const en = (t: number): Punto => [p[0] + d[0] * t, p[1] + d[1] * t];
  return [en(desde), en(hasta)];
}

/** Lo que queda dentro de los márgenes, si hay alguno. */
export function margenesDe(q: Params, [w, h]: Punto): Rect | undefined {
  const l = Math.max(w, h);
  const { izquierda = 0, arriba = 0, derecha = 0, abajo = 0 } = q;
  const c: Rect = [izquierda * l, arriba * l, w - derecha * l, h - abajo * l];
  const hay = izquierda + arriba + derecha + abajo > 0;
  return hay && c[2] > c[0] && c[3] > c[1] ? c : undefined;
}

/** Las casillas de las columnas y las filas, entre los márgenes; ninguna si solo hay una. */
export function casillasDe(q: Params, hoja: Punto): readonly Rect[] {
  const [x0, y0, x1, y1] = margenesDe(q, hoja) ?? [0, 0, ...hoja];
  const { columnas = 1, filas = 1 } = q;
  if (columnas * filas <= 1) return [];
  const medianil = (q.medianil ?? 0) * Math.max(...hoja);
  const ancho = (x1 - x0 - (columnas - 1) * medianil) / columnas;
  const alto = (y1 - y0 - (filas - 1) * medianil) / filas;
  if (ancho <= 0 || alto <= 0) return [];
  return Array.from({ length: columnas * filas }, (_, n) => {
    const x = x0 + (n % columnas) * (ancho + medianil);
    const y = y0 + Math.floor(n / columnas) * (alto + medianil);
    return [x, y, x + ancho, y + alto];
  });
}

/** Una marca de una regla: dónde cae, su número y si se escribe. */
export interface Marca {
  en: number;
  valor: number;
  conta: boolean;
}

/** Las de una regla de `desde` a `hasta`, con el cero en `origen`. */
export function marcasDe(
  desde: number,
  hasta: number,
  origen: number,
  unidad: number,
  c: Compas,
): readonly Marca[] {
  const cada = c.cada / c.partes;
  const paso = cada * unidad;
  const marcas: Marca[] = [];
  for (
    let i = Math.ceil((desde - origen) / paso - 1e-9);
    origen + i * paso <= hasta + 1e-9 * paso;
    i++
  )
    marcas.push({ en: origen + i * paso, valor: redondo(i * cada), conta: i % c.partes === 0 });
  return marcas;
}

/** La marca más cercana a un sitio. */
export function aLaMarca(v: number, origen: number, unidad: number, c: Compas): number {
  const paso = (c.cada / c.partes) * unidad;
  return origen + Math.round((v - origen) / paso) * paso;
}

/**
 * Hacia dónde se deja ir una línea con Mayús, en grados de 0 a 180: a nivel, a plomo, en diagonal y
 * siguiendo los ejes de la cuadrícula y, entre dos seguidos, en tantas partes como diga `medios`.
 */
export function rumbosDe(q: Params, hoja: Punto): readonly number[] {
  const rumbos = [0, 45, 90, 135];
  const clase = q.rejilla ?? REJILLA.automatica;
  if (clase >= REJILLA.dosEjes) {
    const suyos = ejesDe(q, hoja)
      .slice(0, clase === REJILLA.dosEjes ? 2 : 3)
      .map(([x, y]) => redondo(((Math.atan2(y, x) * 180) / Math.PI + 360) % 180))
      .toSorted((a, b) => a - b);
    const medios = q.medios ?? 1;
    for (const [i, a] of suyos.entries()) {
      const b = suyos[(i + 1) % suyos.length]!;
      const hasta = b <= a ? b + 180 : b;
      for (let k = 0; k < medios; k++) rumbos.push(redondo(a + ((hasta - a) * k) / medios) % 180);
    }
  }
  return [...new Set(rumbos)].toSorted((a, b) => a - b);
}
