/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los estilos de tabla de Docus y de Diapos: una familia (de líneas, cuadrícula, media u oscura) en
 * uno de seis colores, y qué partes de la tabla se distinguen. La tabla dice el suyo en
 * `data-estilo-tabla="media-blue encabezado filas"` y cada celda lleva el aspecto que le toca en su
 * `style`, de modo que cualquiera que lea el documento la ve igual. Aquí está solo el cálculo; lo
 * que se escribe en la tabla, en `canvas/estiloDeTabla.ts`. Su espejo es
 * `apps/nucleo/office/tablas`; los vectores comparan los dos.
 */

export const ATRIBUTO_ESTILO_TABLA = 'data-estilo-tabla';

export const FAMILIAS_DE_TABLA = ['lineas', 'rejilla', 'media', 'oscura'] as const;
export type FamiliaDeTabla = (typeof FAMILIAS_DE_TABLA)[number];

/** De cada color, el del encabezado (que lleva letra blanca), el de las rayas y dos de fondo. */
const TONOS = {
  slate: ['475569', '94A3B8', 'CBD5E1', 'F1F5F9'],
  blue: ['2563EB', '93C5FD', 'BFDBFE', 'EFF6FF'],
  green: ['15803D', '86EFAC', 'BBF7D0', 'F0FDF4'],
  amber: ['B45309', 'FCD34D', 'FDE68A', 'FFFBEB'],
  red: ['DC2626', 'FCA5A5', 'FECACA', 'FEF2F2'],
  violet: ['7C3AED', 'C4B5FD', 'DDD6FE', 'F5F3FF'],
} as const;
export type ColorDeTabla = keyof typeof TONOS;
export const COLORES_DE_TABLA = Object.keys(TONOS) as ColorDeTabla[];

/** Las partes que se distinguen, en el orden de las casillas de Office. */
export const PARTES_DE_TABLA = [
  'encabezado',
  'total',
  'filas',
  'primera',
  'ultima',
  'columnas',
] as const;
export type ParteDeTabla = (typeof PARTES_DE_TABLA)[number];

export interface EstiloDeTabla {
  familia: FamiliaDeTabla;
  color: ColorDeTabla;
  /** Las encendidas, en el orden de PARTES_DE_TABLA. */
  partes: ParteDeTabla[];
}

/** Las que lleva un estilo recién elegido. */
const PARTES_DE_SERIE: readonly ParteDeTabla[] = ['encabezado', 'filas'];

const RE_ESTILO = new RegExp(`^(${FAMILIAS_DE_TABLA.join('|')})-(${COLORES_DE_TABLA.join('|')})$`);

/** El estilo que dice el atributo de una tabla; null, ninguno que se conozca. */
export function leerEstiloDeTabla(v: string | null): EstiloDeTabla | null {
  const [id = '', ...resto] = (v ?? '').trim().split(/\s+/);
  const m = RE_ESTILO.exec(id);
  if (!m) return null;
  return {
    familia: m[1] as FamiliaDeTabla,
    color: m[2] as ColorDeTabla,
    partes: PARTES_DE_TABLA.filter((p) => resto.includes(p)),
  };
}

export const escribirEstiloDeTabla = (e: EstiloDeTabla): string =>
  [`${e.familia}-${e.color}`, ...e.partes].join(' ');

/**
 * El estilo que deja la orden `tableStyle` sobre el puesto: un id (`media-blue`) conserva las partes
 * que hubiera, y `parte:total` enciende o apaga una. 'none' lo quita. undefined, no es una orden.
 */
export function conOrdenDeTabla(
  puesto: EstiloDeTabla | null,
  orden: string,
): EstiloDeTabla | null | undefined {
  if (orden === 'none') return null;
  const parte = PARTES_DE_TABLA.find((p) => orden === `parte:${p}`);
  if (parte) {
    if (!puesto) return undefined;
    const partes = PARTES_DE_TABLA.filter((p) => puesto.partes.includes(p) !== (p === parte));
    return { ...puesto, partes };
  }
  const e = RE_ESTILO.test(orden) ? leerEstiloDeTabla(orden) : null;
  return e ? { ...e, partes: puesto?.partes ?? [...PARTES_DE_SERIE] } : undefined;
}

/** Dónde está una celda en la rejilla de su tabla, y cuántas filas y columnas ocupa. */
export interface SitioDeCelda {
  r: number;
  c: number;
  rs: number;
  cs: number;
}

/** Colores RRGGBB; vacío, el de serie. */
export interface AspectoDeCelda {
  fondo: string;
  tinta: string;
  negrita: boolean;
  /** Arriba, derecha, abajo e izquierda: `2 2563EB` (px y color) o vacío. */
  bordes: [string, string, string, string];
}

interface Parte {
  fondo?: string;
  tinta?: string;
  negrita?: boolean;
  /** Sus rayas: las de fuera y las que separan sus filas y sus columnas. */
  arriba?: string;
  abajo?: string;
  lados?: string;
  entreFilas?: string;
  entreColumnas?: string;
}

const BLANCO = 'FFFFFF';
const FUERTE: Parte = { negrita: true };

const todas = (raya: string): Parte => ({
  arriba: raya,
  abajo: raya,
  lados: raya,
  entreFilas: raya,
  entreColumnas: raya,
});

