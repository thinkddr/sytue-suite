/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que los mandos del editor hacen con la receta: deslizadores, enderezar, filtros,
 * copiar y pegar ajustes, y el lote que se puede repetir. Todo son recetas que entran y salen,
 * sin tocar ni una foto.
 *
 * Fyne hace lo mismo en `apps/fyne/apps/photos/ajustes.go`, con los mismos casos en su
 * `testdata/edicion.json`.
 */
import type { RGB } from './color.js';
import {
  canonica,
  conLasDeDentro,
  esCapa,
  type Mascara,
  type Paso,
  type Receta,
  type TipoPaso,
} from './receta.js';

/**
 * Los ajustes que son UN deslizador: qué parámetro mueve cada uno y con qué va el resto. Un
 * paso de estos con cualquier cosa más —opacidad, máscara, nombre— ya no es el deslizador, es
 * una capa.
 */
export const AJUSTES = {
  exposicion: { mueve: 'valor' },
  contraste: { mueve: 'valor' },
  luces: { mueve: 'valor' },
  sombras: { mueve: 'valor' },
  blancos: { mueve: 'valor' },
  negros: { mueve: 'valor' },
  temperatura: { mueve: 'valor' },
  tinte: { mueve: 'valor' },
  intensidad: { mueve: 'valor' },
  saturacion: { mueve: 'valor' },
  claridad: { mueve: 'valor' },
  textura: { mueve: 'valor' },
  neblina: { mueve: 'valor' },
  nitidez: { mueve: 'cantidad', resto: { radio: 0.0015, umbral: 0.1 } },
  ruido: { mueve: 'valor' },
  vineta: { mueve: 'valor', resto: { radio: 0.4, suavidad: 0.6 } },
  grano: { mueve: 'valor', resto: { tamanyo: 1.5 } },
} as const satisfies Partial<
  Record<TipoPaso, { mueve: string; resto?: Readonly<Record<string, number>> }>
>;
export type Ajuste = keyof typeof AJUSTES;

export const esAjuste = (p: Paso): boolean =>
  p.tipo in AJUSTES &&
  p.params?.opacidad === undefined &&
  Object.entries(p).every(([campo, v]) => !v || campo === 'tipo' || campo === 'params');

/** Los cuatro de siempre: los que llevan los filtros y los que ajusta Sytue AI. */
export type Deslizador = Extract<Ajuste, 'exposicion' | 'contraste' | 'saturacion' | 'temperatura'>;
export const DESLIZADORES: readonly Deslizador[] = [
  'exposicion',
  'contraste',
  'saturacion',
  'temperatura',
];

const ultimo = (r: Receta, tipo: TipoPaso): Paso | undefined =>
  r.pasos.findLast((p) => p.tipo === tipo);

/** El valor vigente de un deslizador: el ÚLTIMO paso de su tipo, o 0. */
export const valorDe = (r: Receta, tipo: Ajuste): number =>
  r.pasos.findLast((p) => p.tipo === tipo && esAjuste(p))?.params?.[AJUSTES[tipo].mueve] ?? 0;

/**
 * Sustituye (o añade) el paso de ese deslizador, el último de los suyos y siempre por debajo
 * de las capas: subir la exposición no aclara el texto que se puso encima. A 0 se quita: no
 * ensucia la receta.
 */
export function conValor(r: Receta, tipo: Ajuste, valor: number): Receta {
  const pasos = r.pasos.filter((p) => !(p.tipo === tipo && esAjuste(p)));
  if (valor !== 0) {
    const ajuste = AJUSTES[tipo];
    const capa = pasos.findIndex((p) => esCapa(p) && !esAjuste(p));
    pasos.splice(capa < 0 ? pasos.length : capa, 0, {
      tipo,
      params: { [ajuste.mueve]: valor, ...('resto' in ajuste ? ajuste.resto : {}) },
    });
  }
  return { ...r, pasos };
}

/** Los grados que se ha enderezado la foto, o 0. */
export const gradosDe = (r: Receta): number => ultimo(r, 'enderezar')?.params?.grados ?? 0;

/**
 * El único paso de un tipo, que cambia EN SU SITIO y no pasa al final como los de color: si
 * después se recortó, moverlo cambiaría qué trozo queda dentro del recorte. `null` lo quita.
 */
function conUnico(r: Receta, tipo: TipoPaso, params: Record<string, number> | null): Receta {
  const donde = r.pasos.findIndex((p) => p.tipo === tipo);
  const pasos = r.pasos.filter((p) => p.tipo !== tipo);
  if (params) pasos.splice(donde < 0 ? pasos.length : donde, 0, { tipo, params });
  return { ...r, pasos };
}

export const conGrados = (r: Receta, grados: number): Receta =>
  conUnico(r, 'enderezar', grados === 0 ? null : { grados });

export type EjeDePerspectiva = 'vertical' | 'horizontal';

export const perspectivaDe = (r: Receta, eje: EjeDePerspectiva): number =>
  ultimo(r, 'perspectiva')?.params?.[eje] ?? 0;

export function conPerspectiva(r: Receta, eje: EjeDePerspectiva, valor: number): Receta {
  const params = { vertical: 0, horizontal: 0, ...ultimo(r, 'perspectiva')?.params, [eje]: valor };
  return conUnico(r, 'perspectiva', params.vertical || params.horizontal ? params : null);
}

/** Lo que hace la lente, que es de la foto y no una capa: un solo paso, como la perspectiva. */
export const DE_LENTE = ['distorsion', 'rojocian', 'azulamarillo', 'esquinas'] as const;
export type DeLente = (typeof DE_LENTE)[number];

export const lenteDe = (r: Receta, que: DeLente): number => ultimo(r, 'lente')?.params?.[que] ?? 0;

