/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se puede elegir de las ayudas del lienzo: las cuadrículas ya hechas, a qué se pega lo que se
 * mueve y en qué se dice lo que mide un dibujo. La app nativa lleva una copia, en `catalogo.json`.
 */
import type { PhotosMessageKey as Clave } from '../i18n/index.js';
import { REJILLA, type Ayudas } from './ayudas.js';
import { ISOMETRICA } from './cuadriculas.js';
import type { Candidatas, Iman } from './iman.js';

/** Lo que se enseña o no encima de la foto, y con qué nombre. */
export const AYUDAS_A_LA_VISTA = {
  reglas: 'editor.rulers',
  guias: 'editor.guides',
  columnas: 'editor.columnGuides',
  margenes: 'editor.margins',
  cuadricula: 'editor.gridAid',
  pixeles: 'editor.pixelGrid',
} as const satisfies Record<string, Clave>;
export type AyudaALaVista = keyof typeof AYUDAS_A_LA_VISTA;

/** De qué color se dibuja cada cosa mientras no se diga otro, y cuánto se nota la cuadrícula. */
export const TINTAS = {
  tintaguias: 0x00a3ff,
  tintacolumnas: 0x14b8a6,
  tintamargenes: 0xd946ef,
  tintalineas: 0x808080,
  tintapartes: 0x808080,
} as const;
export const VELOS = { velolineas: 0.7, velopartes: 0.35 } as const;

/** Las clases de cuadrícula, por su número. */
export const CLASES_DE_REJILLA: readonly Clave[] = [
  'editor.gridAuto',
  'editor.gridSquare',
  'editor.gridRect',
  'editor.gridTwoAxes',
  'editor.gridThreeAxes',
  'editor.gridCube',
];
/** Los planos de una de tres ejes. */
export const PLANOS_DE_REJILLA: readonly Clave[] = [
  'editor.gridPlaneAll',
  'editor.gridPlaneTop',
  'editor.gridPlaneFront',
  'editor.gridPlaneSide',
];

/** De una cuadrícula ya hecha: hacia dónde van sus ejes, o cómo está girado su cubo. */
interface Rejilla {
  rotulo: Clave;
  params: Record<string, number>;
  /** Cuánto mide cada eje, en veces el primero; sin decirlo, lo mismo. */
  veces?: readonly number[];
}
const tresEjes = (angulo1: number, angulo2: number, angulo3: number) => ({
  rejilla: REJILLA.tresEjes,
  angulo1,
  angulo2,
  angulo3,
});
const cubo = (orientacion: number, elevacion: number) => ({
  rejilla: REJILLA.cubo,
  elevacion,
  orientacion,
  alabeo: 0,
});
export const REJILLAS_HECHAS: readonly Rejilla[] = [
  { rotulo: 'editor.gridIsometric', params: tresEjes(30, 150, -90) },
  { rotulo: 'editor.gridTriangular', params: tresEjes(0, 60, 120) },
  { rotulo: 'editor.gridDimetric', params: tresEjes(7, 138, -90), veces: [1, 0.5, 1] },
  { rotulo: 'editor.gridTrimetricLeft', params: cubo(30, 25) },
  { rotulo: 'editor.gridTrimetricRight', params: cubo(60, 25) },
  { rotulo: 'editor.gridOblique', params: tresEjes(0, 135, -90), veces: [1, 0.5, 1] },
  { rotulo: 'editor.gridCubeIsometric', params: cubo(45, ISOMETRICA) },
];

/** Los de una cuadrícula ya hecha, con la separación, las divisiones, el sitio y los colores de antes. */
export function conRejillaHecha(
  { params: q = {}, ...a }: Ayudas,
  { params, veces }: Rejilla,
  cada: number,
): Ayudas {
  const { rejilla: _, plano: _p, cada2: _2, cada3: _3, partes2: _4, partes3: _5, ...resto } = q;
  const sin = Object.fromEntries(
    Object.entries(resto).filter(([k]) => !/^(?:angulo\d|elevacion|orientacion|alabeo)$/.test(k)),
  );
  const suyas = Object.fromEntries(
    (veces ?? []).flatMap((k, i) => (k === 1 ? [] : [[`cada${i + 1}`, cada * k]])),
  );
  return { ...a, params: { ...sin, cada1: cada, ...suyas, ...params } };
}

