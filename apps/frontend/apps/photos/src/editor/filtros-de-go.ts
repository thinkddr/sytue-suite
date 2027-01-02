/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los ajustes y filtros que solo están escritos en Go (ADR 0106): aquí, lo que admite cada
 * uno, idéntico a `model/filtros.go`, que es donde se cuenta qué hacen.
 */
import { COLOR, curva, EN_EL_MARCO, limites, numero, primero, type Limites } from './compuestas.js';
import { NUMEROS_DE_ANCLA, RANGOS_DE_FORMA } from './deformar.js';

export const RANGOS_DE_FILTROS = limites({
  // Luz y color.
  brillo: { valor: [-1, 1] },
  lucesysombras: {
    sombras: [-1, 1],
    rangosombras: [0, 1],
    luces: [-1, 1],
    rangoluces: [0, 1],
    radio: [0, 0.1],
  },
  recolorear: { tono: [0, 360], saturacion: [0, 1], luminosidad: [-1, 1] },
  solarizar: { umbral: [0, 1] },
  normales: { fuerza: [0, 4], angulo: [-180, 180], invertirx: [0, 1], invertiry: [0, 1] },
  transparencia: { modo: [0, 3] },
  // Detalle y ruido.
  mediana: { radio: [0, 0.05] },
  bilateral: { radio: [0, 0.1], tolerancia: [0.01, 1] },
  extremo: { modo: [0, 1], radio: [0, 0.05], redondo: [0, 1] },
  polvo: { radio: [0, 0.02], tolerancia: [0, 1] },
  matriz: { tamanyo: [0, 0.02], constante: [-1, 1] },
  frecuencias: { cantidad: [0, 1] },
  desentrelazar: { modo: [0, 1] },
  difundir: { radio: [0, 0.05] },
  nubes: {
    tamanyo: [0.005, 2],
    octavas: [1, 10],
    persistencia: [0, 1],
    semilla: [0, 999],
    r0: [0, 1],
    g0: [0, 1],
    b0: [0, 1],
    r1: [0, 1],
    g1: [0, 1],
    b1: [0, 1],
  },
  // Desenfoques que no son iguales en toda la foto.
  profundidad: {
    modo: [0, 1],
    radio: [0, 0.1],
    x: EN_EL_MARCO,
    y: EN_EL_MARCO,
    ancho: [0.001, 2],
    alto: [0.001, 2],
    angulo: [-180, 180],
    difuminado: [0, 1],
  },
  campo: {},
  // Los que mueven los píxeles.
  afin: {
    dx: [-1, 1],
    dy: [-1, 1],
    escala: [0.05, 5],
    escalay: [0.05, 5],
    angulo: [-180, 180],
    fuera: [0, 3],
  },
  cizalla: { horizontal: [-1, 1], vertical: [-1, 1], fuera: [0, 3] },
  polar: { modo: [0, 1] },
  espejos: {
    numero: [1, 24],
    x: EN_EL_MARCO,
    y: EN_EL_MARCO,
    angulo: [-180, 180],
    giro: [-180, 180],
  },
  desplazar: {
    modo: [0, 2],
    dx: [-0.5, 0.5],
    dy: [-0.5, 0.5],
    radio: [0, 0.1],
    fuera: [0, 3],
  },
  ecuaciones: { p1: [-1, 1], p2: [-1, 1], p3: [-1, 1], fuera: [0, 3] },
  ...RANGOS_DE_FORMA,
  // Los que dibujan con lo que hay.
  procedural: { p1: [-1, 1], p2: [-1, 1], p3: [-1, 1] },
  voronoi: { tamanyo: [0.002, 0.5], grosor: [0, 0.05], ...COLOR },
  tramado: { modo: [0, 1], tamanyo: [0, 0.02] },
  iluminacion: {
    difusa: [0, 2],
    ambiente: [0, 1],
    ra: [0, 1],
    ga: [0, 1],
    ba: [0, 1],
    especular: [0, 2],
    brillo: [1, 128],
    rs: [0, 1],
    gs: [0, 1],
    bs: [0, 1],
    textura: [0, 5],
  },
});
export type TipoFiltro = keyof typeof RANGOS_DE_FILTROS;