export function conLente(r: Receta, que: DeLente, valor: number): Receta {
  const params = {
    ...Object.fromEntries(DE_LENTE.map((x) => [x, lenteDe(r, x)])),
    [que]: valor,
  };
  return conUnico(r, 'lente', Object.values(params).some((v) => v !== 0) ? params : null);
}

/**
 * La temperatura y el tinte que dejan sin color a `c`, que en la foto debería ser gris: las
 * dos cuentas de `capas.ts`, despejadas. Un negro no dice nada de la luz que había.
 */
export function neutralizado(r: Receta, [rojo, verde, azul]: Readonly<RGB>): Receta | null {
  if (Math.min(rojo, verde, azul) < 0.02) return null;
  const entre = (v: number) => Math.round(Math.min(1, Math.max(-1, v)) * 100) / 100;
  const temperatura = entre((azul - rojo) / (0.15 * (azul + rojo)));
  // Rojo y azul ya iguales (o lo más que se puede): su media es la que alcanza al verde.
  const medio = (rojo * (1 + 0.15 * temperatura) + azul * (1 - 0.15 * temperatura)) / 2;
  const tinte = entre((verde - medio) / (0.075 * medio + 0.15 * verde));
  return conValor(conValor(r, 'temperatura', temperatura), 'tinte', tinte);
}

/** Los filtros de un toque: valores de los cuatro deslizadores, que se pueden retocar. */
export const FILTROS = [
  { id: 'calido', valores: [0.1, 0.05, 0.1, 0.5] },
  { id: 'frio', valores: [0, 0.05, 0, -0.5] },
  { id: 'byn', valores: [0, 0.15, -1, 0] },
  { id: 'vivido', valores: [0.1, 0.2, 0.35, 0] },
  { id: 'suave', valores: [0.15, -0.2, -0.15, 0.1] },
] as const;
export type Filtro = (typeof FILTROS)[number]['id'];

/** El filtro cuyos cuatro valores son justo los de la receta, o `null`. */
export const filtroDe = (r: Receta): Filtro | null =>
  FILTROS.find((f) => DESLIZADORES.every((d, i) => valorDe(r, d) === f.valores[i]))?.id ?? null;

/** Pone el filtro en los deslizadores; el que ya está puesto se quita. */
export function conFiltro(r: Receta, id: Filtro): Receta {
  const f = FILTROS.find((x) => x.id === id);
  const quitar = filtroDe(r) === id;
  return DESLIZADORES.reduce((x, d, i) => conValor(x, d, quitar ? 0 : (f?.valores[i] ?? 0)), r);
}

/** Los cuatro ajustes de color de un filtro propio. */
export type ValoresDeColor = Readonly<Record<Deslizador, number>>;

export const tieneValores = (r: Receta, v: ValoresDeColor): boolean =>
  DESLIZADORES.every((d) => valorDe(r, d) === v[d]);

/** Como `conFiltro`, con los valores de un filtro propio: 0 quita ese ajuste. */
export function conValores(r: Receta, v: ValoresDeColor): Receta {
  const quitar = tieneValores(r, v);
  return DESLIZADORES.reduce((x, d) => conValor(x, d, quitar ? 0 : v[d]), r);
}

const enSuFoto = (k: Mascara | undefined): boolean =>
  !!k &&
  (['pincel', 'lineal', 'radial', 'silueta'].includes(k.tipo) ||
    !!k.sitio ||
    !!k.partes?.some(enSuFoto));

/** Las capas que valen en otra foto: las que no van a un sitio concreto de esta. */
const esDeCualquiera = (p: Paso): boolean =>
  esCapa(p) && !conLasDeDentro([p]).some((x) => enSuFoto(x.mascara));

/**
 * Pega en `destino` los ajustes de `copiada`. La geometría, el retoque y lo pintado en un
 * sitio son de cada foto y se quedan los que tenía. Con `todo`, la receta copiada entera.
 */
export function pegarAjustes(destino: Receta, copiada: Receta, todo = false): Receta {
  if (todo) return { ...copiada, pasos: [...copiada.pasos] };
  return {
    ...destino,
    pasos: [
      ...destino.pasos.filter((p) => !esDeCualquiera(p)),
      ...copiada.pasos.filter(esDeCualquiera),
    ],
  };
}

/** Añade un giro de 90° en el sentido del reloj. */
export const girada = (r: Receta): Receta => ({
  ...r,
  pasos: [...r.pasos, { tipo: 'giro', params: { grados: 90 } }],
});

/** Lo que se intentó guardar en una foto, por si hay que repetirlo. */
export interface Intento {
  /** La receta que tenía al intentarlo. */
  base: Receta;
  objetivo: Receta;
}

/**
 * Qué receta hay que guardar en una foto cuya receta es `actual`, o `null` si ya está.
 *
 * REPETIR NO PUEDE GIRAR DOS VECES. Cuando un guardado falla no se sabe si llegó: la
 * respuesta pudo perderse a la vuelta. Por eso el reintento no vuelve a calcular el
 * cambio sobre lo que haya, sino que compara con el intento anterior: si la foto ya tiene
 * su objetivo, no hay nada que hacer; si sigue como estaba, se manda el MISMO objetivo.
 */
export function recetaPendiente(
  actual: Receta,
  cambio: (r: Receta) => Receta,
  previo?: Intento,
): Intento | null {
  const ahora = canonica(actual);
  if (previo && ahora === canonica(previo.objetivo)) return null;
  if (previo && ahora === canonica(previo.base)) return previo;
  const objetivo = cambio(actual);
  return canonica(objetivo) === ahora ? null : { base: actual, objetivo };
}
