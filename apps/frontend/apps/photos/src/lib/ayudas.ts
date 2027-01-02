/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que cada persona tiene a la vista encima de sus fotos en ESTE navegador, en qué mide y a qué se pega
 * lo que mueve. Las guías y la cuadrícula van con la foto; esto, no. Es un apunte más (`personal.ts`), y
 * Fyne guarda el mismo JSON (`ayudas_vista.go`), con los casos de `testdata/personal.json`.
 */
import { AYUDAS_A_LA_VISTA, IMAN, type AyudaALaVista } from '../editor/catalogo-ayudas.js';
import type { Candidatas, Iman } from '../editor/iman.js';
import { MODELOS } from '../editor/valores.js';
import { REAL, UNIDADES, type UnidadDeRegla } from '../editor/medidas.js';
import { json } from './personal.js';

export interface ImanPropio {
  nombre: string;
  iman: Iman;
}

export interface VistaDeAyudas {
  ver: Readonly<Record<AyudaALaVista, boolean>>;
  unidad: UnidadDeRegla;
  iman: Iman;
  propios: readonly ImanPropio[];
  /** El navegador y la información, abiertos. */
  navegador: boolean;
  informacion: boolean;
  /** Cómo se dice el color de debajo del puntero: uno de `MODELOS`. */
  modelo: number;
  /** Cada momento del historial, con su miniatura y su hora. */
  momentos: boolean;
}

export type TarjetaDeAbajo = 'navegador' | 'informacion';
type Puestas = Pick<VistaDeAyudas, TarjetaDeAbajo>;
/** Lo que tiene que medir la mesa para que quepan las dos a la vez. */
const JUNTAS = 520;

/** Las que se ven: si no caben las dos, la información. */
export const lasQueCaben = ({ navegador, informacion }: Puestas, mesa: number): Puestas => ({
  navegador: navegador && (mesa >= JUNTAS || !informacion),
  informacion,
});

/** Lo que queda al abrir o cerrar una. Donde no caben las dos, solo ella. */
export const alternada = (antes: Puestas, cual: TarjetaDeAbajo, mesa: number): Puestas => ({
  ...(mesa >= JUNTAS ? antes : { navegador: false, informacion: false }),
  [cual]: !lasQueCaben(antes, mesa)[cual],
});

/** Lo que se pone en una foto se ve; las reglas y la cuadrícula se piden. */
export const VER: VistaDeAyudas['ver'] = {
  reglas: false,
  guias: true,
  columnas: true,
  margenes: true,
  cuadricula: false,
  /** Solo de muy cerca. */
  pixeles: true,
};

export const MAX_IMANES = 12;
/** Entre qué puede estar cada número. */
export const LIMITES_DE_IMAN = { alcance: [1, 50], cuantas: [1, 20] } as const;
const CANDIDATAS: readonly Candidatas[] = ['recientes', 'nivel', 'dentro', 'todas'];

type Suelto = Record<string, unknown>;
const comoObjeto = (v: unknown): Suelto =>
  typeof v === 'object' && v !== null && !Array.isArray(v) ? (v as Suelto) : {};

function leerIman(guardado: unknown): Iman {
  const v = comoObjeto(guardado);
  return Object.fromEntries(
    Object.entries(IMAN).map(([k, si]) => {
      const x = v[k];
      if (typeof si === 'boolean') return [k, typeof x === 'boolean' ? x : si];
      if (typeof si === 'string') return [k, CANDIDATAS.find((c) => c === x) ?? si];
      const [min, max] = LIMITES_DE_IMAN[k as keyof typeof LIMITES_DE_IMAN];
      return [k, typeof x === 'number' ? Math.min(max, Math.max(min, Math.round(x))) : si];
    }),
  ) as unknown as Iman;
}

/** Lo guardado, saneado: lo que falta o no vale es lo de siempre. */
export function leerAyudas(guardado: string | null): VistaDeAyudas {
  const v = comoObjeto(json(guardado));
  const ver = comoObjeto(v.ver);
  return {
    ver: Object.fromEntries(
      (Object.keys(AYUDAS_A_LA_VISTA) as AyudaALaVista[]).map((k) => {
        const x = ver[k];
        return [k, typeof x === 'boolean' ? x : VER[k]];
      }),
    ) as unknown as VistaDeAyudas['ver'],
    unidad: ([...UNIDADES, REAL] as const).find((u) => u === v.unidad) ?? 'px',
    iman: leerIman(v.iman),
    propios: (Array.isArray(v.propios) ? (v.propios as unknown[]) : [])
      .map(comoObjeto)
      .flatMap(({ nombre, iman }) =>
        typeof nombre === 'string' && nombre.trim()
          ? [{ nombre: nombre.trim(), iman: leerIman(iman) }]
          : [],
      )
      .slice(0, MAX_IMANES),
    navegador: v.navegador === true,
    informacion: v.informacion === true,
    modelo: MODELOS[v.modelo as number] ? (v.modelo as number) : 0,
    momentos: v.momentos === true,
  };
}