/** ¿Es de los que solo sabe pintar el núcleo? */
export const esFiltroDeGo = (tipo: string): tipo is TipoFiltro => tipo in RANGOS_DE_FILTROS;

/** Lo que se añadió a pasos que ya había: el que falta, o vale cero, los deja como eran. */
export const DE_MAS: Partial<Record<string, Limites>> = {
  desenfoque: { modo: [0, 2] },
  bordes: { modo: [0, 2] },
  grano: { modo: [0, 2], encolor: [0, 1] },
  semitono: { modo: [0, 2], encolor: [0, 1] },
  neblina: { distancia: [0, 1], exposicion: [-2, 2] },
  byn: { amarillo: [-1, 1], cian: [-1, 1], magenta: [-1, 1] },
  ruido: { color: [0, 1], detalle: [0, 1] },
};

/** Lo que lleva en `puntos` un paso que no es una curva: fichas de unos cuantos números. */
export interface ListaDeNumeros {
  de: readonly (readonly [number, number])[];
  /** Entre la primera y la última; con `justas`, solo esas. */
  cuantas: readonly [number, number];
  justas?: true;
  /** Cuáles eligen de una lista. */
  enteros?: readonly number[];
}

export const NUMEROS_DE_PASO: Partial<Record<string, ListaDeNumeros>> = {
  matriz: { de: [[-100, 100]], cuantas: [9, 25], justas: true },
  /** Sitio y radio. */
  campo: {
    de: [EN_EL_MARCO, EN_EL_MARCO, [0, 0.1]],
    cuantas: [1, 16],
  },
  anclas: NUMEROS_DE_ANCLA,
  /** La onda, en ciclos por lado largo, y las que se le parecen. */
  frecuencias: {
    de: [
      [-8192, 8192],
      [-8192, 8192],
      [0.5, 2000],
    ],
    cuantas: [0, 12],
  },
  /** Clase, sitio, a dónde mira, altura, abertura, borde, color y fuerza. */
  iluminacion: {
    de: [
      [0, 2],
      EN_EL_MARCO,
      EN_EL_MARCO,
      EN_EL_MARCO,
      EN_EL_MARCO,
      [0.01, 2],
      [1, 90],
      [0, 1],
      [0, 1],
      [0, 1],
      [0, 1],
      [0, 4],
    ],
    cuantas: [1, 8],
    enteros: [0],
  },
};

/** ¿Está lo que hace escrito en su texto? */
export const conFormula = (tipo: string): boolean => tipo === 'ecuaciones' || tipo === 'procedural';

/** Los de cualquier paso menos `curvas`, a la que no le pueden faltar; a una cizalla, sí. */
export function validaPuntos(tipo: string, puntos: readonly number[] = []): string | null {
  const lista = NUMEROS_DE_PASO[tipo];
  if (tipo === 'cizalla') return curva('una curva', puntos);
  if (!lista) return puntos.length > 0 ? `${tipo} no lleva puntos` : null;
  const { de, cuantas, justas, enteros } = lista;
  const n = puntos.length / de.length;
  const [min, max] = cuantas;
  if (!Number.isInteger(n) || n < min || n > max || (justas && !cuantas.includes(n))) {
    return `a ${tipo} le sobran o le faltan números`;
  }
  return primero(
    puntos.entries(),
    ([i, v]) =>
      numero(`${tipo}.puntos`, v, de[i % de.length]!) ??
      (enteros?.includes(i % de.length) && !Number.isInteger(v)
        ? `${tipo}.puntos = ${v}, y es una opción de una lista`
        : null),
  );
}
