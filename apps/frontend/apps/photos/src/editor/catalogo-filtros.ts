/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo del catálogo (`catalogo.ts`) que es de los ajustes y filtros de `filtros-de-go.ts`: cómo
 * se llaman, con qué empiezan y cómo son sus mandos.
 */
import type { PhotosMessageKey as Clave } from '../i18n/index.js';
import type { Formato } from './catalogo.js';
import { INICIAL_DE_FORMA } from './deformar.js';
import type { TipoFiltro } from './filtros-de-go.js';
import type { Paso, TipoPaso } from './receta.js';

export const ROTULO_FILTRO: Record<TipoFiltro, Clave> = {
  brillo: 'editor.brightness',
  lucesysombras: 'editor.shadowsHighlights',
  recolorear: 'editor.recolor',
  solarizar: 'editor.solarize',
  normales: 'editor.normals',
  transparencia: 'editor.matte',
  mediana: 'editor.median',
  bilateral: 'editor.bilateral',
  extremo: 'editor.minMax',
  polvo: 'editor.dustScratches',
  matriz: 'editor.customKernel',
  frecuencias: 'editor.frequencies',
  desentrelazar: 'editor.deinterlace',
  difundir: 'editor.scatter',
  nubes: 'editor.clouds',
  profundidad: 'editor.depthOfField',
  campo: 'editor.fieldBlur',
  afin: 'editor.affine',
  cizalla: 'editor.shear',
  polar: 'editor.polar',
  espejos: 'editor.mirrors',
  desplazar: 'editor.displace',
  ecuaciones: 'editor.equations',
  malla: 'editor.meshWarp',
  planos: 'editor.perspective',
  esfera: 'editor.sphere',
  anclas: 'editor.pins',
  proyeccion: 'editor.projection',
  procedural: 'editor.procedural',
  voronoi: 'editor.voronoi',
  tramado: 'editor.dither',
  iluminacion: 'editor.lighting',
};

/** Un foco que entra por arriba a la izquierda y apunta al centro. */
const UN_FOCO = [0, 0.2, 0.1, 0.5, 0.5, 0.5, 35, 0.6, 1, 1, 1, 1] as const;

export const INICIAL_FILTRO: Record<TipoFiltro, Omit<Paso, 'tipo'>> = {
  brillo: { params: { valor: 0.3 } },
  lucesysombras: {
    params: { sombras: 0.4, rangosombras: 0.5, luces: -0.3, rangoluces: 0.5, radio: 0.03 },
  },
  recolorear: { params: { tono: 210, saturacion: 0.5, luminosidad: 0 } },
  solarizar: { params: { umbral: 0.5 } },
  normales: { params: { fuerza: 1, angulo: 0, invertirx: 0, invertiry: 0 } },
  transparencia: { params: { modo: 0 } },
  mediana: { params: { radio: 0.004 } },
  bilateral: { params: { radio: 0.01, tolerancia: 0.2 } },
  extremo: { params: { modo: 0, radio: 0.003, redondo: 1 } },
  polvo: { params: { radio: 0.003, tolerancia: 0.1 } },
  matriz: { params: { tamanyo: 0.001, constante: 0 }, puntos: [0, -1, 0, -1, 5, -1, 0, -1, 0] },
  frecuencias: { params: { cantidad: 1 } },
  desentrelazar: { params: { modo: 0 } },
  difundir: { params: { radio: 0.005 } },
  nubes: {
    params: {
      tamanyo: 0.3,
      octavas: 6,
      persistencia: 0.5,
      semilla: 1,
      r0: 0,
      g0: 0,
      b0: 0,
      r1: 1,
      g1: 1,
      b1: 1,
    },
  },
  profundidad: {
    params: {
      modo: 0,
      radio: 0.02,
      x: 0.5,
      y: 0.5,
      ancho: 0.2,
      alto: 0.2,
      angulo: 0,
      difuminado: 0.3,
    },
  },
  campo: { puntos: [0.5, 0.5, 0, 0.15, 0.15, 0.03] },
  afin: { params: { dx: 0, dy: 0, escala: 0.8, escalay: 0.8, angulo: 10, fuera: 3 } },
  cizalla: { params: { horizontal: 0.2, vertical: 0, fuera: 0 } },
  polar: { params: { modo: 0 } },
  espejos: { params: { numero: 6, x: 0.5, y: 0.5, angulo: 0, giro: 0 } },
  desplazar: { params: { modo: 2, dx: 0.03, dy: 0.03, radio: 0.1, fuera: 2 } },
  ecuaciones: {
    params: { p1: 0.3, p2: 0, p3: 0, fuera: 2 },
    texto: 'x = x + p1 * 0.1 * sin(y * 20)\ny = y',
  },
  ...INICIAL_DE_FORMA,
  procedural: {
    params: { p1: 0.3, p2: 0, p3: 0 },
    texto: 'r = l + p1 * 0.5\ng = l\nb = l - p1 * 0.5',
  },
  voronoi: { params: { tamanyo: 0.03, grosor: 0.001, r: 0, g: 0, b: 0 } },
  tramado: { params: { modo: 0, tamanyo: 0.002 } },
  iluminacion: {
    params: {
      difusa: 1,
      ambiente: 0.3,
      ra: 1,
      ga: 1,
      ba: 1,
      especular: 0.3,
      brillo: 20,
      rs: 1,
      gs: 1,
      bs: 1,
      textura: 1,
    },
    puntos: UN_FOCO,
  },
};

