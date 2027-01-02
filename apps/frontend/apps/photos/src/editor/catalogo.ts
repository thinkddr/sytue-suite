/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Qué capas se pueden añadir, con qué valores empiezan y qué mandos tiene cada una. Una capa
 * nueva es una fila aquí y su fórmula en `capas.ts`: la lista, el menú y el inspector salen
 * de esto.
 */
import type { IconName } from '@sytue/ui';
import type { PhotosMessageKey as Clave } from '../i18n/index.js';
import { AJUSTES, type Ajuste } from './ajustes.js';
import {
  COLOR_DE_FILTRO,
  FICHAS,
  FUERA,
  INICIAL_FILTRO,
  LIMITES_DE_FILTRO,
  MODOS_DE_FILTRO,
  PARAMETRO_DE_FILTRO,
  ROTULO_FILTRO,
  VARIABLES,
} from './catalogo-filtros.js';
import {
  NUMEROS_POR_PARADA,
  OPCIONALES_EFECTO,
  RANGOS_EFECTO,
  type Efecto,
  type TipoEfecto,
} from './compuestas.js';
import { DE_FORMA_MAS, DE_VISTA_REDONDA } from './deformar.js';
import { DE_MAS, esFiltroDeGo, NUMEROS_DE_PASO } from './filtros-de-go.js';
import { DE_IMAGEN, llevaFoto } from './otras.js';
import { DE_CAPA_MAS, DE_RETOQUE_MAS, LICUAR } from './retoques.js';
import {
  MEZCLAS,
  OPCIONALES_DE_MASCARA,
  RANGOS,
  RANGOS_MASCARA,
  type Mascara,
  type Mezcla,
  type Operacion,
  type Paso,
  type TipoMascara,
  type TipoPaso,
} from './receta.js';
import type { Compartido } from './sueltas.js';
import { ESTILO_DE_FORMA, FORMAS } from './catalogo-formas.js';
import type { Figura } from './trazado.js';

/** Cómo se escribe un valor. Un largo va en partes del lado largo, y se dice en la unidad de las reglas. */
export type Formato = 'suelto' | 'porciento' | 'grados' | 'entero' | 'largo';

/** Lo que tiene que valer otro parámetro, o no valer, para que un mando haga algo. */
export interface Si {
  p: string;
  vale?: readonly number[];
  no?: readonly number[];
}

/**
 * Lo que se enseña de un parámetro cuando no es él: los grados que ocupa una tarta que acaba en él, sus
 * vueltas enteras, los grados de la última, y el ancho y el alto de una caja que guarda el otro.
 */
export type Medida = 'total' | 'enteras' | 'resto' | 'ancho' | 'alto';

/** Un botón que cambia varios de una vez: cada uno pasa a valer lo de otro, por algo, más algo. */
export interface Accion {
  rotulo: Clave;
  pone: Readonly<Record<string, readonly [de: string, por: number, mas: number]>>;
  /** Y pasa a ser otra figura. */
  figura?: Exclude<Figura, ''>;
  /** Y les da la vuelta a unos colores. */
  invierte?: CualesParadas;
  si?: readonly Si[];
}
export type CualesParadas = 'paradas' | 'paradaslinea';

export type Mando = MandoDe & {
  si?: readonly Si[];
  /** De qué es, si el rótulo solo no lo dice, y su número si hay varios. */
  de?: Clave;
  n?: number;
};
type MandoDe =
  | {
      que: 'deslizador';
      p: string;
      rotulo: Clave;
      formato: Formato;
      limites: readonly [number, number];
      medida?: Medida;
    }
  /** De una lista: el valor es el sitio en ella, contando desde `desde`. */
  | { que: 'lista'; p: string; rotulo: Clave; opciones: readonly Clave[]; desde: number }
  /** Los tres parámetros de un color. */
  | { que: 'color'; p: readonly [string, string, string]; rotulo: Clave }
  /** Sí o no: 1 o 0. */
  | { que: 'interruptor'; p: string; rotulo: Clave }
  /** Los colores de un degradado; empieza con tantos como `colores`. */
  | { que: 'degradado'; colores: 2 | 3; cual?: CualesParadas }
  /** Con `opcional`, la que no cambia nada es no llevarla: la recta, si no se dice otra. */
  | { que: 'curva'; opcional?: true; plana?: readonly number[] }
  /** Botones. Si son `elegible`, se ve cuál está puesto. */
  | { que: 'acciones'; rotulo?: Clave; acciones: readonly Accion[]; elegible?: true }
  /** Lo que lleva un código QR. */
  | { que: 'qr' }
  /**
   * Cosas iguales, cada una con sus mandos, escritas seguidas en `puntos`: el `p` de un mando
   * es el sitio de su número. Con `espectro` se eligen en la foto de las ondas.
   */
  | {
      que: 'fichas';
      una: Clave;
      anyadir: Clave;
      nueva: readonly number[];
      minimo: number;
      maximo: number;
      mandos: readonly Mando[];
      espectro?: true;
    }
  /** Los pesos de los píxeles de alrededor, de 3 × 3 o de 5 × 5. */
  | { que: 'matriz' }
  /** Lo que hace la capa, escrito: con qué nombres se puede contar, en cada espacio de color. */
  | { que: 'formula'; variables: readonly string[] }
  /** Otra foto de la galería. Con `opcional`, sin ella se usa lo de debajo. */
  | { que: 'foto'; opcional?: true }
  /** Lo que se le hace a una malla, a una perspectiva o a una vista, además de arrastrarla. */
  | { que: 'forma' }
  | { que: 'texto' };

export const ROTULO: Record<TipoPaso, Clave> = {
  recorte: 'editor.crop',
  giro: 'editor.rotate',
  espejo: 'editor.flipH',
  enderezar: 'editor.straighten',
  perspectiva: 'editor.perspective',
  tamanyo: 'editor.imageSize',
  lienzo: 'editor.canvasSize',
  clonar: 'editor.clone',
  corregir: 'editor.heal',
  ojosrojos: 'editor.redEye',
  licuar: 'editor.liquify',
  lente: 'editor.lens',
  exposicion: 'editor.exposure',
  contraste: 'editor.contrast',
  luces: 'editor.highlights',
  sombras: 'editor.shadows',
  blancos: 'editor.whites',
  negros: 'editor.blacks',
  temperatura: 'editor.temperature',
  tinte: 'editor.tint',
  intensidad: 'editor.vibrance',
  saturacion: 'editor.saturation',
  niveles: 'editor.levels',
  curvas: 'editor.curves',
  tsl: 'editor.hsl',
  equilibrio: 'editor.colorBalance',
  byn: 'editor.filter_byn',
  mezclador: 'editor.channelMixer',
  degradado: 'editor.gradientMap',
  virado: 'editor.splitToning',
  filtro: 'editor.photoFilter',
  invertir: 'editor.invert',
  posterizar: 'editor.posterize',
  umbral: 'editor.threshold',
  vineta: 'editor.vignette',
  grano: 'editor.grain',
  colorselectivo: 'editor.selectiveColor',
  lut: 'editor.lut',
  semitono: 'editor.halftone',
  claridad: 'editor.clarity',
  textura: 'editor.texture',
  neblina: 'editor.dehaze',
  ruido: 'editor.denoise',
  nitidez: 'editor.sharpen',
  desenfoque: 'editor.blur',
  movimiento: 'editor.motionBlur',
  pasoalto: 'editor.highPass',
  resplandor: 'editor.glow',
  pixelar: 'editor.pixelate',
  desenfoquelente: 'editor.lensBlur',
  desenfoqueradial: 'editor.radialBlur',
  relieve: 'editor.emboss',
  bordes: 'editor.edges',
  deformar: 'editor.distort',
  halos: 'editor.defringe',
  relleno: 'editor.fill',
  rampa: 'editor.gradient',
  forma: 'editor.shape',
  texto: 'editor.text',
  grupo: 'editor.group',
  imagen: 'editor.image',
  aplicar: 'editor.applyImage',
  rellenar: 'editor.contentFill',
  dedo: 'editor.smudge',
  retoque: 'editor.retouchLayer',
  separacion: 'editor.separation',
  tonos: 'editor.toneDodge',
  copia: 'editor.copiedPiece',
  pintura: 'editor.paintLayer',
  antes: 'editor.asBefore',
  trazado: 'editor.shape',
  ...ROTULO_FILTRO,
};

