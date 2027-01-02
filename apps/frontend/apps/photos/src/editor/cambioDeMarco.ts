/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cambiar el marco de una foto: recortarla, agrandarle el lienzo, girarla o cambiarla de tamaño.
 * Lo que va encima —textos, formas, otras fotos, luces— se mide en el marco, y llevarlo a su sitio
 * lo sabe el núcleo (`encuadrar`, en Go). Con solo ajustes no hay nada que llevar, y se hace aquí.
 */
import { esAjuste } from './ajustes.js';
import { hayAyudas } from './ayudas.js';
import { cambiaElLienzo } from './geometria.js';
import type { OrdenDeMarco } from './nucleo.js';
import { esDeGeometria, esDeRetoque, type Mascara, type Paso, type Receta } from './receta.js';
import { transformacionDe, trozoDe } from './transformacion.js';

/** La receta y lo que hay seleccionado, que puede tener la forma de una capa. */
export interface Enmarcada {
  receta: Receta;
  seleccion?: Mascara | undefined;
}

/** Lo que mide el marco de una receta, en píxeles de una foto de ese tamaño. */
export function medidasDelMarco(
  [w, h]: readonly [number, number],
  r: Receta,
): readonly [number, number] {
  const t = transformacionDe(w, h, r);
  return [t.w, t.h];
}

/** ¿Vuelve a verse algo al enseñar lo recortado? */
export const tieneRecortado = (r: Receta): boolean =>
  r.pasos.some((p) => p.tipo === 'recorte' || p.tipo === 'lienzo');

/** ¿Tiene la forma de una capa? Entonces va con ella. */
export const conSilueta = (k: Mascara | undefined): boolean =>
  !!k && (k.tipo === 'silueta' || !!k.partes?.some(conSilueta));

/**
 * La receta con ese cambio, si se puede sin el núcleo; si no, `null`. Sale la misma que él daría:
 * los casos de los dos, en `encuadrar/testdata/ordenes.json`.
 */
export function sinNucleo(
  { receta, seleccion }: Enmarcada,
  foto: readonly [number, number],
  orden: OrdenDeMarco,
): Receta | null {
  if (
    cambiaElLienzo(receta) ||
    hayAyudas(receta.ayudas) ||
    !receta.pasos.every((p) => esDeGeometria(p) || esDeRetoque(p) || esAjuste(p)) ||
    conSilueta(seleccion) ||
    receta.selecciones?.some((s) => conSilueta(s.mascara))
  ) {
    return null;
  }
  const geometria = receta.pasos.filter(esDeGeometria);
  const demas = receta.pasos.filter((p) => !esDeGeometria(p));
  const con = (pasos: readonly Paso[]): Receta => ({ ...receta, pasos: [...pasos, ...demas] });
  const ultimo = geometria.at(-1);
  switch (orden.que) {
    case 'girar': {
      const ya = ultimo?.tipo === 'giro' ? Math.round(ultimo.params!.grados!) : null;
      const grados = (((orden.grados + (ya ?? 0)) % 360) + 360) % 360;
      const antes = ya === null ? geometria : geometria.slice(0, -1);
      return con(grados === 0 ? antes : [...antes, { tipo: 'giro', params: { grados } }]);
    }
    case 'espejar': {
      const { eje } = orden;
      // Dos veces es ninguna.
      const vuelve = ultimo?.tipo === 'espejo' && ultimo.eje === eje;
      return con(vuelve ? geometria.slice(0, -1) : [...geometria, { tipo: 'espejo', eje }]);
    }
    case 'ventana': {
      const { ancho, alto } = orden;
      let { x, y } = orden;
      let [w, h] = medidasDelMarco(foto, receta);
      if (x < 0 || y < 0 || x + ancho > w || y + alto > h) return null;
      // Recortar lo recortado es un solo recorte.
      while (geometria.at(-1)?.tipo === 'recorte') {
        const antes = geometria.pop()!;
        [w, h] = medidasDelMarco(foto, con(geometria));
        const suyo = trozoDe(antes, w, h);
        [x, y] = [x + suyo.x, y + suyo.y];
      }
      // El que hay detrás de un giro también se juntaría, pero hay que darle la vuelta.
      if (geometria.some((p) => p.tipo === 'recorte')) return null;
      if (x === 0 && y === 0 && ancho === w && alto === h) return con(geometria);
      const params = { x: x / w, y: y / h, ancho: ancho / w, alto: alto / h };
      return con([...geometria, { tipo: 'recorte', params }]);
    }
    case 'revelar':
      return tieneRecortado(receta) ? null : receta;
    case 'tamanyo':
      return null;
  }
}