/** Lo que cada parte de un estilo da a sus celdas. `banda` es la de una fila o una columna alterna. */
function partesDe(
  e: EstiloDeTabla,
): Record<'toda' | 'banda' | 'encabezado' | 'total' | 'extremo', Parte> {
  const [fuerte, medio, claro, tenue] = TONOS[e.color];
  const banda = { fondo: tenue };
  switch (e.familia) {
    case 'lineas':
      return {
        toda: { arriba: `1 ${fuerte}`, abajo: `1 ${fuerte}` },
        banda,
        encabezado: { negrita: true, abajo: `1 ${fuerte}` },
        total: { negrita: true, arriba: `1 ${fuerte}` },
        extremo: FUERTE,
      };
    case 'rejilla':
      return {
        toda: todas(`1 ${medio}`),
        banda,
        encabezado: { negrita: true, abajo: `2 ${medio}` },
        total: { negrita: true, arriba: `2 ${medio}` },
        extremo: FUERTE,
      };
    case 'media':
      return {
        toda: todas(`1 ${medio}`),
        banda,
        encabezado: { fondo: fuerte, tinta: BLANCO, negrita: true, ...todas(`1 ${fuerte}`) },
        total: { negrita: true, arriba: `2 ${fuerte}` },
        extremo: FUERTE,
      };
    case 'oscura': {
      const plena = { fondo: fuerte, tinta: BLANCO, negrita: true };
      return {
        toda: { fondo: tenue, ...todas(`1 ${BLANCO}`) },
        banda: { fondo: claro },
        encabezado: { ...plena, abajo: `2 ${BLANCO}` },
        total: { ...plena, arriba: `2 ${BLANCO}` },
        extremo: plena,
      };
    }
  }
}

const grosor = (raya: string): number => Number.parseInt(raya, 10) || 0;
/** De dos rayas en el mismo sitio se queda la más gruesa y, si son iguales, la de antes. */
const gana = (antes: string, despues: string): string =>
  grosor(despues) > grosor(antes) ? despues : antes;

/** El aspecto de cada celda de una tabla de `filas` × `columnas` con ese estilo. */
export function aspectosDeTabla(
  e: EstiloDeTabla,
  celdas: readonly SitioDeCelda[],
  filas: number,
  columnas: number,
): AspectoDeCelda[] {
  const p = partesDe(e);
  const con = Object.fromEntries(PARTES_DE_TABLA.map((x) => [x, e.partes.includes(x)])) as Record<
    ParteDeTabla,
    boolean
  >;
  const alterna = (n: number, saltaUna: boolean): boolean => (n - Number(saltaUna)) % 2 === 0;
  const sueltas = celdas.map(({ r, c, rs, cs }): AspectoDeCelda => {
    const a: AspectoDeCelda = { fondo: '', tinta: '', negrita: false, bordes: ['', '', '', ''] };
    const izquierda = c === 0;
    const derecha = c + cs >= columnas;
    const encabezado = con.encabezado && r === 0;
    const total = con.total && !encabezado && r + rs >= filas;
    /** Una parte, sobre lo que ya hay. `arriba` y `abajo`: si la celda da a ese borde de la parte. */
    const poner = (q: Parte, arriba: boolean, abajo: boolean): void => {
      a.fondo = q.fondo ?? a.fondo;
      a.tinta = q.tinta ?? a.tinta;
      a.negrita ||= q.negrita ?? false;
      const rayas = [
        arriba ? q.arriba : q.entreFilas,
        derecha ? q.lados : q.entreColumnas,
        abajo ? q.abajo : q.entreFilas,
        izquierda ? q.lados : q.entreColumnas,
      ];
      rayas.forEach((x, k) => {
        a.bordes[k] = x ?? a.bordes[k]!;
      });
    };
    poner(p.toda, r === 0, r + rs >= filas);
    if (encabezado) poner(p.encabezado, true, true);
    else if (total) poner(p.total, true, true);
    else {
      const extremo = (con.primera && izquierda) || (con.ultima && derecha);
      const enBanda =
        (con.filas && alterna(r, con.encabezado)) ||
        (con.columnas && !extremo && alterna(c, con.primera));
      if (enBanda) poner(p.banda, false, false);
      if (extremo) poner(p.extremo, false, false);
    }
    return a;
  });
  return conRayasComunes(sueltas, celdas, filas, columnas);
}

/** La raya que comparten dos celdas es una: las dos dicen la que gana. */
function conRayasComunes(
  sueltas: readonly AspectoDeCelda[],
  celdas: readonly SitioDeCelda[],
  filas: number,
  columnas: number,
): AspectoDeCelda[] {
  const rejilla = new Map<number, number>();
  celdas.forEach(({ r, c, rs, cs }, k) => {
    for (let y = r; y < Math.min(r + rs, filas); y += 1)
      for (let x = c; x < Math.min(c + cs, columnas); x += 1) rejilla.set(y * columnas + x, k);
  });
  const raya = (r: number, c: number, lado: 0 | 1 | 2 | 3): string =>
    sueltas[rejilla.get(r * columnas + c) ?? -1]?.bordes[lado] ?? '';
  return sueltas.map((a, k) => {
    const { r, c, rs, cs } = celdas[k]!;
    const bordes: AspectoDeCelda['bordes'] = [...a.bordes];
    if (r > 0) bordes[0] = gana(raya(r - 1, c, 2), bordes[0]);
    if (c + cs < columnas) bordes[1] = gana(bordes[1], raya(r, c + cs, 3));
    if (r + rs < filas) bordes[2] = gana(bordes[2], raya(r + rs, c, 0));
    if (c > 0) bordes[3] = gana(raya(r, c - 1, 1), bordes[3]);
    return { ...a, bordes };
  });
}

/** Los fondos y las tintas que puede dar un estilo: otro color es de quien escribe. */
export function coloresDelEstilo(e: EstiloDeTabla): { fondos: string[]; tintas: string[] } {
  const partes = Object.values(partesDe(e));
  return {
    fondos: ['', ...partes.map((q) => q.fondo ?? '')],
    tintas: ['', ...partes.map((q) => q.tinta ?? '')],
  };
}