/** Los interruptores del ajuste; los de `con` solo cuentan con el suyo puesto. */
type SiONo = {
  [K in keyof Iman]: Iman[K] extends boolean ? K : never;
}[keyof Iman];
export const OPCIONES_DE_IMAN: readonly { id: SiONo; rotulo: Clave; con?: SiONo }[] = [
  { id: 'rejilla', rotulo: 'editor.gridAid' },
  { id: 'guias', rotulo: 'editor.guides' },
  { id: 'pagina', rotulo: 'editor.snapPage' },
  { id: 'mediapagina', rotulo: 'editor.snapPageMiddle', con: 'pagina' },
  { id: 'margenes', rotulo: 'editor.margins' },
  { id: 'mediomargen', rotulo: 'editor.snapMarginMiddle', con: 'margenes' },
  { id: 'cajas', rotulo: 'editor.snapBoxes' },
  { id: 'medios', rotulo: 'editor.snapBoxMiddle', con: 'cajas' },
  { id: 'huecos', rotulo: 'editor.snapGaps' },
  { id: 'claves', rotulo: 'editor.snapKeyPoints' },
  { id: 'contornos', rotulo: 'editor.snapGeometry' },
  { id: 'seleccion', rotulo: 'editor.snapSelection' },
  { id: 'trazos', rotulo: 'editor.snapStrokes' },
];
/** Y los que no son a qué, sino cómo. */
export const OPCIONES_DE_PIXEL: typeof OPCIONES_DE_IMAN = [
  { id: 'pixeles', rotulo: 'editor.snapPixels' },
  { id: 'enteros', rotulo: 'editor.snapWholePixels', con: 'pixeles' },
];
export const OPCIONES_DE_CANDIDATAS: typeof OPCIONES_DE_IMAN = [
  { id: 'visibles', rotulo: 'editor.snapVisible' },
  { id: 'ensenyar', rotulo: 'editor.snapShow' },
];

export const CANDIDATAS: Record<Candidatas, Clave> = {
  recientes: 'editor.snapFromRecent',
  nivel: 'editor.snapFromLevel',
  dentro: 'editor.snapFromInside',
  todas: 'editor.snapFromAll',
};

/** Lo de siempre: puesto, y listo para poner cosas encima de una foto. */
export const IMAN: Iman = {
  si: true,
  alcance: 8,
  rejilla: true,
  guias: true,
  pagina: true,
  mediapagina: true,
  margenes: true,
  mediomargen: false,
  cajas: true,
  medios: true,
  huecos: false,
  claves: false,
  contornos: false,
  seleccion: false,
  trazos: false,
  pixeles: false,
  enteros: false,
  candidatas: 'todas',
  cuantas: 6,
  visibles: true,
  ensenyar: false,
};

/** A qué se pega en cada configuración; lo que no dice, a eso no. */
const con = (...ids: readonly SiONo[]): Partial<Iman> =>
  Object.fromEntries(
    [...OPCIONES_DE_IMAN, ...OPCIONES_DE_PIXEL].map(({ id }) => [id, ids.includes(id)]),
  );
export const IMANES_HECHOS: readonly { rotulo: Clave; iman: Partial<Iman> }[] = [
  {
    rotulo: 'editor.snapSetPage',
    iman: con('rejilla', 'guias', 'pagina', 'mediapagina', 'margenes'),
  },
  {
    rotulo: 'editor.snapSetPageObjects',
    iman: con('rejilla', 'guias', 'pagina', 'mediapagina', 'margenes', 'cajas', 'medios'),
  },
  {
    rotulo: 'editor.snapSetObjects',
    iman: con('pagina', 'mediapagina', 'cajas', 'medios', 'huecos', 'claves'),
  },
  { rotulo: 'editor.snapSetCurves', iman: con('claves', 'contornos', 'seleccion') },
  {
    rotulo: 'editor.snapSetInterface',
    iman: con('rejilla', 'guias', 'pagina', 'cajas', 'medios', 'huecos', 'pixeles', 'enteros'),
  },
];

/** ¿Es la que está puesta? */
export const esElPuesto = (m: Iman, { iman }: { iman: Partial<Iman> }): boolean =>
  Object.entries(iman).every(([k, v]) => m[k as keyof Iman] === v);