/** Los deslizadores del panel de ajustes, por grupos. */
export const GRUPOS_DE_AJUSTES: readonly { rotulo: Clave; ajustes: readonly Ajuste[] }[] = [
  {
    rotulo: 'editor.groupLight',
    ajustes: ['exposicion', 'contraste', 'luces', 'sombras', 'blancos', 'negros'],
  },
  { rotulo: 'editor.groupColor', ajustes: ['temperatura', 'tinte', 'intensidad', 'saturacion'] },
  {
    rotulo: 'editor.groupDetail',
    ajustes: ['claridad', 'textura', 'neblina', 'nitidez', 'ruido'],
  },
  { rotulo: 'editor.groupEffects', ajustes: ['vineta', 'grano'] },
];

/** Los que cambian lo que hay, de los de «Añadir capa». */
const CAMBIOS: readonly { rotulo: Clave; tipos: readonly TipoPaso[] }[] = [
  {
    rotulo: 'editor.tabAdjustments',
    tipos: [
      'curvas',
      'niveles',
      'exposicion',
      'tonos',
      'brillo',
      'contraste',
      'lucesysombras',
      'temperatura',
      'intensidad',
      'saturacion',
      'tsl',
      'recolorear',
      'colorselectivo',
      'equilibrio',
      'mezclador',
      'byn',
      'degradado',
      'virado',
      'filtro',
      'posterizar',
      'umbral',
      'invertir',
      'solarizar',
      'normales',
      'transparencia',
      'lut',
    ],
  },
  {
    rotulo: 'editor.groupDetail',
    tipos: [
      'nitidez',
      'claridad',
      'neblina',
      'ruido',
      'polvo',
      'frecuencias',
      'halos',
      'pasoalto',
      'extremo',
      'matriz',
      'desentrelazar',
      'grano',
    ],
  },
  {
    rotulo: 'editor.blur',
    tipos: [
      'desenfoque',
      'desenfoquelente',
      'profundidad',
      'campo',
      'movimiento',
      'desenfoqueradial',
      'mediana',
      'bilateral',
      'difundir',
      'resplandor',
    ],
  },
  {
    rotulo: 'editor.distort',
    tipos: [
      'malla',
      'planos',
      'anclas',
      'esfera',
      'deformar',
      'afin',
      'cizalla',
      'polar',
      'espejos',
      'desplazar',
      'ecuaciones',
      'pixelar',
      'voronoi',
    ],
  },
  {
    rotulo: 'editor.groupEffects',
    tipos: [
      'iluminacion',
      'vineta',
      'semitono',
      'tramado',
      'relieve',
      'bordes',
      'procedural',
      'aplicar',
    ],
  },
];

/** Lo que ofrece «Añadir capa». */
export const CAPAS_NUEVAS: readonly { rotulo: Clave; tipos: readonly TipoPaso[] }[] = [
  ...CAMBIOS,
  { rotulo: 'editor.retouch', tipos: ['retoque', 'separacion', 'proyeccion'] },
  {
    rotulo: 'editor.elements',
    tipos: ['imagen', 'relleno', 'rampa', 'nubes', 'trazado', 'texto', 'grupo'],
  },
];

/** Con qué empieza una capa: un valor que ya se nota, para ver qué hace. */
const INICIAL: Partial<Record<TipoPaso, Omit<Paso, 'tipo'>>> = {
  ...INICIAL_FILTRO,
  grupo: { pasos: [] },
  retoque: { pasos: [] },
  // Cada mitad, con dónde retocarla: el detalle encima, que es lo que se ve suelto.
  separacion: {
    params: { metodo: 0, radio: 0.008 },
    pasos: [
      { tipo: 'grupo', params: { alta: 0 }, pasos: [{ tipo: 'retoque', pasos: [] }] },
      { tipo: 'grupo', params: { alta: 1 }, pasos: [{ tipo: 'retoque', pasos: [] }] },
    ],
  },
  tonos: { params: { rango: 1, valor: 0.3, conserva: 1 } },
  imagen: { params: { x: 0.5, y: 0.5, ancho: 0.5 } },
  aplicar: { params: { encaje: 1, espacio: 0 } },
  exposicion: { params: { valor: 0.5 } },
  contraste: { params: { valor: 0.2 } },
  temperatura: { params: { valor: 0.3 } },
  intensidad: { params: { valor: 0.3 } },
  saturacion: { params: { valor: 0.2 } },
  claridad: { params: { valor: 0.3 } },
  neblina: { params: { valor: 0.3 } },
  ruido: { params: { valor: 0.5 } },
  niveles: {
    params: { canal: 0, negro: 0, blanco: 1, gamma: 1, salidanegro: 0, salidablanco: 1 },
  },
  curvas: { params: { canal: 0 }, puntos: [0, 0, 0.25, 0.22, 0.75, 0.78, 1, 1] },
  tsl: { params: { banda: 0, tono: 0, saturacion: 0, luminosidad: 0 } },
  equilibrio: { params: { rango: 1, rojo: 0, verde: 0, azul: 0 } },
  byn: { params: { rojo: 0.3, verde: 0.59, azul: 0.11 } },
  mezclador: { params: { canal: 1, rojo: 1, verde: 0, azul: 0, constante: 0 } },
  degradado: {
    params: {
      r0: 0.07,
      g0: 0.1,
      b0: 0.25,
      r1: 0.7,
      g1: 0.4,
      b1: 0.4,
      r2: 1,
      g2: 0.94,
      b2: 0.8,
    },
  },
  virado: {
    params: { tonosombras: 210, satsombras: 0.3, tonoluces: 40, satluces: 0.3, balance: 0 },
  },
  filtro: { params: { r: 1, g: 0.6, b: 0.2, densidad: 0.3 } },
  posterizar: { params: { niveles: 5 } },
  umbral: { params: { valor: 0.5 } },
  nitidez: { params: { cantidad: 1, radio: 0.002, umbral: 0.1 } },
  desenfoque: { params: { radio: 0.01 } },
  movimiento: { params: { radio: 0.02, angulo: 0 } },
  pasoalto: { params: { radio: 0.004 }, mezcla: 'superponer' },
  resplandor: { params: { cantidad: 0.5, radio: 0.03, umbral: 0.6 } },
  pixelar: { params: { tamanyo: 0.02 } },
  colorselectivo: { params: { gama: 0, cian: 0, magenta: 0, amarillo: 0, negro: 0 } },
  semitono: { params: { tamanyo: 0.01, angulo: 45, suavidad: 0.2 } },
  desenfoquelente: { params: { radio: 0.015, brillo: 0.3 } },
  desenfoqueradial: { params: { modo: 0, cantidad: 0.3, x: 0.5, y: 0.5 } },
  relieve: { params: { radio: 0.002, angulo: 45, cantidad: 2 } },
  bordes: { params: { radio: 0.001, cantidad: 2 } },
  deformar: { params: { modo: 0, x: 0.5, y: 0.5, radio: 0.3, cantidad: 0.3 } },
  halos: { params: { cantidad: 1, tono: 290, amplitud: 40 } },
  rampa: {
    params: {
      modo: 0,
      angulo: 90,
      inicio: 0,
      fin: 0.6,
      r0: 0.05,
      g0: 0.1,
      b0: 0.25,
      o0: 0.8,
      r1: 0.05,
      g1: 0.1,
      b1: 0.25,
      o1: 0,
    },
  },
  grano: { params: { valor: 0.3, tamanyo: 1.5 } },
  vineta: { params: { valor: -0.4, radio: 0.4, suavidad: 0.6 } },
  relleno: { params: { r: 0.9, g: 0.6, b: 0.3, opacidad: 0.3 }, mezcla: 'multiplicar' },
  trazado: {
    figura: FORMAS.rectangulo.figura,
    params: {
      ...FORMAS.rectangulo.params,
      ...ESTILO_DE_FORMA,
      x: 0.5,
      y: 0.5,
      ancho: 0.4,
      estirar: 1,
    },
  },
  forma: {
    params: {
      figura: 0,
      x: 0.3,
      y: 0.3,
      ancho: 0.4,
      alto: 0.4,
      grosor: 0.005,
      r: 1,
      g: 1,
      b: 1,
    },
  },
  texto: { params: { x: 0.5, y: 0.5, tamanyo: 0.1, fuente: 1, angulo: 0, r: 1, g: 1, b: 1 } },
};

