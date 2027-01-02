/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Hasta dónde llega el motor de esta página. Los ajustes, los filtros y lo que se pone encima
 * de una foto opaca están escritos dos veces, aquí y en Go, para que arrastrar un mando se vea
 * al momento; los grupos, los efectos, las máscaras compuestas y los filtros que llegaron
 * después (`filtros-de-go.ts`) están UNA, en Go, y aquí los pinta su núcleo (`nucleo.ts`).
 */
import { DE_MAS, esFiltroDeGo } from './filtros-de-go.js';
import { esAjuste } from './ajustes.js';
import { cambiaElLienzo, lienzo, type Fuente } from './geometria.js';
import { esDeOtra } from './otras.js';
import { llano } from './pintura.js';
import { esContenedor, RANGOS_DE_RETOQUE, retoqueDeGo } from './retoques.js';
import {
  esCapa,
  esDeRetoque,
  opacidadDe,
  OPCIONALES_DE_MASCARA,
  type Mascara,
  type Paso,
  type Receta,
  type TipoMascara,
} from './receta.js';

const MASCARAS_DE_GO: readonly TipoMascara[] = [
  'canal',
  'banda',
  'compuesta',
  'muestra',
  'silueta',
];
const DE_RAMPA = ['dx', 'dy', 'escala', 'escalay'];

export const mascaraDeGo = (k: Mascara | undefined): boolean =>
  !!k &&
  (MASCARAS_DE_GO.includes(k.tipo) ||
    !!k.puntos?.length ||
    !!k.trazos?.some((t) => !llano(t)) ||
    !!k.sitio ||
    Object.keys(OPCIONALES_DE_MASCARA).some((x) => k.params?.[x] !== undefined));

/** Los tipos que no conoce esta página. */
const soloDeGo = (tipo: string): boolean =>
  esFiltroDeGo(tipo) ||
  esDeOtra(tipo) ||
  tipo in RANGOS_DE_RETOQUE ||
  tipo === 'pintura' ||
  tipo === 'trazado' ||
  tipo === 'antes';

const capaDeGo = (p: Paso): boolean =>
  soloDeGo(p.tipo) ||
  Object.keys(DE_MAS[p.tipo] ?? {}).some((x) => !!p.params?.[x]) ||
  esContenedor(p) ||
  !!p.recorta ||
  !!p.efectos?.length ||
  !!p.fusion ||
  !!p.paradas?.length ||
  p.mezcla === 'borrar' ||
  p.params?.interior !== undefined ||
  p.params?.canales !== undefined ||
  (p.tipo === 'rampa' &&
    (p.params!.modo! > 1 || DE_RAMPA.some((x) => p.params![x] !== undefined))) ||
  mascaraDeGo(p.mascara);

/**
 * ¿Lleva algo, a la vista, que solo sabe pintar el núcleo? En un lienzo más grande que la foto, o de
 * otro tamaño, cualquier capa: un trazo puede caer fuera de ella.
 */
export function soloGo(r: Receta): boolean {
  const otroLienzo = cambiaElLienzo(r);
  return r.pasos.some(
    (p) =>
      esCapa(p) && !p.oculto && opacidadDe(p) > 0 && (capaDeGo(p) || (otroLienzo && !esAjuste(p))),
  );
}

/** ¿Hay que darle el retoque de la foto al núcleo? */
export const retoqueSoloGo = (r: Receta): boolean =>
  r.pasos.some((p) => esDeRetoque(p) && !p.oculto && retoqueDeGo(p));

function suelta(p: Paso): Paso[] {
  if (p.oculto || p.mezcla === 'borrar') return [];
  if (p.tipo === 'grupo') return (p.pasos ?? []).flatMap(suelta);
  if (soloDeGo(p.tipo)) return [];
  const { mascara, ...resto } = p;
  return [mascara && !MASCARAS_DE_GO.includes(mascara.tipo) ? p : resto];
}

/**
 * Lo que de una receta sabe pintar esta página: los grupos sueltos, sin efectos, sin otras fotos
 * y sin los filtros que no conoce. Es lo que se ve mientras llega el núcleo, y si no llega.
 */
export const aproximada = (r: Receta): Receta =>
  soloGo(r) ? { ...r, pasos: r.pasos.flatMap(suelta) } : r;

const transparentes = new WeakMap<Fuente, boolean>();

/** ¿Tiene la foto algún sitio transparente? Se mira una vez, en una copia de 256 px. */
export function transparente(f: Fuente): boolean {
  let si = transparentes.get(f);
  if (si === undefined) {
    const k = Math.min(1, 256 / Math.max(f.width, f.height));
    const c = lienzo(Math.max(1, Math.round(f.width * k)), Math.max(1, Math.round(f.height * k)));
    const ctx = c.getContext('2d', { willReadFrequently: true })!;
    ctx.drawImage(f, 0, 0, c.width, c.height);
    const { data } = ctx.getImageData(0, 0, c.width, c.height);
    si = false;
    for (let i = 3; i < data.length && !si; i += 4) si = data[i]! < 255;
    transparentes.set(f, si);
  }
  return si;
}
