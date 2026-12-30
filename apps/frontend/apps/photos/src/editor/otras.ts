/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las otras fotos que puede llevar una: lo mismo que `apps/nucleo/photos/model/otras.go`,
 * donde se cuenta qué son. En la receta van su identificador y una COPIA de los pasos que
 * tenía al ponerla. Pintarlas, las pinta el núcleo de Go.
 */
import { EN_EL_MARCO, limites, nombreLimpio, primero, type Limites } from './compuestas.js';
import type { Mascara, Paso, Receta } from './receta.js';

export const RANGOS_DE_OTRAS = limites({
  imagen: { x: EN_EL_MARCO, y: EN_EL_MARCO, ancho: [0.0001, 100] },
  aplicar: { encaje: [0, 2], espacio: [0, 3] },
});

export const DE_IMAGEN: Limites = {
  angulo: [-180, 180],
  estirar: [0.05, 20],
  inclinar: [-75, 75],
  espejoh: [0, 1],
  espejov: [0, 1],
  motivo: [0, 3],
};

/** Las que caben en una receta, y cuántas puede haber una dentro de otra. */
export const MAX_FOTOS = 16;
export const MAX_FOTOS_DENTRO = 3;

/** ¿Lo pinta solo el núcleo? */
export const esDeOtra = (tipo: string): boolean => tipo in RANGOS_DE_OTRAS;

/** ¿Se le puede dar otra foto? */
export const llevaFoto = (tipo: string): boolean => esDeOtra(tipo) || tipo === 'desplazar';

const idDeFoto = (id: string): boolean => /^[A-Za-z0-9_-]{1,128}$/.test(id);

export function validaFoto(p: Paso, valida: (p: Paso) => string | null): string | null {
  if (!p.foto) {
    if (p.tipo === 'antes') return primero(p.edicion ?? [], valida);
    if (p.edicion) return `${p.tipo} lleva la edición de una foto que no dice cuál es`;
    return p.tipo === 'imagen' ? 'a la capa le falta la foto' : null;
  }
  if (!llevaFoto(p.tipo)) return `${p.tipo} no lleva otra foto`;
  if (!idDeFoto(p.foto)) return 'eso no es el identificador de una foto';
  return primero(p.edicion ?? [], valida);
}

/** ¿Hay que preparar antes una foto: otra, o esta como estaba? */
export const llevaOtra = (p: Paso): boolean => !!p.foto || p.tipo === 'antes';

/** Las capas de las que una máscara coge lo que ocupan. */
export const siluetasDe = (k: Mascara | undefined): readonly Paso[] =>
  k ? [...(k.pasos ?? []), ...(k.partes ?? []).flatMap(siluetasDe)] : [];

/**
 * Todos los pasos, también los de los grupos, los que llevan editado las otras fotos y las capas
 * de las que una máscara coge la silueta.
 */
export const conTodo = (pasos: readonly Paso[]): Paso[] =>
  pasos.flatMap((p) => [
    p,
    ...conTodo(p.pasos ?? []),
    ...conTodo(p.edicion ?? []),
    ...conTodo(siluetasDe(p.mascara)),
  ]);

/** Los de la receta y, como si fueran de una capa, sus selecciones guardadas. */
export const enTodas = (r: Receta): readonly Paso[] =>
  r.selecciones?.length
    ? [...r.pasos, ...r.selecciones.map(({ mascara }) => ({ tipo: 'invertir' as const, mascara }))]
    : r.pasos;

const hondura = (pasos: readonly Paso[]): number =>
  pasos.reduce(
    (n, p) =>
      Math.max(
        n,
        hondura(p.pasos ?? []),
        hondura(siluetasDe(p.mascara)),
        llevaOtra(p) ? 1 + hondura(p.edicion ?? []) : 0,
      ),
    0,
  );

/** Como se llama la foto que se edita, según llegó, entre las que hacen falta para pintarla. */
export const LA_DE_PARTIDA = '';

/** Las fotos de la galería que hacen falta para pintarla, sin repetir. */
export const fotosDe = (r: Receta): string[] => [
  ...new Set(conTodo(enTodas(r)).flatMap((p) => p.foto ?? [])),
];

/** ¿Enseña en alguna parte cómo estaba antes la foto que se edita? */
export const miraAtras = (pasos: readonly Paso[]): boolean =>
  pasos.some(
    (p) => p.tipo === 'antes' || miraAtras(p.pasos ?? []) || miraAtras(siluetasDe(p.mascara)),
  );

export function validaFotos(r: Receta): string | null {
  const n = conTodo(enTodas(r)).filter(llevaOtra).length;
  if (n > MAX_FOTOS) return `${n} fotos dentro de otra; el máximo es ${MAX_FOTOS}`;
  return hondura(enTodas(r)) > MAX_FOTOS_DENTRO
    ? `más de ${MAX_FOTOS_DENTRO} fotos, una dentro de otra`
    : null;
}

/** Cómo se llama la capa de una foto: como su fichero, sin la extensión. */
export const nombreDeFoto = (fichero: string): string =>
  nombreLimpio(fichero.replace(/\.[^.]*$/, ''));

/** La capa con esa foto dentro, tal como está ahora; sin `foto`, sin ninguna. */
export function conFoto(
  { foto: _, edicion: _e, ...p }: Paso,
  foto: string | null,
  edicion: readonly Paso[] = [],
): Paso {
  if (!foto) return p;
  return {
    ...p,
    foto,
    ...(edicion.length > 0 ? { edicion: [...edicion] } : {}),
    // Empujar con nubes no mira a ninguna.
    ...(p.tipo === 'desplazar' && p.params?.modo === 2 ? { params: { ...p.params, modo: 0 } } : {}),
  };
}