/**
 * Una capa nueva de ese tipo. Lleva siempre su opacidad: es lo que distingue una capa de
 * exposición del deslizador de exposición.
 */
export function capaNueva(tipo: TipoPaso, mas: Partial<Paso> = {}): Paso {
  // Aparte cada vez: las capas que ya lleva dentro se distinguen por ser ellas.
  const { params, ...resto } = structuredClone(INICIAL[tipo] ?? {});
  return { tipo, ...resto, ...mas, params: { opacidad: 1, ...params, ...mas.params } };
}

const COLORES = ['editor.red', 'editor.green', 'editor.blue'] as const;
const CANALES = ['editor.allChannels', ...COLORES] as const;

/** Los que se llaman igual en todas las capas que los tienen. */
const PARAMETRO: Record<string, readonly [Clave, Formato]> = {
  opacidad: ['editor.opacity', 'porciento'],
  radio: ['editor.radius', 'porciento'],
  umbral: ['editor.threshold', 'porciento'],
  cantidad: ['editor.amount', 'suelto'],
  valor: ['editor.amount', 'suelto'],
  tamanyo: ['editor.size', 'porciento'],
  angulo: ['editor.angle', 'grados'],
  suavidad: ['editor.softness', 'porciento'],
  difuminado: ['editor.softness', 'porciento'],
  tono: ['editor.hue', 'grados'],
  saturacion: ['editor.saturation', 'suelto'],
  luminosidad: ['editor.luminance', 'suelto'],
  rojo: ['editor.red', 'suelto'],
  verde: ['editor.green', 'suelto'],
  azul: ['editor.blue', 'suelto'],
  densidad: ['editor.density', 'porciento'],
  negro: ['editor.blackPoint', 'porciento'],
  blanco: ['editor.whitePoint', 'porciento'],
  gamma: ['editor.midtones', 'suelto'],
  salidanegro: ['editor.outBlack', 'porciento'],
  salidablanco: ['editor.outWhite', 'porciento'],
  niveles: ['editor.levels', 'entero'],
  constante: ['editor.constant', 'suelto'],
  balance: ['editor.balance', 'suelto'],
  tonosombras: ['editor.shadowHue', 'grados'],
  satsombras: ['editor.shadowSaturation', 'porciento'],
  tonoluces: ['editor.highlightHue', 'grados'],
  satluces: ['editor.highlightSaturation', 'porciento'],
  grosor: ['editor.thickness', 'porciento'],
  x: ['editor.posX', 'porciento'],
  y: ['editor.posY', 'porciento'],
  ancho: ['editor.width', 'porciento'],
  alto: ['editor.height', 'porciento'],
  dx: ['editor.sourceX', 'porciento'],
  dy: ['editor.sourceY', 'porciento'],
  // De las máscaras.
  x0: ['editor.startX', 'porciento'],
  y0: ['editor.startY', 'porciento'],
  x1: ['editor.endX', 'porciento'],
  y1: ['editor.endY', 'porciento'],
  rx: ['editor.width', 'porciento'],
  ry: ['editor.height', 'porciento'],
  min: ['editor.minimum', 'porciento'],
  max: ['editor.maximum', 'porciento'],
  amplitud: ['editor.tolerance', 'grados'],
  fuerza: ['editor.strength', 'porciento'],
  cian: ['editor.cyan', 'suelto'],
  magenta: ['editor.magenta', 'suelto'],
  amarillo: ['editor.yellow', 'suelto'],
  brillo: ['editor.bloom', 'porciento'],
  inicio: ['editor.start', 'porciento'],
  fin: ['editor.end', 'porciento'],
  escala: ['editor.width', 'porciento'],
  escalay: ['editor.height', 'porciento'],
  // De la lente.
  distorsion: ['editor.distortion', 'suelto'],
  rojocian: ['editor.fringeRed', 'suelto'],
  azulamarillo: ['editor.fringeBlue', 'suelto'],
  esquinas: ['editor.corners', 'suelto'],
  // Del contorno y la sombra.
  borde: ['editor.width', 'porciento'],
  sombra: ['editor.opacity', 'porciento'],
  sombraradio: ['editor.blur', 'porciento'],
  sombradistancia: ['editor.distance', 'porciento'],
  sombraangulo: ['editor.angle', 'grados'],
  // De los efectos.
  interior: ['editor.fillOpacity', 'porciento'],
  distancia: ['editor.distance', 'porciento'],
  intensidad: ['editor.strength', 'porciento'],
  profundidad: ['editor.depth', 'porciento'],
  elevacion: ['editor.elevation', 'grados'],
  suavizado: ['editor.softness', 'porciento'],
  ambiente: ['editor.ambient', 'porciento'],
  difusa: ['editor.diffuse', 'porciento'],
  especular: ['editor.specular', 'porciento'],
  estirar: ['editor.stretch', 'porciento'],
  inclinar: ['editor.shear', 'grados'],
  // De los filtros.
  tolerancia: ['editor.tolerance', 'porciento'],
  horizontal: ['editor.horizontal', 'porciento'],
  vertical: ['editor.vertical', 'porciento'],
  p1: ['editor.param1', 'suelto'],
  p2: ['editor.param2', 'suelto'],
  p3: ['editor.param3', 'suelto'],
  exposicion: ['editor.exposure', 'suelto'],
  color: ['editor.colorNoise', 'porciento'],
  detalle: ['editor.groupDetail', 'porciento'],
  refinado: ['editor.maskRefine', 'porciento'],
  crecer: ['editor.grow', 'porciento'],
  contorno: ['editor.maskBorder', 'porciento'],
  alisado: ['editor.maskSmooth', 'porciento'],
  rampa: ['editor.maskRamp', 'porciento'],
  alcance: ['editor.radius', 'porciento'],
  fino: ['editor.detailFine', 'porciento'],
  grueso: ['editor.detailCoarse', 'porciento'],
};

/** El rótulo de un parámetro que no depende de la capa que lo lleva. */
export const rotuloDe = (p: string): Clave => PARAMETRO[p]?.[0] ?? 'editor.amount';

const DE_TRASPLANTE = {
  giro: ['editor.angle', 'grados'],
  escala: ['editor.scale', 'porciento'],
} as const satisfies Record<string, readonly [Clave, Formato]>;

