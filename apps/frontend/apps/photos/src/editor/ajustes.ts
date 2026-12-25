/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que los mandos del editor hacen con la receta: deslizadores, enderezar, filtros,
 * deshacer y rehacer, copiar y pegar ajustes, y el lote que se puede repetir. Todo son
 * recetas que entran y salen, sin tocar ni una foto.
 *
 * Fyne hace lo mismo en `apps/fyne/apps/photos/ajustes.go`, con los mismos casos en su
 * `testdata/edicion.json`.
 */
import { esDeColor } from './motor.js';
import { canonica, recetaVacia, type Paso, type Receta, type TipoPaso } from './receta.js';

export type Deslizador = Extract<
  TipoPaso,
  'exposicion' | 'contraste' | 'saturacion' | 'temperatura'
>;
export const DESLIZADORES: readonly Deslizador[] = [
  'exposicion',
  'contraste',
  'saturacion',
  'temperatura',
];

const ultimo = (r: Receta, tipo: TipoPaso): Paso | undefined =>
  r.pasos.findLast((p) => p.tipo === tipo);

/** El valor vigente de un deslizador: el ÚLTIMO paso de su tipo, o 0. */
export const valorDe = (r: Receta, tipo: Deslizador): number => ultimo(r, tipo)?.params?.valor ?? 0;

/** Sustituye (o añade) el paso de ese deslizador. A 0 se quita: no ensucia la receta. */
export function conValor(r: Receta, tipo: Deslizador, valor: number): Receta {
  const pasos = r.pasos.filter((p) => p.tipo !== tipo);
  if (valor !== 0) pasos.push({ tipo, params: { valor } });
  return { ...r, pasos };
}

/** Los grados que se ha enderezado la foto, o 0. */
export const gradosDe = (r: Receta): number => ultimo(r, 'enderezar')?.params?.grados ?? 0;

/**
 * Endereza `grados`. El paso cambia EN SU SITIO y no pasa al final como los de color: si
 * después se recortó, moverlo cambiaría qué trozo queda dentro del recorte. A 0 se quita.
 */
export function conGrados(r: Receta, grados: number): Receta {
  const paso: Paso = { tipo: 'enderezar', params: { grados } };
  const donde = r.pasos.findIndex((p) => p.tipo === 'enderezar');
  const pasos = r.pasos.filter((p) => p.tipo !== 'enderezar');
  if (grados !== 0) pasos.splice(donde < 0 ? pasos.length : donde, 0, paso);
  return { ...r, pasos };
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

/** La receta que se edita y lo deshecho, que es lo que se puede rehacer. */
export interface Historial {
  receta: Receta;
  /** Un paso o, si se deshizo un cambio de varios a la vez, la receta que dejaba. */
  deshechos: readonly (Paso | Receta)[];
  /** Los cambios de varios pasos (un filtro, el ajuste automático): se deshacen de una vez. */
  juntos: readonly { antes: Receta; despues: Receta }[];
}

export const historialDe = (receta: Receta): Historial => ({ receta, deshechos: [], juntos: [] });

/** Un cambio nuevo: lo deshecho antes ya no se puede rehacer. */
export function editar(h: Historial, receta: Receta): Historial {
  if (receta === h.receta) return h;
  const deMas = (a: Receta, b: Receta) => a.pasos.filter((p) => !b.pasos.includes(p)).length;
  const varios = deMas(receta, h.receta) > 1 || deMas(h.receta, receta) > 1;
  return {
    receta,
    deshechos: [],
    juntos: varios ? [...h.juntos, { antes: h.receta, despues: receta }] : h.juntos,
  };
}

/** Deshace lo último: un paso, o los de un cambio de varios. Lo guarda para rehacerlo. */
export function deshacer(h: Historial): Historial {
  const ahora = canonica(h.receta);
  const junto = h.juntos.findLast((j) => canonica(j.despues) === ahora);
  if (junto) return { ...h, receta: junto.antes, deshechos: [...h.deshechos, junto.despues] };
  const paso = h.receta.pasos.at(-1);
  if (!paso) return h;
  return {
    ...h,
    receta: { ...h.receta, pasos: h.receta.pasos.slice(0, -1) },
    deshechos: [...h.deshechos, paso],
  };
}

export function rehacer(h: Historial): Historial {
  const paso = h.deshechos.at(-1);
  if (!paso) return h;
  return {
    ...h,
    receta: 'pasos' in paso ? paso : { ...h.receta, pasos: [...h.receta.pasos, paso] },
    deshechos: h.deshechos.slice(0, -1),
  };
}

/** Quita todos los pasos: «Restablecer», que también se puede rehacer paso a paso. */
export const restablecer = (h: Historial): Historial => ({
  ...h,
  receta: recetaVacia(),
  deshechos: [...h.deshechos, ...h.receta.pasos.toReversed()],
});

/**
 * Pega en `destino` los ajustes de `copiada`. Solo el color: el recorte, el giro, el
 * espejo y el enderezado son de cada foto y se quedan los que tenía. Con `todo`, la
 * receta copiada entera.
 */
export function pegarAjustes(destino: Receta, copiada: Receta, todo = false): Receta {
  if (todo) return { ...copiada, pasos: [...copiada.pasos] };
  return {
    ...destino,
    pasos: [...destino.pasos.filter((p) => !esDeColor(p)), ...copiada.pasos.filter(esDeColor)],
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
