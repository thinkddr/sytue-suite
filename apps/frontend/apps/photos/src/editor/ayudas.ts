/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las guías, las columnas, los márgenes y la cuadrícula de una foto: lo mismo que
 * `apps/nucleo/photos/model/ayudas.go`, donde se cuenta qué son. Van con ella y no cambian ni un píxel.
 */
import {
  cadena,
  letrero,
  numerosDe,
  objeto,
  paramsDe,
  validaParams,
  type Limites,
  numero,
  primero,
  varios,
} from './compuestas.js';

export interface Ayudas {
  /** Las guías: a qué parte del ancho, y a qué parte del alto. */
  verticales?: readonly number[];
  horizontales?: readonly number[];
  params?: Record<string, number>;
  vistas?: readonly VistaGuardada[];
  muestras?: readonly Muestra[];
}

/** Un punto de la foto del que se mira el color, y cómo se dice. */
export interface Muestra {
  params: Readonly<Record<'x' | 'y' | 'modelo', number>>;
}

/** Desde dónde se mira la foto: qué punto queda en el centro de la mesa, cuánto se amplía y su giro. */
export interface VistaGuardada {
  nombre: string;
  params: { x: number; y: number; z: number; giro: number };
}

/** Las clases de cuadrícula, en `rejilla`. */
export const REJILLA = {
  automatica: 0,
  cuadrada: 1,
  rectangular: 2,
  dosEjes: 3,
  tresEjes: 4,
  cubo: 5,
} as const;

export const MAX_GUIAS = 100;
export const MAX_VISTAS = 32;
export const MAX_MUESTRAS = 16;
const EN_EL_MARCO = [-40, 41] as const;
const TINTA = [0, 0xffffff] as const;

export const RANGOS_DE_AYUDAS: Limites = {
  origenx: EN_EL_MARCO,
  origeny: EN_EL_MARCO,
  fijas: [0, 1],
  izquierda: [0, 1],
  arriba: [0, 1],
  derecha: [0, 1],
  abajo: [0, 1],
  columnas: [1, 64],
  filas: [1, 64],
  medianil: [0, 1],
  relleno: [0, 1],
  rejilla: [0, 5],
  /** De los tres ejes: 0 todos, 1 el suelo, 2 el frente, 3 el lado. */
  plano: [0, 3],
  /** En cuántas partes se divide el ángulo entre dos ejes. */
  medios: [1, 12],
  centrox: EN_EL_MARCO,
  centroy: EN_EL_MARCO,
  cada1: [0.0001, 2],
  cada2: [0.0001, 2],
  cada3: [0.0001, 2],
  partes1: [1, 64],
  partes2: [1, 64],
  partes3: [1, 64],
  angulo1: [-180, 180],
  angulo2: [-180, 180],
  angulo3: [-180, 180],
  elevacion: [-90, 90],
  orientacion: [-180, 180],
  alabeo: [-180, 180],
  tintaguias: TINTA,
  tintacolumnas: TINTA,
  tintamargenes: TINTA,
  tintalineas: TINTA,
  tintapartes: TINTA,
  velolineas: [0, 1],
  velopartes: [0, 1],
  /** Lo que mide de verdad el lado largo, en metros, y en qué unidad se dice. */
  metros: [1e-6, 1e9],
  medida: [0, 7],
};

export const RANGOS_DE_VISTA = {
  x: [0, 1],
  y: [0, 1],
  z: [0.01, 1000],
  giro: [-180, 180],
} as const satisfies Limites;

export const RANGOS_DE_MUESTRA = {
  x: [0, 1],
  y: [0, 1],
  /** Uno de `MODELOS`. */
  modelo: [0, 7],
} as const satisfies Limites;

const validaVistas = (vistas: readonly VistaGuardada[] = []): string | null =>
  vistas.length > MAX_VISTAS
    ? `${vistas.length} vistas guardadas`
    : primero(vistas, (v) =>
        v.nombre
          ? (letrero('una vista', v.nombre) ??
            validaParams('una vista', { ...v.params }, RANGOS_DE_VISTA, {}))
          : 'una vista guardada necesita nombre',
      );

export function validaAyudas(a: Ayudas | undefined): string | null {
  if (!a) return null;
  return (
    primero([a.verticales ?? [], a.horizontales ?? []], (guias) =>
      guias.length > MAX_GUIAS
        ? `${guias.length} guías; el máximo es ${MAX_GUIAS}`
        : primero(guias, (v) => numero('una guía', v, EN_EL_MARCO)),
    ) ??
    validaVistas(a.vistas) ??
    ((a.muestras?.length ?? 0) > MAX_MUESTRAS
      ? `${a.muestras!.length} muestras de color; el máximo es ${MAX_MUESTRAS}`
      : primero(a.muestras ?? [], (m) =>
          validaParams('una muestra', { ...m.params }, RANGOS_DE_MUESTRA, {}),
        )) ??
    validaParams('las ayudas', a.params ?? {}, {}, RANGOS_DE_AYUDAS)
  );
}

/** ¿Hay alguna? */
export const hayAyudas = (a: Ayudas | undefined): a is Ayudas =>
  !!a && Object.values(a).some((v) => Object.keys((v ?? {}) as object).length > 0);

export const ayudasCanonicas = (a: Ayudas | undefined): string | false =>
  hayAyudas(a) &&
  objeto({
    verticales: numerosDe(a.verticales),
    horizontales: numerosDe(a.horizontales),
    params: paramsDe(a.params),
    vistas: varios(a.vistas, (v) =>
      objeto({ nombre: cadena(v.nombre), params: paramsDe({ ...v.params }) }),
    ),
    muestras: varios(a.muestras, (m) => objeto({ params: paramsDe({ ...m.params }) })),
  });