/** Los que en una capa significan otra cosa. */
const PARAMETRO_DE: Partial<
  Record<TipoPaso | TipoEfecto, Record<string, readonly [Clave, Formato]>>
> = {
  colorselectivo: { negro: ['editor.black', 'suelto'] },
  grano: { tamanyo: ['editor.size', 'suelto'] },
  rampa: { dx: ['editor.posX', 'porciento'], dy: ['editor.posY', 'porciento'] },
  degradadoencima: { dx: ['editor.posX', 'porciento'], dy: ['editor.posY', 'porciento'] },
  contorno: { radio: ['editor.width', 'porciento'] },
  bisel: {
    o0: ['editor.fxLightOpacity', 'porciento'],
    o1: ['editor.fxShadeOpacity', 'porciento'],
  },
  tresd: { brillo: ['editor.shininess', 'entero'] },
  clonar: DE_TRASPLANTE,
  corregir: DE_TRASPLANTE,
  rellenar: { semilla: ['editor.seed', 'entero'] },
  ...PARAMETRO_DE_FILTRO,
};

const DEGRADADOS = [
  'editor.linear',
  'editor.radial',
  'editor.conical',
  'editor.rectangle',
] as const;

export const MODOS_DE_LICUAR = [
  'editor.push',
  'editor.inflate',
  'editor.shrink',
  'editor.twirlLeft',
  'editor.twirlRight',
  'editor.pushLeft',
  'editor.pushRight',
  'editor.turbulence',
  'editor.meshRestore',
  'editor.freeze',
  'editor.thaw',
  'editor.meshClone',
] as const satisfies readonly Clave[];

/** Qué es cada `modo` en la capa que lo lleva. */
const MODOS: Partial<Record<TipoPaso | TipoEfecto, readonly Clave[]>> = {
  licuar: MODOS_DE_LICUAR,
  desenfoqueradial: ['editor.zoomBlur', 'editor.spinBlur'],
  deformar: ['editor.swirl', 'editor.sphere', 'editor.waves'],
  rampa: DEGRADADOS,
  degradadoencima: DEGRADADOS,
  bisel: ['editor.fxInside', 'editor.fxOutside', 'editor.emboss', 'editor.fxPillow'],
  ...MODOS_DE_FILTRO,
};

const LISTA: Record<string, Mando & { que: 'lista' }> = {
  metodo: {
    que: 'lista',
    p: 'metodo',
    rotulo: 'editor.mode',
    opciones: ['editor.gaussian', 'editor.median', 'editor.bilateral'],
    desde: 0,
  },
  hueco: {
    que: 'lista',
    p: 'hueco',
    rotulo: 'editor.leftBehind',
    opciones: ['editor.leftAsIs', 'editor.leftEmpty', 'editor.contentFill'],
    desde: 0,
  },
  perfil: {
    que: 'lista',
    p: 'perfil',
    rotulo: 'editor.fxProfile',
    opciones: ['editor.profileSoft', 'editor.linear', 'editor.round', 'editor.profileSharp'],
    desde: 0,
  },
  motivo: {
    que: 'lista',
    p: 'motivo',
    rotulo: 'editor.beyondEdge',
    opciones: ['editor.edgeEmpty', 'editor.edgeWrap', 'editor.edgeMirror', 'editor.edgeExtend'],
    desde: 0,
  },
  encaje: {
    que: 'lista',
    p: 'encaje',
    rotulo: 'editor.fit',
    opciones: ['editor.fitStretch', 'editor.fitFill', 'editor.fitWhole'],
    desde: 0,
  },
  espacio: {
    que: 'lista',
    p: 'espacio',
    rotulo: 'editor.colorSpace',
    opciones: ['editor.spaceRgb', 'editor.gray', 'editor.spaceCmyk', 'editor.spaceLab'],
    desde: 0,
  },
  fuera: { que: 'lista', p: 'fuera', rotulo: 'editor.beyondEdge', opciones: FUERA, desde: 0 },
  canal: { que: 'lista', p: 'canal', rotulo: 'editor.channel', opciones: CANALES, desde: 0 },
  banda: {
    que: 'lista',
    p: 'banda',
    rotulo: 'editor.colorRange',
    opciones: [
      'editor.allColors',
      'editor.reds',
      'editor.yellows',
      'editor.greens',
      'editor.cyans',
      'editor.blues',
      'editor.magentas',
    ],
    desde: 0,
  },
  rango: {
    que: 'lista',
    p: 'rango',
    rotulo: 'editor.toneRange',
    opciones: ['editor.shadows', 'editor.midtones', 'editor.highlights'],
    desde: 0,
  },
  gama: {
    que: 'lista',
    p: 'gama',
    rotulo: 'editor.colorRange',
    opciones: [
      'editor.reds',
      'editor.yellows',
      'editor.greens',
      'editor.cyans',
      'editor.blues',
      'editor.magentas',
      'editor.whites',
      'editor.midtones',
      'editor.blacks',
    ],
    desde: 0,
  },
  figura: {
    que: 'lista',
    p: 'figura',
    rotulo: 'editor.shape',
    opciones: ['editor.rectangle', 'editor.ellipse', 'editor.line', 'editor.arrow'],
    desde: 0,
  },
};

const SI_O_NO: Record<string, Clave> = {
  calado: 'editor.fxKnockout',
  conserva: 'editor.fxKeepAlpha',
  invertir: 'editor.invert',
  redondo: 'editor.round',
  encolor: 'editor.inColor',
  invertirx: 'editor.flipH',
  invertiry: 'editor.flipV',
  espejoh: 'editor.flipH',
  espejov: 'editor.flipV',
  solotextura: 'editor.textureOnly',
  transparente: 'editor.skipBackground',
  corta: 'editor.autoClip',
};

/** Los que en una capa significan otra cosa. */
const SI_O_NO_DE: Partial<Record<TipoPaso, Record<string, Clave>>> = {
  tonos: { conserva: 'editor.keepColor' },
};

/** Los que no se manejan de cero a cien: en todo su rango no habría quien acertara. */
const LIMITES: Partial<Record<TipoPaso, Record<string, readonly [number, number]>>> = {
  niveles: { gamma: [0.2, 3] },
  forma: { x: [-0.5, 1], y: [-0.5, 1], ancho: [-1, 1], alto: [-1, 1], grosor: [0, 0.05] },
  texto: { x: [0, 1], y: [0, 1], tamanyo: [0.01, 0.5] },
  desenfoque: { radio: [0, 0.05] },
  pasoalto: { radio: [0, 0.02] },
  pixelar: { tamanyo: [0.002, 0.1] },
  semitono: { tamanyo: [0.002, 0.04] },
  desenfoquelente: { radio: [0, 0.05] },
  desenfoqueradial: { x: [0, 1], y: [0, 1] },
  relieve: { radio: [0, 0.01] },
  bordes: { radio: [0, 0.005] },
  deformar: { x: [0, 1], y: [0, 1], radio: [0.02, 1] },
  imagen: { x: [0, 1], y: [0, 1], ancho: [0.01, 2], estirar: [0.2, 3], inclinar: [-60, 60] },
  copia: { x: [0, 1], y: [0, 1], ancho: [0.01, 1], estirar: [0.2, 3], inclinar: [-60, 60] },
  clonar: { escala: [0.2, 3] },
  corregir: { escala: [0.2, 3] },
  separacion: { radio: [0.001, 0.03] },
  ...LIMITES_DE_FILTRO,
};

/** Las que se arrastran encima de la foto, y además tienen sus botones. */
const DE_FORMA: readonly TipoPaso[] = ['malla', 'planos', 'proyeccion'];