type Rotulos = Record<string, readonly [Clave, Formato]>;

const DE_MIRAR: Rotulos = {
  giro: ['editor.turn', 'grados'],
  cabeceo: ['editor.pitch', 'grados'],
  alabeo: ['editor.roll', 'grados'],
};

export const PARAMETRO_DE_FILTRO: Partial<Record<TipoFiltro, Rotulos>> = {
  lucesysombras: {
    sombras: ['editor.shadows', 'suelto'],
    luces: ['editor.highlights', 'suelto'],
    rangosombras: ['editor.shadowRange', 'porciento'],
    rangoluces: ['editor.highlightRange', 'porciento'],
  },
  matriz: { tamanyo: ['editor.distance', 'porciento'] },
  nubes: {
    octavas: ['editor.octaves', 'entero'],
    persistencia: ['editor.persistence', 'porciento'],
    semilla: ['editor.seed', 'entero'],
  },
  afin: { dx: ['editor.posX', 'porciento'], dy: ['editor.posY', 'porciento'] },
  espejos: { numero: ['editor.count', 'entero'], giro: ['editor.sourceAngle', 'grados'] },
  desplazar: { dx: ['editor.horizontal', 'porciento'], dy: ['editor.vertical', 'porciento'] },
  esfera: DE_MIRAR,
  proyeccion: { ...DE_MIRAR, campo: ['editor.fieldOfView', 'grados'] },
  iluminacion: {
    brillo: ['editor.shininess', 'entero'],
    textura: ['editor.texture', 'suelto'],
  },
};

const LINEAS = ['editor.allDirections', 'editor.horizontal', 'editor.vertical'] as const;

/** También el de los pasos de antes a los que se les añadió. */
export const MODOS_DE_FILTRO = {
  transparencia: [
    'editor.matteErase',
    'editor.matteWhite',
    'editor.matteBlack',
    'editor.matteMultiply',
  ],
  extremo: ['editor.maxFilter', 'editor.minFilter'],
  desentrelazar: ['editor.linesEven', 'editor.linesOdd'],
  profundidad: ['editor.ellipse', 'editor.tiltShift'],
  polar: ['editor.toPolar', 'editor.toRectangular'],
  proyeccion: ['editor.flatPlane', 'editor.view360'],
  desplazar: ['editor.luminance', 'editor.displaceChannels', 'editor.clouds'],
  tramado: ['editor.filter_byn', 'editor.webColors'],
  desenfoque: ['editor.gaussian', 'editor.box', 'editor.average'],
  bordes: LINEAS,
  grano: ['editor.film', 'editor.uniform', 'editor.gaussian'],
  semitono: ['editor.dots', 'editor.roundDots', 'editor.lines'],
} as const satisfies Record<string, readonly Clave[]>;

/** Lo que hay más allá del borde. */
export const FUERA = [
  'editor.edgeExtend',
  'editor.edgeWrap',
  'editor.edgeMirror',
  'editor.edgeEmpty',
] as const satisfies readonly Clave[];

/** Los colores del que lleva varios, por la letra o el número de sus parámetros. */
export const COLOR_DE_FILTRO: Partial<Record<string, Record<string, Clave>>> = {
  nubes: { '0': 'editor.start', '1': 'editor.end' },
  voronoi: { '': 'editor.outline' },
  iluminacion: { a: 'editor.ambient', s: 'editor.specular' },
};

export const LIMITES_DE_FILTRO: Partial<
  Record<TipoFiltro, Record<string, readonly [number, number]>>
