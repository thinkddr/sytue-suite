/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Con qué dibuja cada herramienta de comentar. Cada una lleva lo suyo y se recuerda de un
 * documento a otro: quien resalta en amarillo y tacha en rojo no lo elige cada vez. Fyne:
 * `trazodeherramienta.go`.
 */
import { guardar, leer } from '../editor/recuerdos';
import type { AnotacionNueva, Puntas } from './api';
import { colorARGB } from './api';
import { COLOR_DE_MARCA, esMarca } from './marcasDeRellenar';

/** Los de una línea. */
export const ESTILOS = ['seguida', 'guiones', 'puntos', 'nube'] as const;
export type Estilo = (typeof ESTILOS)[number];

export interface Trazo {
  /** `#rrggbb`. */
  color: string;
  grosor: number;
  /** En tanto por ciento. */
  opacidad: number;
  /** `#rrggbb`; vacío, sin relleno. */
  relleno: string;
  estilo: Estilo;
  /** Lo que se toma de un comentario ya puesto: «Usar para los próximos». */
  puntas?: Puntas;
  borde?: number;
  tamano?: number;
  alineacion?: number;
}

export const GROSOR = { minimo: 1, maximo: 12 };

/** En qué puede empezar y acabar una línea, con los nombres de la norma (ISO 32000-2, tabla 179). */
export const PUNTAS = [
  'None',
  'OpenArrow',
  'ClosedArrow',
  'ROpenArrow',
  'RClosedArrow',
  'Circle',
  'Square',
  'Diamond',
  'Butt',
  'Slash',
];

/** Lo cambiado de cada una. Lo elegido con la mano puesta es para la próxima que se coja. */
export type Trazos = Record<string, Partial<Trazo>>;

/** Las formas cerradas y los textos, que son los que se rellenan. */
export const SE_RELLENAN = ['rectangulo', 'elipse', 'poligono', 'nube', 'texto', 'llamada'];

/** Las que se rizan, y todas las que llevan una línea. */
export const SE_RIZAN = ['rectangulo', 'elipse', 'poligono'];
export const CON_LINEA = [
  ...SE_RIZAN,
  'nube',
  'linea',
  'flecha',
  'polilinea',
  'medida',
  'perimetro',
  'area',
  'angulo',
  'diametro',
  'radio',
  'arco',
  'circulo',
  'volumen',
  'lapiz',
];

/** Lo que miden sus trazos y sus huecos, según lo gruesa que es. */
export const guionesDe = (estilo: Estilo, grosor: number): number[] =>
  ({ guiones: [4 * grosor, 2 * grosor], puntos: [grosor, 2 * grosor], seguida: [], nube: [] })[
    estilo
  ];

/** Las marcas de rellenar van juntas: el mismo impreso lleva unas y otras. Con la de ampliar no se
 * dibuja: lo que se elija es para la siguiente, como con la mano. */
const suya = (h: string): string => (esMarca(h) ? 'marca' : h === 'ampliar' ? 'mano' : h);

export function trazoDe(trazos: Trazos, h: string): Trazo {
  return {
    color: esMarca(h) ? COLOR_DE_MARCA : '#f9b923',
    grosor: 2,
    // El resaltador deja leer lo de debajo.
    opacidad: h === 'resaltar' || h === 'zona' ? 40 : 100,
    relleno: '',
    estilo: 'seguida',
    ...trazos[suya(h)],
  };
}

/** Lo que queda al cambiar algo con `h` puesta. */
export function conTrazo(trazos: Trazos, h: string, cambio: Partial<Trazo>): Trazos {
  const { borde, ...suyo } = trazos[suya(h)] ?? {};
  // Una que iba sin borde vuelve a tenerlo al darle grosor, y al quitarle el relleno: no se vería.
  const sigue = borde !== undefined && !(borde === 0 && (cambio.grosor || cambio.relleno === ''));
  return { ...trazos, [suya(h)]: { ...suyo, ...(sigue && { borde }), ...cambio } };
}

/** Al coger `h` se queda con lo que se eligió con la mano. */
export function alCoger(trazos: Trazos, h: string): Trazos {
  const { mano, ...resto } = trazos;
  return mano && h !== 'mano' ? conTrazo(resto, h, mano) : trazos;
}

/** Pone a una anotación lo de su herramienta que no lleva ya. */
export function conSuTrazo(a: AnotacionNueva, trazo: Trazo): AnotacionNueva {
  const { color: _color, grosor: _grosor, opacidad, relleno, estilo, ...tomado } = trazo;
  // Lo del lápiz viaja como «tinta».
  const con = a.tipo === 'tinta' ? 'lapiz' : a.tipo;
  const guiones = CON_LINEA.includes(con) ? guionesDe(estilo, a.grosor) : [];
  return {
    ...a,
    opacidad: opacidad / 100,
    ...(relleno !== '' &&
      !a.color_interior &&
      SE_RELLENAN.includes(a.tipo) && { color_interior: colorARGB(relleno) }),
    ...(guiones.length > 0 && { guiones }),
    ...(estilo === 'nube' && SE_RIZAN.includes(a.tipo) && { nube: 1 }),
    ...tomado,
  };
}

const esColor = (v: unknown): v is string => typeof v === 'string' && /^#[0-9a-f]{6}$/i.test(v);
const entre = (v: unknown, desde: number, hasta: number): v is number =>
  Number.isInteger(v) && (v as number) >= desde && (v as number) <= hasta;
const mide = (v: unknown, desde: number, hasta: number): v is number =>
  typeof v === 'number' && v >= desde && v <= hasta;
const sonPuntas = (v: unknown): v is Puntas =>
  Array.isArray(v) && v.length === 2 && v.every((p: string) => PUNTAS.includes(p));

const CLAVE = 'pdfTrazos';

export function leerTrazos(): Trazos {
  const v = leer(CLAVE);
  if (typeof v !== 'object' || v === null) return {};
  return Object.fromEntries(
    Object.entries(v as Record<string, Partial<Trazo> | null>).map(([h, t]) => [
      h,
      {
        ...(esColor(t?.color) && { color: t.color }),
        ...(entre(t?.grosor, GROSOR.minimo, GROSOR.maximo) && { grosor: t.grosor }),
        ...(entre(t?.opacidad, 1, 100) && { opacidad: t.opacidad }),
        ...((t?.relleno === '' || esColor(t?.relleno)) && { relleno: t.relleno }),
        ...(t?.estilo && ESTILOS.includes(t.estilo) && { estilo: t.estilo }),
        ...(sonPuntas(t?.puntas) && { puntas: t.puntas }),
        ...(mide(t?.borde, 0, 100) && { borde: t.borde }),
        ...(mide(t?.tamano, 1, 2000) && { tamano: t.tamano }),
        ...(entre(t?.alineacion, 0, 2) && { alineacion: t.alineacion }),
      },
    ]),
  );
}

export function guardarTrazos({ mano: _, ...trazos }: Trazos): void {
  guardar(CLAVE, trazos);
}

/** Si la herramienta sigue puesta tras comentar, o se vuelve a la mano. */
const CLAVE_DE_SEGUIR = 'pdfSeguir';
export const leerSeguir = (): boolean => leer(CLAVE_DE_SEGUIR) !== false;
export const guardarSeguir = (si: boolean): void => guardar(CLAVE_DE_SEGUIR, si ? null : false);