/** Los que se ponen usándolo y no con un mando. */
const SIN_MANDO: Partial<Record<TipoPaso, readonly string[]>> = {
  clonar: ['x', 'y'],
  corregir: ['x', 'y'],
  licuar: ['malla', 'dx', 'dy'],
  separacion: ['ver'],
  grupo: ['alta'],
  malla: ['columnas', 'filas'],
  planos: ['caras', 'cuartos', 'espejoh', 'espejov'],
};
const conMando = (tipo: TipoPaso) =>
  Object.fromEntries(
    Object.entries({
      ...RANGOS[tipo],
      ...(tipo === 'imagen' ? DE_IMAGEN : DE_MAS[tipo]),
      ...DE_RETOQUE_MAS[tipo],
      ...DE_CAPA_MAS[tipo],
      ...DE_FORMA_MAS[tipo],
    }).filter(([p]) => !SIN_MANDO[tipo]?.includes(p)),
  );

const deslizador = (
  p: string,
  limites: readonly [number, number],
  tipo?: TipoPaso | TipoEfecto,
): Mando => {
  const [rotulo, formato] = (tipo && PARAMETRO_DE[tipo]?.[p]) ?? PARAMETRO[p] ?? [];
  return {
    que: 'deslizador',
    p,
    rotulo: rotulo ?? 'editor.amount',
    formato: formato ?? 'suelto',
    limites,
  };
};

/** El color de una parada: su sitio, el rojo, el verde, el azul y la opacidad. */
export type Parada = readonly [number, number, number, number, number];

/** Los de dos y tres colores fijos, que son los que se pintan sin el núcleo. */
const FIJAS = { 2: [0, 1], 3: [0, 0.5, 1] } as const;

interface ConParadas {
  params?: Record<string, number>;
  paradas?: readonly number[];
}

/** Los colores de un degradado, estén en su lista o en sus parámetros. */
export function paradasDe({ params: q = {}, paradas }: ConParadas, colores: 2 | 3): Parada[] {
  if (paradas?.length) {
    return Array.from(
      { length: paradas.length / NUMEROS_POR_PARADA },
      (_, i) =>
        paradas.slice(i * NUMEROS_POR_PARADA, (i + 1) * NUMEROS_POR_PARADA) as unknown as Parada,
    );
  }
  return FIJAS[colores].map((en, i) => [
    en,
    q[`r${i}`] ?? i,
    q[`g${i}`] ?? i,
    q[`b${i}`] ?? i,
    q[`o${i}`] ?? 1,
  ]);
}

/** Los mismos colores puestos: si son los de siempre, sin lista. */
export function conParadas<P extends ConParadas>(
  { paradas: _, ...p }: P,
  nuevas: readonly Parada[],
  colores: 2 | 3,
): Omit<P, 'paradas'> & { paradas?: number[] } {
  const fijas: readonly number[] = FIJAS[colores];
  const opacas = p.params?.o0 === undefined && nuevas.every((x) => x[4] === 1);
  if (
    nuevas.length === colores &&
    nuevas.every((x, i) => x[0] === fijas[i]) &&
    (opacas || p.params?.o0 !== undefined)
  ) {
    const params = Object.fromEntries(
      nuevas.flatMap(([, r, g, b, o], i) => [
        [`r${i}`, r],
        [`g${i}`, g],
        [`b${i}`, b],
        ...(opacas ? [] : [[`o${i}`, o]]),
      ]),
    ) as Record<string, number>;
    return { ...p, params: { ...p.params, ...params } };
  }
  return { ...p, paradas: nuevas.flat() };
}

/** Los mandos de una capa, sin su opacidad ni su fusión, que las tienen todas. */
export function mandosDe(tipo: TipoPaso): Mando[] {
  // Los de una forma dependen de su figura, y van por grupos: `gruposDeForma`.
  if (tipo === 'trazado') return [];
  if (tipo === 'degradado') return [{ que: 'degradado', colores: 3 }];
  const mandos: Mando[] = [];
  if (tipo === 'texto') mandos.push({ que: 'texto' });
  if (tipo === 'rampa') mandos.push({ que: 'degradado', colores: 2 });
  if (llevaFoto(tipo)) {
    mandos.push(tipo === 'imagen' ? { que: 'foto' } : { que: 'foto', opcional: true });
  }
  if (VARIABLES[tipo]) mandos.push({ que: 'formula', variables: VARIABLES[tipo] });
  if (tipo === 'matriz') mandos.push({ que: 'matriz' });
  const fichas = fichasDe(tipo);
  if (fichas) mandos.push(fichas);
  if (DE_FORMA.includes(tipo)) mandos.push({ que: 'forma' });
  // El modo, lo primero: de él dependen los demás.
  const { modo, ...demas } = conMando(tipo);
  const params = { ...(modo ? { modo } : {}), ...demas };
  for (const [p, rango] of Object.entries(params)) {
    if (tipo === 'rampa' && /^[orgb]\d$/.test(p)) continue;
    if (p === 'canal' && tipo === 'mezclador') {
      mandos.push({ que: 'lista', p, rotulo: 'editor.channel', opciones: COLORES, desde: 1 });
    } else if (p === 'modo') {
      mandos.push({
        que: 'lista',
        p,
        rotulo: 'editor.mode',
        opciones: MODOS[tipo] ?? [],
        desde: 0,
      });
    } else if (LISTA[p]) mandos.push(LISTA[p]);
    else if (SI_O_NO[p]) {
      const rotulo = SI_O_NO_DE[tipo]?.[p] ?? SI_O_NO[p];
      mandos.push({ que: 'interruptor', p, rotulo });
    }
    // La letra se elige junto al texto; los tres de un color van en su muestra.
    else if (p === 'fuente' || /^[gb][\das]?$/.test(p)) continue;
    else if (/^r[\das]?$/.test(p)) {
      const n = p.slice(1);
      const rotulo = COLOR_DE_FILTRO[tipo]?.[n] ?? 'editor.color';
      mandos.push({ que: 'color', p: [p, `g${n}`, `b${n}`], rotulo });
    } else {
      mandos.push(deslizador(p, LIMITES[tipo]?.[p] ?? rango, tipo));
    }
  }
  if (tipo === 'curvas') mandos.push({ que: 'curva' });
  if (tipo === 'cizalla') mandos.push({ que: 'curva', opcional: true });
  if (tipo === 'rampa') mandos.push(...DE_SITIO_DE_RAMPA);
  return mandos;
}

/** Los de UNA capa: sin los que, tal como está, no harían nada. */
export function mandosDeCapa({ tipo, params: q = {} }: Paso): Mando[] {
  const mandos = mandosDe(tipo);
  if (tipo === 'separacion' && q.metodo !== BILATERAL) {
    return mandos.filter((x) => !('p' in x) || x.p !== 'tolerancia');
  }
  if (tipo === 'planos' && q.caras === 1) return mandos.filter((x) => !('p' in x));
  if (tipo === 'proyeccion' && q.modo !== 1) {
    return mandos.filter((x) => !('p' in x) || !DE_VISTA_REDONDA.includes(x.p as string));
  }
  if (tipo !== 'licuar' || q.modo! < LICUAR.malla) return mandos;
  // Los de toda la foto no llevan pincel, y de la malla entera solo cuenta cuánta queda.
  return q.modo === LICUAR.malla ? [MANDO_DE_MALLA] : [];
}
const BILATERAL = 2;
export const MANDO_DE_MALLA: Mando = {
  que: 'deslizador',
  p: 'malla',
  rotulo: 'editor.meshStrength',
  formato: 'porciento',
  limites: [0, 2],
};