> = {
  mediana: { radio: [0, 0.02] },
  bilateral: { radio: [0, 0.05] },
  extremo: { radio: [0, 0.02] },
  polvo: { radio: [0, 0.01], tolerancia: [0, 0.5] },
  matriz: { tamanyo: [0, 0.01] },
  difundir: { radio: [0, 0.03] },
  nubes: { tamanyo: [0.01, 1] },
  profundidad: { x: [0, 1], y: [0, 1], ancho: [0.01, 1], alto: [0.01, 1], radio: [0, 0.05] },
  afin: { escala: [0.05, 2], escalay: [0.05, 2] },
  espejos: { x: [0, 1], y: [0, 1] },
  desplazar: { dx: [-0.2, 0.2], dy: [-0.2, 0.2] },
  voronoi: { tamanyo: [0.005, 0.2], grosor: [0, 0.01] },
  proyeccion: { estirar: [0.2, 3] },
  tramado: { tamanyo: [0, 0.01] },
};

type Limites = readonly [number, number];
type Numero = readonly [Clave, Formato, Limites];

/** Las fichas de los que las llevan: qué es cada número, en su orden, y cómo empieza otra. */
export const FICHAS: Partial<
  Record<
    TipoFiltro,
    {
      una: Clave;
      anyadir: Clave;
      nueva: readonly number[];
      numeros: readonly (Numero | readonly Clave[] | 'color' | null)[];
      /** Se eligen en la foto de las ondas, y no con deslizadores. */
      espectro?: true;
    }
  >
> = {
  campo: {
    una: 'editor.pointN',
    anyadir: 'editor.pointAdd',
    nueva: [0.5, 0.5, 0.01],
    numeros: [
      ['editor.posX', 'porciento', [0, 1]],
      ['editor.posY', 'porciento', [0, 1]],
      ['editor.radius', 'porciento', [0, 0.05]],
    ],
  },
  anclas: {
    una: 'editor.pinN',
    anyadir: 'editor.pinAdd',
    nueva: [0.5, 0.5, 0.5, 0.5],
    numeros: [
      ['editor.startX', 'porciento', [0, 1]],
      ['editor.startY', 'porciento', [0, 1]],
      ['editor.endX', 'porciento', [0, 1]],
      ['editor.endY', 'porciento', [0, 1]],
    ],
  },
  frecuencias: {
    una: 'editor.patternN',
    anyadir: 'editor.patternAdd',
    nueva: [100, 0, 8],
    numeros: [
      ['editor.horizontal', 'entero', [-1000, 1000]],
      ['editor.vertical', 'entero', [-1000, 1000]],
      ['editor.radius', 'entero', [1, 100]],
    ],
    espectro: true,
  },
  iluminacion: {
    una: 'editor.lightN',
    anyadir: 'editor.lightAdd',
    nueva: UN_FOCO,
    numeros: [
      ['editor.lightSpot', 'editor.lightPoint', 'editor.lightFar'],
      ['editor.startX', 'porciento', [0, 1]],
      ['editor.startY', 'porciento', [0, 1]],
      ['editor.endX', 'porciento', [0, 1]],
      ['editor.endY', 'porciento', [0, 1]],
      ['editor.elevation', 'porciento', [0.01, 1]],
      ['editor.cone', 'grados', [1, 90]],
      ['editor.softness', 'porciento', [0, 1]],
      'color',
      null,
      null,
      ['editor.strength', 'porciento', [0, 4]],
    ],
  },
};

const FUNCIONES =
  'pi, tau, e, sin, cos, tan, asin, acos, atan, atan2, sinh, cosh, tanh, sqrt, cbrt, pow, exp, ' +
  'log, log2, log10, abs, sign, floor, ceil, round, fract, mod, min, max, hypot, clamp, mix, ' +
  'step, smoothstep, if, noise, random';

/** Lo que entiende cada fórmula, para escribirlo debajo de ella. */
export const VARIABLES: Partial<Record<TipoPaso, readonly string[]>> = {
  ecuaciones: [`x, y, r, t, w, h, p1, p2, p3, ${FUNCIONES}`],
  procedural: [`r, g, b, l, x, y, w, h, p1, p2, p3, ${FUNCIONES}`],
  // Lo de debajo y, con una «s» delante, lo de la foto.
  aplicar: ['r, g, b, o', 'l, o', 'c, m, y, k, o', 'l, a, b, o'].map(
    (x) => `${x}, ${x.replaceAll(/\w/g, 's$&')}, ${FUNCIONES}`,
  ),
};
