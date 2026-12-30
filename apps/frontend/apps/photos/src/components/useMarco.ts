/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los cambios de marco de la foto que se edita: recortarla, girarla, darle otro tamaño u otro
 * lienzo. Al momento si se puede; si no, los hace el núcleo, de uno en uno y sobre lo último que haya.
 */
import { useRef, useState } from 'preact/hooks';
import { useUltimo } from '@sytue/ui';
import {
  conSilueta,
  medidasDelMarco,
  sinNucleo,
  tieneRecortado,
  type Enmarcada,
} from '../editor/cambioDeMarco.js';
import type { Fuente } from '../editor/geometria.js';
import { marcoEnNucleo, visibleEnNucleo, type OrdenDeMarco } from '../editor/nucleo.js';
import { canonica, type Receta } from '../editor/receta.js';
import type { T } from '../i18n/index.js';
import type { HistorialVivo } from './useHistorial.js';

/** Los puntos por pulgada que dice la receta, o cero. */
export const pppDe = (r: Receta): number =>
  r.pasos.findLast((p) => p.tipo === 'tamanyo' && (p.params?.ppp ?? 0) > 0)?.params?.ppp ?? 0;

export function useMarco({
  t,
  h,
  fuente,
  alAvisar,
}: {
  t: T;
  h: HistorialVivo;
  /** La foto con su geometría: sin ella no se cambia nada. */
  fuente: Fuente | null;
  alAvisar: (mensaje: string) => void;
}) {
  const { receta, seleccion } = h;
  const [ocupado, setOcupado] = useState(false);
  const vivo = useUltimo<Enmarcada & { fuente: Fuente | null }>({ receta, seleccion, fuente });
  const cola = useRef(Promise.resolve());
  const real = fuente?.real ?? ([1, 1] as const);

  /** Hace unos cambios de una vez; `antes` es lo que además se le hace a la receta. */
  const cambiar = (
    ordenes: readonly OrdenDeMarco[],
    antes: (r: Receta) => Receta = (r) => r,
  ): void => {
    if (!vivo.current.fuente) return;
    const de = { ...vivo.current, receta: antes(vivo.current.receta) };
    const aqui = ordenes.reduce<Receta | null>(
      (r, o) => r && sinNucleo({ ...de, receta: r }, real, o),
      de.receta,
    );
    if (aqui && !ocupado) {
      h.cambiar(() => aqui);
      vivo.current = { ...vivo.current, receta: aqui };
      return;
    }
    setOcupado(true);
    cola.current = cola.current.then(async () => {
      try {
        for (;;) {
          const con = vivo.current;
          const deCapa = conSilueta(con.seleccion);
          let sale: Enmarcada = {
            receta: antes(con.receta),
            ...(deCapa ? { seleccion: con.seleccion } : {}),
          };
          for (const o of ordenes) sale = await marcoEnNucleo(sale, real, o);
          // Mientras tanto se ha tocado otra cosa: sobre eso.
          if (vivo.current.receta !== con.receta || vivo.current.seleccion !== con.seleccion) {
            continue;
          }
          if (canonica(sale.receta) === canonica(con.receta)) return;
          const suya = deCapa ? sale.seleccion : con.seleccion;
          h.enmarcar(sale.receta, suya);
          vivo.current = { ...con, receta: sale.receta, seleccion: suya };
          return;
        }
      } catch {
        alAvisar(t('editor.engineFailed'));
      } finally {
        setOcupado(false);
      }
    });
  };

  return {
    /** Con la foto aún en camino no hay qué cambiar. */
    hayFoto: fuente !== null,
    /** Lo que mide la foto de verdad con lo que se le ha hecho, en píxeles. */
    mide: medidasDelMarco(real, receta),
    ppp: pppDe(receta),
    ocupado,
    cambiar,
    girar: (grados: number) => cambiar([{ que: 'girar', grados }]),
    espejar: (eje: 'h' | 'v') => cambiar([{ que: 'espejar', eje }]),
    revelar: tieneRecortado(receta) ? () => cambiar([{ que: 'revelar' }]) : null,
    /** Deja el lienzo justo en lo que no es transparente. */
    cenyir: async () => {
      if (!fuente) return;
      setOcupado(true);
      try {
        const [w, h] = medidasDelMarco(real, receta);
        const ve = await visibleEnNucleo(fuente, receta);
        if (ve.w * ve.h === 0 || (ve.w === w && ve.h === h)) alAvisar(t('editor.trimNothing'));
        else cambiar([{ que: 'ventana', x: ve.x, y: ve.y, ancho: ve.w, alto: ve.h }]);
      } catch {
        alAvisar(t('editor.engineFailed'));
      } finally {
        setOcupado(false);
      }
    },
  };
}
export type MarcoVivo = ReturnType<typeof useMarco>;