/** Los números de una capa, de ficha en ficha. */
export const enFichas = (puntos: readonly number[] = [], deCadaUna: number): number[][] =>
  Array.from({ length: Math.floor(puntos.length / deCadaUna) }, (_, i) =>
    puntos.slice(i * deCadaUna, (i + 1) * deCadaUna),
  );

function fichasDe(tipo: TipoPaso): Mando | null {
  const f = esFiltroDeGo(tipo) ? FICHAS[tipo] : undefined;
  if (!f) return null;
  const { una, anyadir, nueva, numeros, espectro } = f;
  const [minimo, maximo] = NUMEROS_DE_PASO[tipo]!.cuantas;
  const mandos = numeros.flatMap((x, i): Mando[] => {
    const p = String(i);
    if (x === null) return [];
    if (x === 'color') {
      return [{ que: 'color', p: [p, String(i + 1), String(i + 2)], rotulo: 'editor.color' }];
    }
    if (typeof x[2] === 'object') {
      const [rotulo, formato, limites] = x as readonly [Clave, Formato, readonly [number, number]];
      return [{ que: 'deslizador', p, rotulo, formato, limites }];
    }
    return [{ que: 'lista', p, rotulo: 'editor.mode', opciones: x as readonly Clave[], desde: 0 }];
  });
  return {
    que: 'fichas',
    una,
    anyadir,
    nueva,
    minimo,
    maximo,
    mandos,
    ...(espectro ? { espectro } : {}),
  };
}

/** A dónde se lleva un degradado y cuánto se estira. */
const DE_SITIO_DE_RAMPA: readonly Mando[] = [
  ...['dx', 'dy'].map((p) => deslizador(p, [-0.5, 0.5], 'rampa')),
  ...['escala', 'escalay'].map((p) => deslizador(p, [0.05, 2], 'rampa')),
];

/** Lo que vale un parámetro que la capa no lleva. */
export const deOficio = (p: string): number => (DE_UNO.includes(p) ? 1 : 0);
export const DE_UNO = ['opacidad', 'interior', 'densidad', 'escala', 'escalay', 'estirar'];

// ── Efectos ─────────────────────────────────────────────────────────────────

export const ROTULO_EFECTO: Record<TipoEfecto, Clave> = {
  sombra: 'editor.shadow',
  resplandor: 'editor.glow',
  contorno: 'editor.outline',
  colorencima: 'editor.fxColor',
  degradadoencima: 'editor.gradient',
  sombrainterior: 'editor.fxInnerShadow',
  resplandorinterior: 'editor.fxInnerGlow',
  bisel: 'editor.fxBevel',
  tresd: 'editor.fx3d',
  desenfoque: 'editor.blur',
};

const NEGRO = { r: 0, g: 0, b: 0 } as const;
const BLANCO = { r: 1, g: 1, b: 1 } as const;
const BLANCO_Y_NEGRO = { r0: 1, g0: 1, b0: 1, o0: 1, r1: 0, g1: 0, b1: 0, o1: 1 } as const;

const EFECTO_NUEVO: Record<TipoEfecto, Omit<Efecto, 'tipo'>> = {
  sombra: {
    params: { ...NEGRO, radio: 0.01, distancia: 0.01, angulo: 45, opacidad: 0.6 },
    mezcla: 'multiplicar',
  },
  resplandor: { params: { ...BLANCO, radio: 0.02, opacidad: 0.8 }, mezcla: 'trama' },
  contorno: { params: { ...NEGRO, radio: 0.004, alineacion: 0, opacidad: 1 } },
  colorencima: { params: { r: 0.9, g: 0.3, b: 0.2, opacidad: 1 } },
  degradadoencima: { params: { ...BLANCO_Y_NEGRO, modo: 0, angulo: 90, opacidad: 1 } },
  sombrainterior: {
    params: { ...NEGRO, radio: 0.01, distancia: 0.006, angulo: 45, opacidad: 0.6 },
    mezcla: 'multiplicar',
  },
  resplandorinterior: { params: { ...BLANCO, radio: 0.02, opacidad: 0.8 }, mezcla: 'trama' },
  bisel: {
    params: {
      ...BLANCO_Y_NEGRO,
      modo: 0,
      radio: 0.01,
      profundidad: 1,
      angulo: -135,
      elevacion: 45,
      opacidad: 0.75,
    },
  },
  tresd: {
    params: {
      ...BLANCO,
      radio: 0.02,
      profundidad: 1,
      angulo: -135,
      elevacion: 45,
      ambiente: 0.3,
      difusa: 1,
      especular: 0.5,
      brillo: 20,
      opacidad: 1,
    },
  },
  desenfoque: { params: { radio: 0.005 } },
};

export const efectoNuevo = (tipo: TipoEfecto): Efecto => ({ tipo, ...EFECTO_NUEVO[tipo] });

/** «Normal» y los de siempre: quitar lo de debajo no es cosa de un efecto. */
const MODOS_DE_LUZ: readonly (Mezcla | 'normal')[] = [
  'normal',
  ...MEZCLAS.filter((x) => x !== 'borrar'),
];

const LISTA_DE_EFECTO: Record<string, readonly [Clave, readonly Clave[]]> = {
  alineacion: ['editor.position', ['editor.fxOutside', 'editor.fxCenter', 'editor.fxInside']],
  relleno: ['editor.fill', ['editor.color', 'editor.gradient', 'editor.fxContour']],
  centro: ['editor.start', ['editor.edges', 'editor.fxCenter']],
};

/** Los colores de cada cosa de un efecto que lleva varios. */
const COLOR_DE_EFECTO: Partial<Record<TipoEfecto, Record<string, Clave>>> = {
  bisel: { '0': 'editor.highlights', '1': 'editor.shadows' },
  tresd: { a: 'editor.ambient', s: 'editor.specular' },
};

const LIMITES_DE_EFECTO: Partial<Record<TipoEfecto, Record<string, readonly [number, number]>>> = {
  sombra: { radio: [0, 0.05], distancia: [0, 0.05] },
  sombrainterior: { radio: [0, 0.05], distancia: [0, 0.05] },
  resplandor: { radio: [0, 0.1] },
  resplandorinterior: { radio: [0, 0.1] },
  contorno: { radio: [0, 0.03] },
  bisel: { radio: [0, 0.05] },
  tresd: { radio: [0, 0.05] },
  desenfoque: { radio: [0, 0.03] },
  degradadoencima: { dx: [-0.5, 0.5], dy: [-0.5, 0.5], escala: [0.05, 2], escalay: [0.05, 2] },
};

/** Los mandos de un efecto, sin su opacidad ni su fusión. */
export function mandosDeEfecto(
  tipo: TipoEfecto,
  params: Readonly<Record<string, number>>,
): Mando[] {
  const mandos: Mando[] = [];
  const deDegradado = tipo === 'degradadoencima' || tipo === 'contorno';
  // El degradado de un contorno solo se enseña si lo lleva; el liso, si no.
  const liso = tipo !== 'contorno' || !params.relleno;
  if (tipo === 'degradadoencima' || !liso) mandos.push({ que: 'degradado', colores: 2 });
  for (const [p, rango] of Object.entries({ ...RANGOS_EFECTO[tipo], ...OPCIONALES_EFECTO[tipo] })) {
    if (p === 'opacidad' || /^[gb][\das]?$/.test(p)) continue;
    if (deDegradado && /^[orgb]\d$/.test(p)) continue;
    if (!liso && p === 'r') continue;
    // Las luces de más de un relieve se ponen y se quitan.
    if (tipo === 'tresd' && /\d$/.test(p) && params[p] === undefined) continue;
    if (tipo === 'contorno' && p === 'angulo' && params.relleno !== 1) continue;
    const [rotulo, opciones] = LISTA_DE_EFECTO[p] ?? [];
    if (p === 'modo') {
      mandos.push({
        que: 'lista',
        p,
        rotulo: 'editor.mode',
        opciones: MODOS[tipo] ?? [],
        desde: 0,
      });
    } else if (rotulo) mandos.push({ que: 'lista', p, rotulo, opciones: opciones!, desde: 0 });
    else if (p === 'mezcla0' || p === 'mezcla1') {
      mandos.push({
        que: 'lista',
        p,
        rotulo: p === 'mezcla0' ? 'editor.fxLightBlend' : 'editor.fxShadeBlend',
        opciones: MODOS_DE_LUZ.map((x) => ROTULO_MEZCLA[x]),
        desde: 0,
      });
    } else if (SI_O_NO[p]) mandos.push({ que: 'interruptor', p, rotulo: SI_O_NO[p] });
    else if (/^r[\das]?$/.test(p)) {
      const n = p.slice(1);
      mandos.push({
        que: 'color',
        p: [p, `g${n}`, `b${n}`],
        rotulo: COLOR_DE_EFECTO[tipo]?.[n] ?? 'editor.color',
      });
    } else {
      mandos.push(deslizador(p, LIMITES_DE_EFECTO[tipo]?.[p] ?? rango, tipo));
    }
  }
  return mandos;
}

/** Lo que hace un parámetro de un efecto cuando no lo lleva: lo mismo que en Go. */
export const deOficioDeEfecto = (p: string): number =>
  p === 'mezcla0'
    ? MODOS_DE_LUZ.indexOf('trama')
    : p === 'mezcla1'
      ? MODOS_DE_LUZ.indexOf('multiplicar')
      : p === 'calado' || /^[rgb][as]$/.test(p)
        ? 1
        : deOficio(p);

/** Otra luz en un relieve, que puede tener hasta tres; o ninguna más. */
export function conOtraLuz(e: Efecto): Efecto | null {
  const n = [1, 2].find((x) => e.params?.[`angulo${x}`] === undefined);
  return n
    ? {
        ...e,
        params: {
          ...e.params,
          [`angulo${n}`]: n === 1 ? 45 : -45,
          [`elevacion${n}`]: 30,
          [`r${n}`]: 1,
          [`g${n}`]: 1,
          [`b${n}`]: 1,
        },
      }
    : null;
}

export function sinLaUltimaLuz(e: Efecto): Efecto {
  const n = e.params?.angulo2 === undefined ? '1' : '2';
  return {
    ...e,
    params: Object.fromEntries(Object.entries(e.params ?? {}).filter(([p]) => !p.endsWith(n))),
  };
}

/** El contorno y la sombra de una forma o un texto. */
export const EFECTOS_DE_ELEMENTO: readonly { rotulo: Clave; mandos: readonly Mando[] }[] = [
  {
    rotulo: 'editor.outline',
    mandos: [
      deslizador('borde', [0, 0.02]),
      { que: 'color', p: ['rb', 'gb', 'bb'], rotulo: 'editor.color' },
    ],
  },
  {
    rotulo: 'editor.shadow',
    mandos: [
      deslizador('sombra', [0, 1]),
      deslizador('sombraradio', [0, 0.05]),
      deslizador('sombradistancia', [0, 0.05]),
      deslizador('sombraangulo', [-180, 180]),
      { que: 'color', p: ['rs', 'gs', 'bs'], rotulo: 'editor.color' },
    ],
  },
];

/** Con qué se estrena una sombra: pegada a lo que la da, no se vería. */
export const SOMBRA_NUEVA = { sombraradio: 0.01, sombradistancia: 0.01, sombraangulo: 45 } as const;

export const OPACIDAD: Mando = deslizador('opacidad', [0, 1]);
/** La de lo que se pinta, sin la de sus efectos. */
export const INTERIOR: Mando = deslizador('interior', [0, 1]);

export const ROTULO_MEZCLA: Record<Mezcla | 'normal', Clave> = {
  normal: 'editor.blendNormal',
  multiplicar: 'editor.blendMultiply',
  trama: 'editor.blendScreen',
  superponer: 'editor.blendOverlay',
  luzsuave: 'editor.blendSoftLight',
  luzfuerte: 'editor.blendHardLight',
  luzlineal: 'editor.blendLinearLight',
  sobreexponer: 'editor.blendColorDodge',
  subexponer: 'editor.blendColorBurn',
  oscurecer: 'editor.blendDarken',
  aclarar: 'editor.blendLighten',
  diferencia: 'editor.blendDifference',
  exclusion: 'editor.blendExclusion',
  sumar: 'editor.blendAdd',
  restar: 'editor.blendSubtract',
  tono: 'editor.hue',
  saturacion: 'editor.saturation',
  color: 'editor.color',
  luminosidad: 'editor.luminance',
  quemalineal: 'editor.blendLinearBurn',
  colormasoscuro: 'editor.blendDarkerColor',
  colormasclaro: 'editor.blendLighterColor',
  luzviva: 'editor.blendVividLight',
  luzfocal: 'editor.blendPinLight',
  mezcladura: 'editor.blendHardMix',
  dividir: 'editor.blendDivide',
  media: 'editor.blendAverage',
  negacion: 'editor.blendNegation',
  reflejo: 'editor.blendReflect',
  brillo: 'editor.glow',
  contranegado: 'editor.blendContrastNegate',
  borrar: 'editor.blendErase',
};

/** La lista de «Fusión»: por familias, como se buscan. `null` es la de cada uno sin fusión. */
export const MEZCLAS_EN_ORDEN: readonly Mezcla[] = [
  ...(['oscurecer', 'multiplicar', 'subexponer', 'quemalineal', 'colormasoscuro'] as const),
  ...(['aclarar', 'trama', 'sobreexponer', 'sumar', 'colormasclaro'] as const),
  ...(['superponer', 'luzsuave', 'luzfuerte', 'luzviva', 'luzlineal'] as const),
  ...(['luzfocal', 'mezcladura', 'diferencia', 'exclusion', 'restar', 'dividir'] as const),
  ...(['tono', 'saturacion', 'color', 'luminosidad'] as const),
  ...(['media', 'negacion', 'reflejo', 'brillo', 'contranegado', 'borrar'] as const),
];

const DE_PINCEL = { difuminado: [0, 1] } as const;

export const ROTULO_MASCARA: Record<TipoMascara | 'ninguna', Clave> = {
  ninguna: 'editor.maskNone',
  pincel: 'editor.maskBrush',
  lineal: 'editor.maskLinear',
  radial: 'editor.maskRadial',
  luces: 'editor.maskLuminosity',
  color: 'editor.maskColor',
  canal: 'editor.channel',
  banda: 'editor.maskBand',
  compuesta: 'editor.maskCompound',
  muestra: 'editor.maskSample',
  silueta: 'editor.maskLayer',
};

/** Los de una máscara de canal, por su número. */
export const CANALES_DE_MASCARA: readonly Clave[] = [
  'editor.luminance',
  ...COLORES,
  'editor.opacity',
  'editor.cyan',
  'editor.magenta',
  'editor.yellow',
  'editor.black',
  'editor.labL',
  'editor.labA',
  'editor.labB',
];

/** Cómo se compara un color de muestra, por su número. */
export const MODELOS_DE_MUESTRA: readonly Clave[] = [
  'editor.spaceRgb',
  'editor.hue',
  'editor.spaceLab',
  'editor.luminance',
  'editor.spaceCmyk',
];

const DE_MASCARA: Partial<Record<TipoMascara, readonly Mando[]>> = {
  canal: [
    {
      que: 'lista',
      p: 'canal',
      rotulo: 'editor.channel',
      opciones: CANALES_DE_MASCARA,
      desde: 0,
    },
  ],
  muestra: [
    { que: 'color', p: ['r', 'g', 'b'], rotulo: 'editor.color' },
    {
      que: 'lista',
      p: 'modelo',
      rotulo: 'editor.colorModel',
      opciones: MODELOS_DE_MUESTRA,
      desde: 0,
    },
    deslizador('tolerancia', [0, 0.6]),
    deslizador('suavidad', [0, 1]),
  ],
  silueta: [
    {
      que: 'lista',
      p: 'luz',
      rotulo: 'editor.channel',
      opciones: ['editor.opacity', 'editor.luminance'],
      desde: 0,
    },
  ],
};

/** Las de sitio se arrastran en la foto; aquí, para afinarlas y para el teclado. */
export const mandosDeMascara = (tipo: TipoMascara): readonly Mando[] =>
  DE_MASCARA[tipo] ??
  Object.entries(tipo === 'pincel' ? DE_PINCEL : RANGOS_MASCARA[tipo]).map(([p, rango]) =>
    deslizador(
      p,
      p === 'rx' || p === 'ry'
        ? [0.01, 1]
        : ['x', 'y', 'x0', 'y0', 'x1', 'y1'].includes(p)
          ? [0, 1]
          : p === 'grueso'
            ? [0, 0.03]
            : p === 'fino'
              ? [0, 0.01]
              : rango,
    ),
  );

const AFINAR: Partial<Record<string, Mando>> = {
  redondo: { que: 'interruptor', p: 'redondo', rotulo: 'editor.roundCorners' },
  alineacion: {
    que: 'lista',
    p: 'alineacion',
    rotulo: 'editor.position',
    opciones: ['editor.fxOutside', 'editor.fxCenter', 'editor.fxInside'],
    desde: 0,
  },
  original: { que: 'interruptor', p: 'original', rotulo: 'editor.maskOriginal' },
};

/**
 * Los que cambian cualquier máscara, ya hecha, en el orden en que se hacen. El pincel tiene su
 * propio difuminado, y el alcance es de los que afinan ([RETOQUES_DE_MASCARA]).
 */
export const mandosDeAfinar = ({ tipo, params: q = {} }: Mascara): Mando[] =>
  Object.entries(OPCIONALES_DE_MASCARA)
    .filter(
      ([p]) =>
        p !== 'alcance' &&
        (p !== 'suavizado' || tipo !== 'pincel') &&
        (p !== 'redondo' || !!q.crecer || !!q.contorno) &&
        (p !== 'alineacion' || !!q.contorno),
    )
    .map(([p, rango]) => AFINAR[p] ?? deslizador(p, rango));

/** Cómo se junta una parte de una máscara compuesta con las de antes. El signo es el de siempre
 * de los conjuntos: el nombre entero no cabe junto al de la parte. */
export const OPERACION: Record<Operacion | 'sumar', { rotulo: Clave; signo: string }> = {
  sumar: { rotulo: 'editor.blendAdd', signo: '+' },
  restar: { rotulo: 'editor.blendSubtract', signo: '−' },
  cortar: { rotulo: 'editor.maskIntersect', signo: '∩' },
  xor: { rotulo: 'editor.maskXor', signo: '⊕' },
  afinar: { rotulo: 'editor.refineEdge', signo: '≈' },
  difuminar: { rotulo: 'editor.softenEdge', signo: '∼' },
};

// ── La lista de capas ───────────────────────────────────────────────────────

/** Las etiquetas de color, por su número menos uno. */
export const ETIQUETAS: readonly { rotulo: Clave; color: string }[] = [
  { rotulo: 'editor.red', color: '#dc3f3f' },
  { rotulo: 'editor.orange', color: '#e08a2e' },
  { rotulo: 'editor.yellow', color: '#d9b81f' },
  { rotulo: 'editor.green', color: '#3f9d55' },
  { rotulo: 'editor.blue', color: '#3b7dd8' },
  { rotulo: 'editor.purple', color: '#8a5bd1' },
  { rotulo: 'editor.gray', color: '#8a8f98' },
];

/** Lo que las enlazadas comparten, y una se puede quedar para sí. */
export const ROTULO_COMPARTIDO: Record<Compartido, Clave> = {
  opacidad: 'editor.opacity',
  sitio: 'editor.position',
  mezcla: 'editor.blend',
  mascara: 'editor.mask',
  efectos: 'editor.layerEffects',
};

/** Los pinceles de ajuste: cada uno pinta una capa de estas. */
export const PINCELES = [
  { id: 'aclarar', rotulo: 'editor.brushDodge', capa: { tipo: 'exposicion', valor: 0.6 } },
  { id: 'oscurecer', rotulo: 'editor.brushBurn', capa: { tipo: 'exposicion', valor: -0.6 } },
  { id: 'intenso', rotulo: 'editor.vibrance', capa: { tipo: 'intensidad', valor: 0.6 } },
  { id: 'saturar', rotulo: 'editor.brushSaturate', capa: { tipo: 'saturacion', valor: 0.4 } },
  { id: 'desaturar', rotulo: 'editor.brushDesaturate', capa: { tipo: 'saturacion', valor: -0.6 } },
  { id: 'mediana', rotulo: 'editor.median', capa: { tipo: 'mediana' } },
  { id: 'enfocar', rotulo: 'editor.sharpen', capa: { tipo: 'nitidez' } },
  { id: 'claridad', rotulo: 'editor.clarity', capa: { tipo: 'claridad', valor: 0.5 } },
  { id: 'desenfocar', rotulo: 'editor.blur', capa: { tipo: 'desenfoque' } },
] as const satisfies readonly {
  id: string;
  rotulo: Clave;
  capa: { tipo: TipoPaso; valor?: number };
}[];
export type Pincel = (typeof PINCELES)[number]['id'];

/** Los tonos en los que se notan aclarar y oscurecer: el primero, en todos. */
export const TONOS_DE_PINCEL = [
  'editor.tonesAll',
  'editor.shadows',
  'editor.midtones',
  'editor.highlights',
] as const satisfies readonly Clave[];
export const conTonos = (id: Pincel): boolean => id === 'aclarar' || id === 'oscurecer';

/** La capa que pinta ese pincel, todavía sin trazos. `tonos`, de [TONOS_DE_PINCEL]. */
export function capaDePincel(id: Pincel, tonos = 0, conserva = 1): Paso {
  const { capa } = PINCELES.find((p) => p.id === id)!;
  if (tonos > 0 && conTonos(id)) {
    const valor = id === 'aclarar' ? 0.4 : -0.4;
    return capaNueva('tonos', { params: { rango: tonos - 1, valor, conserva } });
  }
  return capaNueva(capa.tipo, 'valor' in capa ? { params: { valor: capa.valor } } : {});
}

export const ICONO: Partial<Record<TipoPaso, IconName>> = {
  clonar: 'stamp',
  corregir: 'tirita',
  ojosrojos: 'ojoRojo',
  licuar: 'licuar',
  rellenar: 'tirita',
  dedo: 'dedo',
  retoque: 'tirita',
  separacion: 'cajas',
  copia: 'copies',
  relleno: 'square',
  rampa: 'square',
  forma: 'formas',
  trazado: 'formas',
  texto: 'text',
  grupo: 'cajas',
  imagen: 'image',
  pintura: 'pincel',
  antes: 'undo',
};

export const limitesDeAjuste = (tipo: Ajuste): readonly [number, number] =>
  tipo === 'nitidez' ? [0, 3] : (RANGOS[tipo][AJUSTES[tipo].mueve] ?? [0, 1]);
